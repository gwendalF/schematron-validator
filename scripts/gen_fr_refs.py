"""(Re)génère tests/fixtures/france/ : exemples France_RFE + résultats Saxon de référence.

    python3 scripts/gen_fr_refs.py <racine FNFE_RFE_INVOICE>
"""
import glob, json, os, re, shutil, subprocess, sys

root = sys.argv[1]
dst = "tests/fixtures/france"
EX = {"UBL/EN16931": "UBL/EN16931", "UBL/EXTENDED-CTC-FR": "UBL/EXTENDED-CTC-FR", "CII/EN16931": "CII/EN16931",
      "CII/EXTENDED-CTC-FR": "CII/EXTENDED-CTC-FR", "Factur-X/BASICWL": "FX/BASICWL", "Factur-X/EN16931": "FX/EN16931",
      "Factur-X/EXTENDED": "FX/EXTENDED", "CDAR": "CDAR"}


def pkg_of(s):
    return re.sub(r"[^A-Za-z0-9]", "", re.sub(r"\.sch$", "", s)).lower().replace("schematron", "")


refs, skipped = {}, 0
for xslt in sorted(glob.glob(root + "/**/*.xslt", recursive=True)):
    rel = os.path.relpath(xslt, root)
    fam = next((k for k in EX if rel.startswith(k + "/")), None)
    if not fam:
        continue
    d, f = os.path.split(xslt)
    base, sd = f[:-5], os.path.join(os.path.dirname(d), "schematron")
    sch = next((os.path.relpath(os.path.join(sd, c), root) for c in (base + ".sch", base + "-preprocessed.sch")
                if os.path.exists(os.path.join(sd, c))), None)
    files = [p for p in sorted(glob.glob(f"{root}/Z.example/TEST/{EX[fam]}/*.xml")) if os.path.getsize(p) < 300_000]
    os.makedirs(f"{dst}/{EX[fam]}", exist_ok=True)
    for p in files:
        shutil.copy(p, f"{dst}/{EX[fam]}/")
    res = subprocess.run([sys.executable, "scripts/saxonc_ref.py", xslt] + files, capture_output=True, text=True)
    r = {}
    for line in res.stdout.splitlines():
        j = json.loads(line)
        if "error" in j:
            skipped += 1
            continue
        r[f"{EX[fam]}/{os.path.basename(j['file'])}"] = sorted((e["id"] or "") for e in j["errors"])
    refs[pkg_of(sch)] = r
    print(f"{rel:62s} {len(r):3d} références")
json.dump(refs, open(f"{dst}/saxon_refs.json", "w"), indent=1, sort_keys=True)
print(sum(len(v) for v in refs.values()), "références,", skipped, "documents rejetés par Saxon (erreur dynamique)")
