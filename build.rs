//! Transpileur Schematron -> Rust exécuté à la compilation.
//!
//! Chaque fichier `schematron/**/*.sch` devient un module `generated::<nom>`
//! exposant `validate(&roxmltree::Document) -> Vec<ValidationError>`.
//! Le nom du module vient du chemin : `schematron/france/UBL/EN16931/schematron/X.sch`
//! -> `france_ubl_en16931_x`.
//!
//! Ce qui n'est pas traduisible n'est jamais ignoré en silence : le code généré
//! appelle une fonction `crate::ext_hooks::<module>::ext_*` à écrire à la main
//! (la compilation échoue tant qu'elle manque). Les signatures sont listées dans
//! `$OUT_DIR/hooks/<module>.rs` (chemin affiché en `cargo:warning`).
//!
//! Variables d'environnement :
//!   SCH_DIRS=france            compiler aussi ces sous-dossiers de schematron/ (par défaut :
//!                              seulement les .sch du premier niveau ; chaque module ajoute du
//!                              temps de compilation)
//!   SCH_ONLY=peppol,en16931    ne compiler que les modules dont le nom contient l'un de ces mots
//!   SCH_SKIP_UNSUPPORTED=1     ignorer (avec rapport) au lieu de générer des hooks
//!   SCH_STRICT=1               échec du build s'il reste du travail manuel
//!   SCH_QUIET=1                n'afficher que le résumé par module

#[path = "build/catalog.rs"]
mod catalog;
#[path = "build/emit.rs"]
mod emit;
#[path = "build/schematron.rs"]
mod schematron;
#[path = "build/xpath.rs"]
mod xpath;

use std::env;
use std::fs;
use std::path::{Path, PathBuf};

fn find_sch(dir: &Path, out: &mut Vec<PathBuf>) {
    let Ok(rd) = fs::read_dir(dir) else { return };
    for e in rd.flatten() {
        let p = e.path();
        if p.is_dir() {
            find_sch(&p, out);
        } else if p.extension().is_some_and(|e| e == "sch") {
            out.push(p);
        }
    }
}

fn module_name(root: &Path, f: &Path) -> String {
    let rel = f.strip_prefix(root).unwrap().with_extension("");
    let parts: Vec<String> = rel
        .components()
        .map(|c| c.as_os_str().to_string_lossy().to_lowercase())
        .filter(|c| c != "schematron")
        .map(|c| c.chars().map(|ch| if ch.is_ascii_alphanumeric() { ch } else { '_' }).collect())
        .collect();
    parts.join("_")
}

/// Table des noms qualifiés commune à tous les jeux de règles : un même code désigne le même nom
/// partout, ce qui permet de partager les fonctions de règle entre modules.
fn name_code_fn() -> String {
    let names = xpath::take_names();
    assert!(names.len() < u16::MAX as usize, "trop de noms qualifiés pour des codes u16");
    let mut out = format!("/// Code entier de chaque nom qualifié utilisé par les règles ({} noms, table commune).\nfn name_code(ns: &str, local: &str) -> u16 {{\n    match local {{\n", names.len());
    let mut by_local: std::collections::BTreeMap<&str, Vec<(usize, &str)>> = Default::default();
    for (i, (ns, l)) in names.iter().enumerate() {
        by_local.entry(l.as_str()).or_default().push((i + 1, ns.as_str()));
    }
    for (l, v) in &by_local {
        let arms: Vec<String> = v.iter().map(|(code, ns)| format!("{ns:?} => {code}")).collect();
        out.push_str(&format!("        {l:?} => match ns {{ {}, _ => 0 }},\n", arms.join(", ")));
    }
    out.push_str("        _ => 0,\n    }\n}\n\n");
    out
}

fn main() {
    let root = PathBuf::from(env::var("CARGO_MANIFEST_DIR").unwrap()).join("schematron");
    println!("cargo:rerun-if-changed=schematron");
    println!("cargo:rerun-if-changed=build");
    for v in ["SCH_QUIET", "SCH_ONLY", "SCH_SKIP_UNSUPPORTED", "SCH_STRICT", "SCH_DIRS"] {
        println!("cargo:rerun-if-env-changed={v}");
    }
    let flag = |v: &str| env::var(v).is_ok_and(|x| x == "1");
    let quiet = flag("SCH_QUIET");
    let strict = flag("SCH_STRICT");
    let only: Vec<String> = env::var("SCH_ONLY")
        .map(|s| s.split(',').map(|x| x.trim().to_lowercase()).filter(|x| !x.is_empty()).collect())
        .unwrap_or_default();

    let mut files = vec![];
    find_sch(&root, &mut files);
    let dirs: Vec<String> = env::var("SCH_DIRS")
        .map(|s| s.split(',').map(|x| x.trim().trim_matches('/').to_string()).filter(|x| !x.is_empty()).collect())
        .unwrap_or_default();
    files.retain(|f| {
        let rel = f.strip_prefix(&root).unwrap();
        rel.components().count() == 1 || dirs.iter().any(|d| rel.starts_with(d))
    });
    files.sort();

    let out_dir = PathBuf::from(env::var("OUT_DIR").unwrap());
    let hooks_dir = out_dir.join("hooks");
    let _ = fs::create_dir_all(&hooks_dir);
    let mut out = String::from("// @generated par build.rs — ne pas modifier.\n\n");
    let mut registry = String::from(
        "/// (nom du module, fonction de validation, assertions transpilées, assertions totales)\n\
         pub static RULESETS: &[(&str, fn(&roxmltree::Document) -> Vec<crate::runtime::ValidationError>, usize, usize)] = &[\n",
    );
    let mut catalog = String::from(
        "/// Métadonnées de chaque jeu de règles compilé (syntaxe, variante, profil) : voir `catalog`.\n\
         pub static CATALOG: &[crate::catalog::Info] = &[\n",
    );
    let mut shared = emit::Shared::default();
    let mut manual_total = 0;

    for f in &files {
        let module = module_name(&root, f);
        if !only.is_empty() && !only.iter().any(|o| module.contains(o.as_str())) {
            continue;
        }
        println!("cargo:rerun-if-changed={}", f.display());
        let src = fs::read_to_string(f).unwrap();
        let schema = match schematron::parse(&src) {
            Ok(s) => s,
            Err(e) => {
                println!("cargo:warning={}: Schematron illisible ({e}), ignoré", f.display());
                continue;
            }
        };
        let opts = emit::Options {
            skip_unsupported: flag("SCH_SKIP_UNSUPPORTED"),
            base_dir: f.parent().unwrap().to_path_buf(),
        };
        let c = emit::compile(&module, &schema, &opts, &mut shared);
        println!(
            "cargo:warning=[{module}] {}/{} assertions en Rust natif, {} fonction(s) à écrire à la main, {} ignorée(s)",
            c.compiled,
            c.total,
            c.hooks.len(),
            c.skipped
        );
        if !quiet {
            for w in &c.warnings {
                println!("cargo:warning={w}");
            }
        }
        if !c.hooks.is_empty() {
            let mut ex = format!(
                "// À copier dans src/ext_hooks.rs : implémentations manuelles pour le module `{module}`.\n\
                 pub mod {module} {{\n    #![allow(unused)]\n    use std::borrow::Cow;\n    use roxmltree::Node;\n    use rust_decimal::Decimal;\n    use crate::runtime::DocIndex;\n"
            );
            for (sig, doc) in &c.hooks {
                ex.push_str(&format!("\n    /// {doc}\n    {sig} {{\n        todo!()\n    }}\n"));
            }
            ex.push_str("}\n");
            let p = hooks_dir.join(format!("{module}.rs"));
            fs::write(&p, ex).unwrap();
            println!(
                "cargo:warning=[{module}] {} fonction(s) à implémenter dans src/ext_hooks.rs (la compilation échouera tant qu'elles manquent) : modèle dans {}",
                c.hooks.len(),
                p.display()
            );
        }
        manual_total += c.hooks.len() + c.skipped;
        out.push_str(&c.code);
        registry.push_str(&format!(
            "    ({module:?}, {module}::validate, {module}::ASSERTS_COMPILED, {module}::ASSERTS_TOTAL),\n"
        ));
        let m = catalog::classify(&root, f, &schema);
        catalog.push_str(&format!(
            "    crate::catalog::Info {{ name: {module:?}, syntax: crate::catalog::Syntax::{}, variant: crate::catalog::Variant::{}, profile: {:?}, validate: {module}::validate }},\n",
            m.syntax, m.variant, m.profile
        ));
    }
    registry.push_str("];\n");
    catalog.push_str("];\n");
    out.push_str(&shared.code());
    out.push_str(&name_code_fn());
    out.push_str(&registry);
    out.push_str(&catalog);
    if !quiet {
        println!(
            "cargo:warning=[shared] {} fonctions partagées entre modules pour {} demandées ({} partageables)",
            shared.distinct(),
            shared.requested,
            shared.shared_requested
        );
    }
    fs::write(out_dir.join("generated_rules.rs"), out).unwrap();

    if strict && manual_total > 0 {
        panic!("SCH_STRICT=1 : {manual_total} élément(s) à traiter à la main (voir les warnings ci-dessus)");
    }
}
