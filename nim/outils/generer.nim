## Première passe : exécute les macros du générateur UNE fois et écrit le code
## Nim obtenu dans genere/<jeu>.nim (un fichier par Schematron).
##
##   nim c -r outils/generer.nim        (depuis nim/)
##
## À relancer quand un .sch ou le générateur (src/) change ; le reste du code
## importe genere/*.nim comme du Nim ordinaire, sans exécuter de macro.
## tests/test_genere.nim vérifie que genere/ est à jour.
import std/[os, monotimes, times]
import ../src/generateur

const sources* = [
  ("en16931_ubl", sourceSchematron(en16931Ubl, "../../schematron/en16931_ubl.sch", "schematron/en16931_ubl.sch")),
  ("fr_cdar", sourceSchematron(frCdar, "../../schematron/france/CDAR/schematron/BR-FR-CDV-Schematron-CDAR.sch", "schematron/france/CDAR/schematron/BR-FR-CDV-Schematron-CDAR.sch")),
  ("fr_cdar_warning", sourceSchematron(frCdarWarning, "../../schematron/france/CDAR/schematron/BR-FR-CDV-Schematron-CDAR_WARNING.sch", "schematron/france/CDAR/schematron/BR-FR-CDV-Schematron-CDAR_WARNING.sch")),
  ("fr_cii_brfr", sourceSchematron(frCiiBrfr, "../../schematron/france/CII/EN16931/schematron/BR-FR-Flux2-Schematron-CII.sch", "schematron/france/CII/EN16931/schematron/BR-FR-Flux2-Schematron-CII.sch")),
  ("fr_cii_brfr_warning", sourceSchematron(frCiiBrfrWarning, "../../schematron/france/CII/EN16931/schematron/BR-FR-Flux2-Schematron-CII_WARNING.sch", "schematron/france/CII/EN16931/schematron/BR-FR-Flux2-Schematron-CII_WARNING.sch")),
  ("fr_cii_en16931", sourceSchematron(frCiiEn16931, "../../schematron/france/CII/EN16931/schematron/EN16931-CII-validation-preprocessed.sch", "schematron/france/CII/EN16931/schematron/EN16931-CII-validation-preprocessed.sch")),
  ("fr_cii_extended", sourceSchematron(frCiiExtended, "../../schematron/france/CII/EXTENDED-CTC-FR/schematron/EXTENDED-CTC-FR-CII.sch", "schematron/france/CII/EXTENDED-CTC-FR/schematron/EXTENDED-CTC-FR-CII.sch")),
  ("fr_flux10", sourceSchematron(frFlux10, "../../schematron/france/Flux10/Flux10.sch", "schematron/france/Flux10/Flux10.sch")),
  ("fr_fx_basicwl", sourceSchematron(frFxBasicwl, "../../schematron/france/Factur-X/BASICWL/schematron/FACTUR-X_BASIC-WL.sch", "schematron/france/Factur-X/BASICWL/schematron/FACTUR-X_BASIC-WL.sch")),
  ("fr_fx_en16931", sourceSchematron(frFxEn16931, "../../schematron/france/Factur-X/EN16931/schematron/FACTUR-X_EN16931.sch", "schematron/france/Factur-X/EN16931/schematron/FACTUR-X_EN16931.sch")),
  ("fr_fx_extended", sourceSchematron(frFxExtended, "../../schematron/france/Factur-X/EXTENDED/schematron/FACTUR-X_EXTENDED.sch", "schematron/france/Factur-X/EXTENDED/schematron/FACTUR-X_EXTENDED.sch")),
  ("fr_ubl_brfr", sourceSchematron(frUblBrfr, "../../schematron/france/UBL/EN16931/schematron/BR-FR-Flux2-Schematron-UBL.sch", "schematron/france/UBL/EN16931/schematron/BR-FR-Flux2-Schematron-UBL.sch")),
  ("fr_ubl_brfr_warning", sourceSchematron(frUblBrfrWarning, "../../schematron/france/UBL/EN16931/schematron/BR-FR-Flux2-Schematron-UBL_WARNING.sch", "schematron/france/UBL/EN16931/schematron/BR-FR-Flux2-Schematron-UBL_WARNING.sch")),
  ("fr_ubl_en16931", sourceSchematron(frUblEn16931, "../../schematron/france/UBL/EN16931/schematron/EN16931-UBL-validation-preprocessed.sch", "schematron/france/UBL/EN16931/schematron/EN16931-UBL-validation-preprocessed.sch")),
  ("fr_ubl_extended", sourceSchematron(frUblExtended, "../../schematron/france/UBL/EXTENDED-CTC-FR/schematron/EXTENDED-CTC-FR-UBL.sch", "schematron/france/UBL/EXTENDED-CTC-FR/schematron/EXTENDED-CTC-FR-UBL.sch")),
  ("peppol", sourceSchematron(peppol, "../../schematron/peppol_en16931_ubl.sch", "schematron/peppol_en16931_ubl.sch")),
  ("test_peppol", sourceSchematron(testPeppol, "../../schematron/test_peppol.sch", "schematron/test_peppol.sch")),
]

when isMainModule:
  let t0 = getMonoTime()
  let dossier = currentSourcePath().parentDir.parentDir / "genere"
  createDir(dossier)
  for (fichier, src) in sources:
    writeFile(dossier / fichier & ".nim", src)
    echo fichier, ".nim : ", src.len div 1024, " Ko"
  echo "écrit en ", (getMonoTime() - t0).inMilliseconds, " ms (la traduction a eu lieu à la compilation)"
