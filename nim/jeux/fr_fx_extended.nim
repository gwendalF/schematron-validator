## Factur-X EXTENDED
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(frFxExtended, "../../schematron/france/Factur-X/EXTENDED/schematron/FACTUR-X_EXTENDED.sch")
