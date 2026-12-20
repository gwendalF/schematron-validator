## Le modèle d'un fichier Schematron, et sa lecture.
##
## C'est du Nim ordinaire, sans macro : on peut le tester et l'appeler à
## l'exécution, mais la macro de `generateur.nim` l'appelle aussi pendant la
## compilation, dans la VM de Nim. Toute la logique vit ici ; la macro ne fait
## que traduire le résultat en AST.

import std/[parsexml, streams, strutils]

type
  Genre* = enum
    gAssert = "assert"   ## erreur si `test` est faux
    gReport = "report"   ## erreur si `test` est vrai

  Assertion* = object
    genre*: Genre
    id*, flag*, test*, message*: string

  Variable* = object
    ## <let name="…" value="…"/> (ou <xsl:variable> avec select ou texte)
    nom*, valeur*: string
    texte*: string             ## contenu texte, si pas de select

  Regle* = object
    context*: string
    motif*: int                ## indice du <pattern> qui contient la règle
    lets*: seq[Variable]       ## variables locales à la règle
    asserts*: seq[Assertion]

  Liaison* = object
    prefixe*, uri*: string

  ParamFonction* = object
    nom*, typ*: string         ## typ : attribut as (« xs:string? »…), peut être vide

  FonctionXsl* = object
    ## <xsl:function> : des paramètres, des variables, un <xsl:sequence>.
    nom*, typ*: string
    params*: seq[ParamFonction]
    variables*: seq[Variable]
    corps*: string             ## select du <xsl:sequence>
    complexe*: bool            ## autre chose (xsl:choose, xsl:if…) : à écrire à la main

  Schematron* = object
    ns*: seq[Liaison]          ## les <ns prefix="cbc" uri="…"/>
    lets*: seq[Variable]       ## variables globales (schéma et patterns)
    nbMotifs*: int
    regles*: seq[Regle]
    fonctions*: seq[FonctionXsl]

func nomLocal(nom: string): string =
  ## `sch:assert` -> `assert` : les fichiers utilisent ou non un préfixe.
  let i = nom.rfind(':')
  if i < 0: nom else: nom[i + 1 .. ^1]

func poserAttribut(vs: var seq[Variable], k, v: string) =
  if vs.len > 0:
    if k == "name": vs[^1].nom = v
    elif k == "value": vs[^1].valeur = v

proc lireSchematron*(xml, nomFichier: string): Schematron {.raises: [ValueError].} =
  ## Lecture en flux de <ns>, <let>, <pattern>, <rule>, <assert> et <report>.
  ## Un XML mal formé lève `ValueError` ; à la compilation, cela devient une
  ## erreur de compilation qui cite le fichier, ce qu'on veut.
  var p: XmlParser
  try:
    p.open(newStringStream(xml), nomFichier)
  except CatchableError as e:
    raise newException(ValueError, nomFichier & " : " & e.msg)
  var cur: Assertion
  var dansAssertion = false
  var dansRegle = false
  var dansFonction = false
  var elemCourant = ""         # élément dont on lit les attributs
  var profondeur = 0           # sous-éléments (<value-of>, <name>…) dans le message
  while true:
    try:
      p.next()
    except CatchableError as e:
      raise newException(ValueError, nomFichier & " : " & e.msg)
    case p.kind
    of xmlElementOpen, xmlElementStart:
      let nom = nomLocal(p.elementName)
      elemCourant = nom
      if dansAssertion:
        inc profondeur
      elif dansFonction:
        case nom
        of "param": result.fonctions[^1].params.add ParamFonction()
        of "variable": result.fonctions[^1].variables.add Variable()
        of "sequence": discard
        else: result.fonctions[^1].complexe = true
      else:
        case nom
        of "function":
          result.fonctions.add FonctionXsl()
          dansFonction = true
        of "pattern": inc result.nbMotifs
        of "rule":
          result.regles.add Regle(motif: max(0, result.nbMotifs - 1))
          dansRegle = true
        of "ns": result.ns.add Liaison()
        of "let":
          if dansRegle and result.regles.len > 0: result.regles[^1].lets.add Variable()
          else: result.lets.add Variable()
        of "assert", "report":
          if result.regles.len > 0:
            cur = Assertion(genre: (if nom == "assert": gAssert else: gReport))
            dansAssertion = true
            profondeur = 0
        else: discard
    of xmlAttribute:
      let (k, v) = (p.attrKey, p.attrValue)
      if dansFonction and not dansAssertion:
        case elemCourant
        of "function":
          if k == "name": result.fonctions[^1].nom = v
          elif k == "as": result.fonctions[^1].typ = v
        of "param":
          if k == "name": result.fonctions[^1].params[^1].nom = v
          elif k == "as": result.fonctions[^1].params[^1].typ = v
        of "variable":
          if k == "name": result.fonctions[^1].variables[^1].nom = v
          elif k == "select": result.fonctions[^1].variables[^1].valeur = v
        of "sequence":
          if k == "select": result.fonctions[^1].corps = v
        else: discard
      elif dansAssertion:
        if profondeur == 0:
          case k
          of "id": cur.id = v
          of "flag": cur.flag = v
          of "test": cur.test = v
          else: discard
      else:
        case elemCourant
        of "ns":
          if result.ns.len > 0:
            if k == "prefix": result.ns[^1].prefixe = v
            elif k == "uri": result.ns[^1].uri = v
        of "let":
          # pas de pointeur ici : la VM de compilation les gère mal
          if dansRegle and result.regles.len > 0:
            result.regles[^1].lets.poserAttribut(k, v)
          else:
            result.lets.poserAttribut(k, v)
        of "rule":
          if k == "context" and result.regles.len > 0: result.regles[^1].context = v
        else: discard
    of xmlCharData, xmlWhitespace, xmlCData:
      if dansAssertion: cur.message.add p.charData
      elif dansFonction and elemCourant == "variable" and result.fonctions[^1].variables.len > 0:
        # <xsl:variable name="x">texte</xsl:variable> : une chaîne littérale
        result.fonctions[^1].variables[^1].texte.add p.charData
    of xmlElementEnd:
      let nom = nomLocal(p.elementName)
      if dansAssertion:
        if profondeur > 0:
          dec profondeur
        else:
          cur.message = cur.message.splitWhitespace.join(" ")
          result.regles[^1].asserts.add cur
          dansAssertion = false
      elif nom == "rule":
        dansRegle = false
      elif nom == "function":
        dansFonction = false
    of xmlError:
      raise newException(ValueError, p.errorMsg)
    of xmlEof:
      break
    else:
      discard
  # `close` peut lever IOError ou OSError (fermeture du stream) : on n'a plus rien à
  # lire, on l'ignore ici pour que la signature reste honnête.
  try: p.close()
  except IOError, OSError: discard
