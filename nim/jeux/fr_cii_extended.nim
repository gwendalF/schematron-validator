## France : EXTENDED-CTC-FR, CII
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(frCiiExtended, "../../schematron/france/CII/EXTENDED-CTC-FR/schematron/EXTENDED-CTC-FR-CII.sch")
