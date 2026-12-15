//! Validation Schematron compilée en Rust natif (sans Java ni Saxon).
//!
//! Les fichiers `schematron/*.sch` sont transpilés par `build.rs` en modules
//! `generated::<nom>`. Exemple :
//!
//! ```no_run
//! let xml = std::fs::read_to_string("facture.xml").unwrap();
//! let errors = schematron_codegen::validate_str("en16931_ubl", &xml).unwrap();
//! ```

pub mod catalog;
pub mod runtime;

/// Implémentations manuelles des fonctions non traduites (voir build.rs).
pub mod ext_hooks;

pub mod generated {
    include!(concat!(env!("OUT_DIR"), "/generated_rules.rs"));
}

pub use runtime::ValidationError;

/// Fonction de validation d'un jeu de règles par nom de module.
pub fn ruleset(name: &str) -> Option<fn(&roxmltree::Document) -> Vec<ValidationError>> {
    generated::RULESETS.iter().find(|r| r.0 == name).map(|r| r.1)
}

/// Parse + valide. `Err` seulement si le XML est mal formé ou le jeu de règles inconnu.
pub fn validate_str(ruleset_name: &str, xml: &str) -> Result<Vec<ValidationError>, String> {
    let f = ruleset(ruleset_name).ok_or_else(|| format!("jeu de règles inconnu : {ruleset_name}"))?;
    let doc = roxmltree::Document::parse_with_options(
        xml,
        roxmltree::ParsingOptions { allow_dtd: false, ..Default::default() },
    )
    .map_err(|e| e.to_string())?;
    Ok(f(&doc))
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::borrow::Cow;

    fn fixture(name: &str) -> String {
        std::fs::read_to_string(concat!(env!("CARGO_MANIFEST_DIR"), "/tests/fixtures/").to_string() + name).unwrap()
    }

    fn ids(errs: &[ValidationError]) -> Vec<&'static str> {
        let mut v: Vec<_> = errs.iter().map(|e| e.id).collect();
        v.sort();
        v
    }

    #[test]
    fn test_schema_is_fully_transpiled() {
        assert_eq!(generated::test_peppol::ASSERTS_COMPILED, generated::test_peppol::ASSERTS_TOTAL);
        assert!(generated::test_peppol::UNSUPPORTED.is_empty());
    }

    #[test]
    fn valid_invoice_has_no_error() {
        let errs = validate_str("test_peppol", &fixture("test_valid.xml")).unwrap();
        assert!(errs.is_empty(), "{errs:#?}");
    }

    #[test]
    fn invalid_invoice_reports_each_rule() {
        let errs = validate_str("test_peppol", &fixture("test_invalid.xml")).unwrap();
        assert_eq!(
            ids(&errs),
            vec![
                "T-01", // ID vide (normalize-space)
                "T-03", // report : note trop longue
                "T-04", // somme des lignes ($lineSum) != total
                "T-05", // round() : 3 × 333.50 != 1000.555
                "T-06", // 3 décimales
                "T-07", // currencyID 'eur' ne matche pas ^[A-Z]{3}$
                "T-08", // 'eur' != devise du document
                "T-08", // 'EUR' != devise du document
            ]
        );
        let t05 = errs.iter().find(|e| e.id == "T-05").unwrap();
        assert_eq!(t05.location, "/Invoice[1]/InvoiceLine[1]");
        assert_eq!(t05.flag, "fatal");
    }

    #[test]
    fn official_examples_are_valid() {
        let dir = concat!(env!("CARGO_MANIFEST_DIR"), "/tests/fixtures/examples");
        for entry in std::fs::read_dir(dir).unwrap() {
            let path = entry.unwrap().path();
            let xml = std::fs::read_to_string(&path).unwrap();
            // Les exemples du dépôt CEN (en-*) ne visent que EN16931 (certains ont
            // des numéros fictifs refusés par Peppol) ; ceux d'OpenPEPPOL visent les deux.
            let name = path.file_name().unwrap().to_string_lossy().to_string();
            let sets: &[&str] =
                if name.starts_with("en-") { &["en16931_ubl"] } else { &["en16931_ubl", "peppol_en16931_ubl"] };
            for &rs in sets {
                let errs = validate_str(rs, &xml).unwrap();
                let fatal: Vec<_> = errs.iter().filter(|e| e.is_fatal()).collect();
                // sales-order-example.xml n'est pas une facture : on ne l'impose pas
                if !path.ends_with("sales-order-example.xml") {
                    assert!(fatal.is_empty(), "{}: {rs}: {fatal:#?}", path.display());
                }
            }
        }
    }

    #[test]
    fn runtime_helpers() {
        use runtime::*;
        let xml = r#"<a xmlns:c="urn:c"><c:b currencyID="EUR"> 12.50 </c:b><c:b>  x  y </c:b></a>"#;
        let doc = roxmltree::Document::parse(xml).unwrap();
        let a = doc.root_element();
        let b = child(a, "urn:c", "b");
        assert_eq!(attr(b.unwrap(), "currencyID"), Some("EUR"));
        assert_eq!(as_dec(b), Some(Decimal::new(1250, 2)));
        assert_eq!(children_iter(a, "urn:c", "b").count(), 2);
        assert!(matches!(normalize_space("a b"), Cow::Borrowed(_)));
        assert_eq!(normalize_space("  x  y "), "x y");
        assert_eq!(sum_decimals(children_iter(a, "urn:c", "b")), Decimal::new(1250, 2));
        // fn:round arrondit les .5 vers +∞
        assert_eq!(round(Some(Decimal::new(25, 1))), Some(Decimal::from(3)));
        assert_eq!(round(Some(Decimal::new(-25, 1))), Some(Decimal::from(-2)));
        assert_eq!(substring(Cow::Borrowed("12345"), Some(Decimal::new(15, 1)), Some(Some(Decimal::new(26, 1)))), "234");
        assert_eq!(substring_after(Cow::Borrowed("10.555"), "."), "555");
    }
}
