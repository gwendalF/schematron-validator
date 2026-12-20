## nim c -r tests/test_regex.nim
import std/[unittest, random, strutils]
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

  test "machine de Pike = retour arrière, sur des chaînes aléatoires":
    # motifs typiques des Schematron (codes, montants, identifiants)
    let motifs = ["^[A-Z]{3}$", "^[-]?\\d{1,19}(\\.\\d{1,2})?$", "^(AB|CD)?-\\d{2,3}$",
                  "[0-9]+", "^\\s*$", "^[A-Za-z0-9+\\-_/]+$", "^(a*)*b$", "#.+#", "(\\r?\\n)",
                  "^[^@]+@[^@]+\\.[a-z]{2,}$", "^0*[1-9]"]
    var r = initRand(7)
    const alphabet = "aAbBzZ09-_.@#/ \n12345"
    var n = 0
    for m in motifs:
      let re = compilerRegex(m)
      for _ in 1 .. 400:
        var s = ""
        for _ in 0 ..< r.rand(0 .. 12): s.add alphabet[r.rand(alphabet.high)]
        var parRetour = false
        for i in 0 .. s.len:
          if finRetourArriere(re, s, i) >= 0: (parRetour = true; break)
        check re.correspond(s) == parRetour
        if re.correspond(s) != parRetour: echo "      ", m, " sur ", s.escape, " : pike ", re.correspond(s)
        inc n
    check n == motifs.len * 400

  test "tokenize / replace (machine de Pike, plus longue correspondance)":
    check decouperRegex(compilerRegex("\\s+"), "a  b\tc") == @["a", "b", "c"]
    check decouperRegex(compilerRegex(","), "a,,b") == @["a", "", "b"]
    check remplacerRegex(compilerRegex("\\."), "1.234.5", "") == "12345"
    check remplacerRegex(compilerRegex("[ \\n\\r\\t]"), "FR 76\n12", "") == "FR7612"
