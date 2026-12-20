## Les jeux France comparés à Saxon-HE sur les factures officielles
## (tests/fixtures/france/saxon_refs.json, généré par scripts/gen_fr_refs.py).
## nim c -d:release -r tests/test_france.nim   (depuis nim/)
import std/[unittest, json, os, re, strutils, algorithm, tables]
import ../jeux/tous

func cleSaxon(fichierSch: string): string =
  ## Même calcul que pkg_of() dans scripts/gen_fr_refs.py.
  var s = fichierSch
  let k = s.find("france/")
  if k >= 0: s = s[k + "france/".len .. ^1]
  if s.endsWith(".sch"): s = s[0 ..< s.len - 4]
  var r = ""
  for ch in s:
    if ch.isAlphaNumeric: r.add ch.toLowerAscii
  r.replace("schematron", "")

suite "France, comparé à Saxon":
  test "mêmes erreurs que Saxon sur les factures officielles":
    let refs = parseFile("../tests/fixtures/france/saxon_refs.json")
    var parCle: Table[string, Jeu]
    for j in tousLesJeux(): parCle[cleSaxon(j.fichier)] = j
    var (comparaisons, sansJeu) = (0, 0)
    var ecarts: seq[string]
    for cle, fichiers in refs.pairs:
      # les fichiers BR-FR identiques (Factur-X / CII, EXTENDED / EN16931)
      # n'ont qu'un module : celui de la variante EN16931
      var c = cle
      if c notin parCle:
        for (motif, famille) in [("brfrflux2cii", "ciien16931"), ("brfrflux2ubl", "ublen16931")]:
          let k = c.find(motif)
          if k >= 0: c = famille & c[k .. ^1]
      if c notin parCle:
        inc sansJeu
        continue
      let j = parCle[c]
      for f, attendu in fichiers.pairs:
        var xml = readFile("../tests/fixtures/france/" & f)
        if xml.startsWith("\xEF\xBB\xBF"): xml = xml[3 .. ^1]       # BOM
        var noms = j.interner()
        let lu = chargerDoc(xml, noms)
        if not lu.ok:
          ecarts.add j.nom & " / " & f & " : XML refusé (" & lu.erreur & ")"
          continue
        var obtenu: seq[string]
        for e in j.valider(lu.doc, noms): obtenu.add e.id
        obtenu.sort
        var voulu: seq[string]
        for x in attendu: voulu.add x.getStr
        if obtenu != voulu:
          ecarts.add j.nom & " / " & f & " : nim " & $obtenu & " saxon " & $voulu
        inc comparaisons
    echo "      ", comparaisons, " comparaisons, ", ecarts.len, " écarts, ",
         sansJeu, " jeux de référence sans module"
    for e in ecarts[0 ..< min(20, ecarts.len)]: echo "      ", e
    check comparaisons > 200
    check ecarts.len == 0
