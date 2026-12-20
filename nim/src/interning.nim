## Interning : chaque nom qualifié reçoit un petit entier (`Sym`).
##
## Comparer deux noms revient alors à comparer deux int32. Les noms sont
## stockés en notation de Clark, `{uri}local`, pour que le préfixe choisi par
## le document (`cbc:`, `ns2:`, aucun…) n'ait aucune importance.
##
## Les noms cités par un Schematron sont connus dès la compilation : la macro
## leur donne les ids 0..N-1 (voir `generateur.nim`), et l'interner d'un
## document est pré-rempli dans le même ordre. Les noms inconnus du
## Schematron reçoivent N, N+1… au fil de la lecture.

import std/[hashes, tables]

type
  Sym* = distinct int32     ## `distinct` : impossible de le confondre avec un int

  Table0 = object
    ## Une table de noms : nom -> Sym, et les inverses.
    ids: Table[string, Sym]
    noms: seq[string]
    espaces: Table[string, int32]   ## uri -> id d'espace de noms
    espaceDe: seq[int32]            ## Sym (relatif) -> id de son espace (pour `cbc:*`)

  BaseNoms* = ref object
    ## Les noms connus d'un jeu (cités par le Schematron), construits UNE fois
    ## et partagés par tous les documents : ids 0..N-1.
    t: Table0

  Interner* = object
    ## Base partagée + noms propres au document (ids N, N+1…), créés à la
    ## lecture. Créer un Interner ne coûte rien : la base n'est pas copiée.
    base: BaseNoms
    propres: Table0

const SymAucun* = Sym(-1)

proc `==`*(a, b: Sym): bool {.borrow.}   ## on « emprunte » le == de int32
proc hash*(s: Sym): Hash {.borrow.}
proc `$`*(s: Sym): string = "Sym(" & $int32(s) & ")"

func clark*(uri, local: string): string =
  if uri.len == 0: local else: "{" & uri & "}" & local

func uriDe*(nomClark: string): string =
  ## "{u}local" -> "u" ; "local" -> ""
  if nomClark.len > 0 and nomClark[0] == '{':
    for k in 1 ..< nomClark.len:
      if nomClark[k] == '}': return nomClark[1 ..< k]
  ""

func nbBase(i: Interner): int = (if i.base.isNil: 0 else: i.base.t.noms.len)

proc idEspace(t: var Table0, uri: string, decalage: int32): int32 =
  result = t.espaces.getOrDefault(uri, -1)
  if result < 0:
    result = decalage + t.espaces.len.int32
    t.espaces[uri] = result

proc ajouter(t: var Table0, nom: string, decalageSym: int, idEsp: int32): Sym =
  result = Sym((decalageSym + t.noms.len).int32)
  t.ids[nom] = result
  t.noms.add nom
  t.espaceDe.add idEsp

proc chercher*(i: Interner, nom: string): Sym {.raises: [].} =
  ## L'id de `nom` s'il existe, sinon SymAucun. Ne crée rien.
  if not i.base.isNil:
    result = i.base.t.ids.getOrDefault(nom, SymAucun)
    if result != SymAucun: return
  result = i.propres.ids.getOrDefault(nom, SymAucun)

proc intern*(i: var Interner, nom: string): Sym {.raises: [].} =
  ## Renvoie l'id existant, ou en crée un (propre au document). Ne lève jamais.
  result = i.chercher(nom)
  if result == SymAucun:
    let uri = uriDe(nom)
    var esp = (if i.base.isNil: -1'i32 else: i.base.t.espaces.getOrDefault(uri, -1))
    if esp < 0:
      let dec = (if i.base.isNil: 0'i32 else: i.base.t.espaces.len.int32)
      esp = i.propres.idEspace(uri, dec)
    result = i.propres.ajouter(nom, i.nbBase, esp)

proc nouvelleBase*(connus: openArray[string], uris: openArray[string] = []): BaseNoms {.raises: [].} =
  ## Les uris d'abord (ids 0..), puis les noms (Sym 0..) : mêmes ids qu'à la compilation.
  result = BaseNoms()
  for u in uris: discard result.t.idEspace(u, 0)
  for nom in connus:
    if result.t.ids.hasKey(nom): continue
    let esp = result.t.idEspace(uriDe(nom), 0)
    discard result.t.ajouter(nom, 0, esp)

func depuisBase*(b: BaseNoms): Interner = Interner(base: b)

proc initInterner*(connus: openArray[string], uris: openArray[string] = []): Interner {.raises: [].} =
  depuisBase(nouvelleBase(connus, uris))

func nom*(i: Interner, s: Sym): string =
  let k = int(int32(s))
  let nb = i.nbBase
  if k >= 0 and k < nb: i.base.t.noms[k]
  elif k >= nb and k - nb < i.propres.noms.len: i.propres.noms[k - nb]
  else: "?"

func espace*(i: Interner, s: Sym): int32 =
  ## Id de l'espace de noms de s (-1 si inconnu).
  let k = int(int32(s))
  let nb = i.nbBase
  if k >= 0 and k < nb: i.base.t.espaceDe[k]
  elif k >= nb and k - nb < i.propres.espaceDe.len: i.propres.espaceDe[k - nb]
  else: -1

func estConnu*(i: Interner, s: Sym): bool =
  ## Vrai si le nom est cité par le Schematron (id fixé à la compilation).
  let k = int(int32(s))
  k >= 0 and k < i.nbBase

func len*(i: Interner): int = i.nbBase + i.propres.noms.len
func nbConnus*(i: Interner): int = i.nbBase
