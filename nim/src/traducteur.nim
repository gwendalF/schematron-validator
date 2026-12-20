## Le traducteur : arbre XPath (`Expr`) -> AST Nim.
##
## Appelé par la macro `validateurSchematron`, donc exécuté à la compilation.
## Chaque expression est traduite en un nœud d'AST et un type statique
## (`Typ`) ; ce type décide des conversions et de la fonction de comparaison
## à appeler. Une construction hors sous-ensemble lève `NonSupporte`.
##
## Le code produit n'appelle que des fonctions de `rt.nim`, par leur nom :
## le module appelant doit donc voir `rt` (le générateur l'exporte).

import std/[macros, strutils]
import modele, xpath, interning, decimal, regex

type
  Typ* = enum
    yNoeuds      ## seq[Item]
    yChaine      ## string
    yDecimal     ## Dec
    yBool        ## bool
    yDecimaux    ## seq[Dec]

  Tr* = object
    ## Résultat de la traduction d'une expression.
    code*: NimNode
    typ*: Typ
    simple*: seq[NimNode]       ## si le chemin n'est fait que d'étapes enfant
    depart*: NimNode            ## nommées : leurs Sym, et l'Item de départ

  Var* = object
    nom*: string
    code*: NimNode
    typ*: Typ

  Ctx* = object
    ns*: seq[Liaison]
    noms*: seq[string]          ## noms connus ; grandit si le XPath en cite d'autres
    uris*: seq[string]
    vars*: seq[Var]
    item*: NimNode              ## l'Item contexte courant
    itemSeq*: NimNode           ## @[item] précalculé (nil : à construire)
    d*, it*: NimNode            ## identifiants du Doc et de l'Interner

func nonSupporte(msg: string): ref NonSupporte =
  newException(NonSupporte, msg)

func nimType*(t: Typ): NimNode =
  case t
  of yNoeuds: nnkBracketExpr.newTree(ident"seq", ident"Item")
  of yChaine: ident"string"
  of yDecimal: ident"Dec"
  of yBool: ident"bool"
  of yDecimaux: nnkBracketExpr.newTree(ident"seq", ident"Dec")

# --- Noms -----------------------------------------------------------------------

proc symDuNom(c: var Ctx, prefixe, local: string, attribut: bool): NimNode =
  ## `Sym(k)` littéral pour pfx:local ; ajoute le nom s'il est nouveau.
  var uri = ""
  if prefixe.len > 0:
    var trouve = false
    for l in c.ns:
      if l.prefixe == prefixe: (uri = l.uri; trouve = true; break)
    if not trouve: raise nonSupporte("préfixe non déclaré : " & prefixe)
  let nom = clark(uri, local)
  var k = c.noms.find(nom)
  if k < 0:
    c.noms.add nom
    k = c.noms.high
  newCall(ident"Sym", newLit(int32(k)))

proc idEspace(c: var Ctx, prefixe: string): NimNode =
  for l in c.ns:
    if l.prefixe == prefixe:
      var k = c.uris.find(l.uri)
      if k < 0: (c.uris.add l.uri; k = c.uris.high)
      return newLit(int32(k))
  raise nonSupporte("préfixe non déclaré : " & prefixe)

# --- Conversions -----------------------------------------------------------------

proc versBool(c: Ctx, t: Tr): NimNode =
  ## Valeur booléenne effective (EBV) de XPath.
  if t.typ == yNoeuds and t.simple.len > 0:     # not(cac:X) : sans allocation
    return newCall(ident"existeChemin", c.d, t.depart, nnkBracket.newTree(t.simple))
  case t.typ
  of yBool: t.code
  of yNoeuds, yDecimaux: infix(newCall(ident"len", t.code), ">", newLit(0))
  of yChaine: infix(newCall(ident"len", t.code), ">", newLit(0))
  of yDecimal: newCall(ident"versBool", t.code)

proc versChaine(c: Ctx, t: Tr): NimNode =
  case t.typ
  of yChaine: t.code
  of yNoeuds: newCall(ident"premiereChaine", c.d, t.code)
  of yDecimal, yBool: newCall(ident"versChaine", t.code)
  of yDecimaux: raise nonSupporte("séquence de nombres utilisée comme chaîne")

proc versDec(c: Ctx, t: Tr): NimNode =
  case t.typ
  of yDecimal: t.code
  of yNoeuds: newCall(ident"decDe", c.d, t.code)
  of yChaine: newCall(ident"parseDec", t.code)
  of yBool, yDecimaux: raise nonSupporte("conversion en nombre impossible")

proc versBoolPublic*(c: Ctx, t: Tr): NimNode = c.versBool(t)

proc versNoeuds(t: Tr): NimNode =
  if t.typ != yNoeuds: raise nonSupporte("une séquence de nœuds est attendue")
  t.code

# --- Traduction ------------------------------------------------------------------

proc traduire*(c: var Ctx, e: Expr): Tr

proc avecContexte(c: var Ctx, item: NimNode, e: Expr): Tr =
  ## Traduit e avec `item` comme nœud contexte (prédicats, f() en fin de chemin).
  let (ancien, ancienSeq) = (c.item, c.itemSeq)
  c.item = item
  c.itemSeq = nil
  try: result = c.traduire(e)
  finally: (c.item = ancien; c.itemSeq = ancienSeq)

proc filtrer(c: var Ctx, src: NimNode, predicats: seq[Expr]): NimNode =
  ## src[p1][p2]… : une boucle par prédicat. [k] numérique -> nieme().
  result = src
  for p in predicats:
    if p.kind == eNombre:
      let k = try: parseInt(p.texte) except ValueError: 0
      if k < 1: raise nonSupporte("prédicat numérique " & p.texte)
      result = newCall(ident"nieme", result, newLit(k))
      continue
    let x = genSym(nskForVar, "x")
    let r = genSym(nskVar, "r")
    let t = c.avecContexte(x, p)
    if t.typ == yDecimal: raise nonSupporte("prédicat de position calculé")
    let cond = c.versBool(t)
    let source = result
    result = quote do:
      block:
        var `r`: seq[Item]
        for `x` in `source`:
          if `cond`: `r`.add `x`
        `r`

proc etape(c: var Ctx, src: NimNode, e: Etape): NimNode =
  let d = c.d
  result =
    case e.axe
    of axEnfant:
      case e.test
      of tNom: newCall(ident"enfantsNom", d, src, c.symDuNom(e.prefixe, e.local, false))
      of tTout, tNoeud: newCall(ident"enfantsTous", d, src)
      of tEspace: newCall(ident"enfantsEspace", d, c.it, src, c.idEspace(e.prefixe))
      of tTexte: raise nonSupporte("text() n'est pas supporté")
    of axAttribut:
      case e.test
      of tNom: newCall(ident"attributsNom", d, src, c.symDuNom(e.prefixe, e.local, true))
      of tTout: newCall(ident"attributsTous", d, src)
      else: raise nonSupporte("test d'attribut non supporté")
    of axParent:
      if e.test != tNoeud: raise nonSupporte("parent::nom non supporté")
      newCall(ident"parents", d, src)
    of axSoi:
      case e.test
      of tNoeud: src
      of tNom: newCall(ident"soiNom", d, src, c.symDuNom(e.prefixe, e.local, false))
      else: raise nonSupporte("self:: non supporté")
    of axDescendant:
      newCall(ident"descendantsOuSoi", d, src)
  if e.predicats.len > 0:
    result = c.filtrer(result, e.predicats)

proc chemin(c: var Ctx, e: Expr): Tr =
  var src: NimNode
  if e.absolu:
    src = prefix(nnkBracket.newTree(newCall(ident"docItem")), "@")
  elif e.depart != nil:
    src = versNoeuds(c.traduire(e.depart))
  elif c.itemSeq != nil:
    src = c.itemSeq
  else:
    src = prefix(nnkBracket.newTree(c.item), "@")
  for et in e.etapes:
    src = c.etape(src, et)
  result = Tr(code: src, typ: yNoeuds)
  # chemin « simple » : seulement des étapes enfant nommées, sans prédicat
  if e.depart == nil and e.etapes.len > 0:
    var syms: seq[NimNode]
    for et in e.etapes:
      if et.axe != axEnfant or et.test != tNom or et.predicats.len > 0: return
      syms.add c.symDuNom(et.prefixe, et.local, false)
    result.simple = syms
    result.depart = (if e.absolu: newCall(ident"docItem") else: c.item)

const OpsCmp = ["=", "!=", "<", "<=", ">", ">="]
const NomsOpCmp = ["oEq", "oNe", "oLt", "oLe", "oGt", "oGe"]

proc comparaison(c: var Ctx, op: string, a0, b0: Tr): NimNode =
  ## Comparaison générale XPath : le couple de types choisit la surcharge
  ## de `comparer` dans rt.nim.
  var (a, b) = (a0, b0)
  var k = OpsCmp.find(op)
  # on place le côté « le plus riche » à gauche, en inversant l'opérateur
  if b.typ == yNoeuds and a.typ != yNoeuds or b.typ == yDecimaux and a.typ == yDecimal:
    swap(a, b)
    k = OpsCmp.find(
      case op
      of "<": ">"
      of "<=": ">="
      of ">": "<"
      of ">=": "<="
      else: op)
  let o = ident(NomsOpCmp[k])
  let d = c.d
  case a.typ
  of yNoeuds:
    case b.typ
    of yNoeuds, yChaine, yDecimal, yBool: newCall(ident"comparer", d, a.code, b.code, o)
    of yDecimaux: raise nonSupporte("comparaison nœuds / séquence de nombres")
  of yDecimaux:
    newCall(ident"comparer", a.code, c.versDec(b), o)
  of yDecimal:
    newCall(ident"comparer", a.code, c.versDec(b), o)
  of yChaine:
    if b.typ == yDecimal: raise nonSupporte("comparaison chaîne / nombre")
    newCall(ident"comparer", a.code, c.versChaine(b), o)
  of yBool:
    newCall(ident"comparer", a.code, c.versBool(b), o)

proc arg(e: Expr, k: int): Expr =
  if k >= e.args.len: raise nonSupporte(e.fonction & "() : argument manquant")
  e.args[k]

proc nbArgs(e: Expr, permis: openArray[int]) =
  if e.args.len notin permis:
    raise nonSupporte(e.fonction & "() avec " & $e.args.len & " arguments")

proc appel(c: var Ctx, e: Expr): Tr =
  ## Les fonctions XPath supportées, une par branche.
  let d = c.d
  template chaineArg(k: int): NimNode = c.versChaine(c.traduire(e.arg(k)))
  template contexteOuArg(): NimNode =
    (if e.args.len == 0: newCall(ident"chaineDe", d, c.item) else: chaineArg(0))
  case e.fonction
  of "normalize-space":
    e.nbArgs([0, 1])
    Tr(code: newCall(ident"normaliserEspaces", contexteOuArg()), typ: yChaine)
  of "string":
    e.nbArgs([0, 1])
    Tr(code: contexteOuArg(), typ: yChaine)
  of "string-length":
    e.nbArgs([0, 1])
    Tr(code: newCall(ident"longueur", contexteOuArg()), typ: yDecimal)
  of "count":
    e.nbArgs([1])
    let t = c.traduire(e.args[0])
    if t.typ notin {yNoeuds, yDecimaux}: raise nonSupporte("count() d'une valeur simple")
    if t.simple.len > 0:
      return Tr(code: newCall(ident"compteChemin", d, t.depart, nnkBracket.newTree(t.simple)),
                typ: yDecimal)
    Tr(code: newCall(ident"compte", t.code), typ: yDecimal)
  of "sum":
    e.nbArgs([1])
    let t = c.traduire(e.args[0])
    case t.typ
    of yNoeuds: Tr(code: newCall(ident"somme", d, t.code), typ: yDecimal)
    of yDecimaux: Tr(code: newCall(ident"somme", t.code), typ: yDecimal)
    else: raise nonSupporte("sum() d'une valeur simple")
  of "xs:decimal", "decimal":
    e.nbArgs([1])
    Tr(code: c.versDec(c.traduire(e.args[0])), typ: yDecimal)
  of "round":
    e.nbArgs([1])
    Tr(code: newCall(ident"arrondi", c.versDec(c.traduire(e.args[0]))), typ: yDecimal)
  of "not", "boolean":
    e.nbArgs([1])
    let b = c.versBool(c.traduire(e.args[0]))
    Tr(code: (if e.fonction == "not": prefix(b, "not") else: b), typ: yBool)
  of "true", "false":
    e.nbArgs([0])
    Tr(code: newLit(e.fonction == "true"), typ: yBool)
  of "exists", "empty":
    e.nbArgs([1])
    let t = c.traduire(e.args[0])
    var b: NimNode
    case t.typ
    of yNoeuds, yDecimaux: b = infix(newCall(ident"len", t.code), ">", newLit(0))
    of yDecimal: b = newDotExpr(t.code, ident"ok")
    else: b = newLit(true)
    Tr(code: (if e.fonction == "empty": prefix(b, "not") else: b), typ: yBool)
  of "contains", "starts-with", "ends-with":
    e.nbArgs([2])
    let f = (case e.fonction
             of "contains": "contient"
             of "starts-with": "commencePar"
             else: "finitPar")
    Tr(code: newCall(ident(f), chaineArg(0), chaineArg(1)), typ: yBool)
  of "substring-after", "substring-before":
    e.nbArgs([2])
    let f = (if e.fonction == "substring-after": "apres" else: "avant")
    Tr(code: newCall(ident(f), chaineArg(0), chaineArg(1)), typ: yChaine)
  of "upper-case", "lower-case":
    e.nbArgs([1])
    let f = (if e.fonction == "upper-case": "majuscules" else: "minuscules")
    Tr(code: newCall(ident(f), chaineArg(0)), typ: yChaine)
  of "concat":
    if e.args.len < 2: raise nonSupporte("concat() avec moins de 2 arguments")
    var r = chaineArg(0)
    for k in 1 ..< e.args.len: r = infix(r, "&", chaineArg(k))
    Tr(code: r, typ: yChaine)
  of "matches":
    e.nbArgs([2])
    let motif = e.args[1]
    if motif.kind != eChaine: raise nonSupporte("matches() : motif non littéral")
    # l'expression régulière est analysée ICI, à la compilation
    let re = try: compilerRegex(motif.texte)
             except ValueError as err: raise nonSupporte("regex : " & err.msg)
    Tr(code: newCall(ident"correspond", newLit(re), chaineArg(0)), typ: yBool)
  else:
    raise nonSupporte("fonction " & e.fonction & "()")

proc unifier(c: Ctx, a, b: Tr): (NimNode, NimNode, Typ) =
  ## Types des deux branches d'un if : on convertit vers le type commun.
  if a.typ == b.typ: return (a.code, b.code, a.typ)
  let types = {a.typ, b.typ}
  if types <= {yDecimal, yNoeuds}: return (c.versDec(a), c.versDec(b), yDecimal)
  if types <= {yChaine, yNoeuds}: return (c.versChaine(a), c.versChaine(b), yChaine)
  if yBool in types: return (c.versBool(a), c.versBool(b), yBool)
  raise nonSupporte("if : branches de types incompatibles")

proc traduire*(c: var Ctx, e: Expr): Tr =
  case e.kind
  of eChaine:
    Tr(code: newLit(e.texte), typ: yChaine)
  of eNombre:
    let x = parseDec(e.texte)                 # évalué à la compilation
    if not x.ok: raise nonSupporte("nombre " & e.texte)
    Tr(code: newLit(x), typ: yDecimal)
  of eVariable:
    for k in countdown(c.vars.high, 0):
      if c.vars[k].nom == e.texte:
        return Tr(code: c.vars[k].code, typ: c.vars[k].typ)
    raise nonSupporte("variable inconnue $" & e.texte)
  of eContexte:
    Tr(code: prefix(nnkBracket.newTree(c.item), "@"), typ: yNoeuds)
  of eChemin:
    c.chemin(e)
  of eFiltre:
    Tr(code: c.filtrer(versNoeuds(c.traduire(e.base)), e.filtres), typ: yNoeuds)
  of eMap:
    let src = versNoeuds(c.traduire(e.source))
    let x = genSym(nskForVar, "x")
    let r = genSym(nskVar, "r")
    let t = c.avecContexte(x, e.appel)
    if t.typ != yDecimal: raise nonSupporte("chemin/f() : seul un résultat numérique est supporté")
    let v = t.code
    let code = quote do:
      block:
        var `r`: seq[Dec]
        for `x` in `src`: `r`.add `v`
        `r`
    Tr(code: code, typ: yDecimaux)
  of eAppel:
    c.appel(e)
  of eNegation:
    Tr(code: prefix(c.versDec(c.traduire(e.operande)), "-"), typ: yDecimal)
  of eSi:
    let cond = c.versBool(c.traduire(e.condition))
    let (a, b, t) = c.unifier(c.traduire(e.alors), c.traduire(e.sinon))
    Tr(code: newPar(nnkIfExpr.newTree(nnkElifExpr.newTree(cond, a), nnkElseExpr.newTree(b))),
       typ: t)
  of eBinaire:
    case e.op
    of "or", "and":
      let a = c.versBool(c.traduire(e.gauche))
      let b = c.versBool(c.traduire(e.droite))
      Tr(code: infix(a, e.op, b), typ: yBool)
    of "=", "!=", "<", "<=", ">", ">=":
      Tr(code: c.comparaison(e.op, c.traduire(e.gauche), c.traduire(e.droite)), typ: yBool)
    of "+", "-", "*", "div":
      let a = c.versDec(c.traduire(e.gauche))
      let b = c.versDec(c.traduire(e.droite))
      Tr(code: infix(a, (if e.op == "div": "/" else: e.op), b), typ: yDecimal)
    of "|":
      let a = versNoeuds(c.traduire(e.gauche))
      let b = versNoeuds(c.traduire(e.droite))
      Tr(code: newCall(ident"union", a, b), typ: yNoeuds)
    else:
      raise nonSupporte("opérateur " & e.op)

# --- Motifs de règle (attribut context) -------------------------------------

proc testEtape(c: var Ctx, n: NimNode, e: Etape): NimNode =
  ## Le nœud d'indice n satisfait-il le test et les prédicats de l'étape ?
  if e.axe notin {axEnfant}: raise nonSupporte("motif : axe non supporté")
  let nom = newDotExpr(nnkBracketExpr.newTree(newDotExpr(c.d, ident"noeuds"), n), ident"nom")
  result =
    case e.test
    of tNom: infix(nom, "==", c.symDuNom(e.prefixe, e.local, false))
    of tTout, tNoeud: newLit(true)
    of tEspace: infix(newCall(ident"espace", c.it, nom), "==", c.idEspace(e.prefixe))
    of tTexte: raise nonSupporte("motif text()")
  for p in e.predicats:
    if p.kind == eNombre: raise nonSupporte("motif avec prédicat de position")
    let t = c.avecContexte(newCall(ident"itemDe", n), p)
    result = infix(result, "and", c.versBool(t))

proc motif*(c: var Ctx, n: NimNode, e: Expr): NimNode =
  ## Expression booléenne : l'élément n correspond-il au motif XSLT e ?
  ## On lit les étapes de droite à gauche, en remontant les parents.
  if e.kind == eBinaire and e.op == "|":
    return infix(c.motif(n, e.gauche), "or", c.motif(n, e.droite))
  if e.kind != eChemin or e.depart != nil:
    raise nonSupporte("motif de règle non supporté")
  var etapes = e.etapes
  var absolu = e.absolu
  if etapes.len >= 1 and etapes[0].axe == axDescendant:
    etapes = etapes[1 .. ^1]                  # //x en tête : x n'importe où
    absolu = false
  if etapes.len == 0: raise nonSupporte("motif vide")
  for et in etapes:
    if et.axe == axDescendant: raise nonSupporte("motif avec // au milieu")
  let x = genSym(nskVar, "x")
  let ok = genSym(nskVar, "ok")
  let d = c.d
  var corps = newStmtList(quote do:
    var `x` = `n`
    var `ok` = true)
  for k in countdown(etapes.high, 0):
    if k < etapes.high:
      corps.add quote do:
        if `ok`:
          `x` = `d`.noeuds[`x`].parent
          `ok` = `x` != Aucun
    let t = c.testEtape(x, etapes[k])
    corps.add quote do:
      `ok` = `ok` and `t`
  if absolu:
    corps.add quote do:
      `ok` = `ok` and `d`.noeuds[`x`].parent == Aucun
  corps.add ok
  newBlockStmt(corps)
