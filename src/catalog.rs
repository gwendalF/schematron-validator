//! Catalogue des jeux de règles compilés, et sélection à l'exécution.
//!
//! Chaque jeu de règles (un `.sch`) est décrit par une [`Info`] : sa **syntaxe**
//! (UBL, CII, CDAR, Flux10), sa **variante** (voir [`Variant`]) et son **profil**.
//! Une [`Selection`] choisit des profils et un [`Level`], puis ne fait tourner sur un
//! document que les jeux de sa syntaxe : une facture UBL ne passe jamais par un jeu CII.
//!
//! ```no_run
//! use schematron_codegen::catalog::{Level, Selection};
//! let sel = Selection::new(["en16931_ubl", "peppol_en16931_ubl"]).unwrap().level(Level::Strict);
//! let xml = std::fs::read_to_string("facture.xml").unwrap();
//! let errors = sel.validate_str(&xml).unwrap();
//! ```

use roxmltree::Document;

use crate::runtime::ValidationError;

/// Syntaxe d'un document (et des règles qui le visent).
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash)]
pub enum Syntax {
    Ubl,
    Cii,
    Cdar,
    Flux10,
    /// Jeu de règles dont la syntaxe n'a pas pu être déduite : jamais sélectionné.
    Other,
}

impl Syntax {
    pub fn name(self) -> &'static str {
        match self {
            Syntax::Ubl => "ubl",
            Syntax::Cii => "cii",
            Syntax::Cdar => "cdar",
            Syntax::Flux10 => "flux10",
            Syntax::Other => "other",
        }
    }

    pub fn parse(s: &str) -> Option<Syntax> {
        [Syntax::Ubl, Syntax::Cii, Syntax::Cdar, Syntax::Flux10].into_iter().find(|x| x.name() == s.to_ascii_lowercase())
    }

    /// Syntaxe d'un document d'après son élément racine (nom local + espace de noms).
    pub fn detect(doc: &Document) -> Option<Syntax> {
        let r = doc.root_element();
        let t = r.tag_name();
        match (t.namespace(), t.name()) {
            (Some("urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"), "Invoice") => Some(Syntax::Ubl),
            (Some("urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2"), "CreditNote") => Some(Syntax::Ubl),
            (Some("urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100"), "CrossIndustryInvoice") => Some(Syntax::Cii),
            (Some("urn:un:unece:uncefact:data:standard:CrossDomainAcknowledgementAndResponse:100"), "CrossDomainAcknowledgementAndResponse") => {
                Some(Syntax::Cdar)
            }
            (None, "Report") => Some(Syntax::Flux10),
            _ => None,
        }
    }
}

/// Sévérité demandée. Les fichiers `*_WARNING.sch` de France_RFE contiennent les mêmes
/// règles que leur jumeau avec une sévérité adoucie : on prend l'un **ou** l'autre
/// (les cumuler signalerait chaque règle deux fois).
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash)]
pub enum Level {
    /// Jeux d'origine : ce qui est bloquant est `fatal`.
    Strict,
    /// Variantes `_WARNING` quand elles existent (sévérités adoucies).
    Lenient,
}

impl Level {
    pub fn parse(s: &str) -> Option<Level> {
        match s.to_ascii_lowercase().as_str() {
            "strict" => Some(Level::Strict),
            "lenient" => Some(Level::Lenient),
            _ => None,
        }
    }
}

/// Place d'un jeu de règles dans une paire `X.sch` / `X_WARNING.sch`.
#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash)]
pub enum Variant {
    /// Pas de jumeau : s'applique quel que soit le niveau.
    Only,
    /// A un jumeau `_WARNING` : s'applique au niveau `Strict`.
    Strict,
    /// C'est le jumeau `_WARNING` : s'applique au niveau `Lenient`.
    Lenient,
}

impl Variant {
    pub fn applies(self, level: Level) -> bool {
        matches!((self, level), (Variant::Only, _) | (Variant::Strict, Level::Strict) | (Variant::Lenient, Level::Lenient))
    }
}

/// Un jeu de règles compilé.
pub struct Info {
    /// Nom du module généré (`en16931_ubl`, `france_ubl_en16931_br_fr_flux2_schematron_ubl`…).
    pub name: &'static str,
    pub syntax: Syntax,
    pub variant: Variant,
    /// `peppol_en16931_ubl`, `fr/ubl/en16931`, `fr/facturx/basicwl`…
    pub profile: &'static str,
    pub validate: fn(&Document) -> Vec<ValidationError>,
}

/// Tous les jeux de règles compilés.
pub fn catalog() -> &'static [Info] {
    crate::generated::CATALOG
}

/// Profils disponibles (sans doublon, triés).
pub fn profiles() -> Vec<&'static str> {
    let mut v: Vec<_> = catalog().iter().map(|i| i.profile).collect();
    v.sort_unstable();
    v.dedup();
    v
}

/// Choix des profils, du niveau et (facultatif) de la syntaxe à valider.
#[derive(Clone, Debug)]
pub struct Selection {
    profiles: Vec<String>,
    level: Level,
    syntax: Option<Syntax>,
}

impl Selection {
    /// Profils à appliquer. On peut en donner de plusieurs syntaxes : seuls ceux de la
    /// syntaxe du document sont exécutés. Erreur si un profil est inconnu (faute de frappe,
    /// ou module non compilé : voir `SCH_DIRS`) ou si la liste est vide.
    pub fn new<I, S>(profiles: I) -> Result<Selection, String>
    where
        I: IntoIterator<Item = S>,
        S: AsRef<str>,
    {
        let profiles: Vec<String> = profiles.into_iter().map(|p| p.as_ref().to_string()).collect();
        if profiles.is_empty() {
            return Err("aucun profil demandé".into());
        }
        let known = self::profiles();
        if let Some(p) = profiles.iter().find(|p| !known.contains(&p.as_str())) {
            return Err(format!("profil inconnu : {p} (disponibles : {})", known.join(", ")));
        }
        Ok(Selection { profiles, level: Level::Strict, syntax: None })
    }

    /// `Strict` par défaut.
    pub fn level(mut self, level: Level) -> Selection {
        self.level = level;
        self
    }

    /// Impose la syntaxe au lieu de la déduire de la racine ; erreur si le document en a une autre.
    pub fn syntax(mut self, syntax: Syntax) -> Selection {
        self.syntax = Some(syntax);
        self
    }

    /// Jeux de règles exécutés pour un document de cette syntaxe.
    pub fn modules_for(&self, syntax: Syntax) -> Vec<&'static Info> {
        catalog()
            .iter()
            .filter(|i| i.syntax == syntax && i.variant.applies(self.level) && self.profiles.iter().any(|p| p == i.profile))
            .collect()
    }

    pub fn validate(&self, doc: &Document) -> Result<Vec<ValidationError>, String> {
        let detected = Syntax::detect(doc);
        let syntax = match (self.syntax, detected) {
            (Some(want), Some(got)) if want != got => {
                return Err(format!("syntaxe imposée {} mais le document est du {}", want.name(), got.name()));
            }
            (Some(want), _) => want,
            (None, Some(got)) => got,
            (None, None) => {
                let t = doc.root_element().tag_name();
                return Err(format!("syntaxe non reconnue (racine {:?}, espace de noms {:?})", t.name(), t.namespace()));
            }
        };
        let mods = self.modules_for(syntax);
        if mods.is_empty() {
            return Err(format!("aucun jeu de règles {} dans les profils demandés ({})", syntax.name(), self.profiles.join(", ")));
        }
        let mut out = Vec::new();
        for m in mods {
            out.extend((m.validate)(doc));
        }
        Ok(out)
    }

    /// Parse puis valide. `Err` si le XML est mal formé ou si la sélection ne s'applique pas.
    pub fn validate_str(&self, xml: &str) -> Result<Vec<ValidationError>, String> {
        let doc = Document::parse_with_options(xml, roxmltree::ParsingOptions { allow_dtd: false, ..Default::default() })
            .map_err(|e| e.to_string())?;
        self.validate(&doc)
    }
}
