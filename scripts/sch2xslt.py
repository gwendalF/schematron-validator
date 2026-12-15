"""Compile un Schematron ISO (queryBinding xslt2, déjà pré-traité) en XSLT 2.0
produisant du SVRL, selon le schéma du squelette ISO : un mode par pattern,
une template par règle avec une priorité décroissante (la 1re règle qui
correspond l'emporte), et un parcours récursif de tous les éléments.

    python3 scripts/sch2xslt.py rules.sch > rules.xslt
"""
import sys
import xml.etree.ElementTree as ET
from xml.sax.saxutils import quoteattr, escape

SCH = "{http://purl.oclc.org/dsdl/schematron}"
XSL = "{http://www.w3.org/1999/XSL/Transform}"

src = open(sys.argv[1], encoding="utf-8").read()
root = ET.fromstring(src)
ns = [(n.get("prefix"), n.get("uri")) for n in root.findall(SCH + "ns")]

out = []
w = out.append
decls = " ".join(f"xmlns:{p}={quoteattr(u)}" for p, u in ns if p != "xsl")
w('<?xml version="1.0" encoding="UTF-8"?>')
w(f'<xsl:stylesheet version="2.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" '
  f'xmlns:svrl="http://purl.oclc.org/dsdl/svrl" {decls} exclude-result-prefixes="#all">')
w('<xsl:output method="xml" indent="no"/>')

# xsl:function & co. recopiés tels quels
for el in root:
    if el.tag.startswith(XSL):
        w(ET.tostring(el, encoding="unicode"))

def let(el, top):
    tag = "xsl:variable" if top else "xsl:variable"
    if el.get("value") is not None:
        return f'<{tag} name={quoteattr(el.get("name"))} select={quoteattr(el.get("value"))}/>'
    inner = "".join(ET.tostring(c, encoding="unicode") for c in el)
    return f'<{tag} name={quoteattr(el.get("name"))}>{escape(el.text or "")}{inner}</{tag}>'

for el in root.findall(SCH + "let"):
    w(let(el, True))

patterns = [p for p in root.findall(SCH + "pattern") if p.get("abstract") != "true"]
for p in patterns:
    for el in p.findall(SCH + "let"):
        w(let(el, True))

w('<xsl:template match="/"><svrl:schematron-output>')
for i, _ in enumerate(patterns):
    w(f'<svrl:active-pattern/><xsl:apply-templates select="/" mode="M{i}"/>')
w('</svrl:schematron-output></xsl:template>')

for i, p in enumerate(patterns):
    rules = [r for r in p.findall(SCH + "rule") if r.get("abstract") != "true"]
    n = len(rules)
    for j, r in enumerate(rules):
        w(f'<xsl:template match={quoteattr(r.get("context"))} priority="{1000 + n - j}" mode="M{i}">')
        for el in r.findall(SCH + "let"):
            w(let(el, False))
        for chk in r:
            if chk.tag not in (SCH + "assert", SCH + "report"):
                continue
            kind = "failed-assert" if chk.tag == SCH + "assert" else "successful-report"
            attrs = f'id={quoteattr(chk.get("id", ""))} flag={quoteattr(chk.get("flag", ""))}'
            body = f'<svrl:{kind} {attrs} location="{{path(.)}}"/>'
            test = quoteattr(chk.get("test"))
            if kind == "failed-assert":
                w(f'<xsl:choose><xsl:when test={test}/><xsl:otherwise>{body}</xsl:otherwise></xsl:choose>')
            else:
                w(f'<xsl:if test={test}>{body}</xsl:if>')
        w(f'<xsl:apply-templates select="*" mode="M{i}"/></xsl:template>')
    w(f'<xsl:template match="text()" priority="-1" mode="M{i}"/>')
    w(f'<xsl:template match="@*|node()" priority="-2" mode="M{i}"><xsl:apply-templates select="*" mode="M{i}"/></xsl:template>')
w('</xsl:stylesheet>')
print("\n".join(out))
