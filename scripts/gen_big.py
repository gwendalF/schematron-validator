"""Génère une facture Peppol valide de N lignes à partir de base-example.xml
(les 2 lignes d'origine sont répétées, les totaux et la TVA sont recalculés).

    python3 scripts/gen_big.py 500 > big-500.xml
"""
import re, sys
from decimal import Decimal

n = int(sys.argv[1])
assert n % 2 == 0, "nombre de lignes pair"
src = open("tests/fixtures/examples/base-example.xml", encoding="utf-8").read()
lines = re.findall(r"<cac:InvoiceLine>.*?</cac:InvoiceLine>", src, re.S)
assert len(lines) == 2
head, tail = src.split(lines[0])[0], src.split(lines[1])[1]

body = []
for k in range(n // 2):
    for j, l in enumerate(lines):
        body.append(re.sub(r"<cbc:ID>\d+</cbc:ID>", f"<cbc:ID>{2 * k + j + 1}</cbc:ID>", l, count=1))

net = Decimal(1300) * (n // 2)
excl = net + 25
tax = (excl * Decimal("0.25")).quantize(Decimal("0.01"))
incl = excl + tax
rep = {
    r'(<cac:LegalMonetaryTotal>\s*<cbc:LineExtensionAmount currencyID="EUR">)1300': rf"\g<1>{net}",
    r'(<cbc:TaxExclusiveAmount currencyID="EUR">)1325': rf"\g<1>{excl}",
    r'(<cbc:TaxInclusiveAmount currencyID="EUR">)1656.25': rf"\g<1>{incl}",
    r'(<cbc:PayableAmount currencyID="EUR">)1656.25': rf"\g<1>{incl}",
    r'(<cbc:TaxableAmount currencyID="EUR">)1325': rf"\g<1>{excl}",
    r'(<cbc:TaxAmount currencyID="EUR">)331.25': rf"\g<1>{tax}",
}
for pat, r in rep.items():
    head = re.sub(pat, r, head)
sys.stdout.write(head + "\n".join(body) + tail)
