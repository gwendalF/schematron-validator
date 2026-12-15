//! Rejoue les tests unitaires officiels OpenPEPPOL (`rules/unit-UBL-*`).
//!
//! Chaque `<test>` contient une facture et des attentes :
//! `<success>ID</success>` (la règle ne doit pas se déclencher),
//! `<error>ID</error>` / `<warning>ID</warning>` (elle doit se déclencher).
//! Une validation Peppol = règles EN16931 + règles Peppol.

use std::collections::HashSet;
use std::path::Path;

use schematron_codegen::generated::{en16931_ubl, peppol_en16931_ubl};

const VEFA: &str = "http://difi.no/xsd/vefa/validator/1.0";

#[test]
fn peppol_official_unit_tests() {
    let dir = Path::new(env!("CARGO_MANIFEST_DIR")).join("tests/fixtures/peppol-unit");
    let mut files: Vec<_> = std::fs::read_dir(&dir).unwrap().map(|e| e.unwrap().path()).collect();
    files.sort();

    let (mut checks, mut failures) = (0, Vec::new());
    for path in files {
        let src = std::fs::read_to_string(&path).unwrap();
        let set = roxmltree::Document::parse(&src).unwrap();
        for test in set.root_element().children().filter(|n| n.has_tag_name((VEFA, "test"))) {
            let Some(doc_el) = test.children().find(|n| n.is_element() && n.tag_name().namespace() != Some(VEFA)) else {
                continue;
            };
            // On re-parse le sous-arbre comme un document autonome (zero-copy : simple tranche du source).
            let xml = &src[doc_el.range()];
            let Ok(doc) = roxmltree::Document::parse(xml) else { continue };
            let fired: HashSet<&str> =
                en16931_ubl::validate(&doc).iter().chain(peppol_en16931_ubl::validate(&doc).iter()).map(|e| e.id).collect();

            let Some(asserts) = test.children().find(|n| n.has_tag_name((VEFA, "assert"))) else { continue };
            for exp in asserts.children().filter(|n| n.is_element()) {
                let id = exp.text().unwrap_or("").trim();
                let should_fire = match exp.tag_name().name() {
                    "success" => false,
                    "error" | "warning" => true,
                    _ => continue,
                };
                checks += 1;
                if fired.contains(id) != should_fire {
                    failures.push(format!(
                        "{} (ligne {}) : {id} attendu {}",
                        path.file_name().unwrap().to_string_lossy(),
                        set.text_pos_at(doc_el.range().start).row,
                        if should_fire { "déclenché" } else { "non déclenché" }
                    ));
                }
            }
        }
    }
    eprintln!("{} vérifications, {} échecs", checks, failures.len());
    for f in &failures {
        eprintln!("  {f}");
    }
    assert!(checks > 500, "fixtures manquantes ?");
    assert!(failures.is_empty(), "{} attentes Peppol non respectées", failures.len());
}
