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
