// Package rules regroupe les validateurs générés par sch2go.
//
//go:generate ../../scripts/gen_go.sh
package rules

import (
	"strings"

	"schvalid/rules/en16931ubl"
	"schvalid/rules/fr"
	"schvalid/rules/peppolen16931ubl"
	"schvalid/rules/testpeppol"
	rt "schvalid/schrt"
)

type Validator func(*rt.Doc) []rt.ValidationError

// Rulesets : nom -> validateur (mêmes noms que les modules Rust).
var Rulesets = map[string]Validator{
	"en16931_ubl":        en16931ubl.Validate,
	"peppol_en16931_ubl": peppolen16931ubl.Validate,
	"test_peppol":        testpeppol.Validate,
}

func init() {
	for k, v := range fr.Rulesets {
		Rulesets["fr/"+k] = v
	}
}

// Resolve accepte "a+b" (ex. validation Peppol complète = EN16931 + Peppol).
func Resolve(spec string) ([]Validator, bool) {
	var out []Validator
	for _, name := range strings.Split(spec, "+") {
		v, ok := Rulesets[name]
		if !ok {
			return nil, false
		}
		out = append(out, v)
	}
	return out, true
}

// Validate parse le document et applique tous les validateurs.
func Validate(vs []Validator, xml []byte) ([]rt.ValidationError, error) {
	d, err := rt.Parse(xml)
	if err != nil {
		return nil, err
	}
	var out []rt.ValidationError
	for _, v := range vs {
		out = append(out, v(d)...)
	}
	return out, nil
}
