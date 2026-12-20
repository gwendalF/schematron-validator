## Tous les jeux de règles, en code généré à l'avance (genere/, voir
## outils/generer.nim). Tous les jeux de règles. `-d:sansFrance` laisse de côté les 14 jeux
## France (les plus longs à compiler).
import test_peppol, peppol, en16931_ubl
export test_peppol, peppol, en16931_ubl
when not defined(sansFrance):
  import fr_cdar, fr_cdar_warning, fr_cii_brfr, fr_cii_brfr_warning, fr_cii_en16931, fr_cii_extended, fr_fx_basicwl, fr_fx_en16931, fr_fx_extended, fr_flux10, fr_ubl_brfr, fr_ubl_brfr_warning, fr_ubl_en16931, fr_ubl_extended
  export fr_cdar, fr_cdar_warning, fr_cii_brfr, fr_cii_brfr_warning, fr_cii_en16931, fr_cii_extended, fr_fx_basicwl, fr_fx_en16931, fr_fx_extended, fr_flux10, fr_ubl_brfr, fr_ubl_brfr_warning, fr_ubl_en16931, fr_ubl_extended

proc tousLesJeux*(): seq[Jeu] =
  result = @[testPeppolJeu, peppolJeu, en16931UblJeu]
  when not defined(sansFrance):
    result.add [frCdarJeu, frCdarWarningJeu, frCiiBrfrJeu, frCiiBrfrWarningJeu, frCiiEn16931Jeu, frCiiExtendedJeu, frFxBasicwlJeu, frFxEn16931Jeu, frFxExtendedJeu, frFlux10Jeu, frUblBrfrJeu, frUblBrfrWarningJeu, frUblEn16931Jeu, frUblExtendedJeu]
