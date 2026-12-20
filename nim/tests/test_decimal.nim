## nim c -r tests/test_decimal.nim
import std/unittest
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
