## nim c -r tests/test_decimal.nim
import std/[unittest, random]
import ../src/decimal

suite "décimal exact":
  test "lecture et écriture":
    check $parseDec("1350.50") == "1350.5"
    check $parseDec(" -0.010 ") == "-0.01"
    check $parseDec("+7") == "7"
    for s in ["", ".", "1.2.3", "abc", "1e3", "99999999999999999999"]:
      check not parseDec(s).ok

  test "opérations exactes":
    check parseDec("0.1") + parseDec("0.2") == parseDec("0.3")   # pas comme un float
    check $(parseDec("3") * parseDec("333.50")) == "1000.5"
    check $(parseDec("7") * parseDec("500") / parseDec("10")) == "350"
    check $(parseDec("1") / parseDec("3")) == "0.333333333333333333"

  test "arrondi XPath : demi vers +infini":
    check $arrondi(parseDec("2.5")) == "3"
    check $arrondi(parseDec("-2.5")) == "-2"
    check $arrondi(parseDec("100055.5")) == "100056"
    check $arrondi(parseDec("-0.4")) == "0"

  test "absent : jamais d'exception, comparaisons fausses":
    let a = parseDec("x")
    check not (a == a)
    check not (a < decimalDe(1))
    check not (a + decimalDe(1)).ok
    check not (decimalDe(1) / decimalDe(0)).ok
    check not (decimalDe(high(int64)) + decimalDe(1)).ok
    check not (decimalDe(high(int64)) * decimalDe(2)).ok

  test "fuzz : aucune opération ne lève ni ne plante":
    # valeurs extrêmes (échelles 0 et 18, bornes de int64) mélangées au hasard
    var r = initRand(2026)
    var vals = @[Absent, decimalDe(0), decimalDe(1), decimalDe(-1),
                 decimalDe(high(int64)), decimalDe(low(int64) + 1),
                 decimalDe(high(int64), 18), decimalDe(-high(int64), 18),
                 decimalDe(1, 18), decimalDe(7, 9), parseDec("0.000000000000000001")]
    for _ in 1 .. 200:
      vals.add decimalDe(r.rand(int64.high) - r.rand(int64.high), r.rand(0 .. 18))
    var n = 0
    for a in vals:
      for b in vals:
        discard a + b; discard a - b; discard a * b; discard a / b
        discard modulo(a, b); discard divEntiere(a, b); discard arrondi(a)
        discard absolu(a); discard tronque(a); discard $a
        if a.ok and b.ok: discard cmpDec(a, b)
        inc n
    check n > 40000
