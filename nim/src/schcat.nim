## schcat : interroge les catalogues générés à la compilation.
##
##   schcat                       résumé des jeux de règles
##   schcat <jeu>                 liste les assertions du jeu
##   schcat <jeu> <id>            détail d'une assertion
##   schcat doc <jeu> <xml> [n]   charge une facture (DOM compact + interning),
##                                affiche des statistiques et le temps moyen
##                                de lecture sur n passes
##
## Aucune exception ne s'échappe : le compilateur le vérifie avec
## `{.raises: [].}` sur `principal`.

import std/[os, strutils, monotimes, times, algorithm]
import generateur, dom

catalogueSchematron(test, "../../schematron/test_peppol.sch")
catalogueSchematron(peppol, "../../schematron/peppol_en16931_ubl.sch")
catalogueSchematron(en16931, "../../schematron/en16931_ubl.sch")
nomsSchematron(test, "../../schematron/test_peppol.sch")
nomsSchematron(peppol, "../../schematron/peppol_en16931_ubl.sch")
nomsSchematron(en16931, "../../schematron/en16931_ubl.sch")

type Jeu = object
  nom: string
  regles: seq[RegleInfo]
  chercher: proc (id: string): int {.nimcall, raises: [].}
  interner: proc (): Interner {.nimcall, raises: [].}

let jeux = [
  Jeu(nom: "test_peppol", regles: testRegles, chercher: testChercher, interner: testInterner),
  Jeu(nom: "peppol_en16931_ubl", regles: peppolRegles, chercher: peppolChercher, interner: peppolInterner),
  Jeu(nom: "en16931_ubl", regles: en16931Regles, chercher: en16931Chercher, interner: en16931Interner),
]

proc ecrire(s: string) {.raises: [].} =
  ## `echo` peut lever IOError (sortie fermée) : on l'ignore volontairement.
  try: stdout.writeLine(s)
  except IOError: discard

proc trouverJeu(nom: string): int =
  result = -1
  for i, j in jeux:
    if j.nom == nom: result = i

proc commandeDoc(args: seq[string]): int {.raises: [].} =
  ## schcat doc <jeu> <fichier.xml> [passes]
  if args.len < 3:
    ecrire("usage : schcat doc <jeu> <fichier.xml> [passes]")
    return 2
  let k = trouverJeu(args[1])
  if k < 0:
    ecrire("jeu inconnu : " & args[1])
    return 2
  var passes = 1
  if args.len >= 4:
    try: passes = max(1, parseInt(args[3]))
    except ValueError:
      ecrire("nombre de passes invalide : " & args[3])
      return 2
  var xml: string
  try: xml = readFile(args[2])
  except IOError as e:
    ecrire("lecture impossible : " & e.msg)
    return 1

  var noms = jeux[k].interner()
  let c = chargerDoc(xml, noms)
  if not c.ok:
    ecrire("XML invalide : " & c.erreur)
    return 1
  let d = c.doc

  # Statistiques : combien d'éléments portent un nom cité par les règles ?
  var parSym = newSeq[int](noms.len)
  var elementsConnus = 0
  for n in d.noeuds:
    let s = int(int32(n.nom))
    if s >= 0 and s < parSym.len: inc parSym[s]
    if noms.estConnu(n.nom): inc elementsConnus
  ecrire("éléments        : " & $d.noeuds.len & " (" & $elementsConnus & " avec un nom cité par les règles)")
  ecrire("attributs       : " & $d.attrs.len)
  ecrire("texte           : " & $d.texte.len & " octets")
  ecrire("noms internés   : " & $noms.len & " dont " & $noms.nbConnus & " fixés à la compilation")
  var inconnus: seq[(int, string)]
  for s in noms.nbConnus ..< noms.len:
    if parSym[s] > 0: inconnus.add (parSym[s], noms.nom(Sym(s.int32)))
  if inconnus.len > 0:
    inconnus.sort(proc (a, b: (int, string)): int = cmp(b[0], a[0]))
    ecrire("noms absents des règles (ignorés par la validation) :")
    for i in 0 ..< min(5, inconnus.len):
      ecrire("  " & align($inconnus[i][0], 5) & "  " & inconnus[i][1])

  # Temps de lecture : interner neuf à chaque passe, comme en production.
  let t0 = getMonoTime()
  var total = 0
  for _ in 1 .. passes:
    var n2 = jeux[k].interner()
    let c2 = chargerDoc(xml, n2)
    if c2.ok: total += c2.doc.noeuds.len
  let us = (getMonoTime() - t0).inMicroseconds.float / passes.float
  ecrire("lecture         : " & formatFloat(us, ffDecimal, 1) & " µs par document (" & $passes & " passes)")
  if total == 0: return 1
  0

proc principal(args: seq[string]): int {.raises: [].} =
  if args.len > 0 and args[0] == "doc":
    return commandeDoc(args)
  if args.len == 0:
    for j in jeux:
      ecrire(alignLeft(j.nom, 22) & $j.regles.len & " assertions")
    return 0
  var trouve = -1
  for i, j in jeux:
    if j.nom == args[0]: trouve = i
  if trouve < 0:
    ecrire("jeu inconnu : " & args[0])
    return 2
  let j = jeux[trouve]
  if args.len == 1:
    for r in j.regles:
      ecrire(alignLeft(r.id, 24) & alignLeft(r.flag, 8) & r.context)
    return 0
  let i = j.chercher(args[1])
  if i < 0 or i >= j.regles.len:
    ecrire("assertion inconnue : " & args[1])
    return 1
  let r = j.regles[i]
  ecrire("id      : " & r.id & " (" & $r.genre & ", " & r.flag & ")")
  ecrire("contexte: " & r.context)
  ecrire("test    : " & r.test)
  ecrire("message : " & r.message)
  0

when isMainModule:
  quit(principal(commandLineParams()))
