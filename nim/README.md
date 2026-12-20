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
nim c -d:voirGenere src/schcat.nim         # affiche l'AST généré
```

### Fichiers

| Fichier | Rôle |
|---|---|
| `src/modele.nim` | Types et lecture du Schematron. Nim ordinaire, appelé à la compilation **et** testable à l'exécution. |
| `src/generateur.nim` | La macro : modèle → AST. Pas de logique de lecture ici. |
| `src/interning.nim` | `Sym` et l'interner (étape 2). |
| `src/dom.nim` | DOM compact et sa lecture, sans exception (étape 2). |
| `src/schcat.nim` | Outil en ligne de commande : catalogues, et `doc` pour charger une facture. |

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

## Et à l'exécution, il faut un XPath ?

Non : il n'y a **aucun moteur XPath** à l'exécution. Les XPath du Schematron
sont analysés à la compilation (étape 3) et la macro les traduit en boucles
Nim sur le DOM. Par exemple `count(cac:InvoiceLine) > 0`, dans le contexte
`/ubl:Invoice`, devient en substance :

```nim
var n = 0
for e in doc.enfants(contexte):
  if doc.noeuds[e].nom == Sym(12): inc n   # 12 = cac:InvoiceLine, fixé à la compilation
n > 0
```

L'exécution n'a besoin que du DOM, des `Sym`, et d'une petite bibliothèque
écrite à la main pour les fonctions XPath (`normalize-space`, décimaux…).
Ce qu'on appelle « XPath simple » est donc *compilé*, pas interprété.

## Étapes suivantes

3. Sous-ensemble XPath compilé en Nim par macros
4. Décimal exact et arrondi XPath
5. Jeux Peppol, EN16931 et France complets, avec liste explicite de ce qui
   n'est pas traduit
6. Benchmark dans le même protocole que `bench-go` / `bench-saxon`, et test
   différentiel contre Saxon
