## Mesure rapide, même protocole que go/rules BenchmarkEN16931_base :
## lecture XML + validation, processus chaud.
## nim c -d:release -r tests/bench_base.nim
import std/[monotimes, times]
import ../src/[generateur, dom]

validateurSchematron(peppol, "../../schematron/peppol_en16931_ubl.sch")
validateurSchematron(en16931, "../../schematron/en16931_ubl.sch")

let xml = readFile("../tests/fixtures/examples/base-example.xml")

template mesurer(titre: string, corps: untyped) =
  for _ in 1 .. 200: corps                       # chauffe
  const N = 3000
  let t0 = getMonoTime()
  for _ in 1 .. N: corps
  echo titre, " : ", (getMonoTime() - t0).inNanoseconds div N div 1000, " µs"

mesurer("lecture seule      "):
  var noms = en16931Interner()
  discard chargerDoc(xml, noms)
mesurer("EN16931 (lecture + validation)"):
  var noms = en16931Interner()
  let c = chargerDoc(xml, noms)
  if c.ok: discard en16931Valider(c.doc, noms)
mesurer("Peppol  (lecture + validation)"):
  var noms = peppolInterner()
  let c = chargerDoc(xml, noms)
  if c.ok: discard peppolValider(c.doc, noms)
