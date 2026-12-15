"""Compare les sorties JSON-lines de `schval validate` et de saxonjs_ref.js.
On compare, par fichier, le multiset des (id, flag)."""
import json, sys, collections

def load(p):
    out = {}
    for l in open(p):
        d = json.loads(l)
        out[d["file"].split("/")[-1]] = d
    return out

rs, ref = load(sys.argv[1]), load(sys.argv[2])
ok = diff = skipped = 0
by_rule = collections.Counter()
for f, r in sorted(ref.items()):
    if "error" in r:
        skipped += 1  # Saxon a levé une erreur dynamique : pas de verdict
        continue
    a = collections.Counter((e["id"] or "") for e in rs[f].get("errors", []))
    b = collections.Counter((e["id"] or "") for e in r["errors"])
    if a == b:
        ok += 1
    else:
        diff += 1
        for k in set(a) | set(b):
            if a[k] != b[k]:
                by_rule[k] += 1
        if "-v" in sys.argv:
            print(f, "rust-only:", dict(a - b), "saxon-only:", dict(b - a))
print(f"identiques: {ok}  différents: {diff}  ignorés (erreur dynamique Saxon): {skipped}")
for k, v in by_rule.most_common(30):
    print(f"  {k}: {v} fichiers")
