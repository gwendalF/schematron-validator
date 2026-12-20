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

  Interner* = object
    ids: Table[string, Sym]
    noms: seq[string]
    nbConnus: int           ## les nbConnus premiers viennent du Schematron
    espaces: Table[string, int32]   ## uri -> id d'espace de noms
    espaceDe: seq[int32]            ## Sym -> id de son espace (pour `cbc:*`)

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

proc idEspace(i: var Interner, uri: string): int32 =
  result = i.espaces.getOrDefault(uri, -1)
  if result < 0:
    result = i.espaces.len.int32
    i.espaces[uri] = result

proc intern*(i: var Interner, nom: string): Sym {.raises: [].} =
  ## Renvoie l'id existant, ou en crée un. Ne lève jamais.
  result = i.ids.getOrDefault(nom, SymAucun)
  if result == SymAucun:
    result = Sym(i.noms.len.int32)
    i.ids[nom] = result
    i.noms.add nom
    i.espaceDe.add i.idEspace(uriDe(nom))

proc initInterner*(connus: openArray[string], uris: openArray[string] = []): Interner {.raises: [].} =
  ## Les uris d'abord (ids 0..), puis les noms (Sym 0..) : mêmes ids qu'à la compilation.
  for u in uris: discard result.idEspace(u)
  for nom in connus: discard result.intern(nom)
  result.nbConnus = result.noms.len

proc chercher*(i: Interner, nom: string): Sym {.raises: [].} =
  ## Comme `intern`, sans rien créer : SymAucun si absent.
  i.ids.getOrDefault(nom, SymAucun)

func nom*(i: Interner, s: Sym): string =
  let k = int(int32(s))
  if k >= 0 and k < i.noms.len: i.noms[k] else: "?"

func espace*(i: Interner, s: Sym): int32 =
  ## Id de l'espace de noms de s (-1 si inconnu).
  let k = int(int32(s))
  if k >= 0 and k < i.espaceDe.len: i.espaceDe[k] else: -1

func estConnu*(i: Interner, s: Sym): bool =
  ## Vrai si le nom est cité par le Schematron (id fixé à la compilation).
  let k = int(int32(s))
  k >= 0 and k < i.nbConnus

func len*(i: Interner): int = i.noms.len
func nbConnus*(i: Interner): int = i.nbConnus
