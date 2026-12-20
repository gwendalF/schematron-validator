## Fusion des chemins : une passe sur l'AST produit par le traducteur.
##
## Le traducteur compose des fonctions de rt.nim qui renvoient chacune une
## `seq[Item]` :
##
##   nonBlanc(d, enfantsNom(d, enfantsNom(d, cs, Sym(41)), Sym(3)))
##
## soit trois allocations pour savoir si un texte existe. Quand le résultat
## n'est consommé que par une question qui ne dépend ni de l'ordre ni des
## doublons (existe-t-il un nœud ? combien ? la valeur s'il n'y en a qu'un ?
## l'un d'eux est-il égal à « VAT » ?), cette passe réécrit la chaîne en
## boucles d'itérateurs imbriquées, sans aucune seq :
##
##   nonBlancPaire(d, unique(cs, f1, unique(iterEnfantsNom(d, f1, Sym(41)), f2,
##                          unique(iterEnfantsNom(d, f2, Sym(3)), f3, paire(f3)))))
##
## `quelque`, `compter` et `unique` sont des templates de rt.nim : le code
## reste une expression, ce qui compte pour le texte écrit par `nim genere`.
##
## Les étapes dont l'ordre ou les doublons comptent (parent, union, prédicat
## de position…) ne sont pas touchées : seules les étapes enfant, attribut,
## //nom depuis la racine et les filtres booléens entrent dans une fusion.

import std/macros

type
  GenreEtape = enum
    fSource      ## une seq[Item] quelconque (point de départ)
    fUn          ## @[x] : un seul Item
    fTous        ## //nom depuis le document
    fEnfants     ## enfants de ce nom
    fAttributs   ## attributs de ce nom
    fFiltre      ## [condition] : garde les nœuds pour lesquels elle est vraie
    fDescendants ## descendant-or-self (//), depuis un seul nœud : pas de doublon
    fUnion       ## A | B (toujours en tête) : les deux branches l'une après l'autre
    fChemin      ## plusieurs étapes enfant de suite : un seul itérateur (iterChemin)
    fTousAttrs   ## //@nom depuis le document : le tableau plat des attributs
  Etape = object
    genre: GenreEtape
    code, d, sym: NimNode
    x, cond: NimNode           ## fFiltre : variable du nœud et condition
    a, b: seq[Etape]           ## fUnion : les deux branches
    syms: seq[NimNode]         ## fChemin : les noms des étapes

  Mode = enum mQuelque, mCompter, mUnique, mChaque

func estAppel(n: NimNode, nom: string, nbArgs: int): bool =
  n.kind in {nnkCall, nnkCommand} and n.len == nbArgs + 1 and
    n[0].kind in {nnkIdent, nnkSym} and n[0].eqIdent(nom)

proc etapes(n: NimNode, r: var seq[Etape]): bool =
  ## Décompose une expression seq[Item] ; vrai si au moins une étape de
  ## chemin a été reconnue (sinon il n'y a rien à fusionner).
  if n.estAppel("enfantsNom", 3) or n.estAppel("attributsNom", 3):
    discard etapes(n[2], r)
    r.add Etape(genre: (if n[0].eqIdent("enfantsNom"): fEnfants else: fAttributs),
                d: n[1], sym: n[3])
    return true
  if n.estAppel("descendantsOuSoi", 2) and n[2].kind == nnkPrefix and n[2][0].eqIdent("@") and
     n[2][1].kind == nnkBracket and n[2][1].len == 1:
    # depuis plusieurs nœuds, l'un pouvant contenir l'autre, il y aurait des
    # doublons (que la version seq élimine) : seulement depuis un nœud
    r.add Etape(genre: fUn, code: n[2][1][0])
    r.add Etape(genre: fDescendants, d: n[1])
    return true
  if n.estAppel("tousNommes", 2):
    r.add Etape(genre: fTous, d: n[1], sym: n[2])
    return true
  if n.estAppel("union", 2):
    var u = Etape(genre: fUnion)
    discard etapes(n[1], u.a)
    discard etapes(n[2], u.b)
    r.add u
    return true
  if n.estAppel("filtreSeq", 4) and n[3].eqIdent("Item"):
    discard etapes(n[1], r)
    r.add Etape(genre: fFiltre, x: n[2], cond: n[4])
    return true
  if n.kind == nnkPrefix and n[0].eqIdent("@") and n[1].kind == nnkBracket and n[1].len == 1:
    r.add Etape(genre: fUn, code: n[1][0])
    return false
  r.add Etape(genre: fSource, code: n)
  false

func disjointes(a, b: seq[Etape]): bool =
  ## Les deux branches d'une union ne peuvent pas rendre le même nœud : leurs
  ## dernières étapes cherchent des noms différents.
  if a.len == 0 or b.len == 0: return false
  let (x, y) = (a[^1], b[^1])
  const nommees = {fEnfants, fAttributs, fTous}
  if x.genre notin nommees or y.genre notin nommees: return false
  if (x.genre == fAttributs) != (y.genre == fAttributs): return true
  x.sym.kind == nnkCall and y.sym.kind == nnkCall and x.sym.repr != y.sym.repr

proc construire(es: seq[Etape], k: int, prec: NimNode, mode: Mode,
                feuille: proc (x: NimNode): NimNode): NimNode =
  if k == es.len: return feuille(prec)
  let e = es[k]
  if e.genre == fUn and k + 1 < es.len and
     es[k + 1].genre in {fEnfants, fAttributs, fChemin, fDescendants}:
    # un seul nœud de départ : pas de boucle, il sert directement d'argument
    return construire(es, k + 1, e.code, mode, feuille)
  if e.genre == fUnion:
    # la suite du chemin est recopiée dans chaque branche
    let suite = es[k + 1 .. ^1]
    let (x, y) = (construire(e.a & suite, 0, nil, mode, feuille),
                  construire(e.b & suite, 0, nil, mode, feuille))
    return (case mode
            of mQuelque: newCall(ident"ou", x, y)
            of mChaque: newCall(ident"et", x, y)
            of mCompter: infix(x, "+", y)
            of mUnique: newCall(ident"reunir", x, y))
  let x = (if e.genre == fFiltre: e.x else: genSym(nskForVar, "f"))
  let source =
    case e.genre
    of fSource: e.code
    of fUn: newCall(ident"unSeul", e.code)
    of fTous: newCall(ident"iterTousNommes", e.d, e.sym)
    of fEnfants: newCall(ident"iterEnfantsNom", e.d, prec, e.sym)
    of fAttributs: newCall(ident"iterAttributsNom", e.d, prec, e.sym)
    of fFiltre: newCall(ident"unSeul", prec)
    of fDescendants: newCall(ident"iterDescendantsOuSoi", e.d, prec)
    of fChemin: newCall(ident"iterChemin", e.d, prec, nnkBracket.newTree(e.syms))
    of fTousAttrs: newCall(ident"iterTousAttributs", e.d, e.sym)
    of fUnion: nil                       # traité plus haut
  var dedans = construire(es, k + 1, x, mode, feuille)
  if e.genre == fFiltre:
    dedans =
      case mode
      of mQuelque: newCall(ident"et", e.cond, dedans)
      of mChaque: newCall(ident"ou", prefix(newPar(e.cond), "not"), dedans)
      of mCompter: newPar(nnkIfExpr.newTree(nnkElifExpr.newTree(e.cond, dedans),
                                           nnkElseExpr.newTree(newLit(0))))
      of mUnique: newPar(nnkIfExpr.newTree(nnkElifExpr.newTree(e.cond, dedans),
                                          nnkElseExpr.newTree(newCall(ident"pasDePaire"))))
  let modele = (case mode
                of mChaque: "chaque"
                of mQuelque: "quelque"
                of mCompter: "compter"
                of mUnique: "unique")
  newCall(ident(modele), source, x, dedans)

proc regrouper(es: seq[Etape]): seq[Etape] =
  ## Étapes enfant consécutives -> une étape fChemin (un seul itérateur : le
  ## code reste petit, ce qui compte pour gcc sur les gros jeux).
  ## //@nom depuis le document -> le tableau des attributs, sans parcourir
  ## les éléments.
  if es.len >= 3 and es[0].genre == fUn and es[0].code.estAppel("docItem", 0) and
     es[1].genre == fDescendants and es[2].genre == fAttributs:
    return @[Etape(genre: fTousAttrs, d: es[2].d, sym: es[2].sym)] & regrouper(es[3 .. ^1])
  for e in es:
    if e.genre == fUnion:
      var u = e
      u.a = regrouper(e.a)
      u.b = regrouper(e.b)
      result.add u
    elif e.genre == fEnfants and result.len > 0 and result[^1].genre in {fEnfants, fChemin}:
      if result[^1].genre == fEnfants:
        result[^1] = Etape(genre: fChemin, d: result[^1].d, syms: @[result[^1].sym])
      result[^1].syms.add e.sym
    else:
      result.add e

func depart(e: Etape): NimNode =
  ## La racine comme Item ou seq[Item] (pour les procs de rt.nim), si c'en est une.
  case e.genre
  of fUn: e.code
  of fSource: e.code
  else: nil

proc flux(n: NimNode, mode: Mode, feuille: proc (x: NimNode): NimNode): NimNode =
  ## La boucle fusionnée pour la seq n, ou nil si n n'a pas d'étape de chemin.
  var es0: seq[Etape]
  if not etapes(n, es0): return nil
  let es = regrouper(es0)
  # cas le plus fréquent, départ puis seulement des étapes enfant : un appel
  # de proc, sans aucune boucle dans le code généré
  if es.len == 2 and es[0].genre in {fUn, fSource} and es[1].genre in {fEnfants, fChemin}:
    let syms = (if es[1].genre == fChemin: es[1].syms else: @[es[1].sym])
    let (d, dep, tab) = (es[1].d, depart(es[0]), nnkBracket.newTree(syms))
    let x = genSym(nskForVar, "f")
    let f = feuille(x)
    case mode
    of mQuelque:
      if f.eqIdent("true"): return newCall(ident"existeChemin", d, dep, tab)
    of mCompter:
      if f.kind == nnkIntLit and f.intVal == 1: return newCall(ident"compterChemin", d, dep, tab)
    of mUnique:
      if f.estAppel("paire", 1) and f[1] == x: return newCall(ident"paireChemin", d, dep, tab)
    of mChaque: discard
    if mode == mQuelque and f.estAppel("comparerUn", 4) and f[2] == x:
      # un nœud du chemin est-il égal à v ? (v calculé une fois, avant)
      return newCall(ident"comparerChemin", d, dep, tab, f[3], f[4])
  if es[0].genre == fUnion:
    # compter ou chercher LA valeur demande deux branches sans nœud commun ;
    # et une seule union par chemin, pour ne pas multiplier le code
    if mode in {mCompter, mUnique} and not disjointes(es[0].a, es[0].b): return nil
    for b in [es[0].a, es[0].b]:
      if b.len > 0 and b[0].genre == fUnion: return nil
  construire(es, 0, nil, mode, feuille)

func estSingleton(n: NimNode): bool =
  n.kind == nnkPrefix and n[0].eqIdent("@") and n[1].kind == nnkBracket and n[1].len == 1

proc fusionner*(n: NimNode): NimNode =
  ## Réécrit, de bas en haut, chaque consommateur reconnu dont l'argument est
  ## une chaîne d'étapes de chemin.
  if n.kind in {nnkEmpty, nnkIdent, nnkSym, nnkCharLit..nnkNilLit}: return n
  result = n
  for k in 0 ..< result.len: result[k] = fusionner(result[k])
  let r = result
  # f(.) où . est un seul nœud : sans construire @[x]
  if (r.estAppel("premiereChaine", 2) or r.estAppel("nonBlanc", 2) or r.estAppel("decDe", 2)) and
       estSingleton(r[2]):
    let x = r[2][1][0]
    return (if r[0].eqIdent("premiereChaine"): newCall(ident"chaineDe", r[1], x)
            elif r[0].eqIdent("nonBlanc"): newCall(ident"nonBlanc", r[1], x)
            else: newCall(ident"decStrict", newCall(ident"chaineDe", r[1], x)))
  # len(F) > 0 : existe-t-il un nœud ?
  elif r.kind == nnkInfix and r[0].eqIdent(">") and r[1].estAppel("len", 1) and
     r[2].kind == nnkIntLit and r[2].intVal == 0:
    let f = flux(r[1][1], mQuelque, proc (x: NimNode): NimNode = ident"true")
    if not f.isNil: return f
  # count(F)
  elif r.estAppel("compte", 1):
    let f = flux(r[1], mCompter, proc (x: NimNode): NimNode = newLit(1))
    if not f.isNil: return newCall(ident"decimalDe", f)
  # normalize-space(F) != '', string(F), xs:decimal(F), number(F) : une seule valeur
  elif r.estAppel("nonBlanc", 2) or r.estAppel("premiereChaine", 2) or
       r.estAppel("decDe", 2) or r.estAppel("nombreDe", 2):
    let f = flux(r[2], mUnique, proc (x: NimNode): NimNode = newCall(ident"paire", x))
    if not f.isNil: return newCall(ident($r[0] & "Paire"), r[1], f)
  # some / every $x in F satisfies C : C pour chaque nœud du flux
  elif (r.estAppel("quelque", 3) or r.estAppel("chaque", 3)) and r[2].kind in {nnkIdent, nnkSym}:
    let (x, cond) = (r[2], r[3])
    let tous = r[0].eqIdent("chaque")
    let f = flux(r[1], (if tous: mChaque else: mQuelque), proc (y: NimNode): NimNode =
      newCall(ident(if tous: "chaque" else: "quelque"), newCall(ident"unSeul", y), x, cond))
    if not f.isNil: return f
  # (f(x) pour x dans F) = valeur : une valeur suffit
  elif r.estAppel("comparer", 3) and r[1].estAppel("pourChaque", 4):
    let (p, v, op) = (r[1], genSym(nskLet, "v"), r[3])
    let f = flux(p[1], mQuelque, proc (y: NimNode): NimNode =
      newCall(ident"quelque", newCall(ident"unSeul", y), p[2],
              newCall(ident"comparer", p[4], v, op)))
    if not f.isNil:
      return newPar(nnkStmtListExpr.newTree(newLetStmt(v, r[2]), f))
  # F = valeur, F != valeur… (comparaison nœud par nœud)
  elif r.estAppel("comparer", 4):
    let v = genSym(nskLet, "v")
    let (d, op) = (r[1], r[4])
    let f = flux(r[2], mQuelque, proc (x: NimNode): NimNode =
      newCall(ident"comparerUn", d, x, v, op))
    if not f.isNil:
      return newPar(nnkStmtListExpr.newTree(newLetStmt(v, r[3]), f))
