// Code généré par scripts/gen_go.sh — catalogue des jeux de règles (voir select.go).
package rules

import (
	"schvalid/rules/en16931ubl"
	"schvalid/rules/fr"
	"schvalid/rules/peppolen16931ubl"
	"schvalid/rules/testpeppol"
	rt "schvalid/schrt"
)

// Catalog : tous les jeux de règles générés, avec leur syntaxe, variante et profil.
var Catalog = append([]rt.RuleSet{
	{Name: "en16931_ubl", Syntax: rt.Ubl, Variant: rt.VariantOnly, Profile: "en16931_ubl", Validate: en16931ubl.Validate},
	{Name: "peppol_en16931_ubl", Syntax: rt.Ubl, Variant: rt.VariantOnly, Profile: "peppol_en16931_ubl", Validate: peppolen16931ubl.Validate},
	{Name: "test_peppol", Syntax: rt.Ubl, Variant: rt.VariantOnly, Profile: "test_peppol", Validate: testpeppol.Validate},
}, fr.Catalog...)
