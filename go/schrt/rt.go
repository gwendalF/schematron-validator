package schrt

import (
	"iter"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ValidationError : équivalent d'un failed-assert / successful-report SVRL.
type ValidationError struct {
	ID, Flag, Message string
	Location          string
}

func (e ValidationError) IsFatal() bool { return e.Flag == "fatal" || e.Flag == "error" }

// Unsupported : assertion que le générateur n'a pas su traduire.
type Unsupported struct {
	ID, What, Expr, Reason string
}

// ---------------------------------------------------------------------------
// Index par document : codes de noms (comme les « name codes » de Saxon),
// (parent, nom) -> enfants et nom -> descendants sans parcourir l'arbre.
// ---------------------------------------------------------------------------

type Index struct {
	D        *Doc
	Codes    []uint16
	nextSame []int32
	first    map[uint64]int32
	firstDoc []int32
	nextDoc  []int32
}

func NewIndex(d *Doc, nameCode func(ns, local string) uint16) *Index {
	n := len(d.nodes)
	ix := &Index{
		D:        d,
		Codes:    make([]uint16, n),
		nextSame: make([]int32, n),
		nextDoc:  make([]int32, n),
		first:    make(map[uint64]int32, n/2),
	}
	lastSame := make(map[uint64]int32, n/2)
	var lastDoc []int32
	for id := 1; id < n; id++ {
		nd := &d.nodes[id]
		if nd.kind != KindElem {
			continue
		}
		code := nameCode(nd.ns, nd.local)
		ix.Codes[id] = code
		if code == 0 {
			continue
		}
		if int(code) >= len(ix.firstDoc) {
			ix.firstDoc = append(ix.firstDoc, make([]int32, int(code)+1-len(ix.firstDoc))...)
			lastDoc = append(lastDoc, make([]int32, int(code)+1-len(lastDoc))...)
		}
		if ix.firstDoc[code] == 0 {
			ix.firstDoc[code] = int32(id)
		} else {
			ix.nextDoc[lastDoc[code]] = int32(id)
		}
		lastDoc[code] = int32(id)
		key := uint64(nd.parent)<<16 | uint64(code)
		if l, ok := lastSame[key]; ok {
			ix.nextSame[l] = int32(id)
		} else {
			ix.first[key] = int32(id)
		}
		lastSame[key] = int32(id)
	}
	return ix
}

// Code du nom de l'élément (0 = nom non utilisé par les règles / pas un élément).
func (ix *Index) Code(n Node) uint16 { return ix.Codes[n] }

// Children : enfants de n dont le nom a le code donné.
func (ix *Index) Children(n Node, code uint16) iter.Seq[Node] {
	start := ix.first[uint64(n)<<16|uint64(code)]
	return func(yield func(Node) bool) {
		for c := start; c != 0; c = ix.nextSame[c] {
			if !yield(Node(c)) {
				return
			}
		}
	}
}

// Descendants : descendants stricts de n portant le code donné.
func (ix *Index) Descendants(n Node, code uint16) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		if int(code) >= len(ix.firstDoc) {
			return
		}
		end := ix.D.nodes[n].end
		for c := ix.firstDoc[code]; c != 0 && c <= end; c = ix.nextDoc[c] {
			if c > int32(n) && !yield(Node(c)) {
				return
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Axes génériques (sans index)
// ---------------------------------------------------------------------------

func (d *Doc) Children(n Node) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		for c := d.nodes[n].first; c != 0; c = d.nodes[c].next {
			if !yield(Node(c)) {
				return
			}
		}
	}
}

func (d *Doc) ParentSeq(n Node) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		if n != 0 {
			yield(Node(d.nodes[n].parent))
		}
	}
}

func (d *Doc) Ancestors(n Node, self bool) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		c := n
		if !self {
			if c == 0 {
				return
			}
			c = Node(d.nodes[c].parent)
		}
		for {
			if !yield(c) || c == 0 {
				return
			}
			c = Node(d.nodes[c].parent)
		}
	}
}

func (d *Doc) Descendants(n Node, self bool) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		start := int32(n) + 1
		if self {
			start = int32(n)
		}
		for c := start; c <= d.nodes[n].end; c++ {
			if !yield(Node(c)) {
				return
			}
		}
	}
}

func (d *Doc) FollowingSiblings(n Node) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		for c := d.nodes[n].next; c != 0; c = d.nodes[c].next {
			if !yield(Node(c)) {
				return
			}
		}
	}
}

func (d *Doc) PrecedingSiblings(n Node) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		for c := d.nodes[n].prev; c != 0; c = d.nodes[c].prev {
			if !yield(Node(c)) {
				return
			}
		}
	}
}

// Following : nœuds après n dans l'ordre du document, hors descendants.
func (d *Doc) Following(n Node) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		for c := d.nodes[n].end + 1; int(c) < len(d.nodes); c++ {
			if !yield(Node(c)) {
				return
			}
		}
	}
}

// Preceding : nœuds avant n, hors ancêtres.
func (d *Doc) Preceding(n Node) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		for c := int32(n) - 1; c > 0; c-- {
			if d.nodes[c].end >= int32(n) {
				continue // ancêtre
			}
			if !yield(Node(c)) {
				return
			}
		}
	}
}

// IsName : test de nom sans index (documents externes, motifs `*:local`, ...).
func (d *Doc) IsName(n Node, ns, local string) bool {
	nd := &d.nodes[n]
	return nd.kind == KindElem && nd.local == local && nd.ns == ns
}

func (d *Doc) AttrSeq(n Node, ns, local string) iter.Seq[string] {
	return func(yield func(string) bool) {
		if v, ok := d.Attr(n, ns, local); ok {
			yield(v)
		}
	}
}

func (d *Doc) AttrValues(n Node) iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, a := range d.Attrs(n) {
			if !yield(a.Value) {
				return
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Séquences génériques
// ---------------------------------------------------------------------------

func Once[T any](v T) iter.Seq[T] {
	return func(yield func(T) bool) { yield(v) }
}

func Empty[T any]() iter.Seq[T] { return func(func(T) bool) {} }

func Of[T any](vs ...T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, v := range vs {
			if !yield(v) {
				return
			}
		}
	}
}

func SliceSeq[T any](vs []T) iter.Seq[T] { return Of(vs...) }

func Collect[T any](s iter.Seq[T]) []T {
	var out []T
	for v := range s {
		out = append(out, v)
	}
	return out
}

func Chain[T any](a, b iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range a {
			if !yield(v) {
				return
			}
		}
		for v := range b {
			if !yield(v) {
				return
			}
		}
	}
}

func Filter[T any](s iter.Seq[T], f func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range s {
			if f(v) && !yield(v) {
				return
			}
		}
	}
}

func Map[A, B any](s iter.Seq[A], f func(A) B) iter.Seq[B] {
	return func(yield func(B) bool) {
		for v := range s {
			if !yield(f(v)) {
				return
			}
		}
	}
}

// MapDec : `a/xs:decimal(b)` — une valeur vide ne produit aucun item.
func MapDec[A any](s iter.Seq[A], f func(A) Dec) iter.Seq[Dec] {
	return func(yield func(Dec) bool) {
		for v := range s {
			if r := f(v); r.Ok && !yield(r) {
				return
			}
		}
	}
}

func FlatMap[A, B any](s iter.Seq[A], f func(A) iter.Seq[B]) iter.Seq[B] {
	return func(yield func(B) bool) {
		for v := range s {
			for w := range f(v) {
				if !yield(w) {
					return
				}
			}
		}
	}
}

func Nth[T any](s iter.Seq[T], k int) iter.Seq[T] {
	return func(yield func(T) bool) {
		i := 0
		for v := range s {
			if i == k {
				yield(v)
				return
			}
			i++
		}
	}
}

// At : prédicat positionnel dynamique (1-based ; position non entière = vide).
func At[T any](s iter.Seq[T], pos Dec) iter.Seq[T] {
	k, ok := pos.Int()
	if !ok || Cmp(pos, DecInt(k)) != 0 || k < 1 {
		return Empty[T]()
	}
	return Nth(s, int(k-1))
}

func Last[T any](s iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		var last T
		found := false
		for v := range s {
			last, found = v, true
		}
		if found {
			yield(last)
		}
	}
}

func First[T any](s iter.Seq[T]) (T, bool) {
	for v := range s {
		return v, true
	}
	var z T
	return z, false
}

func Exists[T any](s iter.Seq[T]) bool {
	for range s {
		return true
	}
	return false
}

func Any[T any](s iter.Seq[T], f func(T) bool) bool {
	for v := range s {
		if f(v) {
			return true
		}
	}
	return false
}

func All[T any](s iter.Seq[T], f func(T) bool) bool {
	for v := range s {
		if !f(v) {
			return false
		}
	}
	return true
}

func Count[T any](s iter.Seq[T]) Dec {
	n := int64(0)
	for range s {
		n++
	}
	return DecInt(n)
}

func Reverse[T any](s iter.Seq[T]) iter.Seq[T] {
	vs := Collect(s)
	return func(yield func(T) bool) {
		for i := len(vs) - 1; i >= 0; i-- {
			if !yield(vs[i]) {
				return
			}
		}
	}
}

// IfSeq : `if (c) then <séquence> else <séquence>` (les séquences sont paresseuses).
func IfSeq[T any](c bool, a, b iter.Seq[T]) iter.Seq[T] {
	if c {
		return a
	}
	return b
}

// ---------------------------------------------------------------------------
// Atomisation et conversions
// ---------------------------------------------------------------------------

func (d *Doc) NodeDec(n Node) Dec { return ParseDec(d.StringValue(n)) }

func (d *Doc) FirstString(s iter.Seq[Node]) string {
	if n, ok := First(s); ok {
		return d.StringValue(n)
	}
	return ""
}

func (d *Doc) FirstDec(s iter.Seq[Node]) Dec {
	if n, ok := First(s); ok {
		return d.NodeDec(n)
	}
	return Dec{}
}

func FirstStr(s iter.Seq[string]) string {
	v, _ := First(s)
	return v
}

func FirstNum(s iter.Seq[Dec]) Dec {
	v, _ := First(s)
	return v
}

func (d *Doc) Strings(s iter.Seq[Node]) iter.Seq[string] { return Map(s, d.StringValue) }
func (d *Doc) Decs(s iter.Seq[Node]) iter.Seq[Dec]       { return Map(s, d.NodeDec) }
func ParseDecs(s iter.Seq[string]) iter.Seq[Dec]         { return Map(s, ParseDec) }
func NumStrs(s iter.Seq[Dec]) iter.Seq[string]           { return Map(s, Dec.String) }
func (d *Doc) Bools(s iter.Seq[Node]) iter.Seq[OptBool] {
	return Map(s, func(n Node) OptBool { return UntypedBool(d.StringValue(n)) })
}
func StrBools(s iter.Seq[string]) iter.Seq[OptBool] { return Map(s, UntypedBool) }
func NumBools(s iter.Seq[Dec]) iter.Seq[OptBool] {
	return Map(s, func(x Dec) OptBool { return BoolOpt(NumEbv(x)) })
}

// NumSeq : un nombre « vide » est une séquence vide, pas un item.
func NumSeq(x Dec) iter.Seq[Dec] {
	return func(yield func(Dec) bool) {
		if x.Ok {
			yield(x)
		}
	}
}

// OptBool : booléen optionnel (0 = vide/invalide).
type OptBool int8

const (
	BoolNone  OptBool = 0
	BoolFalse OptBool = 1
	BoolTrue  OptBool = 2
)

func BoolOpt(b bool) OptBool {
	if b {
		return BoolTrue
	}
	return BoolFalse
}

func UntypedBool(s string) OptBool {
	switch trimXML(s) {
	case "true", "1":
		return BoolTrue
	case "false", "0":
		return BoolFalse
	}
	return BoolNone
}

func NumEbv(d Dec) bool { return d.Ok && d.Sign() != 0 }

func EbvStrs(s iter.Seq[string]) bool {
	v, ok := First(s)
	return ok && v != ""
}

func EbvNums(s iter.Seq[Dec]) bool {
	v, ok := First(s)
	return ok && NumEbv(v)
}

func NumToStr(d Dec) string { return d.String() }

// NumToStrNaN : string(number(x)), où un nombre invalide vaut "NaN".
func NumToStrNaN(d Dec) string {
	if !d.Ok {
		return "NaN"
	}
	return d.String()
}

func BoolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func (d *Doc) SumNodes(s iter.Seq[Node]) Dec { return SumDecs(d.Decs(s)) }

func SumDecs(s iter.Seq[Dec]) Dec {
	acc := DecInt(0)
	for v := range s {
		if !v.Ok {
			return Dec{}
		}
		acc = Add(acc, v)
	}
	return acc
}

func Range(a, b Dec) iter.Seq[Dec] {
	x, ok1 := a.Int()
	y, ok2 := b.Int()
	return func(yield func(Dec) bool) {
		if !ok1 || !ok2 {
			return
		}
		for i := x; i <= y; i++ {
			if !yield(DecInt(i)) {
				return
			}
		}
	}
}

// ParseInt : cast strict xs:untypedAtomic -> xs:integer.
func ParseInt(s string) Dec {
	t := trimXML(s)
	digits := strings.TrimLeft(t, "+-")
	if digits == "" || len(t)-len(digits) > 1 {
		return Dec{}
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return Dec{}
		}
	}
	return ParseDec(t)
}

func CastableInt(s string) bool { return ParseInt(s).Ok }

func CastableDec(s string) bool {
	t := trimXML(s)
	return !strings.ContainsAny(t, "eE") && ParseDec(t).Ok
}

// IsDate : validation lexicale d'un xs:date (YYYY-MM-DD, fuseau optionnel).
func IsDate(s string) bool {
	b := trimXML(s)
	if len(b) < 10 || b[4] != '-' || b[7] != '-' {
		return false
	}
	for _, i := range []int{0, 1, 2, 3, 5, 6, 8, 9} {
		if b[i] < '0' || b[i] > '9' {
			return false
		}
	}
	y, _ := strconv.Atoi(b[:4])
	m, _ := strconv.Atoi(b[5:7])
	dd, _ := strconv.Atoi(b[8:10])
	leap := (y%4 == 0 && y%100 != 0) || y%400 == 0
	dim := [12]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	if leap {
		dim[1] = 29
	}
	if m < 1 || m > 12 || dd < 1 || dd > dim[m-1] {
		return false
	}
	tz := b[10:]
	return tz == "" || tz == "Z" || (len(tz) == 6 && (tz[0] == '+' || tz[0] == '-') && tz[3] == ':')
}

// ToDate : xs:date(x) ; on garde la forme lexicale (comparable en ordre lexicographique).
func ToDate(s string) string {
	if !IsDate(s) {
		return ""
	}
	return trimXML(s)[:10]
}

// ---------------------------------------------------------------------------
// Comparaisons générales XPath (existentielles)
// ---------------------------------------------------------------------------

type Op uint8

const (
	Eq Op = iota
	Ne
	Lt
	Le
	Gt
	Ge
)

func ord(c int, op Op) bool {
	switch op {
	case Eq:
		return c == 0
	case Ne:
		return c != 0
	case Lt:
		return c < 0
	case Le:
		return c <= 0
	case Gt:
		return c > 0
	}
	return c >= 0
}

// Flip : a op b  <=>  b Flip(op) a.
func Flip(op Op) Op {
	switch op {
	case Lt:
		return Gt
	case Le:
		return Ge
	case Gt:
		return Lt
	case Ge:
		return Le
	}
	return op
}

func CmpStr(a, b string, op Op) bool {
	switch op {
	case Eq:
		return a == b
	case Ne:
		return a != b
	}
	return ord(strings.Compare(a, b), op)
}

func CmpNum(a, b Dec, op Op) bool {
	if !a.Ok || !b.Ok {
		return false
	}
	return ord(Cmp(a, b), op)
}

func CmpBool(a, b OptBool, op Op) bool {
	if a == BoolNone || b == BoolNone {
		return false
	}
	return ord(int(a)-int(b), op)
}

func AnyStr(l iter.Seq[string], r string, op Op) bool {
	for v := range l {
		if CmpStr(v, r, op) {
			return true
		}
	}
	return false
}

func AnyStr2(l, r iter.Seq[string], op Op) bool {
	for a := range l {
		for b := range r {
			if CmpStr(a, b, op) {
				return true
			}
		}
	}
	return false
}

func AnyNum(l iter.Seq[Dec], r Dec, op Op) bool {
	if !r.Ok {
		return false
	}
	for v := range l {
		if CmpNum(v, r, op) {
			return true
		}
	}
	return false
}

func AnyNum2(l, r iter.Seq[Dec], op Op) bool {
	for a := range l {
		for b := range r {
			if CmpNum(a, b, op) {
				return true
			}
		}
	}
	return false
}

func AnyBool(l iter.Seq[OptBool], r OptBool, op Op) bool {
	for v := range l {
		if CmpBool(v, r, op) {
			return true
		}
	}
	return false
}

func AnyBool2(l, r iter.Seq[OptBool], op Op) bool {
	for a := range l {
		for b := range r {
			if CmpBool(a, b, op) {
				return true
			}
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Chaînes
// ---------------------------------------------------------------------------

// NormalizeSpace : zero-copy quand la chaîne est déjà normalisée.
func NormalizeSpace(s string) string {
	ok := true
	prevSpace := true // interdit un blanc en tête
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\t' || c == '\n' || c == '\r' {
			ok = false
			break
		}
		if c == ' ' {
			if prevSpace {
				ok = false
				break
			}
			prevSpace = true
		} else {
			prevSpace = false
		}
	}
	if ok && (len(s) == 0 || s[len(s)-1] != ' ') {
		return s
	}
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\r'
	}), " ")
}

func UpperCase(s string) string {
	for _, r := range s {
		if unicode.IsLower(r) {
			return strings.ToUpper(s)
		}
	}
	return s
}

func LowerCase(s string) string {
	for _, r := range s {
		if unicode.IsUpper(r) {
			return strings.ToLower(s)
		}
	}
	return s
}

func StringLength(s string) Dec { return DecInt(int64(utf8.RuneCountInString(s))) }

func SubstringAfter(s, pat string) string {
	if i := strings.Index(s, pat); i >= 0 {
		return s[i+len(pat):]
	}
	return ""
}

func SubstringBefore(s, pat string) string {
	if i := strings.Index(s, pat); i > 0 && pat != "" {
		return s[:i]
	}
	return ""
}

// Substring : fn:substring (positions 1-based en caractères, arrondis XPath).
func Substring(s string, start Dec, hasLen bool, length Dec) string {
	st := Round(start)
	if !st.Ok {
		return ""
	}
	var end Dec
	if hasLen {
		l := Round(length)
		if !l.Ok {
			return ""
		}
		end = Add(st, l)
	}
	first, last := -1, len(s)
	pos := int64(0)
	for i := range s {
		pos++
		p := DecInt(pos)
		inStart := Cmp(p, st) >= 0
		beforeEnd := !hasLen || Cmp(p, end) < 0
		if first < 0 && inStart && beforeEnd {
			first = i
		}
		if first >= 0 && hasLen && !beforeEnd {
			last = i
			break
		}
	}
	if first < 0 {
		return ""
	}
	return s[first:last]
}

func Translate(s, from, to string) string {
	if !strings.ContainsAny(s, from) {
		return s
	}
	fr, tr := []rune(from), []rune(to)
	var b strings.Builder
	for _, c := range s {
		idx := -1
		for i, f := range fr {
			if f == c {
				idx = i
				break
			}
		}
		switch {
		case idx < 0:
			b.WriteRune(c)
		case idx < len(tr):
			b.WriteRune(tr[idx])
		}
	}
	return b.String()
}

func StringJoin(s iter.Seq[string], sep string) string {
	return strings.Join(Collect(s), sep)
}

func Codepoints(s string) iter.Seq[Dec] {
	return func(yield func(Dec) bool) {
		for _, r := range s {
			if !yield(DecInt(int64(r))) {
				return
			}
		}
	}
}

func CodepointsToString(s iter.Seq[Dec]) string {
	var b strings.Builder
	for d := range s {
		if v, ok := d.Int(); ok && utf8.ValidRune(rune(v)) {
			b.WriteRune(rune(v))
		}
	}
	return b.String()
}

func Distinct(s iter.Seq[string]) iter.Seq[string] {
	var out []string
	seen := map[string]bool{}
	for v := range s {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return SliceSeq(out)
}

// FormatInteger : format-integer($n, '00') (images numériques uniquement).
func FormatInteger(n Dec, picture string) string {
	v, ok := n.Int()
	if !ok {
		return ""
	}
	s := strconv.FormatInt(v, 10)
	for len(s) < len(picture) {
		s = "0" + s
	}
	return s
}

func (d *Doc) LocalName(n Node) string {
	if d.IsElem(n) {
		return d.nodes[n].local
	}
	return ""
}

// Name : fn:name(), nom qualifié tel qu'écrit dans le source.
func (d *Doc) Name(n Node) string {
	if d.IsElem(n) {
		return d.nodes[n].qname
	}
	return ""
}

// ---------------------------------------------------------------------------
// Regex (compilées une fois, en variables de paquet dans le code généré)
// ---------------------------------------------------------------------------

func Replace(s string, re *regexp.Regexp, rep string) string {
	return re.ReplaceAllString(s, rep)
}

func Tokenize(s string, re *regexp.Regexp) iter.Seq[string] {
	if s == "" {
		return Empty[string]()
	}
	return SliceSeq(re.Split(s, -1))
}
