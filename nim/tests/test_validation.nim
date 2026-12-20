## nim c -r tests/test_validation.nim   (depuis nim/)
import std/[unittest, algorithm, os, strutils]
import ../src/[generateur, dom]

validateurSchematron(test, "../../schematron/test_peppol.sch")

proc valider(fichier: string): seq[Erreur] =
  var noms = testInterner()
  let c = chargerDoc(readFile(fichier), noms)
  doAssert c.ok, c.erreur
  testValider(c.doc, noms)

func ids(es: seq[Erreur]): seq[string] =
  for e in es: result.add e.id
  result.sort

suite "test_peppol, comparé au générateur Rust":
  test "tout est traduit":
    check testNonTraduites.len == 0
    check testNbAssertions == 8

  test "facture valide : aucune erreur":
    check valider("../tests/fixtures/test_valid.xml").len == 0

  test "facture invalide : mêmes erreurs que Rust (src/lib.rs)":
    let es = valider("../tests/fixtures/test_invalid.xml")
    check ids(es) == @["T-01", "T-03", "T-04", "T-05", "T-06", "T-07", "T-08", "T-08"]
    for e in es:
      if e.id == "T-05":
        check e.chemin == "/Invoice[1]/InvoiceLine[1]"
        check e.flag == "fatal"

validateurSchematron(peppol, "../../schematron/peppol_en16931_ubl.sch")
validateurSchematron(en16931, "../../schematron/en16931_ubl.sch")

suite "jeux réels, sur les factures officielles":
  test "Peppol et EN16931 : tout est traduit":
    check peppolNonTraduites.len == 0
    check en16931NonTraduites.len == 0

  # Même attente que le test Rust official_examples_are_valid : aucune
  # erreur fatale (sur les règles traduites), sauf sales-order-example.
  for jeu in ["peppol", "en16931"]:
    test "aucune erreur fatale : " & jeu:
      var fautes: seq[string]
      for f in walkFiles("../tests/fixtures/examples/*.xml"):
        let nomF = f.extractFilename
        if nomF == "sales-order-example.xml": continue
        if jeu == "peppol" and nomF.startsWith("en-"): continue
        var es: seq[Erreur]
        if jeu == "peppol":
          var noms = peppolInterner()
          let c = chargerDoc(readFile(f), noms)
          if c.ok: es = peppolValider(c.doc, noms)
        else:
          var noms = en16931Interner()
          let c = chargerDoc(readFile(f), noms)
          if c.ok: es = en16931Valider(c.doc, noms)
        for e in es:
          if e.flag == "fatal": fautes.add nomF & " : " & e.id & " " & e.chemin
      for x in fautes[0 ..< min(15, fautes.len)]: echo "      ", x
      check fautes.len == 0

suite "assertion native (natif.nim)":
  proc facture(numero: string): string =
    """<Invoice xmlns="urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
         xmlns:cbc="urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2">
       <cbc:EndpointID schemeID="0007">""" & numero & "</cbc:EndpointID></Invoice>"

  proc ids049(xml: string): int =
    var noms = peppolInterner()
    let c = chargerDoc(xml, noms)
    doAssert c.ok, c.erreur
    for e in peppolValider(c.doc, noms):
      if e.id == "PEPPOL-COMMON-R049": inc result

  test "PEPPOL-COMMON-R049 : clé de Luhn écrite à la main":
    check peppolNonTraduites.len == 0             # tout est traduit (étape 6)
    check ids049(facture("5560360793")) == 0      # numéro valide
    check ids049(facture("5560360794")) == 1      # mauvaise clé
    check ids049(facture("55603607")) == 1        # mauvaise longueur
