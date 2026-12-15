// Code généré par sch2go — NE PAS MODIFIER.

package flux10flux10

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
	AssertsTotal    = 150
	AssertsCompiled = 150
)

// Unsupported liste ce que le générateur n'a pas pu traduire.
var Unsupported = []rt.Unsupported{}

var re0 = regexp.MustCompile("^[a-zA-Z0-9 \\-\\+_/]+$")
var re1 = regexp.MustCompile("^\\d{14}$")
var re2 = regexp.MustCompile("^\\d{9}$")
var re3 = regexp.MustCompile("^\\d{8}$")
var re4 = regexp.MustCompile("^\\d{9,10}$")
var re5 = regexp.MustCompile("^[A-Z]{2}$")
var re6 = regexp.MustCompile("^-?\\d+(\\.\\d{1,2})?$")
var re7 = regexp.MustCompile("^-?\\d+(\\.\\d{1,4})?$")
var re8 = regexp.MustCompile("^\\d+(\\.\\d{1,6})?$")
var re9 = regexp.MustCompile("^[A-Z]{3}$")

// nameCode : code entier de chaque nom qualifié utilisé par les règles.
func nameCode(ns, local string) uint16 {
	switch local {
	case "AllowanceCharge":
		if ns == "" {
			return 40
		}
	case "AllowanceChargeAmount":
		if ns == "" {
			return 53
		}
	case "AllowanceChargeBaseAmount":
		if ns == "" {
			return 54
		}
	case "Amount":
		if ns == "" {
			return 42
		}
	case "BilledQuantity":
		if ns == "" {
			return 50
		}
	case "BusinessProcess":
		if ns == "" {
			return 17
		}
	case "Buyer":
		if ns == "" {
			return 27
		}
	case "CategoryCode":
		if ns == "" {
			return 56
		}
	case "Code":
		if ns == "" {
			return 31
		}
	case "CompanyId":
		if ns == "" {
			return 28
		}
	case "CountryId":
		if ns == "" {
			return 33
		}
	case "CurrencyCode":
		if ns == "" {
			return 46
		}
	case "Date":
		if ns == "" {
			return 35
		}
	case "DateTimeString":
		if ns == "" {
			return 4
		}
	case "Delivery":
		if ns == "" {
			return 36
		}
	case "DueDate":
		if ns == "" {
			return 20
		}
	case "EndDate":
		if ns == "" {
			return 14
		}
	case "ID":
		if ns == "" {
			return 16
		}
	case "Id":
		if ns == "" {
			return 1
		}
	case "Invoice":
		if ns == "" {
			return 15
		}
	case "InvoiceID":
		if ns == "" {
			return 60
		}
	case "InvoicePeriod":
		if ns == "" {
			return 38
		}
	case "IssueDate":
		if ns == "" {
			return 19
		}
	case "IssueDateTime":
		if ns == "" {
			return 5
		}
	case "Issuer":
		if ns == "" {
			return 11
		}
	case "Line":
		if ns == "" {
			return 26
		}
	case "Location":
		if ns == "" {
			return 37
		}
	case "MonetaryTotal":
		if ns == "" {
			return 44
		}
	case "Payment":
		if ns == "" {
			return 61
		}
	case "PaymentsReport":
		if ns == "" {
			return 8
		}
	case "Percent":
		if ns == "" {
			return 48
		}
	case "PostalAddress":
		if ns == "" {
			return 34
		}
	case "Price":
		if ns == "" {
			return 52
		}
	case "PriceAmount":
		if ns == "" {
			return 51
		}
	case "ReferencedDocument":
		if ns == "" {
			return 25
		}
	case "Report":
		if ns == "" {
			return 3
		}
	case "ReportDocument":
		if ns == "" {
			return 2
		}
	case "ReportPeriod":
		if ns == "" {
			return 13
		}
	case "RoleCode":
		if ns == "" {
			return 10
		}
	case "Seller":
		if ns == "" {
			return 29
		}
	case "SellerTaxRepresentative":
		if ns == "" {
			return 32
		}
	case "Sender":
		if ns == "" {
			return 9
		}
	case "StartDate":
		if ns == "" {
			return 12
		}
	case "SubTotals":
		if ns == "" {
			return 62
		}
	case "TaxAmount":
		if ns == "" {
			return 45
		}
	case "TaxCategory":
		if ns == "" {
			return 23
		}
	case "TaxCategoryCode":
		if ns == "" {
			return 39
		}
	case "TaxDueDateTypeCode":
		if ns == "" {
			return 21
		}
	case "TaxExclusiveAmount":
		if ns == "" {
			return 43
		}
	case "TaxExemptionReason":
		if ns == "" {
			return 49
		}
	case "TaxExemptionReasonCode":
		if ns == "" {
			return 24
		}
	case "TaxPercent":
		if ns == "" {
			return 41
		}
	case "TaxRegistrationId":
		if ns == "" {
			return 30
		}
	case "TaxSubTotal":
		if ns == "" {
			return 22
		}
	case "TaxSubtotal":
		if ns == "" {
			return 57
		}
	case "TaxTotal":
		if ns == "" {
			return 58
		}
	case "TaxableAmount":
		if ns == "" {
			return 47
		}
	case "Transactions":
		if ns == "" {
			return 55
		}
	case "TransactionsCurrency":
		if ns == "" {
			return 59
		}
	case "TransactionsReport":
		if ns == "" {
			return 7
		}
	case "TypeCode":
		if ns == "" {
			return 6
		}
	case "TypeID":
		if ns == "" {
			return 18
		}
	}
	return 0
}

type globals struct {
	d    *rt.Doc
	ix   *rt.Index
	h0v  []rt.Node
	h0ok bool
	h1v  []rt.Node
	h1ok bool
}

func newGlobals(d *rt.Doc, ix *rt.Index) *globals {
	g := &globals{d: d, ix: ix}
	return g
}

func (g *globals) h0() iter.Seq[rt.Node] {
	if !g.h0ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h0v = rt.Collect(rt.FlatMap(ix.Children(rt.Node(0), 3), func(n13 rt.Node) iter.Seq[rt.Node] { return ix.Children(n13, 7) }))
		g.h0ok = true
	}
	return rt.SliceSeq(g.h0v)
}

func (g *globals) h1() iter.Seq[rt.Node] {
	if !g.h1ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h1v = rt.Collect(rt.FlatMap(ix.Children(rt.Node(0), 3), func(n14 rt.Node) iter.Seq[rt.Node] { return ix.Children(n14, 8) }))
		g.h1ok = true
	}
	return rt.SliceSeq(g.h1v)
}

// contexte : /Report/ReportDocument/Id
func m1(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 1) && func() bool {
		p1, ok := d.Parent(node)
		return ok && ((ix.Code(p1) == 2) && func() bool {
			p2, ok := d.Parent(p1)
			return ok && ((ix.Code(p2) == 3) && func() bool { p3, ok := d.Parent(p2); return ok && (p3 == 0) }())
		}())
	}())
}

func r1(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $v := string(.)
	v_v := d.StringValue(c0)
	_ = v_v
	// [] string-length($v) <= 50
	if !(rt.CmpNum(rt.StringLength(v_v), rt.DecInt(50), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.104] L'identifiant de transmission ne peut pas dépasser 50 caractères. | Source : Annexe 7 v1.8 G1.104", Location: d.Location(c0)})
	}
	// [] not(starts-with($v, ' ') or ends-with($v, ' '))
	if !(!(strings.HasPrefix(v_v, " ") || strings.HasSuffix(v_v, " "))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.104] L'identifiant de transmission ne peut pas commencer ni terminer par un espace. | Source : Annexe 7 v1.8 G1.104", Location: d.Location(c0)})
	}
	// [] not(contains($v, '  '))
	if !(!strings.Contains(v_v, "  ")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.104] L'identifiant de transmission ne peut pas contenir d'espaces consécutifs. | Source : Annexe 7 v1.8 G1.104", Location: d.Location(c0)})
	}
	// [] matches($v, '^[a-zA-Z0-9 \-\+_/]+$')
	if !(re0.MatchString(v_v)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.104] L'identifiant de transmission contient des caractères non autorisés. | Source : Annexe 7 v1.8 G1.104", Location: d.Location(c0)})
	}
}

// contexte : /Report/ReportDocument/IssueDateTime/DateTimeString
func m2(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool {
		p4, ok := d.Parent(node)
		return ok && ((ix.Code(p4) == 5) && func() bool {
			p5, ok := d.Parent(p4)
			return ok && ((ix.Code(p5) == 2) && func() bool {
				p6, ok := d.Parent(p5)
				return ok && ((ix.Code(p6) == 3) && func() bool { p7, ok := d.Parent(p6); return ok && (p7 == 0) }())
			}())
		}())
	}())
}

func r2(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{14}$')
	if !(re1.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G7.53] La date-heure de transmission doit être au format AAAAMMJJHHMMSS. | Source : Annexe 7 v1.8 G7.53", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{14}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re1.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date-heure de transmission doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/ReportDocument/TypeCode
func m3(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool {
		p8, ok := d.Parent(node)
		return ok && ((ix.Code(p8) == 2) && func() bool {
			p9, ok := d.Parent(p8)
			return ok && ((ix.Code(p9) == 3) && func() bool { p10, ok := d.Parent(p9); return ok && (p10 == 0) }())
		}())
	}())
}

func r3(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] . = ('IN', 'RE')
	if !(rt.AnyStr(rt.Of("IN", "RE"), d.StringValue(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G8.01] Le type de transmission doit être IN (initiale) ou RE (rectificative). | Source : Annexe 7 v1.8 G8.01", Location: d.Location(c0)})
	}
}

// contexte : /Report/ReportDocument
func m4(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool {
		p11, ok := d.Parent(node)
		return ok && ((ix.Code(p11) == 3) && func() bool { p12, ok := d.Parent(p11); return ok && (p12 == 0) }())
	}())
}

func r4(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] count((/Report/TransactionsReport, /Report/PaymentsReport)) = 1
	if !(rt.CmpNum(rt.Count(rt.Chain(g.h0(), g.h1())), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.29] La transmission doit contenir exactement un rapport : soit un rapport de transactions (TB-2), soit un rapport de paiements (TB-3), mais pas les deux. | Source : Annexe 7 v1.8 G6.29", Location: d.Location(c0)})
	}
}

// contexte : /Report/ReportDocument/Sender/Id
func m5(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 1) && func() bool {
		p15, ok := d.Parent(node)
		return ok && ((ix.Code(p15) == 9) && func() bool {
			p16, ok := d.Parent(p15)
			return ok && ((ix.Code(p16) == 2) && func() bool {
				p17, ok := d.Parent(p16)
				return ok && ((ix.Code(p17) == 3) && func() bool { p18, ok := d.Parent(p17); return ok && (p18 == 0) }())
			}())
		}())
	}())
}

func r5(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeId = '0238'
	if !(rt.AnyStr(d.AttrSeq(c0, "", "schemeId"), "0238", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.22] Le type d'identifiant de l'émetteur doit être 0238 (plateforme agréée). | Source : Annexe 7 v1.8 G6.22", Location: d.Location(c0)})
	}
	// [] string-length(.) = 4
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(4), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.22] Le matricule de la plateforme émettrice doit comporter exactement 4 caractères. | Source : Annexe 7 v1.8 G6.22", Location: d.Location(c0)})
	}
}

// contexte : /Report/ReportDocument/Sender/RoleCode
func m6(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 10) && func() bool {
		p19, ok := d.Parent(node)
		return ok && ((ix.Code(p19) == 9) && func() bool {
			p20, ok := d.Parent(p19)
			return ok && ((ix.Code(p20) == 2) && func() bool {
				p21, ok := d.Parent(p20)
				return ok && ((ix.Code(p21) == 3) && func() bool { p22, ok := d.Parent(p21); return ok && (p22 == 0) }())
			}())
		}())
	}())
}

func r6(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] . = 'WK'
	if !(rt.CmpStr(d.StringValue(c0), "WK", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G7.51] Le code rôle de l'émetteur doit être WK (plateforme agréée). | Source : Annexe 7 v1.8 G7.51", Location: d.Location(c0)})
	}
}

// contexte : /Report/ReportDocument/Issuer/Id
func m7(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 1) && func() bool {
		p23, ok := d.Parent(node)
		return ok && ((ix.Code(p23) == 11) && func() bool {
			p24, ok := d.Parent(p23)
			return ok && ((ix.Code(p24) == 2) && func() bool {
				p25, ok := d.Parent(p24)
				return ok && ((ix.Code(p25) == 3) && func() bool { p26, ok := d.Parent(p25); return ok && (p26 == 0) }())
			}())
		}())
	}())
}

func r7(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeId = '0002'
	if !(rt.AnyStr(d.AttrSeq(c0, "", "schemeId"), "0002", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.26] Le type d'identifiant du déclarant doit être 0002 (SIREN). | Source : Annexe 7 v1.8 G6.26", Location: d.Location(c0)})
	}
	// [] matches(., '^\d{9}$')
	if !(re2.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.26] Le SIREN du déclarant doit comporter exactement 9 caractères numériques. | Source : Annexe 7 v1.8 G6.26", Location: d.Location(c0)})
	}
}

// contexte : /Report/ReportDocument/Issuer/RoleCode
func m8(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 10) && func() bool {
		p27, ok := d.Parent(node)
		return ok && ((ix.Code(p27) == 11) && func() bool {
			p28, ok := d.Parent(p27)
			return ok && ((ix.Code(p28) == 2) && func() bool {
				p29, ok := d.Parent(p28)
				return ok && ((ix.Code(p29) == 3) && func() bool { p30, ok := d.Parent(p29); return ok && (p30 == 0) }())
			}())
		}())
	}())
}

func r8(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] . = ('BY', 'SE')
	if !(rt.AnyStr(rt.Of("BY", "SE"), d.StringValue(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G7.52] Le code rôle du déclarant doit être BY (acheteur) ou SE (vendeur). | Source : Annexe 7 v1.8 G7.52", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/ReportPeriod/StartDate
func m9(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool {
		p31, ok := d.Parent(node)
		return ok && ((ix.Code(p31) == 13) && func() bool {
			p32, ok := d.Parent(p31)
			return ok && ((ix.Code(p32) == 7) && func() bool {
				p33, ok := d.Parent(p32)
				return ok && ((ix.Code(p33) == 3) && func() bool { p34, ok := d.Parent(p33); return ok && (p34 == 0) }())
			}())
		}())
	}())
}

func r9(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] {name()} : la date de début de période de transmission doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] {name()} : l'année doit être comprise entre 2000 et 2099 (début période transmission). | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/ReportPeriod/EndDate
func m10(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool {
		p35, ok := d.Parent(node)
		return ok && ((ix.Code(p35) == 13) && func() bool {
			p36, ok := d.Parent(p35)
			return ok && ((ix.Code(p36) == 7) && func() bool {
				p37, ok := d.Parent(p36)
				return ok && ((ix.Code(p37) == 3) && func() bool { p38, ok := d.Parent(p37); return ok && (p38 == 0) }())
			}())
		}())
	}())
}

func r10(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] {name()} : la date de fin de période de transmission doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] {name()} : l'année doit être comprise entre 2000 et 2099 (fin période transmission). | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/ReportPeriod[StartDate and EndDate]
func m11(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 13) && (rt.Exists(ix.Children(node, 12)) && rt.Exists(ix.Children(node, 14))) && func() bool {
		p39, ok := d.Parent(node)
		return ok && ((ix.Code(p39) == 7) && func() bool {
			p40, ok := d.Parent(p39)
			return ok && ((ix.Code(p40) == 3) && func() bool { p41, ok := d.Parent(p40); return ok && (p41 == 0) }())
		}())
	}())
}

func r11(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] EndDate > StartDate
	if !(rt.AnyStr2(d.Strings(ix.Children(c0, 14)), d.Strings(ix.Children(c0, 12)), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.25] La date de fin de période de transmission ne peut pas être antérieure ou égale à la date de début. | Source : Annexe 7 v1.8 G6.25", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/TypeCode
func m12(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool {
		p42, ok := d.Parent(node)
		return ok && ((ix.Code(p42) == 15) && func() bool {
			p43, ok := d.Parent(p42)
			return ok && ((ix.Code(p43) == 7) && func() bool {
				p44, ok := d.Parent(p43)
				return ok && ((ix.Code(p44) == 3) && func() bool { p45, ok := d.Parent(p44); return ok && (p45 == 0) }())
			}())
		}())
	}())
}

func r12(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] . = ('261','380','381','384','386','389','393','396','471','472','473','500','501','502','503')
	if !(rt.AnyStr(rt.Of("261", "380", "381", "384", "386", "389", "393", "396", "471", "472", "473", "500", "501", "502", "503"), d.StringValue(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.01] Le type de facture n'est pas autorisé par le PPF. | Source : Annexe 7 v1.8 G1.01", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/BusinessProcess/ID
func m13(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 16) && func() bool {
		p46, ok := d.Parent(node)
		return ok && ((ix.Code(p46) == 17) && func() bool {
			p47, ok := d.Parent(p46)
			return ok && ((ix.Code(p47) == 15) && func() bool {
				p48, ok := d.Parent(p47)
				return ok && ((ix.Code(p48) == 7) && func() bool {
					p49, ok := d.Parent(p48)
					return ok && ((ix.Code(p49) == 3) && func() bool { p50, ok := d.Parent(p49); return ok && (p50 == 0) }())
				}())
			}())
		}())
	}())
}

func r13(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] . = ('B1','S1','M1','B2','S2','M2','B4','S4','M4','S5','S6','B7','S7')
	if !(rt.AnyStr(rt.Of("B1", "S1", "M1", "B2", "S2", "M2", "B4", "S4", "M4", "S5", "S6", "B7", "S7"), d.StringValue(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.02] Le cadre de facturation n'est pas autorisé. | Source : Annexe 7 v1.8 G1.02", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice
func m14(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && func() bool {
		p51, ok := d.Parent(node)
		return ok && ((ix.Code(p51) == 7) && func() bool {
			p52, ok := d.Parent(p51)
			return ok && ((ix.Code(p52) == 3) && func() bool { p53, ok := d.Parent(p52); return ok && (p53 == 0) }())
		}())
	}())
}

func r14(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] not(BusinessProcess/ID = ('B4','S4','M4') and                         TypeCode = ('386','500','503'))
	if !(!(rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 17), func(n54 rt.Node) iter.Seq[rt.Node] { return ix.Children(n54, 16) })), rt.Of("B4", "S4", "M4"), rt.Eq) && rt.AnyStr2(d.Strings(ix.Children(c0, 6)), rt.Of("386", "500", "503"), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.60] Le type de facture est incompatible avec le cadre de facturation (acomptes interdits avec B4/S4/M4). | Source : Annexe 7 v1.8 G1.60", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/BusinessProcess/TypeID
func m15(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && func() bool {
		p55, ok := d.Parent(node)
		return ok && ((ix.Code(p55) == 17) && func() bool {
			p56, ok := d.Parent(p55)
			return ok && ((ix.Code(p56) == 15) && func() bool {
				p57, ok := d.Parent(p56)
				return ok && ((ix.Code(p57) == 7) && func() bool {
					p58, ok := d.Parent(p57)
					return ok && ((ix.Code(p58) == 3) && func() bool { p59, ok := d.Parent(p58); return ok && (p59 == 0) }())
				}())
			}())
		}())
	}())
}

func r15(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] . = 'urn.cpro.gouv.fr:1p0:ereporting'
	if !(rt.CmpStr(d.StringValue(c0), "urn.cpro.gouv.fr:1p0:ereporting", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[S1.12] L'identifiant de profil doit être urn.cpro.gouv.fr:1p0:ereporting. | Source : Annexe 7 v1.8 S1.12", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/ID
func m16(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 16) && func() bool {
		p60, ok := d.Parent(node)
		return ok && ((ix.Code(p60) == 15) && func() bool {
			p61, ok := d.Parent(p60)
			return ok && ((ix.Code(p61) == 7) && func() bool {
				p62, ok := d.Parent(p61)
				return ok && ((ix.Code(p62) == 3) && func() bool { p63, ok := d.Parent(p62); return ok && (p63 == 0) }())
			}())
		}())
	}())
}

func r16(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $v := string(.)
	v_v := d.StringValue(c0)
	_ = v_v
	// [] string-length($v) <= 35
	if !(rt.CmpNum(rt.StringLength(v_v), rt.DecInt(35), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de facture ne peut pas dépasser 35 caractères. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
	// [] not(starts-with($v, ' ') or ends-with($v, ' '))
	if !(!(strings.HasPrefix(v_v, " ") || strings.HasSuffix(v_v, " "))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de facture ne peut pas commencer ni terminer par un espace. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
	// [] not(contains($v, '  '))
	if !(!strings.Contains(v_v, "  ")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de facture ne peut pas contenir d'espaces consécutifs. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
	// [] matches($v, '^[a-zA-Z0-9 \-\+_/]+$')
	if !(re0.MatchString(v_v)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de facture contient des caractères non autorisés. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/IssueDate
func m17(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool {
		p64, ok := d.Parent(node)
		return ok && ((ix.Code(p64) == 15) && func() bool {
			p65, ok := d.Parent(p64)
			return ok && ((ix.Code(p65) == 7) && func() bool {
				p66, ok := d.Parent(p65)
				return ok && ((ix.Code(p66) == 3) && func() bool { p67, ok := d.Parent(p66); return ok && (p67 == 0) }())
			}())
		}())
	}())
}

func r17(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date d'émission de la facture doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date d'émission de la facture doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/DueDate
func m18(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && func() bool {
		p68, ok := d.Parent(node)
		return ok && ((ix.Code(p68) == 15) && func() bool {
			p69, ok := d.Parent(p68)
			return ok && ((ix.Code(p69) == 7) && func() bool {
				p70, ok := d.Parent(p69)
				return ok && ((ix.Code(p70) == 3) && func() bool { p71, ok := d.Parent(p70); return ok && (p71 == 0) }())
			}())
		}())
	}())
}

func r18(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date d'échéance de la facture doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date d'échéance de la facture doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/TaxDueDateTypeCode
func m19(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 21) && func() bool {
		p72, ok := d.Parent(node)
		return ok && ((ix.Code(p72) == 15) && func() bool {
			p73, ok := d.Parent(p72)
			return ok && ((ix.Code(p73) == 7) && func() bool {
				p74, ok := d.Parent(p73)
				return ok && ((ix.Code(p74) == 3) && func() bool { p75, ok := d.Parent(p74); return ok && (p75 == 0) }())
			}())
		}())
	}())
}

func r19(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] . = ('5','29','72','3','35','432')
	if !(rt.AnyStr(rt.Of("5", "29", "72", "3", "35", "432"), d.StringValue(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[P1.11] Le code d'exigibilité de la TVA doit appartenir à UNTDID 2475 (5, 29, 72) ou UNTDID 2005 (3, 35, 432). | Source : Annexe 7 v1.8 P1.11", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice
func m20(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && func() bool {
		p76, ok := d.Parent(node)
		return ok && ((ix.Code(p76) == 7) && func() bool {
			p77, ok := d.Parent(p76)
			return ok && ((ix.Code(p77) == 3) && func() bool { p78, ok := d.Parent(p77); return ok && (p78 == 0) }())
		}())
	}())
}

func r20(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] not(TaxSubTotal/TaxCategory/TaxExemptionReasonCode = 'VATEX-FR-CNWVAT')                     or TypeCode = ('261','381','396')
	if !(!rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(c0, 22), func(n79 rt.Node) iter.Seq[rt.Node] { return ix.Children(n79, 23) }), func(n80 rt.Node) iter.Seq[rt.Node] { return ix.Children(n80, 24) })), "VATEX-FR-CNWVAT", rt.Eq) || rt.AnyStr2(d.Strings(ix.Children(c0, 6)), rt.Of("261", "381", "396"), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.21] Le code VATEX-FR-CNWVAT est réservé aux avoirs (types 261, 381, 396). | Source : Annexe 7 v1.8 G6.21", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice[TypeCode = ('384','471','472','473')]
func m21(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyStr2(d.Strings(ix.Children(node, 6)), rt.Of("384", "471", "472", "473"), rt.Eq) && func() bool {
		p81, ok := d.Parent(node)
		return ok && ((ix.Code(p81) == 7) && func() bool {
			p82, ok := d.Parent(p81)
			return ok && ((ix.Code(p82) == 3) && func() bool { p83, ok := d.Parent(p82); return ok && (p83 == 0) }())
		}())
	}())
}

func r21(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] count(ReferencedDocument) = 1 and ReferencedDocument/IssueDate
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 25)), rt.DecInt(1), rt.Eq) && rt.Exists(rt.FlatMap(ix.Children(c0, 25), func(n84 rt.Node) iter.Seq[rt.Node] { return ix.Children(n84, 19) }))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.32] Une facture rectificative doit comporter une et une seule référence de facture antérieure avec sa date. | Source : Annexe 7 v1.8 G1.32", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice[TypeCode = ('261','381','396','502','503')]
func m22(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyStr2(d.Strings(ix.Children(node, 6)), rt.Of("261", "381", "396", "502", "503"), rt.Eq) && func() bool {
		p85, ok := d.Parent(node)
		return ok && ((ix.Code(p85) == 7) && func() bool {
			p86, ok := d.Parent(p85)
			return ok && ((ix.Code(p86) == 3) && func() bool { p87, ok := d.Parent(p86); return ok && (p87 == 0) }())
		}())
	}())
}

func r22(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] (count(ReferencedDocument) >= 1 and ReferencedDocument/IssueDate)                     or (exists(Line) and                         (every $l in Line satisfies                            (exists($l/ReferencedDocument/ID) and                            exists($l/ReferencedDocument/IssueDate))))
	if !((rt.CmpNum(rt.Count(ix.Children(c0, 25)), rt.DecInt(1), rt.Ge) && rt.Exists(rt.FlatMap(ix.Children(c0, 25), func(n88 rt.Node) iter.Seq[rt.Node] { return ix.Children(n88, 19) }))) || (rt.Exists(ix.Children(c0, 26)) && rt.All(ix.Children(c0, 26), func(v89 rt.Node) bool {
		return (rt.Exists(rt.FlatMap(ix.Children(v89, 25), func(n90 rt.Node) iter.Seq[rt.Node] { return ix.Children(n90, 16) })) && rt.Exists(rt.FlatMap(ix.Children(v89, 25), func(n91 rt.Node) iter.Seq[rt.Node] { return ix.Children(n91, 19) })))
	}))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.32] Un avoir doit comporter au moins une référence de facture antérieure avec sa date, en entête ou sur chaque ligne. | Source : Annexe 7 v1.8 G1.32", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice
func m23(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && func() bool {
		p92, ok := d.Parent(node)
		return ok && ((ix.Code(p92) == 7) && func() bool {
			p93, ok := d.Parent(p92)
			return ok && ((ix.Code(p93) == 3) && func() bool { p94, ok := d.Parent(p93); return ok && (p94 == 0) }())
		}())
	}())
}

func r23(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] Buyer/CompanyId
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 27), func(n95 rt.Node) iter.Seq[rt.Node] { return ix.Children(n95, 28) }))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.28] L'identifiant de l'acheteur est obligatoire pour une transmission B2B international. | Source : Annexe 7 v1.8 G6.28", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/ReferencedDocument/IssueDate
func m24(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool {
		p96, ok := d.Parent(node)
		return ok && ((ix.Code(p96) == 25) && func() bool {
			p97, ok := d.Parent(p96)
			return ok && ((ix.Code(p97) == 15) && func() bool {
				p98, ok := d.Parent(p97)
				return ok && ((ix.Code(p98) == 7) && func() bool {
					p99, ok := d.Parent(p98)
					return ok && ((ix.Code(p99) == 3) && func() bool { p100, ok := d.Parent(p99); return ok && (p100 == 0) }())
				}())
			}())
		}())
	}())
}

func r24(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date de la facture antérieure doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date de la facture antérieure doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/ReferencedDocument/ID
func m25(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 16) && func() bool {
		p101, ok := d.Parent(node)
		return ok && ((ix.Code(p101) == 25) && func() bool {
			p102, ok := d.Parent(p101)
			return ok && ((ix.Code(p102) == 15) && func() bool {
				p103, ok := d.Parent(p102)
				return ok && ((ix.Code(p103) == 7) && func() bool {
					p104, ok := d.Parent(p103)
					return ok && ((ix.Code(p104) == 3) && func() bool { p105, ok := d.Parent(p104); return ok && (p105 == 0) }())
				}())
			}())
		}())
	}())
}

func r25(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $v := string(.)
	v_v := d.StringValue(c0)
	_ = v_v
	// [] string-length($v) <= 35
	if !(rt.CmpNum(rt.StringLength(v_v), rt.DecInt(35), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de la facture antérieure ne peut pas dépasser 35 caractères. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
	// [] not(starts-with($v, ' ') or ends-with($v, ' '))
	if !(!(strings.HasPrefix(v_v, " ") || strings.HasSuffix(v_v, " "))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de la facture antérieure ne peut pas commencer ni terminer par un espace. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
	// [] not(contains($v, '  '))
	if !(!strings.Contains(v_v, "  ")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de la facture antérieure ne peut pas contenir d'espaces consécutifs. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
	// [] matches($v, '^[a-zA-Z0-9 \-\+_/]+$')
	if !(re0.MatchString(v_v)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de la facture antérieure contient des caractères non autorisés. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Seller/CompanyId
func m26(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && func() bool {
		p106, ok := d.Parent(node)
		return ok && ((ix.Code(p106) == 29) && func() bool {
			p107, ok := d.Parent(p106)
			return ok && ((ix.Code(p107) == 15) && func() bool {
				p108, ok := d.Parent(p107)
				return ok && ((ix.Code(p108) == 7) && func() bool {
					p109, ok := d.Parent(p108)
					return ok && ((ix.Code(p109) == 3) && func() bool { p110, ok := d.Parent(p109); return ok && (p110 == 0) }())
				}())
			}())
		}())
	}())
}

func r26(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeId = ('0002','0223','0227','0228','0229')
	if !(rt.AnyStr2(d.AttrSeq(c0, "", "schemeId"), rt.Of("0002", "0223", "0227", "0228", "0229"), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.19] Le type d'identifiant du vendeur doit être 0002, 0223, 0227, 0228 ou 0229. | Source : Annexe 7 v1.8 G2.19", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Seller/CompanyId[@schemeId = '0002']
func m27(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && rt.AnyStr(d.AttrSeq(node, "", "schemeId"), "0002", rt.Eq) && func() bool {
		p111, ok := d.Parent(node)
		return ok && ((ix.Code(p111) == 29) && func() bool {
			p112, ok := d.Parent(p111)
			return ok && ((ix.Code(p112) == 15) && func() bool {
				p113, ok := d.Parent(p112)
				return ok && ((ix.Code(p113) == 7) && func() bool {
					p114, ok := d.Parent(p113)
					return ok && ((ix.Code(p114) == 3) && func() bool { p115, ok := d.Parent(p114); return ok && (p115 == 0) }())
				}())
			}())
		}())
	}())
}

func r27(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{9}$')
	if !(re2.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.19] L'identifiant vendeur de type 0002 (SIREN) doit comporter exactement 9 chiffres. | Source : Annexe 7 v1.8 G2.19", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Seller/CompanyId[@schemeId = '0223']
func m28(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && rt.AnyStr(d.AttrSeq(node, "", "schemeId"), "0223", rt.Eq) && func() bool {
		p116, ok := d.Parent(node)
		return ok && ((ix.Code(p116) == 29) && func() bool {
			p117, ok := d.Parent(p116)
			return ok && ((ix.Code(p117) == 15) && func() bool {
				p118, ok := d.Parent(p117)
				return ok && ((ix.Code(p118) == 7) && func() bool {
					p119, ok := d.Parent(p118)
					return ok && ((ix.Code(p119) == 3) && func() bool { p120, ok := d.Parent(p119); return ok && (p120 == 0) }())
				}())
			}())
		}())
	}())
}

func r28(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] string-length(.) <= 18
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(18), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.19] L'identifiant vendeur de type 0223 (UE_HORS_FRANCE) ne peut pas dépasser 18 caractères. | Source : Annexe 7 v1.8 G2.19", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Seller/CompanyId[@schemeId = '0227']
func m29(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && rt.AnyStr(d.AttrSeq(node, "", "schemeId"), "0227", rt.Eq) && func() bool {
		p121, ok := d.Parent(node)
		return ok && ((ix.Code(p121) == 29) && func() bool {
			p122, ok := d.Parent(p121)
			return ok && ((ix.Code(p122) == 15) && func() bool {
				p123, ok := d.Parent(p122)
				return ok && ((ix.Code(p123) == 7) && func() bool {
					p124, ok := d.Parent(p123)
					return ok && ((ix.Code(p124) == 3) && func() bool { p125, ok := d.Parent(p124); return ok && (p125 == 0) }())
				}())
			}())
		}())
	}())
}

func r29(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] string-length(.) <= 18
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(18), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.19] L'identifiant vendeur de type 0227 (HORS_UE) ne peut pas dépasser 18 caractères. | Source : Annexe 7 v1.8 G2.19", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Seller/CompanyId[@schemeId = '0228']
func m30(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && rt.AnyStr(d.AttrSeq(node, "", "schemeId"), "0228", rt.Eq) && func() bool {
		p126, ok := d.Parent(node)
		return ok && ((ix.Code(p126) == 29) && func() bool {
			p127, ok := d.Parent(p126)
			return ok && ((ix.Code(p127) == 15) && func() bool {
				p128, ok := d.Parent(p127)
				return ok && ((ix.Code(p128) == 7) && func() bool {
					p129, ok := d.Parent(p128)
					return ok && ((ix.Code(p129) == 3) && func() bool { p130, ok := d.Parent(p129); return ok && (p130 == 0) }())
				}())
			}())
		}())
	}())
}

func r30(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{9,10}$')
	if !(re4.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.19] L'identifiant vendeur de type 0228 (RIDET) doit comporter 9 ou 10 chiffres. | Source : Annexe 7 v1.8 G2.19", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Seller/CompanyId[@schemeId = '0229']
func m31(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && rt.AnyStr(d.AttrSeq(node, "", "schemeId"), "0229", rt.Eq) && func() bool {
		p131, ok := d.Parent(node)
		return ok && ((ix.Code(p131) == 29) && func() bool {
			p132, ok := d.Parent(p131)
			return ok && ((ix.Code(p132) == 15) && func() bool {
				p133, ok := d.Parent(p132)
				return ok && ((ix.Code(p133) == 7) && func() bool {
					p134, ok := d.Parent(p133)
					return ok && ((ix.Code(p134) == 3) && func() bool { p135, ok := d.Parent(p134); return ok && (p135 == 0) }())
				}())
			}())
		}())
	}())
}

func r31(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{9}$')
	if !(re2.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.19] L'identifiant vendeur de type 0229 (TAHITI) doit comporter exactement 9 chiffres. | Source : Annexe 7 v1.8 G2.19", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Seller[CompanyId/@schemeId = ('0002','0223')]
func m32(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 29) && rt.AnyStr2(rt.FlatMap(ix.Children(node, 28), func(n136 rt.Node) iter.Seq[string] { return d.AttrSeq(n136, "", "schemeId") }), rt.Of("0002", "0223"), rt.Eq) && func() bool {
		p137, ok := d.Parent(node)
		return ok && ((ix.Code(p137) == 15) && func() bool {
			p138, ok := d.Parent(p137)
			return ok && ((ix.Code(p138) == 7) && func() bool {
				p139, ok := d.Parent(p138)
				return ok && ((ix.Code(p139) == 3) && func() bool { p140, ok := d.Parent(p139); return ok && (p140 == 0) }())
			}())
		}())
	}())
}

func r32(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] TaxRegistrationId
	if !(rt.Exists(ix.Children(c0, 30))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.33] L'identifiant TVA du vendeur est obligatoire quand le type d'identifiant est 0002 ou 0223. | Source : Annexe 7 v1.8 G2.33", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Seller/TaxRegistrationId
func m33(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 30) && func() bool {
		p141, ok := d.Parent(node)
		return ok && ((ix.Code(p141) == 29) && func() bool {
			p142, ok := d.Parent(p141)
			return ok && ((ix.Code(p142) == 15) && func() bool {
				p143, ok := d.Parent(p142)
				return ok && ((ix.Code(p143) == 7) && func() bool {
					p144, ok := d.Parent(p143)
					return ok && ((ix.Code(p144) == 3) && func() bool { p145, ok := d.Parent(p144); return ok && (p145 == 0) }())
				}())
			}())
		}())
	}())
}

func r33(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @qualifyingId = 'VAT'
	if !(rt.AnyStr(d.AttrSeq(c0, "", "qualifyingId"), "VAT", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.33] Le qualifiant de l'identifiant TVA du vendeur doit être VAT. | Source : Annexe 7 v1.8 G2.33", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice[TaxSubTotal/TaxCategory/Code = 'E']
func m34(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(node, 22), func(n146 rt.Node) iter.Seq[rt.Node] { return ix.Children(n146, 23) }), func(n147 rt.Node) iter.Seq[rt.Node] { return ix.Children(n147, 31) })), "E", rt.Eq) && func() bool {
		p148, ok := d.Parent(node)
		return ok && ((ix.Code(p148) == 7) && func() bool {
			p149, ok := d.Parent(p148)
			return ok && ((ix.Code(p149) == 3) && func() bool { p150, ok := d.Parent(p149); return ok && (p150 == 0) }())
		}())
	}())
}

func r34(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] Seller/TaxRegistrationId or                     SellerTaxRepresentative/TaxRegistrationId
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 29), func(n151 rt.Node) iter.Seq[rt.Node] { return ix.Children(n151, 30) })) || rt.Exists(rt.FlatMap(ix.Children(c0, 32), func(n152 rt.Node) iter.Seq[rt.Node] { return ix.Children(n152, 30) }))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.102] L'identifiant TVA du vendeur ou du représentant fiscal est obligatoire quand un code de catégorie TVA \"E\" est présent. | Source : Annexe 7 v1.8 G1.102", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Seller/PostalAddress/CountryId
func m35(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 33) && func() bool {
		p153, ok := d.Parent(node)
		return ok && ((ix.Code(p153) == 34) && func() bool {
			p154, ok := d.Parent(p153)
			return ok && ((ix.Code(p154) == 29) && func() bool {
				p155, ok := d.Parent(p154)
				return ok && ((ix.Code(p155) == 15) && func() bool {
					p156, ok := d.Parent(p155)
					return ok && ((ix.Code(p156) == 7) && func() bool {
						p157, ok := d.Parent(p156)
						return ok && ((ix.Code(p157) == 3) && func() bool { p158, ok := d.Parent(p157); return ok && (p158 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r35(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^[A-Z]{2}$')
	if !(re5.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.01] {name()} : doit être au format ISO 3166 alpha-2 (existence dans le référentiel non contrôlée). | Source : Annexe 7 v1.8 G2.01", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Buyer/CompanyId
func m36(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && func() bool {
		p159, ok := d.Parent(node)
		return ok && ((ix.Code(p159) == 27) && func() bool {
			p160, ok := d.Parent(p159)
			return ok && ((ix.Code(p160) == 15) && func() bool {
				p161, ok := d.Parent(p160)
				return ok && ((ix.Code(p161) == 7) && func() bool {
					p162, ok := d.Parent(p161)
					return ok && ((ix.Code(p162) == 3) && func() bool { p163, ok := d.Parent(p162); return ok && (p163 == 0) }())
				}())
			}())
		}())
	}())
}

func r36(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeId = ('0002','0223','0227','0228','0229')
	if !(rt.AnyStr2(d.AttrSeq(c0, "", "schemeId"), rt.Of("0002", "0223", "0227", "0228", "0229"), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.19] Le type d'identifiant de l'acheteur doit être 0002, 0223, 0227, 0228 ou 0229. | Source : Annexe 7 v1.8 G2.19", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Buyer/CompanyId[@schemeId = '0002']
func m37(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && rt.AnyStr(d.AttrSeq(node, "", "schemeId"), "0002", rt.Eq) && func() bool {
		p164, ok := d.Parent(node)
		return ok && ((ix.Code(p164) == 27) && func() bool {
			p165, ok := d.Parent(p164)
			return ok && ((ix.Code(p165) == 15) && func() bool {
				p166, ok := d.Parent(p165)
				return ok && ((ix.Code(p166) == 7) && func() bool {
					p167, ok := d.Parent(p166)
					return ok && ((ix.Code(p167) == 3) && func() bool { p168, ok := d.Parent(p167); return ok && (p168 == 0) }())
				}())
			}())
		}())
	}())
}

func r37(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{9}$')
	if !(re2.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.19] L'identifiant acheteur de type 0002 (SIREN) doit comporter exactement 9 chiffres. | Source : Annexe 7 v1.8 G2.19", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Buyer/CompanyId[@schemeId = '0223']
func m38(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && rt.AnyStr(d.AttrSeq(node, "", "schemeId"), "0223", rt.Eq) && func() bool {
		p169, ok := d.Parent(node)
		return ok && ((ix.Code(p169) == 27) && func() bool {
			p170, ok := d.Parent(p169)
			return ok && ((ix.Code(p170) == 15) && func() bool {
				p171, ok := d.Parent(p170)
				return ok && ((ix.Code(p171) == 7) && func() bool {
					p172, ok := d.Parent(p171)
					return ok && ((ix.Code(p172) == 3) && func() bool { p173, ok := d.Parent(p172); return ok && (p173 == 0) }())
				}())
			}())
		}())
	}())
}

func r38(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] string-length(.) <= 18
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(18), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.19] L'identifiant acheteur de type 0223 (UE_HORS_FRANCE) ne peut pas dépasser 18 caractères. | Source : Annexe 7 v1.8 G2.19", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Buyer/CompanyId[@schemeId = '0227']
func m39(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && rt.AnyStr(d.AttrSeq(node, "", "schemeId"), "0227", rt.Eq) && func() bool {
		p174, ok := d.Parent(node)
		return ok && ((ix.Code(p174) == 27) && func() bool {
			p175, ok := d.Parent(p174)
			return ok && ((ix.Code(p175) == 15) && func() bool {
				p176, ok := d.Parent(p175)
				return ok && ((ix.Code(p176) == 7) && func() bool {
					p177, ok := d.Parent(p176)
					return ok && ((ix.Code(p177) == 3) && func() bool { p178, ok := d.Parent(p177); return ok && (p178 == 0) }())
				}())
			}())
		}())
	}())
}

func r39(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] string-length(.) <= 18
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(18), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.19] L'identifiant acheteur de type 0227 (HORS_UE) ne peut pas dépasser 18 caractères. | Source : Annexe 7 v1.8 G2.19", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Buyer/CompanyId[@schemeId = '0228']
func m40(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && rt.AnyStr(d.AttrSeq(node, "", "schemeId"), "0228", rt.Eq) && func() bool {
		p179, ok := d.Parent(node)
		return ok && ((ix.Code(p179) == 27) && func() bool {
			p180, ok := d.Parent(p179)
			return ok && ((ix.Code(p180) == 15) && func() bool {
				p181, ok := d.Parent(p180)
				return ok && ((ix.Code(p181) == 7) && func() bool {
					p182, ok := d.Parent(p181)
					return ok && ((ix.Code(p182) == 3) && func() bool { p183, ok := d.Parent(p182); return ok && (p183 == 0) }())
				}())
			}())
		}())
	}())
}

func r40(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{9,10}$')
	if !(re4.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.19] L'identifiant acheteur de type 0228 (RIDET) doit comporter 9 ou 10 chiffres. | Source : Annexe 7 v1.8 G2.19", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Buyer/CompanyId[@schemeId = '0229']
func m41(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && rt.AnyStr(d.AttrSeq(node, "", "schemeId"), "0229", rt.Eq) && func() bool {
		p184, ok := d.Parent(node)
		return ok && ((ix.Code(p184) == 27) && func() bool {
			p185, ok := d.Parent(p184)
			return ok && ((ix.Code(p185) == 15) && func() bool {
				p186, ok := d.Parent(p185)
				return ok && ((ix.Code(p186) == 7) && func() bool {
					p187, ok := d.Parent(p186)
					return ok && ((ix.Code(p187) == 3) && func() bool { p188, ok := d.Parent(p187); return ok && (p188 == 0) }())
				}())
			}())
		}())
	}())
}

func r41(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{9}$')
	if !(re2.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.19] L'identifiant acheteur de type 0229 (TAHITI) doit comporter exactement 9 chiffres. | Source : Annexe 7 v1.8 G2.19", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Buyer[CompanyId/@schemeId = ('0002','0223')]
func m42(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr2(rt.FlatMap(ix.Children(node, 28), func(n189 rt.Node) iter.Seq[string] { return d.AttrSeq(n189, "", "schemeId") }), rt.Of("0002", "0223"), rt.Eq) && func() bool {
		p190, ok := d.Parent(node)
		return ok && ((ix.Code(p190) == 15) && func() bool {
			p191, ok := d.Parent(p190)
			return ok && ((ix.Code(p191) == 7) && func() bool {
				p192, ok := d.Parent(p191)
				return ok && ((ix.Code(p192) == 3) && func() bool { p193, ok := d.Parent(p192); return ok && (p193 == 0) }())
			}())
		}())
	}())
}

func r42(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] TaxRegistrationId
	if !(rt.Exists(ix.Children(c0, 30))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.33] L'identifiant TVA de l'acheteur est obligatoire quand le type d'identifiant est 0002 ou 0223. | Source : Annexe 7 v1.8 G2.33", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Buyer/TaxRegistrationId
func m43(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 30) && func() bool {
		p194, ok := d.Parent(node)
		return ok && ((ix.Code(p194) == 27) && func() bool {
			p195, ok := d.Parent(p194)
			return ok && ((ix.Code(p195) == 15) && func() bool {
				p196, ok := d.Parent(p195)
				return ok && ((ix.Code(p196) == 7) && func() bool {
					p197, ok := d.Parent(p196)
					return ok && ((ix.Code(p197) == 3) && func() bool { p198, ok := d.Parent(p197); return ok && (p198 == 0) }())
				}())
			}())
		}())
	}())
}

func r43(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @qualifyingId = 'VAT'
	if !(rt.AnyStr(d.AttrSeq(c0, "", "qualifyingId"), "VAT", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.33] Le qualifiant de l'identifiant TVA de l'acheteur doit être VAT. | Source : Annexe 7 v1.8 G2.33", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Buyer/PostalAddress/CountryId
func m44(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 33) && func() bool {
		p199, ok := d.Parent(node)
		return ok && ((ix.Code(p199) == 34) && func() bool {
			p200, ok := d.Parent(p199)
			return ok && ((ix.Code(p200) == 27) && func() bool {
				p201, ok := d.Parent(p200)
				return ok && ((ix.Code(p201) == 15) && func() bool {
					p202, ok := d.Parent(p201)
					return ok && ((ix.Code(p202) == 7) && func() bool {
						p203, ok := d.Parent(p202)
						return ok && ((ix.Code(p203) == 3) && func() bool { p204, ok := d.Parent(p203); return ok && (p204 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r44(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^[A-Z]{2}$')
	if !(re5.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.01] {name()} : doit être au format ISO 3166 alpha-2 (existence dans le référentiel non contrôlée). | Source : Annexe 7 v1.8 G2.01", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Delivery/Date
func m45(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 35) && func() bool {
		p205, ok := d.Parent(node)
		return ok && ((ix.Code(p205) == 36) && func() bool {
			p206, ok := d.Parent(p205)
			return ok && ((ix.Code(p206) == 15) && func() bool {
				p207, ok := d.Parent(p206)
				return ok && ((ix.Code(p207) == 7) && func() bool {
					p208, ok := d.Parent(p207)
					return ok && ((ix.Code(p208) == 3) && func() bool { p209, ok := d.Parent(p208); return ok && (p209 == 0) }())
				}())
			}())
		}())
	}())
}

func r45(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date de livraison doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date de livraison doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Delivery/Location/CountryId
func m46(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 33) && func() bool {
		p210, ok := d.Parent(node)
		return ok && ((ix.Code(p210) == 37) && func() bool {
			p211, ok := d.Parent(p210)
			return ok && ((ix.Code(p211) == 36) && func() bool {
				p212, ok := d.Parent(p211)
				return ok && ((ix.Code(p212) == 15) && func() bool {
					p213, ok := d.Parent(p212)
					return ok && ((ix.Code(p213) == 7) && func() bool {
						p214, ok := d.Parent(p213)
						return ok && ((ix.Code(p214) == 3) && func() bool { p215, ok := d.Parent(p214); return ok && (p215 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r46(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^[A-Z]{2}$')
	if !(re5.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.01] {name()} : doit être au format ISO 3166 alpha-2 (existence dans le référentiel non contrôlée). | Source : Annexe 7 v1.8 G2.01", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/InvoicePeriod/StartDate
func m47(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool {
		p216, ok := d.Parent(node)
		return ok && ((ix.Code(p216) == 38) && func() bool {
			p217, ok := d.Parent(p216)
			return ok && ((ix.Code(p217) == 15) && func() bool {
				p218, ok := d.Parent(p217)
				return ok && ((ix.Code(p218) == 7) && func() bool {
					p219, ok := d.Parent(p218)
					return ok && ((ix.Code(p219) == 3) && func() bool { p220, ok := d.Parent(p219); return ok && (p220 == 0) }())
				}())
			}())
		}())
	}())
}

func r47(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date de début de période de facturation doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date de début de période de facturation doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/InvoicePeriod/EndDate
func m48(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool {
		p221, ok := d.Parent(node)
		return ok && ((ix.Code(p221) == 38) && func() bool {
			p222, ok := d.Parent(p221)
			return ok && ((ix.Code(p222) == 15) && func() bool {
				p223, ok := d.Parent(p222)
				return ok && ((ix.Code(p223) == 7) && func() bool {
					p224, ok := d.Parent(p223)
					return ok && ((ix.Code(p224) == 3) && func() bool { p225, ok := d.Parent(p224); return ok && (p225 == 0) }())
				}())
			}())
		}())
	}())
}

func r48(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date de fin de période de facturation doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date de fin de période de facturation doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/InvoicePeriod[StartDate and EndDate]
func m49(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 38) && (rt.Exists(ix.Children(node, 12)) && rt.Exists(ix.Children(node, 14))) && func() bool {
		p226, ok := d.Parent(node)
		return ok && ((ix.Code(p226) == 15) && func() bool {
			p227, ok := d.Parent(p226)
			return ok && ((ix.Code(p227) == 7) && func() bool {
				p228, ok := d.Parent(p227)
				return ok && ((ix.Code(p228) == 3) && func() bool { p229, ok := d.Parent(p228); return ok && (p229 == 0) }())
			}())
		}())
	}())
}

func r49(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] EndDate > StartDate
	if !(rt.AnyStr2(d.Strings(ix.Children(c0, 14)), d.Strings(ix.Children(c0, 12)), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.25] La date de fin de période de facturation ne peut pas être antérieure ou égale à la date de début. | Source : Annexe 7 v1.8 G6.25", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/AllowanceCharge/TaxCategoryCode
func m50(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 39) && func() bool {
		p230, ok := d.Parent(node)
		return ok && ((ix.Code(p230) == 40) && func() bool {
			p231, ok := d.Parent(p230)
			return ok && ((ix.Code(p231) == 15) && func() bool {
				p232, ok := d.Parent(p231)
				return ok && ((ix.Code(p232) == 7) && func() bool {
					p233, ok := d.Parent(p232)
					return ok && ((ix.Code(p233) == 3) && func() bool { p234, ok := d.Parent(p233); return ok && (p234 == 0) }())
				}())
			}())
		}())
	}())
}

func r50(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] . = ('S','E','AE','K','G','O','Z')
	if !(rt.AnyStr(rt.Of("S", "E", "AE", "K", "G", "O", "Z"), d.StringValue(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.31] Le code de catégorie TVA des remises/charges doit appartenir à UNTDID 5305 (S, E, AE, K, G, O, Z). | Source : Annexe 7 v1.8 G2.31", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/AllowanceCharge/TaxPercent
func m51(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && func() bool {
		p235, ok := d.Parent(node)
		return ok && ((ix.Code(p235) == 40) && func() bool {
			p236, ok := d.Parent(p235)
			return ok && ((ix.Code(p236) == 15) && func() bool {
				p237, ok := d.Parent(p236)
				return ok && ((ix.Code(p237) == 7) && func() bool {
					p238, ok := d.Parent(p237)
					return ok && ((ix.Code(p238) == 3) && func() bool { p239, ok := d.Parent(p238); return ok && (p239 == 0) }())
				}())
			}())
		}())
	}())
}

func r51(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] number(.) = (0, 0.9, 1.05, 1.75, 2.1, 5.5, 7, 8.5, 9.2, 9.6, 10, 13, 19.6, 20, 20.6)
	if !(rt.AnyNum(rt.Of(rt.DecInt(0), rt.DecLit(9, 1), rt.DecLit(105, 2), rt.DecLit(175, 2), rt.DecLit(21, 1), rt.DecLit(55, 1), rt.DecInt(7), rt.DecLit(85, 1), rt.DecLit(92, 1), rt.DecLit(96, 1), rt.DecInt(10), rt.DecInt(13), rt.DecLit(196, 1), rt.DecInt(20), rt.DecLit(206, 1)), d.NodeDec(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.24] Le taux de TVA des remises/charges n'est pas dans la liste autorisée. | Source : Annexe 7 v1.8 G1.24", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/AllowanceCharge/Amount
func m52(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 42) && func() bool {
		p240, ok := d.Parent(node)
		return ok && ((ix.Code(p240) == 40) && func() bool {
			p241, ok := d.Parent(p240)
			return ok && ((ix.Code(p241) == 15) && func() bool {
				p242, ok := d.Parent(p241)
				return ok && ((ix.Code(p242) == 7) && func() bool {
					p243, ok := d.Parent(p242)
					return ok && ((ix.Code(p243) == 3) && func() bool { p244, ok := d.Parent(p243); return ok && (p244 == 0) }())
				}())
			}())
		}())
	}())
}

func r52(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^-?\d+(\.\d{1,2})?$')
	if !(re6.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : doit comporter au maximum 2 décimales avec un séparateur point. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/MonetaryTotal/TaxExclusiveAmount
func m53(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 43) && func() bool {
		p245, ok := d.Parent(node)
		return ok && ((ix.Code(p245) == 44) && func() bool {
			p246, ok := d.Parent(p245)
			return ok && ((ix.Code(p246) == 15) && func() bool {
				p247, ok := d.Parent(p246)
				return ok && ((ix.Code(p247) == 7) && func() bool {
					p248, ok := d.Parent(p247)
					return ok && ((ix.Code(p248) == 3) && func() bool { p249, ok := d.Parent(p248); return ok && (p249 == 0) }())
				}())
			}())
		}())
	}())
}

func r53(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^-?\d+(\.\d{1,2})?$')
	if !(re6.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : doit comporter au maximum 2 décimales avec un séparateur point. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/MonetaryTotal/TaxAmount
func m54(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 45) && func() bool {
		p250, ok := d.Parent(node)
		return ok && ((ix.Code(p250) == 44) && func() bool {
			p251, ok := d.Parent(p250)
			return ok && ((ix.Code(p251) == 15) && func() bool {
				p252, ok := d.Parent(p251)
				return ok && ((ix.Code(p252) == 7) && func() bool {
					p253, ok := d.Parent(p252)
					return ok && ((ix.Code(p253) == 3) && func() bool { p254, ok := d.Parent(p253); return ok && (p254 == 0) }())
				}())
			}())
		}())
	}())
}

func r54(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @CurrencyCode = 'EUR'
	if !(rt.AnyStr(d.AttrSeq(c0, "", "CurrencyCode"), "EUR", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.23] {name()} : le montant de TVA de la facture doit être exprimé en euros. | Source : Annexe 7 v1.8 G6.23", Location: d.Location(c0)})
	}
	// [] matches(., '^-?\d+(\.\d{1,2})?$')
	if !(re6.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : doit comporter au maximum 2 décimales avec un séparateur point. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice[CurrencyCode = 'EUR']
func m55(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyStr(d.Strings(ix.Children(node, 46)), "EUR", rt.Eq) && func() bool {
		p255, ok := d.Parent(node)
		return ok && ((ix.Code(p255) == 7) && func() bool {
			p256, ok := d.Parent(p255)
			return ok && ((ix.Code(p256) == 3) && func() bool { p257, ok := d.Parent(p256); return ok && (p257 == 0) }())
		}())
	}())
}

func r55(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $totalHT := number(MonetaryTotal/TaxExclusiveAmount)
	v_totalHT := d.FirstDec(rt.FlatMap(ix.Children(c0, 44), func(n258 rt.Node) iter.Seq[rt.Node] { return ix.Children(n258, 43) }))
	_ = v_totalHT
	// $sommeBasesHT := sum(TaxSubTotal/TaxableAmount)
	v_sommeBasesHT := d.SumNodes(rt.FlatMap(ix.Children(c0, 22), func(n259 rt.Node) iter.Seq[rt.Node] { return ix.Children(n259, 47) }))
	_ = v_sommeBasesHT
	// $totalTVA := number(MonetaryTotal/TaxAmount)
	v_totalTVA := d.FirstDec(rt.FlatMap(ix.Children(c0, 44), func(n260 rt.Node) iter.Seq[rt.Node] { return ix.Children(n260, 45) }))
	_ = v_totalTVA
	// $sommeTVA := sum(TaxSubTotal/TaxAmount)
	v_sommeTVA := d.SumNodes(rt.FlatMap(ix.Children(c0, 22), func(n261 rt.Node) iter.Seq[rt.Node] { return ix.Children(n261, 45) }))
	_ = v_sommeTVA
	// $toleranceHT := 0.01 * count(TaxSubTotal/TaxableAmount)
	v_toleranceHT := rt.Mul(rt.DecLit(1, 2), rt.Count(rt.FlatMap(ix.Children(c0, 22), func(n262 rt.Node) iter.Seq[rt.Node] { return ix.Children(n262, 47) })))
	_ = v_toleranceHT
	// $toleranceTVA := 0.01 * count(TaxSubTotal/TaxAmount)
	v_toleranceTVA := rt.Mul(rt.DecLit(1, 2), rt.Count(rt.FlatMap(ix.Children(c0, 22), func(n263 rt.Node) iter.Seq[rt.Node] { return ix.Children(n263, 45) })))
	_ = v_toleranceTVA
	// $amountsHTValides := every $m in (MonetaryTotal/TaxExclusiveAmount, TaxSubTotal/TaxableAmount) satisfies (matches(string($m), '^-?\d+(\.\d{1,2})?$') and string-length(translate(string($m), '.', '')) <= 19)
	v_amountsHTValides := rt.All(rt.Chain(rt.FlatMap(ix.Children(c0, 44), func(n264 rt.Node) iter.Seq[rt.Node] { return ix.Children(n264, 43) }), rt.FlatMap(ix.Children(c0, 22), func(n265 rt.Node) iter.Seq[rt.Node] { return ix.Children(n265, 47) })), func(v266 rt.Node) bool {
		return (re6.MatchString(d.StringValue(v266)) && rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(v266), ".", "")), rt.DecInt(19), rt.Le))
	})
	_ = v_amountsHTValides
	// $amountsTVAValides := every $m in (MonetaryTotal/TaxAmount, TaxSubTotal/TaxAmount) satisfies (matches(string($m), '^-?\d+(\.\d{1,2})?$') and string-length(translate(string($m), '.', '')) <= 19)
	v_amountsTVAValides := rt.All(rt.Chain(rt.FlatMap(ix.Children(c0, 44), func(n267 rt.Node) iter.Seq[rt.Node] { return ix.Children(n267, 45) }), rt.FlatMap(ix.Children(c0, 22), func(n268 rt.Node) iter.Seq[rt.Node] { return ix.Children(n268, 45) })), func(v269 rt.Node) bool {
		return (re6.MatchString(d.StringValue(v269)) && rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(v269), ".", "")), rt.DecInt(19), rt.Le))
	})
	_ = v_amountsTVAValides
	// [] not(MonetaryTotal/TaxExclusiveAmount) or not($amountsHTValides) or (abs($totalHT - $sommeBasesHT) <= $toleranceHT)
	if !((!rt.Exists(rt.FlatMap(ix.Children(c0, 44), func(n270 rt.Node) iter.Seq[rt.Node] { return ix.Children(n270, 43) })) || !v_amountsHTValides) || rt.CmpNum(rt.Abs(rt.Sub(v_totalHT, v_sommeBasesHT)), v_toleranceHT, rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.53] Le montant total hors taxe ({$totalHT}) doit être égal à la somme des bases d'imposition TVA ({$sommeBasesHT}), avec une tolérance de 0,01 EUR par montant HT additionné. | Source : Annexe 7 v1.8 G1.53", Location: d.Location(c0)})
	}
	// [] not(MonetaryTotal/TaxAmount) or not($amountsTVAValides) or (abs($totalTVA - $sommeTVA) <= $toleranceTVA)
	if !((!rt.Exists(rt.FlatMap(ix.Children(c0, 44), func(n271 rt.Node) iter.Seq[rt.Node] { return ix.Children(n271, 45) })) || !v_amountsTVAValides) || rt.CmpNum(rt.Abs(rt.Sub(v_totalTVA, v_sommeTVA)), v_toleranceTVA, rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.53] Le montant total de TVA ({$totalTVA}) doit être égal à la somme des montants de TVA par ventilation ({$sommeTVA}), avec une tolérance de 0,01 EUR par montant TVA additionné. | Source : Annexe 7 v1.8 G1.53", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/TaxSubTotal/TaxCategory/Code
func m56(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 31) && func() bool {
		p272, ok := d.Parent(node)
		return ok && ((ix.Code(p272) == 23) && func() bool {
			p273, ok := d.Parent(p272)
			return ok && ((ix.Code(p273) == 22) && func() bool {
				p274, ok := d.Parent(p273)
				return ok && ((ix.Code(p274) == 15) && func() bool {
					p275, ok := d.Parent(p274)
					return ok && ((ix.Code(p275) == 7) && func() bool {
						p276, ok := d.Parent(p275)
						return ok && ((ix.Code(p276) == 3) && func() bool { p277, ok := d.Parent(p276); return ok && (p277 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r56(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] . = ('S','E','AE','K','G','O','Z')
	if !(rt.AnyStr(rt.Of("S", "E", "AE", "K", "G", "O", "Z"), d.StringValue(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.31] Le code de catégorie TVA doit appartenir à UNTDID 5305 (S, E, AE, K, G, O, Z). | Source : Annexe 7 v1.8 G2.31", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/TaxSubTotal/TaxCategory/Percent
func m57(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 48) && func() bool {
		p278, ok := d.Parent(node)
		return ok && ((ix.Code(p278) == 23) && func() bool {
			p279, ok := d.Parent(p278)
			return ok && ((ix.Code(p279) == 22) && func() bool {
				p280, ok := d.Parent(p279)
				return ok && ((ix.Code(p280) == 15) && func() bool {
					p281, ok := d.Parent(p280)
					return ok && ((ix.Code(p281) == 7) && func() bool {
						p282, ok := d.Parent(p281)
						return ok && ((ix.Code(p282) == 3) && func() bool { p283, ok := d.Parent(p282); return ok && (p283 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r57(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] number(.) = (0, 0.9, 1.05, 1.75, 2.1, 5.5, 7, 8.5, 9.2, 9.6, 10, 13, 19.6, 20, 20.6)
	if !(rt.AnyNum(rt.Of(rt.DecInt(0), rt.DecLit(9, 1), rt.DecLit(105, 2), rt.DecLit(175, 2), rt.DecLit(21, 1), rt.DecLit(55, 1), rt.DecInt(7), rt.DecLit(85, 1), rt.DecLit(92, 1), rt.DecLit(96, 1), rt.DecInt(10), rt.DecInt(13), rt.DecLit(196, 1), rt.DecInt(20), rt.DecLit(206, 1)), d.NodeDec(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.24] Le taux de TVA n'est pas dans la liste autorisée. | Source : Annexe 7 v1.8 G1.24", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/TaxSubTotal[TaxCategory/Code = 'E']
func m58(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 22) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 23), func(n284 rt.Node) iter.Seq[rt.Node] { return ix.Children(n284, 31) })), "E", rt.Eq) && func() bool {
		p285, ok := d.Parent(node)
		return ok && ((ix.Code(p285) == 15) && func() bool {
			p286, ok := d.Parent(p285)
			return ok && ((ix.Code(p286) == 7) && func() bool {
				p287, ok := d.Parent(p286)
				return ok && ((ix.Code(p287) == 3) && func() bool { p288, ok := d.Parent(p287); return ok && (p288 == 0) }())
			}())
		}())
	}())
}

func r58(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] TaxCategory/TaxExemptionReasonCode and TaxCategory/TaxExemptionReason
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 23), func(n289 rt.Node) iter.Seq[rt.Node] { return ix.Children(n289, 24) })) && rt.Exists(rt.FlatMap(ix.Children(c0, 23), func(n290 rt.Node) iter.Seq[rt.Node] { return ix.Children(n290, 49) }))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.40] Le code et le libellé du motif d'exonération sont obligatoires quand le code de catégorie TVA est \"E\". | Source : Annexe 7 v1.8 G1.40", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/TaxSubTotal/TaxableAmount
func m59(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && func() bool {
		p291, ok := d.Parent(node)
		return ok && ((ix.Code(p291) == 22) && func() bool {
			p292, ok := d.Parent(p291)
			return ok && ((ix.Code(p292) == 15) && func() bool {
				p293, ok := d.Parent(p292)
				return ok && ((ix.Code(p293) == 7) && func() bool {
					p294, ok := d.Parent(p293)
					return ok && ((ix.Code(p294) == 3) && func() bool { p295, ok := d.Parent(p294); return ok && (p295 == 0) }())
				}())
			}())
		}())
	}())
}

func r59(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^-?\d+(\.\d{1,2})?$')
	if !(re6.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : doit comporter au maximum 2 décimales avec un séparateur point. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/TaxSubTotal/TaxAmount
func m60(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 45) && func() bool {
		p296, ok := d.Parent(node)
		return ok && ((ix.Code(p296) == 22) && func() bool {
			p297, ok := d.Parent(p296)
			return ok && ((ix.Code(p297) == 15) && func() bool {
				p298, ok := d.Parent(p297)
				return ok && ((ix.Code(p298) == 7) && func() bool {
					p299, ok := d.Parent(p298)
					return ok && ((ix.Code(p299) == 3) && func() bool { p300, ok := d.Parent(p299); return ok && (p300 == 0) }())
				}())
			}())
		}())
	}())
}

func r60(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^-?\d+(\.\d{1,2})?$')
	if !(re6.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : doit comporter au maximum 2 décimales avec un séparateur point. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Line/InvoicePeriod/StartDate
func m61(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool {
		p301, ok := d.Parent(node)
		return ok && ((ix.Code(p301) == 38) && func() bool {
			p302, ok := d.Parent(p301)
			return ok && ((ix.Code(p302) == 26) && func() bool {
				p303, ok := d.Parent(p302)
				return ok && ((ix.Code(p303) == 15) && func() bool {
					p304, ok := d.Parent(p303)
					return ok && ((ix.Code(p304) == 7) && func() bool {
						p305, ok := d.Parent(p304)
						return ok && ((ix.Code(p305) == 3) && func() bool { p306, ok := d.Parent(p305); return ok && (p306 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r61(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date de début de période de ligne doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date de début de période de ligne doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Line/InvoicePeriod/EndDate
func m62(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool {
		p307, ok := d.Parent(node)
		return ok && ((ix.Code(p307) == 38) && func() bool {
			p308, ok := d.Parent(p307)
			return ok && ((ix.Code(p308) == 26) && func() bool {
				p309, ok := d.Parent(p308)
				return ok && ((ix.Code(p309) == 15) && func() bool {
					p310, ok := d.Parent(p309)
					return ok && ((ix.Code(p310) == 7) && func() bool {
						p311, ok := d.Parent(p310)
						return ok && ((ix.Code(p311) == 3) && func() bool { p312, ok := d.Parent(p311); return ok && (p312 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r62(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date de fin de période de ligne doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date de fin de période de ligne doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Line/InvoicePeriod[StartDate and EndDate]
func m63(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 38) && (rt.Exists(ix.Children(node, 12)) && rt.Exists(ix.Children(node, 14))) && func() bool {
		p313, ok := d.Parent(node)
		return ok && ((ix.Code(p313) == 26) && func() bool {
			p314, ok := d.Parent(p313)
			return ok && ((ix.Code(p314) == 15) && func() bool {
				p315, ok := d.Parent(p314)
				return ok && ((ix.Code(p315) == 7) && func() bool {
					p316, ok := d.Parent(p315)
					return ok && ((ix.Code(p316) == 3) && func() bool { p317, ok := d.Parent(p316); return ok && (p317 == 0) }())
				}())
			}())
		}())
	}())
}

func r63(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] EndDate > StartDate
	if !(rt.AnyStr2(d.Strings(ix.Children(c0, 14)), d.Strings(ix.Children(c0, 12)), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.25] La date de fin de période de ligne ne peut pas être antérieure ou égale à la date de début. | Source : Annexe 7 v1.8 G6.25", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Line/Delivery/Location/CountryId
func m64(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 33) && func() bool {
		p318, ok := d.Parent(node)
		return ok && ((ix.Code(p318) == 37) && func() bool {
			p319, ok := d.Parent(p318)
			return ok && ((ix.Code(p319) == 36) && func() bool {
				p320, ok := d.Parent(p319)
				return ok && ((ix.Code(p320) == 26) && func() bool {
					p321, ok := d.Parent(p320)
					return ok && ((ix.Code(p321) == 15) && func() bool {
						p322, ok := d.Parent(p321)
						return ok && ((ix.Code(p322) == 7) && func() bool {
							p323, ok := d.Parent(p322)
							return ok && ((ix.Code(p323) == 3) && func() bool { p324, ok := d.Parent(p323); return ok && (p324 == 0) }())
						}())
					}())
				}())
			}())
		}())
	}())
}

func r64(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^[A-Z]{2}$')
	if !(re5.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G2.01] {name()} : doit être au format ISO 3166 alpha-2 (existence dans le référentiel non contrôlée). | Source : Annexe 7 v1.8 G2.01", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Line/AllowanceCharge/Amount
func m65(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 42) && func() bool {
		p325, ok := d.Parent(node)
		return ok && ((ix.Code(p325) == 40) && func() bool {
			p326, ok := d.Parent(p325)
			return ok && ((ix.Code(p326) == 26) && func() bool {
				p327, ok := d.Parent(p326)
				return ok && ((ix.Code(p327) == 15) && func() bool {
					p328, ok := d.Parent(p327)
					return ok && ((ix.Code(p328) == 7) && func() bool {
						p329, ok := d.Parent(p328)
						return ok && ((ix.Code(p329) == 3) && func() bool { p330, ok := d.Parent(p329); return ok && (p330 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r65(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^-?\d+(\.\d{1,2})?$')
	if !(re6.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : doit comporter au maximum 2 décimales avec un séparateur point. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Line/BilledQuantity
func m66(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 50) && func() bool {
		p331, ok := d.Parent(node)
		return ok && ((ix.Code(p331) == 26) && func() bool {
			p332, ok := d.Parent(p331)
			return ok && ((ix.Code(p332) == 15) && func() bool {
				p333, ok := d.Parent(p332)
				return ok && ((ix.Code(p333) == 7) && func() bool {
					p334, ok := d.Parent(p333)
					return ok && ((ix.Code(p334) == 3) && func() bool { p335, ok := d.Parent(p334); return ok && (p335 == 0) }())
				}())
			}())
		}())
	}())
}

func r66(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^-?\d+(\.\d{1,4})?$')
	if !(re7.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.15] {name()} : doit comporter au maximum 4 décimales avec un séparateur point. | Source : Annexe 7 v1.8 G1.15", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.15] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.15", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Line/Price/PriceAmount
func m67(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 51) && func() bool {
		p336, ok := d.Parent(node)
		return ok && ((ix.Code(p336) == 52) && func() bool {
			p337, ok := d.Parent(p336)
			return ok && ((ix.Code(p337) == 26) && func() bool {
				p338, ok := d.Parent(p337)
				return ok && ((ix.Code(p338) == 15) && func() bool {
					p339, ok := d.Parent(p338)
					return ok && ((ix.Code(p339) == 7) && func() bool {
						p340, ok := d.Parent(p339)
						return ok && ((ix.Code(p340) == 3) && func() bool { p341, ok := d.Parent(p340); return ok && (p341 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r67(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d+(\.\d{1,6})?$')
	if !(re8.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.16] {name()} : doit comporter au maximum 6 décimales, sans signe négatif, avec un séparateur point. | Source : Annexe 7 v1.8 G1.16", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.16] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.16", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Line/Price/AllowanceChargeAmount
func m68(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 53) && func() bool {
		p342, ok := d.Parent(node)
		return ok && ((ix.Code(p342) == 52) && func() bool {
			p343, ok := d.Parent(p342)
			return ok && ((ix.Code(p343) == 26) && func() bool {
				p344, ok := d.Parent(p343)
				return ok && ((ix.Code(p344) == 15) && func() bool {
					p345, ok := d.Parent(p344)
					return ok && ((ix.Code(p345) == 7) && func() bool {
						p346, ok := d.Parent(p345)
						return ok && ((ix.Code(p346) == 3) && func() bool { p347, ok := d.Parent(p346); return ok && (p347 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r68(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d+(\.\d{1,6})?$')
	if !(re8.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.16] {name()} : doit comporter au maximum 6 décimales, sans signe négatif, avec un séparateur point. | Source : Annexe 7 v1.8 G1.16", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.16] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.16", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Line/Price/AllowanceChargeBaseAmount
func m69(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && func() bool {
		p348, ok := d.Parent(node)
		return ok && ((ix.Code(p348) == 52) && func() bool {
			p349, ok := d.Parent(p348)
			return ok && ((ix.Code(p349) == 26) && func() bool {
				p350, ok := d.Parent(p349)
				return ok && ((ix.Code(p350) == 15) && func() bool {
					p351, ok := d.Parent(p350)
					return ok && ((ix.Code(p351) == 7) && func() bool {
						p352, ok := d.Parent(p351)
						return ok && ((ix.Code(p352) == 3) && func() bool { p353, ok := d.Parent(p352); return ok && (p353 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r69(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d+(\.\d{1,6})?$')
	if !(re8.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.16] {name()} : doit comporter au maximum 6 décimales, sans signe négatif, avec un séparateur point. | Source : Annexe 7 v1.8 G1.16", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.16] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.16", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Line/Price[PriceAmount and AllowanceChargeAmount and AllowanceChargeBaseAmount]
func m70(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && ((rt.Exists(ix.Children(node, 51)) && rt.Exists(ix.Children(node, 53))) && rt.Exists(ix.Children(node, 54))) && func() bool {
		p354, ok := d.Parent(node)
		return ok && ((ix.Code(p354) == 26) && func() bool {
			p355, ok := d.Parent(p354)
			return ok && ((ix.Code(p355) == 15) && func() bool {
				p356, ok := d.Parent(p355)
				return ok && ((ix.Code(p356) == 7) && func() bool {
					p357, ok := d.Parent(p356)
					return ok && ((ix.Code(p357) == 3) && func() bool { p358, ok := d.Parent(p357); return ok && (p358 == 0) }())
				}())
			}())
		}())
	}())
}

func r70(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $prixValides := every $m in (PriceAmount, AllowanceChargeAmount, AllowanceChargeBaseAmount) satisfies (matches(string($m), '^\d+(\.\d{1,6})?$') and string-length(translate(string($m), '.', '')) <= 19)
	v_prixValides := rt.All(rt.Chain(rt.Chain(ix.Children(c0, 51), ix.Children(c0, 53)), ix.Children(c0, 54)), func(v359 rt.Node) bool {
		return (re8.MatchString(d.StringValue(v359)) && rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(v359), ".", "")), rt.DecInt(19), rt.Le))
	})
	_ = v_prixValides
	// [] not($prixValides) or abs(number(PriceAmount) - (number(AllowanceChargeBaseAmount) - number(AllowanceChargeAmount))) <= 0.01
	if !(!v_prixValides || rt.CmpNum(rt.Abs(rt.Sub(d.FirstDec(ix.Children(c0, 51)), rt.Sub(d.FirstDec(ix.Children(c0, 54)), d.FirstDec(ix.Children(c0, 53))))), rt.DecLit(1, 2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.55] Le prix net doit être égal au prix brut diminué du rabais (tolérance 0,01). | Source : Annexe 7 v1.8 G1.55", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Line/ReferencedDocument/IssueDate
func m71(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool {
		p360, ok := d.Parent(node)
		return ok && ((ix.Code(p360) == 25) && func() bool {
			p361, ok := d.Parent(p360)
			return ok && ((ix.Code(p361) == 26) && func() bool {
				p362, ok := d.Parent(p361)
				return ok && ((ix.Code(p362) == 15) && func() bool {
					p363, ok := d.Parent(p362)
					return ok && ((ix.Code(p363) == 7) && func() bool {
						p364, ok := d.Parent(p363)
						return ok && ((ix.Code(p364) == 3) && func() bool { p365, ok := d.Parent(p364); return ok && (p365 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r71(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date de la facture antérieure à la ligne doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date de la facture antérieure à la ligne doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/Line/ReferencedDocument/ID
func m72(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 16) && func() bool {
		p366, ok := d.Parent(node)
		return ok && ((ix.Code(p366) == 25) && func() bool {
			p367, ok := d.Parent(p366)
			return ok && ((ix.Code(p367) == 26) && func() bool {
				p368, ok := d.Parent(p367)
				return ok && ((ix.Code(p368) == 15) && func() bool {
					p369, ok := d.Parent(p368)
					return ok && ((ix.Code(p369) == 7) && func() bool {
						p370, ok := d.Parent(p369)
						return ok && ((ix.Code(p370) == 3) && func() bool { p371, ok := d.Parent(p370); return ok && (p371 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r72(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $v := string(.)
	v_v := d.StringValue(c0)
	_ = v_v
	// [] string-length($v) <= 35
	if !(rt.CmpNum(rt.StringLength(v_v), rt.DecInt(35), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de la facture antérieure à la ligne ne peut pas dépasser 35 caractères. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
	// [] not(starts-with($v, ' ') or ends-with($v, ' '))
	if !(!(strings.HasPrefix(v_v, " ") || strings.HasSuffix(v_v, " "))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de la facture antérieure à la ligne ne peut pas commencer ni terminer par un espace. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
	// [] not(contains($v, '  '))
	if !(!strings.Contains(v_v, "  ")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de la facture antérieure à la ligne ne peut pas contenir d'espaces consécutifs. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
	// [] matches($v, '^[a-zA-Z0-9 \-\+_/]+$')
	if !(re0.MatchString(v_v)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de la facture antérieure à la ligne contient des caractères non autorisés. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Transactions/Date
func m73(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 35) && func() bool {
		p372, ok := d.Parent(node)
		return ok && ((ix.Code(p372) == 55) && func() bool {
			p373, ok := d.Parent(p372)
			return ok && ((ix.Code(p373) == 7) && func() bool {
				p374, ok := d.Parent(p373)
				return ok && ((ix.Code(p374) == 3) && func() bool { p375, ok := d.Parent(p374); return ok && (p375 == 0) }())
			}())
		}())
	}())
}

func r73(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date des transactions doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date des transactions doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Transactions/CategoryCode
func m74(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 56) && func() bool {
		p376, ok := d.Parent(node)
		return ok && ((ix.Code(p376) == 55) && func() bool {
			p377, ok := d.Parent(p376)
			return ok && ((ix.Code(p377) == 7) && func() bool {
				p378, ok := d.Parent(p377)
				return ok && ((ix.Code(p378) == 3) && func() bool { p379, ok := d.Parent(p378); return ok && (p379 == 0) }())
			}())
		}())
	}())
}

func r74(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] . = ('TLB1','TPS1','TNT1','TMA1')
	if !(rt.AnyStr(rt.Of("TLB1", "TPS1", "TNT1", "TMA1"), d.StringValue(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.68] La catégorie de transactions doit être TLB1, TPS1, TNT1 ou TMA1. | Source : Annexe 7 v1.8 G1.68", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Transactions/TaxDueDateTypeCode
func m75(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 21) && func() bool {
		p380, ok := d.Parent(node)
		return ok && ((ix.Code(p380) == 55) && func() bool {
			p381, ok := d.Parent(p380)
			return ok && ((ix.Code(p381) == 7) && func() bool {
				p382, ok := d.Parent(p381)
				return ok && ((ix.Code(p382) == 3) && func() bool { p383, ok := d.Parent(p382); return ok && (p383 == 0) }())
			}())
		}())
	}())
}

func r75(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] . = ('5','29','72','3','35','432')
	if !(rt.AnyStr(rt.Of("5", "29", "72", "3", "35", "432"), d.StringValue(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[P1.11] Le code d'exigibilité de la TVA doit appartenir à UNTDID 2475 (5, 29, 72) ou UNTDID 2005 (3, 35, 432). | Source : Annexe 7 v1.8 P1.11", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Transactions/TaxSubtotal/TaxPercent
func m76(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && func() bool {
		p384, ok := d.Parent(node)
		return ok && ((ix.Code(p384) == 57) && func() bool {
			p385, ok := d.Parent(p384)
			return ok && ((ix.Code(p385) == 55) && func() bool {
				p386, ok := d.Parent(p385)
				return ok && ((ix.Code(p386) == 7) && func() bool {
					p387, ok := d.Parent(p386)
					return ok && ((ix.Code(p387) == 3) && func() bool { p388, ok := d.Parent(p387); return ok && (p388 == 0) }())
				}())
			}())
		}())
	}())
}

func r76(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] number(.) = (0, 0.9, 1.05, 1.75, 2.1, 5.5, 7, 8.5, 9.2, 9.6, 10, 13, 19.6, 20, 20.6)
	if !(rt.AnyNum(rt.Of(rt.DecInt(0), rt.DecLit(9, 1), rt.DecLit(105, 2), rt.DecLit(175, 2), rt.DecLit(21, 1), rt.DecLit(55, 1), rt.DecInt(7), rt.DecLit(85, 1), rt.DecLit(92, 1), rt.DecLit(96, 1), rt.DecInt(10), rt.DecInt(13), rt.DecLit(196, 1), rt.DecInt(20), rt.DecLit(206, 1)), d.NodeDec(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.24] Le taux de TVA des transactions n'est pas dans la liste autorisée. | Source : Annexe 7 v1.8 G1.24", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Transactions/TaxExclusiveAmount
func m77(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 43) && func() bool {
		p389, ok := d.Parent(node)
		return ok && ((ix.Code(p389) == 55) && func() bool {
			p390, ok := d.Parent(p389)
			return ok && ((ix.Code(p390) == 7) && func() bool {
				p391, ok := d.Parent(p390)
				return ok && ((ix.Code(p391) == 3) && func() bool { p392, ok := d.Parent(p391); return ok && (p392 == 0) }())
			}())
		}())
	}())
}

func r77(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^-?\d+(\.\d{1,2})?$')
	if !(re6.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : doit comporter au maximum 2 décimales avec un séparateur point. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Transactions/TaxTotal
func m78(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 58) && func() bool {
		p393, ok := d.Parent(node)
		return ok && ((ix.Code(p393) == 55) && func() bool {
			p394, ok := d.Parent(p393)
			return ok && ((ix.Code(p394) == 7) && func() bool {
				p395, ok := d.Parent(p394)
				return ok && ((ix.Code(p395) == 3) && func() bool { p396, ok := d.Parent(p395); return ok && (p396 == 0) }())
			}())
		}())
	}())
}

func r78(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^-?\d+(\.\d{1,2})?$')
	if !(re6.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : doit comporter au maximum 2 décimales avec un séparateur point. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Transactions/TaxSubtotal/TaxableAmount
func m79(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && func() bool {
		p397, ok := d.Parent(node)
		return ok && ((ix.Code(p397) == 57) && func() bool {
			p398, ok := d.Parent(p397)
			return ok && ((ix.Code(p398) == 55) && func() bool {
				p399, ok := d.Parent(p398)
				return ok && ((ix.Code(p399) == 7) && func() bool {
					p400, ok := d.Parent(p399)
					return ok && ((ix.Code(p400) == 3) && func() bool { p401, ok := d.Parent(p400); return ok && (p401 == 0) }())
				}())
			}())
		}())
	}())
}

func r79(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^-?\d+(\.\d{1,2})?$')
	if !(re6.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : doit comporter au maximum 2 décimales avec un séparateur point. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Transactions/TaxSubtotal/TaxTotal
func m80(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 58) && func() bool {
		p402, ok := d.Parent(node)
		return ok && ((ix.Code(p402) == 57) && func() bool {
			p403, ok := d.Parent(p402)
			return ok && ((ix.Code(p403) == 55) && func() bool {
				p404, ok := d.Parent(p403)
				return ok && ((ix.Code(p404) == 7) && func() bool {
					p405, ok := d.Parent(p404)
					return ok && ((ix.Code(p405) == 3) && func() bool { p406, ok := d.Parent(p405); return ok && (p406 == 0) }())
				}())
			}())
		}())
	}())
}

func r80(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^-?\d+(\.\d{1,2})?$')
	if !(re6.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : doit comporter au maximum 2 décimales avec un séparateur point. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.14] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.14", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Transactions[TransactionsCurrency = 'EUR']
func m81(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 55) && rt.AnyStr(d.Strings(ix.Children(node, 59)), "EUR", rt.Eq) && func() bool {
		p407, ok := d.Parent(node)
		return ok && ((ix.Code(p407) == 7) && func() bool {
			p408, ok := d.Parent(p407)
			return ok && ((ix.Code(p408) == 3) && func() bool { p409, ok := d.Parent(p408); return ok && (p409 == 0) }())
		}())
	}())
}

func r81(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $totalHT := number(TaxExclusiveAmount)
	v_totalHT := d.FirstDec(ix.Children(c0, 43))
	_ = v_totalHT
	// $sommeBasesHT := sum(TaxSubtotal/TaxableAmount)
	v_sommeBasesHT := d.SumNodes(rt.FlatMap(ix.Children(c0, 57), func(n410 rt.Node) iter.Seq[rt.Node] { return ix.Children(n410, 47) }))
	_ = v_sommeBasesHT
	// $totalTVA := number(TaxTotal)
	v_totalTVA := d.FirstDec(ix.Children(c0, 58))
	_ = v_totalTVA
	// $sommeTVA := sum(TaxSubtotal/TaxTotal)
	v_sommeTVA := d.SumNodes(rt.FlatMap(ix.Children(c0, 57), func(n411 rt.Node) iter.Seq[rt.Node] { return ix.Children(n411, 58) }))
	_ = v_sommeTVA
	// $toleranceHT := 0.01 * count(TaxSubtotal/TaxableAmount)
	v_toleranceHT := rt.Mul(rt.DecLit(1, 2), rt.Count(rt.FlatMap(ix.Children(c0, 57), func(n412 rt.Node) iter.Seq[rt.Node] { return ix.Children(n412, 47) })))
	_ = v_toleranceHT
	// $toleranceTVA := 0.01 * count(TaxSubtotal/TaxTotal)
	v_toleranceTVA := rt.Mul(rt.DecLit(1, 2), rt.Count(rt.FlatMap(ix.Children(c0, 57), func(n413 rt.Node) iter.Seq[rt.Node] { return ix.Children(n413, 58) })))
	_ = v_toleranceTVA
	// $amountsHTValides := every $m in (TaxExclusiveAmount, TaxSubtotal/TaxableAmount) satisfies (matches(string($m), '^-?\d+(\.\d{1,2})?$') and string-length(translate(string($m), '.', '')) <= 19)
	v_amountsHTValides := rt.All(rt.Chain(ix.Children(c0, 43), rt.FlatMap(ix.Children(c0, 57), func(n414 rt.Node) iter.Seq[rt.Node] { return ix.Children(n414, 47) })), func(v415 rt.Node) bool {
		return (re6.MatchString(d.StringValue(v415)) && rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(v415), ".", "")), rt.DecInt(19), rt.Le))
	})
	_ = v_amountsHTValides
	// $amountsTVAValides := every $m in (TaxTotal, TaxSubtotal/TaxTotal) satisfies (matches(string($m), '^-?\d+(\.\d{1,2})?$') and string-length(translate(string($m), '.', '')) <= 19)
	v_amountsTVAValides := rt.All(rt.Chain(ix.Children(c0, 58), rt.FlatMap(ix.Children(c0, 57), func(n416 rt.Node) iter.Seq[rt.Node] { return ix.Children(n416, 58) })), func(v417 rt.Node) bool {
		return (re6.MatchString(d.StringValue(v417)) && rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(v417), ".", "")), rt.DecInt(19), rt.Le))
	})
	_ = v_amountsTVAValides
	// [] not($amountsHTValides) or abs($totalHT - $sommeBasesHT) <= $toleranceHT
	if !(!v_amountsHTValides || rt.CmpNum(rt.Abs(rt.Sub(v_totalHT, v_sommeBasesHT)), v_toleranceHT, rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.53] TaxExclusiveAmount ({$totalHT}) doit être égal à la somme TaxableAmount ({$sommeBasesHT}), avec une tolérance de 0,01 EUR par montant HT additionné. | Source : Annexe 7 v1.8 G1.53", Location: d.Location(c0)})
	}
	// [] not($amountsTVAValides) or abs($totalTVA - $sommeTVA) <= $toleranceTVA
	if !(!v_amountsTVAValides || rt.CmpNum(rt.Abs(rt.Sub(v_totalTVA, v_sommeTVA)), v_toleranceTVA, rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.53] TaxTotal ({$totalTVA}) doit être égal à la somme TaxSubtotal/TaxTotal ({$sommeTVA}), avec une tolérance de 0,01 EUR par montant TVA additionné. | Source : Annexe 7 v1.8 G1.53", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/ReportPeriod/StartDate
func m82(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool {
		p418, ok := d.Parent(node)
		return ok && ((ix.Code(p418) == 13) && func() bool {
			p419, ok := d.Parent(p418)
			return ok && ((ix.Code(p419) == 8) && func() bool {
				p420, ok := d.Parent(p419)
				return ok && ((ix.Code(p420) == 3) && func() bool { p421, ok := d.Parent(p420); return ok && (p421 == 0) }())
			}())
		}())
	}())
}

func r82(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date de début de période de paiements doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date de début de période de paiements doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/ReportPeriod/EndDate
func m83(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool {
		p422, ok := d.Parent(node)
		return ok && ((ix.Code(p422) == 13) && func() bool {
			p423, ok := d.Parent(p422)
			return ok && ((ix.Code(p423) == 8) && func() bool {
				p424, ok := d.Parent(p423)
				return ok && ((ix.Code(p424) == 3) && func() bool { p425, ok := d.Parent(p424); return ok && (p425 == 0) }())
			}())
		}())
	}())
}

func r83(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date de fin de période de paiements doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date de fin de période de paiements doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/ReportPeriod[StartDate and EndDate]
func m84(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 13) && (rt.Exists(ix.Children(node, 12)) && rt.Exists(ix.Children(node, 14))) && func() bool {
		p426, ok := d.Parent(node)
		return ok && ((ix.Code(p426) == 8) && func() bool {
			p427, ok := d.Parent(p426)
			return ok && ((ix.Code(p427) == 3) && func() bool { p428, ok := d.Parent(p427); return ok && (p428 == 0) }())
		}())
	}())
}

func r84(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] EndDate > StartDate
	if !(rt.AnyStr2(d.Strings(ix.Children(c0, 14)), d.Strings(ix.Children(c0, 12)), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.25] La date de fin de période de paiements ne peut pas être antérieure ou égale à la date de début. | Source : Annexe 7 v1.8 G6.25", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/Invoice/InvoiceID
func m85(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 60) && func() bool {
		p429, ok := d.Parent(node)
		return ok && ((ix.Code(p429) == 15) && func() bool {
			p430, ok := d.Parent(p429)
			return ok && ((ix.Code(p430) == 8) && func() bool {
				p431, ok := d.Parent(p430)
				return ok && ((ix.Code(p431) == 3) && func() bool { p432, ok := d.Parent(p431); return ok && (p432 == 0) }())
			}())
		}())
	}())
}

func r85(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $v := string(.)
	v_v := d.StringValue(c0)
	_ = v_v
	// [] string-length($v) <= 35
	if !(rt.CmpNum(rt.StringLength(v_v), rt.DecInt(35), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de facture dans le rapport de paiements ne peut pas dépasser 35 caractères. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
	// [] not(starts-with($v, ' ') or ends-with($v, ' '))
	if !(!(strings.HasPrefix(v_v, " ") || strings.HasSuffix(v_v, " "))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de facture dans le rapport de paiements ne peut pas commencer ni terminer par un espace. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
	// [] not(contains($v, '  '))
	if !(!strings.Contains(v_v, "  ")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de facture dans le rapport de paiements ne peut pas contenir d'espaces consécutifs. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
	// [] matches($v, '^[a-zA-Z0-9 \-\+_/]+$')
	if !(re0.MatchString(v_v)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.05] L'identifiant de facture dans le rapport de paiements contient des caractères non autorisés. | Source : Annexe 7 v1.8 G1.05", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/Invoice/IssueDate
func m86(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool {
		p433, ok := d.Parent(node)
		return ok && ((ix.Code(p433) == 15) && func() bool {
			p434, ok := d.Parent(p433)
			return ok && ((ix.Code(p434) == 8) && func() bool {
				p435, ok := d.Parent(p434)
				return ok && ((ix.Code(p435) == 3) && func() bool { p436, ok := d.Parent(p435); return ok && (p436 == 0) }())
			}())
		}())
	}())
}

func r86(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date d'émission de facture dans le rapport de paiements doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date d'émission de facture dans le rapport de paiements doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/Invoice/Payment/Date
func m87(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 35) && func() bool {
		p437, ok := d.Parent(node)
		return ok && ((ix.Code(p437) == 61) && func() bool {
			p438, ok := d.Parent(p437)
			return ok && ((ix.Code(p438) == 15) && func() bool {
				p439, ok := d.Parent(p438)
				return ok && ((ix.Code(p439) == 8) && func() bool {
					p440, ok := d.Parent(p439)
					return ok && ((ix.Code(p440) == 3) && func() bool { p441, ok := d.Parent(p440); return ok && (p441 == 0) }())
				}())
			}())
		}())
	}())
}

func r87(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date d'encaissement doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date d'encaissement doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/Invoice/Payment/SubTotals/TaxPercent
func m88(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && func() bool {
		p442, ok := d.Parent(node)
		return ok && ((ix.Code(p442) == 62) && func() bool {
			p443, ok := d.Parent(p442)
			return ok && ((ix.Code(p443) == 61) && func() bool {
				p444, ok := d.Parent(p443)
				return ok && ((ix.Code(p444) == 15) && func() bool {
					p445, ok := d.Parent(p444)
					return ok && ((ix.Code(p445) == 8) && func() bool {
						p446, ok := d.Parent(p445)
						return ok && ((ix.Code(p446) == 3) && func() bool { p447, ok := d.Parent(p446); return ok && (p447 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r88(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] number(.) = (0, 0.9, 1.05, 1.75, 2.1, 5.5, 7, 8.5, 9.2, 9.6, 10, 13, 19.6, 20, 20.6)
	if !(rt.AnyNum(rt.Of(rt.DecInt(0), rt.DecLit(9, 1), rt.DecLit(105, 2), rt.DecLit(175, 2), rt.DecLit(21, 1), rt.DecLit(55, 1), rt.DecInt(7), rt.DecLit(85, 1), rt.DecLit(92, 1), rt.DecLit(96, 1), rt.DecInt(10), rt.DecInt(13), rt.DecLit(196, 1), rt.DecInt(20), rt.DecLit(206, 1)), d.NodeDec(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.24] Le taux de TVA dans le rapport de paiements n'est pas dans la liste autorisée. | Source : Annexe 7 v1.8 G1.24", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/Invoice/Payment/SubTotals[CurrencyCode]
func m89(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 62) && rt.Exists(ix.Children(node, 46)) && func() bool {
		p448, ok := d.Parent(node)
		return ok && ((ix.Code(p448) == 61) && func() bool {
			p449, ok := d.Parent(p448)
			return ok && ((ix.Code(p449) == 15) && func() bool {
				p450, ok := d.Parent(p449)
				return ok && ((ix.Code(p450) == 8) && func() bool {
					p451, ok := d.Parent(p450)
					return ok && ((ix.Code(p451) == 3) && func() bool { p452, ok := d.Parent(p451); return ok && (p452 == 0) }())
				}())
			}())
		}())
	}())
}

func r89(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] not(matches(CurrencyCode, '^[A-Z]{3}$')) or CurrencyCode = 'EUR'
	if !(!re9.MatchString(d.FirstString(ix.Children(c0, 46))) || rt.AnyStr(d.Strings(ix.Children(c0, 46)), "EUR", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.27] Le montant encaissé doit être exprimé en euros. | Source : Annexe 7 v1.8 G6.27", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/Invoice/Payment/SubTotals/Amount
func m90(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 42) && func() bool {
		p453, ok := d.Parent(node)
		return ok && ((ix.Code(p453) == 62) && func() bool {
			p454, ok := d.Parent(p453)
			return ok && ((ix.Code(p454) == 61) && func() bool {
				p455, ok := d.Parent(p454)
				return ok && ((ix.Code(p455) == 15) && func() bool {
					p456, ok := d.Parent(p455)
					return ok && ((ix.Code(p456) == 8) && func() bool {
						p457, ok := d.Parent(p456)
						return ok && ((ix.Code(p457) == 3) && func() bool { p458, ok := d.Parent(p457); return ok && (p458 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r90(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d+(\.\d{1,6})?$')
	if !(re8.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.16] {name()} : doit comporter au maximum 6 décimales, sans signe négatif, avec un séparateur point. | Source : Annexe 7 v1.8 G1.16", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.16] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.16", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/Transactions/Payment/Date
func m91(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 35) && func() bool {
		p459, ok := d.Parent(node)
		return ok && ((ix.Code(p459) == 61) && func() bool {
			p460, ok := d.Parent(p459)
			return ok && ((ix.Code(p460) == 55) && func() bool {
				p461, ok := d.Parent(p460)
				return ok && ((ix.Code(p461) == 8) && func() bool {
					p462, ok := d.Parent(p461)
					return ok && ((ix.Code(p462) == 3) && func() bool { p463, ok := d.Parent(p462); return ok && (p463 == 0) }())
				}())
			}())
		}())
	}())
}

func r91(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d{8}$')
	if !(re3.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.09] La date d'encaissement agrégé doit être au format AAAAMMJJ. | Source : Annexe 7 v1.8 G1.09", Location: d.Location(c0)})
	}
	// [] not(matches(., '^\d{8}$')) or                     (number(substring(., 1, 4)) >= 2000 and                      number(substring(., 1, 4)) <= 2099)
	if !(!re3.MatchString(d.StringValue(c0)) || (rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2000), rt.Ge) && rt.CmpNum(rt.ParseDec(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(4))), rt.DecInt(2099), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.36] L'année de la date d'encaissement agrégé doit être comprise entre 2000 et 2099. | Source : Annexe 7 v1.8 G1.36", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/Transactions/Payment/SubTotals/TaxPercent
func m92(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && func() bool {
		p464, ok := d.Parent(node)
		return ok && ((ix.Code(p464) == 62) && func() bool {
			p465, ok := d.Parent(p464)
			return ok && ((ix.Code(p465) == 61) && func() bool {
				p466, ok := d.Parent(p465)
				return ok && ((ix.Code(p466) == 55) && func() bool {
					p467, ok := d.Parent(p466)
					return ok && ((ix.Code(p467) == 8) && func() bool {
						p468, ok := d.Parent(p467)
						return ok && ((ix.Code(p468) == 3) && func() bool { p469, ok := d.Parent(p468); return ok && (p469 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r92(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] number(.) = (0, 0.9, 1.05, 1.75, 2.1, 5.5, 7, 8.5, 9.2, 9.6, 10, 13, 19.6, 20, 20.6)
	if !(rt.AnyNum(rt.Of(rt.DecInt(0), rt.DecLit(9, 1), rt.DecLit(105, 2), rt.DecLit(175, 2), rt.DecLit(21, 1), rt.DecLit(55, 1), rt.DecInt(7), rt.DecLit(85, 1), rt.DecLit(92, 1), rt.DecLit(96, 1), rt.DecInt(10), rt.DecInt(13), rt.DecLit(196, 1), rt.DecInt(20), rt.DecLit(206, 1)), d.NodeDec(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.24] Le taux de TVA de l'encaissement agrégé n'est pas dans la liste autorisée. | Source : Annexe 7 v1.8 G1.24", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/Transactions/Payment/SubTotals[CurrencyCode]
func m93(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 62) && rt.Exists(ix.Children(node, 46)) && func() bool {
		p470, ok := d.Parent(node)
		return ok && ((ix.Code(p470) == 61) && func() bool {
			p471, ok := d.Parent(p470)
			return ok && ((ix.Code(p471) == 55) && func() bool {
				p472, ok := d.Parent(p471)
				return ok && ((ix.Code(p472) == 8) && func() bool {
					p473, ok := d.Parent(p472)
					return ok && ((ix.Code(p473) == 3) && func() bool { p474, ok := d.Parent(p473); return ok && (p474 == 0) }())
				}())
			}())
		}())
	}())
}

func r93(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] not(matches(CurrencyCode, '^[A-Z]{3}$')) or CurrencyCode = 'EUR'
	if !(!re9.MatchString(d.FirstString(ix.Children(c0, 46))) || rt.AnyStr(d.Strings(ix.Children(c0, 46)), "EUR", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G6.27] Le montant encaissé agrégé doit être exprimé en euros. | Source : Annexe 7 v1.8 G6.27", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/Transactions/Payment/SubTotals/Amount
func m94(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 42) && func() bool {
		p475, ok := d.Parent(node)
		return ok && ((ix.Code(p475) == 62) && func() bool {
			p476, ok := d.Parent(p475)
			return ok && ((ix.Code(p476) == 61) && func() bool {
				p477, ok := d.Parent(p476)
				return ok && ((ix.Code(p477) == 55) && func() bool {
					p478, ok := d.Parent(p477)
					return ok && ((ix.Code(p478) == 8) && func() bool {
						p479, ok := d.Parent(p478)
						return ok && ((ix.Code(p479) == 3) && func() bool { p480, ok := d.Parent(p479); return ok && (p480 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r94(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^\d+(\.\d{1,6})?$')
	if !(re8.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.16] {name()} : doit comporter au maximum 6 décimales, sans signe négatif, avec un séparateur point. | Source : Annexe 7 v1.8 G1.16", Location: d.Location(c0)})
	}
	// [] string-length(translate(., '.', '')) <= 19
	if !(rt.CmpNum(rt.StringLength(rt.Translate(d.StringValue(c0), ".", "")), rt.DecInt(19), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.16] {name()} : ne peut pas dépasser 19 chiffres hors séparateur. | Source : Annexe 7 v1.8 G1.16", Location: d.Location(c0)})
	}
}

// contexte : /Report/PaymentsReport/Invoice/Payment/SubTotals/CurrencyCode |                    /Report/PaymentsReport/Transactions/Payment/SubTotals/CurrencyCode
func m95(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 46) && func() bool {
		p481, ok := d.Parent(node)
		return ok && ((ix.Code(p481) == 62) && func() bool {
			p482, ok := d.Parent(p481)
			return ok && ((ix.Code(p482) == 61) && func() bool {
				p483, ok := d.Parent(p482)
				return ok && ((ix.Code(p483) == 15) && func() bool {
					p484, ok := d.Parent(p483)
					return ok && ((ix.Code(p484) == 8) && func() bool {
						p485, ok := d.Parent(p484)
						return ok && ((ix.Code(p485) == 3) && func() bool { p486, ok := d.Parent(p485); return ok && (p486 == 0) }())
					}())
				}())
			}())
		}())
	}()) || ((ix.Code(node) == 46) && func() bool {
		p487, ok := d.Parent(node)
		return ok && ((ix.Code(p487) == 62) && func() bool {
			p488, ok := d.Parent(p487)
			return ok && ((ix.Code(p488) == 61) && func() bool {
				p489, ok := d.Parent(p488)
				return ok && ((ix.Code(p489) == 55) && func() bool {
					p490, ok := d.Parent(p489)
					return ok && ((ix.Code(p490) == 8) && func() bool {
						p491, ok := d.Parent(p490)
						return ok && ((ix.Code(p491) == 3) && func() bool { p492, ok := d.Parent(p491); return ok && (p492 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r95(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^[A-Z]{3}$')
	if !(re9.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.10] {name()} : doit respecter le format ISO 4217 (3 lettres majuscules — existence dans le référentiel non contrôlée). | Source : Annexe 7 v1.8 G1.10", Location: d.Location(c0)})
	}
}

// contexte : /Report/TransactionsReport/Invoice/CurrencyCode |                    /Report/TransactionsReport/Transactions/TransactionsCurrency
func m96(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 46) && func() bool {
		p493, ok := d.Parent(node)
		return ok && ((ix.Code(p493) == 15) && func() bool {
			p494, ok := d.Parent(p493)
			return ok && ((ix.Code(p494) == 7) && func() bool {
				p495, ok := d.Parent(p494)
				return ok && ((ix.Code(p495) == 3) && func() bool { p496, ok := d.Parent(p495); return ok && (p496 == 0) }())
			}())
		}())
	}()) || ((ix.Code(node) == 59) && func() bool {
		p497, ok := d.Parent(node)
		return ok && ((ix.Code(p497) == 55) && func() bool {
			p498, ok := d.Parent(p497)
			return ok && ((ix.Code(p498) == 7) && func() bool {
				p499, ok := d.Parent(p498)
				return ok && ((ix.Code(p499) == 3) && func() bool { p500, ok := d.Parent(p499); return ok && (p500 == 0) }())
			}())
		}())
	}())
}

func r96(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] matches(., '^[A-Z]{3}$')
	if !(re9.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "fatal", Message: "[G1.10] {name()} : doit respecter le format ISO 4217 (3 lettres majuscules — existence dans le référentiel non contrôlée). | Source : Annexe 7 v1.8 G1.10", Location: d.Location(c0)})
	}
}

func dispatch(d *rt.Doc, ix *rt.Index, g *globals, n rt.Node, out *[]rt.ValidationError) {
	code := ix.Code(n)
	_ = code
	// pattern "F10-TRANSMISSION-G1.104"
	switch code {
	case 1:
		if m1(d, ix, g, n) {
			r1(d, ix, g, n, out)
		}
	}
	// pattern "F10-TRANSMISSION-G7.53"
	switch code {
	case 4:
		if m2(d, ix, g, n) {
			r2(d, ix, g, n, out)
		}
	}
	// pattern "F10-TRANSMISSION-G8.01"
	switch code {
	case 6:
		if m3(d, ix, g, n) {
			r3(d, ix, g, n, out)
		}
	}
	// pattern "F10-TRANSMISSION-G6.29"
	switch code {
	case 2:
		if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		}
	}
	// pattern "F10-EMETTEUR-G6.22"
	switch code {
	case 1:
		if m5(d, ix, g, n) {
			r5(d, ix, g, n, out)
		}
	}
	// pattern "F10-EMETTEUR-G7.51"
	switch code {
	case 10:
		if m6(d, ix, g, n) {
			r6(d, ix, g, n, out)
		}
	}
	// pattern "F10-DECLARANT-G6.26"
	switch code {
	case 1:
		if m7(d, ix, g, n) {
			r7(d, ix, g, n, out)
		}
	}
	// pattern "F10-DECLARANT-G7.52"
	switch code {
	case 10:
		if m8(d, ix, g, n) {
			r8(d, ix, g, n, out)
		}
	}
	// pattern "F10-PERIODE-TX-G1.09a"
	switch code {
	case 12:
		if m9(d, ix, g, n) {
			r9(d, ix, g, n, out)
		}
	}
	// pattern "F10-PERIODE-TX-G1.09b"
	switch code {
	case 14:
		if m10(d, ix, g, n) {
			r10(d, ix, g, n, out)
		}
	}
	// pattern "F10-PERIODE-TX-G6.25"
	switch code {
	case 13:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-G1.01"
	switch code {
	case 6:
		if m12(d, ix, g, n) {
			r12(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-G1.02"
	switch code {
	case 16:
		if m13(d, ix, g, n) {
			r13(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-G1.60"
	switch code {
	case 15:
		if m14(d, ix, g, n) {
			r14(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-S1.12"
	switch code {
	case 18:
		if m15(d, ix, g, n) {
			r15(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-G1.05a"
	switch code {
	case 16:
		if m16(d, ix, g, n) {
			r16(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-G1.09a"
	switch code {
	case 19:
		if m17(d, ix, g, n) {
			r17(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-G1.09b"
	switch code {
	case 20:
		if m18(d, ix, g, n) {
			r18(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-P1.11"
	switch code {
	case 21:
		if m19(d, ix, g, n) {
			r19(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-G6.21"
	switch code {
	case 15:
		if m20(d, ix, g, n) {
			r20(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-G1.32a"
	switch code {
	case 15:
		if m21(d, ix, g, n) {
			r21(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-G1.32b"
	switch code {
	case 15:
		if m22(d, ix, g, n) {
			r22(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-G6.28"
	switch code {
	case 15:
		if m23(d, ix, g, n) {
			r23(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-G1.09c"
	switch code {
	case 19:
		if m24(d, ix, g, n) {
			r24(d, ix, g, n, out)
		}
	}
	// pattern "F10-FACTURE-G1.05b"
	switch code {
	case 16:
		if m25(d, ix, g, n) {
			r25(d, ix, g, n, out)
		}
	}
	// pattern "F10-VENDEUR-G2.19a"
	switch code {
	case 28:
		if m26(d, ix, g, n) {
			r26(d, ix, g, n, out)
		}
	}
	// pattern "F10-VENDEUR-G2.19b"
	switch code {
	case 28:
		if m27(d, ix, g, n) {
			r27(d, ix, g, n, out)
		}
	}
	// pattern "F10-VENDEUR-G2.19c"
	switch code {
	case 28:
		if m28(d, ix, g, n) {
			r28(d, ix, g, n, out)
		}
	}
	// pattern "F10-VENDEUR-G2.19d"
	switch code {
	case 28:
		if m29(d, ix, g, n) {
			r29(d, ix, g, n, out)
		}
	}
	// pattern "F10-VENDEUR-G2.19e"
	switch code {
	case 28:
		if m30(d, ix, g, n) {
			r30(d, ix, g, n, out)
		}
	}
	// pattern "F10-VENDEUR-G2.19f"
	switch code {
	case 28:
		if m31(d, ix, g, n) {
			r31(d, ix, g, n, out)
		}
	}
	// pattern "F10-VENDEUR-G2.33a"
	switch code {
	case 29:
		if m32(d, ix, g, n) {
			r32(d, ix, g, n, out)
		}
	}
	// pattern "F10-VENDEUR-G2.33b"
	switch code {
	case 30:
		if m33(d, ix, g, n) {
			r33(d, ix, g, n, out)
		}
	}
	// pattern "F10-VENDEUR-G1.102"
	switch code {
	case 15:
		if m34(d, ix, g, n) {
			r34(d, ix, g, n, out)
		}
	}
	// pattern "F10-VENDEUR-G2.01"
	switch code {
	case 33:
		if m35(d, ix, g, n) {
			r35(d, ix, g, n, out)
		}
	}
	// pattern "F10-ACHETEUR-G2.19a"
	switch code {
	case 28:
		if m36(d, ix, g, n) {
			r36(d, ix, g, n, out)
		}
	}
	// pattern "F10-ACHETEUR-G2.19b"
	switch code {
	case 28:
		if m37(d, ix, g, n) {
			r37(d, ix, g, n, out)
		}
	}
	// pattern "F10-ACHETEUR-G2.19c"
	switch code {
	case 28:
		if m38(d, ix, g, n) {
			r38(d, ix, g, n, out)
		}
	}
	// pattern "F10-ACHETEUR-G2.19d"
	switch code {
	case 28:
		if m39(d, ix, g, n) {
			r39(d, ix, g, n, out)
		}
	}
	// pattern "F10-ACHETEUR-G2.19e"
	switch code {
	case 28:
		if m40(d, ix, g, n) {
			r40(d, ix, g, n, out)
		}
	}
	// pattern "F10-ACHETEUR-G2.19f"
	switch code {
	case 28:
		if m41(d, ix, g, n) {
			r41(d, ix, g, n, out)
		}
	}
	// pattern "F10-ACHETEUR-G2.33a"
	switch code {
	case 27:
		if m42(d, ix, g, n) {
			r42(d, ix, g, n, out)
		}
	}
	// pattern "F10-ACHETEUR-G2.33b"
	switch code {
	case 30:
		if m43(d, ix, g, n) {
			r43(d, ix, g, n, out)
		}
	}
	// pattern "F10-ACHETEUR-G2.01"
	switch code {
	case 33:
		if m44(d, ix, g, n) {
			r44(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIVRAISON-G1.09"
	switch code {
	case 35:
		if m45(d, ix, g, n) {
			r45(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIVRAISON-G2.01"
	switch code {
	case 33:
		if m46(d, ix, g, n) {
			r46(d, ix, g, n, out)
		}
	}
	// pattern "F10-PERIODE-FAC-G1.09a"
	switch code {
	case 12:
		if m47(d, ix, g, n) {
			r47(d, ix, g, n, out)
		}
	}
	// pattern "F10-PERIODE-FAC-G1.09b"
	switch code {
	case 14:
		if m48(d, ix, g, n) {
			r48(d, ix, g, n, out)
		}
	}
	// pattern "F10-PERIODE-FAC-G6.25"
	switch code {
	case 38:
		if m49(d, ix, g, n) {
			r49(d, ix, g, n, out)
		}
	}
	// pattern "F10-REMISE-G2.31"
	switch code {
	case 39:
		if m50(d, ix, g, n) {
			r50(d, ix, g, n, out)
		}
	}
	// pattern "F10-REMISE-G1.24"
	switch code {
	case 41:
		if m51(d, ix, g, n) {
			r51(d, ix, g, n, out)
		}
	}
	// pattern "F10-REMISE-G1.14"
	switch code {
	case 42:
		if m52(d, ix, g, n) {
			r52(d, ix, g, n, out)
		}
	}
	// pattern "F10-TOTAL-G1.14a"
	switch code {
	case 43:
		if m53(d, ix, g, n) {
			r53(d, ix, g, n, out)
		}
	}
	// pattern "F10-TOTAL-TAXAMOUNT"
	switch code {
	case 45:
		if m54(d, ix, g, n) {
			r54(d, ix, g, n, out)
		}
	}
	// pattern "F10-TOTAL-G1.53"
	switch code {
	case 15:
		if m55(d, ix, g, n) {
			r55(d, ix, g, n, out)
		}
	}
	// pattern "F10-TVA-G2.31"
	switch code {
	case 31:
		if m56(d, ix, g, n) {
			r56(d, ix, g, n, out)
		}
	}
	// pattern "F10-TVA-G1.24"
	switch code {
	case 48:
		if m57(d, ix, g, n) {
			r57(d, ix, g, n, out)
		}
	}
	// pattern "F10-TVA-G1.40"
	switch code {
	case 22:
		if m58(d, ix, g, n) {
			r58(d, ix, g, n, out)
		}
	}
	// pattern "F10-TVA-G1.14a"
	switch code {
	case 47:
		if m59(d, ix, g, n) {
			r59(d, ix, g, n, out)
		}
	}
	// pattern "F10-TVA-G1.14b"
	switch code {
	case 45:
		if m60(d, ix, g, n) {
			r60(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIGNE-G1.09a"
	switch code {
	case 12:
		if m61(d, ix, g, n) {
			r61(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIGNE-G1.09b"
	switch code {
	case 14:
		if m62(d, ix, g, n) {
			r62(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIGNE-G6.25"
	switch code {
	case 38:
		if m63(d, ix, g, n) {
			r63(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIGNE-G2.01"
	switch code {
	case 33:
		if m64(d, ix, g, n) {
			r64(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIGNE-G1.14"
	switch code {
	case 42:
		if m65(d, ix, g, n) {
			r65(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIGNE-G1.15"
	switch code {
	case 50:
		if m66(d, ix, g, n) {
			r66(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIGNE-G1.16a"
	switch code {
	case 51:
		if m67(d, ix, g, n) {
			r67(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIGNE-G1.16b"
	switch code {
	case 53:
		if m68(d, ix, g, n) {
			r68(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIGNE-G1.16c"
	switch code {
	case 54:
		if m69(d, ix, g, n) {
			r69(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIGNE-G1.55"
	switch code {
	case 52:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIGNE-G1.09c"
	switch code {
	case 19:
		if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		}
	}
	// pattern "F10-LIGNE-G1.05"
	switch code {
	case 16:
		if m72(d, ix, g, n) {
			r72(d, ix, g, n, out)
		}
	}
	// pattern "F10-TRANSAC-G1.09"
	switch code {
	case 35:
		if m73(d, ix, g, n) {
			r73(d, ix, g, n, out)
		}
	}
	// pattern "F10-TRANSAC-G1.68"
	switch code {
	case 56:
		if m74(d, ix, g, n) {
			r74(d, ix, g, n, out)
		}
	}
	// pattern "F10-TRANSAC-P1.11"
	switch code {
	case 21:
		if m75(d, ix, g, n) {
			r75(d, ix, g, n, out)
		}
	}
	// pattern "F10-TRANSAC-G1.24b"
	switch code {
	case 41:
		if m76(d, ix, g, n) {
			r76(d, ix, g, n, out)
		}
	}
	// pattern "F10-TRANSAC-G1.14a"
	switch code {
	case 43:
		if m77(d, ix, g, n) {
			r77(d, ix, g, n, out)
		}
	}
	// pattern "F10-TRANSAC-G1.14b"
	switch code {
	case 58:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		}
	}
	// pattern "F10-TRANSAC-G1.14c"
	switch code {
	case 47:
		if m79(d, ix, g, n) {
			r79(d, ix, g, n, out)
		}
	}
	// pattern "F10-TRANSAC-G1.14d"
	switch code {
	case 58:
		if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		}
	}
	// pattern "F10-TRANSAC-G1.53"
	switch code {
	case 55:
		if m81(d, ix, g, n) {
			r81(d, ix, g, n, out)
		}
	}
	// pattern "F10-PERIODE-PMT-G1.09a"
	switch code {
	case 12:
		if m82(d, ix, g, n) {
			r82(d, ix, g, n, out)
		}
	}
	// pattern "F10-PERIODE-PMT-G1.09b"
	switch code {
	case 14:
		if m83(d, ix, g, n) {
			r83(d, ix, g, n, out)
		}
	}
	// pattern "F10-PERIODE-PMT-G6.25"
	switch code {
	case 13:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	}
	// pattern "F10-PMT-FACTURE-G1.05"
	switch code {
	case 60:
		if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		}
	}
	// pattern "F10-PMT-FACTURE-G1.09"
	switch code {
	case 19:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		}
	}
	// pattern "F10-PMT-ENCAISSEMENT-G1.09"
	switch code {
	case 35:
		if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	}
	// pattern "F10-PMT-ENCAISSEMENT-G1.24"
	switch code {
	case 41:
		if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		}
	}
	// pattern "F10-PMT-ENCAISSEMENT-G6.27a"
	switch code {
	case 62:
		if m89(d, ix, g, n) {
			r89(d, ix, g, n, out)
		}
	}
	// pattern "F10-PMT-ENCAISSEMENT-G1.16"
	switch code {
	case 42:
		if m90(d, ix, g, n) {
			r90(d, ix, g, n, out)
		}
	}
	// pattern "F10-PMT-AGREGE-G1.09"
	switch code {
	case 35:
		if m91(d, ix, g, n) {
			r91(d, ix, g, n, out)
		}
	}
	// pattern "F10-PMT-AGREGE-G1.24"
	switch code {
	case 41:
		if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		}
	}
	// pattern "F10-PMT-AGREGE-G6.27b"
	switch code {
	case 62:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	}
	// pattern "F10-PMT-AGREGE-G1.16"
	switch code {
	case 42:
		if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		}
	}
	// pattern "F10-PMT-DEVISE-G1.10"
	switch code {
	case 46:
		if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	}
	// pattern "F10-TX-DEVISE-G1.10"
	switch code {
	case 46:
		if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
		}
	case 59:
		if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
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
