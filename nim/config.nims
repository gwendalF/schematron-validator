# Contournement d'un bug de la VM de Nim (constaté avec 2.4.4) : une exception
# levée puis rattrapée pendant la compilation ne libère pas sa profondeur
# d'appel. Le générateur lève `NonSupporte` pour chaque construction non
# traduite ; après une centaine, la limite par défaut (2000) est dépassée
# alors que la pile réelle ne dépasse jamais une trentaine d'appels.
# Reproduction minimale : tests/bug_vm_profondeur.nim
switch("maxCallDepthVM", "10000000")
