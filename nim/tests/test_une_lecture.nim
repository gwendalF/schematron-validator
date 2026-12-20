## Une lecture pour plusieurs jeux (dom.reetiqueter, rt.validerJeux) :
## valider le document renuméroté donne exactement les erreurs d'une lecture
## dédiée, sur le corpus d'exemples et les tests unitaires Peppol.
## nim c -r -d:release tests/test_une_lecture.nim      (après nim genere)
import std/[unittest, os]
import ../genere/[peppol, en16931_ubl]

proc direct(jeu: Jeu, xml: string): seq[Erreur] =
  var n = jeu.interner()
  let c = chargerDoc(xml, n)
  if c.ok: result = jeu.valider(c.doc, n)

suite "une lecture, plusieurs jeux":
  test "mêmes erreurs qu'une lecture par jeu":
    var nb = 0
    let fixtures = currentSourcePath().parentDir.parentDir.parentDir / "tests" / "fixtures"
    for motif in ["examples/*.xml", "peppol-unit/*.xml"]:
      for f in walkFiles(fixtures / motif):
        let xml = readFile(f)
        for ordre in [@[en16931UblJeu, peppolJeu], @[peppolJeu, en16931UblJeu]]:
          let v = validerJeux(ordre, xml)
          if v.erreurXml.len > 0: continue
          check v.erreurs.len == 2
          for k in 0 .. 1:
            let attendu = direct(ordre[k], xml)
            if v.erreurs[k] != attendu:
              checkpoint f & " : " & ordre[k].nom
              check v.erreurs[k] == attendu
        inc nb
    check nb > 150                       # 29 exemples + 160 tests Peppol

  test "XML invalide : l'erreur, pas d'exception":
    let v = validerJeux([en16931UblJeu, peppolJeu], "<Invoice><a></Invoice>")
    check v.erreurXml.len > 0
    check v.erreurs.len == 0
