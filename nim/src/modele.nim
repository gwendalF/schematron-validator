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

  Regle* = object
    context*: string
    asserts*: seq[Assertion]

  Liaison* = object
    prefixe*, uri*: string

  Schematron* = object
    ns*: seq[Liaison]          ## les <ns prefix="cbc" uri="…"/>
    regles*: seq[Regle]

func nomLocal(nom: string): string =
  ## `sch:assert` -> `assert` : les fichiers utilisent ou non un préfixe.
  let i = nom.rfind(':')
  if i < 0: nom else: nom[i + 1 .. ^1]

proc lireSchematron*(xml, nomFichier: string): Schematron {.raises: [ValueError].} =
  ## Lecture en flux : on ne garde que <rule>, <assert> et <report>.
  ## Un XML mal formé lève `ValueError` ; à la compilation, cela devient une
  ## erreur de compilation qui cite le fichier, ce qu'on veut.
  var p: XmlParser
  try:
    p.open(newStringStream(xml), nomFichier)
  except CatchableError as e:
    raise newException(ValueError, nomFichier & " : " & e.msg)
  var cur: Assertion
  var dansAssertion = false
  var elemCourant = ""      # élément dont on lit les attributs
  var profondeur = 0          # sous-éléments (<value-of>, <name>…) dans le message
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
      elif nom == "rule":
        result.regles.add Regle()
      elif nom == "ns":
        result.ns.add Liaison()
      elif nom in ["assert", "report"] and result.regles.len > 0:
        cur = Assertion(genre: (if nom == "assert": gAssert else: gReport))
        dansAssertion = true
        profondeur = 0
    of xmlAttribute:
      if dansAssertion and profondeur == 0:
        case p.attrKey
        of "id": cur.id = p.attrValue
        of "flag": cur.flag = p.attrValue
        of "test": cur.test = p.attrValue
        else: discard
      elif not dansAssertion and elemCourant == "ns" and result.ns.len > 0:
        if p.attrKey == "prefix": result.ns[^1].prefixe = p.attrValue
        elif p.attrKey == "uri": result.ns[^1].uri = p.attrValue
      elif not dansAssertion and result.regles.len > 0 and p.attrKey == "context":
        result.regles[^1].context = p.attrValue
    of xmlCharData, xmlWhitespace, xmlCData:
      if dansAssertion: cur.message.add p.charData
    of xmlElementEnd:
      if dansAssertion:
        if profondeur > 0:
          dec profondeur
        else:
          cur.message = cur.message.splitWhitespace.join(" ")
          result.regles[^1].asserts.add cur
          dansAssertion = false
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
