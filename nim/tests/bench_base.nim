## Mesure rapide sur base-example.xml (minimum de 9 séries), même protocole
## que go/rules BenchmarkEN16931_base : lecture XML + validation, processus chaud.
## nim c -d:release -r tests/bench_base.nim   (après nim genere)
import std/[monotimes, times]
import ../genere/[peppol, en16931_ubl]
let xml = readFile("../tests/fixtures/examples/base-example.xml")
template mesurer(titre: string, corps: untyped) =
  var meilleur = high(int64)
  for _ in 1 .. 9:
    let t0 = getMonoTime()
    for _ in 1 .. 500: corps
    meilleur = min(meilleur, (getMonoTime() - t0).inNanoseconds div 500)
  echo titre, " : ", meilleur div 1000, " µs"
var n0 = peppolInterner()
let c0 = chargerDoc(xml, n0)
var n1 = en16931UblInterner()
let c1 = chargerDoc(xml, n1)
mesurer("lecture                 "):
  var n = en16931UblInterner()
  discard chargerDoc(xml, n)
mesurer("validation Peppol seule "): discard peppolValider(c0.doc, n0)
mesurer("validation EN16931 seule"): discard en16931UblValider(c1.doc, n1)
mesurer("Peppol (lecture + valid.)"):
  var n = peppolInterner()
  let c = chargerDoc(xml, n)
  if c.ok: discard peppolValider(c.doc, n)
mesurer("EN16931 (lecture + valid.)"):
  var n = en16931UblInterner()
  let c = chargerDoc(xml, n)
  if c.ok: discard en16931UblValider(c.doc, n)

# --- Même protocole que benches/validate.rs (Rust) : le corpus entier --------
import std/os
var corpus: seq[string]
for f in walkFiles("../tests/fixtures/examples/*.xml"): corpus.add readFile(f)
template mesurerCorpus(titre: string, corps: untyped) =
  var meilleur = high(int64)
  for _ in 1 .. 7:
    let t0 = getMonoTime()
    for _ in 1 .. 10:
      for xml {.inject.} in corpus: corps
    meilleur = min(meilleur, (getMonoTime() - t0).inNanoseconds div 10)
  echo titre, " : ", formatFloat(meilleur.float / 1e6, ffDecimal, 2), " ms (", corpus.len, " factures)"
import std/strutils
mesurerCorpus("corpus, lecture seule     "):
  var n = en16931UblInterner()
  discard chargerDoc(xml, n)
mesurerCorpus("corpus, EN16931           "):
  var n = en16931UblInterner()
  let c = chargerDoc(xml, n)
  if c.ok: discard en16931UblValider(c.doc, n)
mesurerCorpus("corpus, EN16931 + Peppol  "):
  var n = en16931UblInterner()
  let c = chargerDoc(xml, n)
  if c.ok:
    discard en16931UblValider(c.doc, n)
    var n2 = peppolInterner()
    let d2 = reetiqueter(c.doc, n, n2)  # une seule lecture : noms renumérotés pour Peppol
    discard peppolValider(d2, n2)
mesurerCorpus("corpus, EN16931 + Peppol, 2 lectures"):
  var n = en16931UblInterner()
  let c = chargerDoc(xml, n)
  if c.ok: discard en16931UblValider(c.doc, n)
  var n2 = peppolInterner()
  let c2 = chargerDoc(xml, n2)
  if c2.ok: discard peppolValider(c2.doc, n2)
