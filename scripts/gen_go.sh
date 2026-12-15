#!/usr/bin/env bash
# Régénère tous les validateurs Go (go/rules/...) avec sch2go.
#   scripts/gen_go.sh
set -euo pipefail
cd "$(dirname "$0")/.."
cargo build -q --release --manifest-path sch2go/Cargo.toml
G=sch2go/target/release/sch2go
gen() { mkdir -p "go/rules/$1"; $G -q -pkg "$(basename "$1")" -o "go/rules/$1/rules.go" "$2"; }
# Entrée de catalogue (syntaxe, variante, profil : même classement que le catalogue Rust,
# calculé par sch2go -meta) pour un paquet : meta <clé du registre> <paquet> <fichier.sch relatif à schematron/>
meta() {
  read -r syn var prof <<<"$($G -meta schematron "schematron/$3")"
  printf '\t{Name: "%s", Syntax: %s, Variant: rt.Variant%s, Profile: "%s", Validate: %s.Validate},\n' \
    "$1" "$(syntax_const "$syn")" "$var" "$prof" "$2"
}
syntax_const() { case "$1" in Other) echo rt.OtherSyntax ;; *) echo "rt.$1" ;; esac; }
gen en16931ubl schematron/en16931_ubl.sch
gen peppolen16931ubl schematron/peppol_en16931_ubl.sch
gen testpeppol schematron/test_peppol.sch
top="$(meta en16931_ubl en16931ubl en16931_ubl.sch)
$(meta peppol_en16931_ubl peppolen16931ubl peppol_en16931_ubl.sch)
$(meta test_peppol testpeppol test_peppol.sch)"
# exemple de fonction implémentée à la main (voir go/rules/hookdemo/ext.go)
mkdir -p go/rules/hookdemo
$G -q -hook custom:is-valid-vat-rate -pkg hookdemo -o go/rules/hookdemo/rules.go \
  schematron/france/UBL/EN16931/schematron/BR-FR-Flux2-Schematron-UBL.sch
mv go/rules/hookdemo/rules.go.hooks.example go/rules/hookdemo/hooks.example.txt
# France_RFE (FNFE-MPE) : un paquet par fichier .sch + registre
imports=""; entries=""; frcat=""
for f in $(cd schematron/france && find . -name "*.sch" | sort); do
  n=$(echo "${f#./}" | sed 's/\.sch$//; s/[^A-Za-z0-9]//g' | tr 'A-Z' 'a-z' | sed 's/schematron//g')
  gen "fr/$n" "schematron/france/$f"
  imports="$imports\t\"schvalid/rules/fr/$n\"\n"; entries="$entries\t\"$n\": $n.Validate,\n"
  frcat="$frcat$(meta "fr/$n" "$n" "france/$f")\n"
done
printf "// Code généré par scripts/gen_go.sh — registre des validateurs France_RFE.\npackage fr\n\nimport (\n\trt \"schvalid/schrt\"\n$imports)\n\n// Rulesets : validateurs des Schematron France_RFE.\nvar Rulesets = map[string]func(*rt.Doc) []rt.ValidationError{\n$entries}\n\n// Catalog : syntaxe, variante et profil de chaque jeu de règles France_RFE.\nvar Catalog = []rt.RuleSet{\n$frcat}\n" > go/rules/fr/registry.go
printf "// Code généré par scripts/gen_go.sh — catalogue des jeux de règles (voir select.go).\npackage rules\n\nimport (\n\t\"schvalid/rules/en16931ubl\"\n\t\"schvalid/rules/fr\"\n\t\"schvalid/rules/peppolen16931ubl\"\n\t\"schvalid/rules/testpeppol\"\n\trt \"schvalid/schrt\"\n)\n\n// Catalog : tous les jeux de règles générés, avec leur syntaxe, variante et profil.\nvar Catalog = append([]rt.RuleSet{\n%s\n}, fr.Catalog...)\n" "$top" > go/rules/catalog_gen.go
(cd go && gofmt -w rules && go vet ./...)
