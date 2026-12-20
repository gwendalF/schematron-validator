## France : EN16931, syntaxe CII
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(frCiiEn16931, "../../schematron/france/CII/EN16931/schematron/EN16931-CII-validation-preprocessed.sch")
