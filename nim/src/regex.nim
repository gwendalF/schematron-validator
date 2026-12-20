## Expressions régulières pour `matches()`.
##
## L'expression est analysée À LA COMPILATION (`compilerRegex`, appelé par la
## macro) ; le programme obtenu est inséré comme constante, et seule la mise
## en correspondance (`correspond`) tourne à l'exécution. Pas de PCRE, pas de
## bibliothèque dynamique, rien qui puisse manquer au déploiement.
##
## Sous-ensemble : littéraux, `.`, classes `[a-z]` / `[^…]`, `\d \s \w \D \S \W`,
## échappements, `^ $`, `? * + {n} {n,} {n,m}`, groupes `( | )`. Le reste
## (classes Unicode `\p{…}`, rétro-références…) est refusé à la compilation.

type
  Ensemble* = set[char]

  NoeudKind* = enum
    rClasse, rDebut, rFin, rSuite, rChoix, rRepete

  RNoeud* = object
    ## Programme « à plat » : les fils sont des indices dans `Regex.noeuds`,
    ## ce qui permet de le passer à `newLit` et de le garder en constante.
    kind*: NoeudKind
    classe*: Ensemble          ## rClasse
    fils*: seq[int]            ## rSuite, rChoix (alternatives), rRepete (1 fils)
    min*, max*: int            ## rRepete ; max = -1 : illimité

  Regex* = object
    noeuds*: seq[RNoeud]
    racine*: int

  Analyse = object
    src: string
    i: int
    re: Regex

const
  Chiffres = {'0'..'9'}
  Blancs = {' ', '\t', '\n', '\r'}
  Mots = {'a'..'z', 'A'..'Z', '0'..'9', '_'}
  Tout = {'\0'..'\255'}

func ajouter(a: var Analyse, n: RNoeud): int =
  a.re.noeuds.add n
  a.re.noeuds.high

func classeEchappee(c: char): Ensemble {.raises: [ValueError].} =
  case c
  of 'd': Chiffres
  of 'D': Tout - Chiffres
  of 's': Blancs
  of 'S': Tout - Blancs
  of 'w': Mots
  of 'W': Tout - Mots
  of 'n': {'\n'}
  of 't': {'\t'}
  of 'r': {'\r'}
  of '\\', '.', '-', '^', '$', '[', ']', '(', ')', '{', '}', '|', '?', '*', '+', '/':
    {c}
  else: raise newException(ValueError, "échappement non supporté : \\" & c)

proc choix(a: var Analyse): int {.raises: [ValueError].}

proc lireClasse(a: var Analyse): Ensemble {.raises: [ValueError].} =
  ## Après '[' ; consomme jusqu'à ']'.
  var negatif = false
  if a.i < a.src.len and a.src[a.i] == '^':
    negatif = true; inc a.i
  var premier = true
  while true:
    if a.i >= a.src.len: raise newException(ValueError, "classe non fermée")
    var c = a.src[a.i]
    if c == ']' and not premier:
      inc a.i; break
    premier = false
    var e: Ensemble
    if c == '\\':
      if a.i + 1 >= a.src.len: raise newException(ValueError, "\\ final")
      e = classeEchappee(a.src[a.i + 1]); a.i += 2
    elif c == '[':
      raise newException(ValueError, "soustraction de classes non supportée")
    else:
      inc a.i
      if a.i + 1 < a.src.len and a.src[a.i] == '-' and a.src[a.i + 1] != ']':
        let fin = a.src[a.i + 1]
        if fin < c: raise newException(ValueError, "intervalle inversé")
        e = {c .. fin}; a.i += 2
      else:
        e = {c}
    result = result + e
  if negatif: result = Tout - result

proc lireNombre(a: var Analyse): int {.raises: [ValueError].} =
  var vu = false
  while a.i < a.src.len and a.src[a.i] in Chiffres:
    result = result * 10 + (ord(a.src[a.i]) - ord('0'))
    if result > 1000: raise newException(ValueError, "répétition trop grande")
    vu = true; inc a.i
  if not vu: raise newException(ValueError, "nombre attendu dans {…}")

proc atome(a: var Analyse): int {.raises: [ValueError].} =
  let c = a.src[a.i]
  inc a.i
  case c
  of '.': a.ajouter RNoeud(kind: rClasse, classe: Tout - {'\n', '\r'})
  of '^': a.ajouter RNoeud(kind: rDebut)
  of '$': a.ajouter RNoeud(kind: rFin)
  of '[': a.ajouter RNoeud(kind: rClasse, classe: lireClasse(a))
  of '(':
    if a.i < a.src.len and a.src[a.i] == '?':
      raise newException(ValueError, "groupe (?…) non supporté")
    let n = choix(a)
    if a.i >= a.src.len or a.src[a.i] != ')':
      raise newException(ValueError, "parenthèse non fermée")
    inc a.i
    n
  of '\\':
    if a.i >= a.src.len: raise newException(ValueError, "\\ final")
    let e = a.src[a.i]
    inc a.i
    if e in {'p', 'P', 'i', 'I', 'c', 'C'} or e in Chiffres:
      raise newException(ValueError, "\\" & e & " non supporté")
    a.ajouter RNoeud(kind: rClasse, classe: classeEchappee(e))
  of '*', '+', '?', '{', ')', '|', ']', '}':
    raise newException(ValueError, "caractère inattendu : " & c)
  else:
    if ord(c) >= 128: raise newException(ValueError, "caractère non ASCII non supporté")
    a.ajouter RNoeud(kind: rClasse, classe: {c})

proc suite(a: var Analyse): int {.raises: [ValueError].} =
  var fils: seq[int]
  while a.i < a.src.len and a.src[a.i] notin {'|', ')'}:
    var n = atome(a)
    if a.i < a.src.len and a.src[a.i] in {'*', '+', '?', '{'}:
      var (mn, mx) = (0, -1)
      let q = a.src[a.i]
      inc a.i
      case q
      of '*': discard
      of '+': mn = 1
      of '?': mx = 1
      else:
        mn = lireNombre(a); mx = mn
        if a.i < a.src.len and a.src[a.i] == ',':
          inc a.i
          mx = (if a.i < a.src.len and a.src[a.i] == '}': -1 else: lireNombre(a))
        if a.i >= a.src.len or a.src[a.i] != '}':
          raise newException(ValueError, "} attendu")
        inc a.i
        if mx >= 0 and mx < mn: raise newException(ValueError, "{n,m} avec m < n")
      if a.i < a.src.len and a.src[a.i] == '?':
        raise newException(ValueError, "quantificateur paresseux non supporté")
      n = a.ajouter RNoeud(kind: rRepete, fils: @[n], min: mn, max: mx)
    fils.add n
  a.ajouter RNoeud(kind: rSuite, fils: fils)

proc choix(a: var Analyse): int =
  var alternatives = @[suite(a)]
  while a.i < a.src.len and a.src[a.i] == '|':
    inc a.i
    alternatives.add suite(a)
  if alternatives.len == 1: alternatives[0]
  else: a.ajouter RNoeud(kind: rChoix, fils: alternatives)

proc compilerRegex*(src: string): Regex {.raises: [ValueError].} =
  ## Analyse ; lève ValueError (donc une règle « non traduite ») si
  ## l'expression sort du sous-ensemble.
  var a = Analyse(src: src)
  a.re.racine = choix(a)
  if a.i != src.len: raise newException(ValueError, "fin d'expression inattendue")
  a.re

# --- exécution ----------------------------------------------------------------
# Retour arrière classique, en continuation : `suiteK` dit quoi faire après.

type Cont = proc (pos: int): bool {.closure, raises: [].}

proc essayer(re: Regex, n: int, s: string, pos: int, k: Cont): bool {.raises: [].} =
  if n < 0 or n >= re.noeuds.len: return false
  let nd = re.noeuds[n]
  case nd.kind
  of rClasse:
    pos < s.len and s[pos] in nd.classe and k(pos + 1)
  of rDebut:
    pos == 0 and k(pos)
  of rFin:
    (pos == s.len or (pos == s.len - 1 and s[pos] == '\n')) and k(pos)
  of rSuite:
    proc depuis(i: int, p: int): bool {.raises: [].} =
      if i == nd.fils.len: k(p)
      else: essayer(re, nd.fils[i], s, p, proc (q: int): bool {.raises: [].} = depuis(i + 1, q))
    depuis(0, pos)
  of rChoix:
    for f in nd.fils:
      if essayer(re, f, s, pos, k): return true
    false
  of rRepete:
    let f = if nd.fils.len > 0: nd.fils[0] else: -1
    proc boucle(compte: int, p: int): bool {.raises: [].} =
      # glouton : d'abord une répétition de plus, sinon on s'arrête là
      if nd.max < 0 or compte < nd.max:
        if essayer(re, f, s, p, proc (q: int): bool {.raises: [].} = q != p and boucle(compte + 1, q)):
          return true
      compte >= nd.min and k(p)
    boucle(0, pos)

proc correspond*(re: Regex, s: string): bool {.raises: [].} =
  ## Sémantique de matches() : vrai si l'expression trouve une
  ## correspondance n'importe où dans s (les ancres ^ $ restreignent).
  for debut in 0 .. s.len:
    if essayer(re, re.racine, s, debut, proc (p: int): bool {.raises: [].} = true):
      return true
  false

proc finDeCorrespondance*(re: Regex, s: string, debut: int): int {.raises: [].} =
  ## Fin de la première correspondance (gloutonne) qui commence en `debut`,
  ## ou -1. Sert à tokenize() et replace().
  var fin = -1
  if essayer(re, re.racine, s, debut, proc (p: int): bool {.raises: [].} = (fin = p; true)):
    fin
  else:
    -1

proc decouperRegex*(re: Regex, s: string): seq[string] {.raises: [].} =
  ## tokenize(s, motif)
  if s.len == 0: return
  var debut = 0
  var i = 0
  while i <= s.len:
    let f = finDeCorrespondance(re, s, i)
    if f > i:
      result.add s[debut ..< i]
      debut = f
      i = f
    else:
      inc i
  result.add s[debut .. ^1]

proc remplacerRegex*(re: Regex, s, par: string): string {.raises: [].} =
  ## replace(s, motif, remplacement) ; remplacement littéral (sans $1).
  var i = 0
  while i < s.len:
    let f = finDeCorrespondance(re, s, i)
    if f > i:
      result.add par
      i = f
    else:
      result.add s[i]
      inc i
