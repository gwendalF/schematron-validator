## CEN EN16931, syntaxe UBL
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(en16931Ubl, "../../schematron/en16931_ubl.sch")
