## Client Nim de libschval : se compile en une seconde, quel que soit le
## nombre de jeux de règles.
import std/[json, strutils]

const Lib = "libschval.so"
proc schval_jeux(): cstring {.importc, dynlib: Lib, cdecl.}
proc schval_valider(jeu, xml: cstring, longueur: cint): cstring {.importc, dynlib: Lib, cdecl.}
proc schval_liberer(p: cstring) {.importc, dynlib: Lib, cdecl.}

type ErreurLib* = object
  id*, flag*, location*, message*: string

proc jeux*(): seq[string] =
  let p = schval_jeux()
  for x in ($p).split(','): result.add x
  schval_liberer(p)

proc valider*(jeu, xml: string): (bool, seq[ErreurLib], string) =
  ## (ok, erreurs de validation, message si le document n'a pas pu être lu)
  let p = schval_valider(jeu.cstring, xml.cstring, xml.len.cint)
  let s = $p
  schval_liberer(p)
  try:
    let j = parseJson(s)
    if j.hasKey("error"): return (false, @[], j["error"].getStr)
    var es: seq[ErreurLib]
    for e in j["errors"]: es.add e.to(ErreurLib)
    (true, es, "")
  except CatchableError as e:
    (false, @[], e.msg)

when isMainModule:
  import std/os
  if paramCount() < 2:
    echo "usage : client <jeu> <facture.xml>   (jeux : ", jeux(), ")"
    quit 2
  let (ok, es, msg) = valider(paramStr(1), readFile(paramStr(2)))
  if not ok: (echo msg; quit 1)
  for e in es: echo e.flag, "  ", e.id, "  ", e.location
  echo es.len, " erreur(s)"
