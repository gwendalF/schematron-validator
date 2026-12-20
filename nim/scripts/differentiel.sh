#!/usr/bin/env bash
# Test différentiel Nim vs Saxon-HE (SaxonC) sur des factures mutées, comme
# scripts/differential.sh pour Rust. Prérequis : pip install saxonche
#   nim/scripts/differentiel.sh [mutants_par_exemple] [graine]
set -euo pipefail
cd "$(dirname "$0")/.."
N=${1:-80}; GRAINE=${2:-11}
TRAVAIL=$(mktemp -d)
nim c --hints:off -d:release -d:sansFrance -o:"$TRAVAIL/schcat" src/schcat.nim
python3 ../scripts/mutate.py ../tests/fixtures/examples "$TRAVAIL/mut" "$N" "$GRAINE"
for paire in en16931_ubl:en16931Ubl peppol_en16931_ubl:peppol; do
  sch=${paire%%:*}; jeu=${paire##*:}
  python3 ../scripts/sch2xslt.py "../schematron/$sch.sch" > "$TRAVAIL/$sch.xslt"
  python3 ../scripts/saxonc_ref.py "$TRAVAIL/$sch.xslt" "$TRAVAIL"/mut/*.xml > "$TRAVAIL/saxon_$sch.jsonl" 2>/dev/null
  "$TRAVAIL/schcat" jsonl "$jeu" "$TRAVAIL"/mut/*.xml > "$TRAVAIL/nim_$sch.jsonl"
  "$TRAVAIL/schcat" nontraduites "$jeu" | awk '{print $1}' > "$TRAVAIL/nt_$jeu.txt"
  echo "== $jeu"
  python3 scripts/compare_nim.py "$TRAVAIL/nim_$sch.jsonl" "$TRAVAIL/saxon_$sch.jsonl" "$TRAVAIL/nt_$jeu.txt"
done
echo "(fichiers de travail : $TRAVAIL)"
