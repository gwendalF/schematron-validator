package rules

import rt "schvalid/schrt"

// NewSelection choisit des profils (voir Profiles) parmi tous les jeux de règles générés.
// Exemple, validation Peppol BIS 3 d'une facture UBL, sévérités d'origine :
//
//	sel, err := rules.NewSelection([]string{"en16931_ubl", "peppol_en16931_ubl"})
//	errs, err := sel.ValidateBytes(xml)
//
// On peut donner des profils de plusieurs syntaxes : seuls ceux de la syntaxe du document
// s'exécutent. rt.WithLevel(rt.LevelLenient) prend les variantes _WARNING de France_RFE.
func NewSelection(profiles []string, opts ...rt.Option) (*rt.Selection, error) {
	return rt.NewSelection(Catalog, profiles, opts...)
}

// Profiles liste les profils disponibles.
func Profiles() []string { return rt.Profiles(Catalog) }
