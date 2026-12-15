"""Test différentiel Go vs XSLT officiels France_RFE (Saxon-HE via SaxonC).

    python3 scripts/differential_fr.py <racine FNFE_RFE_INVOICE> <binaire schvalgo> [n_mutants]
"""
import collections, glob, json, os, re, subprocess, sys, tempfile

root, schvalgo = sys.argv[1], sys.argv[2]
nmut = int(sys.argv[3]) if len(sys.argv) > 3 else 10
here = os.path.dirname(os.path.abspath(__file__))

EXAMPLES = {"UBL/EN16931": "UBL/EN16931", "UBL/EXTENDED-CTC-FR": "UBL/EXTENDED-CTC-FR",
            "CII/EN16931": "CII/EN16931", "CII/EXTENDED-CTC-FR": "CII/EXTENDED-CTC-FR",
            "Factur-X/BASICWL": "FX/BASICWL", "Factur-X/EN16931": "FX/EN16931",
            "Factur-X/EXTENDED": "FX/EXTENDED", "CDAR": "CDAR"}

def pkg_of(sch_rel):
    n = re.sub(r"\.sch$", "", sch_rel)
    n = re.sub(r"[^A-Za-z0-9]", "", n).lower().replace("schematron", "")
    return n

def sch_for(xslt):
    d, f = os.path.split(xslt)
    base = f[:-5]
    sd = os.path.join(os.path.dirname(d), "schematron") if d.endswith("2xslt") else d
    for cand in (base + ".sch", base + "-preprocessed.sch"):
        if os.path.exists(os.path.join(sd, cand)):
            return os.path.relpath(os.path.join(sd, cand), root)
    return None

work = tempfile.mkdtemp()
total = collections.Counter()
for xslt in sorted(glob.glob(os.path.join(root, "**/*.xslt"), recursive=True)):
    rel = os.path.relpath(xslt, root)
    fam = next((k for k in EXAMPLES if rel.startswith(k + "/")), None)
    sch = sch_for(xslt)
    if not fam or not sch:
        continue
    ex = sorted(glob.glob(os.path.join(root, "Z.example/TEST", EXAMPLES[fam], "*.xml")))
    mdir = os.path.join(work, fam.replace("/", "_"))
    if not os.path.isdir(mdir):
        subprocess.run([sys.executable, os.path.join(here, "mutate.py"), os.path.dirname(ex[0]), mdir, str(nmut), "11"],
                       check=True, capture_output=True)
    files = ex + sorted(glob.glob(mdir + "/*.xml"))
    ref = subprocess.run([sys.executable, os.path.join(here, "saxonc_ref.py"), xslt] + files,
                         capture_output=True, text=True).stdout
    got = subprocess.run([schvalgo, "validate", "fr/" + pkg_of(sch)] + files, capture_output=True, text=True).stdout
    R = {json.loads(l)["file"]: json.loads(l) for l in ref.splitlines()}
    G = {json.loads(l)["file"]: json.loads(l) for l in got.splitlines()}
    ok = diff = skip = 0
    rules = collections.Counter()
    for f in files:
        r = R.get(f, {"error": "?"})
        if "error" in r:
            skip += 1
            continue
        a = collections.Counter((e["id"] or "") for e in G[f].get("errors", []))
        b = collections.Counter((e["id"] or "") for e in r["errors"])
        if a == b:
            ok += 1
        else:
            diff += 1
            for k in set(a) | set(b):
                if a[k] != b[k]:
                    rules[k] += 1
    total.update(ok=ok, diff=diff, skip=skip)
    print(f"{rel:62s} identiques {ok:4d}  différents {diff:3d}  ignorés {skip:3d}  {dict(rules.most_common(4)) if rules else ''}")
print(f"TOTAL identiques {total['ok']}  différents {total['diff']}  ignorés (erreur dynamique Saxon) {total['skip']}")
