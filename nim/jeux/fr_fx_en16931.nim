## Factur-X EN16931
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(frFxEn16931, "../../schematron/france/Factur-X/EN16931/schematron/FACTUR-X_EN16931.sch")
