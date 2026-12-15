// Code généré par sch2go — NE PAS MODIFIER.

package testpeppol

import (
	"iter"
	"regexp"
	"strings"
	"sync"

	rt "schvalid/schrt"
)

var (
	_ = strings.Contains
	_ = regexp.MustCompile
	_ iter.Seq[int]
	_ sync.Once
)

const (
	AssertsTotal    = 8
	AssertsCompiled = 8
)

// Unsupported liste ce que le générateur n'a pas pu traduire.
var Unsupported = []rt.Unsupported{}

var re0 = regexp.MustCompile("^[A-Z]{3}$")

// nameCode : code entier de chaque nom qualifié utilisé par les règles.
func nameCode(ns, local string) uint16 {
	switch local {
	case "BaseQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 11
		}
	case "DocumentCurrencyCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 1
		}
	case "ID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 3
		}
	case "Invoice":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" {
			return 2
		}
	case "InvoiceLine":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 4
		}
	case "InvoicedQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 8
		}
	case "LegalMonetaryTotal":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 6
		}
	case "LineExtensionAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 7
		}
	case "Note":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 5
		}
	case "Price":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 9
		}
	case "PriceAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 10
		}
	}
	return 0
}

type globals struct {
	d                  *rt.Doc
	ix                 *rt.Index
	g_documentCurrency string
}

func newGlobals(d *rt.Doc, ix *rt.Index) *globals {
	g := &globals{d: d, ix: ix}
	// $documentCurrency := normalize-space(/*/cbc:DocumentCurrencyCode)
	g.g_documentCurrency = rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x1 rt.Node) bool { return d.IsElem(x1) }), func(n2 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2, 1) })))
	return g
}

// contexte : /ubl:Invoice
func m1(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p3, ok := d.Parent(node); return ok && (p3 == 0) }())
}

func r1(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [T-01] normalize-space(cbc:ID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 3))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "T-01", Flag: "fatal", Message: "[T-01] L'identifiant de facture ne doit pas être vide.", Location: d.Location(c0)})
	}
	// [T-02] count(cac:InvoiceLine) >= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 4)), rt.DecInt(1), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "T-02", Flag: "fatal", Message: "[T-02] Une facture doit contenir au moins une ligne.", Location: d.Location(c0)})
	}
	// [T-03] string-length(cbc:Note) > 100
	if rt.CmpNum(rt.StringLength(d.FirstString(ix.Children(c0, 5))), rt.DecInt(100), rt.Gt) {
		*out = append(*out, rt.ValidationError{ID: "T-03", Flag: "warning", Message: "[T-03] La note dépasse 100 caractères.", Location: d.Location(c0)})
	}
}

// contexte : cac:LegalMonetaryTotal
func m2(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 6)
}

func r2(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $lineSum := sum(../cac:InvoiceLine/xs:decimal(cbc:LineExtensionAmount))
	v_lineSum := rt.SumDecs(rt.MapDec(rt.FlatMap(d.ParentSeq(c0), func(n4 rt.Node) iter.Seq[rt.Node] { return ix.Children(n4, 4) }), func(m5 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m5, 7)) }))
	_ = v_lineSum
	// [T-04] xs:decimal(cbc:LineExtensionAmount) = $lineSum
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 7)), v_lineSum, rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "T-04", Flag: "fatal", Message: "[T-04] Le total HT doit égaler la somme des lignes.", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine
func m3(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 4)
}

func r3(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [T-05] xs:decimal(cbc:LineExtensionAmount) = round(xs:decimal(cbc:InvoicedQuantity) * xs:decimal(cac:Price/cbc:PriceAmount) div (if (cac:Price/cbc:BaseQuantity) then xs:decimal(cac:Price/cbc:BaseQuantity) else 1) * 100) div 100
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 7)), rt.Div(rt.Round(rt.Mul(rt.Div(rt.Mul(d.FirstDec(ix.Children(c0, 8)), d.FirstDec(rt.FlatMap(ix.Children(c0, 9), func(n6 rt.Node) iter.Seq[rt.Node] { return ix.Children(n6, 10) }))), func() rt.Dec {
		if rt.Exists(rt.FlatMap(ix.Children(c0, 9), func(n7 rt.Node) iter.Seq[rt.Node] { return ix.Children(n7, 11) })) {
			return d.FirstDec(rt.FlatMap(ix.Children(c0, 9), func(n8 rt.Node) iter.Seq[rt.Node] { return ix.Children(n8, 11) }))
		}
		return rt.DecInt(1)
	}()), rt.DecInt(100))), rt.DecInt(100)), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "T-05", Flag: "fatal", Message: "[T-05] Montant de ligne = quantité × prix (arrondi à 2 décimales).", Location: d.Location(c0)})
	}
	// [T-06] not(cbc:LineExtensionAmount) or string-length(substring-after(cbc:LineExtensionAmount, '.')) <= 2
	if !(!rt.Exists(ix.Children(c0, 7)) || rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 7)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "T-06", Flag: "fatal", Message: "[T-06] Au plus 2 décimales.", Location: d.Location(c0)})
	}
}

// contexte : cbc:*[@currencyID]
func m4(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((d.IsElem(node) && d.NS(node) == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2") && rt.Exists(d.AttrSeq(node, "", "currencyID")))
}

func r4(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [T-07] matches(@currencyID, '^[A-Z]{3}$')
	if !(re0.MatchString(rt.FirstStr(d.AttrSeq(c0, "", "currencyID")))) {
		*out = append(*out, rt.ValidationError{ID: "T-07", Flag: "fatal", Message: "[T-07] Code devise ISO 4217 attendu.", Location: d.Location(c0)})
	}
	// [T-08] @currencyID = $documentCurrency
	if !(rt.AnyStr(d.AttrSeq(c0, "", "currencyID"), g.g_documentCurrency, rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "T-08", Flag: "fatal", Message: "[T-08] Tous les montants doivent être dans la devise du document.", Location: d.Location(c0)})
	}
}

func dispatch(d *rt.Doc, ix *rt.Index, g *globals, n rt.Node, out *[]rt.ValidationError) {
	code := ix.Code(n)
	_ = code
	// pattern "test-rules"
	switch code {
	case 2:
		if m1(d, ix, g, n) {
			r1(d, ix, g, n, out)
		} else if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		}
	case 4:
		if m3(d, ix, g, n) {
			r3(d, ix, g, n, out)
		} else if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		}
	case 6:
		if m2(d, ix, g, n) {
			r2(d, ix, g, n, out)
		} else if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		}
	default:
		if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		}
	}
}

// Validate valide un document parsé, en une seule passe sur ses éléments.
func Validate(d *rt.Doc) []rt.ValidationError {
	ix := rt.NewIndex(d, nameCode)
	g := newGlobals(d, ix)
	var out []rt.ValidationError
	for n := rt.Node(1); int(n) < d.Len(); n++ {
		if d.IsElem(n) {
			dispatch(d, ix, g, n, &out)
		}
	}
	return out
}

// ValidateBytes : parse + Validate.
func ValidateBytes(xml []byte) ([]rt.ValidationError, error) {
	d, err := rt.Parse(xml)
	if err != nil {
		return nil, err
	}
	return Validate(d), nil
}
