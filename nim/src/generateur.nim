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
import modele, interning
export modele, interning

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

# --- Étape 2 : les noms cités par le Schematron -------------------------

func estDebutNom(c: char): bool = c in {'a'..'z', 'A'..'Z', '_'}
func estCarNom(c: char): bool = c in {'a'..'z', 'A'..'Z', '0'..'9', '_', '-', '.'}

func nomsDansXPath*(xpath: string, ns: openArray[Liaison]): seq[string] =
  ## Repère, sans parser tout le XPath, les noms qualifiés `pfx:local`
  ## (pfx déclaré par <ns>) et les attributs `@nom`, en notation de Clark.
  ## Ignore les littéraux '…', les appels de fonction `pfx:f(` et `pfx:*`.
  var i = 0
  while i < xpath.len:
    let c = xpath[i]
    if c in {'\'', '"'}:                      # littéral : on saute jusqu'à la fin
      inc i
      while i < xpath.len and xpath[i] != c: inc i
      inc i
    elif c == '@' and i + 1 < xpath.len and estDebutNom(xpath[i + 1]):
      var j = i + 1
      while j < xpath.len and estCarNom(xpath[j]): inc j
      if not (j < xpath.len and xpath[j] == ':'):   # @pfx:x : rare, ignoré ici
        result.add clark("", xpath[i + 1 ..< j])
      i = j
    elif estDebutNom(c) and (i == 0 or not estCarNom(xpath[i - 1])):
      var j = i
      while j < xpath.len and estCarNom(xpath[j]): inc j
      let pfx = xpath[i ..< j]
      if j + 1 < xpath.len and xpath[j] == ':' and estDebutNom(xpath[j + 1]):
        var k = j + 1
        while k < xpath.len and estCarNom(xpath[k]): inc k
        var m = k
        while m < xpath.len and xpath[m] == ' ': inc m
        let estFonction = m < xpath.len and xpath[m] == '('
        if not estFonction:
          for l in ns:
            if l.prefixe == pfx:
              result.add clark(l.uri, xpath[j + 1 ..< k])
              break
        i = k
      else:
        i = j
    else:
      inc i

func nomsCites*(s: Schematron): seq[string] =
  ## Tous les noms cités, sans doublon, dans l'ordre d'apparition :
  ## leur position devient leur `Sym`, fixée à la compilation.
  for r in s.regles:
    for n in nomsDansXPath(r.context, s.ns):
      if n notin result: result.add n
    for a in r.asserts:
      for n in nomsDansXPath(a.test, s.ns):
        if n notin result: result.add n

macro nomsSchematron*(nom: untyped, chemin: static string): untyped =
  ## Génère, pour le jeu `nom` :
  ##   const <nom>Noms*: array[N, string]   les noms cités ; Sym = position
  ##   const <nom>Ns*: seq[Liaison]          les préfixes du Schematron
  ##   proc  <nom>Interner*(): Interner      pré-rempli avec ces noms
  let s = lireSchematron(staticRead(chemin), chemin)
  let noms = nomsCites(s)
  let nomNoms = ident($nom & "Noms")
  let nomNs = ident($nom & "Ns")
  let nomInterner = ident($nom & "Interner")
  let litNoms = newLit(noms)
  let litNs = newLit(s.ns)
  result = quote do:
    const `nomNoms`* = `litNoms`
    const `nomNs`*: seq[Liaison] = `litNs`
    proc `nomInterner`*(): Interner {.raises: [].} = initInterner(`nomNoms`)
  when defined(voirGenere):
    echo result.repr

func symDe*(noms: openArray[string], ns: openArray[Liaison], qnom: string): Sym =
  ## `const s = symDe(peppolNoms, peppolNs, "cbc:ID")` : résolu à la
  ## compilation, `s` vaut un simple littéral `Sym(k)`.
  let r = nomsDansXPath(qnom, ns)
  if r.len != 1: return SymAucun
  for k, n in noms:
    if n == r[0]: return Sym(k.int32)
  SymAucun
