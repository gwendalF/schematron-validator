## DOM compact : tout le document tient dans trois tableaux plats.
##
##   noeuds : un `Noeud` par élément, liés par indices (parent, premier
##            enfant, frère suivant) plutôt que par pointeurs ;
##   attrs  : les attributs, rangés à la suite pour chaque élément ;
##   texte  : un seul buffer pour tous les textes et valeurs d'attributs.
##
## Peu d'allocations, bonne localité mémoire, et un `Sym` par nom : c'est la
## base sur laquelle le code généré (étape 3) fera ses parcours.

import std/strutils
import interning

type
  Idx* = int32
  Plage* = object
    debut*, fin*: int32          ## [debut, fin) dans `texte`

  Noeud* = object
    nom*: Sym
    brut*: Sym                   ## nom tel qu'écrit (« cbc:ID »), pour name()
    parent*, premierEnfant*, dernierEnfant*, frereSuivant*: Idx   ## -1 = aucun
    fin*: Idx                    ## fin du sous-arbre : descendants = ]n, fin[
    suivantMemeNom*: Idx         ## élément suivant de même nom (ordre du document)
    attrsDebut*, attrsFin*: int32
    texte*: Plage                ## texte direct (concaténé) de l'élément

  Attr* = object
    nom*: Sym
    valeur*: Plage

  Doc* = object
    noeuds*: seq[Noeud]
    premierParNom*: seq[Idx]     ## Sym -> premier élément de ce nom (pour //x)
    dernierParNom: seq[Idx]
    attrs*: seq[Attr]
    texte*: string

  ## Variante d'objet : soit un document, soit une erreur. Pas d'exception.
  Chargement* = object
    case ok*: bool
    of true: doc*: Doc
    of false: erreur*: string

const Aucun*: Idx = -1
# --- Lecture ------------------------------------------------------------
#
# Lecteur XML écrit pour ce DOM : il lit la chaîne d'entrée une seule fois et
# remplit directement les tableaux, sans flux ni événements. Chaque accès à
# l'entrée est borné : une entrée tronquée ou malformée donne une erreur.

type
  Liaison = object
    prefixe, uri: string
  AttrBrut = object
    cle: string
    cleDebut, cleFin: int        ## nom : [cleDebut, cleFin[ dans l'entrée
    debut, fin: int              ## valeur : [debut, fin[ dans l'entrée
    entites: bool                ## contient des & à décoder
  Lecteur = object
    src: string
    i: int
    doc: Doc
    pile: seq[Idx]               ## éléments ouverts
    nomsBruts: seq[(int, int)]   ## où sont écrits leurs noms, pour vérifier </…>
    portees: seq[int]            ## nb de liaisons xmlns ajoutées par élément
    liaisons: seq[Liaison]
    attrs: seq[AttrBrut]
    cache: array[256, EntreeCache]     ## nom brut -> (nom résolu, nom brut)
    cacheAttrs: array[64, EntreeCache] ## nom d'attribut brut -> (nom résolu, _)
    erreur: string

  EntreeCache = object
    ## Petite table à adressage direct : on compare des tranches de l'entrée,
    ## sans allouer de chaîne pour chaque nom lu.
    brut: string
    noms: (Sym, Sym)

const UriXmlns = "http://www.w3.org/2000/xmlns/"
const UriXml = "http://www.w3.org/XML/1998/namespace"
const Blancs = {' ', '\t', '\n', '\r'}
const DebutNom = {'a'..'z', 'A'..'Z', '_', ':', '\x80'..'\xFF'}
const CarNom = DebutNom + {'0'..'9', '-', '.'}

proc ajouterTranche*(r: var string, s: string, debut, fin: int) {.inline.} =
  ## r.add s[debut ..< fin], sans chaîne intermédiaire (bornes vérifiées).
  if debut < 0 or fin > s.len or fin <= debut: return
  let avant = r.len
  r.setLen(avant + fin - debut)
  copyMem(addr r[avant], unsafeAddr s[debut], fin - debut)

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

func separer(q: string): (string, string) =
  for i, c in q:
    if c == ':': return (q[0 ..< i], q[i + 1 .. ^1])
  ("", q)

func resoudre(l: Lecteur, prefixe: string): (bool, string) =
  if prefixe == "xml": return (true, UriXml)
  for i in countdown(l.liaisons.high, 0):
    if l.liaisons[i].prefixe == prefixe: return (true, l.liaisons[i].uri)
  (prefixe.len == 0, "")         # pas de xmlns par défaut : aucun espace

proc echouer(l: var Lecteur, msg: string) =
  if l.erreur.len == 0: l.erreur = msg & " (octet " & $l.i & ")"

func fini(l: Lecteur): bool = l.i >= l.src.len or l.erreur.len > 0

proc commencePar(l: Lecteur, motif: string): bool =
  l.i + motif.len <= l.src.len and l.src.toOpenArray(l.i, l.i + motif.len - 1) == motif

proc sauterJusqua(l: var Lecteur, motif: string) =
  ## Avance après la prochaine occurrence de motif ; erreur si absent.
  let k = l.src.find(motif, l.i)
  if k < 0:
    l.echouer("« " & motif & " » attendu avant la fin")
    l.i = l.src.len
  else:
    l.i = k + motif.len

proc lirePlageNom(l: var Lecteur): (int, int) =
  ## [debut, fin[ du nom qui commence en l.i.
  let debut = l.i
  if l.i < l.src.len and l.src[l.i] in DebutNom:
    inc l.i
    while l.i < l.src.len and l.src[l.i] in CarNom: inc l.i
  if l.i == debut: l.echouer("nom attendu")
  (debut, l.i)

proc lireNom(l: var Lecteur): string =
  let (a, b) = l.lirePlageNom()
  l.src[a ..< b]

func memeTranche(l: Lecteur, a, b: int, s: string): bool =
  if b - a != s.len: return false
  for k in 0 ..< s.len:
    if l.src[a + k] != s[k]: return false
  true

func hacher(l: Lecteur, a, b: int): int =
  var h = 2166136261'u32               # FNV-1a
  for k in a ..< b:
    h = (h xor uint32(ord(l.src[k]))) * 16777619'u32
  int(h and 255)

proc viderCache(l: var Lecteur) =
  for e in l.cache.mitems: e.brut.setLen 0
  for e in l.cacheAttrs.mitems: e.brut.setLen 0

proc sauterBlancs(l: var Lecteur) =
  while l.i < l.src.len and l.src[l.i] in Blancs: inc l.i

proc ajouterUtf8(r: var string, cp: int) =
  if cp < 0x80: r.add char(cp)
  elif cp < 0x800:
    r.add char(0xC0 or (cp shr 6)); r.add char(0x80 or (cp and 0x3F))
  elif cp < 0x10000:
    r.add char(0xE0 or (cp shr 12)); r.add char(0x80 or ((cp shr 6) and 0x3F))
    r.add char(0x80 or (cp and 0x3F))
  else:
    r.add char(0xF0 or (cp shr 18)); r.add char(0x80 or ((cp shr 12) and 0x3F))
    r.add char(0x80 or ((cp shr 6) and 0x3F)); r.add char(0x80 or (cp and 0x3F))

proc decoder(l: var Lecteur, debut, fin: int, r: var string) =
  ## Copie src[debut, fin[ dans r en remplaçant les entités.
  var k = debut
  while k < fin:
    let c = l.src[k]
    if c != '&':
      r.add c; inc k; continue
    let pv = l.src.find(';', k)
    if pv < 0 or pv >= fin or pv - k > 12:
      l.echouer("entité mal formée"); return
    let nom = l.src[k + 1 ..< pv]
    case nom
    of "lt": r.add '<'
    of "gt": r.add '>'
    of "amp": r.add '&'
    of "quot": r.add '"'
    of "apos": r.add '\''
    else:
      if nom.len >= 2 and nom[0] == '#':
        var cp = 0
        let hexa = nom[1] in {'x', 'X'}
        let chiffres = (if hexa: nom[2 .. ^1] else: nom[1 .. ^1])
        if chiffres.len == 0 or chiffres.len > 7: (l.echouer("référence de caractère invalide"); return)
        for ch in chiffres:
          let v = (if ch in {'0'..'9'}: ord(ch) - ord('0')
                   elif hexa and ch in {'a'..'f'}: ord(ch) - ord('a') + 10
                   elif hexa and ch in {'A'..'F'}: ord(ch) - ord('A') + 10
                   else: -1)
          if v < 0: (l.echouer("référence de caractère invalide"); return)
          cp = cp * (if hexa: 16 else: 10) + v
        if cp == 0 or cp > 0x10FFFF: (l.echouer("référence de caractère invalide"); return)
        r.ajouterUtf8(cp)
      else:
        l.echouer("entité inconnue : &" & nom & ";"); return
    k = pv + 1

proc ajouterTexte(l: var Lecteur, debut, fin: int, entites: bool) =
  if l.pile.len == 0:
    for k in debut ..< fin:
      if l.src[k] notin Blancs: (l.echouer("texte hors de l'élément racine"); return)
    return
  if fin <= debut: return
  let n = l.pile[^1]
  if l.doc.noeuds[n].premierEnfant != Aucun:
    # blancs entre deux enfants (indentation) : ignorés, sinon il faudrait
    # recopier le texte du conteneur à chaque fois
    var blanc = true
    for k in debut ..< fin:
      if l.src[k] notin Blancs: (blanc = false; break)
    if blanc: return
  var t = l.doc.noeuds[n].texte
  if t.fin != l.doc.texte.len.int32 or t.debut == t.fin:
    # le texte de ce nœud n'est pas en fin de buffer : on le recopie à la fin
    let ancien = l.doc.texteDe(t)
    t.debut = l.doc.texte.len.int32
    l.doc.texte.add ancien
  if entites: l.decoder(debut, fin, l.doc.texte)
  else: l.doc.texte.ajouterTranche(l.src, debut, fin)
  t.fin = l.doc.texte.len.int32
  l.doc.noeuds[n].texte = t

proc nomElement(l: var Lecteur, a, b: int, noms: var Interner): (Sym, Sym) =
  ## (nom résolu, nom brut) du nom src[a, b[, avec un cache vidé quand les
  ## liaisons d'espaces de noms changent.
  let h = l.hacher(a, b)
  if l.cache[h].brut.len > 0 and l.memeTranche(a, b, l.cache[h].brut):
    return l.cache[h].noms
  let brut = l.src[a ..< b]
  let (pfx, local) = separer(brut)
  let (trouve, uri) = l.resoudre(pfx)
  if not trouve:
    l.echouer("préfixe non déclaré : " & brut)
    return (SymAucun, SymAucun)
  result = (noms.intern(clark(uri, local)), noms.intern(brut))
  l.cache[h] = EntreeCache(brut: brut, noms: result)

proc ouvrir(l: var Lecteur, a, b: int, noms: var Interner) =
  ## Crée l'élément une fois tous ses attributs lus.
  var ajoutees = 0
  for a in l.attrs:
    if a.cle == "xmlns" or (a.cle.len > 6 and a.cle.startsWith("xmlns:")):
      var uri = ""
      if a.entites: l.decoder(a.debut, a.fin, uri) else: uri = l.src[a.debut ..< a.fin]
      l.liaisons.add Liaison(prefixe: (if a.cle == "xmlns": "" else: a.cle[6 .. ^1]), uri: uri)
      inc ajoutees
  if ajoutees > 0: l.viderCache()
  let (nom, nomBrut) = l.nomElement(a, b, noms)
  if l.erreur.len > 0: return
  let parent = (if l.pile.len > 0: l.pile[^1] else: Aucun)
  if parent == Aucun and l.doc.noeuds.len > 0:
    l.echouer("plusieurs éléments racine"); return
  let n = l.doc.noeuds.len.int32
  var noeud = Noeud(nom: nom, brut: nomBrut, parent: parent,
                    premierEnfant: Aucun, dernierEnfant: Aucun, frereSuivant: Aucun,
                    attrsDebut: l.doc.attrs.len.int32, suivantMemeNom: Aucun)
  for a in l.attrs:
    if a.cle == "xmlns" or (a.cle.len > 6 and a.cle.startsWith("xmlns:")): continue
    var nomAttr: Sym
    let h = l.hacher(a.cleDebut, a.cleFin) and 63
    if l.cacheAttrs[h].brut.len > 0 and l.cacheAttrs[h].brut == a.cle:
      nomAttr = l.cacheAttrs[h].noms[0]
    else:
      let (apfx, alocal) = separer(a.cle)
      # un attribut sans préfixe n'est dans AUCUN espace de noms (règle XML)
      let (atrouve, auri) = (if apfx.len == 0: (true, "") else: l.resoudre(apfx))
      if not atrouve: (l.echouer("préfixe non déclaré : " & a.cle); return)
      if auri == UriXmlns: continue
      nomAttr = noms.intern(clark(auri, alocal))
      l.cacheAttrs[h] = EntreeCache(brut: a.cle, noms: (nomAttr, nomAttr))
    for k in noeud.attrsDebut ..< l.doc.attrs.len.int32:
      if l.doc.attrs[k].nom == nomAttr: (l.echouer("attribut en double : " & a.cle); return)
    let debut = l.doc.texte.len.int32
    if a.entites: l.decoder(a.debut, a.fin, l.doc.texte)
    elif a.fin > a.debut: l.doc.texte.ajouterTranche(l.src, a.debut, a.fin)
    l.doc.attrs.add Attr(nom: nomAttr, valeur: Plage(debut: debut, fin: l.doc.texte.len.int32))
  noeud.attrsFin = l.doc.attrs.len.int32
  # chaîne des éléments de même nom : //x n'aura qu'à la suivre
  let s = int(int32(noeud.nom))
  while l.doc.premierParNom.len <= s:
    l.doc.premierParNom.add Aucun
    l.doc.dernierParNom.add Aucun
  if l.doc.premierParNom[s] == Aucun: l.doc.premierParNom[s] = n
  else: l.doc.noeuds[l.doc.dernierParNom[s]].suivantMemeNom = n
  l.doc.dernierParNom[s] = n
  l.doc.noeuds.add noeud
  if parent != Aucun:
    let dernier = l.doc.noeuds[parent].dernierEnfant
    if dernier == Aucun: l.doc.noeuds[parent].premierEnfant = n
    else: l.doc.noeuds[dernier].frereSuivant = n
    l.doc.noeuds[parent].dernierEnfant = n
  l.pile.add n
  l.nomsBruts.add (a, b)
  l.portees.add ajoutees

proc fermer(l: var Lecteur, a, b: int) =
  if l.pile.len == 0: (l.echouer("balise fermante orpheline : " & l.src[a ..< b]); return)
  let (oa, ob) = l.nomsBruts[^1]
  var pareil = b - a == ob - oa
  if pareil:
    for k in 0 ..< b - a:
      if l.src[a + k] != l.src[oa + k]: (pareil = false; break)
  if not pareil:
    l.echouer("balise </" & l.src[a ..< b] & "> au lieu de </" & l.src[oa ..< ob] & ">"); return
  l.doc.noeuds[l.pile[^1]].fin = l.doc.noeuds.len.int32
  l.pile.setLen(l.pile.len - 1)
  l.nomsBruts.setLen(l.nomsBruts.len - 1)
  let k = l.portees[^1]
  l.portees.setLen(l.portees.len - 1)
  if k > 0:
    l.liaisons.setLen(max(0, l.liaisons.len - k))
    l.viderCache()

proc lireBalise(l: var Lecteur, noms: var Interner) =
  ## Après '<' : élément ouvrant (avec attributs, éventuellement vide).
  let (a, b) = l.lirePlageNom()
  l.attrs.setLen 0
  while not l.fini:
    l.sauterBlancs()
    if l.i >= l.src.len: break
    let c = l.src[l.i]
    if c == '>':
      inc l.i
      l.ouvrir(a, b, noms)
      return
    if c == '/':
      if l.i + 1 < l.src.len and l.src[l.i + 1] == '>':
        l.i += 2
        l.ouvrir(a, b, noms)
        if l.erreur.len == 0: l.fermer(a, b)
        return
      l.echouer("« /> » attendu"); return
    let (ca, cb) = l.lirePlageNom()
    if l.erreur.len > 0: return
    let cle = l.src[ca ..< cb]
    l.sauterBlancs()
    if l.i >= l.src.len or l.src[l.i] != '=': (l.echouer("« = » attendu"); return)
    inc l.i
    l.sauterBlancs()
    if l.i >= l.src.len or l.src[l.i] notin {'"', '\''}: (l.echouer("guillemet attendu"); return)
    let q = l.src[l.i]
    inc l.i
    let debut = l.i
    var entites = false
    while l.i < l.src.len and l.src[l.i] != q:
      if l.src[l.i] == '<': (l.echouer("« < » dans une valeur d'attribut"); return)
      if l.src[l.i] == '&': entites = true
      inc l.i
    if l.i >= l.src.len: (l.echouer("valeur d'attribut non fermée"); return)
    l.attrs.add AttrBrut(cle: cle, cleDebut: ca, cleFin: cb, debut: debut, fin: l.i, entites: entites)
    inc l.i
  l.echouer("balise non fermée")

proc chargerDoc*(xml: string, noms: var Interner): Chargement {.raises: [].} =
  ## Lit un document. Ne lève jamais : les erreurs sont dans `Chargement`.
  var l = Lecteur(src: xml)
  # tailles typiques d'une facture : on évite de faire grandir les tableaux
  l.doc.noeuds = newSeqOfCap[Noeud](xml.len div 50 + 16)
  # le texte gardé est toujours plus court que l'entrée : jamais d'agrandissement
  l.doc.texte = newStringOfCap(xml.len + 16)
  if l.commencePar("\xEF\xBB\xBF"): l.i = 3               # BOM UTF-8
  try:
    while not l.fini:
      let c = l.src[l.i]
      if c != '<':
        # texte jusqu'au prochain '<'
        # texte jusqu'au prochain '<' (find : memchr, rapide sur les gros textes)
        let debut = l.i
        var fin = l.src.find('<', l.i)
        if fin < 0: fin = l.src.len
        let entites = l.src.find('&', debut, fin - 1) >= 0
        l.i = fin
        l.ajouterTexte(debut, fin, entites)
      elif l.i + 1 >= l.src.len:
        l.echouer("« < » final")
      else:
        case l.src[l.i + 1]
        of '!':
          if l.commencePar("<!--"):
            l.sauterJusqua("-->")
          elif l.commencePar("<![CDATA["):
            l.i += 9
            let debut = l.i
            l.sauterJusqua("]]>")
            if l.erreur.len == 0:
              if l.pile.len == 0: l.echouer("CDATA hors de l'élément racine")
              else: l.ajouterTexte(debut, l.i - 3, false)
          elif l.commencePar("<!DOCTYPE"):
            # un DOCTYPE avec déclarations internes ([…]) n'est pas supporté
            let fin = l.src.find('>', l.i)
            let crochet = l.src.find('[', l.i)
            if crochet >= 0 and (fin < 0 or crochet < fin): l.echouer("DOCTYPE interne non supporté")
            elif fin < 0: l.echouer("DOCTYPE non fermé")
            else: l.i = fin + 1
          else:
            l.echouer("« <! » inattendu")
        of '?':
          l.sauterJusqua("?>")
        of '/':
          l.i += 2
          let (a, b) = l.lirePlageNom()
          l.sauterBlancs()
          if l.i >= l.src.len or l.src[l.i] != '>': l.echouer("« > » attendu")
          else:
            inc l.i
            if l.erreur.len == 0: l.fermer(a, b)
        else:
          inc l.i
          l.lireBalise(noms)
  except CatchableError as e:
    l.echouer(e.msg)
  if l.erreur.len == 0 and l.pile.len > 0: l.erreur = "fin de document : élément non fermé"
  if l.erreur.len == 0 and l.doc.noeuds.len == 0: l.erreur = "document vide"
  if l.erreur.len > 0: Chargement(ok: false, erreur: l.erreur)
  else: Chargement(ok: true, doc: move l.doc)

proc reetiqueter*(src: Doc, de: Interner, vers: var Interner): Doc {.raises: [].} =
  ## Le même document, ses noms renumérotés pour un autre jeu (chaque jeu a
  ## ses propres `Sym`, fixés à sa compilation). Valider une facture avec
  ## EN16931 puis Peppol ne demande ainsi qu'une lecture : la copie des
  ## tableaux et quelques dizaines de noms à convertir coûtent bien moins
  ## qu'une seconde analyse du XML.
  ## Les chaînes `suivantMemeNom` ne changent pas (même nom <=> même Sym dans
  ## les deux numérotations) ; seul l'index de `premierParNom` change.
  var table = newSeq[int32](de.len)          # Sym de -> Sym vers ; -2 : pas encore vu
  for x in table.mitems: x = -2
  template conv(s: Sym): Sym =
    let k = int(int32(s))
    if k < 0 or k >= table.len: SymAucun
    else:
      if table[k] == -2: table[k] = int32(vers.intern(de.nom(s)))
      Sym(table[k])
  result.texte = src.texte
  result.noeuds = src.noeuds
  for x in result.noeuds.mitems:
    x.nom = conv(x.nom)
    x.brut = conv(x.brut)
  result.attrs = src.attrs
  for a in result.attrs.mitems: a.nom = conv(a.nom)
  for k, premier in src.premierParNom:
    if premier == Aucun: continue
    let s = int(int32(conv(Sym(k.int32))))
    if s < 0: continue
    while result.premierParNom.len <= s:
      result.premierParNom.add Aucun
      result.dernierParNom.add Aucun
    result.premierParNom[s] = premier
    result.dernierParNom[s] = src.dernierParNom[k]
