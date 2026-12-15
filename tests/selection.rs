//! Sélection à l'exécution des jeux de règles (profils, niveau, syntaxe).
//! Les cas France (variantes `_WARNING`, CII, CDAR) sont dans `tests/france.rs`
//! (compilation avec `SCH_DIRS=france`).

use schematron_codegen::catalog::{self, Level, Selection, Syntax, Variant};

fn fixture(name: &str) -> String {
    std::fs::read_to_string(concat!(env!("CARGO_MANIFEST_DIR"), "/tests/fixtures/").to_string() + name).unwrap()
}

fn ids(errs: &[schematron_codegen::ValidationError]) -> Vec<&'static str> {
    let mut v: Vec<_> = errs.iter().map(|e| e.id).collect();
    v.sort();
    v
}

#[test]
fn selection_equals_direct_ruleset() {
    let xml = fixture("test_invalid.xml");
    let direct = schematron_codegen::validate_str("test_peppol", &xml).unwrap();
    let sel = Selection::new(["test_peppol"]).unwrap().validate_str(&xml).unwrap();
    assert!(!direct.is_empty());
    assert_eq!(ids(&sel), ids(&direct));
}

#[test]
fn several_profiles_run_together() {
    let xml = fixture("examples/base-example.xml");
    let mut direct = schematron_codegen::validate_str("en16931_ubl", &xml).unwrap();
    direct.extend(schematron_codegen::validate_str("peppol_en16931_ubl", &xml).unwrap());
    let sel = Selection::new(["en16931_ubl", "peppol_en16931_ubl"]).unwrap().validate_str(&xml).unwrap();
    assert_eq!(ids(&sel), ids(&direct));
}

#[test]
fn syntax_is_detected_from_root() {
    let src = fixture("examples/base-example.xml");
    let ubl = roxmltree::Document::parse(&src).unwrap();
    assert_eq!(Syntax::detect(&ubl), Some(Syntax::Ubl));
    let cii = roxmltree::Document::parse(
        r#"<rsm:CrossIndustryInvoice xmlns:rsm="urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100"/>"#,
    )
    .unwrap();
    assert_eq!(Syntax::detect(&cii), Some(Syntax::Cii));
    let cdar = roxmltree::Document::parse(
        r#"<rsm:CrossDomainAcknowledgementAndResponse xmlns:rsm="urn:un:unece:uncefact:data:standard:CrossDomainAcknowledgementAndResponse:100"/>"#,
    )
    .unwrap();
    assert_eq!(Syntax::detect(&cdar), Some(Syntax::Cdar));
    assert_eq!(Syntax::detect(&roxmltree::Document::parse("<Report/>").unwrap()), Some(Syntax::Flux10));
    assert_eq!(Syntax::detect(&roxmltree::Document::parse("<Report xmlns='urn:x'/>").unwrap()), None);
}

#[test]
fn rules_of_another_syntax_never_run() {
    let cii = r#"<rsm:CrossIndustryInvoice xmlns:rsm="urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100"/>"#;
    let err = Selection::new(["en16931_ubl"]).unwrap().validate_str(cii).unwrap_err();
    assert!(err.contains("aucun jeu de règles cii"), "{err}");
}

#[test]
fn forced_syntax_must_match_document() {
    let xml = fixture("examples/base-example.xml");
    let sel = Selection::new(["en16931_ubl"]).unwrap();
    assert!(sel.clone().syntax(Syntax::Ubl).validate_str(&xml).is_ok());
    let err = sel.syntax(Syntax::Cii).validate_str(&xml).unwrap_err();
    assert!(err.contains("syntaxe imposée"), "{err}");
}

#[test]
fn bad_input_is_an_error_not_a_pass() {
    assert!(Selection::new(["nope"]).unwrap_err().contains("profil inconnu"));
    assert!(Selection::new(Vec::<String>::new()).is_err());
    let sel = Selection::new(["en16931_ubl"]).unwrap();
    assert!(sel.validate_str("<a/>").unwrap_err().contains("syntaxe non reconnue"));
    assert!(sel.validate_str("<a>").is_err());
}

#[test]
fn variants_follow_level() {
    for l in [Level::Strict, Level::Lenient] {
        assert!(Variant::Only.applies(l));
    }
    assert!(Variant::Strict.applies(Level::Strict) && !Variant::Strict.applies(Level::Lenient));
    assert!(Variant::Lenient.applies(Level::Lenient) && !Variant::Lenient.applies(Level::Strict));
}

#[test]
fn catalog_is_consistent() {
    let c = catalog::catalog();
    assert!(c.iter().any(|i| i.profile == "peppol_en16931_ubl" && i.syntax == Syntax::Ubl && i.variant == Variant::Only));
    assert!(c.iter().all(|i| i.syntax != Syntax::Other), "syntaxe non déduite : {:?}", c.iter().filter(|i| i.syntax == Syntax::Other).map(|i| i.name).collect::<Vec<_>>());
    // une variante Lenient n'existe qu'avec son jumeau Strict dans le même profil
    for l in c.iter().filter(|i| i.variant == Variant::Lenient) {
        assert!(c.iter().any(|s| s.variant == Variant::Strict && s.profile == l.profile && s.syntax == l.syntax), "{}", l.name);
    }
}
