// Package schrt est le runtime des validateurs Schematron générés par sch2go.
//
// Il contient un parseur XML minimal zero-copy (les chaînes sont des
// sous-chaînes du document source), un DOM en arène (les nœuds sont des
// index int32 en ordre du document), un index par document (codes de noms,
// accès direct aux enfants/descendants par nom), un décimal exact et les
// fonctions XPath utilisées par le code généré.
package schrt

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Node identifie un nœud : index dans Doc.nodes. 0 = nœud document.
type Node int32

type Kind uint8

const (
	KindDoc Kind = iota
	KindElem
	KindText
)

type nodeData struct {
	kind                       Kind
	parent, first, last, next  int32
	prev, end                  int32 // end : dernier id du sous-arbre
	attrLo, attrHi             int32
	ns, local, qname, text     string
	start, stop                int32 // offsets [début, fin) de l'élément dans la source
}

// Attr est un attribut résolu (namespace + nom local).
type Attr struct {
	NS, Local, Value string
}

// Doc est un document XML parsé.
type Doc struct {
	src   string
	nodes []nodeData
	attrs []Attr
}

const xmlNS = "http://www.w3.org/XML/1998/namespace"

type nsBinding struct {
	prefix, uri string
}

type parser struct {
	s     string
	i     int
	d     *Doc
	stack []int32 // éléments ouverts
	ns    []nsBinding
	nsTop []int // taille de ns à l'ouverture de chaque élément
}

// Parse construit le DOM. Le parseur est non validant : pas de DTD, pas
// d'entités externes ; commentaires et instructions de traitement ignorés.
func Parse(src []byte) (*Doc, error) {
	return ParseString(string(src))
}

// ParseString : comme Parse, sans copie si la source est déjà une string.
func ParseString(src string) (*Doc, error) {
	d := &Doc{src: src, nodes: make([]nodeData, 1, len(src)/24+8)}
	d.nodes[0] = nodeData{kind: KindDoc}
	p := &parser{s: src, d: d, ns: []nsBinding{{"xml", xmlNS}}}
	if err := p.run(); err != nil {
		return nil, err
	}
	d.nodes[0].end = int32(len(d.nodes) - 1)
	return d, nil
}

func (p *parser) errf(format string, a ...any) error {
	line := 1 + strings.Count(p.s[:min(p.i, len(p.s))], "\n")
	return fmt.Errorf("xml ligne %d : %s", line, fmt.Sprintf(format, a...))
}

func (p *parser) cur() int32 {
	if len(p.stack) == 0 {
		return 0
	}
	return p.stack[len(p.stack)-1]
}

func (p *parser) appendNode(n nodeData) int32 {
	d := p.d
	id := int32(len(d.nodes))
	par := p.cur()
	n.parent = par
	n.end = id
	pn := &d.nodes[par]
	if pn.last != 0 {
		d.nodes[pn.last].next = id
		n.prev = pn.last
	} else {
		pn.first = id
	}
	pn.last = id
	d.nodes = append(d.nodes, n)
	return id
}

func (p *parser) addText(t string) {
	if t == "" {
		return
	}
	par := p.cur()
	if par == 0 {
		return // texte hors de l'élément racine (blancs)
	}
	// fusion des textes adjacents (texte + CDATA)
	if last := p.d.nodes[par].last; last != 0 && p.d.nodes[last].kind == KindText {
		p.d.nodes[last].text += t
		return
	}
	p.appendNode(nodeData{kind: KindText, text: t})
}

func (p *parser) run() error {
	s := p.s
	if strings.HasPrefix(s, "\xef\xbb\xbf") {
		p.i = 3
	}
	seenRoot := false
	for p.i < len(s) {
		if s[p.i] != '<' {
			j := strings.IndexByte(s[p.i:], '<')
			if j < 0 {
				j = len(s) - p.i
			}
			raw := s[p.i : p.i+j]
			p.i += j
			if len(p.stack) > 0 {
				t, err := unescape(raw)
				if err != nil {
					return p.errf("%v", err)
				}
				p.addText(t)
			} else if strings.TrimSpace(raw) != "" {
				return p.errf("texte hors de l'élément racine")
			}
			continue
		}
		rest := s[p.i:]
		switch {
		case strings.HasPrefix(rest, "<!--"):
			j := strings.Index(rest, "-->")
			if j < 0 {
				return p.errf("commentaire non fermé")
			}
			p.i += j + 3
		case strings.HasPrefix(rest, "<?"):
			j := strings.Index(rest, "?>")
			if j < 0 {
				return p.errf("instruction de traitement non fermée")
			}
			p.i += j + 2
		case strings.HasPrefix(rest, "<![CDATA["):
			j := strings.Index(rest, "]]>")
			if j < 0 {
				return p.errf("CDATA non fermé")
			}
			p.addText(rest[9:j])
			p.i += j + 3
		case strings.HasPrefix(rest, "<!DOCTYPE"):
			return p.errf("DOCTYPE non supporté")
		case strings.HasPrefix(rest, "</"):
			if err := p.endTag(); err != nil {
				return err
			}
		default:
			if len(p.stack) == 0 && seenRoot {
				return p.errf("plusieurs éléments racine")
			}
			seenRoot = true
			if err := p.startTag(); err != nil {
				return err
			}
		}
	}
	if len(p.stack) > 0 {
		return p.errf("élément <%s> non fermé", p.d.nodes[p.stack[len(p.stack)-1]].qname)
	}
	if !seenRoot {
		return errors.New("document vide")
	}
	return nil
}

func isNameByte(c byte) bool {
	return c != ' ' && c != '\t' && c != '\n' && c != '\r' && c != '>' && c != '/' && c != '='
}

func (p *parser) skipWS() {
	for p.i < len(p.s) {
		switch p.s[p.i] {
		case ' ', '\t', '\n', '\r':
			p.i++
		default:
			return
		}
	}
}

func (p *parser) name() string {
	j := p.i
	for j < len(p.s) && isNameByte(p.s[j]) {
		j++
	}
	n := p.s[p.i:j]
	p.i = j
	return n
}

type rawAttr struct{ qname, value string }

func (p *parser) lookup(prefix string) (string, bool) {
	for k := len(p.ns) - 1; k >= 0; k-- {
		if p.ns[k].prefix == prefix {
			return p.ns[k].uri, true
		}
	}
	if prefix == "" {
		return "", true
	}
	return "", false
}

func splitQName(q string) (string, string) {
	if i := strings.IndexByte(q, ':'); i >= 0 {
		return q[:i], q[i+1:]
	}
	return "", q
}

func (p *parser) startTag() error {
	start := p.i
	p.i++ // '<'
	qname := p.name()
	if qname == "" {
		return p.errf("nom d'élément attendu")
	}
	var raws [16]rawAttr
	attrs := raws[:0]
	nsMark := len(p.ns)
	selfClose := false
	for {
		p.skipWS()
		if p.i >= len(p.s) {
			return p.errf("balise <%s> non fermée", qname)
		}
		c := p.s[p.i]
		if c == '>' {
			p.i++
			break
		}
		if c == '/' {
			if p.i+1 < len(p.s) && p.s[p.i+1] == '>' {
				p.i += 2
				selfClose = true
				break
			}
			return p.errf("'/>' attendu")
		}
		an := p.name()
		p.skipWS()
		if p.i >= len(p.s) || p.s[p.i] != '=' {
			return p.errf("'=' attendu après l'attribut %s", an)
		}
		p.i++
		p.skipWS()
		if p.i >= len(p.s) || (p.s[p.i] != '"' && p.s[p.i] != '\'') {
			return p.errf("valeur d'attribut attendue")
		}
		q := p.s[p.i]
		j := strings.IndexByte(p.s[p.i+1:], q)
		if j < 0 {
			return p.errf("valeur d'attribut non fermée")
		}
		val, err := unescape(p.s[p.i+1 : p.i+1+j])
		if err != nil {
			return p.errf("%v", err)
		}
		p.i += j + 2
		switch {
		case an == "xmlns":
			p.ns = append(p.ns, nsBinding{"", val})
		case strings.HasPrefix(an, "xmlns:"):
			p.ns = append(p.ns, nsBinding{an[6:], val})
		default:
			attrs = append(attrs, rawAttr{an, val})
		}
	}
	prefix, local := splitQName(qname)
	uri, ok := p.lookup(prefix)
	if !ok {
		return p.errf("préfixe non déclaré : %s", prefix)
	}
	lo := int32(len(p.d.attrs))
	for _, a := range attrs {
		ap, al := splitQName(a.qname)
		auri := ""
		if ap != "" {
			if auri, ok = p.lookup(ap); !ok {
				return p.errf("préfixe non déclaré : %s", ap)
			}
		}
		p.d.attrs = append(p.d.attrs, Attr{auri, al, a.value})
	}
	id := p.appendNode(nodeData{
		kind: KindElem, ns: uri, local: local, qname: qname,
		attrLo: lo, attrHi: int32(len(p.d.attrs)), start: int32(start),
	})
	if selfClose {
		p.d.nodes[id].stop = int32(p.i)
		p.ns = p.ns[:nsMark]
		return nil
	}
	p.stack = append(p.stack, id)
	p.nsTop = append(p.nsTop, nsMark)
	return nil
}

func (p *parser) endTag() error {
	p.i += 2
	qname := p.name()
	p.skipWS()
	if p.i >= len(p.s) || p.s[p.i] != '>' {
		return p.errf("'>' attendu")
	}
	p.i++
	if len(p.stack) == 0 {
		return p.errf("balise fermante </%s> inattendue", qname)
	}
	id := p.stack[len(p.stack)-1]
	if p.d.nodes[id].qname != qname {
		return p.errf("</%s> ne ferme pas <%s>", qname, p.d.nodes[id].qname)
	}
	p.d.nodes[id].end = int32(len(p.d.nodes) - 1)
	p.d.nodes[id].stop = int32(p.i)
	p.stack = p.stack[:len(p.stack)-1]
	p.ns = p.ns[:p.nsTop[len(p.nsTop)-1]]
	p.nsTop = p.nsTop[:len(p.nsTop)-1]
	return nil
}

// unescape décode les entités ; aucune allocation s'il n'y en a pas.
func unescape(s string) (string, error) {
	i := strings.IndexByte(s, '&')
	if i < 0 {
		return normalizeNewlines(s), nil
	}
	var b strings.Builder
	b.Grow(len(s))
	for {
		b.WriteString(s[:i])
		s = s[i:]
		j := strings.IndexByte(s, ';')
		if j < 0 {
			return "", errors.New("entité non terminée")
		}
		ent := s[1:j]
		switch ent {
		case "lt":
			b.WriteByte('<')
		case "gt":
			b.WriteByte('>')
		case "amp":
			b.WriteByte('&')
		case "quot":
			b.WriteByte('"')
		case "apos":
			b.WriteByte('\'')
		default:
			if !strings.HasPrefix(ent, "#") {
				return "", fmt.Errorf("entité inconnue &%s;", ent)
			}
			var v uint64
			var err error
			if strings.HasPrefix(ent, "#x") {
				v, err = strconv.ParseUint(ent[2:], 16, 32)
			} else {
				v, err = strconv.ParseUint(ent[1:], 10, 32)
			}
			if err != nil || !utf8.ValidRune(rune(v)) {
				return "", fmt.Errorf("référence de caractère invalide &%s;", ent)
			}
			b.WriteRune(rune(v))
		}
		s = s[j+1:]
		i = strings.IndexByte(s, '&')
		if i < 0 {
			b.WriteString(s)
			return normalizeNewlines(b.String()), nil
		}
	}
}

func normalizeNewlines(s string) string {
	if strings.IndexByte(s, '\r') < 0 {
		return s
	}
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// ---------------------------------------------------------------------------
// Accès aux nœuds
// ---------------------------------------------------------------------------

// Source : texte XML de l'élément tel qu'il apparaît dans le document.
func (d *Doc) Source(n Node) string {
	nd := &d.nodes[n]
	return d.src[nd.start:nd.stop]
}

func (d *Doc) Len() int             { return len(d.nodes) }
func (d *Doc) Root() Node           { return 0 }
func (d *Doc) Kind(n Node) Kind     { return d.nodes[n].kind }
func (d *Doc) IsElem(n Node) bool   { return d.nodes[n].kind == KindElem }
func (d *Doc) IsText(n Node) bool   { return d.nodes[n].kind == KindText }
func (d *Doc) NS(n Node) string     { return d.nodes[n].ns }
func (d *Doc) Local(n Node) string  { return d.nodes[n].local }
func (d *Doc) QName(n Node) string  { return d.nodes[n].qname }
func (d *Doc) End(n Node) Node      { return Node(d.nodes[n].end) }
func (d *Doc) FirstChild(n Node) Node { return Node(d.nodes[n].first) }
func (d *Doc) NextSibling(n Node) Node { return Node(d.nodes[n].next) }
func (d *Doc) PrevSibling(n Node) Node { return Node(d.nodes[n].prev) }

// Parent renvoie (parent, true), ou (0, false) pour le nœud document.
func (d *Doc) Parent(n Node) (Node, bool) {
	if n == 0 {
		return 0, false
	}
	return Node(d.nodes[n].parent), true
}

func (d *Doc) Attrs(n Node) []Attr {
	nd := &d.nodes[n]
	return d.attrs[nd.attrLo:nd.attrHi]
}

// Attr renvoie la valeur d'un attribut {ns}local.
func (d *Doc) Attr(n Node, ns, local string) (string, bool) {
	for _, a := range d.Attrs(n) {
		if a.Local == local && a.NS == ns {
			return a.Value, true
		}
	}
	return "", false
}

// StringValue : fn:string() d'un nœud. Zero-copy pour les éléments feuilles.
func (d *Doc) StringValue(n Node) string {
	nd := &d.nodes[n]
	if nd.kind == KindText {
		return nd.text
	}
	if nd.first == 0 {
		return ""
	}
	if nd.first == nd.last && d.nodes[nd.first].kind == KindText {
		return d.nodes[nd.first].text
	}
	var b strings.Builder
	for i := int32(n) + 1; i <= nd.end; i++ {
		if d.nodes[i].kind == KindText {
			b.WriteString(d.nodes[i].text)
		}
	}
	return b.String()
}

// Location : chemin /Invoice[1]/InvoiceLine[2]... (calculé seulement en cas d'erreur).
func (d *Doc) Location(n Node) string {
	var parts []string
	for c := n; c != 0; c = Node(d.nodes[c].parent) {
		nd := &d.nodes[c]
		if nd.kind != KindElem {
			continue
		}
		pos := 1
		for s := nd.prev; s != 0; s = d.nodes[s].prev {
			if d.nodes[s].kind == KindElem && d.nodes[s].local == nd.local && d.nodes[s].ns == nd.ns {
				pos++
			}
		}
		parts = append(parts, fmt.Sprintf("%s[%d]", nd.local, pos))
	}
	var b strings.Builder
	for i := len(parts) - 1; i >= 0; i-- {
		b.WriteByte('/')
		b.WriteString(parts[i])
	}
	return b.String()
}
