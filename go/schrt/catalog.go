package schrt

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Syntax est la syntaxe d'un document (et des règles qui le visent).
type Syntax string

const (
	Ubl         Syntax = "ubl"
	Cii         Syntax = "cii"
	Cdar        Syntax = "cdar"
	Flux10      Syntax = "flux10"
	OtherSyntax Syntax = "other" // syntaxe non déduite : jamais sélectionnée
)

// ParseSyntax reconnaît "ubl", "cii", "cdar", "flux10" (casse ignorée).
func ParseSyntax(s string) (Syntax, bool) {
	for _, x := range []Syntax{Ubl, Cii, Cdar, Flux10} {
		if strings.EqualFold(string(x), s) {
			return x, true
		}
	}
	return "", false
}

// DetectSyntax déduit la syntaxe de l'élément racine (nom local + espace de noms).
func DetectSyntax(d *Doc) (Syntax, bool) {
	root := Node(-1)
	for n := d.FirstChild(d.Root()); n != 0 && n != -1; n = d.NextSibling(n) {
		if d.IsElem(n) {
			root = n
			break
		}
	}
	if root < 0 {
		return "", false
	}
	switch ns, local := d.NS(root), d.Local(root); {
	case ns == "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" && local == "Invoice",
		ns == "urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2" && local == "CreditNote":
		return Ubl, true
	case ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" && local == "CrossIndustryInvoice":
		return Cii, true
	case ns == "urn:un:unece:uncefact:data:standard:CrossDomainAcknowledgementAndResponse:100" && local == "CrossDomainAcknowledgementAndResponse":
		return Cdar, true
	case ns == "" && local == "Report":
		return Flux10, true
	}
	return "", false
}

// Level est la sévérité demandée. Les fichiers *_WARNING.sch de France_RFE portent les
// mêmes règles que leur jumeau avec une sévérité adoucie : on prend l'un OU l'autre
// (les cumuler signalerait chaque règle deux fois).
type Level int

const (
	LevelStrict  Level = iota // jeux d'origine : ce qui est bloquant est « fatal »
	LevelLenient              // variantes _WARNING quand elles existent
)

// ParseLevel reconnaît "strict" et "lenient" (casse ignorée).
func ParseLevel(s string) (Level, bool) {
	switch strings.ToLower(s) {
	case "strict":
		return LevelStrict, true
	case "lenient":
		return LevelLenient, true
	}
	return 0, false
}

// Variant situe un jeu de règles dans une paire X.sch / X_WARNING.sch.
type Variant int

const (
	VariantOnly    Variant = iota // pas de jumeau : s'applique à tout niveau
	VariantStrict                 // a un jumeau _WARNING : niveau LevelStrict
	VariantLenient                // c'est le jumeau _WARNING : niveau LevelLenient
)

// Applies dit si un jeu de règles de cette variante s'exécute au niveau demandé.
func (v Variant) Applies(l Level) bool {
	return v == VariantOnly || (v == VariantStrict && l == LevelStrict) || (v == VariantLenient && l == LevelLenient)
}

// RuleSet décrit un jeu de règles compilé (un .sch). Table générée par scripts/gen_go.sh.
type RuleSet struct {
	Name     string // clé de rules.Rulesets
	Syntax   Syntax
	Variant  Variant
	Profile  string // peppol_en16931_ubl, fr/ubl/en16931, fr/facturx/basicwl…
	Validate func(*Doc) []ValidationError
}

// Profiles liste les profils d'un catalogue (sans doublon, triés).
func Profiles(catalog []RuleSet) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range catalog {
		if !seen[r.Profile] {
			seen[r.Profile] = true
			out = append(out, r.Profile)
		}
	}
	sort.Strings(out)
	return out
}

// Selection choisit des profils, un niveau et (facultatif) une syntaxe. Elle ne fait
// tourner sur un document que les jeux de sa syntaxe : une facture UBL ne passe jamais
// par un jeu CII. Immuable une fois construite, utilisable par plusieurs goroutines.
type Selection struct {
	catalog  []RuleSet
	profiles []string
	level    Level
	syntax   Syntax // vide = déduite de la racine
}

// Option modifie une Selection.
type Option func(*Selection)

// WithLevel choisit le niveau (LevelStrict par défaut).
func WithLevel(l Level) Option { return func(s *Selection) { s.level = l } }

// WithSyntax impose la syntaxe au lieu de la déduire ; erreur si le document en a une autre.
func WithSyntax(x Syntax) Option { return func(s *Selection) { s.syntax = x } }

// NewSelection retient les profils demandés, de plusieurs syntaxes si l'on veut : seuls
// ceux de la syntaxe du document sont exécutés. Erreur si la liste est vide ou si un
// profil est inconnu (faute de frappe, ou paquet non généré).
func NewSelection(catalog []RuleSet, profiles []string, opts ...Option) (*Selection, error) {
	if len(profiles) == 0 {
		return nil, errors.New("aucun profil demandé")
	}
	known := Profiles(catalog)
	for _, p := range profiles {
		if i := sort.SearchStrings(known, p); i == len(known) || known[i] != p {
			return nil, fmt.Errorf("profil inconnu : %s (disponibles : %s)", p, strings.Join(known, ", "))
		}
	}
	s := &Selection{catalog: catalog, profiles: append([]string(nil), profiles...)}
	for _, o := range opts {
		o(s)
	}
	return s, nil
}

// Modules renvoie les jeux de règles exécutés pour un document de cette syntaxe.
func (s *Selection) Modules(x Syntax) []RuleSet {
	var out []RuleSet
	for _, r := range s.catalog {
		if r.Syntax != x || !r.Variant.Applies(s.level) {
			continue
		}
		for _, p := range s.profiles {
			if p == r.Profile {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// Validate applique la sélection à un document déjà parsé.
func (s *Selection) Validate(d *Doc) ([]ValidationError, error) {
	got, ok := DetectSyntax(d)
	x := got
	switch {
	case s.syntax != "" && ok && s.syntax != got:
		return nil, fmt.Errorf("syntaxe imposée %s mais le document est du %s", s.syntax, got)
	case s.syntax != "":
		x = s.syntax
	case !ok:
		return nil, errors.New("syntaxe non reconnue (élément racine ou espace de noms inconnu)")
	}
	mods := s.Modules(x)
	if len(mods) == 0 {
		return nil, fmt.Errorf("aucun jeu de règles %s dans les profils demandés (%s)", x, strings.Join(s.profiles, ", "))
	}
	var out []ValidationError
	for _, m := range mods {
		out = append(out, m.Validate(d)...)
	}
	return out, nil
}

// ValidateBytes parse puis valide.
func (s *Selection) ValidateBytes(xml []byte) ([]ValidationError, error) {
	d, err := Parse(xml)
	if err != nil {
		return nil, err
	}
	return s.Validate(d)
}
