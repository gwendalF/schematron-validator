"""Compare les sorties JSON-lines de `schcat jsonl` et de scripts/saxonc_ref.py.

Par facture : multiset des id d'erreurs, règles non traduites écartées ; une
erreur dynamique Saxon doit correspondre à une « erreur-dynamique » côté Nim.

    python3 compare_nim.py nim.jsonl saxon.jsonl non_traduites.txt
"""
import json, sys, collections
nim, sax, nt = sys.argv[1], sys.argv[2], set(open(sys.argv[3]).read().split())
load=lambda p:{json.loads(l)["file"].split("/")[-1]:json.loads(l) for l in open(p)}
a, b = load(nim), load(sax)
ok=diff=accord_err=0; par=collections.Counter(); ex={}; err_seul=collections.Counter()
for f,r in b.items():
    na=a[f].get("errors",[])
    dyn=[e for e in na if e["flag"]=="erreur-dynamique"]
    if "error" in r:
        if dyn: accord_err+=1
        else: err_seul["saxon : erreur dynamique, nim : non"]+=1; ex.setdefault("saxon-err",f)
        continue
    if dyn: err_seul["nim : erreur dynamique, saxon : non"]+=1; ex.setdefault("nim-err",f+" "+dyn[0]["id"]); continue
    x=collections.Counter(e["id"] for e in na if e["id"] not in nt)
    y=collections.Counter(e["id"] for e in r["errors"] if e["id"] not in nt)
    if x==y: ok+=1
    else:
        diff+=1
        for k in set(x)|set(y):
            if x[k]!=y[k]: par[(k, "nim seul" if x[k]>y[k] else "saxon seul")]+=1; ex.setdefault(k,f)
print(f"identiques {ok}, erreur dynamique des deux côtés {accord_err}, différents {diff}")
for k,v in err_seul.items(): print(f"  {k} : {v}")
for (k,s),v in par.most_common(): print(f"  {k} ({s}) : {v} fichiers, ex. {ex[k]}")
print("  ex:", {k:v for k,v in ex.items() if k.endswith('err')})
