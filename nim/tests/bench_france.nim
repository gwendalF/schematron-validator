## Vitesse sur les factures France officielles (tests/fixtures/france), par
## flux : le jeu principal seul, puis tous les jeux du flux (règles
## EN16931/EXTENDED + BR-FR + avertissements) avec une seule lecture.
## nim c -d:release -r tests/bench_france.nim      (après nim genere)
import std/[monotimes, times, os, strutils, tables]
import ../genere/tous

let parNom = block:
  var t: Table[string, Jeu]
  for j in tousLesJeux(): t[j.nom] = j
  t

const Flux = [
  ("UBL EN16931", "UBL/EN16931", @["frUblEn16931", "frUblBrfr", "frUblBrfrWarning"]),
  ("UBL EXTENDED-CTC-FR", "UBL/EXTENDED-CTC-FR", @["frUblExtended", "frUblBrfr", "frUblBrfrWarning"]),
  ("CII EN16931", "CII/EN16931", @["frCiiEn16931", "frCiiBrfr", "frCiiBrfrWarning"]),
  ("CII EXTENDED-CTC-FR", "CII/EXTENDED-CTC-FR", @["frCiiExtended", "frCiiBrfr", "frCiiBrfrWarning"]),
  ("Factur-X BASICWL", "FX/BASICWL", @["frFxBasicwl", "frCiiBrfr", "frCiiBrfrWarning"]),
  ("Factur-X EN16931", "FX/EN16931", @["frFxEn16931", "frCiiBrfr", "frCiiBrfrWarning"]),
  ("Factur-X EXTENDED", "FX/EXTENDED", @["frFxExtended", "frCiiBrfr", "frCiiBrfrWarning"]),
  ("CDAR (cycle de vie)", "CDAR", @["frCdar", "frCdarWarning"])]

template mesurer(xmls: seq[string], corps: untyped): float =
  ## µs par document, minimum de 7 séries
  var meilleur = high(int64)
  for _ in 1 .. 7:
    let t0 = getMonoTime()
    for _ in 1 .. 20:
      for xml {.inject.} in xmls: corps
    meilleur = min(meilleur, (getMonoTime() - t0).inNanoseconds div 20)
  meilleur.float / 1000 / xmls.len.float

let racine = currentSourcePath().parentDir.parentDir.parentDir / "tests" / "fixtures" / "france"
echo alignLeft("flux", 22), align("factures", 9), align("jeu principal", 15), align("flux complet", 14)
for (titre, dossier, noms) in Flux:
  var xmls: seq[string]
  for f in walkFiles(racine / dossier / "*.xml"):
    var x = readFile(f)
    if x.startsWith("\xEF\xBB\xBF"): x = x[3 .. ^1]
    xmls.add x
  var jeux: seq[Jeu]
  for n in noms: jeux.add parNom[n]
  let principal = mesurer(xmls):
    discard validerJeux([jeux[0]], xml)
  let complet = mesurer(xmls):
    discard validerJeux(jeux, xml)
  echo alignLeft(titre, 22), align($xmls.len, 9),
       align($int(principal + 0.5) & " µs", 15),
       align($int(complet + 0.5) & " µs", 14)
