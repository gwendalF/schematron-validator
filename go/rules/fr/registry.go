// Code généré par scripts/gen_go.sh — registre des validateurs France_RFE.
package fr

import (
	"schvalid/rules/fr/cdarbrfrcdvcdar"
	"schvalid/rules/fr/cdarbrfrcdvcdarwarning"
	"schvalid/rules/fr/ciien16931brfrflux2cii"
	"schvalid/rules/fr/ciien16931brfrflux2ciiwarning"
	"schvalid/rules/fr/ciien16931en16931ciivalidationpreprocessed"
	"schvalid/rules/fr/ciiextendedctcfrbrfrflux2cii"
	"schvalid/rules/fr/ciiextendedctcfrbrfrflux2ciiwarning"
	"schvalid/rules/fr/ciiextendedctcfrextendedctcfrcii"
	"schvalid/rules/fr/facturxbasicwlbrfrflux2cii"
	"schvalid/rules/fr/facturxbasicwlbrfrflux2ciiwarning"
	"schvalid/rules/fr/facturxbasicwlfacturxbasicwl"
	"schvalid/rules/fr/facturxen16931brfrflux2cii"
	"schvalid/rules/fr/facturxen16931brfrflux2ciiwarning"
	"schvalid/rules/fr/facturxen16931facturxen16931"
	"schvalid/rules/fr/facturxextendedbrfrflux2cii"
	"schvalid/rules/fr/facturxextendedbrfrflux2ciiwarning"
	"schvalid/rules/fr/facturxextendedfacturxextended"
	"schvalid/rules/fr/flux10flux10"
	"schvalid/rules/fr/ublen16931brfrflux2ubl"
	"schvalid/rules/fr/ublen16931brfrflux2ublwarning"
	"schvalid/rules/fr/ublen16931en16931ublvalidationpreprocessed"
	"schvalid/rules/fr/ublextendedctcfrbrfrflux2ubl"
	"schvalid/rules/fr/ublextendedctcfrbrfrflux2ublwarning"
	"schvalid/rules/fr/ublextendedctcfrextendedctcfrubl"
	rt "schvalid/schrt"
)

// Rulesets : validateurs des Schematron France_RFE.
var Rulesets = map[string]func(*rt.Doc) []rt.ValidationError{
	"cdarbrfrcdvcdar":                            cdarbrfrcdvcdar.Validate,
	"cdarbrfrcdvcdarwarning":                     cdarbrfrcdvcdarwarning.Validate,
	"ciien16931brfrflux2cii":                     ciien16931brfrflux2cii.Validate,
	"ciien16931brfrflux2ciiwarning":              ciien16931brfrflux2ciiwarning.Validate,
	"ciien16931en16931ciivalidationpreprocessed": ciien16931en16931ciivalidationpreprocessed.Validate,
	"ciiextendedctcfrbrfrflux2cii":               ciiextendedctcfrbrfrflux2cii.Validate,
	"ciiextendedctcfrbrfrflux2ciiwarning":        ciiextendedctcfrbrfrflux2ciiwarning.Validate,
	"ciiextendedctcfrextendedctcfrcii":           ciiextendedctcfrextendedctcfrcii.Validate,
	"facturxbasicwlbrfrflux2cii":                 facturxbasicwlbrfrflux2cii.Validate,
	"facturxbasicwlbrfrflux2ciiwarning":          facturxbasicwlbrfrflux2ciiwarning.Validate,
	"facturxbasicwlfacturxbasicwl":               facturxbasicwlfacturxbasicwl.Validate,
	"facturxen16931brfrflux2cii":                 facturxen16931brfrflux2cii.Validate,
	"facturxen16931brfrflux2ciiwarning":          facturxen16931brfrflux2ciiwarning.Validate,
	"facturxen16931facturxen16931":               facturxen16931facturxen16931.Validate,
	"facturxextendedbrfrflux2cii":                facturxextendedbrfrflux2cii.Validate,
	"facturxextendedbrfrflux2ciiwarning":         facturxextendedbrfrflux2ciiwarning.Validate,
	"facturxextendedfacturxextended":             facturxextendedfacturxextended.Validate,
	"flux10flux10":                               flux10flux10.Validate,
	"ublen16931brfrflux2ubl":                     ublen16931brfrflux2ubl.Validate,
	"ublen16931brfrflux2ublwarning":              ublen16931brfrflux2ublwarning.Validate,
	"ublen16931en16931ublvalidationpreprocessed": ublen16931en16931ublvalidationpreprocessed.Validate,
	"ublextendedctcfrbrfrflux2ubl":               ublextendedctcfrbrfrflux2ubl.Validate,
	"ublextendedctcfrbrfrflux2ublwarning":        ublextendedctcfrbrfrflux2ublwarning.Validate,
	"ublextendedctcfrextendedctcfrubl":           ublextendedctcfrextendedctcfrubl.Validate,
}

// Catalog : syntaxe, variante et profil de chaque jeu de règles France_RFE.
var Catalog = []rt.RuleSet{
	{Name: "fr/cdarbrfrcdvcdar", Syntax: rt.Cdar, Variant: rt.VariantStrict, Profile: "fr/cdar", Validate: cdarbrfrcdvcdar.Validate},
	{Name: "fr/cdarbrfrcdvcdarwarning", Syntax: rt.Cdar, Variant: rt.VariantLenient, Profile: "fr/cdar", Validate: cdarbrfrcdvcdarwarning.Validate},
	{Name: "fr/ciien16931brfrflux2cii", Syntax: rt.Cii, Variant: rt.VariantStrict, Profile: "fr/cii/en16931", Validate: ciien16931brfrflux2cii.Validate},
	{Name: "fr/ciien16931brfrflux2ciiwarning", Syntax: rt.Cii, Variant: rt.VariantLenient, Profile: "fr/cii/en16931", Validate: ciien16931brfrflux2ciiwarning.Validate},
	{Name: "fr/ciien16931en16931ciivalidationpreprocessed", Syntax: rt.Cii, Variant: rt.VariantOnly, Profile: "fr/cii/en16931", Validate: ciien16931en16931ciivalidationpreprocessed.Validate},
	{Name: "fr/ciiextendedctcfrbrfrflux2cii", Syntax: rt.Cii, Variant: rt.VariantStrict, Profile: "fr/cii/extended-ctc-fr", Validate: ciiextendedctcfrbrfrflux2cii.Validate},
	{Name: "fr/ciiextendedctcfrbrfrflux2ciiwarning", Syntax: rt.Cii, Variant: rt.VariantLenient, Profile: "fr/cii/extended-ctc-fr", Validate: ciiextendedctcfrbrfrflux2ciiwarning.Validate},
	{Name: "fr/ciiextendedctcfrextendedctcfrcii", Syntax: rt.Cii, Variant: rt.VariantOnly, Profile: "fr/cii/extended-ctc-fr", Validate: ciiextendedctcfrextendedctcfrcii.Validate},
	{Name: "fr/facturxbasicwlbrfrflux2cii", Syntax: rt.Cii, Variant: rt.VariantStrict, Profile: "fr/facturx/basicwl", Validate: facturxbasicwlbrfrflux2cii.Validate},
	{Name: "fr/facturxbasicwlbrfrflux2ciiwarning", Syntax: rt.Cii, Variant: rt.VariantLenient, Profile: "fr/facturx/basicwl", Validate: facturxbasicwlbrfrflux2ciiwarning.Validate},
	{Name: "fr/facturxbasicwlfacturxbasicwl", Syntax: rt.Cii, Variant: rt.VariantOnly, Profile: "fr/facturx/basicwl", Validate: facturxbasicwlfacturxbasicwl.Validate},
	{Name: "fr/facturxen16931brfrflux2cii", Syntax: rt.Cii, Variant: rt.VariantStrict, Profile: "fr/facturx/en16931", Validate: facturxen16931brfrflux2cii.Validate},
	{Name: "fr/facturxen16931brfrflux2ciiwarning", Syntax: rt.Cii, Variant: rt.VariantLenient, Profile: "fr/facturx/en16931", Validate: facturxen16931brfrflux2ciiwarning.Validate},
	{Name: "fr/facturxen16931facturxen16931", Syntax: rt.Cii, Variant: rt.VariantOnly, Profile: "fr/facturx/en16931", Validate: facturxen16931facturxen16931.Validate},
	{Name: "fr/facturxextendedbrfrflux2cii", Syntax: rt.Cii, Variant: rt.VariantStrict, Profile: "fr/facturx/extended", Validate: facturxextendedbrfrflux2cii.Validate},
	{Name: "fr/facturxextendedbrfrflux2ciiwarning", Syntax: rt.Cii, Variant: rt.VariantLenient, Profile: "fr/facturx/extended", Validate: facturxextendedbrfrflux2ciiwarning.Validate},
	{Name: "fr/facturxextendedfacturxextended", Syntax: rt.Cii, Variant: rt.VariantOnly, Profile: "fr/facturx/extended", Validate: facturxextendedfacturxextended.Validate},
	{Name: "fr/flux10flux10", Syntax: rt.Flux10, Variant: rt.VariantOnly, Profile: "fr/flux10", Validate: flux10flux10.Validate},
	{Name: "fr/ublen16931brfrflux2ubl", Syntax: rt.Ubl, Variant: rt.VariantStrict, Profile: "fr/ubl/en16931", Validate: ublen16931brfrflux2ubl.Validate},
	{Name: "fr/ublen16931brfrflux2ublwarning", Syntax: rt.Ubl, Variant: rt.VariantLenient, Profile: "fr/ubl/en16931", Validate: ublen16931brfrflux2ublwarning.Validate},
	{Name: "fr/ublen16931en16931ublvalidationpreprocessed", Syntax: rt.Ubl, Variant: rt.VariantOnly, Profile: "fr/ubl/en16931", Validate: ublen16931en16931ublvalidationpreprocessed.Validate},
	{Name: "fr/ublextendedctcfrbrfrflux2ubl", Syntax: rt.Ubl, Variant: rt.VariantStrict, Profile: "fr/ubl/extended-ctc-fr", Validate: ublextendedctcfrbrfrflux2ubl.Validate},
	{Name: "fr/ublextendedctcfrbrfrflux2ublwarning", Syntax: rt.Ubl, Variant: rt.VariantLenient, Profile: "fr/ubl/extended-ctc-fr", Validate: ublextendedctcfrbrfrflux2ublwarning.Validate},
	{Name: "fr/ublextendedctcfrextendedctcfrubl", Syntax: rt.Ubl, Variant: rt.VariantOnly, Profile: "fr/ubl/extended-ctc-fr", Validate: ublextendedctcfrextendedctcfrubl.Validate},
}
