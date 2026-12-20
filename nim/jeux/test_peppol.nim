## Exemple de 8 règles (tests)
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(testPeppol, "../../schematron/test_peppol.sch")
