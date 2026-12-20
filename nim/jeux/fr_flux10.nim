## France : flux 10
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(frFlux10, "../../schematron/france/Flux10/Flux10.sch")
