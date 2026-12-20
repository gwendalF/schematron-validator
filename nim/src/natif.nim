## Tout ce qui est écrit à la main, en un seul endroit.
##
## Quand le générateur ne sait pas traduire quelque chose, on l'écrit ici en
## Nim, et on le déclare dans le registre correspondant :
##
## 1. `AssertionsNatives` : remplace le test XPath d'UNE assertion. La proc
##    reçoit le document, l'interner et le nœud contexte de la règle, et
##    renvoie la valeur du test (true = l'assert est respecté ; pour un
##    report, true = l'erreur est signalée, comme en Schematron).
##    Elle prend le pas sur la traduction automatique, même si celle-ci
##    réussit : c'est aussi le moyen de corriger une traduction.
##
## 2. `MotifsNatifs` : remplace le motif (attribut `context`) d'une règle dont
##    le XPath n'est pas traduit. La proc dit si l'élément n correspond.
##
## 3. `FonctionsNatives` : remplace une fonction XSLT du Schematron
##    (`u:gln`, `custom:…`) partout où elle est appelée.
##
## Le registre est lu par la macro à la compilation ; une entrée qui ne
## correspond à rien est signalée (alerte de compilation), pas ignorée.
## Toutes les procs : `{.raises: [].}`.

import std/strutils
import rt

type
  AssertionNative* = object
    jeu*: string        ## nom du jeu (« peppol », « frUblBrfr »…), ou "*" pour tous
    id*: string         ## id de l'assertion
    procNim*: string    ## proc (d: Doc, noms: Interner, c: Item): bool

  MotifNatif* = object
    jeu*, contexte*: string   ## contexte : la chaîne exacte de l'attribut context
    procNim*: string          ## proc (d: Doc, noms: Interner, n: Idx): bool

  FonctionNative* = object
    nom*: string              ## nom XSLT : « u:gln »
    procNim*: string
    params*: seq[string]      ## types : "chaine", "decimal", "bool", "noeuds"
    retour*: string

const
  AssertionsNatives* = [
    AssertionNative(jeu: "peppol", id: "PEPPOL-COMMON-R049", procNim: "peppolCommonR049"),
  ]

  MotifsNatifs*: array[0, MotifNatif] = []

  FonctionsNatives* = [
    FonctionNative(nom: "u:gln", procNim: "verifGln", params: @["chaine"], retour: "bool"),
    FonctionNative(nom: "u:mod11", procNim: "verifMod11", params: @["chaine"], retour: "bool"),
    FonctionNative(nom: "u:mod97-0208", procNim: "verifMod97Be", params: @["chaine"], retour: "bool"),
    FonctionNative(nom: "u:abn", procNim: "verifAbn", params: @["chaine"], retour: "bool"),
    FonctionNative(nom: "u:checkSEOrgnr", procNim: "verifOrgnrSuedois", params: @["chaine"], retour: "bool"),
    # récursive en XSLT (le générateur refuse la récursion) : voir sommePiva
    FonctionNative(nom: "u:addPIVA", procNim: "sommePiva", params: @["chaine", "decimal"], retour: "decimal"),
    # xsl:choose imbriqués en XSLT : voir verifMatriculeLux
    FonctionNative(nom: "u:check-lux-0240", procNim: "verifMatriculeLux", params: @["chaine"], retour: "bool"),
  ]

# --- Aides pour écrire une assertion native -----------------------------------

const
  Cbc* = "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"
  Cac* = "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"

proc enfants*(d: Doc, noms: Interner, depuis: seq[Item], uri, local: string): seq[Item] {.raises: [].} =
  ## Les enfants {uri}local : `enfants(d, noms, @[c], Cac, "PartyIdentification")`.
  let s = noms.chercher(clark(uri, local))
  if s == SymAucun: @[] else: enfantsNom(d, depuis, s)

proc texte*(d: Doc, items: seq[Item]): string {.raises: [].} =
  ## Valeur textuelle du premier nœud (ou "").
  premiereChaine(d, items)

proc attribut*(d: Doc, noms: Interner, items: seq[Item], nom: string): string {.raises: [].} =
  ## Valeur de l'attribut sans espace de noms `nom` du premier nœud.
  let s = noms.chercher(nom)
  if s == SymAucun: "" else: premiereChaine(d, attributsNom(d, items, s))

# --- Assertions natives ---------------------------------------------------------

func verifOrgnrSuedois*(v: string): bool {.raises: [].} =
  ## u:checkSEOrgnr : numéro d'organisation suédois, clé de Luhn (le XSLT
  ## d'origine utilise xsl:choose, hors du sous-ensemble traduit).
  if v.len == 0: return false
  var somme = 0
  for k, ch in v:
    if ch notin {'0'..'9'}: return false
    var x = (ord(ch) - ord('0')) * (if (v.len - 1 - k) mod 2 == 1: 2 else: 1)
    if x > 9: x -= 9
    somme += x
  somme mod 10 == 0

proc peppolCommonR049*(d: Doc, noms: Interner, c: Item): bool {.raises: [].} =
  ## PEPPOL-COMMON-R049 (contexte : identifiant avec schemeID = 0007) :
  ## exemple d'assertion native. Même sens que le XPath d'origine :
  ## 10 caractères, numériques, clé de Luhn.
  let v = normaliserEspaces(chaineDe(d, c))
  v.len == 10 and verifOrgnrSuedois(v)

# --- Fonctions XSLT natives -----------------------------------------------------

proc sommePiva*(arg: string, pari: Dec): Dec {.raises: [].} =
  ## u:addPIVA (partita IVA italienne), fonction RÉCURSIVE dans le
  ## Schematron Peppol, que le générateur ne traduit donc pas. Même
  ## définition, chiffre par chiffre : un chiffre sur deux est remplacé par
  ## '0246813579'[chiffre] (le double ramené à un chiffre), puis on additionne.
  ##   <variable name="tappo" select="if (not($arg castable as xs:integer)) then 0 else 1"/>
  ##   … $mapper + u:addPIVA(substring($arg, 2), 1 - $pari)
  # « castable as xs:integer » : signe facultatif puis chiffres (« 1.0 » ne l'est pas)
  let t = arg.strip
  var k = (if t.len > 0 and t[0] in {'+', '-'}: 1 else: 0)
  if k >= t.len: return decimalDe(0)                          # tappo = 0 : fin
  for j in k ..< t.len:
    if t[j] notin {'0'..'9'}: return decimalDe(0)
  let c = arg.strip[0]
  if c notin {'0'..'9'}:
    erreurXPath = true            # xs:integer('-') : erreur dynamique, comme Saxon
    return decimalDe(0)
  let chiffre = ord(c) - ord('0')
  let valeur = (if pari == decimalDe(1): ord("0246813579"[chiffre]) - ord('0') else: chiffre)
  decimalDe(valeur) + sommePiva(arg.strip[1 .. ^1], (if pari == decimalDe(0): decimalDe(1) else: decimalDe(0)))

proc verifMatriculeLux*(val: string): bool {.raises: [].} =
  ## u:check-lux-0240 (matricule luxembourgeois, 11 chiffres), écrite en
  ## XSLT avec des xsl:choose imbriqués. Clé modulo 11 sur les 10 premiers
  ## chiffres, poids 5 4 3 2 7 6 5 4 3 2 ; type 24 : deux clés possibles.
  if val.len != 11: return false
  for ch in val:
    if ch notin {'0'..'9'}: return false
  let d = proc (k: int): int = ord(val[k]) - ord('0')
  let typecode = d(4) * 10 + d(5)
  if typecode < 20 or typecode > 99: return false
  const poids = [5, 4, 3, 2, 7, 6, 5, 4, 3, 2]
  var somme = 0
  for k in 0 .. 9: somme += d(k) * poids[k]
  let reste = somme mod 11
  let cle11 = (if reste == 0: 0 else: 11 - reste)
  let cle12 = (if reste == 0: 1 elif reste == 1: 0 else: 12 - reste)
  if typecode == 24: d(10) == cle11 or d(10) == cle12
  else: d(10) == cle11

{.push raises: [].}

func chiffres(s: string): seq[int] =
  ## Chiffres de s, ou @[] si s contient autre chose.
  for c in s:
    if c notin {'0'..'9'}: return @[]
    result.add ord(c) - ord('0')

func verifGln*(val: string): bool =
  ## u:gln : clé GS1 (poids 3 et 1 depuis la droite, hors clé).
  let d = chiffres(val)
  if d.len < 2: return false
  var somme = 0
  for i in 0 ..< d.len - 1:                  # i = 0 : chiffre juste avant la clé
    let chiffre = d[d.len - 2 - i]
    somme += chiffre * (if (i + 1) mod 2 == 1: 3 else: 1)
  (10 - somme mod 10) mod 10 == d[^1]

func verifMod11*(val: string): bool =
  ## u:mod11 : poids 2..7 depuis la droite, hors clé ; valeur > 0.
  let d = chiffres(val)
  if d.len < 2: return false
  var nul = true
  for x in d:
    if x != 0: nul = false
  if nul: return false
  var somme = 0
  for i in 0 ..< d.len - 1:
    somme += d[d.len - 2 - i] * ((i mod 6) + 2)
  (11 - somme mod 11) mod 11 == d[^1]

func verifMod97Be*(val: string): bool =
  ## u:mod97-0208 : numéro d'entreprise belge, 97 - (8 premiers mod 97) = 2 derniers.
  if val.len < 10: return false
  let d = chiffres(val[0 .. 9])
  if d.len != 10: return false
  var n = 0
  for k in 0 .. 7: n = n * 10 + d[k]
  97 - n mod 97 == d[8] * 10 + d[9]

func verifAbn*(val: string): bool =
  ## u:abn : numéro australien (11 chiffres, poids 10,1,3,…,19 ; premier - 1).
  if val.len < 11: return false
  let d = chiffres(val[0 .. 10])            # le XSLT ne lit que les 11 premiers
  if d.len != 11: return false
  const poids = [10, 1, 3, 5, 7, 9, 11, 13, 15, 17, 19]
  var somme = (d[0] - 1) * poids[0]
  for k in 1 .. 10: somme += d[k] * poids[k]
  somme mod 89 == 0


{.pop.}
