## Décimal exact (xs:decimal) : valeur = m / 10^e, avec m sur 64 bits.
##
## Suffisant pour des montants de facture (18 chiffres significatifs). Aucune
## opération ne lève : un débordement, une division par zéro ou une chaîne
## invalide donnent un décimal « absent » (`ok == false`), et toute
## comparaison avec un absent est fausse, comme une comparaison XPath avec la
## séquence vide.

import std/strutils

type
  Dec* = object
    m*: int64
    e*: int8        ## nombre de chiffres après la virgule (0..18)
    ok*: bool

const
  EchelleMax = 18
  Absent* = Dec(ok: false)

func decimalDe*(m: int64, e = 0): Dec = Dec(m: m, e: int8(e), ok: true)

func puissance10(n: int): int64 =
  ## 10^n pour 0 <= n <= 18 (le plus grand qui tient sur 64 bits) ;
  ## les appelants garantissent l'intervalle, on borne quand même.
  result = 1
  for _ in 1 .. clamp(n, 0, EchelleMax): result *= 10

# --- arithmétique entière sans débordement ------------------------------

func mulSure(a, b: int64, r: var int64): bool =
  ## r = a*b ; false si débordement. Sans exception ni builtin C : marche
  ## aussi dans la VM de compilation.
  if a == 0 or b == 0: r = 0; return true
  if a == low(int64) or b == low(int64): return false
  let (aa, ab) = (abs(a), abs(b))
  if aa > high(int64) div ab: return false
  r = a * b
  true

func addSure(a, b: int64, r: var int64): bool =
  if (b > 0 and a > high(int64) - b) or (b < 0 and a < low(int64) - b): return false
  r = a + b
  true

func reduire(d: Dec): Dec =
  ## Supprime les zéros inutiles : 1.500 -> 1.5
  result = d
  while result.ok and result.e > 0 and result.m mod 10 == 0:
    result.m = result.m div 10
    dec result.e

func aligner(d: Dec, e: int, r: var int64): bool =
  ## Mantisse de d à l'échelle e (e >= d.e).
  mulSure(d.m, puissance10(e - d.e), r)

# --- lecture et écriture --------------------------------------------------

func parseDec*(s: string): Dec =
  ## Forme lexicale xs:decimal : [+-]chiffres[.chiffres], blancs tolérés.
  let t = s.strip
  if t.len == 0: return Absent
  var i = 0
  var negatif = false
  if t[0] in {'+', '-'}:
    negatif = t[0] == '-'
    inc i
  var m: int64 = 0
  var e = 0
  var chiffres = 0
  var apresVirgule = false
  while i < t.len:
    let c = t[i]
    if c == '.' and not apresVirgule:
      apresVirgule = true
    elif c in '0'..'9':
      inc chiffres
      if apresVirgule:
        if e >= EchelleMax:
          inc i; continue          # au-delà de 18 décimales : tronqué
        inc e
      var r: int64
      if not mulSure(m, 10, r) or not addSure(r, int64(ord(c) - ord('0')), m):
        return Absent
    else:
      return Absent
    inc i
  if chiffres == 0: return Absent
  reduire(decimalDe(if negatif: -m else: m, e))

func `$`*(d: Dec): string =
  if not d.ok: return "()"
  let r = reduire(d)
  var s = $abs(r.m)
  if r.e > 0:
    while s.len <= r.e: s = "0" & s
    s = s[0 ..< s.len - r.e] & "." & s[s.len - r.e .. ^1]
  if r.m < 0: "-" & s else: s

# --- opérations -------------------------------------------------------------

func `+`*(a, b: Dec): Dec =
  if not (a.ok and b.ok): return Absent
  let e = max(a.e, b.e)
  var x, y, r: int64
  if aligner(a, e, x) and aligner(b, e, y) and addSure(x, y, r): reduire(decimalDe(r, e))
  else: Absent

func `-`*(a: Dec): Dec =
  if not a.ok or a.m == low(int64): Absent else: decimalDe(-a.m, a.e)

func `-`*(a, b: Dec): Dec = a + (-b)

func `*`*(a, b: Dec): Dec =
  if not (a.ok and b.ok): return Absent
  var r: int64
  var x = a
  var y = b
  # si l'échelle déborde, on retire d'abord des décimales nulles
  x = reduire(x); y = reduire(y)
  if x.e + y.e > EchelleMax: return Absent
  if mulSure(x.m, y.m, r): reduire(decimalDe(r, x.e + y.e)) else: Absent

func `/`*(a, b: Dec): Dec =
  ## Division (opérateur XPath `div`) : au plus 18 décimales, tronquée.
  if not (a.ok and b.ok) or b.m == 0: return Absent
  # a/b = (a.m * 10^k / b.m) / 10^(a.e - b.e + k) ; on prend le plus grand k possible
  # k <= 18 : 10^k doit tenir sur 64 bits
  for k in countdown(min(EchelleMax, EchelleMax + b.e - a.e), 0):
    let e = a.e - b.e + k
    if e < 0 or e > EchelleMax: continue
    var num: int64
    if mulSure(a.m, puissance10(k), num):
      return reduire(decimalDe(num div b.m, e))
  # a.e < b.e et grand écart : on décale le diviseur
  Absent

func arrondi*(a: Dec): Dec =
  ## round() XPath : demi vers +infini (2.5 -> 3, -2.5 -> -2).
  if not a.ok or a.e == 0: return a
  let p = puissance10(a.e)
  var f = a.m div p
  var r = a.m mod p
  if r < 0: (f -= 1; r += p)           # division euclidienne
  if 2 * r >= p: inc f
  decimalDe(f)

func cmpDec*(a, b: Dec): int =
  ## -1, 0, 1 ; n'appeler que si a.ok et b.ok.
  let e = max(a.e, b.e)
  var x, y: int64
  if aligner(a, e, x) and aligner(b, e, y):
    return cmp(x, y)
  # alignement impossible : on compare les parties entières, puis le reste
  let (pa, pb) = (puissance10(a.e), puissance10(b.e))
  let (ia, ib) = (a.m div pa, b.m div pb)
  if ia != ib: return cmp(ia, ib)
  var fa, fb: int64
  discard mulSure(a.m mod pa, puissance10(e - a.e), fa)
  discard mulSure(b.m mod pb, puissance10(e - b.e), fb)
  cmp(fa, fb)

func `==`*(a, b: Dec): bool = a.ok and b.ok and cmpDec(a, b) == 0
func `<`*(a, b: Dec): bool = a.ok and b.ok and cmpDec(a, b) < 0
func `<=`*(a, b: Dec): bool = a.ok and b.ok and cmpDec(a, b) <= 0

func estNul*(a: Dec): bool = a.ok and a.m == 0

func absolu*(a: Dec): Dec =
  if not a.ok: Absent elif a.m < 0: -a else: a

func tronque*(a: Dec): Dec =
  ## Partie entière, vers zéro.
  if not a.ok or a.e == 0: a else: decimalDe(a.m div puissance10(a.e))

func divEntiere*(a, b: Dec): Dec = tronque(a / b)       ## idiv

func modulo*(a, b: Dec): Dec =
  ## mod XPath : a - b * (a idiv b), du signe de a.
  if not (a.ok and b.ok) or b.m == 0: return Absent
  a - b * divEntiere(a, b)

func estEntier*(a: Dec): bool = a.ok and reduire(a).e == 0

func reduireEntier*(a: Dec): int64 =
  ## La valeur entière d'un décimal entier (appeler après estEntier).
  reduire(a).m
