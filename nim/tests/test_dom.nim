## nim c -r tests/test_dom.nim   (depuis nim/)
import std/[unittest, os, strutils]
import ../src/[generateur, dom]

nomsSchematron(peppol, "../../schematron/peppol_en16931_ubl.sch")

const
  uriCbc = "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"
  sId = symDe(peppolNoms, peppolNs, "cbc:ID")          # calculé à la compilation
  sCurrency = symDe(peppolNoms, peppolNs, "@currencyID")

suite "noms cités par les règles":
  test "extraction depuis un XPath":
    let ns = [Liaison(prefixe: "cbc", uri: "U")]
    check nomsDansXPath("cbc:A and @b", ns) == @["{U}A", "b"]
    check nomsDansXPath("'cbc:Pas' = cbc:Oui", ns) == @["{U}Oui"]     # littéral ignoré
    check nomsDansXPath("cbc:fonction(cbc:X)", ns) == @["{U}X"]       # appel ignoré
    check nomsDansXPath("cbc:* | inconnu:Y", ns).len == 0

  test "ids fixés à la compilation = ids de l'interner":
    check sId != SymAucun
    check sCurrency != SymAucun
    var it = peppolInterner()
    check it.intern(clark(uriCbc, "ID")) == sId
    check it.intern("currencyID") == sCurrency
    check it.estConnu(sId)
    let nouveau = it.intern("{x}PasDansLesRegles")
    check not it.estConnu(nouveau)
    check it.intern("{x}PasDansLesRegles") == nouveau             # stable

suite "DOM compact":
  test "espaces de noms : préfixe libre, défaut, attribut sans préfixe":
    var it = peppolInterner()
    let c = chargerDoc("""<x:Invoice xmlns:x="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
      xmlns:b="""" & uriCbc & """"><b:ID currencyID="EUR">7</b:ID>
      <ID xmlns="""" & uriCbc & """">8</ID><ID>pas cbc</ID></x:Invoice>""", it)
    check c.ok
    if c.ok:
      let d = c.doc
      var ids: seq[string]
      for e in d.enfants(d.racine):
        if d.noeuds[e].nom == sId: ids.add d.texteDe(d.noeuds[e].texte)
      check ids == @["7", "8"]                  # le 3e ID n'est pas dans cbc
      let n1 = d.noeuds[d.noeuds[0].premierEnfant]
      check n1.attrsFin - n1.attrsDebut == 1
      check d.attrs[n1.attrsDebut].nom == sCurrency
      check d.texteDe(d.attrs[n1.attrsDebut].valeur) == "EUR"

  test "documents invalides : une erreur, jamais d'exception":
    for xml in ["", "<a>", "<a></b>", "</a>", "<a/><b/>", "<p:a/>",
                "<a>&inconnue;</a>", "<a x='1' x='2'/>", "\0\xff<a"]:
      var it = peppolInterner()
      let c = chargerDoc(xml, it)
      check not c.ok
      if c.ok: checkpoint("accepté à tort : " & xml.escape)

  test "toutes les factures d'exemple se chargent":
    var n = 0
    for f in walkFiles("../tests/fixtures/examples/*.xml"):
      var it = peppolInterner()
      let c = chargerDoc(readFile(f), it)
      check c.ok
      if not c.ok: checkpoint(f & " : " & c.erreur)
      inc n
    check n > 20

  test "factures tronquées à toutes les positions : pas de crash":
    let xml = readFile("../tests/fixtures/examples/base-example.xml")
    var acceptees = 0
    for fin in countup(0, xml.len - 1, 7):
      var it = peppolInterner()
      if chargerDoc(xml[0 ..< fin], it).ok: inc acceptees
    check acceptees == 0          # un document coupé n'est jamais « valide »
