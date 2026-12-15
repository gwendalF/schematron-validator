//! Implémentations manuelles des fonctions / règles que le générateur ne sait pas
//! traduire. Pour chaque module concerné, `build.rs` écrit un modèle dans
//! `$OUT_DIR/hooks/<module>.rs` et la compilation échoue tant que le module
//! correspondant n'existe pas ici. Exemple :
//!
//! ```ignore
//! pub mod mon_module {
//!     use std::borrow::Cow;
//!     use crate::runtime::DocIndex;
//!
//!     /// xsl:function custom:is-valid-vat-rate
//!     pub fn ext_custom_is_valid_vat_rate<'a, 'i: 'a>(ix: &'a DocIndex, rate: Cow<'a, str>) -> bool {
//!         matches!(&*rate, "0" | "5.5" | "10" | "20")
//!     }
//! }
//! ```
