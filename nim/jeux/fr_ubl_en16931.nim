## France : EN16931, syntaxe UBL
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(frUblEn16931, "../../schematron/france/UBL/EN16931/schematron/EN16931-UBL-validation-preprocessed.sch")
