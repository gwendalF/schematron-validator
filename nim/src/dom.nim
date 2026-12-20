## DOM compact : tout le document tient dans trois tableaux plats.
##
##   noeuds : un `Noeud` par élément, liés par indices (parent, premier
##            enfant, frère suivant) plutôt que par pointeurs ;
##   attrs  : les attributs, rangés à la suite pour chaque élément ;
##   texte  : un seul buffer pour tous les textes et valeurs d'attributs.
##
## Peu d'allocations, bonne localité mémoire, et un `Sym` par nom : c'est la
## base sur laquelle le code généré (étape 3) fera ses parcours.

import std/[parsexml, streams]
import interning

type
  Idx* = int32
  Plage* = object
    debut*, fin*: int32          ## [debut, fin) dans `texte`

  Noeud* = object
    nom*: Sym
    brut*: Sym                   ## nom tel qu'écrit (« cbc:ID »), pour name()
    parent*, premierEnfant*, dernierEnfant*, frereSuivant*: Idx   ## -1 = aucun
    attrsDebut*, attrsFin*: int32
    texte*: Plage                ## texte direct (concaténé) de l'élément

  Attr* = object
    nom*: Sym
    valeur*: Plage

  Doc* = object
    noeuds*: seq[Noeud]
    attrs*: seq[Attr]
    texte*: string

  ## Variante d'objet : soit un document, soit une erreur. Pas d'exception.
  Chargement* = object
    case ok*: bool
    of true: doc*: Doc
    of false: erreur*: string

const Aucun*: Idx = -1
const UriXmlns = "http://www.w3.org/2000/xmlns/"
const UriXml = "http://www.w3.org/XML/1998/namespace"

func racine*(d: Doc): Idx = (if d.noeuds.len > 0: 0 else: Aucun)

func texteDe*(d: Doc, p: Plage): string =
  if p.debut >= 0 and p.fin <= d.texte.len and p.debut < p.fin:
    d.texte[p.debut ..< p.fin]
  else: ""

iterator enfants*(d: Doc, n: Idx): Idx =
  if n >= 0 and n < d.noeuds.len:
    var e = d.noeuds[n].premierEnfant
    while e != Aucun:
      yield e
      e = d.noeuds[e].frereSuivant

# --- Lecture ------------------------------------------------------------

type
  Liaison = object
    prefixe, uri: string
  AttrBrut = object
    cle, valeur: string
  Lecteur = object
    ## État de la lecture, isolé pour que `charger` reste lisible.
    doc: Doc
    pile: seq[Idx]               ## éléments ouverts
    nomsBruts: seq[string]       ## leurs noms tels qu'écrits, pour vérifier </…>
    portees: seq[int]            ## nb de liaisons xmlns ajoutées par élément
    liaisons: seq[Liaison]
    enAttente: string            ## nom brut de l'élément dont on lit les attributs
    attrsBruts: seq[AttrBrut]

func separer(q: string): (string, string) =
  for i, c in q:
    if c == ':': return (q[0 ..< i], q[i + 1 .. ^1])
  ("", q)

func resoudre(l: Lecteur, prefixe: string): (bool, string) =
  if prefixe == "xml": return (true, UriXml)
  for i in countdown(l.liaisons.high, 0):
    if l.liaisons[i].prefixe == prefixe: return (true, l.liaisons[i].uri)
  (prefixe.len == 0, "")         # pas de xmlns par défaut : aucun espace

proc ajouterTexte(l: var Lecteur, s: string) =
  if l.pile.len == 0 or s.len == 0: return
  let n = l.pile[^1]
  var t = l.doc.noeuds[n].texte
  if t.fin != l.doc.texte.len.int32 or t.debut == t.fin:
    # le texte de ce nœud n'est pas en fin de buffer : on le recopie à la fin
    let ancien = l.doc.texteDe(t)
    t.debut = l.doc.texte.len.int32
    l.doc.texte.add ancien
  l.doc.texte.add s
  t.fin = l.doc.texte.len.int32
  l.doc.noeuds[n].texte = t

proc ouvrir(l: var Lecteur, brut: string, noms: var Interner): string =
  ## Crée l'élément une fois tous ses attributs lus. Renvoie "" ou une erreur.
  var ajoutees = 0
  for a in l.attrsBruts:
    if a.cle == "xmlns":
      l.liaisons.add Liaison(prefixe: "", uri: a.valeur); inc ajoutees
    elif a.cle.len > 6 and a.cle[0 .. 5] == "xmlns:":
      l.liaisons.add Liaison(prefixe: a.cle[6 .. ^1], uri: a.valeur); inc ajoutees
  let (pfx, local) = separer(brut)
  let (trouve, uri) = l.resoudre(pfx)
  if not trouve: return "préfixe non déclaré : " & brut
  let parent = (if l.pile.len > 0: l.pile[^1] else: Aucun)
  if parent == Aucun and l.doc.noeuds.len > 0:
    return "plusieurs éléments racine"
  let n = l.doc.noeuds.len.int32
  var noeud = Noeud(nom: noms.intern(clark(uri, local)), brut: noms.intern(brut), parent: parent,
                    premierEnfant: Aucun, dernierEnfant: Aucun, frereSuivant: Aucun,
                    attrsDebut: l.doc.attrs.len.int32)
  for a in l.attrsBruts:
    if a.cle == "xmlns" or (a.cle.len > 6 and a.cle[0 .. 5] == "xmlns:"):
      continue                   # les déclarations ne sont pas des attributs XPath
    let (apfx, alocal) = separer(a.cle)
    # un attribut sans préfixe n'est dans AUCUN espace de noms (règle XML)
    let (atrouve, auri) = (if apfx.len == 0: (true, "") else: l.resoudre(apfx))
    if not atrouve: return "préfixe non déclaré : " & a.cle
    if auri == UriXmlns: continue
    let nomAttr = noms.intern(clark(auri, alocal))
    for k in noeud.attrsDebut ..< l.doc.attrs.len.int32:
      if l.doc.attrs[k].nom == nomAttr: return "attribut en double : " & a.cle
    let debut = l.doc.texte.len.int32
    l.doc.texte.add a.valeur
    l.doc.attrs.add Attr(nom: nomAttr,
                         valeur: Plage(debut: debut, fin: l.doc.texte.len.int32))
  noeud.attrsFin = l.doc.attrs.len.int32
  l.doc.noeuds.add noeud
  if parent != Aucun:
    let dernier = l.doc.noeuds[parent].dernierEnfant
    if dernier == Aucun: l.doc.noeuds[parent].premierEnfant = n
    else: l.doc.noeuds[dernier].frereSuivant = n
    l.doc.noeuds[parent].dernierEnfant = n
  l.pile.add n
  l.nomsBruts.add brut
  l.portees.add ajoutees
  l.attrsBruts.setLen 0
  ""

proc fermer(l: var Lecteur, brut: string): string =
  ## Ferme l'élément courant ; "" ou une erreur si la balise ne correspond pas.
  if l.pile.len == 0: return "balise fermante orpheline : " & brut
  if l.nomsBruts[^1] != brut:
    return "balise </" & brut & "> au lieu de </" & l.nomsBruts[^1] & ">"
  l.pile.setLen(l.pile.len - 1)
  l.nomsBruts.setLen(l.nomsBruts.len - 1)
  if l.portees.len > 0:
    l.liaisons.setLen(max(0, l.liaisons.len - l.portees[^1]))
    l.portees.setLen(l.portees.len - 1)
  ""

proc chargerDoc*(xml: string, noms: var Interner): Chargement {.raises: [].} =
  ## Lit un document. Ne lève jamais : les erreurs sont dans `Chargement`.
  var l: Lecteur
  var p: XmlParser
  try:
    p.open(newStringStream(xml), "document")
  except CatchableError as e:
    return Chargement(ok: false, erreur: e.msg)
  var erreur = ""
  try:
    while erreur.len == 0:
      p.next()
      case p.kind
      of xmlElementStart:
        l.attrsBruts.setLen 0
        erreur = l.ouvrir(p.elementName, noms)
      of xmlElementOpen:
        l.enAttente = p.elementName
        l.attrsBruts.setLen 0
      of xmlAttribute:
        l.attrsBruts.add AttrBrut(cle: p.attrKey, valeur: p.attrValue)
      of xmlElementClose:
        erreur = l.ouvrir(l.enAttente, noms)
      of xmlElementEnd:
        erreur = l.fermer(p.elementName)
      of xmlCharData, xmlCData, xmlWhitespace:
        # on garde aussi les blancs : string-length() et compagnie en dépendent
        l.ajouterTexte(p.charData)
      of xmlEntity:
        erreur = "entité inconnue : &" & p.entityName & ";"
      of xmlError:
        erreur = p.errorMsg
      of xmlEof:
        break
      else:
        discard                  # commentaires, PI, DOCTYPE
  except CatchableError as e:
    erreur = e.msg
  try: p.close()
  except CatchableError: discard
  if erreur.len == 0 and l.pile.len > 0: erreur = "fin de document : élément non fermé"
  if erreur.len == 0 and l.doc.noeuds.len == 0: erreur = "document vide"
  if erreur.len > 0: Chargement(ok: false, erreur: erreur)
  else: Chargement(ok: true, doc: move l.doc)
