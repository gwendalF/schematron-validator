## France : règles BR-FR, CII (aussi Factur-X)
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(frCiiBrfr, "../../schematron/france/CII/EN16931/schematron/BR-FR-Flux2-Schematron-CII.sch")
