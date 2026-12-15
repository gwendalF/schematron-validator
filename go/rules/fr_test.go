package rules_test

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"schvalid/rules/fr"
	rt "schvalid/schrt"
)

// Non-régression France_RFE : les résultats attendus (tests/fixtures/france/saxon_refs.json)
// ont été produits par Saxon-HE avec les XSLT officiels du dépôt France_RFE.
func TestFranceRFEAgainstSaxon(t *testing.T) {
	var refs map[string]map[string][]string
	if err := json.Unmarshal(mustRead(t, fixtures+"/france/saxon_refs.json"), &refs); err != nil {
		t.Fatal(err)
	}
	n := 0
	for pkg, files := range refs {
		v, ok := fr.Rulesets[pkg]
		if !ok {
			t.Errorf("paquet %s absent", pkg)
			continue
		}
		for file, want := range files {
			d, err := rt.Parse(mustRead(t, fixtures+"/france/"+file))
			if err != nil {
				t.Fatalf("%s: %v", file, err)
			}
			var got []string
			for _, e := range v(d) {
				got = append(got, e.ID)
			}
			sort.Strings(got)
			if strings.Join(got, " ") != strings.Join(want, " ") {
				t.Errorf("%s / %s :\n  go    %v\n  saxon %v", pkg, file, got, want)
			}
			n++
		}
	}
	t.Logf("%d comparaisons avec Saxon", n)
}
