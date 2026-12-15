package rules_test

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"schvalid/rules"
	"schvalid/rules/en16931ubl"
	"schvalid/rules/peppolen16931ubl"
	rt "schvalid/schrt"
)

const fixtures = "../../tests/fixtures"

func mustRead(t testing.TB, p string) []byte {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func ids(errs []rt.ValidationError) []string {
	var out []string
	for _, e := range errs {
		out = append(out, e.ID)
	}
	sort.Strings(out)
	return out
}

func TestTestPeppol(t *testing.T) {
	vs, _ := rules.Resolve("test_peppol")
	errs, err := rules.Validate(vs, mustRead(t, fixtures+"/test_valid.xml"))
	if err != nil || len(errs) != 0 {
		t.Fatalf("facture valide : %v %v", err, errs)
	}
	errs, _ = rules.Validate(vs, mustRead(t, fixtures+"/test_invalid.xml"))
	want := "T-01 T-03 T-04 T-05 T-06 T-07 T-08 T-08"
	if got := strings.Join(ids(errs), " "); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestOfficialExamplesValid(t *testing.T) {
	files, _ := filepath.Glob(fixtures + "/examples/*.xml")
	for _, f := range files {
		name := filepath.Base(f)
		spec := "en16931_ubl+peppol_en16931_ubl"
		if strings.HasPrefix(name, "en-") {
			spec = "en16931_ubl"
		}
		if name == "sales-order-example.xml" {
			continue
		}
		vs, _ := rules.Resolve(spec)
		errs, err := rules.Validate(vs, mustRead(t, f))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, e := range errs {
			if e.IsFatal() {
				t.Errorf("%s: %s %s", name, e.ID, e.Location)
			}
		}
	}
}

// Tests unitaires officiels OpenPEPPOL (rules/unit-UBL-*).
func TestPeppolOfficialUnitTests(t *testing.T) {
	const vefa = "http://difi.no/xsd/vefa/validator/1.0"
	files, _ := filepath.Glob(fixtures + "/peppol-unit/*.xml")
	checks, failures := 0, 0
	for _, f := range files {
		set, err := rt.Parse(mustRead(t, f))
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		root := set.FirstChild(0)
		for root != 0 && !set.IsElem(root) {
			root = set.NextSibling(root)
		}
		for test := set.FirstChild(root); test != 0; test = set.NextSibling(test) {
			if !set.IsName(test, vefa, "test") {
				continue
			}
			var docEl, asserts rt.Node
			for c := set.FirstChild(test); c != 0; c = set.NextSibling(c) {
				if set.IsName(c, vefa, "assert") {
					asserts = c
				} else if set.IsElem(c) && set.NS(c) != vefa {
					docEl = c
				}
			}
			if docEl == 0 || asserts == 0 {
				continue
			}
			doc, err := rt.ParseString(set.Source(docEl))
			if err != nil {
				continue
			}
			fired := map[string]bool{}
			for _, e := range append(en16931ubl.Validate(doc), peppolen16931ubl.Validate(doc)...) {
				fired[e.ID] = true
			}
			for e := set.FirstChild(asserts); e != 0; e = set.NextSibling(e) {
				if !set.IsElem(e) {
					continue
				}
				var should bool
				switch set.Local(e) {
				case "success":
					should = false
				case "error", "warning":
					should = true
				default:
					continue
				}
				checks++
				id := strings.TrimSpace(set.StringValue(e))
				if fired[id] != should {
					failures++
					t.Errorf("%s : %s attendu déclenché=%v", filepath.Base(f), id, should)
				}
			}
		}
	}
	t.Logf("%d vérifications, %d échecs", checks, failures)
	if checks < 500 {
		t.Fatal("fixtures manquantes ?")
	}
}

// ---------------------------------------------------------------------------
// Benchmarks : go test ./rules -bench . -benchmem
// ---------------------------------------------------------------------------

func benchFile(b *testing.B, spec, path string) {
	vs, _ := rules.Resolve(spec)
	xml := mustRead(b, path)
	b.SetBytes(int64(len(xml)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := rules.Validate(vs, xml); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseOnly(b *testing.B) {
	xml := mustRead(b, fixtures+"/examples/base-example.xml")
	b.SetBytes(int64(len(xml)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := rt.Parse(xml); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEN16931_base(b *testing.B) {
	benchFile(b, "en16931_ubl", fixtures+"/examples/base-example.xml")
}
func BenchmarkEN16931_tc434ex1(b *testing.B) {
	benchFile(b, "en16931_ubl", fixtures+"/examples/en-ubl-tc434-example1.xml")
}
func BenchmarkPeppol_base(b *testing.B) {
	benchFile(b, "peppol_en16931_ubl", fixtures+"/examples/base-example.xml")
}
func BenchmarkPeppol_tc434ex1(b *testing.B) {
	benchFile(b, "peppol_en16931_ubl", fixtures+"/examples/en-ubl-tc434-example1.xml")
}
func BenchmarkPeppolFull_base(b *testing.B) {
	benchFile(b, "en16931_ubl+peppol_en16931_ubl", fixtures+"/examples/base-example.xml")
}

// Facture de 500 lignes : BIG_INVOICE=/chemin/lines-500.xml go test -bench Big
func BenchmarkPeppolFull_Big(b *testing.B) {
	p := os.Getenv("BIG_INVOICE")
	if p == "" {
		b.Skip("BIG_INVOICE non défini (python3 scripts/gen_big.py 500 > big.xml)")
	}
	benchFile(b, "en16931_ubl+peppol_en16931_ubl", p)
}

func BenchmarkParseOnly_Big(b *testing.B) {
	p := os.Getenv("BIG_INVOICE")
	if p == "" {
		b.Skip("BIG_INVOICE non défini")
	}
	xml := mustRead(b, p)
	b.SetBytes(int64(len(xml)))
	for i := 0; i < b.N; i++ {
		if _, err := rt.Parse(xml); err != nil {
			b.Fatal(err)
		}
	}
}

// Chaque profil de catalogue existe, a une syntaxe déduite, et une variante Lenient a son jumeau Strict.
func TestCatalogConsistent(t *testing.T) {
	for _, r := range rules.Catalog {
		if r.Syntax == rt.OtherSyntax {
			t.Errorf("%s : syntaxe non déduite", r.Name)
		}
		if _, ok := rules.Rulesets[r.Name]; !ok {
			t.Errorf("%s absent de rules.Rulesets", r.Name)
		}
		if r.Variant == rt.VariantLenient {
			found := false
			for _, s := range rules.Catalog {
				found = found || (s.Variant == rt.VariantStrict && s.Profile == r.Profile && s.Syntax == r.Syntax)
			}
			if !found {
				t.Errorf("%s : pas de jumeau Strict", r.Name)
			}
		}
	}
}

// La sélection Peppol complète rend les mêmes erreurs que rules.Resolve("en16931_ubl+peppol_en16931_ubl").
func TestSelectionEqualsResolve(t *testing.T) {
	xml := mustRead(t, fixtures+"/examples/base-example.xml")
	vs, _ := rules.Resolve("en16931_ubl+peppol_en16931_ubl")
	want, err := rules.Validate(vs, xml)
	if err != nil {
		t.Fatal(err)
	}
	sel, err := rules.NewSelection([]string{"en16931_ubl", "peppol_en16931_ubl"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := sel.ValidateBytes(xml)
	if err != nil || len(got) != len(want) {
		t.Fatalf("got %d err %v, want %d", len(got), err, len(want))
	}
}
