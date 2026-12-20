## Les tests unitaires officiels OpenPEPPOL (rules/unit-UBL-*), comme
## tests/peppol_unit.rs : <success>ID</success> = la règle ne doit pas se
## déclencher, <error>/<warning> = elle doit se déclencher. Une validation
## Peppol = règles EN16931 + règles Peppol.
## nim c -d:release -r tests/test_peppol_unit.nim   (depuis nim/)
import std/[unittest, os, strutils, sets, algorithm]
import ../genere/[en16931_ubl, peppol]

const Vefa = "http://difi.no/xsd/vefa/validator/1.0"

proc local(noms: Interner, s: Sym): string =
  let n = noms.nom(s)
  let k = n.rfind('}')
  if k >= 0: n[k + 1 .. ^1] else: n

proc declenchees(xml: string): HashSet[string] =
  for j in [en16931UblJeu, peppolJeu]:
    var noms = j.interner()
    let c = chargerDoc(xml, noms)
    if not c.ok: continue
    for e in j.valider(c.doc, noms): result.incl e.id

suite "tests unitaires OpenPEPPOL":
  test "attentes success / error / warning":
    var (verifs, echecs, nonVerifiables) = (0, newSeq[string](), newSeq[string]())
    var nonTraduites: HashSet[string]
    for j in [en16931UblJeu, peppolJeu]:
      for (id, _) in j.nonTraduites: nonTraduites.incl id
    var fichiers: seq[string]
    for f in walkFiles("../tests/fixtures/peppol-unit/*.xml"): fichiers.add f
    fichiers.sort
    for f in fichiers:
      var noms = initInterner([])
      let lu = chargerDoc(readFile(f), noms)
      if not lu.ok:
        echecs.add f.extractFilename & " : illisible (" & lu.erreur & ")"
        continue
      let d = lu.doc
      for t in d.enfants(d.racine):
        if noms.nom(d.noeuds[t].nom) != clark(Vefa, "test"): continue
        var facture = Aucun
        var attentes: seq[(string, bool)]
        for x in d.enfants(t):
          let nom = noms.nom(d.noeuds[x].nom)
          if uriDe(nom) != Vefa:
            if facture == Aucun: facture = x
          elif local(noms, d.noeuds[x].nom) == "assert":
            for a in d.enfants(x):
              let genre = local(noms, d.noeuds[a].nom)
              let id = d.texteDe(d.noeuds[a].texte).strip
              if genre == "success": attentes.add (id, false)
              elif genre in ["error", "warning"]: attentes.add (id, true)
        if facture == Aucun: continue
        let vues = declenchees(serialiser(d, noms, facture))
        for (id, doit) in attentes:
          inc verifs
          if (id in vues) != doit:
            let msg = f.extractFilename & " : " & id & " attendu " &
                      (if doit: "déclenché" else: "non déclenché")
            # une règle non traduite ne peut pas se déclencher : c'est connu
            if doit and id in nonTraduites: nonVerifiables.add msg
            else: echecs.add msg
    echo "      ", verifs, " vérifications : ", verifs - echecs.len - nonVerifiables.len,
         " réussies, ", nonVerifiables.len, " sur des règles non traduites, ",
         echecs.len, " échecs"
    for e in echecs[0 ..< min(40, echecs.len)]: echo "      ", e
    check verifs > 500
    check echecs.len == 0
