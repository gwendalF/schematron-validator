## Reproduction du bug de VM contourné dans config.nims :
## nim c --maxCallDepthVM:2000 -r tests/bug_vm_profondeur.nim  -> échec
## La pile ne dépasse pas 21 appels, mais 300 exceptions rattrapées font
## « grimper » le compteur de profondeur de la VM.
import std/macros
type E = object of CatchableError
proc profond(n: int) =
  if n == 0: raise newException(E, "x")
  profond(n - 1)
macro essai(): untyped =
  for k in 1..300:
    try: profond(20)
    except E: discard
  newEmptyNode()
essai()
echo "ok"
