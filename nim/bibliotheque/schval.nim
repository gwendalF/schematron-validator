## libschval : tous les jeux de règles compilés UNE fois en bibliothèque
## partagée, derrière une API C minimale. Le code qui l'utilise (client Nim,
## Go via cgo, C…) ne recompile jamais les 14 Mo de code généré.
##
##   nim c --app:lib -d:release -d:useMalloc -o:libschval.so bibliotheque/schval.nim
##
## Seules des données C traversent la frontière (chaînes terminées par \0,
## allouées par malloc) : chaque côté garde son propre runtime Nim.
import std/[json, strutils]
import ../genere/tous

proc c_malloc(n: csize_t): pointer {.importc: "malloc", header: "<stdlib.h>".}
proc c_free(p: pointer) {.importc: "free", header: "<stdlib.h>".}

let jeux = tousLesJeux()

proc versC(s: string): cstring =
  ## Copie dans un tampon malloc, libéré par schval_liberer.
  let p = cast[ptr UncheckedArray[char]](c_malloc(csize_t(s.len + 1)))
  if p != nil:
    if s.len > 0: copyMem(p, unsafeAddr s[0], s.len)
    p[s.len] = '\0'
  cast[cstring](p)

proc schval_jeux(): cstring {.exportc, dynlib, cdecl, raises: [].} =
  ## Les noms des jeux, séparés par des virgules.
  var r = ""
  for j in jeux:
    if r.len > 0: r.add ','
    r.add j.nom
  versC(r)

proc schval_valider(jeu, xml: cstring, longueur: cint): cstring {.exportc, dynlib, cdecl, raises: [].} =
  ## Valide `longueur` octets de `xml` avec le jeu nommé, ou plusieurs jeux
  ## séparés par des virgules ("en16931Ubl,peppol" : une seule lecture du XML).
  ## Renvoie du JSON : {"errors":[{"set","id","flag","location","message"}…]}
  ## ou {"error":"…"}.
  var sortie = %*{}
  var choisis: seq[Jeu]
  var inconnu = jeu == nil or xml == nil or longueur < 0
  if not inconnu:
    for nom in ($jeu).split(','):
      var trouve = false
      for j in jeux:
        if j.nom == nom: (choisis.add j; trouve = true)
      if not trouve: inconnu = true
  if inconnu or choisis.len == 0:
    sortie["error"] = %("jeu inconnu ou entrée invalide : " & (if jeu == nil: "" else: $jeu))
  else:
    var texte = newString(longueur)
    if longueur > 0: copyMem(addr texte[0], xml, longueur)
    let v = validerJeux(choisis, texte)
    if v.erreurXml.len > 0:
      sortie["error"] = %("XML invalide : " & v.erreurXml)
    else:
      var es = newJArray()
      for k, erreurs in v.erreurs:
        for e in erreurs:
          es.add %*{"set": choisis[k].nom, "id": e.id, "flag": e.flag,
                    "location": e.chemin, "message": e.message}
      sortie["errors"] = es
  versC($sortie)

proc schval_liberer(p: cstring) {.exportc, dynlib, cdecl, raises: [].} =
  c_free(p)
