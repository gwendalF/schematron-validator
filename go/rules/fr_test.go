package rules_test

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"schvalid/rules"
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

// Pour chaque profil France et chaque niveau, la sélection rend l'union des résultats de
// Saxon sur les jeux de règles du profil (variantes _WARNING comprises).
func TestFranceSelectionAgainstSaxon(t *testing.T) {
	var refs map[string]map[string][]string
	if err := json.Unmarshal(mustRead(t, fixtures+"/france/saxon_refs.json"), &refs); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, profile := range rules.Profiles() {
		if !strings.HasPrefix(profile, "fr/") {
			continue
		}
		for _, level := range []rt.Level{rt.LevelStrict, rt.LevelLenient} {
			var pkgs []string
			for _, r := range rules.Catalog {
				if r.Profile == profile && r.Variant.Applies(level) {
					pkgs = append(pkgs, strings.TrimPrefix(r.Name, "fr/"))
				}
			}
			if _, ok := refs[pkgs[0]]; !ok {
				continue // pas de référence Saxon pour ce profil (ex. Flux10)
			}
			sel, err := rules.NewSelection([]string{profile}, rt.WithLevel(level))
			if err != nil {
				t.Fatal(err)
			}
			for file := range refs[pkgs[0]] {
				var want []string
				for _, p := range pkgs {
					want = append(want, refs[p][file]...)
				}
				sort.Strings(want)
				got, err := sel.ValidateBytes(mustRead(t, fixtures+"/france/"+file))
				if err != nil {
					t.Fatalf("%s %s: %v", profile, file, err)
				}
				var ids []string
				for _, e := range got {
					ids = append(ids, e.ID)
				}
				sort.Strings(ids)
				if strings.Join(ids, " ") != strings.Join(want, " ") {
					t.Errorf("%s level %d / %s :\n  go    %v\n  saxon %v", profile, level, file, ids, want)
				}
				n++
			}
		}
	}
	if n == 0 {
		t.Fatal("aucune comparaison")
	}
	t.Logf("%d comparaisons profil x niveau", n)
}
