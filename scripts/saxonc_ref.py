"""Référence / benchmark Saxon-HE via SaxonC (pip install saxonche).

Le XSLT est compilé UNE seule fois ; on ne mesure ensuite que l'exécution
(parse de la facture + transformation), dans un processus chaud.

    python3 scripts/saxonc_ref.py rules.xslt fichiers.xml...            # JSON-lines
    python3 scripts/saxonc_ref.py rules.xslt --bench 200 fichiers.xml... # µs/doc
"""
import json, re, sys, time
from saxonche import PySaxonProcessor

xslt, args = sys.argv[1], sys.argv[2:]
bench = 0
if args and args[0] == "--bench":
    bench, args = int(args[1]), args[2:]

RE = re.compile(r'<svrl:(failed-assert|successful-report)\b([^>]*)>')
ATTR = lambda name, s: (re.search(r'\b' + name + r'="([^"]*)"', s) or [None, None])[1]

with PySaxonProcessor(license=False) as proc:
    x30 = proc.new_xslt30_processor()
    exe = x30.compile_stylesheet(stylesheet_file=xslt)  # compilation unique

    def run(xml_text):
        node = proc.parse_xml(xml_text=xml_text)
        return exe.transform_to_string(xdm_node=node)

    inputs = [(f, open(f, encoding="utf-8-sig").read()) for f in args]
    if bench:
        for _, x in inputs:
            run(x)  # warm-up JIT/caches
        for f, x in inputs:
            t0 = time.perf_counter()
            for _ in range(bench):
                run(x)
            print(json.dumps({"file": f, "us_per_doc": (time.perf_counter() - t0) / bench * 1e6}))
    else:
        for f, x in inputs:
            try:
                svrl = run(x)
                if svrl is None:
                    raise RuntimeError(exe.error_message or "transformation échouée")
                errs = [{"id": ATTR("id", m.group(2)), "flag": ATTR("flag", m.group(2))} for m in RE.finditer(svrl)]
                print(json.dumps({"file": f, "errors": errs}))
            except Exception as e:  # erreur dynamique XPath
                print(json.dumps({"file": f, "error": str(e)}))
