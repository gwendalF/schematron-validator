## France : CDAR, avertissements
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(frCdarWarning, "../../schematron/france/CDAR/schematron/BR-FR-CDV-Schematron-CDAR_WARNING.sch")
