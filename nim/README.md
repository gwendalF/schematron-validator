# Version Nim — générateur en macros

Troisième générateur du dépôt, après Rust (`build.rs`) et Go (`sch2go`), avec la
même idée : traduire chaque règle Schematron **une fois, à la compilation**. La
différence : ici, le générateur est une **macro Nim** qui produit directement
de l'AST, sans fichier intermédiaire ni code sous forme de chaîne.

Testé avec Nim 2.4.4. On avance par étapes, chacune utilisable seule.

## Étape 1 — catalogue des règles

`catalogueSchematron(peppol, "…/peppol_en16931_ubl.sch")` lit le `.sch`
pendant `nim c` et génère :

- `peppolRegles` : une `const` avec toutes les assertions (id, flag, contexte,
  XPath, message), construite avec `newLit` ;
- `peppolChercher(id)` : un `case` sur l'id construit nœud par nœud
  (`nnkCaseStmt`, `nnkOfBranch`), que Nim compile en recherche par hachage.

On retrouve les mêmes nombres d'assertions que le générateur Rust :
8 (`test_peppol`), 294 (`peppol_en16931_ubl`), 982 (`en16931_ubl`). La lecture
des trois fichiers dans la VM de Nim prend environ 3 s de compilation.

```sh
cd nim
nim genere                                 # une fois (et si un .sch ou src/ change)
nim tests                                  # toutes les suites
nim c -d:release -o:schcat src/schcat.nim
./schcat                                   # résumé
./schcat test_peppol                       # liste
./schcat peppol_en16931_ubl PEPPOL-EN16931-R001
nim c -r tests/test_catalogue.nim          # depuis nim/
nim c -r tests/test_dom.nim
nim c -r tests/test_decimal.nim
nim c -r tests/test_regex.nim
nim c -d:release -r tests/test_france.nim
nim c -d:voirGenere src/schcat.nim         # affiche l'AST généré
```

### Fichiers

| Fichier | Rôle |
|---|---|
| `src/modele.nim` | Types et lecture du Schematron. Nim ordinaire, appelé à la compilation **et** testable à l'exécution. |
| `src/generateur.nim` | La macro : modèle → AST. Pas de logique de lecture ici. |
| `src/interning.nim` | `Sym` et l'interner (étape 2). |
| `src/dom.nim` | DOM compact et sa lecture, sans exception (étape 2). |
| `outils/generer.nim`, `genere/` | Deux passes : le code généré écrit dans des fichiers (étape 5). |
| `bibliotheque/` | `libschval.so` (API C) et un client Nim (étape 5). |
| `src/natif.nim` | Ce qui est écrit à la main : assertions, motifs et fonctions natives (étape 4). |
| `jeux/*.nim` | Un module par Schematron ; `jeux/tous.nim` les réunit (étape 4). |
| `src/schcat.nim` | Outil en ligne de commande : catalogues, `doc`, `valider`, `nontraduites`. |

### Pas de crash

- `principal` est marqué `{.raises: [].}` : le compilateur refuse toute
  exception non traitée (il a d'ailleurs signalé que `XmlParser.close` peut
  lever `IOError` ou `OSError`, traité dans `modele.nim`).
- Un `.sch` mal formé lève `ValueError` ; à la compilation, c'est une erreur de
  compilation qui cite le fichier.
- Limite : les *Defects* (index hors bornes…) ne sont pas suivis par
  `raises` ; on les évite par construction (bornes vérifiées dans `schcat`).

## Étape 2 — DOM compact et interning

`./schcat doc peppol_en16931_ubl ../tests/fixtures/examples/base-example.xml 2000`
charge une facture et affiche ses statistiques et le temps de lecture.

- **Interning** (`src/interning.nim`) : chaque nom qualifié devient un
  `Sym = distinct int32`, clé en notation de Clark `{uri}local`, donc
  indépendante des préfixes du document.
- **Noms fixés à la compilation** : `nomsSchematron(peppol, "….sch")` repère
  les noms cités par les XPath (`cbc:ID`, `@currencyID`…) et leur donne les ids
  0..N-1. `peppolInterner()` est pré-rempli dans cet ordre, si bien que
  `const sId = symDe(peppolNoms, peppolNs, "cbc:ID")` est un simple littéral,
  égal à l'id que la lecture donnera aux `cbc:ID` du document. Les noms
  absents des règles reçoivent N, N+1… et sont ignorés par la validation.
- **DOM compact** (`src/dom.nim`) : trois tableaux plats (nœuds liés par
  indices, attributs, un buffer de texte). La lecture renvoie un
  `Chargement` (variante d'objet : document *ou* erreur) et ne lève jamais.
  Balises mal fermées, attributs en double, préfixes non déclarés et documents
  tronqués sont refusés (testé en coupant une facture à toutes les positions).

Mesure actuelle : ~100 µs pour lire `base-example.xml` (150 éléments). C'est
lent : presque tout part dans `std/parsexml` (streams, une chaîne allouée par
événement) et la construction des noms `{uri}local`. Un lecteur maison
zero-copy, comme celui de `go/schrt`, est prévu avant le benchmark.

## Étape 3 — XPath compilé en Nim

`validateurSchematron(peppol, "…/peppol_en16931_ubl.sch")` traduit tout le
Schematron, à la compilation, en procs Nim. Il génère `peppolValider(doc,
noms)`, `peppolInterner()` et `peppolNonTraduites`, la liste explicite de ce
qui n'a pas été traduit : le générateur n'est jamais silencieux.

```sh
./schcat                                         # couverture par jeu
./schcat valider test_peppol ../tests/fixtures/test_invalid.xml
./schcat valider en16931Ubl,peppol ../tests/fixtures/examples/base-example.xml   # une seule lecture
./schcat nontraduites peppol_en16931_ubl
nim c -r tests/test_validation.nim
nim c -d:detailNonTraduites src/schcat.nim       # une alerte par règle non traduite
```

| Jeu | Assertions | Traduites |
|---|---|---|
| `test_peppol` | 8 | 8 |
| `peppol_en16931_ubl` | 294 | 185 |
| `en16931_ubl` | 982 | 863 |

Vérifications :

- `test_peppol` donne **exactement les erreurs attendues par le test Rust**
  (`src/lib.rs`, `invalid_invoice_reports_each_rule`), emplacement compris ;
- comme le test Rust `official_examples_are_valid`, aucune des factures
  officielles n'a d'erreur fatale, ni en Peppol ni en EN16931 (sur les règles
  traduites).

### Comment c'est construit

| Fichier | Rôle | Tourne |
|---|---|---|
| `src/xpath.nim` | Analyse d'un sous-ensemble de XPath 2.0 en arbre (`Expr`) | compilation |
| `src/traducteur.nim` | `Expr` → AST Nim, avec un type statique par expression (`Typ`) qui choisit conversions et comparaisons | compilation |
| `src/regex.nim` | `matches()` : regex analysée à la compilation, mise en correspondance à l'exécution (pas de PCRE) | les deux |
| `src/decimal.nim` | `xs:decimal` exact sur 64 bits ; débordement ou erreur → « absent », jamais d'exception | exécution |
| `src/fusion.nim` | Passe sur l'AST traduit : chemins consommés par « existe ? », « combien ? », « la valeur » ou « = » → boucles d'itérateurs, sans `seq` (étape 7) | compilation |
| `src/rt.nim` | Étapes de chemin, valeur textuelle, comparaisons générales, fonctions de chaîne | exécution |

Le code généré : une proc par règle (découpée par morceaux de 40 assertions
pour les très grosses règles), une petite proc par motif `context` et par
variable globale, et une boucle unique sur les éléments du document. Dans
chaque pattern, la première règle dont le motif correspond s'applique, comme en
Schematron. Les textes des erreurs sont dans une table constante : chaque test
généré ne contient qu'un indice. Toutes les procs sont `{.raises: [].}`.

### Temps de compilation

Pour les trois jeux (1 284 assertions) : environ 16 s, dont 6 s côté Nim
(macro dans la VM et génération du C). Le reste, c'est gcc en `-O3`. La
première version produisait 129 000 lignes de C et prenait 52 s ; deux
optimisations du code généré ont suffi :

- un chemin simple en contexte booléen (`not(cac:X)`, `count(a/b)`) devient
  un appel unique sans allocation (`existeChemin(d, c, [Sym(4), Sym(9)])`) :
  une règle EN16931 contient 728 tests de ce genre ;
- les grosses règles sont découpées en morceaux, car gcc ralentit beaucoup
  sur les très grosses fonctions.

À vérifier avant d'ajouter les jeux France, plus volumineux.

### Bug de la VM de Nim contourné

Avec Nim 2.4.4, une exception rattrapée pendant la compilation ne libère pas
sa profondeur d'appel dans la VM. Après une centaine de règles non traduites,
on dépasse la limite (2000) alors que la pile réelle reste sous 30 appels.
`config.nims` relève la limite ; reproduction en 10 lignes dans
`tests/bug_vm_profondeur.nim`.

### Limites connues

- Tout est traduit (étape 6) ; `schcat nontraduites <jeu>` reste la référence
  si un nouveau Schematron introduit une construction inconnue.
- `xs:date()` reste une chaîne `AAAA-MM-JJ` comparée lexicalement ;
  `number()` passe par `xs:decimal` (pas de notation scientifique).
- Si le motif d'une règle n'est pas traduit, ses assertions sont listées comme
  non traduites. Les règles suivantes du même pattern peuvent alors
  s'appliquer à des nœuds qui leur auraient échappé.
- Une comparaison entre un nœud et un nombre se fait en `xs:decimal` (XPath
  2.0 passerait par `xs:double`) : identique pour des montants.

## Étape 4 — couverture, jeux France, règles écrites à la main

Un module par Schematron dans `jeux/` (17 jeux, dont 14 France) ; `jeux/tous.nim`
les réunit (`-d:sansFrance` pour s'en passer). Chaque module expose un objet
`Jeu` (`<nom>Jeu`) : validation, interner, catalogue, ce qui n'est pas traduit.

```sh
nim c -d:release -o:schcat src/schcat.nim     # puis ./schcat pour la couverture
nim c -d:release -r tests/test_france.nim     # comparaison avec Saxon
```

| Jeu | Assertions | Traduites |
|---|---|---|
| peppol | 294 | 274 |
| en16931Ubl | 982 | 950 |
| frCiiBrfr, frCiiBrfrWarning, frFlux10 | 171, 171, 150 | toutes |
| frCiiEn16931 / frUblEn16931 | 806 / 979 | 803 / 947 |
| frCiiExtended / frUblExtended | 773 / 953 | 768 / 927 |
| frFxBasicwl / frFxEn16931 / frFxExtended | 337 / 627 / 1 464 | 336 / 624 / 1 429 |
| frUblBrfr(Warning), frCdar(Warning) | 175, 43 | 171, 42 |
| **Total** | **8 151** | **7 952 (97,6 %)** |

**Contre Saxon** : `tests/test_france.nim` valide les factures officielles
France avec chaque jeu et compare aux résultats de Saxon-HE
(`tests/fixtures/france/saxon_refs.json`) : **241 comparaisons, 0 écart**.

Ce qui a été ajouté au traducteur :

- les `xsl:function` du Schematron (toutes les `custom:…` France, `u:slack`…)
  deviennent de vraies procs Nim, générées au premier appel ;
- `document('…_codedb.xml')/…[@value=$x]` (listes de codes Factur-X) : le
  fichier est lu **à la compilation** par notre propre lecteur XML, la liste
  est filtrée et rangée dans une constante ; il ne reste à l'exécution qu'un
  test d'appartenance ;
- `some/every … satisfies`, `castable as`, `cast as`, séquences `('A', 'B')`,
  étapes `a/(b | c)`, `…/text()`, axes `ancestor::`, `preceding(-sibling)::`,
  `name()`, `substring()`, `tokenize()`, `replace()`, `translate()`,
  `distinct-values()`, `string-join()`, `min/max`, `abs`, `mod`, `idiv`…
- les motifs `(a | b)/c[…]` et `(…)[prédicat]` ;
- les listes littérales et les regex sont des `const` partagées (une seule
  copie dans le C par valeur).

### Écrire une règle à la main : `src/natif.nim`

Tout ce que le générateur ne traduit pas peut s'écrire en Nim, dans un seul
fichier, avec trois registres :

| Registre | Remplace | Signature |
|---|---|---|
| `AssertionsNatives` | le test d'**une** assertion (jeu + id) | `proc (d: Doc, noms: Interner, c: Item): bool` |
| `MotifsNatifs` | le `context` d'une règle non traduit | `proc (d: Doc, noms: Interner, n: Idx): bool` |
| `FonctionsNatives` | une fonction XSLT (`u:gln`…) partout | types déclarés en clair |

Exemple fourni : `PEPPOL-COMMON-R049` (numéro d'organisation suédois, clé de
Luhn), dont le XPath appelle `u:checkSEOrgnr` (XSLT avec `xsl:choose`) :

```nim
AssertionNative(jeu: "peppol", id: "PEPPOL-COMMON-R049", procNim: "peppolCommonR049")

proc peppolCommonR049*(d: Doc, noms: Interner, c: Item): bool {.raises: [].} =
  let v = normaliserEspaces(chaineDe(d, c))
  ...
```

Une entrée native prend le pas sur la traduction automatique (ce qui permet
aussi de corriger une traduction), et une entrée qui ne correspond à aucune
règle du jeu déclenche une alerte de compilation. Des aides (`enfants`,
`texte`, `attribut`, constantes `Cbc`/`Cac`) évitent de manipuler les `Sym`.

### Temps de compilation

| Construction (2 cœurs, à froid) | Temps |
|---|---|
| 3 jeux (étape 3, un seul module) | 16 s |
| 3 jeux, un module chacun | 11 s |
| `schcat -d:sansFrance` (3 jeux) | 30 s |
| tous les jeux (17, dont France) | ~130 s |
| recompilation sans changement des jeux | ~45 s (macros ré-exécutées, C en cache) |

Les fichiers C des jeux sont compilés en parallèle et mis en cache par gcc ;
Nim, lui, ré-exécute toutes les macros à chaque compilation. Pour développer,
`-d:sansFrance` ou un test qui n'importe que le jeu concerné.

`config.nims` relève aussi la limite d'itérations de la VM : lire la liste de
codes Factur-X (266 Ko) à la compilation la dépasse.

## Étape 5 — tests officiels, différentiel Saxon, deux passes, vitesse

### Justesse

| Test | Résultat |
|---|---|
| Tests unitaires OpenPEPPOL (`tests/test_peppol_unit.nim`, 766 attentes) | 744 réussies, 22 sur des règles non traduites, **0 échec** |
| Différentiel contre Saxon-HE, 2 320 factures mutées (`scripts/differentiel.sh`) | EN16931 et Peppol : **0 écart de verdict** |
| France contre Saxon (`tests/test_france.nim`) | 241 comparaisons, 0 écart |
| Fuzz du lecteur XML (20 000 factures abîmées) et du décimal | aucun crash |

Ces tests ont trouvé de vrais bugs : un débordement dans la division décimale
(crash), `string(number(x))` qui doit valoir `NaN`, `$` en regex,
`sum()` sur un chemin dont certains nœuds manquent, et surtout les **erreurs
dynamiques** :

**Erreurs dynamiques XPath, comme Saxon.** Quand XPath 2.0 lèverait une erreur
(`concat()` sur deux nœuds, `xs:decimal('abc')`, date invalide…), le runtime
lève un drapeau (`erreurXPath`). Dans un motif, l'erreur vaut « ne correspond
pas » (comme Saxon) ; dans une assertion, elle est signalée avec le flag
`erreur-dynamique` au lieu de donner un résultat faux en silence ; une
variable en erreur propage son erreur là où elle est lue (évaluation
paresseuse de Saxon). Sur les mutants, Nim et Saxon tombent en erreur sur les
mêmes 761 factures ; il reste 25 cas où seul l'un des deux le fait (opérations
sur des séquences de plusieurs valeurs).

### Deux passes : `nim genere`

`outils/generer.nim` exécute les macros **une fois** et écrit le code dans
`genere/<jeu>.nim` (14 Mo, non versionnés : `nim genere`, ~35 s). Le texte est
reproductible : les symboles internes du compilateur sont renumérotés.
`tests/test_genere.nim` vérifie que `genere/` est à jour.

Ce que ça change, mesuré : la traduction n'était pas le gros du coût. Après
génération, Nim doit encore analyser les 14 Mo de code à chaque compilation
(~40 s, Nim n'a pas de compilation incrémentale). D'où la bibliothèque :

**`libschval.so`** (`nim lib`, une fois, ~2 min) : tous les jeux derrière une
API C minimale (`schval_valider(jeu, xml, longueur)` → JSON). Un programme qui
l'utilise (`bibliotheque/client.nim`) se recompile en **1,3 s**, quel que soit
le nombre de jeux. Go pourrait l'appeler via cgo.

### Vitesse

Même machine (VM 2 cœurs), mêmes protocoles que les benchmarks du dépôt :

| | Nim | Go | Rust | Saxon-HE (SaxonC) |
|---|---|---|---|---|
| base-example, lecture seule | 60 µs | 84 µs | | |
| base-example, EN16931 (lecture + validation) | **0,34 ms** | 1,35 ms | | 3,6 ms |
| base-example, Peppol | **0,26 ms** | 0,49 ms | | 2,9 ms |
| corpus (29 factures), lecture seule | **3,2 ms** | | 7,4 ms | |
| corpus, EN16931 | **14,9 ms** | | 15,4 ms | |
| corpus, EN16931 + Peppol | 32,1 ms* | | 24,4 ms | |

\* Nim lit chaque facture deux fois (chaque jeu a sa numérotation de noms).
Depuis l'étape 6, Nim vérifie lui aussi toutes les assertions (le corpus
coûte un peu plus qu'à l'étape 5, où 3 % des règles étaient ignorées).

Tests à l'étape 6 : tests unitaires OpenPEPPOL **766/766** ; différentiel
Saxon sur 2 320 mutants : **0 verdict différent** pour EN16931 et Peppol,
3 cas où Nim lève une erreur dynamique que Saxon ne lève pas (25 à l'étape 5) ;
France : 241 comparaisons, 0 écart. Le contrôle IBAN de DE-R-020
(`xs:decimal(« 30 chiffres ») mod 97`) se calcule chiffre par chiffre
(`moduloChaine`), la mantisse 64 bits de `Dec` n'y suffisant pas.

D'où venait la lenteur (profil callgrind), et ce qui a été fait :

- **regex** : la regex, rangée en `const`, était reconstruite à chaque appel,
  et le moteur à retour arrière allouait des closures → `let` globales et
  **machine de Pike** compilée à la compilation (linéaire, sans allocation) ;
- **`//nom`** : liste de tous les descendants puis filtre → chaîne des
  éléments de même nom dans le DOM, et fin de sous-arbre pour `.//`;
- **interner** : 113 noms re-hachés par document → base partagée, gratuite ;
- **répartition des règles** : un `case` sur le `Sym` de l'élément ;
- **lecteur XML maison** à la place de `std/parsexml` (pas de flux ni
  d'événements, cache de noms sans allocation, `memchr` sur les textes) ;
- `not(normalize-space(x))` et `normalize-space(x) != ''` **sans construire la
  chaîne** : la règle Peppol `//*[not(*) and not(normalize-space())]` copiait
  deux fois les 3 Mo de la pièce jointe d'une facture (20 ms → 0,35 ms).

## Étape 6 — 100 % des assertions traduites

**8 151 / 8 151** assertions sur les 17 jeux (`./schcat`).

Ajouté au traducteur : étapes-groupes `a/(b | c)/d` et `//(a | b)`, chemins
terminés par un test (`cac:X/(cbc:Y = 'VAT')`, avec l'erreur dynamique de
Saxon s'il y a plusieurs nœuds), `for … return`, `to`, `string-to-codepoints`,
`codepoints-to-string`, `reverse`, `format-integer`, prédicats sur des
séquences de valeurs (`$digits[$i + 1]`, `[last()]`,
`tokenize(…)[starts-with(., '#')]` où « . » est une chaîne),
`cast as xs:boolean`, `count()` d'une valeur.

Deux fonctions sont écrites à la main dans **`src/natif.nim`**, exemples du
mécanisme :

- `u:addPIVA` (partita IVA italienne) est **récursive** en XSLT ; le générateur
  refuse la récursion → `sommePiva`, même définition chiffre par chiffre ;
- `u:check-lux-0240` (matricule luxembourgeois) est écrite avec des
  `xsl:choose` imbriqués → `verifMatriculeLux`.

```nim
FonctionNative(nom: "u:addPIVA", procNim: "sommePiva", params: @["chaine", "decimal"], retour: "decimal"),

proc sommePiva*(arg: string, pari: Dec): Dec {.raises: [].} =
  ## … $mapper + u:addPIVA(substring($arg, 2), 1 - $pari)
```

Le code généré ne contient plus de `(block: …)` au milieu des expressions :
les boucles sont des templates de `rt.nim` (`filtreSeq`, `pourChaque`,
`quelque`, `chaque`) et les motifs de simples expressions
(`nomDe(d, parentDe(d, n)) == Sym(4)`). C'est plus lisible, et surtout robuste
une fois écrit en texte par `nim genere`, où `repr` coupait les lignes de
façon invalide.

Leçons de compilation (Factur-X EXTENDED, des `for` à 20 variables) :
20 boucles imbriquées coûtaient 92 s *par règle* à Nim (analyse des
destructeurs) ; une variable à valeur unique devient donc un simple `let`
(`(let a = A; if present(a): … else: newSeq[T]())`), et la règle se compile
en 4 s. Compilation complète à froid des 17 jeux : ~5 min (dont 67 s de gcc
pour Factur-X EXTENDED seul) ; les autres jeux restent à quelques secondes
côté Nim.

## Étape 7 — moins d'allocations, une seule lecture pour plusieurs jeux

Le profil (callgrind, corpus de 29 factures, EN16931) montrait un tiers du
temps de validation dans l'allocateur : chaque étape de chemin rendait une
`seq[Item]`, même quand la seule question était « existe-t-il ? ».

### Fusion des chemins : `src/fusion.nim`

Une passe sur l'AST que produit le traducteur, avant l'écriture du code. Quand
une chaîne d'étapes n'est consommée que par une question qui ne dépend ni de
l'ordre ni des doublons (exists, `count()`, la valeur unique de
`normalize-space()` / `string()` / `xs:decimal()`, une comparaison générale,
`some`/`every`), elle devient des boucles d'itérateurs imbriquées :

```nim
# avant : 4 seq allouées
nonBlanc(d, enfantsNom(d, enfantsNom(d, enfantsNom(d, enfantsNom(d, cs,
         Sym(41)), Sym(3)), Sym(42)), Sym(43)))
# après : aucune
nonBlancPaire(d, paireChemin(d, cs, [Sym(41), Sym(3), Sym(42), Sym(43)]))
```

- Les étapes enfant consécutives deviennent **un seul itérateur**
  (`iterChemin`, une pile de 16 niveaux), et le cas courant « départ puis
  enfants » **un appel de proc** (`existeChemin`, `paireChemin`,
  `compterChemin`, `comparerChemin`). Le reste (filtres, `//nom`, `//@nom`,
  union de deux chemins disjoints) passe par les templates `quelque`,
  `chaque`, `compter`, `unique` de `rt.nim` : le code reste une expression,
  donc le texte écrit par `nim genere` reste valide.
- Les itérateurs n'ont **qu'un seul `yield`** : un itérateur inline est
  recopié dans chaque boucle, et deux `yield` doublaient le corps à chaque
  niveau d'imbrication. Un premier essai avait ainsi produit 111 Mo de C pour
  EN16931 (gcc bloqué plus de 10 minutes).
- Les étapes qui créent des doublons ou dont l'ordre compte (parent, ancêtres,
  prédicats de position…) gardent la version `seq`.

### Autres gains

- **Variables globales indépendantes du document** (listes de codes
  `tokenize('AD AE AF …')`) : calculées une fois au chargement, plus à chaque
  facture ; `some $c in $liste satisfies x = $c` devient une recherche dans une
  table, comme `contains(' AA AB … ', concat(' ', x, ' '))`. Peppol seul :
  **196 → 45 µs**.
- `lire()` (variable globale) est un template : plus de copie de la liste à
  chaque lecture.
- Comparaison d'un nœud texte à une chaîne **sans copier** le texte ;
  `normalize-space()` et `upper-case()` rendent la valeur telle quelle si elle
  est déjà propre ; enfants de la racine par la chaîne des éléments de même nom.
- `//@nom` parcourt le tableau plat des attributs, plus tous les éléments.

### Une lecture pour plusieurs jeux

Chaque jeu a ses `Sym`, fixés à sa compilation. `dom.reetiqueter` renumérote un
document déjà lu pour un autre jeu (copie des tableaux, quelques dizaines de
noms à convertir) ; `rt.validerJeux` l'utilise :

```sh
./schcat valider en16931Ubl,peppol facture.xml      # une seule lecture du XML
```

L'API C accepte aussi `"en16931Ubl,peppol"` (chaque erreur porte alors
`"set"`). `tests/test_une_lecture.nim` vérifie, sur les 189 factures du
corpus et des tests Peppol, dans les deux ordres, que le document renuméroté
donne exactement les erreurs d'une lecture dédiée.

### Vérifications

Tests OpenPEPPOL 766/766 ; différentiel Saxon sur 2 320 mutants : 0 verdict
différent (mêmes 3 erreurs dynamiques levées par Nim seul qu'à l'étape 6) ;
France 241 comparaisons, 0 écart ; `nim tests` vert.

### Compilation

Mesurée sur la même machine que l'étape 6 :

| | étape 6 | étape 7 |
|---|---|---|
| `nim genere` | ~40 s | ~65 s (la passe de fusion tourne dans la VM) |
| schcat, 17 jeux, à froid | 177 s | 196 s |
| C généré, 17 jeux | 73 Mo | 87 Mo |
| gcc seul, Factur-X EXTENDED | 58 s | 54 s |

### Vitesse

Même machine (VM 2 cœurs) pour toutes les colonnes, mesurée à la fin de
l'étape 7 (minimum de plusieurs séries) :

| | Nim étape 7 | Nim étape 6 | Go | Rust | Saxon-HE (SaxonC) |
|---|---|---|---|---|---|
| base-example, lecture seule | 76 µs | 83 µs | 81 µs | | |
| base-example, EN16931 (lecture + validation) | **0,26 ms** | 0,39 ms | 1,44 ms | | 3,3 ms |
| base-example, Peppol (lecture + validation) | **0,12 ms** | 0,32 ms | 0,56 ms | | 3,1 ms |
| corpus (29 factures), lecture seule | **3,3 ms** | 3,5 ms | | 5,6 ms | |
| corpus, EN16931 | **10,5 ms** | 16,6 ms | | 11,5 ms | 142 ms |
| corpus, EN16931 + Peppol | **15,1 ms** | 34,2 ms | | 20,2 ms | 350 ms |

Saxon : XSLT compilé une fois, processus chaud (`scripts/saxonc_ref.py`) ;
Rust : `cargo bench` (Criterion) ; Go : `go test ./rules -bench`.

### Factures France

`tests/bench_france.nim`, sur les factures officielles de `tests/fixtures/france`,
par flux. « Jeu principal » : les règles EN16931 / EXTENDED du format ; « flux
complet » : avec en plus BR-FR et ses avertissements, en une seule lecture.
Temps par facture, minimum de plusieurs séries (VM bruitée) ; Saxon-HE
(SaxonC) avec les mêmes `.sch` convertis par `scripts/sch2xslt.py`, XSLT
compilé une fois.

| flux | factures | Nim principal | Nim complet | Go principal | Go complet | Saxon principal | Saxon complet |
|---|---|---|---|---|---|---|---|
| UBL EN16931 | 8 | **0,32 ms** | **0,75 ms** | 1,73 ms | 1,96 ms | 4,1 ms | 14,4 ms |
| UBL EXTENDED-CTC-FR | 5 | **0,53 ms** | **1,20 ms** | 2,13 ms | 3,71 ms | 10,1 ms | 29,5 ms |
| CII EN16931 | 8 | **0,26 ms** | **0,56 ms** | 0,64 ms | 1,19 ms | 3,4 ms | 14,6 ms |
| CII EXTENDED-CTC-FR | 5 | **0,46 ms** | **0,98 ms** | 1,25 ms | 2,39 ms | 6,0 ms | 22,6 ms |
| Factur-X BASICWL | 2 | **0,20 ms** | **0,49 ms** | 0,94 ms | 1,17 ms | 9,4 ms | 19,3 ms |
| Factur-X EN16931 | 8 | **0,25 ms** | **0,58 ms** | 1,33 ms | 1,72 ms | 18,6 ms | 30,1 ms |
| Factur-X EXTENDED | 5 | **0,61 ms** | **1,14 ms** | 3,31 ms | 4,82 ms | 38,7 ms | 57,6 ms |
| CDAR (cycle de vie) | 59 | **0,05 ms** | **0,07 ms** | 0,07 ms | 0,11 ms | 0,73 ms | 1,47 ms |

Go : `schvalid/rules/fr`, une lecture (`rt.Parse`) puis les jeux du flux.
Rust ne compile les jeux France que sur demande (`SCH_DIRS=france`) : pas mesuré.
Point à reprendre : les règles BR-FR coûtent en Nim autant que le jeu
principal (Go : 0,2 à 0,5 ms de plus pour le flux complet).


## Et à l'exécution, il faut un XPath ?

Non : il n'y a **aucun moteur XPath** à l'exécution. La macro a déjà traduit
chaque XPath en code Nim. Par exemple `count(cac:InvoiceLine) >= 1`, dans le
contexte `/ubl:Invoice`, devient :

```nim
comparer(compteChemin(d, c, [Sym(12)]), Dec(m: 1, e: 0, ok: true), oGe)
```

où `Sym(12)` est l'id de `cac:InvoiceLine`, fixé à la compilation. L'exécution
n'a besoin que du DOM, des `Sym` et de `rt.nim`, une petite bibliothèque écrite
à la main. Ce qu'on appelle « XPath simple » est donc *compilé*, pas
interprété.

## Étapes suivantes

8. Temps de compilation : `nim genere` plus rapide (passe de fusion), et
   moins de C pour les gros jeux France
