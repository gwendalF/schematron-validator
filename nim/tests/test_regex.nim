## nim c -r tests/test_regex.nim
import std/unittest
import ../src/regex

const devise = compilerRegex("^[A-Z]{3}$")     # analysé à la compilation

suite "regex":
  test "matches() de base":
    check devise.correspond("EUR")
    check not devise.correspond("eur")
    check not devise.correspond("EURO")
    check compilerRegex("[0-9]+").correspond("ab12")          # recherche, pas ancrée
    check compilerRegex("^(AB|CD)?-\\d{2,3}$").correspond("-123")
    check compilerRegex("^(AB|CD)?-\\d{2,3}$").correspond("CD-12")
    check not compilerRegex("^(AB|CD)?-\\d{2,3}$").correspond("CD-1234")
    check compilerRegex("^[^@]+@[^@]+$").correspond("a@b")
    check compilerRegex("^a*$").correspond("")
    check compilerRegex("^(a*)*$").correspond("aaaa")         # pas de boucle infinie

  test "hors sous-ensemble : refus explicite":
    for src in ["\\p{L}", "(?i)a", "a{3,1}", "[a", "(a", "a**", "\\1"]:
      expect ValueError:
        discard compilerRegex(src)
