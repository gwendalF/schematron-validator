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

  InstrKind* = enum
    iClasse, iDebut, iFin, iSaut, iChoix, iFini

  Instr* = object
    ## Une instruction de la machine de Pike (voir `correspond`).
    kind*: InstrKind
    classe*: Ensemble
    x*, y*: int                ## cibles de iSaut (x) et iChoix (x, y)

  Regex* = object
    noeuds*: seq[RNoeud]
    racine*: int
    prog*: seq[Instr]          ## le même motif, compilé pour `correspond`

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

proc emettre(re: Regex, n: int, p: var seq[Instr]) {.raises: [ValueError].} =
  ## Arbre -> instructions (construction de Thompson). Les répétitions
  ## comptées {n,m} sont déroulées.
  let nd = re.noeuds[n]
  case nd.kind
  of rClasse: p.add Instr(kind: iClasse, classe: nd.classe)
  of rDebut: p.add Instr(kind: iDebut)
  of rFin: p.add Instr(kind: iFin)
  of rSuite:
    for f in nd.fils: emettre(re, f, p)
  of rChoix:
    # choix L1, L2 ; L1: a ; saut fin ; L2: b ; saut fin …
    var sauts: seq[int]
    for k, f in nd.fils:
      if k < nd.fils.high:
        let c = p.len
        p.add Instr(kind: iChoix, x: c + 1)
        emettre(re, f, p)
        sauts.add p.len
        p.add Instr(kind: iSaut)
        p[c].y = p.len
      else:
        emettre(re, f, p)
    for s in sauts: p[s].x = p.len
  of rRepete:
    if p.len > 20000: raise newException(ValueError, "expression trop longue")
    let f = nd.fils[0]
    for _ in 1 .. nd.min: emettre(re, f, p)
    if nd.max < 0:
      # boucle : L: choix corps, fin ; corps ; saut L
      let l = p.len
      p.add Instr(kind: iChoix, x: l + 1)
      emettre(re, f, p)
      p.add Instr(kind: iSaut, x: l)
      p[l].y = p.len
    else:
      var choix: seq[int]
      for _ in nd.min + 1 .. nd.max:
        choix.add p.len
        p.add Instr(kind: iChoix, x: p.len + 1)
        emettre(re, f, p)
      for c in choix: p[c].y = p.len

proc compilerRegex*(src: string): Regex {.raises: [ValueError].} =
  ## Analyse ; lève ValueError (donc une règle « non traduite ») si
  ## l'expression sort du sous-ensemble.
  var a = Analyse(src: src)
  a.re.racine = choix(a)
  if a.i != src.len: raise newException(ValueError, "fin d'expression inattendue")
  emettre(a.re, a.re.racine, a.re.prog)
  a.re.prog.add Instr(kind: iFini)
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
    pos == s.len and k(pos)          # XPath : $ = fin de chaîne (pas de mode multiligne)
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

var
  # tampons réutilisés d'un appel à l'autre (pas d'allocation par appel) ;
  # les marques ne font que croître, donc une ancienne marque n'est jamais
  # confondue avec une nouvelle
  tamponVu {.threadvar.}: seq[int]
  tamponA {.threadvar.}, tamponB {.threadvar.}: seq[int]
  marqueGlobale {.threadvar.}: int

proc ajouterFil(re: Regex, liste: var seq[int], vu: var seq[int], marque: int,
                pc: int, pos, longueur: int) {.raises: [].} =
  ## Ajoute le fil `pc` (et ce qu'il atteint sans consommer de caractère).
  if pc < 0 or pc >= re.prog.len or vu[pc] == marque: return
  vu[pc] = marque
  let ins = re.prog[pc]
  case ins.kind
  of iSaut: ajouterFil(re, liste, vu, marque, ins.x, pos, longueur)
  of iChoix:
    ajouterFil(re, liste, vu, marque, ins.x, pos, longueur)
    ajouterFil(re, liste, vu, marque, ins.y, pos, longueur)
  of iDebut:
    if pos == 0: ajouterFil(re, liste, vu, marque, pc + 1, pos, longueur)
  of iFin:
    if pos == longueur: ajouterFil(re, liste, vu, marque, pc + 1, pos, longueur)
  of iClasse, iFini: liste.add pc

proc correspond*(re: Regex, s: string): bool {.raises: [].} =
  ## Sémantique de matches() : vrai si l'expression trouve une
  ## correspondance n'importe où dans s. Machine de Pike : tous les chemins
  ## avancent ensemble, en temps linéaire, sans retour arrière ni closure.
  if re.prog.len == 0: return false
  template vu: untyped = tamponVu
  template courants: untyped = tamponA
  template suivants: untyped = tamponB
  if vu.len < re.prog.len: vu.setLen re.prog.len
  courants.setLen 0
  template marque: untyped = marqueGlobale
  for pos in 0 .. s.len:
    inc marque
    # une correspondance peut commencer à chaque position : on ajoute le début
    ajouterFil(re, courants, vu, marque, 0, pos, s.len)
    # dédoublonnage : les fils déjà présents gardent leur marque
    suivants.setLen 0
    inc marque
    for pc in courants:
      let ins = re.prog[pc]
      case ins.kind
      of iFini: return true
      of iClasse:
        if pos < s.len and s[pos] in ins.classe:
          ajouterFil(re, suivants, vu, marque, pc + 1, pos + 1, s.len)
      else: discard
    swap(courants, suivants)
  for pc in courants:
    if re.prog[pc].kind == iFini: return true
  false

proc finRetourArriere*(re: Regex, s: string, debut: int): int {.raises: [].} =
  ## Ancienne mise en correspondance (retour arrière, closures), gardée comme
  ## oracle pour les tests : fin de la première correspondance en `debut`, ou -1.
  var fin = -1
  if essayer(re, re.racine, s, debut, proc (p: int): bool {.raises: [].} = (fin = p; true)):
    fin
  else:
    -1

proc finDeCorrespondance*(re: Regex, s: string, debut: int): int {.raises: [].} =
  ## Fin de la plus longue correspondance qui commence en `debut`, ou -1
  ## (machine de Pike, sans closure). Sert à tokenize() et replace().
  if re.prog.len == 0: return -1
  template vu: untyped = tamponVu
  template courants: untyped = tamponA
  template suivants: untyped = tamponB
  if vu.len < re.prog.len: vu.setLen re.prog.len
  courants.setLen 0
  template marque: untyped = marqueGlobale
  inc marque
  result = -1
  ajouterFil(re, courants, vu, marque, 0, debut, s.len)
  var pos = debut
  while courants.len > 0:
    suivants.setLen 0
    inc marque
    for pc in courants:
      let ins = re.prog[pc]
      case ins.kind
      of iFini: result = pos                       # on garde la plus longue
      of iClasse:
        if pos < s.len and s[pos] in ins.classe:
          ajouterFil(re, suivants, vu, marque, pc + 1, pos + 1, s.len)
      else: discard
    swap(courants, suivants)
    inc pos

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
