## Le traducteur : arbre XPath (`Expr`) -> AST Nim.
##
## Appelé par la macro `validateurSchematron`, donc exécuté à la compilation.
## Chaque expression est traduite en un nœud d'AST et un type statique
## (`Typ`) ; ce type décide des conversions et de la fonction de comparaison
## à appeler. Une construction hors sous-ensemble lève `NonSupporte`.
##
## Le code produit n'appelle que des fonctions de `rt.nim`, par leur nom :
## le module appelant doit donc voir `rt` (le générateur l'exporte).

import std/[macros, strutils, os]
import modele, xpath, interning, decimal, regex, dom, natif

type
  Typ* = enum
    yNoeuds      ## seq[Item]
    yChaine      ## string
    yDecimal     ## Dec
    yBool        ## bool
    yDecimaux    ## seq[Dec]
    yChaines     ## seq[string]

  Tr* = object
    ## Résultat de la traduction d'une expression.
    code*: NimNode
    typ*: Typ
    simple*: seq[NimNode]       ## si le chemin n'est fait que d'étapes enfant
    depart*: NimNode            ## nommées : leurs Sym, et l'Item de départ
    nonBlanc*: NimNode          ## pour normalize-space(x) : « non vide ? » sans
                                ## construire la chaîne (nil sinon)

  Var* = object
    nom*: string
    code*: NimNode
    typ*: Typ
    litteral*: Expr             ## si la variable vaut une chaîne littérale

  Ctx* = object
    ns*: seq[Liaison]
    noms*: seq[string]          ## noms connus ; grandit si le XPath en cite d'autres
    uris*: seq[string]
    vars*: seq[Var]
    item*: NimNode              ## l'Item contexte courant
    itemSeq*: NimNode           ## @[item] précalculé (nil : à construire)
    avant*: seq[NimNode]        ## déclarations à émettre avant le code courant
    constantes*: seq[(string, NimNode)]   ## valeur (repr) -> nom de la const
    prefixeNoms*: string        ## préfixe des symboles générés (nom du jeu)
    d*, it*: NimNode            ## identifiants du Doc et de l'Interner
    fonctions*: seq[FonctionXsl]          ## les <xsl:function> du Schematron
    faites*: seq[FonctionFaite]           ## celles déjà traduites en procs
    enCours*: seq[string]                 ## pour refuser la récursion
    racineSch*: string                    ## dossier du .sch (pour document())
    docsExternes*: seq[DocExterne]        ## document() déjà lus (lus une fois)

  DocExterne* = object
    fichier*: string
    doc*: Doc
    noms*: Interner

  FonctionFaite* = object
    nom*: string
    procNim*: NimNode
    params*: seq[Typ]
    retour*: Typ

func identNim*(s: string): string =
  ## « custom:document-type-codes » -> « custom_document_type_codes » : un
  ## identifiant Nim valide une fois le code écrit en texte (pas de « : »,
  ## pas de « __ », pas de « _ » final).
  for ch in s:
    if ch in {'a'..'z', 'A'..'Z', '0'..'9'}: result.add ch
    elif result.len > 0 and result[^1] != '_': result.add '_'
  while result.len > 0 and result[^1] == '_': result.setLen(result.len - 1)
  if result.len == 0: result = "x"

func nonSupporte(msg: string): ref NonSupporte =
  newException(NonSupporte, msg)

proc itemCourant(c: Ctx): NimNode =
  ## Le nœud contexte ; il n'y en a pas dans le corps d'une fonction XSLT.
  if c.item.isNil: raise nonSupporte("pas de nœud contexte dans une fonction XSLT")
  c.item

func nimType*(t: Typ): NimNode =
  case t
  of yNoeuds: nnkBracketExpr.newTree(ident"seq", ident"Item")
  of yChaine: ident"string"
  of yDecimal: ident"Dec"
  of yBool: ident"bool"
  of yDecimaux: nnkBracketExpr.newTree(ident"seq", ident"Dec")
  of yChaines: nnkBracketExpr.newTree(ident"seq", ident"string")

proc constante*(c: var Ctx, valeur: NimNode, typ: NimNode = nil): NimNode =
  ## Range `valeur` dans une `const` partagée (une seule par valeur
  ## distincte) et renvoie son nom : une regex ou une liste de codes utilisée
  ## dix fois n'est écrite qu'une fois dans le C.
  let cle = valeur.repr
  for (k, nom) in c.constantes:
    if k == cle: return nom
  let nom = ident(c.prefixeNoms & "Const" & $c.constantes.len)
  # `let` global, initialisé une fois au chargement du module : une `const`
  # contenant des seq serait reconstruite à chaque utilisation
  if typ.isNil:
    c.avant.add quote do:
      let `nom` = `valeur`
  else:
    c.avant.add quote do:
      let `nom`: `typ` = `valeur`
  c.constantes.add (cle, nom)
  nom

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
  if not t.nonBlanc.isNil: return t.nonBlanc      # not(normalize-space(x)) : sans copie
  if t.typ == yNoeuds and t.simple.len > 0:     # not(cac:X) : sans allocation
    return newCall(ident"existeChemin", c.d, t.depart, nnkBracket.newTree(t.simple))
  case t.typ
  of yBool: t.code
  of yNoeuds, yDecimaux, yChaines: infix(newCall(ident"len", t.code), ">", newLit(0))
  of yChaine: infix(newCall(ident"len", t.code), ">", newLit(0))
  of yDecimal: newCall(ident"versBool", t.code)

proc versChaine(c: Ctx, t: Tr): NimNode =
  case t.typ
  of yChaine: t.code
  of yNoeuds: newCall(ident"premiereChaine", c.d, t.code)
  of yDecimal, yBool: newCall(ident"versChaine", t.code)
  of yChaines: newCall(ident"premiere", t.code)
  of yDecimaux: raise nonSupporte("séquence de nombres utilisée comme chaîne")

proc versDec(c: Ctx, t: Tr): NimNode =
  case t.typ
  of yDecimal: t.code
  of yNoeuds: newCall(ident"decDe", c.d, t.code)
  of yChaine: newCall(ident"decStrict", t.code)
  of yChaines: newCall(ident"decStrict", newCall(ident"premiere", t.code))
  of yBool, yDecimaux: raise nonSupporte("conversion en nombre impossible")

proc versChaines(c: Ctx, t: Tr): NimNode =
  case t.typ
  of yChaines: t.code
  of yNoeuds: newCall(ident"chainesDe", c.d, t.code)
  of yChaine, yDecimal, yBool: prefix(nnkBracket.newTree(c.versChaine(t)), "@")
  of yDecimaux: raise nonSupporte("séquence de nombres utilisée comme chaînes")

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
    result = newPar(result)       # (block: …) : se relit correctement une fois écrit (repr)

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
    of axAncetre, axAncetreOuSoi, axFrerePrecedent, axFrereSuivant, axPrecedent, axSuivant:
      if e.test notin {tNom, tTout, tNoeud}: raise nonSupporte("test non supporté sur cet axe")
      let tous = newLit(e.test != tNom)
      let s = (if e.test == tNom: c.symDuNom(e.prefixe, e.local, false) else: newCall(ident"Sym", newLit(-1'i32)))
      case e.axe
      of axAncetre: newCall(ident"ancetres", d, src, s, newLit(false), tous)
      of axAncetreOuSoi: newCall(ident"ancetres", d, src, s, newLit(true), tous)
      of axFrerePrecedent: newCall(ident"freres", d, src, s, newLit(true), tous)
      of axFrereSuivant: newCall(ident"freres", d, src, s, newLit(false), tous)
      of axPrecedent: newCall(ident"precedents", d, src, s, newLit(true), tous)
      else: newCall(ident"precedents", d, src, s, newLit(false), tous)
  if e.predicats.len > 0:
    result = c.filtrer(result, e.predicats)

proc attrStatique(d: Doc, noms: var Interner, n: Idx, nomAttr: string): string =
  let s = noms.intern(nomAttr)
  let nd = d.noeuds[n]
  for k in nd.attrsDebut ..< nd.attrsFin:
    if d.attrs[k].nom == s: return d.texteDe(d.attrs[k].valeur)
  ""

func predicatAttribut(p: Expr): (bool, string, Expr) =
  ## [@a = x] -> (true, "a", x)
  if p.kind == eBinaire and p.op == "=" and p.gauche.kind == eChemin and
     not p.gauche.absolu and p.gauche.depart.isNil and p.gauche.etapes.len == 1 and
     p.gauche.etapes[0].axe == axAttribut and p.gauche.etapes[0].test == tNom and
     p.gauche.etapes[0].prefixe.len == 0 and p.gauche.etapes[0].predicats.len == 0:
    (true, p.gauche.etapes[0].local, p.droite)
  else:
    (false, "", nil)

proc listeDocument(c: var Ctx, e: Expr): Tr =
  ## document('liste.xml')/a/b[@id=3]/c[@value=$x] : la liste est lue ET
  ## filtrée à la compilation ; il ne reste à l'exécution que « $x est-il
  ## dans cette liste ? ». Seule cette forme est acceptée.
  let fichier = e.depart.args[0].texte
  var k = -1
  for i, x in c.docsExternes:
    if x.fichier == fichier: k = i
  if k < 0:
    # lu une seule fois par jeu, avec notre propre lecteur exécuté dans la VM
    let xml = try: staticRead(c.racineSch / fichier)
              except CatchableError: raise nonSupporte("document('" & fichier & "') illisible")
    var n0 = initInterner([])
    let lu = chargerDoc(xml, n0)
    if not lu.ok: raise nonSupporte("document('" & fichier & "') : " & lu.erreur)
    c.docsExternes.add DocExterne(fichier: fichier, doc: lu.doc, noms: n0)
    k = c.docsExternes.high
  let d = c.docsExternes[k].doc
  var noms = c.docsExternes[k].noms
  var courants: seq[Idx] = @[]            # Aucun = le nœud document
  var depuisDocument = true
  var cle: Expr = nil
  var attrCle = ""
  for k, et in e.etapes:
    if et.axe != axEnfant or et.test != tNom or et.prefixe.len > 0:
      raise nonSupporte("document() : seules des étapes nommées sans préfixe")
    let s = noms.intern(et.local)
    var suivants: seq[Idx]
    if depuisDocument:
      if d.noeuds.len > 0 and d.noeuds[0].nom == s: suivants.add 0
    else:
      for n in courants:
        for f in d.enfants(n):
          if d.noeuds[f].nom == s: suivants.add f
    depuisDocument = false
    for pi, p in et.predicats:
      let (ok, attr, valeur) = predicatAttribut(p)
      if not ok: raise nonSupporte("document() : prédicat non supporté")
      if valeur.kind in {eChaine, eNombre}:
        var gardes: seq[Idx]
        for n in suivants:
          let v = attrStatique(d, noms, n, attr)
          let egal = (if valeur.kind == eChaine: v == valeur.texte
                      else: parseDec(v) == parseDec(valeur.texte))
          if egal: gardes.add n
        suivants = gardes
      elif k == e.etapes.high and pi == et.predicats.high and valeur.kind == eVariable:
        (cle, attrCle) = (valeur, attr)
      else:
        raise nonSupporte("document() : prédicat dynamique non final")
    courants = suivants
  if cle.isNil: raise nonSupporte("document() : la recherche doit finir par [@a = $variable]")
  var valeurs = nnkBracket.newTree()
  for n in courants: valeurs.add newLit(attrStatique(d, noms, n, attrCle))
  let liste = c.constante(prefix(valeurs, "@"), nnkBracketExpr.newTree(ident"seq", ident"string"))
  let x = c.versChaines(c.traduire(cle))
  Tr(code: newCall(ident"comparer", x, liste, ident"oEq"), typ: yBool)

proc chemin(c: var Ctx, e: Expr): Tr =
  if e.depart != nil and e.depart.kind == eAppel and e.depart.fonction == "document" and
     e.depart.args.len == 1 and e.depart.args[0].kind == eChaine:
    return c.listeDocument(e)
  var src: NimNode
  if e.absolu:
    src = prefix(nnkBracket.newTree(newCall(ident"docItem")), "@")
  elif e.depart != nil:
    src = versNoeuds(c.traduire(e.depart))
  elif c.itemSeq != nil:
    src = c.itemSeq
  else:
    src = prefix(nnkBracket.newTree(c.itemCourant), "@")
  var etapes = e.etapes
  var texte = false
  if etapes.len > 0 and etapes[^1].axe == axEnfant and etapes[^1].test == tTexte and
     etapes[^1].predicats.len == 0:
    # …/text() en fin de chemin : les textes directs, comme des chaînes
    texte = true
    etapes.setLen(etapes.len - 1)
  var k = 0
  while k < etapes.len:
    let et = etapes[k]
    if et.axe == axDescendant and et.predicats.len == 0 and k + 1 < etapes.len and
       etapes[k + 1].axe == axEnfant and etapes[k + 1].test == tNom:
      # //nom : on suit la chaîne des éléments de ce nom (dom.nim) au lieu de
      # lister tous les descendants puis de filtrer
      let suivante = etapes[k + 1]
      let s = c.symDuNom(suivante.prefixe, suivante.local, false)
      src = (if e.absolu and k == 0: newCall(ident"tousNommes", c.d, s)
             else: newCall(ident"descendantsNommes", c.d, src, s))
      if suivante.predicats.len > 0: src = c.filtrer(src, suivante.predicats)
      k += 2
    else:
      src = c.etape(src, et)
      inc k
  if texte:
    return Tr(code: newCall(ident"textes", c.d, src), typ: yChaines)
  result = Tr(code: src, typ: yNoeuds)
  # chemin « simple » : seulement des étapes enfant nommées, sans prédicat
  if e.depart == nil and e.etapes.len > 0:
    var syms: seq[NimNode]
    for et in e.etapes:
      if et.axe != axEnfant or et.test != tNom or et.predicats.len > 0: return
      syms.add c.symDuNom(et.prefixe, et.local, false)
    result.simple = syms
    result.depart = (if e.absolu: newCall(ident"docItem") else: c.itemCourant)

const OpsCmp = ["=", "!=", "<", "<=", ">", ">="]
const NomsOpCmp = ["oEq", "oNe", "oLt", "oLe", "oGt", "oGe"]

proc comparaison(c: var Ctx, op: string, a0, b0: Tr): NimNode =
  ## Comparaison générale XPath : le couple de types choisit la surcharge
  ## de `comparer` dans rt.nim.
  var (a, b) = (a0, b0)
  # normalize-space(x) != '' (forme très fréquente) : sans construire la chaîne
  if op in ["=", "!="]:
    for (n, l) in [(a, b), (b, a)]:
      if not n.nonBlanc.isNil and l.code.kind == nnkStrLit and l.code.strVal.len == 0:
        return (if op == "!=": n.nonBlanc else: prefix(newPar(n.nonBlanc), "not"))
  var k = OpsCmp.find(op)
  # on place le côté « le plus riche » à gauche, en inversant l'opérateur
  const rang = [yNoeuds: 0, yChaine: 3, yDecimal: 3, yBool: 3, yDecimaux: 1, yChaines: 2]
  if rang[b.typ] < rang[a.typ]:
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
    of yNoeuds, yChaine, yDecimal, yBool, yChaines: newCall(ident"comparer", d, a.code, b.code, o)
    of yDecimaux: newCall(ident"comparer", newCall(ident"decimauxDe", d, a.code), b.code, o)
  of yDecimaux:
    if b.typ == yDecimaux: newCall(ident"comparer", a.code, b.code, o)
    else: newCall(ident"comparer", a.code, c.versDec(b), o)
  of yChaines:
    if b.typ == yChaines: newCall(ident"comparer", a.code, b.code, o)
    else: newCall(ident"comparer", a.code, c.versChaine(b), o)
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

func typeDeAs(t: string): (bool, Typ) =
  ## as="xs:string?" -> yChaine ; as="element()*" -> yNoeuds ; "" -> inconnu
  if t.len == 0: return (false, yChaine)
  let plusieurs = t.endsWith("*") or t.endsWith("+")
  let base = t.strip(leading = false, chars = {'?', '*', '+'})
  case base
  of "xs:string", "xs:anyAtomicType", "xs:date", "xs:token", "xs:normalizedString":
    (true, (if plusieurs: yChaines else: yChaine))
  of "xs:decimal", "xs:integer", "xs:double", "xs:float", "xs:numeric":
    (true, (if plusieurs: yDecimaux else: yDecimal))
  of "xs:boolean": (true, yBool)
  of "element()", "node()", "item()": (true, yNoeuds)
  else: (false, yChaine)

proc convertir(c: Ctx, t: Tr, vers: Typ): NimNode =
  ## Conversion d'un argument vers le type d'un paramètre.
  case vers
  of yChaine: c.versChaine(t)
  of yDecimal: c.versDec(t)
  of yBool: c.versBool(t)
  of yNoeuds: versNoeuds(t)
  of yChaines: c.versChaines(t)
  of yDecimaux:
    if t.typ == yDecimaux: t.code
    elif t.typ == yNoeuds: newCall(ident"decimauxDe", c.d, t.code)
    else: prefix(nnkBracket.newTree(c.versDec(t)), "@")

proc appelFonction(c: var Ctx, e: Expr): Tr

func typeNatif(t: string): Typ =
  ## Types des registres de natif.nim, écrits en clair.
  case t
  of "decimal": yDecimal
  of "bool": yBool
  of "noeuds": yNoeuds
  of "chaines": yChaines
  else: yChaine

proc traduireFonction(c: var Ctx, f: FonctionXsl, argsTr: seq[Tr]): FonctionFaite =
  ## <xsl:function> -> proc Nim (ajoutée à c.avant, donc émise avant l'appel).
  if f.complexe: raise nonSupporte("fonction " & f.nom & " : XSLT complexe, à écrire à la main")
  if f.nom in c.enCours: raise nonSupporte("fonction récursive " & f.nom)
  c.enCours.add f.nom
  # sauvegarde du contexte : le corps d'une fonction ne voit que ses paramètres
  let (vars, item, itemSeq) = (c.vars, c.item, c.itemSeq)
  c.vars = @[]
  c.item = nil
  c.itemSeq = nil
  try:
    result.nom = f.nom
    var params = @[newEmptyNode(), newIdentDefs(c.d, ident"Doc"), newIdentDefs(c.it, ident"Interner")]
    for k, p in f.params:
      let (connu, t) = typeDeAs(p.typ)
      let typ = (if connu: t else: argsTr[k].typ)
      let id = ident("p_" & identNim(p.nom))
      result.params.add typ
      params.add newIdentDefs(id, nimType(typ))
      c.vars.add Var(nom: p.nom, code: id, typ: typ)
    var corps = newStmtList()
    for v in f.variables:
      let src = (if v.valeur.len == 0: "'" & v.texte.replace("'", "''") & "'" else: v.valeur)
      let t = c.traduire(analyserXPath(src))
      let id = ident("v_" & identNim(v.nom))
      let code = t.code
      corps.add quote do:
        let `id` = `code`
      c.vars.add Var(nom: v.nom, code: id, typ: t.typ)
    var t = c.traduire(analyserXPath(f.corps))
    let (connu, tr) = typeDeAs(f.typ)
    if connu and tr != t.typ:
      t = Tr(code: c.convertir(t, tr), typ: tr)
    result.retour = t.typ
    corps.add t.code
    result.procNim = ident(c.prefixeNoms & "Fn" & $c.faites.len & "_" &
      identNim(f.nom))
    params[0] = nimType(result.retour)             # type de retour, connu maintenant
    c.avant.add newProc(result.procNim, params, corps, pragmas = nnkPragma.newTree(
      nnkExprColonExpr.newTree(ident"raises", nnkBracket.newTree())))
    c.faites.add result
  finally:
    c.vars = vars
    c.item = item
    c.itemSeq = itemSeq
    c.enCours.setLen(c.enCours.len - 1)

proc appelFonction(c: var Ctx, e: Expr): Tr =
  ## Appel d'une fonction propre au Schematron (u:…, custom:…).
  for m in FonctionsNatives:                     # écrites à la main : prioritaires
    if m.nom == e.fonction and m.params.len == e.args.len:
      var appel = newCall(ident(m.procNim))
      for k, a in e.args: appel.add c.convertir(c.traduire(a), typeNatif(m.params[k]))
      return Tr(code: appel, typ: typeNatif(m.retour))
  var argsTr: seq[Tr]
  for a in e.args: argsTr.add c.traduire(a)
  var faite: FonctionFaite
  var trouvee = false
  for f in c.faites:
    if f.nom == e.fonction and f.params.len == e.args.len: (faite = f; trouvee = true; break)
  if not trouvee:
    for f in c.fonctions:
      if f.nom == e.fonction and f.params.len == e.args.len:
        faite = c.traduireFonction(f, argsTr)
        trouvee = true
        break
  if not trouvee: raise nonSupporte("fonction " & e.fonction & "()")
  var appel = newCall(faite.procNim, c.d, c.it)
  for k, t in argsTr: appel.add c.convertir(t, faite.params[k])
  Tr(code: appel, typ: faite.retour)

proc appel(c: var Ctx, e: Expr): Tr =
  ## Les fonctions XPath supportées, une par branche.
  let d = c.d
  template chaineArg(k: int): NimNode = c.versChaine(c.traduire(e.arg(k)))
  template contexteOuArg(): NimNode =
    (if e.args.len == 0: newCall(ident"chaineDe", d, c.itemCourant) else: chaineArg(0))
  case e.fonction
  of "normalize-space":
    e.nbArgs([0, 1])
    var r = Tr(code: newCall(ident"normaliserEspaces", contexteOuArg()), typ: yChaine)
    # « la valeur normalisée est-elle non vide ? » se calcule sans copie
    if e.args.len == 0:
      r.nonBlanc = newCall(ident"nonBlanc", d, c.itemCourant)
    else:
      let t = c.traduire(e.args[0])
      if t.typ == yNoeuds: r.nonBlanc = newCall(ident"nonBlanc", d, t.code)
    r
  of "string":
    e.nbArgs([0, 1])
    # string(number(x)) : un nombre invalide s'écrit « NaN » (et non "")
    if e.args.len == 1 and e.args[0].kind == eAppel and
       e.args[0].fonction in ["number", "xs:double", "xs:float"]:
      return Tr(code: newCall(ident"chaineNombre", c.versDec(c.traduire(e.args[0]))), typ: yChaine)
    Tr(code: contexteOuArg(), typ: yChaine)
  of "string-length":
    e.nbArgs([0, 1])
    Tr(code: newCall(ident"longueur", contexteOuArg()), typ: yDecimal)
  of "count":
    e.nbArgs([1])
    let t = c.traduire(e.args[0])
    if t.typ notin {yNoeuds, yDecimaux, yChaines}: raise nonSupporte("count() d'une valeur simple")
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
    of yChaines:
      let (x, r, code) = (genSym(nskForVar, "x"), genSym(nskVar, "r"), t.code)
      let nombres = quote do:
        block:
          var `r`: seq[Dec]
          for `x` in `code`: `r`.add parseDec(`x`)
          `r`
      Tr(code: newCall(ident"somme", newPar(nombres)), typ: yDecimal)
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
    of yNoeuds, yDecimaux, yChaines: b = infix(newCall(ident"len", t.code), ">", newLit(0))
    of yDecimal: b = newDotExpr(t.code, ident"ok")
    of yBool: b = t.code        # existence calculée (liste de codes, voir document())
    of yChaine: b = newLit(true)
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
    var motif = e.args[1]
    if motif.kind == eVariable:
      # $XR-TELEPHONE-REGEX : une variable globale qui vaut une chaîne littérale
      for v in c.vars:
        if v.nom == motif.texte and v.litteral != nil: motif = v.litteral
    if motif.kind != eChaine: raise nonSupporte("matches() : motif non littéral")
    # l'expression régulière est analysée ICI, à la compilation
    let re = try: compilerRegex(motif.texte)
             except ValueError as err: raise nonSupporte("regex : " & err.msg)
    let n = c.constante(newLit(re))
    Tr(code: newCall(ident"correspond", n, chaineArg(0)), typ: yBool)
  of "tokenize", "replace":
    e.nbArgs(if e.fonction == "tokenize": [2] else: [3])
    let motif = e.args[1]
    if motif.kind != eChaine: raise nonSupporte(e.fonction & "() : motif non littéral")
    let re = try: compilerRegex(motif.texte)
             except ValueError as err: raise nonSupporte("regex : " & err.msg)
    let n = c.constante(newLit(re))
    if e.fonction == "tokenize":
      Tr(code: newCall(ident"decouperRegex", n, chaineArg(0)), typ: yChaines)
    else:
      let par = e.args[2]
      if par.kind != eChaine or '$' in par.texte or '\\' in par.texte:
        raise nonSupporte("replace() : remplacement non littéral ou avec $n")
      Tr(code: newCall(ident"remplacerRegex", n, chaineArg(0), newLit(par.texte)), typ: yChaine)
  of "name", "local-name":
    e.nbArgs([0, 1])
    let src = (if e.args.len == 0: prefix(nnkBracket.newTree(c.itemCourant), "@")
               else: versNoeuds(c.traduire(e.args[0])))
    let f = (if e.fonction == "name": "nomQualifie" else: "nomLocal")
    Tr(code: newCall(ident(f), d, c.it, src), typ: yChaine)
  of "distinct-values":
    e.nbArgs([1])
    Tr(code: newCall(ident"distinctes", c.versChaines(c.traduire(e.args[0]))), typ: yChaines)
  of "string-join":
    e.nbArgs([1, 2])
    let sep = (if e.args.len == 2: chaineArg(1) else: newLit(""))
    Tr(code: newCall(ident"joindre", c.versChaines(c.traduire(e.args[0])), sep), typ: yChaine)
  of "abs":
    e.nbArgs([1])
    Tr(code: newCall(ident"absolu", c.versDec(c.traduire(e.args[0]))), typ: yDecimal)
  of "number", "xs:double", "xs:float", "xs:integer":
    e.nbArgs([0, 1])
    var x: NimNode
    if e.args.len == 0:
      x = newCall(ident"parseDec", newCall(ident"chaineDe", d, c.itemCourant))
    elif e.fonction == "number":
      # number() ne lève jamais : NaN (absent) pour une valeur invalide
      let t = c.traduire(e.args[0])
      x = (case t.typ
           of yNoeuds: newCall(ident"nombreDe", d, t.code)
           of yChaine: newCall(ident"parseDec", t.code)
           else: c.versDec(t))
    else:
      x = c.versDec(c.traduire(e.args[0]))
    if e.fonction == "xs:integer": x = newCall(ident"tronque", x)
    Tr(code: x, typ: yDecimal)
  of "substring":
    e.nbArgs([2, 3])
    let debut = c.versDec(c.traduire(e.args[1]))
    if e.args.len == 3:
      Tr(code: newCall(ident"sousChaine", chaineArg(0), debut, c.versDec(c.traduire(e.args[2]))),
         typ: yChaine)
    else:
      Tr(code: newCall(ident"sousChaine", chaineArg(0), debut), typ: yChaine)
  of "translate":
    e.nbArgs([3])
    Tr(code: newCall(ident"traduireCars", chaineArg(0), chaineArg(1), chaineArg(2)), typ: yChaine)
  of "xs:string":
    e.nbArgs([1])
    Tr(code: chaineArg(0), typ: yChaine)
  of "xs:date":
    # la date reste une chaîne AAAA-MM-JJ, comparée lexicalement ; vide si
    # l'argument est vide (comme XPath), erreur dynamique si elle est invalide
    e.nbArgs([1])
    Tr(code: newCall(ident"datesDe", c.versChaines(c.traduire(e.args[0]))), typ: yChaines)
  of "min", "max":
    e.nbArgs([1])
    let t = c.traduire(e.args[0])
    let xs = (case t.typ
              of yDecimaux: t.code
              of yNoeuds: newCall(ident"decimauxDe", d, t.code)
              else: raise nonSupporte(e.fonction & "() de ce type"))
    Tr(code: newCall(ident"extremum", xs, newLit(e.fonction == "max")), typ: yDecimal)
  else:
    c.appelFonction(e)

proc unifier(c: Ctx, a, b: Tr): (NimNode, NimNode, Typ) =
  ## Types des deux branches d'un if : on convertit vers le type commun.
  if a.typ == b.typ: return (a.code, b.code, a.typ)
  let types = {a.typ, b.typ}
  if types <= {yDecimal, yNoeuds}: return (c.versDec(a), c.versDec(b), yDecimal)
  if types <= {yChaine, yNoeuds}: return (c.versChaine(a), c.versChaine(b), yChaine)
  if yBool in types: return (c.versBool(a), c.versBool(b), yBool)
  raise nonSupporte("if : branches de types incompatibles")

proc quantifiee(c: var Ctx, e: Expr): Tr =
  ## some/every $v in E satisfies C : une boucle par variable, arrêt au
  ## premier contre-exemple (every) ou au premier exemple (some).
  type Boucle = object
    x, source: NimNode        ## variable de boucle et séquence parcourue
    v, valeur: NimNode        ## let v = valeur (la variable XPath)
  let ok = genSym(nskVar, "ok")
  let fin = genSym(nskLabel, "fin")
  let nbVars = c.vars.len
  var boucles: seq[Boucle]
  for (nom, src) in e.liaisons:
    let t = c.traduire(src)
    var b = Boucle(x: genSym(nskForVar, "x"),
                   v: genSym(nskLet, identNim(nom)))
    b.valeur = b.x
    var typVar: Typ
    case t.typ
    of yNoeuds:
      (b.source, typVar) = (t.code, yNoeuds)
      b.valeur = prefix(nnkBracket.newTree(b.x), "@")     # un nœud = une séquence d'un
    of yDecimaux: (b.source, typVar) = (t.code, yDecimal)
    of yChaines: (b.source, typVar) = (t.code, yChaine)
    of yDecimal:
      let v = t.code
      b.source = quote do: (if `v`.ok: @[`v`] else: @[])  # absent = séquence vide
      typVar = yDecimal
    of yChaine: (b.source, typVar) = (prefix(nnkBracket.newTree(t.code), "@"), yChaine)
    of yBool: raise nonSupporte("quantificateur sur un booléen")
    boucles.add b
    c.vars.add Var(nom: nom, code: b.v, typ: typVar)
  let cond = c.versBool(c.traduire(e.satisfait))
  c.vars.setLen nbVars
  let initial = newLit(e.chaque)
  var corps =
    if e.chaque:
      quote do:
        if not `cond`:
          `ok` = false
          break `fin`
    else:
      quote do:
        if `cond`:
          `ok` = true
          break `fin`
  for k in countdown(boucles.high, 0):       # emboîtement, de l'intérieur
    let b = boucles[k]
    let (x, source, v, valeur) = (b.x, b.source, b.v, b.valeur)
    corps = quote do:
      for `x` in `source`:
        let `v` = `valeur`
        `corps`
  let code = quote do:
    block:
      var `ok` = `initial`
      block `fin`:
        `corps`
      `ok`
  Tr(code: newPar(code), typ: yBool)

proc conversion(c: var Ctx, e: Expr): Tr =
  ## castable as / cast as : seuls quelques types atomiques.
  let t = c.traduire(e.valeur)
  if e.teste:
    let s = c.versChaine(t)
    let code =
      case e.versType
      of "xs:decimal", "xs:double", "xs:float":
        newDotExpr(newCall(ident"parseDec", s), ident"ok")
      of "xs:integer":
        newCall(ident"estEntier", newCall(ident"parseDec", s))
      of "xs:date":
        newCall(ident"dateValide", s)
      of "xs:string":
        newLit(true)
      else:
        raise nonSupporte("castable as " & e.versType)
    return Tr(code: code, typ: yBool)
  case e.versType
  of "xs:decimal", "xs:double", "xs:float": Tr(code: c.versDec(t), typ: yDecimal)
  of "xs:integer": Tr(code: newCall(ident"tronque", c.versDec(t)), typ: yDecimal)
  of "xs:string": Tr(code: c.versChaine(t), typ: yChaine)
  else: raise nonSupporte("cast as " & e.versType)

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
    Tr(code: prefix(nnkBracket.newTree(c.itemCourant), "@"), typ: yNoeuds)
  of eChemin:
    c.chemin(e)
  of eFiltre:
    let b = c.traduire(e.base)
    if b.typ in {yChaines, yDecimaux}:
      # (…)[1] sur des valeurs : seuls les prédicats de position ont un sens ici
      var code = b.code
      for p in e.filtres:
        if p.kind != eNombre: raise nonSupporte("prédicat sur une séquence de valeurs")
        let k = try: parseInt(p.texte) except ValueError: 0
        code = newCall(ident"nieme", code, newLit(k))
      return Tr(code: code, typ: b.typ)
    Tr(code: c.filtrer(versNoeuds(b), e.filtres), typ: yNoeuds)
  of eMap:
    # source/f(…) ou source/(a|b) : appel évalué pour chaque nœud de source
    let src = versNoeuds(c.traduire(e.source))
    let x = genSym(nskForVar, "x")
    let r = genSym(nskVar, "r")
    let t = c.avecContexte(x, e.appel)
    let v = t.code
    let (typElt, typRes) =
      case t.typ
      of yDecimal: (ident"Dec", yDecimaux)
      of yChaine: (ident"string", yChaines)
      of yNoeuds: (ident"Item", yNoeuds)
      else: raise nonSupporte("chemin/f() : type de résultat non supporté")
    var code: NimNode
    if t.typ == yNoeuds:
      code = quote do:
        block:
          var `r`: seq[`typElt`]
          for `x` in `src`: `r`.add `v`
          union(`r`, @[])
    elif t.typ == yDecimal:
      # xs:decimal(()) est une séquence vide : rien à ajouter (et non « absent »)
      code = quote do:
        block:
          var `r`: seq[`typElt`]
          for `x` in `src`:
            let valeur = `v`
            if valeur.ok: `r`.add valeur
          `r`
    else:
      code = quote do:
        block:
          var `r`: seq[`typElt`]
          for `x` in `src`: `r`.add `v`
          `r`
    Tr(code: newPar(code), typ: typRes)
  of eSequence:
    if e.elements.len == 0:
      return Tr(code: newCall(nnkBracketExpr.newTree(ident"newSeq", ident"Item")), typ: yNoeuds)
    var ts: seq[Tr]
    var types: set[Typ]
    for el in e.elements:
      let t = c.traduire(el)
      ts.add t
      types.incl t.typ
    var litteraux = true
    for el in e.elements:
      if el.kind != eChaine: litteraux = false
    if litteraux:
      # ('A', 'B', …) : une constante partagée
      var lit = nnkBracket.newTree()
      for el in e.elements: lit.add newLit(el.texte)
      let n = c.constante(prefix(lit, "@"), nnkBracketExpr.newTree(ident"seq", ident"string"))
      return Tr(code: n, typ: yChaines)
    if types == {yNoeuds}:
      var r = ts[0].code
      for t in ts[1 .. ^1]: r = newCall(ident"union", r, t.code)
      return Tr(code: r, typ: yNoeuds)
    if types <= {yDecimal, yDecimaux}:
      var r = nnkBracket.newTree()
      for t in ts:
        if t.typ == yDecimaux: raise nonSupporte("séquence de séquences de nombres")
        r.add t.code
      return Tr(code: prefix(r, "@"), typ: yDecimaux)
    if types <= {yChaine, yChaines, yNoeuds}:
      var r = c.versChaines(ts[0])
      for t in ts[1 .. ^1]: r = infix(r, "&", c.versChaines(t))
      return Tr(code: r, typ: yChaines)
    raise nonSupporte("séquence de types mélangés")
  of eQuantifie:
    c.quantifiee(e)
  of eConversion:
    c.conversion(e)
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
    of "mod", "idiv":
      let a = c.versDec(c.traduire(e.gauche))
      let b = c.versDec(c.traduire(e.droite))
      Tr(code: newCall(ident(if e.op == "mod": "modulo" else: "divEntiere"), a, b), typ: yDecimal)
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
  if e.kind == eFiltre:
    # (a | b)[prédicat] : le motif de base, puis les prédicats sur n
    var r = c.motif(n, e.base)
    for p in e.filtres:
      if p.kind == eNombre: raise nonSupporte("motif avec prédicat de position")
      r = infix(r, "and", c.versBool(c.avecContexte(newCall(ident"itemDe", n), p)))
    return r
  if e.kind != eChemin or (e.depart != nil and e.absolu):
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
  if e.depart != nil:
    # (a | b)/c : le parent de l'étape la plus haute doit correspondre à (a | b)
    let p = genSym(nskLet, "p")
    let sousMotif = c.motif(p, e.depart)
    corps.add quote do:
      if `ok`:
        let `p` = `d`.noeuds[`x`].parent
        `ok` = `p` != Aucun and `sousMotif`
  corps.add ok
  newPar(newBlockStmt(corps))     # parenthèses : voir filtrer()

proc clesMotif*(c: var Ctx, e: Expr): (bool, seq[int32]) =
  ## Les Sym que peut avoir un élément qui correspond au motif e (dernière
  ## étape nommée), pour répartir les règles avec un `case`. (true, _) : le
  ## motif peut correspondre à n'importe quel élément.
  case e.kind
  of eBinaire:
    if e.op != "|": return (true, @[])
    let (tg, g) = c.clesMotif(e.gauche)
    let (td, dr) = c.clesMotif(e.droite)
    if tg or td: return (true, @[])
    (false, g & dr)
  of eFiltre:
    c.clesMotif(e.base)
  of eChemin:
    if e.etapes.len == 0: return (true, @[])
    let et = e.etapes[^1]
    if et.axe != axEnfant or et.test != tNom: return (true, @[])
    let s = c.symDuNom(et.prefixe, et.local, false)      # Sym(k)
    (false, @[s[1].intVal.int32])
  else:
    (true, @[])
