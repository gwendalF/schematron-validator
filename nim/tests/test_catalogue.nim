## nim c -r tests/test_catalogue.nim
import std/unittest
import ../src/generateur

catalogueSchematron(test, "../../schematron/test_peppol.sch")
catalogueSchematron(peppol, "../../schematron/peppol_en16931_ubl.sch")
catalogueSchematron(en16931, "../../schematron/en16931_ubl.sch")

suite "catalogue généré à la compilation":
  test "mêmes nombres d'assertions que le générateur Rust":
    check testRegles.len == 8
    check peppolRegles.len == 294
    check en16931Regles.len == 982

  test "recherche par id":
    let i = peppolChercher("PEPPOL-EN16931-R001")
    check i >= 0
    check peppolRegles[i].test == "cbc:ProfileID"
    check peppolChercher("n'existe pas") == -1

  test "report distingué d'assert":
    var reports = 0
    for r in testRegles:
      if r.genre == "report": inc reports
    check reports == 1

  test "le même code de lecture donne le même résultat à l'exécution":
    let s = lireSchematron(readFile("../schematron/test_peppol.sch"), "test_peppol.sch")
    var n = 0
    for r in s.regles: n += r.asserts.len
    check n == testRegles.len

  test "XML mal formé : ValueError, pas de crash":
    expect ValueError:
      discard lireSchematron("<schema><rule><assert", "casse.sch")
