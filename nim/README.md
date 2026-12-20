# Version Nim — générateur en macros

Troisième générateur du dépôt, après Rust (`build.rs`) et Go (`sch2go`), avec la
même idée : traduire chaque règle Schematron **une fois, à la compilation**. La
différence : ici, le générateur est une **macro Nim** qui produit directement
de l'AST, sans fichier intermédiaire ni code sous forme de chaîne.

Testé avec Nim 2.4.4. On avance par étapes, chacune utilisable seule.

## Étape 1 — catalogue des règles (cette étape)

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
nim c -d:voirGenere src/schcat.nim         # affiche l'AST généré
```

### Fichiers

| Fichier | Rôle |
|---|---|
| `src/modele.nim` | Types et lecture du Schematron. Nim ordinaire, appelé à la compilation **et** testable à l'exécution. |
| `src/generateur.nim` | La macro : modèle → AST. Pas de logique de lecture ici. |
| `src/schcat.nim` | Petit outil en ligne de commande sur les catalogues générés. |

### Pas de crash

- `principal` est marqué `{.raises: [].}` : le compilateur refuse toute
  exception non traitée (il a d'ailleurs signalé que `XmlParser.close` peut
  lever `IOError` ou `OSError`, traité dans `modele.nim`).
- Un `.sch` mal formé lève `ValueError` ; à la compilation, c'est une erreur de
  compilation qui cite le fichier.
- Limite : les *Defects* (index hors bornes…) ne sont pas suivis par
  `raises` ; on les évite par construction (bornes vérifiées dans `schcat`).

## Étapes suivantes

2. DOM compact et **interning** (noms d'éléments en `distinct int32`)
3. Sous-ensemble XPath compilé en Nim par macros
4. Décimal exact et arrondi XPath
5. Jeux Peppol, EN16931 et France complets, avec liste explicite de ce qui
   n'est pas traduit
6. Benchmark dans le même protocole que `bench-go` / `bench-saxon`, et test
   différentiel contre Saxon
