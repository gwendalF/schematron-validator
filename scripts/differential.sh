#!/usr/bin/env bash
# Test différentiel Rust vs Saxon-HE (SaxonC) sur des factures mutées.
# Prérequis : pip install saxonche ; cargo build --release
#   scripts/differential.sh [n_mutants_par_exemple] [graine]
set -euo pipefail
cd "$(dirname "$0")/.."
N=${1:-15}; SEED=${2:-7}
WORK=$(mktemp -d)
python3 scripts/mutate.py tests/fixtures/examples "$WORK/mut" "$N" "$SEED"
for rs in en16931_ubl peppol_en16931_ubl; do
  python3 scripts/sch2xslt.py "schematron/$rs.sch" > "$WORK/$rs.xslt"
  python3 scripts/saxonc_ref.py "$WORK/$rs.xslt" "$WORK"/mut/*.xml > "$WORK/saxon_$rs.jsonl" 2>/dev/null
  ./target/release/schval validate "$rs" "$WORK"/mut/*.xml > "$WORK/rust_$rs.jsonl" || true
  echo "== $rs"
  python3 scripts/compare.py "$WORK/rust_$rs.jsonl" "$WORK/saxon_$rs.jsonl"
done
echo "(fichiers de travail : $WORK)"
