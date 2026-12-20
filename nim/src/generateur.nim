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

import std/[macros, strutils]
import std/os
import modele, interning, xpath, traducteur, rt, natif
export modele, interning, rt, natif

func aPlat(s: Schematron): seq[RegleInfo] =
  for r in s.regles:
    for a in r.asserts:
      result.add RegleInfo(id: a.id, flag: a.flag, context: r.context,
                           test: a.test, message: a.message, genre: $a.genre)

proc genererCatalogue(nom: NimNode, s: Schematron): NimNode =
  ## const <nom>Regles et proc <nom>Chercher (voir catalogueSchematron).
  let infos = aPlat(s)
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

macro catalogueSchematron*(nom: untyped, chemin: static string): untyped =
  ## `nom` est un identifiant (pas une chaîne) : il sert de préfixe aux
  ## symboles générés.
  result = genererCatalogue(nom, lireSchematron(staticRead(chemin), chemin))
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

# --- Étape 3 : le validateur ------------------------------------------------

macro validateurSchematron*(nom: untyped, chemin: static string): untyped =
  ## Traduit tout le Schematron en code Nim. Génère, pour le jeu `nom` :
  ##
  ##   <nom>Valider*(d: Doc, noms: Interner): seq[Erreur]   la validation
  ##   <nom>Interner*(): Interner        à utiliser pour charger le document
  ##   <nom>NonTraduites*: seq[(id, raison)]   ce qui n'a PAS été traduit
  ##   <nom>NbAssertions*: int
  ##
  ## Une proc par règle (le compilateur C digère mieux beaucoup de petites
  ## procs qu'une énorme), et une boucle unique sur les éléments du document.
  let s = lireSchematron(staticRead(chemin), chemin)
  let (d, noms, g, n, erreurs) = (ident"d", ident"noms", ident"g", ident"n", ident"erreurs")
  var c = Ctx(ns: s.ns, noms: nomsCites(s), d: d, it: noms, prefixeNoms: $nom,
              fonctions: s.fonctions, racineSch: chemin.parentDir)
  for l in s.ns:
    if l.uri notin c.uris: c.uris.add l.uri

  var nonTraduites: seq[(string, string)]
  var nbAssertions = 0
  var nbNatives = 0
  var utilises: seq[string]          # entrées de natif.nim effectivement utilisées
  template emettreAvant() =
    ## constantes et procs de fonctions XSLT créées pendant la traduction :
    ## elles doivent précéder le code qui les utilise
    for x in c.avant: result.add x
    c.avant.setLen 0
  let tGlob = ident($nom & "Globales")
  result = newStmtList()

  # 1) Variables globales : un champ de `<nom>Globales` chacune, calculées une
  #    fois par document, avec le nœud document comme contexte.
  let c0 = ident"c0"
  c.item = c0
  var champs = nnkRecList.newTree()
  var calculs = newStmtList()
  var procsGlobales: seq[NimNode]
  for k, v in s.lets:
    try:
      let t = c.traduire(analyserXPath(v.valeur))
      let champ = ident("v" & $k & "_" & v.nom.multiReplace(("-", "_"), (".", "_")))
      champs.add newIdentDefs(champ, nimType(t.typ))
      # une petite proc par variable plutôt qu'une énorme fonction de validation
      let nomCalcul = ident($nom & "Globale" & $k)
      let (code, typ) = (t.code, nimType(t.typ))
      emettreAvant()
      procsGlobales.add quote do:
        proc `nomCalcul`(`d`: Doc, `noms`: Interner, `g`: `tGlob`): `typ` {.raises: [].} =
          let `c0` = docItem()
          `code`
      calculs.add quote do:
        `g`.`champ` = `nomCalcul`(`d`, `noms`, `g`)
      c.vars.add Var(nom: v.nom, code: newDotExpr(g, champ), typ: t.typ)
    except NonSupporte as e:
      # les assertions qui l'utilisent échoueront avec « variable inconnue »
      if defined(detailNonTraduites): warning("$" & v.nom & " : " & e.msg)
  result.add nnkTypeSection.newTree(nnkTypeDef.newTree(tGlob, newEmptyNode(),
    nnkObjectTy.newTree(newEmptyNode(), newEmptyNode(), champs)))
  for p in procsGlobales: result.add p

  # 2) Une proc par règle : variables locales puis assertions. Les règles à
  #    plus de `TailleMorceau` assertions sont découpées en plusieurs procs :
  #    gcc ralentit beaucoup sur les très grosses fonctions.
  const TailleMorceau = 40
  let nomInfos = ident($nom & "Infos")
  var infos: seq[InfoAssertion]          # id, flag, message : indexés par k
  var branches = newSeq[NimNode](s.nbMotifs + 1)    # une chaîne if/elif par motif
  for ri, r in s.regles:
    nbAssertions += r.asserts.len
    let nomProc = ident($nom & "Regle" & $ri)
    let (cr, cs) = (ident"c", ident"cs")
    c.item = cr
    c.itemSeq = cs
    var condMotif: NimNode
    try:
      condMotif = nil
      for m in MotifsNatifs:
        if m.jeu in [$nom, "*"] and m.contexte == r.context:
          condMotif = newCall(ident(m.procNim), d, noms, n)      # écrit à la main
          utilises.add "motif " & r.context
      if condMotif.isNil:
        condMotif = c.motif(n, analyserXPath(r.context))
    except NonSupporte as e:
      for a in r.asserts: nonTraduites.add (a.id, "contexte « " & r.context & " » : " & e.msg)
      continue
    let nbVars = c.vars.len
    var entete = newStmtList(quote do:
      let `cr` = itemDe(`n`)
      let `cs` = @[`cr`])
    # paramètres communs à la règle et à ses morceaux
    var params = @[newEmptyNode(),
      newIdentDefs(d, ident"Doc"), newIdentDefs(noms, ident"Interner"),
      newIdentDefs(g, tGlob), newIdentDefs(n, ident"Idx"),
      newIdentDefs(erreurs, nnkVarTy.newTree(nnkBracketExpr.newTree(ident"seq", ident"Erreur"))),
      newIdentDefs(cr, ident"Item"),
      newIdentDefs(cs, nnkBracketExpr.newTree(ident"seq", ident"Item"))]
    var args = @[d, noms, g, n, erreurs, cr, cs]
    for v in r.lets:
      try:
        let t = c.traduire(analyserXPath(v.valeur))
        let local = ident("l_" & v.nom.multiReplace(("-", "_"), (".", "_")))
        let code = t.code
        entete.add quote do:
          let `local` = `code`
        c.vars.add Var(nom: v.nom, code: local, typ: t.typ)
        params.add newIdentDefs(local, nimType(t.typ))
        args.add local
      except NonSupporte as e:
        if defined(detailNonTraduites): warning("$" & v.nom & " : " & e.msg)
    var tests: seq[NimNode]
    for a in r.asserts:
      try:
        var cond: NimNode = nil
        for m in AssertionsNatives:
          if m.jeu in [$nom, "*"] and m.id == a.id:
            cond = newCall(ident(m.procNim), d, noms, cr)          # écrite à la main
            utilises.add "assertion " & a.id
            inc nbNatives
        if cond.isNil:
          cond = c.versBoolPublic(c.traduire(analyserXPath(a.test)))
        if a.genre == gAssert: cond = prefix(newPar(cond), "not")
        let k = infos.len
        infos.add InfoAssertion(id: a.id, flag: a.flag, message: a.message)
        tests.add quote do:
          if `cond`: signaler(`erreurs`, `nomInfos`[`k`], `d`, `noms`, `n`)
      except NonSupporte as e:
        nonTraduites.add (a.id, e.msg)
    c.vars.setLen nbVars
    var corps = newStmtList(entete)
    if tests.len <= TailleMorceau:
      for t in tests: corps.add t
    else:
      var m = 0
      while m * TailleMorceau < tests.len:
        let nomMorceau = ident($nom & "Regle" & $ri & "_" & $m)
        var corpsMorceau = newStmtList()
        for t in tests[m * TailleMorceau ..< min(tests.len, (m + 1) * TailleMorceau)]:
          corpsMorceau.add t
        emettreAvant()
        result.add newProc(nomMorceau, params, corpsMorceau,
                           pragmas = nnkPragma.newTree(nnkExprColonExpr.newTree(
                             ident"raises", nnkBracket.newTree())))
        corps.add newCall(nomMorceau, args)
        inc m
    emettreAvant()
    result.add newProc(nomProc, params[0 .. 5], corps,
                       pragmas = nnkPragma.newTree(nnkExprColonExpr.newTree(
                         ident"raises", nnkBracket.newTree())))
    # premier motif qui correspond, dans l'ordre des règles du pattern
    let appel = newCall(nomProc, d, noms, g, n, erreurs)
    let nomMotif = ident($nom & "Motif" & $ri)
    result.add quote do:
      proc `nomMotif`(`d`: Doc, `noms`: Interner, `g`: `tGlob`, `n`: Idx): bool {.raises: [].} =
        `condMotif`
    if branches[r.motif].isNil: branches[r.motif] = nnkIfStmt.newTree()
    branches[r.motif].add nnkElifBranch.newTree(newCall(nomMotif, d, noms, g, n), appel)
  c.itemSeq = nil

  # 3) La validation : variables globales, puis une passe sur les éléments.
  var parElement = newStmtList()
  for b in branches:
    if not b.isNil: parElement.add b
  if parElement.len == 0: parElement.add nnkDiscardStmt.newTree(newEmptyNode())
  let nomValider = ident($nom & "Valider")
  result.add quote do:
    proc `nomValider`*(`d`: Doc, `noms`: Interner): seq[Erreur] {.raises: [].} =
      var `g`: `tGlob`
      let `c0` = docItem()
      `calculs`
      var `erreurs`: seq[Erreur]
      for `n` in 0'i32 ..< `d`.noeuds.len.int32:
        `parElement`
      `erreurs`

  # 4) Les constantes, maintenant que la liste des noms est complète.
  let (nomNoms, nomUris, nomInterner, nomNT, nomNb) = (ident($nom & "Noms"),
    ident($nom & "Uris"), ident($nom & "Interner"), ident($nom & "NonTraduites"),
    ident($nom & "NbAssertions"))
  let (litNoms, litUris, litNT) = (newLit(c.noms), newLit(c.uris), newLit(nonTraduites))
  # tableau (et non seq) : stocké tel quel dans le binaire, rien à construire
  let nbInfos = max(1, infos.len)
  if infos.len == 0: infos.add InfoAssertion()
  var litInfos = nnkBracket.newTree()
  for info in infos: litInfos.add newLit(info)
  result.insert 0, quote do:
    const `nomInfos`: array[`nbInfos`, InfoAssertion] = `litInfos`
    const `nomNoms`* = `litNoms`
    const `nomUris`* = `litUris`
    const `nomNT`*: seq[(string, string)] = `litNT`
    const `nomNb`* = `nbAssertions`
    proc `nomInterner`*(): Interner {.raises: [].} = initInterner(`nomNoms`, `nomUris`)
  result.add genererCatalogue(nom, s)
  let (nomJeu, nomTexte, nomRegles, nomChercher) = (ident($nom & "Jeu"), $nom,
    ident($nom & "Regles"), ident($nom & "Chercher"))
  result.add quote do:
    let `nomJeu`* = Jeu(nom: `nomTexte`, fichier: `chemin`, valider: `nomValider`,
                        interner: `nomInterner`, regles: `nomRegles`, chercher: `nomChercher`,
                        nonTraduites: `nomNT`, nbAssertions: `nomNb`)

  hint($nom & " : " & $(nbAssertions - nonTraduites.len) & "/" & $nbAssertions &
       " assertions traduites, dont " & $nbNatives & " natives")
  # une entrée de natif.nim propre à ce jeu mais qui ne sert à rien : erreur de nom ?
  for m in AssertionsNatives:
    if m.jeu == $nom and ("assertion " & m.id) notin utilises:
      warning("natif.nim : assertion " & m.id & " introuvable dans " & $nom)
  for m in MotifsNatifs:
    if m.jeu == $nom and ("motif " & m.contexte) notin utilises:
      warning("natif.nim : contexte « " & m.contexte & " » introuvable dans " & $nom)
  if defined(detailNonTraduites):
    for (id, raison) in nonTraduites: warning(id & " : " & raison)
  if defined(voirGenere):
    echo result.repr
