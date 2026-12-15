//! sch2go : génère un validateur Go natif (sans cgo ni sous-processus) à partir
//! d'un fichier Schematron.
//!
//!   sch2go -pkg en16931ubl -rt schvalid/schrt -o rules.go EN16931-UBL.sch
//!
//! Options :
//!   -skip-unsupported   ignorer (avec rapport) les assertions non traduisibles au lieu
//!                       de générer un hook à implémenter à la main
//!   -hook custom:foo    implémenter à la main une xsl:function même si elle est traduisible
//!   -strict             code de sortie 1 s'il reste du travail manuel (hooks ou règles ignorées)
//!   -q                  n'afficher que le résumé
//!   -meta <racine>      n'écrit pas de Go : affiche « syntaxe variante profil » du .sch
//!                       (chemin relatif à <racine>, le dossier schematron/), pour le catalogue
//!
//! Ce qui n'est pas traduisible n'est jamais ignoré en silence : par défaut, le code
//! généré appelle une fonction `ext_*` / `extRule_*` que vous écrivez dans le même
//! paquet ; tant qu'elle manque, `go build` échoue. Les signatures à écrire sont
//! listées dans `<sortie>.hooks.example`.
//!
//! Utilisable depuis `go generate` :
//!   //go:generate sch2go -pkg en16931ubl -rt schvalid/schrt -o rules.go ../../../schematron/en16931_ubl.sch

#[path = "../../build/catalog.rs"]
mod catalog;
#[path = "../../build/schematron.rs"]
mod schematron;

mod goemit;
mod gox;

use std::path::PathBuf;

fn main() {
    let mut args = std::env::args().skip(1);
    let (mut pkg, mut rt, mut out, mut input, mut quiet) = (None, "schvalid/schrt".to_string(), None, None, false);
    let mut opts = goemit::Options::default();
    let mut strict = false;
    let mut meta_root: Option<PathBuf> = None;
    while let Some(a) = args.next() {
        match a.as_str() {
            "-meta" => meta_root = args.next().map(PathBuf::from),
            "-skip-unsupported" => opts.skip_unsupported = true,
            "-hook" => opts.force_hooks.push(args.next().expect("-hook <prefixe:nom>")),
            "-strict" => strict = true,
            "-pkg" => pkg = args.next(),
            "-rt" => rt = args.next().expect("-rt <chemin d'import>"),
            "-o" => out = args.next(),
            "-q" => quiet = true,
            _ => input = Some(a),
        }
    }
    let input = PathBuf::from(input.unwrap_or_else(|| {
        eprintln!("usage: sch2go -pkg <paquet> [-rt <import du runtime>] [-o <sortie.go>] [-q] <fichier.sch>");
        std::process::exit(2)
    }));
    let pkg = pkg.unwrap_or_else(|| {
        input.file_stem().unwrap().to_string_lossy().chars().filter(|c| c.is_ascii_alphanumeric()).collect::<String>().to_lowercase()
    });
    let src = std::fs::read_to_string(&input).unwrap_or_else(|e| {
        eprintln!("{}: {e}", input.display());
        std::process::exit(1)
    });
    let schema = schematron::parse(&src).unwrap_or_else(|e| {
        eprintln!("{}: {e}", input.display());
        std::process::exit(1)
    });
    if let Some(root) = meta_root {
        let m = catalog::classify(&root, &input, &schema);
        println!("{} {} {}", m.syntax, m.variant, m.profile);
        return;
    }
    let base = input.parent().map(PathBuf::from).unwrap_or_default();
    let o = goemit::compile(&pkg, &schema, base, &rt, &opts);
    let manual = o.hooks.len();
    eprintln!(
        "[{pkg}] {}/{} assertions traduites en Go natif, {} fonction(s) à écrire à la main, {} assertion(s) ignorée(s)",
        o.compiled, o.total, manual, o.skipped
    );
    if !quiet {
        for w in &o.warnings {
            eprintln!("  {w}");
        }
    }
    if manual > 0 {
        let mut ex = format!(
            "// Fonctions à implémenter à la main pour le paquet {pkg}.\n// Copiez ce fichier en ext.go (même dossier) et remplacez les corps.\n\npackage {pkg}\n\nimport rt \"{rt}\"\n\nvar _ = rt.Node(0)\n"
        );
        for (sig, doc) in &o.hooks {
            ex.push_str(&format!("\n// {doc}\n{sig} {{\n\tpanic(\"TODO\")\n}}\n"));
        }
        let path = match &out {
            Some(p) => format!("{p}.hooks.example"),
            None => format!("{pkg}.hooks.example"),
        };
        std::fs::write(&path, ex).expect("écriture");
        eprintln!("[{pkg}] signatures à implémenter : {path} (go build échouera tant qu'elles manquent)");
    }
    match out {
        Some(p) => std::fs::write(&p, o.code).expect("écriture"),
        None => print!("{}", o.code),
    }
    if strict && (manual > 0 || o.skipped > 0) {
        std::process::exit(1);
    }
}
