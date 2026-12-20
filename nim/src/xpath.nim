## Analyse d'un sous-ensemble de XPath 2.0 en arbre syntaxique (`Expr`).
##
## Nim ordinaire, appelé à la compilation par la macro. Tout ce qui sort du
## sous-ensemble lève `NonSupporte` avec un message précis : la règle est
## alors signalée comme non traduite, jamais ignorée en silence.

import std/strutils

type
  NonSupporte* = object of CatchableError

  Axe* = enum
    axEnfant, axAttribut, axParent, axSoi, axDescendant,
    axAncetre, axAncetreOuSoi, axFrerePrecedent, axFrereSuivant, axPrecedent, axSuivant

  TestKind* = enum
    tNom          ## pfx:local ou local
    tTout         ## *
    tEspace       ## pfx:*
    tNoeud        ## node()
    tTexte        ## text()
    tGroupe       ## (a | b) : une expression de nœuds comme étape

  ExprKind* = enum
    eChaine, eNombre, eVariable, eAppel, eBinaire, eNegation, eSi,
    eChemin, eContexte, eFiltre, eMap, eSequence, eQuantifie, eConversion, ePour

  Etape* = object
    axe*: Axe
    test*: TestKind
    prefixe*, local*: string
    groupe*: Expr                     ## tGroupe : l'expression entre parenthèses
    predicats*: seq[Expr]

  Expr* = ref object
    case kind*: ExprKind
    of eChaine, eNombre, eVariable:
      texte*: string                    ## valeur littérale ou nom de variable
    of eAppel:
      fonction*: string                 ## nom tel qu'écrit : "count", "xs:decimal"
      args*: seq[Expr]
    of eBinaire:
      op*: string                       ## "or" "and" "=" "!=" "<" … "+" "div" "|"
      gauche*, droite*: Expr
    of eNegation:
      operande*: Expr
    of eSi:
      condition*, alors*, sinon*: Expr
    of eChemin:
      absolu*: bool                     ## commence par /
      depart*: Expr                     ## nil, ou expression primaire ($v, f(), (…))
      etapes*: seq[Etape]
    of eContexte:
      discard
    of eFiltre:
      base*: Expr                       ## (expr)[prédicat]
      filtres*: seq[Expr]
    of eMap:
      source*: Expr                     ## chemin/f(…) : f évaluée pour chaque
      appel*: Expr                      ## nœud de source, pris comme contexte
    of eSequence:
      elements*: seq[Expr]              ## ('a', 'b', 'c')
    of eQuantifie, ePour:
      chaque*: bool                     ## every (true) ou some (false)
      liaisons*: seq[(string, Expr)]    ## $v in expr, …
      satisfait*: Expr                  ## condition (some/every) ou résultat (for … return)
    of eConversion:
      valeur*: Expr                     ## valeur castable as / cast as type
      versType*: string                 ## "xs:decimal", "xs:date"…
      teste*: bool                      ## true : castable as ; false : cast as

# --- Lexique ------------------------------------------------------------

type
  JetonKind = enum
    jNom, jNombre, jChaine, jVariable, jSymbole, jFin
  Jeton = object
    kind: JetonKind
    texte: string

func estDebutNom(c: char): bool = c in {'a'..'z', 'A'..'Z', '_'} or ord(c) >= 128
func estCarNom(c: char): bool = estDebutNom(c) or c in {'0'..'9', '-', '.'}

proc decouper(src: string): seq[Jeton] {.raises: [NonSupporte].} =
  var i = 0
  while i < src.len:
    let c = src[i]
    if c in {' ', '\t', '\n', '\r'}:
      inc i
    elif c in {'\'', '"'}:
      # littéral ; '' à l'intérieur représente une apostrophe
      var s = ""
      inc i
      while true:
        if i >= src.len: raise newException(NonSupporte, "chaîne non fermée")
        if src[i] == c:
          if i + 1 < src.len and src[i + 1] == c: s.add c; i += 2; continue
          inc i; break
        s.add src[i]; inc i
      result.add Jeton(kind: jChaine, texte: s)
    elif c in {'0'..'9'} or (c == '.' and i + 1 < src.len and src[i + 1] in {'0'..'9'}):
      var j = i
      while j < src.len and src[j] in {'0'..'9', '.'}: inc j
      if j < src.len and src[j] in {'e', 'E'}:
        raise newException(NonSupporte, "nombre en notation scientifique")
      result.add Jeton(kind: jNombre, texte: src[i ..< j]); i = j
    elif c == '$':
      var j = i + 1
      while j < src.len and (estCarNom(src[j]) or src[j] == ':'): inc j
      result.add Jeton(kind: jVariable, texte: src[i + 1 ..< j]); i = j
    elif estDebutNom(c):
      var j = i
      while j < src.len and estCarNom(src[j]): inc j
      # pfx:local ou pfx:* (mais pas l'axe « :: »)
      if j + 1 < src.len and src[j] == ':' and src[j + 1] != ':':
        if src[j + 1] == '*':
          j += 2
        elif estDebutNom(src[j + 1]):
          inc j
          while j < src.len and estCarNom(src[j]): inc j
      result.add Jeton(kind: jNom, texte: src[i ..< j]); i = j
    else:
      let deux = if i + 1 < src.len: src[i .. i + 1] else: ""
      if deux in ["//", "!=", "<=", ">=", "..", "::"]:
        result.add Jeton(kind: jSymbole, texte: deux); i += 2
      elif c in {'/', '(', ')', '[', ']', '@', ',', '.', '*', '=', '<', '>', '+', '-', '|', '?'}:
        result.add Jeton(kind: jSymbole, texte: $c); inc i
      else:
        raise newException(NonSupporte, "caractère inattendu : " & c)
  result.add Jeton(kind: jFin)

# --- Syntaxe (descente récursive, une fonction par niveau de priorité) -----

type Analyseur = object
  jetons: seq[Jeton]
  i: int

func courant(a: Analyseur): Jeton = a.jetons[min(a.i, a.jetons.high)]
func suivant(a: Analyseur): Jeton = a.jetons[min(a.i + 1, a.jetons.high)]
func est(a: Analyseur, s: string): bool =
  a.courant.kind == jSymbole and a.courant.texte == s
func estMot(a: Analyseur, s: string): bool =
  a.courant.kind == jNom and a.courant.texte == s

proc attendre(a: var Analyseur, s: string) {.raises: [NonSupporte].} =
  if not a.est(s):
    raise newException(NonSupporte, "« " & s & " » attendu, trouvé « " & a.courant.texte & " »")
  inc a.i

proc expr(a: var Analyseur): Expr {.raises: [NonSupporte].}
proc et(a: var Analyseur): Expr {.raises: [NonSupporte].}

func binaire(op: string, g, d: Expr): Expr =
  Expr(kind: eBinaire, op: op, gauche: g, droite: d)

func debutEtape(a: Analyseur): bool =
  ## Le jeton courant peut-il commencer une étape de chemin ?
  let j = a.courant
  (j.kind == jNom) or (j.kind == jSymbole and j.texte in ["@", ".", "..", "*"])

proc primaire(a: var Analyseur): Expr {.raises: [NonSupporte].}

proc predicats(a: var Analyseur): seq[Expr] {.raises: [NonSupporte].} =
  while a.est("["):
    inc a.i
    result.add expr(a)
    a.attendre("]")

proc etape(a: var Analyseur, axe = axEnfant): Etape {.raises: [NonSupporte].} =
  var ax = axe
  if a.est(".."):
    inc a.i
    return Etape(axe: axParent, test: tNoeud)
  if a.est("."):
    inc a.i
    return Etape(axe: (if ax == axDescendant: axDescendant else: axSoi), test: tNoeud,
                 predicats: predicats(a))
  if a.est("@"):
    inc a.i
    ax = axAttribut
  elif a.courant.kind == jNom and a.suivant.kind == jSymbole and a.suivant.texte == "::":
    let nomAxe = a.courant.texte
    a.i += 2
    case nomAxe
    of "child": discard
    of "attribute": ax = axAttribut
    of "self": ax = axSoi
    of "parent": ax = axParent
    of "ancestor": ax = axAncetre
    of "ancestor-or-self": ax = axAncetreOuSoi
    of "preceding-sibling": ax = axFrerePrecedent
    of "following-sibling": ax = axFrereSuivant
    of "preceding": ax = axPrecedent
    of "following": ax = axSuivant
    else: raise newException(NonSupporte, "axe " & nomAxe & ":: non supporté")
  var e = Etape(axe: ax)
  let j = a.courant
  if a.est("*"):
    inc a.i
    e.test = tTout
  elif j.kind == jNom:
    inc a.i
    if a.est("("):                     # node() / text()
      inc a.i
      a.attendre(")")
      case j.texte
      of "node": e.test = tNoeud
      of "text": e.test = tTexte
      else: raise newException(NonSupporte, "test de nœud " & j.texte & "()")
    elif j.texte.endsWith(":*"):
      e.test = tEspace
      e.prefixe = j.texte[0 ..< j.texte.len - 2]
    else:
      e.test = tNom
      let k = j.texte.find(':')
      if k >= 0: (e.prefixe = j.texte[0 ..< k]; e.local = j.texte[k + 1 .. ^1])
      else: e.local = j.texte
  else:
    raise newException(NonSupporte, "étape attendue, trouvé « " & j.texte & " »")
  e.predicats = predicats(a)
  e

proc etapeOuFin(a: var Analyseur, c: Expr): Expr {.raises: [NonSupporte].} =
  ## Après « / » ou « // » : une étape ordinaire, un groupe « (a | b) » au
  ## milieu du chemin, ou, en dernière position, une fonction ou une
  ## expression appliquée à chaque nœud (cac:X/xs:decimal(cbc:Y),
  ## cac:X/(cbc:Y = 'Z')).
  result = c
  let estFonction = a.courant.kind == jNom and a.suivant.kind == jSymbole and
                    a.suivant.texte == "(" and a.courant.texte notin ["node", "text"]
  if estFonction or a.est("("):
    let x = primaire(a)
    let f = predicats(a)
    if a.est("/") or a.est("//"):
      if estFonction: raise newException(NonSupporte, "étape après une fonction dans un chemin")
      c.etapes.add Etape(axe: axEnfant, test: tGroupe, groupe: x, predicats: f)
    else:
      result = Expr(kind: eMap, source: c, appel: x)
      if f.len > 0: result = Expr(kind: eFiltre, base: result, filtres: f)
  else:
    c.etapes.add etape(a)

proc suiteDeChemin(a: var Analyseur, c: Expr): Expr {.raises: [NonSupporte].} =
  ## Ajoute à c les étapes « /x » et « //x » qui suivent.
  result = c
  while a.est("/") or a.est("//"):
    let desc = a.est("//")
    inc a.i
    if desc: c.etapes.add Etape(axe: axDescendant, test: tNoeud)
    result = a.etapeOuFin(c)
    if result != c: return

proc primaire(a: var Analyseur): Expr =
  let j = a.courant
  case j.kind
  of jChaine:
    inc a.i; Expr(kind: eChaine, texte: j.texte)
  of jNombre:
    inc a.i; Expr(kind: eNombre, texte: j.texte)
  of jVariable:
    inc a.i; Expr(kind: eVariable, texte: j.texte)
  of jSymbole:
    if j.texte == "(":
      inc a.i
      if a.est(")"):
        inc a.i
        return Expr(kind: eSequence)            # () : séquence vide
      let e = expr(a)
      if a.est(","):
        var elts = @[e]
        while a.est(","):
          inc a.i
          elts.add expr(a)
        a.attendre(")")
        return Expr(kind: eSequence, elements: elts)
      a.attendre(")")
      e
    else:
      raise newException(NonSupporte, "expression attendue, trouvé « " & j.texte & " »")
  of jNom:
    # if (…) then … else …
    if j.texte == "if" and a.suivant.kind == jSymbole and a.suivant.texte == "(":
      a.i += 2
      let c = expr(a)
      a.attendre(")")
      if not a.estMot("then"): raise newException(NonSupporte, "then attendu")
      inc a.i
      let x = expr(a)
      if not a.estMot("else"): raise newException(NonSupporte, "else attendu")
      inc a.i
      return Expr(kind: eSi, condition: c, alors: x, sinon: expr(a))
    if j.texte == "let" and a.suivant.kind == jVariable:
      raise newException(NonSupporte, "expression " & j.texte & " $… non supportée")
    # appel de fonction
    inc a.i
    a.attendre("(")
    var args: seq[Expr]
    if not a.est(")"):
      args.add expr(a)
      while a.est(","):
        inc a.i
        args.add expr(a)
    a.attendre(")")
    Expr(kind: eAppel, fonction: j.texte, args: args)
  of jFin:
    raise newException(NonSupporte, "expression incomplète")

func estAppel(a: Analyseur): bool =
  a.courant.kind == jNom and a.suivant.kind == jSymbole and a.suivant.texte == "(" and
    a.courant.texte notin ["node", "text"]

proc quantifiee(a: var Analyseur): Expr {.raises: [NonSupporte].} =
  ## some|every $v in E (, $w in F)* satisfies C   /   for $v in E (, …)* return R
  let pour = a.courant.texte == "for"
  result = (if pour: Expr(kind: ePour) else: Expr(kind: eQuantifie, chaque: a.courant.texte == "every"))
  inc a.i
  while true:
    if a.courant.kind != jVariable: raise newException(NonSupporte, "$variable attendue")
    let v = a.courant.texte
    inc a.i
    if not a.estMot("in"): raise newException(NonSupporte, "in attendu")
    inc a.i
    result.liaisons.add (v, et(a))
    if a.est(","): inc a.i
    else: break
  let motCle = (if pour: "return" else: "satisfies")
  if not a.estMot(motCle): raise newException(NonSupporte, motCle & " attendu")
  inc a.i
  result.satisfait = (if pour: expr(a) else: et(a))

proc cheminOuPrimaire(a: var Analyseur): Expr {.raises: [NonSupporte].} =
  if a.courant.kind == jNom and a.courant.texte in ["some", "every", "for"] and
     a.suivant.kind == jVariable:
    return quantifiee(a)
  if a.est("/") or a.est("//"):
    let c = Expr(kind: eChemin, absolu: true)
    if a.est("//"):
      inc a.i
      c.etapes.add Etape(axe: axDescendant, test: tNoeud)
      let r = a.etapeOuFin(c)
      if r != c: return r
    else:
      inc a.i
      if a.debutEtape() or a.est("("):
        let r = a.etapeOuFin(c)
        if r != c: return r
    return a.suiteDeChemin(c)
  if a.courant.kind in {jChaine, jNombre, jVariable} or a.est("(") or a.estAppel() or
     (a.courant.kind == jNom and a.courant.texte == "if" and a.suivant.texte == "("):
    var p = primaire(a)
    let f = predicats(a)
    if f.len > 0: p = Expr(kind: eFiltre, base: p, filtres: f)
    if a.est("/") or a.est("//"):
      return a.suiteDeChemin(Expr(kind: eChemin, depart: p))
    return p
  if a.debutEtape():
    let c = Expr(kind: eChemin)
    c.etapes.add etape(a)
    let r = a.suiteDeChemin(c)
    if r != c: return r
    # « . » seul : le nœud contexte
    if c.etapes.len == 1 and c.etapes[0].axe == axSoi and c.etapes[0].predicats.len == 0:
      return Expr(kind: eContexte)
    return c
  primaire(a)

proc union(a: var Analyseur): Expr {.raises: [NonSupporte].} =
  result = cheminOuPrimaire(a)
  while a.est("|") or a.estMot("union"):
    inc a.i
    result = binaire("|", result, cheminOuPrimaire(a))

proc unaire(a: var Analyseur): Expr {.raises: [NonSupporte].} =
  if a.est("-"):
    inc a.i
    return Expr(kind: eNegation, operande: unaire(a))
  if a.est("+"):
    inc a.i
  union(a)

proc conversion(a: var Analyseur): Expr {.raises: [NonSupporte].} =
  ## E castable as xs:T  /  E cast as xs:T
  result = unaire(a)
  if (a.estMot("castable") or a.estMot("cast")) and a.suivant.kind == jNom and
     a.suivant.texte == "as":
    let teste = a.courant.texte == "castable"
    a.i += 2
    if a.courant.kind != jNom: raise newException(NonSupporte, "type attendu après as")
    var t = a.courant.texte
    inc a.i
    if a.est("?"): inc a.i
    result = Expr(kind: eConversion, valeur: result, versType: t, teste: teste)
  elif a.estMot("instance") or a.estMot("treat"):
    raise newException(NonSupporte, a.courant.texte & " of / as non supporté")

proc multiplicatif(a: var Analyseur): Expr {.raises: [NonSupporte].} =
  result = conversion(a)
  while a.est("*") or a.estMot("div") or a.estMot("mod") or a.estMot("idiv"):
    let op = a.courant.texte
    inc a.i
    result = binaire(op, result, conversion(a))

proc additif(a: var Analyseur): Expr {.raises: [NonSupporte].} =
  result = multiplicatif(a)
  while a.est("+") or a.est("-"):
    let op = a.courant.texte
    inc a.i
    result = binaire(op, result, multiplicatif(a))

const Comparaisons = ["=", "!=", "<", "<=", ">", ">="]
const ComparaisonsValeur = ["eq", "ne", "lt", "le", "gt", "ge"]

proc intervalle(a: var Analyseur): Expr {.raises: [NonSupporte].} =
  ## a to b
  result = additif(a)
  if a.estMot("to"):
    inc a.i
    result = binaire("to", result, additif(a))

proc comparaison(a: var Analyseur): Expr {.raises: [NonSupporte].} =
  result = intervalle(a)
  let j = a.courant
  if j.kind == jSymbole and j.texte in Comparaisons:
    inc a.i
    result = binaire(j.texte, result, intervalle(a))
  elif j.kind == jNom and j.texte in ComparaisonsValeur:
    inc a.i
    result = binaire(Comparaisons[ComparaisonsValeur.find(j.texte)], result, intervalle(a))

proc et(a: var Analyseur): Expr =
  result = comparaison(a)
  while a.estMot("and"):
    inc a.i
    result = binaire("and", result, comparaison(a))

proc expr(a: var Analyseur): Expr =
  result = et(a)
  while a.estMot("or"):
    inc a.i
    result = binaire("or", result, et(a))

proc analyserXPath*(src: string): Expr {.raises: [NonSupporte].} =
  var a = Analyseur(jetons: decouper(src))
  result = expr(a)
  if a.courant.kind != jFin:
    raise newException(NonSupporte, "suite inattendue : « " & a.courant.texte & " »")
