//! Non-régression France_RFE : comparaison avec les résultats de Saxon-HE sur les
//! XSLT officiels (tests/fixtures/france/saxon_refs.json).
//! Nécessite `SCH_DIRS=france` à la compilation (sinon le test est sauté).

use std::collections::HashMap;
use std::path::Path;

use schematron_codegen::generated::RULESETS;

/// Nom de paquet Go (référence) -> nom de module Rust.
fn rust_module(pkg: &str) -> Option<&'static str> {
    RULESETS.iter().map(|r| r.0).find(|m| {
        m.starts_with("france_") && m.trim_start_matches("france_").replace('_', "").replace("schematron", "") == pkg
    })
}

#[test]
fn france_rfe_against_saxon() {
    let dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("tests/fixtures/france");
    let refs: HashMap<String, HashMap<String, Vec<String>>> =
        parse_refs(&std::fs::read_to_string(dir.join("saxon_refs.json")).unwrap());
    let (mut n, mut fails, mut missing) = (0, vec![], 0);
    for (pkg, files) in &refs {
        let Some(module) = rust_module(pkg) else {
            missing += 1;
            continue;
        };
        let f = schematron_codegen::ruleset(module).unwrap();
        for (file, want) in files {
            let xml = std::fs::read_to_string(dir.join(file)).unwrap();
            let xml = xml.trim_start_matches('\u{feff}');
            let doc = roxmltree::Document::parse(xml).unwrap();
            let mut got: Vec<&str> = f(&doc).iter().map(|e| e.id).collect();
            got.sort();
            if got != *want {
                fails.push(format!("{module} / {file}: rust {got:?} saxon {want:?}"));
            }
            n += 1;
        }
    }
    if RULESETS.iter().all(|r| !r.0.starts_with("france_")) {
        eprintln!("modules France non compilés : relancer avec SCH_DIRS=france");
        return;
    }
    assert!(n > 0, "aucune comparaison : correspondance des noms de modules cassée ?");
    eprintln!("{n} comparaisons avec Saxon, {} différences ({missing} modules non compilés)", fails.len());
    assert!(fails.is_empty(), "{:#?}", fails);
}

/// Mini-parseur JSON pour {"pkg": {"fichier": ["id", ...]}} (évite une dépendance serde).
fn parse_refs(s: &str) -> HashMap<String, HashMap<String, Vec<String>>> {
    let mut out: HashMap<String, HashMap<String, Vec<String>>> = HashMap::new();
    let toks: Vec<String> = {
        let mut v = vec![];
        let mut it = s.chars().peekable();
        while let Some(c) = it.next() {
            match c {
                '"' => {
                    let mut t = String::new();
                    while let Some(c) = it.next() {
                        match c {
                            '\\' => t.push(it.next().unwrap()),
                            '"' => break,
                            c => t.push(c),
                        }
                    }
                    v.push(format!("s{t}"));
                }
                '{' | '}' | '[' | ']' => v.push(c.to_string()),
                _ => {}
            }
        }
        v
    };
    let mut i = 1; // après le '{' racine
    while i < toks.len() && toks[i] != "}" {
        let pkg = toks[i][1..].to_string();
        i += 2; // nom + '{'
        let mut files = HashMap::new();
        while toks[i] != "}" {
            let file = toks[i][1..].to_string();
            i += 2; // nom + '['
            let mut ids = vec![];
            while toks[i] != "]" {
                ids.push(toks[i][1..].to_string());
                i += 1;
            }
            i += 1;
            files.insert(file, ids);
        }
        i += 1;
        out.insert(pkg, files);
    }
    out
}
