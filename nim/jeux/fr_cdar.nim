## France : statuts de cycle de vie (CDAR)
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(frCdar, "../../schematron/france/CDAR/schematron/BR-FR-CDV-Schematron-CDAR.sch")
