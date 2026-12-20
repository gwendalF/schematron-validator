## La bibliothèque d'exécution, écrite à la main, qu'appelle le code généré.
##
## Rien ici ne connaît le Schematron : ce sont les briques d'un XPath
## *compilé* (étapes de chemin, valeur textuelle d'un nœud, comparaisons,
## fonctions de chaîne). Tout est `{.raises: [].}` : le code généré ne peut
## pas lever d'exception, le compilateur le vérifie.

import std/[algorithm, strutils, unicode]
import dom, interning, decimal, regex
export dom, interning, decimal, regex

{.push raises: [].}

type
  Item* = object
    ## Un nœud XPath : élément (attr = -1), attribut (attr >= 0), ou le nœud
    ## document (noeud = Aucun, attr = -1).
    noeud*: Idx
    attr*: int32

  OpCmp* = enum
    oEq = "=", oNe = "!=", oLt = "<", oLe = "<=", oGt = ">", oGe = ">="

  Erreur* = object
    id*, flag*, message*, chemin*: string

  InfoAssertion* = object
    ## Ce qu'il faut pour signaler une assertion : rangé dans une table
    ## constante, pour que chaque test généré ne contienne qu'un indice.
    id*, flag*, message*: string

func docItem*(): Item = Item(noeud: Aucun, attr: -1)
func itemDe*(n: Idx): Item = Item(noeud: n, attr: -1)
func estElement(it: Item): bool = it.noeud != Aucun and it.attr < 0

func `<`(a, b: Item): bool =
  ## Ordre du document : le nœud document, puis chaque élément suivi de ses
  ## attributs (les éléments sont numérotés dans l'ordre de lecture).
  if a.noeud != b.noeud: a.noeud < b.noeud else: a.attr < b.attr

proc ordonner(r: var seq[Item]) =
  ## Trie et dédoublonne, seulement si nécessaire (cas courant : déjà trié).
  var trie = true
  for k in 1 ..< r.len:
    if not (r[k - 1] < r[k]): trie = false; break
  if trie: return
  r.sort(proc (a, b: Item): int = (if a < b: -1 elif b < a: 1 else: 0))
  var j = 0
  for k in 0 ..< r.len:
    if k == 0 or r[k - 1] < r[k]:
      r[j] = r[k]; inc j
  r.setLen j

# --- Étapes de chemin -------------------------------------------------------

iterator enfantsDe(d: Doc, it: Item): Idx =
  if it.noeud == Aucun and it.attr < 0:
    if d.noeuds.len > 0: yield 0                # enfant du document : la racine
  elif estElement(it):
    for e in d.enfants(it.noeud): yield e

proc enfantsNom*(d: Doc, src: seq[Item], s: Sym): seq[Item] =
  for it in src:
    for e in d.enfantsDe(it):
      if d.noeuds[e].nom == s: result.add itemDe(e)
  ordonner(result)

proc enfantsTous*(d: Doc, src: seq[Item]): seq[Item] =
  for it in src:
    for e in d.enfantsDe(it): result.add itemDe(e)
  ordonner(result)

proc enfantsEspace*(d: Doc, noms: Interner, src: seq[Item], ns: int32): seq[Item] =
  for it in src:
    for e in d.enfantsDe(it):
      if noms.espace(d.noeuds[e].nom) == ns: result.add itemDe(e)
  ordonner(result)

proc attributsNom*(d: Doc, src: seq[Item], s: Sym): seq[Item] =
  for it in src:
    if estElement(it):
      let n = d.noeuds[it.noeud]
      for k in n.attrsDebut ..< n.attrsFin:
        if d.attrs[k].nom == s: result.add Item(noeud: it.noeud, attr: k)

proc attributsTous*(d: Doc, src: seq[Item]): seq[Item] =
  for it in src:
    if estElement(it):
      let n = d.noeuds[it.noeud]
      for k in n.attrsDebut ..< n.attrsFin: result.add Item(noeud: it.noeud, attr: k)

proc parents*(d: Doc, src: seq[Item]): seq[Item] =
  for it in src:
    if it.attr >= 0: result.add itemDe(it.noeud)          # parent d'un attribut
    elif it.noeud != Aucun:
      let p = d.noeuds[it.noeud].parent
      result.add (if p == Aucun: docItem() else: itemDe(p))
  ordonner(result)

proc soiNom*(d: Doc, src: seq[Item], s: Sym): seq[Item] =
  for it in src:
    if estElement(it) and d.noeuds[it.noeud].nom == s: result.add it

proc descendantsOuSoi*(d: Doc, src: seq[Item]): seq[Item] =
  ## Pour `//` : chaque nœud et tous ses descendants éléments.
  for it in src:
    result.add it
    let debut = (if it.noeud == Aucun: 0'i32 else: it.noeud + 1)
    if it.attr >= 0: continue
    # les descendants d'un élément sont contigus dans l'ordre du document
    var k = debut
    while k < d.noeuds.len.int32:
      var p = d.noeuds[k].parent
      var dedans = it.noeud == Aucun
      while not dedans and p != Aucun:
        if p == it.noeud: dedans = true
        p = d.noeuds[p].parent
      if not dedans: break
      result.add itemDe(k)
      inc k
  ordonner(result)

proc union*(a, b: seq[Item]): seq[Item] =
  result = a & b
  ordonner(result)

func nieme*(src: seq[Item], k: int): seq[Item] =
  ## Prédicat numérique [k] (1 = premier).
  if k >= 1 and k <= src.len: @[src[k - 1]] else: @[]

# --- Chemins simples (enfant/enfant/…, sans prédicat) : sans allocation ------

proc existeDepuis(d: Doc, n: Idx, noms: openArray[Sym], k: int): bool =
  if k == noms.len: return true
  for e in d.enfants(n):
    if d.noeuds[e].nom == noms[k] and existeDepuis(d, e, noms, k + 1): return true

proc existeChemin*(d: Doc, depart: Item, noms: openArray[Sym]): bool =
  ## exists(a/b/c) depuis `depart`, sans construire de séquence.
  if noms.len == 0: return true
  if depart.noeud == Aucun and depart.attr < 0:            # depuis le document
    d.noeuds.len > 0 and d.noeuds[0].nom == noms[0] and existeDepuis(d, 0, noms, 1)
  elif depart.attr < 0:
    existeDepuis(d, depart.noeud, noms, 0)
  else:
    false

proc compterDepuis(d: Doc, n: Idx, noms: openArray[Sym], k: int): int =
  if k == noms.len: return 1
  for e in d.enfants(n):
    if d.noeuds[e].nom == noms[k]: result += compterDepuis(d, e, noms, k + 1)

proc compteChemin*(d: Doc, depart: Item, noms: openArray[Sym]): Dec =
  ## count(a/b/c) depuis `depart`.
  if noms.len == 0: return decimalDe(1)
  if depart.noeud == Aucun and depart.attr < 0:
    if d.noeuds.len > 0 and d.noeuds[0].nom == noms[0]:
      return decimalDe(compterDepuis(d, 0, noms, 1))
    return decimalDe(0)
  if depart.attr >= 0: return decimalDe(0)
  decimalDe(compterDepuis(d, depart.noeud, noms, 0))

# --- Valeurs ------------------------------------------------------------------

proc texteRecursif(d: Doc, n: Idx, r: var string) =
  ## Valeur textuelle d'un élément : son texte et celui de ses descendants.
  ## (Le DOM concatène le texte direct ; l'entrelacement exact texte/enfants
  ## n'a pas d'importance pour des factures, qui n'ont pas de contenu mixte.)
  r.add d.texteDe(d.noeuds[n].texte)
  for e in d.enfants(n): texteRecursif(d, e, r)

proc chaineDe*(d: Doc, it: Item): string =
  if it.attr >= 0:
    if it.attr < d.attrs.len: d.texteDe(d.attrs[it.attr].valeur) else: ""
  elif it.noeud == Aucun:
    (if d.noeuds.len > 0: (var r = ""; texteRecursif(d, 0, r); r) else: "")
  else:
    var r = ""
    texteRecursif(d, it.noeud, r)
    r

proc premiereChaine*(d: Doc, src: seq[Item]): string =
  if src.len > 0: chaineDe(d, src[0]) else: ""

proc decDe*(d: Doc, src: seq[Item]): Dec =
  ## xs:decimal(chemin) : le premier nœud converti ; séquence vide -> absent.
  if src.len > 0: parseDec(chaineDe(d, src[0])) else: Absent

proc decimauxDe*(d: Doc, src: seq[Item]): seq[Dec] =
  for it in src: result.add parseDec(chaineDe(d, it))

func versChaine*(x: Dec): string = (if x.ok: $x else: "")
func versChaine*(b: bool): string = (if b: "true" else: "false")
func versBool*(x: Dec): bool = x.ok and not x.estNul

func compte*(src: seq[Item]): Dec = decimalDe(src.len)
func compte*(src: seq[Dec]): Dec = decimalDe(src.len)

func somme*(xs: seq[Dec]): Dec =
  ## sum() ; une valeur non numérique rend la somme absente (erreur XPath).
  result = decimalDe(0)
  for x in xs: result = result + x

proc somme*(d: Doc, src: seq[Item]): Dec = somme(decimauxDe(d, src))

# --- Comparaisons générales (« existe-t-il une paire telle que… ») -------------

func appliquer(op: OpCmp, c: int): bool =
  case op
  of oEq: c == 0
  of oNe: c != 0
  of oLt: c < 0
  of oLe: c <= 0
  of oGt: c > 0
  of oGe: c >= 0

func inverse*(op: OpCmp): OpCmp =
  ## a op b  <=>  b (inverse op) a
  case op
  of oLt: oGt
  of oLe: oGe
  of oGt: oLt
  of oGe: oLe
  else: op

func comparer*(a, b: string, op: OpCmp): bool = appliquer(op, cmp(a, b))
func comparer*(a, b: Dec, op: OpCmp): bool =
  a.ok and b.ok and appliquer(op, cmpDec(a, b))
func comparer*(a, b: bool, op: OpCmp): bool = appliquer(op, cmp(ord(a), ord(b)))

proc comparer*(d: Doc, a: seq[Item], b: string, op: OpCmp): bool =
  for it in a:
    if comparer(chaineDe(d, it), b, op): return true

proc comparer*(d: Doc, a: seq[Item], b: Dec, op: OpCmp): bool =
  for it in a:
    if comparer(parseDec(chaineDe(d, it)), b, op): return true

proc comparer*(d: Doc, a, b: seq[Item], op: OpCmp): bool =
  for x in a:
    let sx = chaineDe(d, x)
    for y in b:
      if comparer(sx, chaineDe(d, y), op): return true

proc comparer*(d: Doc, a: seq[Item], b: bool, op: OpCmp): bool =
  ## cbc:ChargeIndicator = false() : XPath 2.0 convertit le TEXTE du nœud en
  ## booléen ("true"/"1", "false"/"0") ; une autre valeur ne correspond pas.
  for it in a:
    let v = chaineDe(d, it).strip
    if v in ["true", "1"]:
      if comparer(true, b, op): return true
    elif v in ["false", "0"]:
      if comparer(false, b, op): return true

func comparer*(a: seq[Dec], b: Dec, op: OpCmp): bool =
  for x in a:
    if comparer(x, b, op): return true

# --- Fonctions XPath sur les chaînes -------------------------------------------

func normaliserEspaces*(s: string): string =
  ## normalize-space() : blancs XML seulement (pas les espaces Unicode).
  var mot = false
  for c in s:
    if c in {' ', '\t', '\n', '\r'}:
      mot = false
    else:
      if not mot and result.len > 0: result.add ' '
      result.add c
      mot = true

func longueur*(s: string): Dec =
  ## string-length() compte des caractères, pas des octets.
  decimalDe(s.runeLen)

func apres*(s, motif: string): string =
  ## substring-after()
  if motif.len == 0: return s
  let k = s.find(motif)
  if k < 0: "" else: s[k + motif.len .. ^1]

func avant*(s, motif: string): string =
  ## substring-before()
  if motif.len == 0: return ""
  let k = s.find(motif)
  if k < 0: "" else: s[0 ..< k]

func contient*(s, motif: string): bool = motif.len == 0 or s.find(motif) >= 0
func commencePar*(s, motif: string): bool = s.startsWith(motif)
func finitPar*(s, motif: string): bool = s.endsWith(motif)
func majuscules*(s: string): string = unicode.toUpper(s)
func minuscules*(s: string): string = unicode.toLower(s)

# --- Emplacement d'une erreur ---------------------------------------------------

proc chemin*(d: Doc, noms: Interner, n: Idx): string =
  ## "/Invoice[1]/InvoiceLine[2]" : noms locaux et rang parmi les frères de même nom.
  var parts: seq[string]
  var x = n
  while x != Aucun and x >= 0 and x < d.noeuds.len:
    let nd = d.noeuds[x]
    var rang = 1
    if nd.parent != Aucun:
      for f in d.enfants(nd.parent):
        if f == x: break
        if d.noeuds[f].nom == nd.nom: inc rang
    var local = noms.nom(nd.nom)
    let k = local.rfind('}')
    if k >= 0: local = local[k + 1 .. ^1]
    parts.add "/" & local & "[" & $rang & "]"
    x = nd.parent
  for k in countdown(parts.high, 0): result.add parts[k]

proc signaler*(erreurs: var seq[Erreur], info: InfoAssertion, d: Doc,
               noms: Interner, n: Idx) =
  erreurs.add Erreur(id: info.id, flag: info.flag, message: info.message,
                     chemin: chemin(d, noms, n))

{.pop.}
