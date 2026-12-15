//! CLI + serveur HTTP minimal (std uniquement) autour des validateurs générés.
//!
//! Usage :
//!   schval list
//!   schval validate <ruleset> <fichier.xml>...     # une ligne JSON par fichier
//!   schval serve <ruleset> [addr]                   # POST / avec le XML en corps
//!   schval profiles                                 # profils, syntaxes et variantes disponibles
//!   schval check --profiles p1,p2 [--level strict|lenient] [--syntax ubl|cii|cdar|flux10] <fichier.xml>...
//!                                                   # sélection à l'exécution : seuls les jeux de la
//!                                                   # syntaxe du document (déduite de la racine) tournent
//!   schval bench <ruleset> <iterations> <fichier.xml>...  # µs/doc (parse + validation), processus chaud
//!
//! `<ruleset>` peut combiner plusieurs jeux avec `+` (ex. `en16931_ubl+peppol_en16931_ubl`,
//! ce qui correspond à une validation Peppol BIS 3 complète).
//!
//! Le mode `validate` sert au benchmark « un processus par facture » ;
//! le mode `serve` au benchmark « serveur chaud ».

use std::io::{BufRead, BufReader, Read, Write};
use std::net::{TcpListener, TcpStream};

use schematron_codegen::catalog::{self, Level, Selection, Syntax};
use schematron_codegen::{generated::RULESETS, ValidationError};

type Validator = fn(&roxmltree::Document) -> Vec<ValidationError>;

/// Résout `a+b+c` en liste de validateurs.
fn resolve(spec: &str) -> Vec<Validator> {
    spec.split('+')
        .map(|name| {
            schematron_codegen::ruleset(name).unwrap_or_else(|| {
                eprintln!("jeu de règles inconnu : {name}");
                std::process::exit(2)
            })
        })
        .collect()
}

fn json_escape(s: &str, out: &mut String) {
    out.push('"');
    for c in s.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if (c as u32) < 0x20 => out.push_str(&format!("\\u{:04x}", c as u32)),
            c => out.push(c),
        }
    }
    out.push('"');
}

fn to_json(file: Option<&str>, res: &Result<Vec<ValidationError>, String>) -> String {
    let mut out = String::from("{");
    if let Some(f) = file {
        out.push_str("\"file\":");
        json_escape(f, &mut out);
        out.push(',');
    }
    match res {
        Err(e) => {
            out.push_str("\"error\":");
            json_escape(e, &mut out);
        }
        Ok(errs) => {
            let fatal = errs.iter().filter(|e| e.is_fatal()).count();
            out.push_str(&format!("\"valid\":{},\"fatal\":{},\"errors\":[", fatal == 0, fatal));
            for (i, e) in errs.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                out.push_str("{\"id\":");
                json_escape(e.id, &mut out);
                out.push_str(",\"flag\":");
                json_escape(e.flag, &mut out);
                out.push_str(",\"location\":");
                json_escape(&e.location, &mut out);
                out.push_str(",\"message\":");
                json_escape(e.message, &mut out);
                out.push('}');
            }
            out.push(']');
        }
    }
    out.push('}');
    out
}

fn validate(fs: &[Validator], xml: &str) -> Result<Vec<ValidationError>, String> {
    let doc = roxmltree::Document::parse(xml).map_err(|e| e.to_string())?;
    let mut out = Vec::new();
    for f in fs {
        out.extend(f(&doc));
    }
    Ok(out)
}

fn handle(mut stream: TcpStream, f: &[Validator]) -> std::io::Result<()> {
    stream.set_nodelay(true)?;
    let mut reader = BufReader::new(stream.try_clone()?);
    let mut body = Vec::new();
    loop {
        // keep-alive : plusieurs requêtes par connexion
        let mut line = String::new();
        if reader.read_line(&mut line)? == 0 {
            return Ok(());
        }
        let mut len = 0usize;
        loop {
            let mut h = String::new();
            if reader.read_line(&mut h)? == 0 {
                return Ok(());
            }
            let h = h.trim_end();
            if h.is_empty() {
                break;
            }
            if let Some((k, v)) = h.split_once(':') {
                if k.eq_ignore_ascii_case("content-length") {
                    len = v.trim().parse().unwrap_or(0);
                }
            }
        }
        body.resize(len, 0);
        reader.read_exact(&mut body)?;
        let res = match std::str::from_utf8(&body) {
            Ok(xml) => validate(f, xml),
            Err(e) => Err(e.to_string()),
        };
        let json = to_json(None, &res);
        write!(
            stream,
            "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: {}\r\n\r\n{}",
            json.len(),
            json
        )?;
    }
}

fn check(args: &[String]) -> ! {
    let die = |m: String| -> ! {
        eprintln!("{m}");
        std::process::exit(2)
    };
    let (mut profiles, mut level, mut syntax, mut files) = (None, Level::Strict, None, vec![]);
    let mut it = args.iter();
    while let Some(a) = it.next() {
        let mut val = |flag: &str| it.next().cloned().unwrap_or_else(|| die(format!("{flag} attend une valeur")));
        match a.as_str() {
            "--profiles" => profiles = Some(val("--profiles")),
            "--level" => {
                let v = val("--level");
                level = Level::parse(&v).unwrap_or_else(|| die(format!("niveau inconnu : {v} (strict|lenient)")));
            }
            "--syntax" => {
                let v = val("--syntax");
                syntax = Some(Syntax::parse(&v).unwrap_or_else(|| die(format!("syntaxe inconnue : {v} (ubl|cii|cdar|flux10)"))));
            }
            f if f.starts_with("--") => die(format!("option inconnue : {f}")),
            f => files.push(f.to_string()),
        }
    }
    let profiles = profiles.unwrap_or_else(|| die("usage : schval check --profiles p1,p2 [--level strict|lenient] [--syntax s] fichier.xml...".into()));
    let mut sel = Selection::new(profiles.split(',')).unwrap_or_else(|e| die(e)).level(level);
    if let Some(s) = syntax {
        sel = sel.syntax(s);
    }
    let mut any_invalid = false;
    let out = std::io::stdout();
    let mut out = out.lock();
    for path in &files {
        let res = std::fs::read_to_string(path).map_err(|e| e.to_string()).and_then(|xml| sel.validate_str(&xml));
        any_invalid |= !matches!(&res, Ok(errs) if errs.iter().all(|e| !e.is_fatal()));
        writeln!(out, "{}", to_json(Some(path), &res)).unwrap();
    }
    std::process::exit(if any_invalid { 1 } else { 0 })
}

fn main() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    match args.first().map(String::as_str) {
        Some("list") => {
            for (name, _, compiled, total) in RULESETS {
                println!("{name}\t{compiled}/{total} assertions natives");
            }
        }
        Some("profiles") => {
            for p in catalog::profiles() {
                let mods: Vec<_> = catalog::catalog().iter().filter(|i| i.profile == p).collect();
                let mut syn: Vec<_> = mods.iter().map(|i| i.syntax.name()).collect();
                syn.dedup();
                let lenient = mods.iter().any(|i| i.variant == catalog::Variant::Lenient);
                println!("{p}\t{}\t{} jeu(x){}", syn.join("+"), mods.iter().filter(|i| i.variant != catalog::Variant::Lenient).count(), if lenient { ", variante lenient" } else { "" });
            }
        }
        Some("check") => check(&args[1..]),
        Some("validate") if args.len() >= 3 => {
            let f = &resolve(&args[1]);
            let mut any_invalid = false;
            let stdout = std::io::stdout();
            let mut lock = stdout.lock();
            for path in &args[2..] {
                let res = std::fs::read_to_string(path).map_err(|e| e.to_string()).and_then(|xml| validate(f, &xml));
                any_invalid |= !matches!(&res, Ok(errs) if errs.iter().all(|e| !e.is_fatal()));
                writeln!(lock, "{}", to_json(Some(path), &res)).unwrap();
            }
            std::process::exit(if any_invalid { 1 } else { 0 });
        }
        Some("serve") if args.len() >= 2 => {
            let f: &'static [Validator] = Box::leak(resolve(&args[1]).into_boxed_slice());
            let addr = args.get(2).map(String::as_str).unwrap_or("127.0.0.1:8088");
            let listener = TcpListener::bind(addr).expect("bind");
            eprintln!("schval: écoute sur http://{addr} ({})", args[1]);
            for stream in listener.incoming().flatten() {
                std::thread::spawn(move || {
                    let _ = handle(stream, f);
                });
            }
        }
        Some("bench") if args.len() >= 4 => {
            let f = &resolve(&args[1]);
            let iters: u32 = args[2].parse().expect("itérations");
            for path in &args[3..] {
                let xml = std::fs::read_to_string(path).unwrap();
                let mut n = 0usize;
                for _ in 0..iters.min(50) {
                    n += validate(f, &xml).map(|e| e.len()).unwrap_or(0); // chauffe
                }
                let t0 = std::time::Instant::now();
                for _ in 0..iters {
                    n += std::hint::black_box(validate(f, std::hint::black_box(&xml))).map(|e| e.len()).unwrap_or(0);
                }
                let us = t0.elapsed().as_secs_f64() * 1e6 / iters as f64;
                println!("{{\"file\":\"{path}\",\"us_per_doc\":{us:.2},\"_\":{}}}", n % 2);
            }
        }
        _ => {
            eprintln!("usage:\n  schval list\n  schval profiles\n  schval check --profiles p1,p2 [--level strict|lenient] [--syntax ubl|cii|cdar|flux10] <fichier.xml>...\n  schval validate <ruleset> <fichier.xml>...\n  schval serve <ruleset> [addr]\n  schval bench <ruleset> <iterations> <fichier.xml>...");
            std::process::exit(2);
        }
    }
}
