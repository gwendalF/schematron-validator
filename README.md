# schematron-codegen

Validation Schematron (Peppol BIS Billing 3 / EN16931) **compilée en Rust natif au build** :
pas de Java, pas de Saxon, pas d'interprétation XPath au runtime.

`build.rs` lit chaque `schematron/*.sch`, parse les expressions XPath avec `xee-xpath-ast`
et génère un module Rust par fichier (`$OUT_DIR/generated_rules.rs`) :

```rust
let doc = roxmltree::Document::parse(&xml)?;
let errors = schematron_codegen::generated::peppol_en16931_ubl::validate(&doc);
// ou : schematron_codegen::validate_str("en16931_ubl", &xml)
```

## Vue d'ensemble

Deux générateurs, une même idée : **traduire une fois, au build, chaque règle Schematron
en code natif**, au lieu d'interpréter du XSLT à chaque validation.

| | Générateur | Code généré | Utilisation |
|---|---|---|---|
| Rust | `build.rs` (à chaque `cargo build`) | modules `generated::*` | `schematron_codegen::validate_str(...)` |
| Go | `sch2go` (binaire Rust, via `go generate`) | paquets `go/rules/*` | `en16931ubl.Validate(doc)` |

Le code généré (≈10 lignes par assertion : le XPath d'origine en commentaire, le test,
l'erreur) ne contient que la logique des règles : ~12 000 lignes pour Peppol + EN16931.
On ne le lit qu'en cas de doute ; la source de vérité reste le `.sch`. Il s'appuie sur une petite
bibliothèque écrite à la main (« runtime » : `src/runtime.rs` en Rust, `go/schrt` en Go),
ce que ferait n'importe quel code écrit à la main :

- **un parseur XML** (roxmltree en Rust ; parseur zero-copy maison en Go, sans dépendance) ;
- **un décimal exact** (`xs:decimal`), pour comparer des montants sans erreur d'arrondi ;
- **des fonctions pures** qui implémentent les fonctions XPath (`normalize-space`,
  `substring`, `round`, comparaisons générales…) ;
- **un index par document**, construit une fois par validation, pour trouver
  `cbc:X` sans parcourir tout l'arbre.

## Couverture

| Jeu de règles | Assertions transpilées |
|---|---|
| `en16931_ubl` (CEN EN16931 UBL 1.3.17) | 982 / 982 |
| `peppol_en16931_ubl` (Peppol BIS 3) | 294 / 294 |
| `test_peppol` (exemple, 8 règles) | 8 / 8 |

Ce qui n'est pas supporté ne casse pas le build : `// TODO: fallback pour règle <ID>`
dans le code généré, un `cargo:warning` avec l'expression, et l'entrée dans
`generated::<module>::UNSUPPORTED`. (`SCH_QUIET=1` masque le détail.)

## Correction (vérifiée contre Saxon)

- **Tests unitaires officiels OpenPEPPOL** (`rules/unit-UBL-*`, 160 fichiers) :
  766 / 766 attentes respectées (`cargo test --test peppol_unit`).
- **Test différentiel** sur ~2 300 factures mutées (montants faussés, éléments
  supprimés/dupliqués, codes et devises changés) : résultats identiques à Saxon
  (XSLT officiel EN16931 via SaxonJS, et Saxon-HE via SaxonC) sur tous les cas
  comparables. Une seule divergence connue (voir Limites). `scripts/differential.sh`.

## Performance

Machine de test : VM 2 cœurs. Parse XML + validation, processus chaud,
XSLT Saxon **compilé une seule fois** (on ne mesure que l'exécution).

| Facture | Jeu de règles | Rust | Saxon-HE 13 (SaxonC) | Gain |
|---|---|---|---|---|
| base-example (9 Ko) | EN16931 | 0,22 ms | 3,6 ms | ×16 |
| en-ubl-tc434-example1 (21 Ko) | EN16931 | 0,41 ms | 6,9 ms | ×17 |
| base-example | Peppol | 0,10 ms | 2,5 ms | ×26 |
| en-ubl-tc434-example1 | Peppol | 0,17 ms | 4,8 ms | ×28 |

SaxonC est Saxon-HE compilé en natif avec GraalVM. Saxon-HE en Java sur HotSpot, après
chauffe du JIT, est souvent plus rapide : **refais la mesure Java sur ton PC** avec
`bench-saxon/SaxonBench.java` avant de conclure sur le ratio exact.

Coût vu depuis Go (validation Peppol complète = EN16931 + Peppol, 28 factures) :

| Mode | p50 | débit |
|---|---|---|
| sous-processus `schval validate` par facture | 2,9 ms (dont ~1,4 ms de lancement de processus) | ~290 /s |
| serveur HTTP chaud `schval serve`, 1 client | 0,74 ms | ~890 /s |
| serveur HTTP chaud, 2 clients | 0,74 ms | ~1 700 /s |

À titre de repère, compiler le XSLT EN16931 coûte ~390 ms dans Saxon. Un
`java -jar saxon.jar` lancé par facture paie donc démarrage JVM + compilation à chaque appel.

**Build** : le build release prend ~3 min sur 2 cœurs (≈1 300 règles en code natif).
Le build debug est rapide.

## Choisir les jeux de règles à l'exécution

Chaque jeu de règles compilé (un `.sch`) est décrit dans un **catalogue** : sa **syntaxe**
(`ubl`, `cii`, `cdar`, `flux10`, déduite des espaces de noms du `.sch`), son **profil**
(`peppol_en16931_ubl`, `fr/ubl/en16931`, `fr/facturx/basicwl`…, déduit du chemin) et sa
**variante**. Une *sélection* choisit des profils et un niveau, puis ne fait tourner sur un
document que les jeux de sa syntaxe (déduite de l'élément racine) : une facture UBL ne passe
jamais par un jeu CII. On peut donc donner d'un coup les profils UBL et CII d'un même usage.

**Niveau `strict` / `lenient`.** Les 8 fichiers `*_WARNING.sch` de France_RFE contiennent les
*mêmes règles* (mêmes tests) que leur jumeau sans suffixe, avec des sévérités adoucies (sur UBL
EN16931 : 149 règles passent de `fatal` à `warning`, 25 restent `fatal`). Ce sont deux versions
d'un même contrôle : on prend l'une **ou** l'autre, les cumuler signalerait chaque règle deux fois.
`strict` (défaut) = jeux d'origine ; `lenient` = variantes `_WARNING` quand elles existent.
Les jeux sans jumeau (EN16931, Peppol, Flux10…) s'appliquent aux deux niveaux.

```rust
use schematron_codegen::catalog::{Level, Selection};
let sel = Selection::new(["fr/ubl/en16931", "fr/cii/en16931"])?.level(Level::Lenient);
let errors = sel.validate_str(&xml)?;   // Err : XML mal formé, syntaxe inconnue, aucun jeu pour cette syntaxe
```

```go
sel, err := rules.NewSelection([]string{"fr/ubl/en16931", "fr/cii/en16931"}, rt.WithLevel(rt.LevelLenient))
errs, err := sel.ValidateBytes(xml)
```

Un profil inconnu, une liste vide ou un document dont la syntaxe n'a aucun jeu dans la sélection
sont des **erreurs**, jamais une validation « à vide ». `syntax(..)` / `rt.WithSyntax(..)` impose
la syntaxe (erreur si le document en a une autre).

```bash
schval profiles
schval check --profiles en16931_ubl,peppol_en16931_ubl facture.xml
schval check --profiles fr/ubl/en16931,fr/cii/en16931 --level lenient facture.xml   # SCH_DIRS=france
schvalgo check -profiles fr/ubl/en16931 -level lenient facture.xml
```

Le catalogue est généré en même temps que les règles (`build/catalog.rs`, partagé par `build.rs`
et `sch2go -meta`), donc Rust et Go classent les fichiers de la même façon.

## Structure

```
build.rs              entrée du build : schematron/*.sch -> generated_rules.rs
build/schematron.rs   lecture du .sch (ns, let, pattern, rule, assert, report)
build/catalog.rs      syntaxe / variante / profil d'un .sch (partagé avec sch2go -meta)
build/xpath.rs        transpileur AST XPath -> Rust (types propagés, ExpectedType)
build/emit.rs         module généré : Globals, une fn par règle, matchers, dispatch
src/catalog.rs        catalogue + sélection à l'exécution (profils, niveau, syntaxe)
src/runtime.rs        helpers zero-copy (#[inline]) + index par document + fonctions u:* Peppol
src/lib.rs            API + tests unitaires (test_peppol.sch, exemples officiels)
src/bin/schval.rs     CLI : list | validate | serve (HTTP) | bench
tests/peppol_unit.rs  rejoue les tests unitaires officiels OpenPEPPOL
benches/validate.rs   Criterion sur les exemples Peppol / EN16931
bench-go/             harnais Go : sous-processus vs serveur HTTP
bench-saxon/          SaxonBench.java : bench / serveur Saxon-HE (XSLT compilé 1 fois)
scripts/              sch2xslt.py, saxonc_ref.py, saxonjs_ref.js, mutate.py, compare.py, differential*.{sh,py}, gen_go.sh
sch2go/               générateur Go (binaire Rust ; partage build/schematron.rs)
go/schrt/             runtime Go (parseur XML, décimal, index, fonctions XPath)
go/rules/             validateurs Go générés (+ tests et benchmarks)
schematron/france/    Schematron France_RFE (FNFE-MPE) + listes de codes
```

### Comment le code est généré

- **Une seule passe** : `validate` parcourt `doc.root().descendants()` et appelle
  `dispatch`, qui fait un `match` sur le code entier du nom de l'élément. Pour chaque
  pattern, seules les règles dont le contexte se termine par ce nom sont testées,
  dans l'ordre, et la première qui correspond s'exécute (sémantique Schematron).
- **Code partagé entre jeux de règles** : une fonction de règle ou de matcher identique dans
  plusieurs `.sch` (le socle EN16931 est repris par tous les profils Factur-X, UBL et CII) n'est
  générée qu'une fois, dans `generated::shared`. Pour que ce soit correct, la table des noms XML
  (`name_code`) est commune à tous les jeux de règles. Une fonction qui dépend d'un élément propre à
  son module (chemin hissé, regex, `document()`, `xsl:function`, hook) reste dans le module.
- **Étapes de chemin sans fermeture** : l'étape « enfant nommé » passe par un adaptateur nommé du
  runtime (`rt::children_of`) au lieu d'une fermeture `flat_map`. Une fermeture a un type unique par
  endroit où elle est écrite, que rustc doit analyser et instancier à chaque fois ; un type nommé est
  partagé. Compilation de toute la France (debug) : 7 min 22 s -> 3 min 00 s, mêmes résultats.
- **Types statiques** : chaque sous-expression a un type (`Node`, `Nodes` itérateur,
  `Attrs`, `Str` = `Cow<'a, str>`, `Num` = `Option<Decimal>`, `Bool`, séquences).
  Les conversions ne sont émises que si nécessaire. Aucune chaîne n'est copiée depuis
  le document (`normalize-space` et `substring-*` restent empruntés tant que possible).
- **`<let>`** : variables locales Rust. Les `let` globaux et ceux de pattern sont
  calculés une fois par document (`Globals`).
- **Chemins absolus** (`//cac:X[...]`, `/*/cbc:Y`) dans les règles : sortis des
  boucles et calculés une fois par document, à la demande (`OnceCell`).
- **Index par document** (`rt::DocIndex`) : code entier par nom (comme les name codes
  de Saxon), `(parent, nom) -> premier enfant` et chaînage par nom, pour que
  `child::cbc:X` et `//cbc:X` ne parcourent pas tout l'arbre.
- **Regex** : `static RE_n: OnceLock<Regex>`, motifs validés dès la compilation.
- **Fonctions `u:*` Peppol** (`xsl:function`) : réimplémentées en Rust dans `runtime::ext`
  et déclarées dans la table `NATIVE` de `build/xpath.rs`. C'est là qu'on en ajoute.

Exemple de code généré (règle BR-52) :

```rust
pub(super) fn r1<'a, 'i: 'a>(c0: Node<'a, 'i>, g: &Globals<'a, 'i>, out: &mut Vec<ValidationError>) {
    let ix = g.index; let nc = &ix.codes[..];
    // [BR-52] normalize-space(cbc:ID) != ''
    if !(rt::cmp_str(&(rt::normalize_space_cow(rt::first_string(rt::children_coded(c0, ix, 2)))),
                     &(Cow::<'a, str>::Borrowed("")), rt::Op::Ne)) {
        out.push(ValidationError::new("BR-52", "fatal", "[BR-52]-Each Additional supporting document ...", c0));
    }
}
```

Pour lire le code généré : `target/debug/build/schematron-codegen-*/out/generated_rules.rs`.

## Utilisation

```bash
cargo test                                   # tests unitaires + tests officiels Peppol
cargo bench                                  # Criterion
cargo build --release
./target/release/schval list
./target/release/schval validate en16931_ubl+peppol_en16931_ubl facture.xml   # JSON, code 1 si invalide
./target/release/schval serve en16931_ubl+peppol_en16931_ubl 127.0.0.1:8088  # POST / (corps = XML)
./target/release/schval bench peppol_en16931_ubl 2000 facture.xml             # µs/doc
```

### Comparer avec Saxon sur ton PC

```bash
# 1. XSLT pour Peppol (le XSLT officiel EN16931 est dans le dépôt ConnectingEurope/eInvoicing-EN16931)
python3 scripts/sch2xslt.py schematron/peppol_en16931_ubl.sch > peppol.xslt

# 2. Saxon-HE Java, en processus (XSLT compilé une fois)
cd bench-saxon && javac -cp Saxon-HE-12.5.jar SaxonBench.java
java -cp Saxon-HE-12.5.jar:. SaxonBench bench ../peppol.xslt 1000 ../tests/fixtures/examples/base-example.xml
../target/release/schval bench peppol_en16931_ubl 1000 ../tests/fixtures/examples/base-example.xml

# 3. Depuis Go : sous-processus vs serveur chaud (Rust et Saxon)
cd bench-go
go run . -mode exec -cmd "../target/release/schval validate en16931_ubl+peppol_en16931_ubl {file}" -n 10 ../tests/fixtures/examples/*.xml
../target/release/schval serve en16931_ubl+peppol_en16931_ubl 127.0.0.1:8088 &
go run . -mode http -url http://127.0.0.1:8088/ -n 50 -c 4 ../tests/fixtures/examples/*.xml
java -cp ../bench-saxon/Saxon-HE-12.5.jar:../bench-saxon SaxonBench serve en16931.xslt,../peppol.xslt 8089 &
go run . -mode http -url http://127.0.0.1:8089/ -n 50 -c 4 ../tests/fixtures/examples/*.xml
```

`SaxonBench.java` a été vérifié à la compilation contre les signatures s9api, mais pas
exécuté ici (pas de JAR Saxon accessible depuis l'environnement de développement).

## Version Go (`sch2go`)

```bash
scripts/gen_go.sh                     # régénère go/rules/* (Peppol, EN16931, France_RFE)
cd go && go test ./...                # tests : Peppol officiels, exemples, France vs Saxon
go test ./rules -bench . -benchmem    # benchmarks Go
go build -o schvalgo ./cmd/schvalgo
./schvalgo validate en16931_ubl+peppol_en16931_ubl facture.xml
./schvalgo validate fr/ublen16931brfrflux2ubl facture.xml
```

Utilisation directe en Go :

```go
doc, err := schrt.Parse(xml)
errs := en16931ubl.Validate(doc)   // []schrt.ValidationError{ID, Flag, Message, Location}
```

### Ce qui n'est pas traduisible : jamais en silence

- **Les `xsl:function`** sont traduites automatiquement (`xsl:param`, `xsl:variable`,
  `xsl:sequence`, `xsl:choose`, `xsl:if`).
- **Si une fonction ne peut pas l'être**, le code généré appelle `ext_<nom>(d, args...)`.
  Vous l'écrivez dans un `ext.go` du même paquet. **Tant qu'elle manque, `go build`
  échoue.** Les signatures à écrire sont dans `rules.go.hooks.example`.
- **Une assertion non traduisible** suit le même principe, via
  `extRule_<ID>_r<n>(d, ctx) bool`.
- **`-hook custom:foo`** force l'implémentation manuelle d'une fonction, même traduisible.
- **`-skip-unsupported`** ignore ce qui n'est pas traduisible (avec un rapport) au lieu de
  générer des hooks.
- **`-strict`** donne un code de sortie 1 s'il reste du travail manuel.

Exemple complet : `go/rules/hookdemo/` (`custom:is-valid-vat-rate` écrite à la main dans `ext.go`).

**`document('…codedb.xml')`** (listes de codes Factur-X) : le fichier est embarqué
dans le code généré et parsé une seule fois.

### Résultats Go

| Jeu de règles | Traduites | Correction vs Saxon |
|---|---|---|
| EN16931 UBL | 982/982 | 970 mutants identiques |
| Peppol BIS 3 | 294/294 | 766/766 tests officiels, 853 mutants identiques |
| France_RFE (24 fichiers : UBL, CII, Factur-X, CDAR, Flux10) | 100 % | 2 521 cas identiques aux XSLT officiels, 0 différence |

Vitesse (parse + validation, processus chaud ; Saxon-HE avec XSLT compilé une fois) :

| | Rust | Go | Saxon-HE |
|---|---|---|---|
| Peppol complet, base-example | 0,41 ms | 1,5 ms | 6,1 ms |
| Peppol complet, 500 lignes | 25 ms | 46 ms | 297 ms |
| France BR-FR UBL (15 Ko) | – | 0,22 ms | 7,5 ms |

Go est 2 à 4× plus lent que Rust (itérateurs par closures, allocations), et reste
4 à 30× plus rapide que Saxon selon les règles.

### Générateur Rust (`build.rs`)

Il a les mêmes capacités que `sch2go` :
- traduction des `xsl:function` ;
- hooks manuels ;
- `document()` ;
- `let` de pattern globaux ;
- motifs `(A|B)/C`.

**Où écrire les hooks.** Le code généré appelle
`crate::ext_hooks::<module>::ext_*`, à écrire dans `src/ext_hooks.rs`. Le modèle est écrit
dans `$OUT_DIR/hooks/<module>.rs`, et le chemin est affiché dans les warnings du build.

**Variables d'environnement :**
- `SCH_DIRS=france` compile aussi les sous-dossiers de `schematron/`. Par défaut, seuls
  les `.sch` du premier niveau sont compilés.
- `SCH_ONLY=peppol,en16931` filtre les modules par nom.
- `SCH_SKIP_UNSUPPORTED=1` ignore ce qui n'est pas traduisible au lieu de générer des hooks.
- `SCH_STRICT=1` fait échouer le build s'il reste du travail manuel.

Exemple :

```bash
SCH_DIRS=france cargo test --test france -- --nocapture   # France_RFE vs Saxon
```

**Résultat sur France_RFE en Rust.** Les 24 Schematron sont traduits à 100 % ;
281 comparaisons avec Saxon sur les exemples officiels, 0 différence
(`SCH_DIRS=france cargo test --test france`).

**Coût de compilation.** Il est proportionnel au nombre de règles. Compiler les
28 Schematron d'un coup (~10 000 assertions) demande beaucoup de mémoire ; ne compilez
que ceux dont vous avez besoin.

## Ajouter un nouveau Schematron

1. **Récupérer la version « preprocessed ».** Le générateur ne résout ni `sch:include`
   ni les patterns abstraits. Les éditeurs (CEN, OpenPEPPOL, FNFE-MPE) publient tous
   une version pré-traitée.
2. **Générer.**
   - Rust : le déposer dans `schematron/`, puis `cargo build`.
   - Go : ajouter une ligne `gen <paquet> <fichier.sch>` dans `scripts/gen_go.sh`, ou
     lancer `sch2go -pkg <paquet> -o <dossier>/rules.go <fichier.sch>`.
3. **Lire le rapport.** Une ligne par fichier :
   `N/N assertions traduites, X fonction(s) à écrire à la main, Y ignorée(s)`.
   - **Si tout est traduit**, c'est fini.
   - **Sinon**, la compilation échoue sur les fonctions manquantes ; leurs signatures
     sont dans le fichier `hooks`. On les écrit à la main, en général quelques lignes
     chacune.
4. **Vérifier contre la référence** quand l'éditeur fournit le XSLT compilé :
   - générer des factures mutées : `scripts/mutate.py` ;
   - comparer avec Saxon-HE (`pip install saxonche`) : `scripts/differential*.{sh,py}`,
     `scripts/compare.py`.
   - **Sans XSLT fourni**, `scripts/sch2xslt.py` en compile un depuis le `.sch`.

**Si un nouveau Schematron utilise une construction XPath que le générateur ne connaît
pas** (une fonction rare, par exemple), deux options :
- **à court terme**, l'implémenter à la main via un hook (rien ne bloque) ;
- **pour de bon**, ajouter un cas dans `call()` de `build/xpath.rs` (Rust) ou
  `sch2go/src/gox.rs` (Go), en général 3 à 10 lignes.

Sur les 28 fichiers testés (Peppol, EN16931 UBL/CII, et les 24 de France_RFE : UBL,
CII, Factur-X, CDAR, Flux10), tout est traduit automatiquement.

## Limites et écarts sémantiques connus

- **Nombres** : tout est en `xs:decimal` (`rust_decimal`). Saxon calcule en `xs:double`
  quand un nœud non typé entre dans une opération arithmétique. Le décimal est exact,
  ce qui peut en théorie changer un résultat au centime près. Aucun cas observé.
- **Erreurs dynamiques** : quand Saxon s'arrête sur une erreur XPath (`xs:decimal("abc")`,
  plusieurs nœuds passés à `normalize-space()`, date invalide), on ne s'arrête pas :
  la valeur invalide devient « vide » ou on prend le premier item. Seule divergence
  observée : dans un prédicat de contexte, Saxon traite l'erreur comme « la règle ne
  s'applique pas » (NL-R-003 sur une facture à adresse fournisseur dupliquée).
- **Ordre des nœuds** : les unions (`a | b`) et les axes `..` / `preceding::` sur
  plusieurs nœuds ne sont ni dédupliqués ni remis dans l'ordre du document. Sans effet
  sur les tests existentiels, mais `count()` pourrait différer sur un chemin exotique.
- Non supporté (fallback) : `instance of`, `treat as`, fonctions inline, maps/arrays,
  prédicats positionnels dynamiques, patterns abstraits non pré-traités (utiliser les
  `.sch` « preprocessed »).

## Sources des règles et fixtures

- `schematron/en16931_ubl.sch`, `tests/fixtures/examples/en-*` : CEN/TC 434
  [ConnectingEurope/eInvoicing-EN16931](https://github.com/ConnectingEurope/eInvoicing-EN16931) (EUPL 1.2).
- `schematron/peppol_en16931_ubl.sch`, autres exemples, `tests/fixtures/peppol-unit/` :
  [OpenPEPPOL/peppol-bis-invoice-3](https://github.com/OpenPEPPOL/peppol-bis-invoice-3).
