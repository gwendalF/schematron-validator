## libschval : tous les jeux de règles compilés UNE fois en bibliothèque
## partagée, derrière une API C minimale. Le code qui l'utilise (client Nim,
## Go via cgo, C…) ne recompile jamais les 14 Mo de code généré.
##
##   nim c --app:lib -d:release -d:useMalloc -o:libschval.so bibliotheque/schval.nim
##
## Seules des données C traversent la frontière (chaînes terminées par \0,
## allouées par malloc) : chaque côté garde son propre runtime Nim.
import std/json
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
  ## Valide `longueur` octets de `xml` avec le jeu nommé. Renvoie du JSON :
  ## {"errors":[{"id","flag","location","message"}…]} ou {"error":"…"}.
  var sortie = %*{}
  var k = -1
  for i, j in jeux:
    if j.nom == $jeu: k = i
  if k < 0 or xml == nil or longueur < 0:
    sortie["error"] = %("jeu inconnu ou entrée invalide : " & $jeu)
  else:
    var texte = newString(longueur)
    if longueur > 0: copyMem(addr texte[0], xml, longueur)
    var noms = jeux[k].interner()
    let c = chargerDoc(texte, noms)
    if not c.ok:
      sortie["error"] = %("XML invalide : " & c.erreur)
    else:
      var es = newJArray()
      for e in jeux[k].valider(c.doc, noms):
        es.add %*{"id": e.id, "flag": e.flag, "location": e.chemin, "message": e.message}
      sortie["errors"] = es
  versC($sortie)

proc schval_liberer(p: cstring) {.exportc, dynlib, cdecl, raises: [].} =
  c_free(p)
