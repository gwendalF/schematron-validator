package schrt

import (
	"strings"
	"testing"
)

func fake(name string, x Syntax, v Variant, profile string, ids ...string) RuleSet {
	return RuleSet{Name: name, Syntax: x, Variant: v, Profile: profile, Validate: func(*Doc) []ValidationError {
		var out []ValidationError
		for _, id := range ids {
			out = append(out, ValidationError{ID: id, Flag: "fatal"})
		}
		return out
	}}
}

var testCatalog = []RuleSet{
	fake("base_ubl", Ubl, VariantOnly, "base_ubl", "B1"),
	fake("fr_ubl", Ubl, VariantStrict, "fr/ubl", "F1"),
	fake("fr_ubl_w", Ubl, VariantLenient, "fr/ubl", "F1w"),
	fake("fr_cii", Cii, VariantOnly, "fr/cii", "C1"),
}

func ids(errs []ValidationError) string {
	var s []string
	for _, e := range errs {
		s = append(s, e.ID)
	}
	return strings.Join(s, ",")
}

const ublDoc = `<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"/>`
const ciiDoc = `<rsm:CrossIndustryInvoice xmlns:rsm="urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100"/>`

func TestSelectionPicksSyntaxAndLevel(t *testing.T) {
	all := []string{"base_ubl", "fr/ubl", "fr/cii"}
	cases := []struct {
		doc  string
		opts []Option
		want string
	}{
		{ublDoc, nil, "B1,F1"},
		{ublDoc, []Option{WithLevel(LevelLenient)}, "B1,F1w"},
		{ciiDoc, nil, "C1"},
		{ciiDoc, []Option{WithLevel(LevelLenient)}, "C1"},
	}
	for _, c := range cases {
		s, err := NewSelection(testCatalog, all, c.opts...)
		if err != nil {
			t.Fatal(err)
		}
		got, err := s.ValidateBytes([]byte(c.doc))
		if err != nil || ids(got) != c.want {
			t.Errorf("%.40s %v: got %q err %v, want %q", c.doc, c.opts, ids(got), err, c.want)
		}
	}
}

func TestSelectionErrors(t *testing.T) {
	if _, err := NewSelection(testCatalog, nil); err == nil {
		t.Error("liste vide acceptée")
	}
	if _, err := NewSelection(testCatalog, []string{"nope"}); err == nil || !strings.Contains(err.Error(), "profil inconnu") {
		t.Errorf("profil inconnu : %v", err)
	}
	s, _ := NewSelection(testCatalog, []string{"base_ubl"})
	if _, err := s.ValidateBytes([]byte(ciiDoc)); err == nil || !strings.Contains(err.Error(), "aucun jeu de règles cii") {
		t.Errorf("syntaxe sans jeu : %v", err)
	}
	if _, err := s.ValidateBytes([]byte(`<a/>`)); err == nil || !strings.Contains(err.Error(), "non reconnue") {
		t.Errorf("racine inconnue : %v", err)
	}
	if _, err := s.ValidateBytes([]byte(`<a>`)); err == nil {
		t.Error("XML mal formé accepté")
	}
	forced, _ := NewSelection(testCatalog, []string{"base_ubl"}, WithSyntax(Cii))
	if _, err := forced.ValidateBytes([]byte(ublDoc)); err == nil || !strings.Contains(err.Error(), "syntaxe imposée") {
		t.Errorf("syntaxe imposée : %v", err)
	}
}

func TestDetectSyntax(t *testing.T) {
	for doc, want := range map[string]Syntax{
		ublDoc: Ubl, ciiDoc: Cii, `<Report/>`: Flux10,
		`<rsm:CrossDomainAcknowledgementAndResponse xmlns:rsm="urn:un:unece:uncefact:data:standard:CrossDomainAcknowledgementAndResponse:100"/>`: Cdar,
	} {
		d, err := Parse([]byte(doc))
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := DetectSyntax(d); !ok || got != want {
			t.Errorf("%.50s : %v %v, want %v", doc, got, ok, want)
		}
	}
	d, _ := Parse([]byte(`<Report xmlns="urn:x"/>`))
	if _, ok := DetectSyntax(d); ok {
		t.Error("espace de noms inconnu reconnu")
	}
}
