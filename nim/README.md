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
nim c -d:release -o:schcat src/schcat.nim
./schcat                                   # résumé
./schcat test_peppol                       # liste
./schcat peppol_en16931_ubl PEPPOL-EN16931-R001
nim c -r tests/test_catalogue.nim          # depuis nim/
nim c -r tests/test_dom.nim
nim c -r tests/test_decimal.nim
nim c -r tests/test_regex.nim
nim c -d:voirGenere src/schcat.nim         # affiche l'AST généré
```

### Fichiers

| Fichier | Rôle |
|---|---|
| `src/modele.nim` | Types et lecture du Schematron. Nim ordinaire, appelé à la compilation **et** testable à l'exécution. |
| `src/generateur.nim` | La macro : modèle → AST. Pas de logique de lecture ici. |
| `src/interning.nim` | `Sym` et l'interner (étape 2). |
| `src/dom.nim` | DOM compact et sa lecture, sans exception (étape 2). |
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

- Non traduit pour l'instant : `some/every … satisfies`, séquences `(a, b)`,
  `text()`, `substring()`, `translate()`, `number()`, `xs:date()`, axes
  `ancestor::` et `preceding::`, et les fonctions propres à Peppol (`u:gln`,
  `u:mod11`, `u:slack`…), à écrire à la main.
- Si le motif d'une règle n'est pas traduit, ses assertions sont listées comme
  non traduites. Les règles suivantes du même pattern peuvent alors
  s'appliquer à des nœuds qui leur auraient échappé.
- Une comparaison entre un nœud et un nombre se fait en `xs:decimal` (XPath
  2.0 passerait par `xs:double`) : identique pour des montants.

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

4. Compléter la couverture (Peppol, EN16931, puis France), fonctions `u:*`
   écrites à la main ; vérifier le temps de compilation sur les jeux France
5. Tests unitaires officiels OpenPEPPOL et test différentiel contre Saxon
6. Benchmark dans le même protocole que `bench-go` / `bench-saxon`, avec
   un lecteur XML maison si la lecture pèse trop
