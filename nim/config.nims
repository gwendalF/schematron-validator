# Contournement d'un bug de la VM de Nim (constaté avec 2.4.4) : une exception
# levée puis rattrapée pendant la compilation ne libère pas sa profondeur
# d'appel. Le générateur lève `NonSupporte` pour chaque construction non
# traduite ; après une centaine, la limite par défaut (2000) est dépassée
# alors que la pile réelle ne dépasse jamais une trentaine d'appels.
# Reproduction minimale : tests/bug_vm_profondeur.nim
switch("maxCallDepthVM", "10000000")

# document('FACTUR-X_EXTENDED_codedb.xml') : la liste de codes (266 Ko) est
# lue dans la VM à la compilation ; la limite par défaut (10 millions
# d'itérations) ne suffit pas pour la lire.
switch("maxLoopIterationsVM", "1000000000")

# --- Tâches : nim genere | nim tests | nim lib -------------------------------
task genere, "première passe : écrit genere/*.nim (à relancer si un .sch ou src/ change)":
  exec "nim c -r -d:release --hints:off outils/generer.nim"

task tests, "toutes les suites de tests":
  for t in ["test_catalogue", "test_dom", "test_decimal", "test_regex", "test_validation",
            "test_genere", "test_peppol_unit", "test_france", "test_une_lecture"]:
    exec "nim c -r -d:release --hints:off tests/" & t & ".nim"

task lib, "libschval.so : tous les jeux compilés une fois, API C":
  exec "nim c --app:lib -d:release -d:useMalloc --hints:off -o:bibliotheque/libschval.so bibliotheque/schval.nim"
