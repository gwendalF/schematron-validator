## genere/ est-il à jour ? Recalcule le code de chaque jeu (en exécutant les
## macros, comme outils/generer.nim) et le compare aux fichiers sur disque.
## nim c -r tests/test_genere.nim      (si échec : nim genere)
import std/[unittest, os]
import ../outils/generer

func sansBlancs(s: string): string =
  ## `repr` ne coupe pas les longues lignes au même endroit selon le module
  ## qui l'appelle : on compare le code sans la mise en page.
  for c in s:
    if c notin {' ', '\n', '\r', '\t'}: result.add c

suite "genere/ à jour":
  test "chaque fichier correspond au générateur actuel":
    let dossier = currentSourcePath().parentDir.parentDir / "genere"
    for (fichier, src) in sources:
      let chemin = dossier / fichier & ".nim"
      check fileExists(chemin)
      if fileExists(chemin):
        let surDisque = readFile(chemin)
        if sansBlancs(surDisque) != sansBlancs(src):
          echo "      périmé : ", fichier, ".nim (lancer : nim genere)"
          writeFile(getTempDir() / "attendu_" & fichier & ".nim", src)
        check sansBlancs(surDisque) == sansBlancs(src)
