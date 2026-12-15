//! Non-régression France_RFE : comparaison avec les résultats de Saxon-HE sur les
//! XSLT officiels (tests/fixtures/france/saxon_refs.json).
//! Nécessite `SCH_DIRS=france` à la compilation (sinon le test est sauté).

use std::collections::HashMap;
use std::path::Path;

use schematron_codegen::catalog::{self, Level, Selection, Syntax, Variant};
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

fn pkg_of(module: &str) -> String {
    module.trim_start_matches("france_").replace('_', "").replace("schematron", "")
}

/// Pour chaque profil France et chaque niveau, `Selection` rend exactement l'union des
/// résultats de Saxon sur les jeux de règles du profil (variantes `_WARNING` comprises),
/// et ne laisse passer aucun jeu d'une autre syntaxe.
#[test]
fn selection_matches_saxon_per_profile_and_level() {
    let infos: Vec<_> = catalog::catalog().iter().filter(|i| i.profile.starts_with("fr/")).collect();
    if infos.is_empty() {
        eprintln!("modules France non compilés : relancer avec SCH_DIRS=france");
        return;
    }
    let dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("tests/fixtures/france");
    let refs = parse_refs(&std::fs::read_to_string(dir.join("saxon_refs.json")).unwrap());
    let mut profiles: Vec<&str> = infos.iter().map(|i| i.profile).collect();
    profiles.sort();
    profiles.dedup();
    let (mut n, mut fails) = (0, vec![]);
    for profile in profiles {
        for level in [Level::Strict, Level::Lenient] {
            let mods: Vec<_> = infos.iter().filter(|i| i.profile == profile && i.variant.applies(level)).collect();
            if mods.iter().any(|m| !refs.contains_key(&pkg_of(m.name))) {
                continue; // pas de référence Saxon pour ce profil (ex. Flux10)
            }
            let sel = Selection::new([profile]).unwrap().level(level);
            let files: Vec<&String> = refs[&pkg_of(mods[0].name)].keys().collect();
            for file in files {
                let mut want: Vec<String> = mods.iter().flat_map(|m| refs[&pkg_of(m.name)][file].clone()).collect();
                want.sort();
                let xml = std::fs::read_to_string(dir.join(file)).unwrap();
                let xml = xml.trim_start_matches('\u{feff}');
                let got = sel.validate_str(xml).unwrap();
                let mut got: Vec<String> = got.iter().map(|e| e.id.to_string()).collect();
                got.sort();
                if got != want {
                    fails.push(format!("{profile} {level:?} {file}: selection {got:?} saxon {want:?}"));
                }
                n += 1;
            }
        }
    }
    eprintln!("{n} comparaisons profil x niveau, {} différences", fails.len());
    assert!(n > 0 && fails.is_empty(), "{:#?}", fails);
}

/// Sur les mêmes règles, `Lenient` ne peut que baisser la sévérité : mêmes identifiants,
/// jamais plus de `fatal` que `Strict`.
#[test]
fn lenient_only_softens_severity() {
    let infos: Vec<_> = catalog::catalog().iter().filter(|i| i.variant == Variant::Lenient).collect();
    if infos.is_empty() {
        return;
    }
    let dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("tests/fixtures/france");
    let refs = parse_refs(&std::fs::read_to_string(dir.join("saxon_refs.json")).unwrap());
    for l in infos {
        let file = refs[&pkg_of(l.name)].keys().next().unwrap().clone();
        let xml = std::fs::read_to_string(dir.join(&file)).unwrap();
        let xml = xml.trim_start_matches('\u{feff}');
        let run = |lv| Selection::new([l.profile]).unwrap().level(lv).validate_str(xml).unwrap();
        let (s, w) = (run(Level::Strict), run(Level::Lenient));
        let ids = |v: &[schematron_codegen::ValidationError]| {
            let mut x: Vec<_> = v.iter().map(|e| e.id).collect();
            x.sort();
            x
        };
        // le jeu de base du profil (EN16931…) est identique aux deux niveaux ; seules les sévérités BR-FR changent
        assert_eq!(ids(&s), ids(&w), "{} {file}", l.profile);
        assert!(w.iter().filter(|e| e.is_fatal()).count() <= s.iter().filter(|e| e.is_fatal()).count(), "{} {file}", l.profile);
    }
}

#[test]
fn france_documents_get_only_their_syntax() {
    if !catalog::catalog().iter().any(|i| i.profile.starts_with("fr/")) {
        return;
    }
    let dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("tests/fixtures/france");
    let all: Vec<&str> = catalog::profiles().into_iter().filter(|p| p.starts_with("fr/")).collect();
    for (file, want) in [
        ("UBL/EN16931/UC13_AUTOF202600028_EN16931_UBL_Commentee.xml", Syntax::Ubl),
        ("CII/EN16931/UC13_AUTOF202600028_EN16931_CII_Commentee.xml", Syntax::Cii),
        ("CDAR/UC1_F202500003_01-CDV-200_Deposee.xml", Syntax::Cdar),
    ] {
        let Ok(xml) = std::fs::read_to_string(dir.join(file)) else { continue };
        let xml = xml.trim_start_matches('\u{feff}');
        let doc = roxmltree::Document::parse(xml).unwrap();
        assert_eq!(Syntax::detect(&doc), Some(want), "{file}");
        let sel = Selection::new(all.clone()).unwrap();
        assert!(sel.modules_for(want).iter().all(|m| m.syntax == want));
        assert!(sel.validate(&doc).is_ok(), "{file}");
    }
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
