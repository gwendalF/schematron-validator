//! Métadonnées d'un jeu de règles (syntaxe, variante, profil), partagées par `build.rs`
//! (Rust) et `sch2go -meta` (Go) pour que les deux catalogues disent la même chose.
//!
//! - **syntaxe** : déduite des espaces de noms déclarés par le `.sch` (UBL, CII, CDAR) ou,
//!   sans espace de noms, de l'élément racine visé par les règles (Flux10).
//! - **variante** : les fichiers `*_WARNING.sch` de France_RFE portent les *mêmes* règles
//!   que leur jumeau sans suffixe, avec une sévérité adoucie. Ce sont deux versions
//!   alternatives d'un même contrôle (jamais à cumuler) :
//!   `Strict` = le jumeau sans suffixe, `Lenient` = le `_WARNING`, `Only` = pas de jumeau.
//! - **profil** : nom stable pour choisir les jeux de règles (`peppol_en16931_ubl`,
//!   `fr/ubl/en16931`, `fr/facturx/basicwl`…), déduit du chemin sous `schematron/`.

use std::path::Path;

use crate::schematron::Schema;

pub struct Meta {
    /// Nom d'une variante de `catalog::Syntax` : Ubl, Cii, Cdar, Flux10, Other.
    pub syntax: &'static str,
    /// Nom d'une variante de `catalog::Variant` : Only, Strict, Lenient.
    pub variant: &'static str,
    pub profile: String,
}

fn stem(f: &Path) -> String {
    f.file_stem().unwrap().to_string_lossy().to_string()
}

pub fn classify(root: &Path, f: &Path, schema: &Schema) -> Meta {
    let uris: Vec<&str> = schema.namespaces.iter().map(|(_, u)| u.as_str()).collect();
    let has = |needle: &str| uris.iter().any(|u| u.contains(needle));
    let syntax = if has("CrossIndustryInvoice") {
        "Cii"
    } else if has("CrossDomainAcknowledgementAndResponse") {
        "Cdar"
    } else if has("ubl:schema:xsd:Invoice-2") || has("ubl:schema:xsd:CreditNote-2") {
        "Ubl"
    } else if schema.patterns.iter().flat_map(|p| &p.rules).any(|r| r.context.starts_with("/Report")) {
        "Flux10"
    } else {
        "Other"
    };

    let st = stem(f);
    let variant = if st.to_lowercase().ends_with("_warning") {
        "Lenient"
    } else if f.with_file_name(format!("{st}_WARNING.sch")).exists() {
        "Strict"
    } else {
        "Only"
    };

    let rel = f.strip_prefix(root).unwrap_or(f);
    let dirs: Vec<String> = rel
        .parent()
        .into_iter()
        .flat_map(|p| p.components())
        .map(|c| c.as_os_str().to_string_lossy().to_lowercase())
        .filter(|c| c != "schematron")
        .map(|c| if c == "france" { "fr".to_string() } else { c.replace("factur-x", "facturx") })
        .collect();
    let profile = if dirs.is_empty() {
        st.to_lowercase()
    } else {
        let mut d = dirs;
        if d[0] != "fr" {
            d.insert(0, "fr".to_string());
        }
        d.join("/")
    };
    Meta { syntax, variant, profile }
}
