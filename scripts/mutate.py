"""Génère des factures UBL mutées pour le test différentiel (Rust vs Saxon).

    python3 scripts/mutate.py <dossier_exemples> <dossier_sortie> [n_par_fichier] [seed]
"""
import os, random, sys
import xml.etree.ElementTree as ET

src, dst = sys.argv[1], sys.argv[2]
per_file = int(sys.argv[3]) if len(sys.argv) > 3 else 10
rnd = random.Random(int(sys.argv[4]) if len(sys.argv) > 4 else 42)
os.makedirs(dst, exist_ok=True)

NS = {
    "cbc": "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2",
    "cac": "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2",
}
for p, u in NS.items():
    ET.register_namespace(p, u)
ET.register_namespace("", "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2")

CODES = ["S", "Z", "E", "AE", "K", "G", "O", "L", "M", "XX", ""]
CURR = ["EUR", "NOK", "SEK", "USD", "XXX", ""]


def mutate(root):
    elems = [e for e in root.iter() if e is not root]
    leaves = [e for e in elems if len(e) == 0]
    kind = rnd.choice(["delete", "delete", "amount", "amount", "amount", "text", "code", "currency", "dup", "blank", "attr", "date"])
    if kind == "delete" and elems:
        parents = {c: p for p in root.iter() for c in p}
        e = rnd.choice(elems)
        parents[e].remove(e)
    elif kind == "amount":
        def is_num(t):
            try:
                float(t)
                return True
            except (TypeError, ValueError):
                return False
        nums = [e for e in leaves if is_num(e.text)]
        if nums:
            e = rnd.choice(nums)
            v = float(e.text)
            e.text = rnd.choice([f"{v + rnd.choice([0.01, 1, -1, 100]):.2f}", f"{v * 1.1:.3f}", "0", "-5.00", f"{v:.4f}", "abc"])
    elif kind == "text" and leaves:
        rnd.choice(leaves).text = rnd.choice(["   ", "X", "1234567890123", "foo bar", ""])
    elif kind == "code":
        ids = [e for e in leaves if e.tag.endswith("}ID") or e.tag.endswith("Code")]
        if ids:
            rnd.choice(ids).text = rnd.choice(CODES)
    elif kind == "currency":
        withc = [e for e in leaves if "currencyID" in e.attrib]
        if withc:
            rnd.choice(withc).set("currencyID", rnd.choice(CURR))
    elif kind == "dup":
        parents = {c: p for p in root.iter() for c in p}
        if elems:
            e = rnd.choice(elems)
            p = parents[e]
            p.insert(list(p).index(e), ET.fromstring(ET.tostring(e)))
    elif kind == "blank" and leaves:
        rnd.choice(leaves).text = None
    elif kind == "attr":
        withs = [e for e in leaves if e.attrib]
        if withs:
            e = rnd.choice(withs)
            k = rnd.choice(list(e.attrib))
            if rnd.random() < 0.5:
                del e.attrib[k]
            else:
                e.set(k, rnd.choice(["0088", "9999", "", "EM", "ZZZ"]))
    elif kind == "date":
        dates = [e for e in leaves if e.tag.endswith("Date")]
        if dates:
            rnd.choice(dates).text = rnd.choice(["2017-13-01", "2010-01-01", "2030-12-31", "01.02.2017", ""])


count = 0
for f in sorted(os.listdir(src)):
    if not f.endswith(".xml"):
        continue
    base = ET.parse(os.path.join(src, f))
    for i in range(per_file):
        tree = ET.ElementTree(ET.fromstring(ET.tostring(base.getroot())))
        for _ in range(rnd.randint(1, 4)):
            mutate(tree.getroot())
        tree.write(os.path.join(dst, f"{f[:-4]}__m{i:03}.xml"), encoding="utf-8", xml_declaration=True)
        count += 1
print(f"{count} mutants écrits dans {dst}")
