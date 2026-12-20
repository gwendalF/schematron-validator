## schcat : interroge les catalogues générés à la compilation.
##
##   schcat                       résumé des jeux de règles
##   schcat <jeu>                 liste les assertions du jeu
##   schcat <jeu> <id>            détail d'une assertion
##
## Aucune exception ne s'échappe : le compilateur le vérifie avec
## `{.raises: [].}` sur `principal`.

import std/[os, strutils]
import generateur

catalogueSchematron(test, "../../schematron/test_peppol.sch")
catalogueSchematron(peppol, "../../schematron/peppol_en16931_ubl.sch")
catalogueSchematron(en16931, "../../schematron/en16931_ubl.sch")

type Jeu = object
  nom: string
  regles: seq[RegleInfo]
  chercher: proc (id: string): int {.nimcall, raises: [].}

let jeux = [
  Jeu(nom: "test_peppol", regles: testRegles, chercher: testChercher),
  Jeu(nom: "peppol_en16931_ubl", regles: peppolRegles, chercher: peppolChercher),
  Jeu(nom: "en16931_ubl", regles: en16931Regles, chercher: en16931Chercher),
]

proc ecrire(s: string) {.raises: [].} =
  ## `echo` peut lever IOError (sortie fermée) : on l'ignore volontairement.
  try: stdout.writeLine(s)
  except IOError: discard

proc principal(args: seq[string]): int {.raises: [].} =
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
