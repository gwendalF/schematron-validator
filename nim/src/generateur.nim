## Le générateur : une macro qui lit un .sch PENDANT la compilation et
## produit de l'AST Nim (jamais de code sous forme de chaîne).
##
##   catalogueSchematron(peppol, "../schematron/peppol_en16931_ubl.sch")
##
## génère, dans le module appelant :
##
##   const peppolRegles*: seq[RegleInfo] = @[...]           # via newLit
##   proc peppolChercher*(id: string): int {.raises: [].} = # via un `case`
##     case id
##     of "PEPPOL-EN16931-R001": 0
##     ...
##     else: -1

import std/macros
import modele
export modele

type
  RegleInfo* = object
    ## Une assertion « à plat », avec le contexte de sa règle.
    id*, flag*, context*, test*, message*: string
    genre*: Genre

func aPlat(s: Schematron): seq[RegleInfo] =
  for r in s.regles:
    for a in r.asserts:
      result.add RegleInfo(id: a.id, flag: a.flag, context: r.context,
                           test: a.test, message: a.message, genre: a.genre)

macro catalogueSchematron*(nom: untyped, chemin: static string): untyped =
  ## `nom` est un identifiant (pas une chaîne) : il sert de préfixe aux
  ## symboles générés.
  let infos = aPlat(lireSchematron(staticRead(chemin), chemin))

  # Les noms des symboles générés, construits à partir de `nom`.
  let nomRegles = ident($nom & "Regles")
  let nomChercher = ident($nom & "Chercher")
  let paramId = ident("id")

  # 1) Les données : `newLit` transforme une valeur connue à la compilation
  #    (ici une seq d'objets) en l'AST du littéral correspondant.
  let donnees = newLit(infos)

  # 2) La recherche par identifiant : un `case` sur chaînes, construit nœud
  #    par nœud. Nim compile un `case` de chaînes en recherche par hachage.
  let leCase = nnkCaseStmt.newTree(paramId)
  var dejaVus: seq[string]
  for i, info in infos:
    if info.id.len == 0 or info.id in dejaVus:
      continue                     # un id vide ou en double ne peut pas être une branche
    dejaVus.add info.id
    leCase.add nnkOfBranch.newTree(newLit(info.id), newLit(i))
  leCase.add nnkElse.newTree(newLit(-1))

  result = quote do:
    const `nomRegles`*: seq[RegleInfo] = `donnees`

    proc `nomChercher`*(`paramId`: string): int {.raises: [].} =
      ## Indice de l'assertion dans le catalogue, ou -1.
      `leCase`

  when defined(voirGenere):
    echo result.repr               # nim c -d:voirGenere … pour voir l'AST
