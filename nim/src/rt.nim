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

var erreurXPath* {.threadvar.}: bool
  ## Levé quand XPath 2.0 lèverait une erreur dynamique (XPTY0004 : plusieurs
  ## valeurs là où une seule est permise ; FORG0001 : conversion en nombre
  ## impossible). Le code généré le lit après chaque test : dans un motif,
  ## l'erreur vaut « ne correspond pas » ; dans une assertion, elle est
  ## signalée (flag « erreur-dynamique »), comme Saxon qui s'arrêterait.

template et*(a, b: bool): bool =
  ## `a and b` (évaluation paresseuse conservée : c'est un template). Écrit
  ## comme un appel, le code généré reste valide quand `repr` coupe les
  ## longues lignes (une coupure après `and` peut casser l'indentation).
  a and b

template ou*(a, b: bool): bool =
  ## `a or b`, voir `et`.
  a or b

# --- Boucles du code généré, sous forme de templates --------------------------
# Le code généré n'écrit pas de `(block: …)` au milieu des expressions (fragile
# une fois rendu en texte) : il appelle ces templates, développés à la
# compilation (aucun coût à l'exécution).

proc ajouter*(r: var seq[Dec], v: Dec) =
  ## xs:decimal(()) est une séquence vide : rien à ajouter
  if v.ok: r.add v
proc ajouter*[T](r: var seq[T], v: T) = r.add v
proc ajouter*[T](r: var seq[T], v: seq[T]) = r.add v

# Paramètres `untyped` et type des éléments donné explicitement : un paramètre
# `typed` (ou un typeof) ferait analyser chaque argument deux fois, et le coût
# doublerait à chaque niveau d'imbrication (les règles Factur-X EXTENDED sont
# très imbriquées : 9 minutes de compilation au lieu de 40 s).

template filtreSeq*(src, x: untyped, T: typedesc, cond: untyped): untyped =
  ## src[cond] : les éléments de src (liés à x) pour lesquels cond est vraie.
  block:
    var r: seq[T]
    for x in src:
      if cond: r.add x
    r

template pourChaque*(src, x: untyped, T: typedesc, valeur: untyped): untyped =
  ## for x in src return valeur (valeur : un T ou une seq[T]), concaténé.
  block:
    var r: seq[T]
    for x in src:
      # la valeur d'abord dans une variable : `ajouter` est surchargé, et
      # Nim ré-analyserait sinon l'expression pour chaque surcharge candidate
      # (3 puissance le nombre de « for » imbriqués)
      let v = valeur
      ajouter(r, v)
    r

proc enSeq*(v: Dec): seq[Dec] = (if v.ok: @[v] else: @[])
proc enSeq*[T](v: T): seq[T] = @[v]
proc enSeq*[T](v: seq[T]): seq[T] = v

func present*(v: Dec): bool = v.ok          ## une variable « $x in xs:decimal(()) » est vide
func present*(v: string): bool = true
func present*(v: bool): bool = true

template quelque*(src, x, cond: untyped): bool =
  ## some x in src satisfies cond
  block:
    var ok = false
    for x in src:
      if cond: (ok = true; break)
    ok

template chaque*(src, x, cond: untyped): bool =
  ## every x in src satisfies cond
  block:
    var ok = true
    for x in src:
      if not cond: (ok = false; break)
    ok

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
  ## Pour `//` : chaque nœud et tous ses descendants éléments. Les
  ## descendants d'un élément sont contigus : ]n, fin[ (voir dom.nim).
  for it in src:
    result.add it
    if it.attr >= 0: continue
    let (debut, fin) = (if it.noeud == Aucun: (0'i32, d.noeuds.len.int32)
                        else: (it.noeud + 1, d.noeuds[it.noeud].fin))
    for k in debut ..< fin: result.add itemDe(k)
  ordonner(result)

proc tousNommes*(d: Doc, s: Sym): seq[Item] =
  ## //nom depuis le document : la chaîne des éléments de ce nom.
  let k = int(int32(s))
  if k < 0 or k >= d.premierParNom.len: return
  var x = d.premierParNom[k]
  while x != Aucun:
    result.add itemDe(x)
    x = d.noeuds[x].suivantMemeNom

proc descendantsNommes*(d: Doc, src: seq[Item], s: Sym): seq[Item] =
  ## src//nom : les éléments de ce nom parmi les descendants (stricts) de
  ## chaque nœud de src ; depuis le document, tous les éléments de ce nom.
  let k = int(int32(s))
  if k < 0 or k >= d.premierParNom.len: return
  for it in src:
    if it.attr >= 0: continue
    if it.noeud == Aucun: return tousNommes(d, s)
    let (debut, fin) = (it.noeud + 1, d.noeuds[it.noeud].fin)
    var x = d.premierParNom[k]
    while x != Aucun and x < fin:
      if x >= debut: result.add itemDe(x)
      x = d.noeuds[x].suivantMemeNom
  ordonner(result)

proc ancetres*(d: Doc, src: seq[Item], s: Sym, avecSoi: bool, tous: bool): seq[Item] =
  ## ancestor::nom (ou ancestor-or-self::, ou ::* si `tous`).
  for it in src:
    var x = (if it.attr >= 0: it.noeud elif avecSoi: it.noeud
             elif it.noeud != Aucun: d.noeuds[it.noeud].parent else: Aucun)
    while x != Aucun:
      if tous or d.noeuds[x].nom == s: result.add itemDe(x)
      x = d.noeuds[x].parent
  ordonner(result)

proc freres*(d: Doc, src: seq[Item], s: Sym, avant: bool, tous: bool): seq[Item] =
  ## preceding-sibling::nom (avant) ou following-sibling::nom.
  for it in src:
    if not estElement(it): continue
    let p = d.noeuds[it.noeud].parent
    if p == Aucun: continue
    for f in d.enfants(p):
      if (avant and f < it.noeud) or (not avant and f > it.noeud):
        if tous or d.noeuds[f].nom == s: result.add itemDe(f)
  ordonner(result)

proc precedents*(d: Doc, src: seq[Item], s: Sym, avant: bool, tous: bool): seq[Item] =
  ## preceding::nom / following::nom : éléments avant (après) dans l'ordre du
  ## document, ancêtres (descendants) exclus.
  for it in src:
    if it.noeud == Aucun: continue
    var anc: seq[Idx]
    var x = it.noeud
    while x != Aucun:
      anc.add x
      x = d.noeuds[x].parent
    for k in 0'i32 ..< d.noeuds.len.int32:
      if not (tous or d.noeuds[k].nom == s): continue
      if avant:
        if k < it.noeud and k notin anc: result.add itemDe(k)
      else:
        if k > it.noeud:
          var y = d.noeuds[k].parent
          var dessous = false
          while y != Aucun:
            if y == it.noeud: (dessous = true; break)
            y = d.noeuds[y].parent
          if not dessous: result.add itemDe(k)
  ordonner(result)

proc union*(a, b: seq[Item]): seq[Item] =
  result = a & b
  ordonner(result)

func nieme*[T](src: seq[T], k: int): seq[T] =
  ## Prédicat numérique [k] (1 = premier), sur des nœuds ou des valeurs.
  if k >= 1 and k <= src.len: @[src[k - 1]] else: @[]

proc nieme*[T](src: seq[T], k: Dec): seq[T] =
  ## Prédicat de position calculé : $digits[$i + 1].
  if k.ok and k.estEntier and k >= decimalDe(1) and k <= decimalDe(src.len):
    @[src[int(reduireEntier(k)) - 1]]
  else: @[]

func derniere*[T](src: seq[T]): seq[T] =
  ## [last()]
  if src.len > 0: @[src[^1]] else: @[]

func renverse*[T](src: seq[T]): seq[T] =
  ## reverse()
  for k in countdown(src.high, 0): result.add src[k]

proc intervalleDec*(a, b: Dec): seq[Dec] =
  ## a to b (entiers) ; au plus un million de valeurs.
  if not (a.ok and b.ok and a.estEntier and b.estEntier):
    if a.ok and b.ok: erreurXPath = true
    return
  let (x, y) = (reduireEntier(a), reduireEntier(b))
  if y - x > 1_000_000: (erreurXPath = true; return)
  for k in x .. y: result.add decimalDe(k)

proc codesCaracteres*(s: string): seq[Dec] =
  ## string-to-codepoints()
  for r in s.runes: result.add decimalDe(int32(r))

proc depuisCodes*(xs: seq[Dec]): string =
  ## codepoints-to-string()
  for x in xs:
    if not (x.ok and x.estEntier) or x < decimalDe(1) or decimalDe(0x10FFFF) < x:
      erreurXPath = true
      continue
    result.add $Rune(int(reduireEntier(x)))

proc unDec*(xs: seq[Dec]): Dec =
  ## Une séquence de nombres là où XPath n'en permet qu'un : vide -> absent,
  ## plusieurs -> erreur dynamique.
  if xs.len > 1: erreurXPath = true
  if xs.len > 0: xs[0] else: Absent

proc ebvBooleens*(xs: seq[bool]): bool =
  ## Valeur booléenne d'une séquence de booléens (chemin/(test)) : un seul
  ## booléen -> sa valeur ; plusieurs -> erreur dynamique FORG0006 (Saxon).
  if xs.len > 1: erreurXPath = true
  xs.len > 0 and xs[0]

proc versBooleen*(s: string): bool =
  ## cast as xs:boolean
  case s.strip
  of "true", "1": true
  of "false", "0": false
  else: (erreurXPath = true; false)

proc formatEntier*(x: Dec, largeur: int): string =
  ## format-integer(x, '00…0') : entier complété par des zéros.
  if not (x.ok and x.estEntier): (erreurXPath = true; return "")
  let v = reduireEntier(x)
  result = $abs(v)
  while result.len < largeur: result = "0" & result
  if v < 0: result = "-" & result

proc textes*(d: Doc, src: seq[Item]): seq[string] =
  ## …/text() : le texte direct de chaque élément (vide : pas de nœud texte).
  for it in src:
    if estElement(it):
      let t = d.texteDe(d.noeuds[it.noeud].texte)
      if t.len > 0: result.add t

# --- Chemins simples (enfant/enfant/…, sans prédicat) : sans allocation ------

func parentDe*(d: Doc, n: Idx): Idx =
  ## Parent de n (Aucun si n est la racine ou Aucun) : pour les motifs.
  if n >= 0 and n < d.noeuds.len: d.noeuds[n].parent else: Aucun

func nomDe*(d: Doc, n: Idx): Sym =
  if n >= 0 and n < d.noeuds.len: d.noeuds[n].nom else: SymAucun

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

proc nonBlancRecursif(d: Doc, n: Idx): bool =
  let t = d.noeuds[n].texte
  for k in t.debut ..< t.fin:
    if d.texte[k] notin {' ', '\t', '\n', '\r'}: return true
  for e in d.enfants(n):
    if nonBlancRecursif(d, e): return true

proc nonBlanc*(d: Doc, it: Item): bool =
  ## normalize-space(it) != '' sans construire la chaîne (ni la normaliser).
  if it.attr >= 0:
    if it.attr >= d.attrs.len: return false
    let v = d.attrs[it.attr].valeur
    for k in v.debut ..< v.fin:
      if d.texte[k] notin {' ', '\t', '\n', '\r'}: return true
    false
  elif it.noeud == Aucun: d.noeuds.len > 0 and nonBlancRecursif(d, 0)
  else: nonBlancRecursif(d, it.noeud)

proc nonBlanc*(d: Doc, src: seq[Item]): bool =
  if src.len > 1: erreurXPath = true          # normalize-space(plusieurs nœuds)
  src.len > 0 and nonBlanc(d, src[0])

proc premiereChaine*(d: Doc, src: seq[Item]): string =
  ## Une valeur chaîne là où XPath n'en permet qu'une (argument de fonction…).
  if src.len > 1: erreurXPath = true
  if src.len > 0: chaineDe(d, src[0]) else: ""

proc decStrict*(s: string): Dec =
  ## Conversion qui échoue « comme XPath » : invalide -> erreur dynamique.
  result = parseDec(s)
  if not result.ok: erreurXPath = true

proc decDe*(d: Doc, src: seq[Item]): Dec =
  ## xs:decimal(chemin) : séquence vide -> absent ; plusieurs nœuds ou texte
  ## non numérique -> erreur dynamique.
  if src.len > 1: erreurXPath = true
  if src.len > 0: decStrict(chaineDe(d, src[0])) else: Absent

proc nombreDe*(d: Doc, src: seq[Item]): Dec =
  ## number(chemin) : jamais d'erreur, NaN (absent) si invalide.
  if src.len > 0: parseDec(chaineDe(d, src[0])) else: Absent

proc decimauxDe*(d: Doc, src: seq[Item]): seq[Dec] =
  for it in src: result.add decStrict(chaineDe(d, it))

proc lire*[T](v: T, enErreur: bool): T =
  ## Lecture d'une variable globale : son erreur éventuelle se propage ici,
  ## là où Saxon (évaluation paresseuse) la rencontrerait.
  if enErreur: erreurXPath = true
  v

func versChaine*(x: Dec): string = (if x.ok: $x else: "")
func chaineNombre*(x: Dec): string = (if x.ok: $x else: "NaN")   ## string(number(…))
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
  ## Nœud comparé à un nombre : XPath convertit le texte (erreur si invalide).
  for it in a:
    if comparer(decStrict(chaineDe(d, it)), b, op): return true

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
    else:
      erreurXPath = true            # « … cannot be cast to a boolean »

func comparer*(a: seq[Dec], b: Dec, op: OpCmp): bool =
  for x in a:
    if comparer(x, b, op): return true

proc comparer*(d: Doc, a: seq[Item], b: seq[string], op: OpCmp): bool =
  for it in a:
    let sx = chaineDe(d, it)
    for y in b:
      if comparer(sx, y, op): return true

func comparer*(a: seq[string], b: string, op: OpCmp): bool =
  for x in a:
    if comparer(x, b, op): return true

func comparer*(a, b: seq[string], op: OpCmp): bool =
  for x in a:
    for y in b:
      if comparer(x, y, op): return true

func comparer*(a: seq[Dec], b: seq[Dec], op: OpCmp): bool =
  for x in a:
    for y in b:
      if comparer(x, y, op): return true

# --- Séquences de chaînes -------------------------------------------------------

proc chainesDe*(d: Doc, src: seq[Item]): seq[string] =
  for it in src: result.add chaineDe(d, it)

func distinctes*(xs: seq[string]): seq[string] =
  ## distinct-values() : premier de chaque, dans l'ordre.
  for x in xs:
    if x notin result: result.add x

func joindre*(xs: seq[string], sep: string): string = xs.join(sep)
func compte*(src: seq[string]): Dec = decimalDe(src.len)
proc premiere*(xs: seq[string]): string =
  ## Une chaîne là où XPath n'en permet qu'une : plusieurs -> erreur dynamique.
  if xs.len > 1: erreurXPath = true
  if xs.len > 0: xs[0] else: "" 

func extremum*(xs: seq[Dec], plusGrand: bool): Dec =
  ## min() / max() ; séquence vide -> absent.
  result = Absent
  for x in xs:
    if not x.ok: return Absent
    if not result.ok or (plusGrand and result < x) or (not plusGrand and x < result):
      result = x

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

func sansBlancs*(s: string): string = s.strip     ## pour xs:date()
func contient*(s, motif: string): bool = motif.len == 0 or s.find(motif) >= 0
func commencePar*(s, motif: string): bool = s.startsWith(motif)
func finitPar*(s, motif: string): bool = s.endsWith(motif)
func ascii(s: string): bool =
  for ch in s:
    if ord(ch) >= 128: return false
  true

func majuscules*(s: string): string =
  ## upper-case() ; chemin rapide pour l'ASCII (codes, devises…)
  if ascii(s): s.toUpperAscii else: unicode.toUpper(s)

func minuscules*(s: string): string =
  if ascii(s): s.toLowerAscii else: unicode.toLower(s)

func sousChaine*(s: string, debut: Dec, longueur = Absent): string =
  ## substring(s, debut, longueur) : positions XPath (1 = premier caractère),
  ## bornes arrondies, en caractères et non en octets.
  if not debut.ok: return ""
  let runes = s.toRunes
  let a = arrondi(debut)
  var b = Absent
  if longueur.ok: b = a + arrondi(longueur)
  for k in 1 .. runes.len:
    let p = decimalDe(k)
    if a <= p and (not longueur.ok or p < b):
      result.add $runes[k - 1]

func traduireCars*(s, de, vers: string): string =
  ## translate(s, de, vers)
  let (rs, rde, rvers) = (s.toRunes, de.toRunes, vers.toRunes)
  for r in rs:
    let k = rde.find(r)
    if k < 0: result.add $r
    elif k < rvers.len: result.add $rvers[k]

func nombre*(s: string): Dec =
  ## number() : décimal ou absent (NaN) ; les comparaisons avec NaN sont fausses.
  parseDec(s)

func dateValide*(s: string): bool =
  ## Forme AAAA-MM-JJ (fuseau optionnel ignoré), jour existant.
  let t = s.strip
  if t.len < 10 or t[4] != '-' or t[7] != '-': return false
  for k in [0, 1, 2, 3, 5, 6, 8, 9]:
    if t[k] notin {'0'..'9'}: return false
  func entier(x: string): int =
    for c in x: result = result * 10 + (ord(c) - ord('0'))   # chiffres déjà vérifiés
  let (a, m, j) = (entier(t[0 .. 3]), entier(t[5 .. 6]), entier(t[8 .. 9]))
  if m < 1 or m > 12 or j < 1: return false
  let bissextile = (a mod 4 == 0 and a mod 100 != 0) or a mod 400 == 0
  let jours = [31, (if bissextile: 29 else: 28), 31, 30, 31, 30, 31, 31, 30, 31, 30, 31]
  if j > jours[m - 1]: return false
  t.len == 10 or t[10 .. ^1] == "Z" or (t.len == 16 and t[10] in {'+', '-'})

proc datesDe*(xs: seq[string]): seq[string] =
  ## xs:date(…) : la date reste une chaîne AAAA-MM-JJ (comparée lexicalement) ;
  ## séquence vide -> vide ; date invalide -> erreur dynamique (FORG0001).
  if xs.len > 1: erreurXPath = true
  for x in xs:
    let t = x.strip
    if not dateValide(t): erreurXPath = true
    result.add t
    break

proc nomQualifie*(d: Doc, noms: Interner, src: seq[Item]): string =
  ## name() : le nom tel qu'écrit dans le document.
  if src.len == 0: return ""
  let it = src[0]
  if it.attr >= 0:
    let n = noms.nom(d.attrs[it.attr].nom)
    let k = n.rfind('}')
    return (if k >= 0: n[k + 1 .. ^1] else: n)
  if it.noeud == Aucun: return ""
  noms.nom(d.noeuds[it.noeud].brut)

proc nomLocal*(d: Doc, noms: Interner, src: seq[Item]): string =
  ## local-name()
  let n = nomQualifie(d, noms, src)
  let k = n.rfind(':')
  if k >= 0: n[k + 1 .. ^1] else: n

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

func echapper(s: string, attribut: bool): string =
  for ch in s:
    case ch
    of '&': result.add "&amp;"
    of '<': result.add "&lt;"
    of '>': result.add "&gt;"
    of '"': (if attribut: result.add "&quot;" else: result.add ch)
    else: result.add ch

proc serialiser*(d: Doc, noms: Interner, n: Idx): string =
  ## Le sous-arbre de n comme document XML autonome. Chaque élément redéclare
  ## son préfixe d'origine (verbeux mais toujours correct) ; le texte direct
  ## d'un élément est écrit avant ses enfants (pas de contenu mixte ici).
  if n < 0 or n >= d.noeuds.len: return ""
  proc ecrire(n: Idx, r: var string) =
    let nd = d.noeuds[n]
    let brut = noms.nom(nd.brut)
    let uri = uriDe(noms.nom(nd.nom))
    let k = brut.find(':')
    r.add "<" & brut
    if k >= 0: r.add " xmlns:" & brut[0 ..< k] & "=\"" & echapper(uri, true) & "\""
    else: r.add " xmlns=\"" & echapper(uri, true) & "\""
    for a in nd.attrsDebut ..< nd.attrsFin:
      let nomA = noms.nom(d.attrs[a].nom)
      let uriA = uriDe(nomA)
      var local = nomA
      let f = nomA.rfind('}')
      if f >= 0: local = nomA[f + 1 .. ^1]
      if uriA.len > 0:
        r.add " xmlns:a" & $a & "=\"" & echapper(uriA, true) & "\" a" & $a & ":" & local
      else:
        r.add " " & local
      r.add "=\"" & echapper(d.texteDe(d.attrs[a].valeur), true) & "\""
    r.add ">"
    r.add echapper(d.texteDe(nd.texte), false)
    for e in d.enfants(n): ecrire(e, r)
    r.add "</" & brut & ">"
  ecrire(n, result)

proc signalerDynamique*(erreurs: var seq[Erreur], info: InfoAssertion, d: Doc,
                        noms: Interner, n: Idx) =
  erreurs.add Erreur(id: info.id, flag: "erreur-dynamique",
                     message: "erreur dynamique XPath en évaluant cette règle (Saxon " &
                              "arrêterait la validation) : " & info.message,
                     chemin: chemin(d, noms, n))

proc signaler*(erreurs: var seq[Erreur], info: InfoAssertion, d: Doc,
               noms: Interner, n: Idx) =
  erreurs.add Erreur(id: info.id, flag: info.flag, message: info.message,
                     chemin: chemin(d, noms, n))

{.pop.}

type
  RegleInfo* = object
    ## Une assertion « à plat », avec le contexte de sa règle (catalogue).
    id*, flag*, context*, test*, message*: string
    genre*: string

  Jeu* = object
    ## Tout ce que la macro génère pour un Schematron, réuni.
    nom*, fichier*: string
    valider*: proc (d: Doc, noms: Interner): seq[Erreur] {.nimcall, raises: [].}
    interner*: proc (): Interner {.nimcall, raises: [].}
    regles*: seq[RegleInfo]
    chercher*: proc (id: string): int {.nimcall, raises: [].}
    nonTraduites*: seq[(string, string)]
    nbAssertions*: int

proc moduloChaine*(s: string, m: Dec, entier: bool): Dec =
  ## xs:integer(s) (ou xs:decimal(s)) mod m, où s peut dépasser 64 bits (un IBAN converti en
  ## chiffres en compte une trentaine) : reste calculé chiffre par chiffre.
  let t = s.strip
  if not (m.ok and m.estEntier) or m.estNul or t.len == 0:
    erreurXPath = true
    return Absent
  let mm = abs(reduireEntier(m))
  if mm > 1_000_000_000: return modulo(decStrict(t), m)     # cas inhabituel
  var k = 0
  var negatif = false
  if t[0] in {'+', '-'}: (negatif = t[0] == '-'; k = 1)
  if k >= t.len: (erreurXPath = true; return Absent)
  var reste: int64 = 0
  for j in k ..< t.len:
    if t[j] notin {'0'..'9'}:
      if entier: (erreurXPath = true; return Absent)
      return modulo(decStrict(t), m)                        # xs:decimal avec virgule
    reste = (reste * 10 + int64(ord(t[j]) - ord('0'))) mod mm
  decimalDe(if negatif: -reste else: reste)                 # signe du dividende (XPath)
