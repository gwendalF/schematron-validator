## Peppol BIS Billing 3
## Un module par jeu de règles : un fichier C à part, compilé en parallèle
## des autres et recompilé seulement s'il change.
import ../src/generateur
export generateur

validateurSchematron(peppol, "../../schematron/peppol_en16931_ubl.sch")
