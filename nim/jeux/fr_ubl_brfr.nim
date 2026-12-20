## France : règles BR-FR, UBL
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(frUblBrfr, "../../schematron/france/UBL/EN16931/schematron/BR-FR-Flux2-Schematron-UBL.sch")
