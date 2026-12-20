## Factur-X BASIC WL
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(frFxBasicwl, "../../schematron/france/Factur-X/BASICWL/schematron/FACTUR-X_BASIC-WL.sch")
