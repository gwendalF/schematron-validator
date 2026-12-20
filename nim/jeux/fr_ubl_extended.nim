## France : EXTENDED-CTC-FR, UBL
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(frUblExtended, "../../schematron/france/UBL/EXTENDED-CTC-FR/schematron/EXTENDED-CTC-FR-UBL.sch")
