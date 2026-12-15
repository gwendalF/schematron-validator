// Code généré par sch2go — NE PAS MODIFIER.

package ublextendedctcfrbrfrflux2ublwarning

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
	AssertsTotal    = 175
	AssertsCompiled = 175
)

// Unsupported liste ce que le générateur n'a pas pu traduire.
var Unsupported = []rt.Unsupported{}

var re0 = regexp.MustCompile("^[A-Za-z0-9+\\-_/]+$")
var re1 = regexp.MustCompile(" ")
var re2 = regexp.MustCompile("^20\\d{2}-(0[1-9]|1[0-2])-(0[1-9]|[12]\\d|3[01])$")
var re3 = regexp.MustCompile("\\s+")
var re4 = regexp.MustCompile("^\\d{14}$")
var re5 = regexp.MustCompile("^[A-Za-z0-9+\\-_.]+$")
var re6 = regexp.MustCompile("^[-]?\\d{1,19}(\\.\\d{1,2})?$")
var re7 = regexp.MustCompile("\\.")
var re8 = regexp.MustCompile("^[-]?\\d{1,19}(\\.\\d{1,4})?$")
var re9 = regexp.MustCompile("^\\d{1,19}(\\.\\d{1,6})?$")
var re10 = regexp.MustCompile("^[-]?\\d{1,19}(\\.\\d{1,6})?$")
var re11 = regexp.MustCompile("^\\d{1,4}(\\.\\d{1,2})?$")
var re12 = regexp.MustCompile("#PMT#")
var re13 = regexp.MustCompile("#PMD#")
var re14 = regexp.MustCompile("#AAB#")
var re15 = regexp.MustCompile("#TXD#")
var re16 = regexp.MustCompile("^\\d{9}$")
var re17 = regexp.MustCompile("BAR#B2B#")
var re18 = regexp.MustCompile("BAR#B2BINT#")
var re19 = regexp.MustCompile("BAR#B2C#")
var re20 = regexp.MustCompile("BAR#B2CINT#")
var re21 = regexp.MustCompile("BAR#OUTOFSCOPE#")
var re22 = regexp.MustCompile("BAR#ARCHIVEONLY#")

// nameCode : code entier de chaque nom qualifié utilisé par les règles.
func nameCode(ns, local string) uint16 {
	switch local {
	case "AccountingCustomerParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 31
		}
	case "AccountingSupplierParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 4
		}
	case "ActualDeliveryDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 22
		}
	case "AdditionalDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 47
		}
	case "AdditionalItemProperty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 49
		}
	case "AgentParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 33
		}
	case "AllowanceCharge":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 42
		}
	case "AllowanceTotalAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 68
		}
	case "Amount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 66
		}
	case "BaseAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 65
		}
	case "BaseQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 76
		}
	case "BillingReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 12
		}
	case "BillingReferenceLine":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 15
		}
	case "ChargeTotalAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 69
		}
	case "ClassifiedTaxCategory":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 45
		}
	case "CompanyID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 7
		}
	case "ContractDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 54
		}
	case "Country":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 80
		}
	case "CreditNote":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2" {
			return 2
		}
	case "CreditNoteLine":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 9
		}
	case "CreditNoteTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 28
		}
	case "CreditedQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 74
		}
	case "Delivery":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 23
		}
	case "DeliveryLocation":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 38
		}
	case "DeliveryParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 39
		}
	case "DocumentCurrencyCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 60
		}
	case "DocumentDescription":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 48
		}
	case "DocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 16
		}
	case "DocumentStatusCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 14
		}
	case "DocumentTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 17
		}
	case "DueDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 21
		}
	case "EndDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 26
		}
	case "EndpointID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 40
		}
	case "ID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 3
		}
	case "IdentificationCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 81
		}
	case "Invoice":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" {
			return 1
		}
	case "InvoiceDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 13
		}
	case "InvoiceLine":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 8
		}
	case "InvoicePeriod":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 25
		}
	case "InvoiceTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 27
		}
	case "InvoicedQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 73
		}
	case "IssueDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 19
		}
	case "Item":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 10
		}
	case "LegalMonetaryTotal":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 56
		}
	case "LineExtensionAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 67
		}
	case "ManufacturerParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 11
		}
	case "Name":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 50
		}
	case "NameCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 51
		}
	case "Note":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 29
		}
	case "Party":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 5
		}
	case "PartyIdentification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 30
		}
	case "PartyLegalEntity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 6
		}
	case "PartyTaxScheme":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 64
		}
	case "PayableAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 59
		}
	case "PayableRoundingAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 71
		}
	case "PayeeParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 32
		}
	case "PayerParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 34
		}
	case "PaymentDueDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 55
		}
	case "PaymentMandate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 35
		}
	case "PaymentMeans":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 36
		}
	case "Percent":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 46
		}
	case "PostalAddress":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 79
		}
	case "PrepaidAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 57
		}
	case "Price":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 75
		}
	case "PriceAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 77
		}
	case "ProfileID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 18
		}
	case "RegistrationName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 78
		}
	case "ServiceProviderParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 37
		}
	case "StartDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 24
		}
	case "TaxAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 62
		}
	case "TaxCategory":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 41
		}
	case "TaxCurrencyCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 61
		}
	case "TaxExclusiveAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 70
		}
	case "TaxExemptionReason":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 82
		}
	case "TaxInclusiveAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 58
		}
	case "TaxInclusiveLineExtensionAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 84
		}
	case "TaxPointDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 20
		}
	case "TaxRepresentativeParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 63
		}
	case "TaxScheme":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 83
		}
	case "TaxSubtotal":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 43
		}
	case "TaxTotal":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 44
		}
	case "TaxableAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 72
		}
	case "Value":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 52
		}
	case "ValueQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 53
		}
	}
	return 0
}

type globals struct {
	d                      *rt.Doc
	ix                     *rt.Index
	p43_invoiceID          []rt.Node
	p53_sellerID           []rt.Node
	p53_nbSubinvoiceSeller rt.Dec
	h0v                    []rt.Node
	h0ok                   bool
	h1v                    []rt.Node
	h1ok                   bool
}

func newGlobals(d *rt.Doc, ix *rt.Index) *globals {
	g := &globals{d: d, ix: ix}
	// $invoiceID := (ubl:Invoice|/cn:CreditNote)/cbc:ID
	g.p43_invoiceID = rt.Collect(rt.FlatMap(rt.Chain(ix.Children(rt.Node(0), 1), ix.Children(rt.Node(0), 2)), func(n1 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1, 3) }))
	// $sellerID := (ubl:Invoice | cn:CreditNote)/cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID
	g.p53_sellerID = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(rt.Node(0), 1), ix.Children(rt.Node(0), 2)), func(n2 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2, 4) }), func(n3 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3, 5) }), func(n4 rt.Node) iter.Seq[rt.Node] { return ix.Children(n4, 6) }), func(n5 rt.Node) iter.Seq[rt.Node] { return ix.Children(n5, 7) }))
	// $nbSubinvoiceSeller := count((ubl:Invoice/cac:InvoiceLine|cn:CreditNote/cac:CreditNoteLine)[normalize-space(cac:Item/cac:ManufacturerParty/cac:PartyLegalEntity/cbc:CompanyID) = $sellerID and cac:BillingReference[cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP' and not(cac:BillingReferenceLine/cbc:ID)]/cac:InvoiceDocumentReference/cbc:ID = $invoiceID][cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AFL'] = $invoiceID])
	g.p53_nbSubinvoiceSeller = rt.Count(rt.Filter(rt.Filter(rt.Chain(rt.FlatMap(ix.Children(rt.Node(0), 1), func(n6 rt.Node) iter.Seq[rt.Node] { return ix.Children(n6, 8) }), rt.FlatMap(ix.Children(rt.Node(0), 2), func(n7 rt.Node) iter.Seq[rt.Node] { return ix.Children(n7, 9) })), func(p8 rt.Node) bool {
		return (rt.AnyStr(d.Strings(rt.SliceSeq(g.p53_sellerID)), rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(p8, 10), func(n9 rt.Node) iter.Seq[rt.Node] { return ix.Children(n9, 11) }), func(n10 rt.Node) iter.Seq[rt.Node] { return ix.Children(n10, 6) }), func(n11 rt.Node) iter.Seq[rt.Node] { return ix.Children(n11, 7) }))), rt.Flip(rt.Eq)) && rt.AnyStr2(d.Strings(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(p8, 12), func(p12 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p12, 13), func(n13 rt.Node) iter.Seq[rt.Node] { return ix.Children(n13, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(p12, 15), func(n14 rt.Node) iter.Seq[rt.Node] { return ix.Children(n14, 3) })))
		}), func(n15 rt.Node) iter.Seq[rt.Node] { return ix.Children(n15, 13) }), func(n16 rt.Node) iter.Seq[rt.Node] { return ix.Children(n16, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq))
	}), func(p17 rt.Node) bool {
		return rt.AnyStr2(d.Strings(rt.FlatMap(rt.Filter(ix.Children(p17, 16), func(p18 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p18, 17)), "130", rt.Eq) }), func(n19 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n19, 3), func(p20 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p20, "", "schemeID"), "AFL", rt.Eq) })
		})), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq)
	}))
	return g
}

func (g *globals) h0() iter.Seq[rt.Node] {
	if !g.h0ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h0v = rt.Collect(ix.Children(rt.Node(0), 1))
		g.h0ok = true
	}
	return rt.SliceSeq(g.h0v)
}

func (g *globals) h1() iter.Seq[rt.Node] {
	if !g.h1ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h1v = rt.Collect(ix.Children(rt.Node(0), 2))
		g.h1ok = true
	}
	return rt.SliceSeq(g.h1v)
}

// xsl:function custom:is-valid-id-format
func fn_custom_is_valid_id_format(d *rt.Doc, ix *rt.Index, g *globals, p_id string) bool {
	_, _, _ = d, ix, g
	return (((re0.MatchString(rt.NormalizeSpace(p_id)) && !re1.MatchString(p_id)) && !strings.HasPrefix(p_id, " ")) && !strings.HasSuffix(p_id, " "))
}

// xsl:function custom:is-valid-date-format
func fn_custom_is_valid_date_format(d *rt.Doc, ix *rt.Index, g *globals, p_date string) bool {
	_, _, _ = d, ix, g
	v_isFormatValid_21 := re2.MatchString(p_date)
	_ = v_isFormatValid_21
	v_year_22 := rt.ParseDec(rt.Substring(p_date, rt.DecInt(1), true, rt.DecInt(4)))
	_ = v_year_22
	v_month_23 := rt.ParseDec(rt.Substring(p_date, rt.DecInt(6), true, rt.DecInt(2)))
	_ = v_month_23
	v_day_24 := rt.ParseDec(rt.Substring(p_date, rt.DecInt(9), true, rt.DecInt(2)))
	_ = v_day_24
	v_isLeapYear_25 := ((rt.CmpNum(rt.Mod(v_year_22, rt.DecInt(4)), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Mod(v_year_22, rt.DecInt(100)), rt.DecInt(0), rt.Ne)) || rt.CmpNum(rt.Mod(v_year_22, rt.DecInt(400)), rt.DecInt(0), rt.Eq))
	_ = v_isLeapYear_25
	v_maxDay_26 := func() rt.Dec {
		if rt.AnyNum(rt.Of(rt.DecInt(1), rt.DecInt(3), rt.DecInt(5), rt.DecInt(7), rt.DecInt(8), rt.DecInt(10), rt.DecInt(12)), v_month_23, rt.Flip(rt.Eq)) {
			return rt.DecInt(31)
		}
		return func() rt.Dec {
			if rt.AnyNum(rt.Of(rt.DecInt(4), rt.DecInt(6), rt.DecInt(9), rt.DecInt(11)), v_month_23, rt.Flip(rt.Eq)) {
				return rt.DecInt(30)
			}
			return func() rt.Dec {
				if rt.CmpNum(v_month_23, rt.DecInt(2), rt.Eq) && v_isLeapYear_25 {
					return rt.DecInt(29)
				}
				return func() rt.Dec {
					if rt.CmpNum(v_month_23, rt.DecInt(2), rt.Eq) {
						return rt.DecInt(28)
					}
					return rt.DecInt(0)
				}()
			}()
		}()
	}()
	_ = v_maxDay_26
	return (v_isFormatValid_21 && rt.CmpNum(v_day_24, v_maxDay_26, rt.Le))
}

// xsl:function custom:is-valid-document-type-code
func fn_custom_is_valid_document_type_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_document_type_codes_27 := "380 389 393 501 386 500 384 471 472 473 261 262 381 396 502 503"
	_ = v_document_type_codes_27
	return rt.AnyStr(rt.Tokenize(v_document_type_codes_27, re3), p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-billing-mode
func fn_custom_is_valid_billing_mode(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_billing_modes_28 := "B1 S1 M1 B2 S2 M2 S3 B4 S4 M4 S5 S6 B7 S7 B8 S8 M8 B9 S9 M9"
	_ = v_billing_modes_28
	return rt.AnyStr(rt.Tokenize(v_billing_modes_28, re3), p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:check-siret-siren-coherence
func fn_custom_check_siret_siren_coherence(d *rt.Doc, ix *rt.Index, g *globals, p_siret string, p_siren string) bool {
	_, _, _ = d, ix, g
	return (re4.MatchString(p_siret) && rt.CmpStr(rt.Substring(p_siret, rt.DecInt(1), true, rt.DecInt(9)), p_siren, rt.Eq))
}

// xsl:function custom:is-valid-bar-treatment
func fn_custom_is_valid_bar_treatment(d *rt.Doc, ix *rt.Index, g *globals, p_value string) bool {
	_, _, _ = d, ix, g
	return rt.AnyStr(rt.Of("B2B", "B2BINT", "B2C", "B2CINT", "OUTOFSCOPE", "ARCHIVEONLY"), p_value, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-eas-code
func fn_custom_is_valid_eas_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_eas_codes_29 := "AN AQ AS AU EM 0002 0007 0009 0037 0060 0088 0096 0097 0106        0130 0135 0142 0147 0151 0154 0158 0170 0177 0183 0184 0188 0190        0191 0192 0193 0194 0195 0196 0198 0199 0200 0201 0202 0203 0204        0205 0208 0209 0210 0211 0212 0213 0215 0216 0217 0218 0221 0225        0230 0235 0240 9910 9913 9914 9915 9918 9919 9920 9922 9923 9924        9925 9926 9927 9928 9929 9930 9931 9932 9933 9934 9935 9936 9937        9938 9939 9940 9941 9942 9943 9944 9945 9946 9947 9948 9949 9950        9951 9952 9953 9957 9959"
	_ = v_eas_codes_29
	return rt.AnyStr(rt.Tokenize(v_eas_codes_29, re3), p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-vat-category-code
func fn_custom_is_valid_vat_category_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_validCodes_30 := rt.Of("S", "E", "AE", "K", "G", "O", "Z")
	_ = v_validCodes_30
	return rt.AnyStr(v_validCodes_30, p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-vat-rate
func fn_custom_is_valid_vat_rate(d *rt.Doc, ix *rt.Index, g *globals, p_rate string) bool {
	_, _, _ = d, ix, g
	v_validRates_31 := rt.Of("0", "0.0", "0.00", "10", "10.0", "10.00", "13", "13.0", "13.00", "20", "20.0", "20.00", "8.5", "8.50", "19.6", "19.60", "2.1", "2.10", "5.5", "5.50", "7", "7.0", "7.00", "20.6", "20.60", "1.05", "0.9", "0.90", "1.75", "9.2", "9.20", "9.6", "9.60")
	_ = v_validRates_31
	return rt.AnyStr(v_validRates_31, p_rate, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-attachment-code
func fn_custom_is_valid_attachment_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_validCodes_32 := rt.Of("RIB", "LISIBLE", "FEUILLE_DE_STYLE", "PJA", "BORDEREAU_SUIVI", "DOCUMENT_ANNEXE", "BON_LIVRAISON", "BON_COMMANDE", "BORDEREAU_SUIVI_VALIDATION", "ETAT_ACOMPTE", "FACTURE_PAIEMENT_DIRECT", "RECAPITULATIF_COTRAITANCE")
	_ = v_validCodes_32
	return rt.AnyStr(v_validCodes_32, p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-schemeid-format
func fn_custom_is_valid_schemeid_format(d *rt.Doc, ix *rt.Index, g *globals, p_value string) bool {
	_, _, _ = d, ix, g
	return re5.MatchString(p_value)
}

// xsl:function custom:is-valid-decimal-19-2
func fn_custom_is_valid_decimal_19_2(d *rt.Doc, ix *rt.Index, g *globals, p_amount string) bool {
	_, _, _ = d, ix, g
	return (re6.MatchString(p_amount) && rt.CmpNum(rt.StringLength(rt.Replace(p_amount, re7, "")), rt.DecInt(19), rt.Le))
}

// xsl:function custom:is-valid-decimal-19-4
func fn_custom_is_valid_decimal_19_4(d *rt.Doc, ix *rt.Index, g *globals, p_quantity string) bool {
	_, _, _ = d, ix, g
	return (re8.MatchString(p_quantity) && rt.CmpNum(rt.StringLength(rt.Replace(p_quantity, re7, "")), rt.DecInt(19), rt.Le))
}

// xsl:function custom:is-valid-decimal-19-6-positive
func fn_custom_is_valid_decimal_19_6_positive(d *rt.Doc, ix *rt.Index, g *globals, p_amount string) bool {
	_, _, _ = d, ix, g
	return (re9.MatchString(p_amount) && rt.CmpNum(rt.StringLength(rt.Replace(p_amount, re7, "")), rt.DecInt(19), rt.Le))
}

// xsl:function custom:is-valid-decimal-19-6
func fn_custom_is_valid_decimal_19_6(d *rt.Doc, ix *rt.Index, g *globals, p_amount string) bool {
	_, _, _ = d, ix, g
	return (re10.MatchString(p_amount) && rt.CmpNum(rt.StringLength(rt.Replace(p_amount, re7, "")), rt.DecInt(19), rt.Le))
}

// xsl:function custom:is-valid-percent-4-2-positive
func fn_custom_is_valid_percent_4_2_positive(d *rt.Doc, ix *rt.Index, g *globals, p_percent string) bool {
	_, _, _ = d, ix, g
	return (re11.MatchString(p_percent) && rt.CmpNum(rt.StringLength(rt.Replace(p_percent, re7, "")), rt.DecInt(4), rt.Le))
}

// xsl:function custom:isSpecialContract
func fn_custom_isSpecialContract(d *rt.Doc, ix *rt.Index, g *globals, p_context iter.Seq[rt.Node]) bool {
	_, _, _ = d, ix, g
	return (rt.Exists(rt.FlatMap(p_context, func(n33 rt.Node) iter.Seq[rt.Node] { return ix.Children(n33, 18) })) && rt.AnyStr(rt.Of("S8", "B8", "M8", "S9", "B9", "M9"), rt.NormalizeSpace(d.FirstString(rt.FlatMap(p_context, func(n34 rt.Node) iter.Seq[rt.Node] { return ix.Children(n34, 18) }))), rt.Flip(rt.Eq)))
}

// xsl:function custom:isSpecialContractMV
func fn_custom_isSpecialContractMV(d *rt.Doc, ix *rt.Index, g *globals, p_context iter.Seq[rt.Node]) bool {
	_, _, _ = d, ix, g
	return (rt.Exists(rt.FlatMap(p_context, func(n35 rt.Node) iter.Seq[rt.Node] { return ix.Children(n35, 18) })) && rt.AnyStr(rt.Of("S8", "B8", "M8"), rt.NormalizeSpace(d.FirstString(rt.FlatMap(p_context, func(n36 rt.Node) iter.Seq[rt.Node] { return ix.Children(n36, 18) }))), rt.Flip(rt.Eq)))
}

// xsl:function custom:isSpecialContractBD
func fn_custom_isSpecialContractBD(d *rt.Doc, ix *rt.Index, g *globals, p_context iter.Seq[rt.Node]) bool {
	_, _, _ = d, ix, g
	return (rt.Exists(rt.FlatMap(p_context, func(n37 rt.Node) iter.Seq[rt.Node] { return ix.Children(n37, 18) })) && rt.AnyStr(rt.Of("S9", "B9", "M9"), rt.NormalizeSpace(d.FirstString(rt.FlatMap(p_context, func(n38 rt.Node) iter.Seq[rt.Node] { return ix.Children(n38, 18) }))), rt.Flip(rt.Eq)))
}

// contexte : ubl:Invoice/cbc:ID | cn:CreditNote/cbc:ID
func m1(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool { p39, ok := d.Parent(node); return ok && (ix.Code(p39) == 1) }()) || ((ix.Code(node) == 3) && func() bool { p40, ok := d.Parent(node); return ok && (ix.Code(p40) == 2) }())
}

func r1(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-01_BT-1-1] string-length(.) le 35
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(35), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-01_BT-1-1", Flag: "warning", Message: "[BR-FR-01/BT-1] : L'identifiant de facture (cbc:ID) ne doit pas dépasser 35 caractères. Valeur actuelle : \"{.}\". Veuillez vérifier que l'identifiant respecte cette limite.", Location: d.Location(c0)})
	}
	// [BR-FR-01_BT-1-2] custom:is-valid-id-format(.)
	if !(fn_custom_is_valid_id_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-01_BT-1-2", Flag: "warning", Message: "[BR-FR-01/BT-1] : L'identifiant de facture (cbc:ID) contient des caractères non autorisés. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles + - _ / sont autorisés, sans espaces.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:BillingReference/cac:InvoiceDocumentReference/cbc:ID | cn:CreditNote/cac:BillingReference/cac:InvoiceDocumentReference/cbc:ID
func m2(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p41, ok := d.Parent(node)
		return ok && ((ix.Code(p41) == 13) && func() bool {
			p42, ok := d.Parent(p41)
			return ok && ((ix.Code(p42) == 12) && func() bool { p43, ok := d.Parent(p42); return ok && (ix.Code(p43) == 1) }())
		}())
	}()) || ((ix.Code(node) == 3) && func() bool {
		p44, ok := d.Parent(node)
		return ok && ((ix.Code(p44) == 13) && func() bool {
			p45, ok := d.Parent(p44)
			return ok && ((ix.Code(p45) == 12) && func() bool { p46, ok := d.Parent(p45); return ok && (ix.Code(p46) == 2) }())
		}())
	}())
}

func r2(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-01_BT-25-1] string-length(.) le 35
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(35), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-01_BT-25-1", Flag: "warning", Message: "[BR-FR-01/BT-25] : L'identifiant de facture référencée (cbc:ID) ne doit pas dépasser 35 caractères. Valeur actuelle : \"{.}\". Veuillez vérifier que l'identifiant respecte cette limite.", Location: d.Location(c0)})
	}
	// [BR-FR-01_BT-25-2] custom:is-valid-id-format(.)
	if !(fn_custom_is_valid_id_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-01_BT-25-2", Flag: "warning", Message: "[BR-FR-01/BT-25] : L'identifiant de facture référencée (cbc:ID) contient des caractères non autorisés. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles + - _ / sont autorisés, sans espaces.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:BillingReference/cac:InvoiceDocumentReference/cbc:ID | cn:CreditNote/cac:CreditNoteLine/cac:BillingReference/cac:InvoiceDocumentReference/cbc:ID
func m3(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p47, ok := d.Parent(node)
		return ok && ((ix.Code(p47) == 13) && func() bool {
			p48, ok := d.Parent(p47)
			return ok && ((ix.Code(p48) == 12) && func() bool {
				p49, ok := d.Parent(p48)
				return ok && ((ix.Code(p49) == 8) && func() bool { p50, ok := d.Parent(p49); return ok && (ix.Code(p50) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 3) && func() bool {
		p51, ok := d.Parent(node)
		return ok && ((ix.Code(p51) == 13) && func() bool {
			p52, ok := d.Parent(p51)
			return ok && ((ix.Code(p52) == 12) && func() bool {
				p53, ok := d.Parent(p52)
				return ok && ((ix.Code(p53) == 9) && func() bool { p54, ok := d.Parent(p53); return ok && (ix.Code(p54) == 2) }())
			}())
		}())
	}())
}

func r3(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-01_EXT-FR-FE-136-1] string-length(.) le 35
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(35), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-01_EXT-FR-FE-136-1", Flag: "warning", Message: "[BR-FR-01/EXT-FR-FE-136] : L'identifiant de facture référencée en ligne (cbc:ID) ne doit pas dépasser 35 caractères. Valeur actuelle : \"{.}\". Veuillez vérifier que l'identifiant respecte cette limite.", Location: d.Location(c0)})
	}
	// [BR-FR-01_EXT-FR-FE-136-2] custom:is-valid-id-format(.)
	if !(fn_custom_is_valid_id_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-01_EXT-FR-FE-136-2", Flag: "warning", Message: "[BR-FR-01/EXT-FR-FE-136] : L'identifiant de facture référencée en ligne (cbc:ID) contient des caractères non autorisés. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles + - _ / sont autorisés, sans espaces.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cbc:ID | cn:CreditNote/cbc:ID
func m4(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool { p55, ok := d.Parent(node); return ok && (ix.Code(p55) == 1) }()) || ((ix.Code(node) == 3) && func() bool { p56, ok := d.Parent(node); return ok && (ix.Code(p56) == 2) }())
}

func r4(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-02_BT-1] custom:is-valid-id-format(.)
	if !(fn_custom_is_valid_id_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-02_BT-1", Flag: "warning", Message: "[BR-FR-02/BT-1 : L'identifiant de facture (cbc:ID) doit être composé uniquement de caractères alphanumériques (A-Z, a-z, 0-9) et peut contenir les caractères spéciaux autorisés : tiret (-), plus (+), tiret bas (_), barre oblique (/). Il ne doit pas contenir uniquement des espaces, ni commencer ou se terminer par un espace, ni contenir d'espaces consécutifs. Valeur actuelle : \"{.}\". Veuillez corriger le format de l'identifiant.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:BillingReference/cac:InvoiceDocumentReference/cbc:ID | cn:CreditNote/cac:BillingReference/cac:InvoiceDocumentReference/cbc:ID
func m5(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p57, ok := d.Parent(node)
		return ok && ((ix.Code(p57) == 13) && func() bool {
			p58, ok := d.Parent(p57)
			return ok && ((ix.Code(p58) == 12) && func() bool { p59, ok := d.Parent(p58); return ok && (ix.Code(p59) == 1) }())
		}())
	}()) || ((ix.Code(node) == 3) && func() bool {
		p60, ok := d.Parent(node)
		return ok && ((ix.Code(p60) == 13) && func() bool {
			p61, ok := d.Parent(p60)
			return ok && ((ix.Code(p61) == 12) && func() bool { p62, ok := d.Parent(p61); return ok && (ix.Code(p62) == 2) }())
		}())
	}())
}

func r5(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-02_BT-25] custom:is-valid-id-format(.)
	if !(fn_custom_is_valid_id_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-02_BT-25", Flag: "warning", Message: "[BR-FR-02/BT-25] : L'identifiant de facture référencée (cbc:ID) doit respecter le format autorisé : caractères alphanumériques et les symboles - + _ /. Il ne doit pas contenir uniquement des espaces, ni commencer ou se terminer par un espace, ni contenir d'espaces consécutifs. Valeur actuelle : \"{.}\". Veuillez corriger le format de l'identifiant.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:BillingReference/cac:InvoiceDocumentReference/cbc:ID | cn:CreditNote/cac:CreditNoteLine/cac:BillingReference/cac:InvoiceDocumentReference/cbc:ID
func m6(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p63, ok := d.Parent(node)
		return ok && ((ix.Code(p63) == 13) && func() bool {
			p64, ok := d.Parent(p63)
			return ok && ((ix.Code(p64) == 12) && func() bool {
				p65, ok := d.Parent(p64)
				return ok && ((ix.Code(p65) == 8) && func() bool { p66, ok := d.Parent(p65); return ok && (ix.Code(p66) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 3) && func() bool {
		p67, ok := d.Parent(node)
		return ok && ((ix.Code(p67) == 13) && func() bool {
			p68, ok := d.Parent(p67)
			return ok && ((ix.Code(p68) == 12) && func() bool {
				p69, ok := d.Parent(p68)
				return ok && ((ix.Code(p69) == 9) && func() bool { p70, ok := d.Parent(p69); return ok && (ix.Code(p70) == 2) }())
			}())
		}())
	}())
}

func r6(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-02_EXT-FR-FE-136] custom:is-valid-id-format(.)
	if !(fn_custom_is_valid_id_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-02_EXT-FR-FE-136", Flag: "warning", Message: "[BR-FR-02/EXT-FR-FE-136] : L'identifiant de facture référencée en ligne (cbc:ID) doit respecter le format autorisé : caractères alphanumériques et les symboles - + _ /. Il ne doit pas contenir uniquement des espaces, ni commencer ou se terminer par un espace, ni contenir d'espaces consécutifs. Valeur actuelle : \"{.}\". Veuillez corriger le format de l'identifiant.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cbc:IssueDate | cn:CreditNote/cbc:IssueDate
func m7(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool { p71, ok := d.Parent(node); return ok && (ix.Code(p71) == 1) }()) || ((ix.Code(node) == 19) && func() bool { p72, ok := d.Parent(node); return ok && (ix.Code(p72) == 2) }())
}

func r7(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-2] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-2", Flag: "warning", Message: "[BR-FR-03/BT-2] : La date d’émission doit contenir une année comprise entre 2000 et 2099, au format AAAAMMJJ. Valeur actuelle : \"{.}\". Veuillez vérifier que l’année est correcte et que le format est conforme.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cbc:TaxPointDate | cn:CreditNote/cbc:TaxPointDate
func m8(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && func() bool { p73, ok := d.Parent(node); return ok && (ix.Code(p73) == 1) }()) || ((ix.Code(node) == 20) && func() bool { p74, ok := d.Parent(node); return ok && (ix.Code(p74) == 2) }())
}

func r8(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-7] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-7", Flag: "warning", Message: "[BR-FR-03/BT-7] : La date de fait générateur de la taxe doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cbc:DueDate | cn:CreditNote/cbc:DueDate
func m9(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 21) && func() bool { p75, ok := d.Parent(node); return ok && (ix.Code(p75) == 1) }()) || ((ix.Code(node) == 21) && func() bool { p76, ok := d.Parent(node); return ok && (ix.Code(p76) == 2) }())
}

func r9(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-9] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-9", Flag: "warning", Message: "[BR-FR-03/BT-9] : La date d’échéance doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:BillingReference/cac:InvoiceDocumentReference/cbc:IssueDate | cn:CreditNote/cac:BillingReference/cac:InvoiceDocumentReference/cbc:IssueDate
func m10(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool {
		p77, ok := d.Parent(node)
		return ok && ((ix.Code(p77) == 13) && func() bool {
			p78, ok := d.Parent(p77)
			return ok && ((ix.Code(p78) == 12) && func() bool { p79, ok := d.Parent(p78); return ok && (ix.Code(p79) == 1) }())
		}())
	}()) || ((ix.Code(node) == 19) && func() bool {
		p80, ok := d.Parent(node)
		return ok && ((ix.Code(p80) == 13) && func() bool {
			p81, ok := d.Parent(p80)
			return ok && ((ix.Code(p81) == 12) && func() bool { p82, ok := d.Parent(p81); return ok && (ix.Code(p82) == 2) }())
		}())
	}())
}

func r10(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-26] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-26", Flag: "warning", Message: "[BR-FR-03/BT-26] : La date d’émission de la facture référencée doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:Delivery/cbc:ActualDeliveryDate | cn:CreditNote/cac:Delivery/cbc:ActualDeliveryDate
func m11(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 22) && func() bool {
		p83, ok := d.Parent(node)
		return ok && ((ix.Code(p83) == 23) && func() bool { p84, ok := d.Parent(p83); return ok && (ix.Code(p84) == 1) }())
	}()) || ((ix.Code(node) == 22) && func() bool {
		p85, ok := d.Parent(node)
		return ok && ((ix.Code(p85) == 23) && func() bool { p86, ok := d.Parent(p85); return ok && (ix.Code(p86) == 2) }())
	}())
}

func r11(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-72] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-72", Flag: "warning", Message: "[BR-FR-03/BT-72] : La date de livraison effective doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoicePeriod/cbc:StartDate | cn:CreditNote/cac:InvoicePeriod/cbc:StartDate
func m12(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && func() bool {
		p87, ok := d.Parent(node)
		return ok && ((ix.Code(p87) == 25) && func() bool { p88, ok := d.Parent(p87); return ok && (ix.Code(p88) == 1) }())
	}()) || ((ix.Code(node) == 24) && func() bool {
		p89, ok := d.Parent(node)
		return ok && ((ix.Code(p89) == 25) && func() bool { p90, ok := d.Parent(p89); return ok && (ix.Code(p90) == 2) }())
	}())
}

func r12(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-73] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-73", Flag: "warning", Message: "[BR-FR-03/BT-73] : La date de début de période de facturation doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoicePeriod/cbc:EndDate | cn:CreditNote/cac:InvoicePeriod/cbc:EndDate
func m13(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p91, ok := d.Parent(node)
		return ok && ((ix.Code(p91) == 25) && func() bool { p92, ok := d.Parent(p91); return ok && (ix.Code(p92) == 1) }())
	}()) || ((ix.Code(node) == 26) && func() bool {
		p93, ok := d.Parent(node)
		return ok && ((ix.Code(p93) == 25) && func() bool { p94, ok := d.Parent(p93); return ok && (ix.Code(p94) == 2) }())
	}())
}

func r13(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-74] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-74", Flag: "warning", Message: "[BR-FR-03/BT-74] : La date de fin de période de facturation doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:BillingReference/cac:InvoiceDocumentReference/cbc:IssueDate | cn:CreditNote/cac:CreditNoteLine/cac:BillingReference/cac:InvoiceDocumentReference/cbc:IssueDate
func m14(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool {
		p95, ok := d.Parent(node)
		return ok && ((ix.Code(p95) == 13) && func() bool {
			p96, ok := d.Parent(p95)
			return ok && ((ix.Code(p96) == 12) && func() bool {
				p97, ok := d.Parent(p96)
				return ok && ((ix.Code(p97) == 8) && func() bool { p98, ok := d.Parent(p97); return ok && (ix.Code(p98) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 19) && func() bool {
		p99, ok := d.Parent(node)
		return ok && ((ix.Code(p99) == 13) && func() bool {
			p100, ok := d.Parent(p99)
			return ok && ((ix.Code(p100) == 12) && func() bool {
				p101, ok := d.Parent(p100)
				return ok && ((ix.Code(p101) == 9) && func() bool { p102, ok := d.Parent(p101); return ok && (ix.Code(p102) == 2) }())
			}())
		}())
	}())
}

func r14(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_EXT-FR-FE-138] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_EXT-FR-FE-138", Flag: "warning", Message: "[BR-FR-03/EXT-FR-FE-138] : La date d’émission de la facture référencée en ligne doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:Delivery/cbc:ActualDeliveryDate | cn:CreditNote/cac:CreditNoteLine/cac:Delivery/cbc:ActualDeliveryDate
func m15(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 22) && func() bool {
		p103, ok := d.Parent(node)
		return ok && ((ix.Code(p103) == 23) && func() bool {
			p104, ok := d.Parent(p103)
			return ok && ((ix.Code(p104) == 8) && func() bool { p105, ok := d.Parent(p104); return ok && (ix.Code(p105) == 1) }())
		}())
	}()) || ((ix.Code(node) == 22) && func() bool {
		p106, ok := d.Parent(node)
		return ok && ((ix.Code(p106) == 23) && func() bool {
			p107, ok := d.Parent(p106)
			return ok && ((ix.Code(p107) == 9) && func() bool { p108, ok := d.Parent(p107); return ok && (ix.Code(p108) == 2) }())
		}())
	}())
}

func r15(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_EXT-FR-FE-158] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_EXT-FR-FE-158", Flag: "warning", Message: "[BR-FR-03/EXT-FR-FE-158] : La date de livraison effective en ligne doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:InvoicePeriod/cbc:StartDate | cn:CreditNote/cac:CreditNoteLine/cac:InvoicePeriod/cbc:StartDate
func m16(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && func() bool {
		p109, ok := d.Parent(node)
		return ok && ((ix.Code(p109) == 25) && func() bool {
			p110, ok := d.Parent(p109)
			return ok && ((ix.Code(p110) == 8) && func() bool { p111, ok := d.Parent(p110); return ok && (ix.Code(p111) == 1) }())
		}())
	}()) || ((ix.Code(node) == 24) && func() bool {
		p112, ok := d.Parent(node)
		return ok && ((ix.Code(p112) == 25) && func() bool {
			p113, ok := d.Parent(p112)
			return ok && ((ix.Code(p113) == 9) && func() bool { p114, ok := d.Parent(p113); return ok && (ix.Code(p114) == 2) }())
		}())
	}())
}

func r16(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-134] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-134", Flag: "warning", Message: "[BR-FR-03/BT-134] : La date de début de période de facturation en ligne doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:InvoicePeriod/cbc:EndDate | cn:CreditNote/cac:CreditNoteLine/cac:InvoicePeriod/cbc:EndDate
func m17(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p115, ok := d.Parent(node)
		return ok && ((ix.Code(p115) == 25) && func() bool {
			p116, ok := d.Parent(p115)
			return ok && ((ix.Code(p116) == 8) && func() bool { p117, ok := d.Parent(p116); return ok && (ix.Code(p117) == 1) }())
		}())
	}()) || ((ix.Code(node) == 26) && func() bool {
		p118, ok := d.Parent(node)
		return ok && ((ix.Code(p118) == 25) && func() bool {
			p119, ok := d.Parent(p118)
			return ok && ((ix.Code(p119) == 9) && func() bool { p120, ok := d.Parent(p119); return ok && (ix.Code(p120) == 2) }())
		}())
	}())
}

func r17(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-135] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-135", Flag: "warning", Message: "[BR-FR-03/BT-135] : La date de fin de période de facturation en ligne doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cbc:InvoiceTypeCode | cn:CreditNote/cbc:CreditNoteTypeCode
func m18(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && func() bool { p121, ok := d.Parent(node); return ok && (ix.Code(p121) == 1) }()) || ((ix.Code(node) == 28) && func() bool { p122, ok := d.Parent(node); return ok && (ix.Code(p122) == 2) }())
}

func r18(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-04_BT-3] . = ('380','389','393','501','386','500','384','471','472','473','261','262','381','396','502','503')
	if !(rt.AnyStr(rt.Of("380", "389", "393", "501", "386", "500", "384", "471", "472", "473", "261", "262", "381", "396", "502", "503"), d.StringValue(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-04_BT-3", Flag: "warning", Message: "[BR-FR-04/BT-3] : Le code type de document (cbc:InvoiceTypeCode\") n’est pas autorisé. Valeurs acceptées : 380, 389, 393, 501, 386, 500, 384, 471, 472, 473, 261, 262, 381, 396, 502, 503. Valeur actuelle : \"{.}\". Veuillez utiliser un code conforme à la liste autorisée. Les autres codes définis dans la norme UNTDID 1001 ne doivent pas être utilisés.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:BillingReference/cac:InvoiceDocumentReference/cbc:DocumentTypeCode | cn:CreditNote/cac:BillingReference/cac:InvoiceDocumentReference/cbc:DocumentTypeCode
func m19(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 17) && func() bool {
		p123, ok := d.Parent(node)
		return ok && ((ix.Code(p123) == 13) && func() bool {
			p124, ok := d.Parent(p123)
			return ok && ((ix.Code(p124) == 12) && func() bool { p125, ok := d.Parent(p124); return ok && (ix.Code(p125) == 1) }())
		}())
	}()) || ((ix.Code(node) == 17) && func() bool {
		p126, ok := d.Parent(node)
		return ok && ((ix.Code(p126) == 13) && func() bool {
			p127, ok := d.Parent(p126)
			return ok && ((ix.Code(p127) == 12) && func() bool { p128, ok := d.Parent(p127); return ok && (ix.Code(p128) == 2) }())
		}())
	}())
}

func r19(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-04_EXT-FR-FE-02] . = ('380','389','393','501','386','500','384','471','472','473','261','262','381','396','502','503')
	if !(rt.AnyStr(rt.Of("380", "389", "393", "501", "386", "500", "384", "471", "472", "473", "261", "262", "381", "396", "502", "503"), d.StringValue(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-04_EXT-FR-FE-02", Flag: "warning", Message: "[BR-FR-04/EXT-FR-FE-02] : Le code type de document référencé (cbc:DocumentTypeCode) n’est pas autorisé. Valeurs acceptées : 380, 389, 393, 501, 386, 500, 384, 471, 472, 473, 261, 262, 381, 396, 502, 503. Valeur actuelle : \"{.}\". Veuillez utiliser un code conforme à la liste autorisée.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:BillingReference/cac:InvoiceDocumentReference/cbc:DocumentTypeCode | cn:CreditNote/cac:CreditNoteLine/cac:BillingReference/cac:InvoiceDocumentReference/cbc:DocumentTypeCode
func m20(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 17) && func() bool {
		p129, ok := d.Parent(node)
		return ok && ((ix.Code(p129) == 13) && func() bool {
			p130, ok := d.Parent(p129)
			return ok && ((ix.Code(p130) == 12) && func() bool {
				p131, ok := d.Parent(p130)
				return ok && ((ix.Code(p131) == 8) && func() bool { p132, ok := d.Parent(p131); return ok && (ix.Code(p132) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 17) && func() bool {
		p133, ok := d.Parent(node)
		return ok && ((ix.Code(p133) == 13) && func() bool {
			p134, ok := d.Parent(p133)
			return ok && ((ix.Code(p134) == 12) && func() bool {
				p135, ok := d.Parent(p134)
				return ok && ((ix.Code(p135) == 9) && func() bool { p136, ok := d.Parent(p135); return ok && (ix.Code(p136) == 2) }())
			}())
		}())
	}())
}

func r20(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-04_EXT-FR-FE-137] . = ('380','389','393','501','386','500','384','471','472','473','261','262','381','396','502','503')
	if !(rt.AnyStr(rt.Of("380", "389", "393", "501", "386", "500", "384", "471", "472", "473", "261", "262", "381", "396", "502", "503"), d.StringValue(c0), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-04_EXT-FR-FE-137", Flag: "warning", Message: "[BR-FR-04/EXT-FR-FE-137] : Le code type de document référencé en ligne (cbc:DocumentTypeCode) n’est pas autorisé. Valeurs acceptées : 380, 389, 393, 501, 386, 500, 384, 471, 472, 473, 261, 262, 381, 396, 502, 503. Valeur actuelle : \"{.}\". Veuillez utiliser un code conforme à la liste autorisée.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m21(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r21(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $allNotes := string-join(./cbc:Note, '#')
	v_allNotes := rt.StringJoin(d.Strings(ix.Children(c0, 29)), "#")
	_ = v_allNotes
	// [BR-FR-05_BT-22-1] contains($allNotes, '#PMT#')
	if !(strings.Contains(v_allNotes, "#PMT#")) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-05_BT-22-1", Flag: "warning", Message: "[BR-FR-05/BT-22] : La mention relative aux frais de recouvrement (code PMT) est absente. Elle est obligatoire dans les notes (BG-3).", Location: d.Location(c0)})
	}
	// [BR-FR-05_BT-22-2] contains($allNotes, '#PMD#')
	if !(strings.Contains(v_allNotes, "#PMD#")) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-05_BT-22-2", Flag: "warning", Message: "[BR-FR-05/BT-22] : La mention relative aux pénalités de retard (code PMD) est absente. Elle est obligatoire dans les notes (BG-3).", Location: d.Location(c0)})
	}
	// [BR-FR-05_BT-22-3] contains($allNotes, '#AAB#')
	if !(strings.Contains(v_allNotes, "#AAB#")) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-05_BT-22-3", Flag: "warning", Message: "[BR-FR-05/BT-22] : La mention relative à l’escompte ou à son absence (code AAB) est absente. Elle est obligatoire dans les notes (BG-3).", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m22(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r22(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $allNotes := string-join(./cbc:Note, '#')
	v_allNotes := rt.StringJoin(d.Strings(ix.Children(c0, 29)), "#")
	_ = v_allNotes
	// [BR-FR-06_BT-21-1] count(tokenize($allNotes, '#PMT#')) - 1  le 1
	if !(rt.CmpNum(rt.Sub(rt.Count(rt.Tokenize(v_allNotes, re12)), rt.DecInt(1)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-06_BT-21-1", Flag: "warning", Message: "[BR-FR-06/BT-21] : Le code sujet PMT (indemnité forfaitaire pour frais de recouvrement) ne doit apparaître qu'une seule fois dans les notes (BG-3).", Location: d.Location(c0)})
	}
	// [BR-FR-06_BT-21-2] count(tokenize($allNotes, '#PMD#')) - 1  le 1
	if !(rt.CmpNum(rt.Sub(rt.Count(rt.Tokenize(v_allNotes, re13)), rt.DecInt(1)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-06_BT-21-2", Flag: "warning", Message: "[BR-FR-06/BT-21] : Le code sujet PMD (pénalités de retard) ne doit apparaître qu'une seule fois dans les notes (BG-3).", Location: d.Location(c0)})
	}
	// [BR-FR-06_BT-21-3] count(tokenize($allNotes, '#AAB#')) - 1  le 1
	if !(rt.CmpNum(rt.Sub(rt.Count(rt.Tokenize(v_allNotes, re14)), rt.DecInt(1)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-06_BT-21-3", Flag: "warning", Message: "[BR-FR-06/BT-21] : Le code sujet AAB (mention d’escompte ou d’absence d’escompte) ne doit apparaître qu'une seule fois dans les notes (BG-3).", Location: d.Location(c0)})
	}
	// [BR-FR-06_BT-21-4] count(tokenize($allNotes, '#TXD#')) - 1  le 1
	if !(rt.CmpNum(rt.Sub(rt.Count(rt.Tokenize(v_allNotes, re15)), rt.DecInt(1)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-06_BT-21-4", Flag: "warning", Message: "[BR-FR-06/BT-21] : Le code sujet TXD (mention de taxe) ne doit apparaître qu'une seule fois dans les notes (BG-3).", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m23(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r23(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-08_BT-23] custom:is-valid-billing-mode(cbc:ProfileID) and exists(cbc:ProfileID)
	if !(fn_custom_is_valid_billing_mode(d, ix, g, d.FirstString(ix.Children(c0, 18))) && rt.Exists(ix.Children(c0, 18))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-08_BT-23", Flag: "warning", Message: "[BR-FR-08/BT-23] : La valeur du cadre de facturation (ram:ID) est absente ou n’est pas autorisée. Valeurs acceptées : B1, S1, M1, B2, S2, M2, S3, B4, S4, M4, S5, S6, B7, S7, B8, S8, M8, B9, S9, M9. Valeur actuelle : \"{cbc:ProfileID}\". Veuillez utiliser une valeur conforme à la liste des modes de facturation autorisés.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingSupplierParty/cac:Party | cn:CreditNote/cac:AccountingSupplierParty/cac:Party
func m24(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p137, ok := d.Parent(node)
		return ok && ((ix.Code(p137) == 4) && func() bool { p138, ok := d.Parent(p137); return ok && (ix.Code(p138) == 1) }())
	}()) || ((ix.Code(node) == 5) && func() bool {
		p139, ok := d.Parent(node)
		return ok && ((ix.Code(p139) == 4) && func() bool { p140, ok := d.Parent(p139); return ok && (ix.Code(p140) == 2) }())
	}())
}

func r24(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := cac:PartyIdentification/cbc:ID[@schemeID='0009']
	v_siret := rt.FlatMap(ix.Children(c0, 30), func(n141 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n141, 3), func(p142 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p142, "", "schemeID"), "0009", rt.Eq) })
	})
	_ = v_siret
	// $siren := cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002']
	v_siren := rt.FlatMap(ix.Children(c0, 6), func(n143 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n143, 7), func(p144 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p144, "", "schemeID"), "0002", rt.Eq) })
	})
	_ = v_siren
	// [BR-FR-09_BT-29] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), d.FirstString(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_BT-29", Flag: "warning", Message: "[BR-FR-09/BT-29] : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingCustomerParty/cac:Party | cn:CreditNote/cac:AccountingCustomerParty/cac:Party
func m25(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p145, ok := d.Parent(node)
		return ok && ((ix.Code(p145) == 31) && func() bool { p146, ok := d.Parent(p145); return ok && (ix.Code(p146) == 1) }())
	}()) || ((ix.Code(node) == 5) && func() bool {
		p147, ok := d.Parent(node)
		return ok && ((ix.Code(p147) == 31) && func() bool { p148, ok := d.Parent(p147); return ok && (ix.Code(p148) == 2) }())
	}())
}

func r25(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := cac:PartyIdentification/cbc:ID[@schemeID='0009']
	v_siret := rt.FlatMap(ix.Children(c0, 30), func(n149 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n149, 3), func(p150 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p150, "", "schemeID"), "0009", rt.Eq) })
	})
	_ = v_siret
	// $siren := cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002']
	v_siren := rt.FlatMap(ix.Children(c0, 6), func(n151 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n151, 7), func(p152 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p152, "", "schemeID"), "0002", rt.Eq) })
	})
	_ = v_siren
	// [BR-FR-09_BT-46] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), d.FirstString(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_BT-46", Flag: "warning", Message: "[BR-FR-09/BT-46] : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:PayeeParty | cn:CreditNote/cac:PayeeParty
func m26(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 32) && func() bool { p153, ok := d.Parent(node); return ok && (ix.Code(p153) == 1) }()) || ((ix.Code(node) == 32) && func() bool { p154, ok := d.Parent(node); return ok && (ix.Code(p154) == 2) }())
}

func r26(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := cac:PartyIdentification/cbc:ID[@schemeID='0009']
	v_siret := rt.FlatMap(ix.Children(c0, 30), func(n155 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n155, 3), func(p156 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p156, "", "schemeID"), "0009", rt.Eq) })
	})
	_ = v_siret
	// $siren := if (string(cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'])) then cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'] else substring($siret[1], 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 6), func(n157 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n157, 7), func(p158 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p158, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 6), func(n159 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n159, 7), func(p160 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p160, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(rt.Nth(v_siret, 0)), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_BT-60] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_BT-60", Flag: "warning", Message: "[BR-FR-09/BT-60] : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingCustomerParty/cac:Party/cac:AgentParty | cn:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:AgentParty
func m27(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 33) && func() bool {
		p161, ok := d.Parent(node)
		return ok && ((ix.Code(p161) == 5) && func() bool {
			p162, ok := d.Parent(p161)
			return ok && ((ix.Code(p162) == 31) && func() bool { p163, ok := d.Parent(p162); return ok && (ix.Code(p163) == 1) }())
		}())
	}()) || ((ix.Code(node) == 33) && func() bool {
		p164, ok := d.Parent(node)
		return ok && ((ix.Code(p164) == 5) && func() bool {
			p165, ok := d.Parent(p164)
			return ok && ((ix.Code(p165) == 31) && func() bool { p166, ok := d.Parent(p165); return ok && (ix.Code(p166) == 2) }())
		}())
	}())
}

func r27(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := cac:PartyIdentification/cbc:ID[@schemeID='0009']
	v_siret := rt.FlatMap(ix.Children(c0, 30), func(n167 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n167, 3), func(p168 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p168, "", "schemeID"), "0009", rt.Eq) })
	})
	_ = v_siret
	// $siren := if (string(cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'])) then cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'] else substring($siret[1], 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 6), func(n169 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n169, 7), func(p170 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p170, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 6), func(n171 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n171, 7), func(p172 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p172, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(rt.Nth(v_siret, 0)), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_EXT-FR-FE-06] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_EXT-FR-FE-06", Flag: "warning", Message: "[BR-FR-09/EXT-FR-FE-06] : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:PaymentMeans/cac:PaymentMandate/cac:PayerParty | cn:CreditNote/cac:PaymentMeans/cac:PaymentMandate/cac:PayerParty
func m28(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 34) && func() bool {
		p173, ok := d.Parent(node)
		return ok && ((ix.Code(p173) == 35) && func() bool {
			p174, ok := d.Parent(p173)
			return ok && ((ix.Code(p174) == 36) && func() bool { p175, ok := d.Parent(p174); return ok && (ix.Code(p175) == 1) }())
		}())
	}()) || ((ix.Code(node) == 34) && func() bool {
		p176, ok := d.Parent(node)
		return ok && ((ix.Code(p176) == 35) && func() bool {
			p177, ok := d.Parent(p176)
			return ok && ((ix.Code(p177) == 36) && func() bool { p178, ok := d.Parent(p177); return ok && (ix.Code(p178) == 2) }())
		}())
	}())
}

func r28(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := cac:PartyIdentification/cbc:ID[@schemeID='0009']
	v_siret := rt.FlatMap(ix.Children(c0, 30), func(n179 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n179, 3), func(p180 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p180, "", "schemeID"), "0009", rt.Eq) })
	})
	_ = v_siret
	// $siren := if (string(cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'])) then cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'] else substring($siret[1], 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 6), func(n181 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n181, 7), func(p182 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p182, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 6), func(n183 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n183, 7), func(p184 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p184, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(rt.Nth(v_siret, 0)), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_EXT-FR-FE-46] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_EXT-FR-FE-46", Flag: "warning", Message: "[BR-FR-09/EXT-FR-FE-46] : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingSupplierParty/cac:Party/cac:AgentParty | cn:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:AgentParty
func m29(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 33) && func() bool {
		p185, ok := d.Parent(node)
		return ok && ((ix.Code(p185) == 5) && func() bool {
			p186, ok := d.Parent(p185)
			return ok && ((ix.Code(p186) == 4) && func() bool { p187, ok := d.Parent(p186); return ok && (ix.Code(p187) == 1) }())
		}())
	}()) || ((ix.Code(node) == 33) && func() bool {
		p188, ok := d.Parent(node)
		return ok && ((ix.Code(p188) == 5) && func() bool {
			p189, ok := d.Parent(p188)
			return ok && ((ix.Code(p189) == 4) && func() bool { p190, ok := d.Parent(p189); return ok && (ix.Code(p190) == 2) }())
		}())
	}())
}

func r29(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := cac:PartyIdentification/cbc:ID[@schemeID='0009']
	v_siret := rt.FlatMap(ix.Children(c0, 30), func(n191 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n191, 3), func(p192 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p192, "", "schemeID"), "0009", rt.Eq) })
	})
	_ = v_siret
	// $siren := if (string(cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'])) then cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'] else substring($siret[1], 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 6), func(n193 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n193, 7), func(p194 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p194, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 6), func(n195 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n195, 7), func(p196 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p196, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(rt.Nth(v_siret, 0)), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_EXT-FR-FE-69] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_EXT-FR-FE-69", Flag: "warning", Message: "[BR-FR-09/EXT-FR-FE-69] : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingCustomerParty/cac:Party/cac:ServiceProviderParty/cac:Party | cn:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:ServiceProviderParty/cac:Party
func m30(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p197, ok := d.Parent(node)
		return ok && ((ix.Code(p197) == 37) && func() bool {
			p198, ok := d.Parent(p197)
			return ok && ((ix.Code(p198) == 5) && func() bool {
				p199, ok := d.Parent(p198)
				return ok && ((ix.Code(p199) == 31) && func() bool { p200, ok := d.Parent(p199); return ok && (ix.Code(p200) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 5) && func() bool {
		p201, ok := d.Parent(node)
		return ok && ((ix.Code(p201) == 37) && func() bool {
			p202, ok := d.Parent(p201)
			return ok && ((ix.Code(p202) == 5) && func() bool {
				p203, ok := d.Parent(p202)
				return ok && ((ix.Code(p203) == 31) && func() bool { p204, ok := d.Parent(p203); return ok && (ix.Code(p204) == 2) }())
			}())
		}())
	}())
}

func r30(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := cac:PartyIdentification/cbc:ID[@schemeID='0009']
	v_siret := rt.FlatMap(ix.Children(c0, 30), func(n205 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n205, 3), func(p206 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p206, "", "schemeID"), "0009", rt.Eq) })
	})
	_ = v_siret
	// $siren := if (string(cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'])) then cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'] else substring($siret[1], 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 6), func(n207 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n207, 7), func(p208 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p208, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 6), func(n209 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n209, 7), func(p210 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p210, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(rt.Nth(v_siret, 0)), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_EXT-FR-FE-92] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_EXT-FR-FE-92", Flag: "warning", Message: "[BR-FR-09/EXT-FR-FE-92] : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingSupplierParty/cac:Party/cac:ServiceProviderParty/cac:Party | cn:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:ServiceProviderParty/cac:Party
func m31(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p211, ok := d.Parent(node)
		return ok && ((ix.Code(p211) == 37) && func() bool {
			p212, ok := d.Parent(p211)
			return ok && ((ix.Code(p212) == 5) && func() bool {
				p213, ok := d.Parent(p212)
				return ok && ((ix.Code(p213) == 4) && func() bool { p214, ok := d.Parent(p213); return ok && (ix.Code(p214) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 5) && func() bool {
		p215, ok := d.Parent(node)
		return ok && ((ix.Code(p215) == 37) && func() bool {
			p216, ok := d.Parent(p215)
			return ok && ((ix.Code(p216) == 5) && func() bool {
				p217, ok := d.Parent(p216)
				return ok && ((ix.Code(p217) == 4) && func() bool { p218, ok := d.Parent(p217); return ok && (ix.Code(p218) == 2) }())
			}())
		}())
	}())
}

func r31(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := cac:PartyIdentification/cbc:ID[@schemeID='0009']
	v_siret := rt.FlatMap(ix.Children(c0, 30), func(n219 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n219, 3), func(p220 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p220, "", "schemeID"), "0009", rt.Eq) })
	})
	_ = v_siret
	// $siren := if (string(cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'])) then cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'] else substring($siret[1], 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 6), func(n221 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n221, 7), func(p222 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p222, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 6), func(n223 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n223, 7), func(p224 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p224, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(rt.Nth(v_siret, 0)), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_EXT-FR-FE-115] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_EXT-FR-FE-115", Flag: "warning", Message: "[BR-FR-09/EXT-FR-FE-115] : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:Delivery | cn:CreditNote/cac:Delivery
func m32(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && func() bool { p225, ok := d.Parent(node); return ok && (ix.Code(p225) == 1) }()) || ((ix.Code(node) == 23) && func() bool { p226, ok := d.Parent(node); return ok && (ix.Code(p226) == 2) }())
}

func r32(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := cac:DeliveryLocation/cbc:ID[@schemeID='0009']
	v_siret := rt.FlatMap(ix.Children(c0, 38), func(n227 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n227, 3), func(p228 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p228, "", "schemeID"), "0009", rt.Eq) })
	})
	_ = v_siret
	// $siren := if (string(cac:DeliveryParty/cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'])) then cac:DeliveryParty/cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'] else substring($siret[1], 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 39), func(n229 rt.Node) iter.Seq[rt.Node] { return ix.Children(n229, 6) }), func(n230 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n230, 7), func(p231 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p231, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(c0, 39), func(n232 rt.Node) iter.Seq[rt.Node] { return ix.Children(n232, 6) }), func(n233 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n233, 7), func(p234 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p234, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(rt.Nth(v_siret, 0)), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_BT-71] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_BT-71", Flag: "warning", Message: "[BR-FR-09/BT-71] : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:Delivery/cac:DeliveryLocation | cn:CreditNote/cac:CreditNoteLine/cac:Delivery/cac:DeliveryLocation
func m33(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 38) && func() bool {
		p235, ok := d.Parent(node)
		return ok && ((ix.Code(p235) == 23) && func() bool {
			p236, ok := d.Parent(p235)
			return ok && ((ix.Code(p236) == 8) && func() bool { p237, ok := d.Parent(p236); return ok && (ix.Code(p237) == 1) }())
		}())
	}()) || ((ix.Code(node) == 38) && func() bool {
		p238, ok := d.Parent(node)
		return ok && ((ix.Code(p238) == 23) && func() bool {
			p239, ok := d.Parent(p238)
			return ok && ((ix.Code(p239) == 9) && func() bool { p240, ok := d.Parent(p239); return ok && (ix.Code(p240) == 2) }())
		}())
	}())
}

func r33(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := cac:DeliveryLocation/cbc:ID[@schemeID='0009']
	v_siret := rt.FlatMap(ix.Children(c0, 38), func(n241 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n241, 3), func(p242 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p242, "", "schemeID"), "0009", rt.Eq) })
	})
	_ = v_siret
	// $siren := if (string(cac:DeliveryParty/cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'])) then cac:DeliveryParty/cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002'] else substring($siret[1], 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 39), func(n243 rt.Node) iter.Seq[rt.Node] { return ix.Children(n243, 6) }), func(n244 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n244, 7), func(p245 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p245, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(c0, 39), func(n246 rt.Node) iter.Seq[rt.Node] { return ix.Children(n246, 6) }), func(n247 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n247, 7), func(p248 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p248, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(rt.Nth(v_siret, 0)), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_EXT-FR-FE-146] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_EXT-FR-FE-146", Flag: "warning", Message: "[BR-FR-09/EXT-FR-FE-146] : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity
func m34(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool {
		p249, ok := d.Parent(node)
		return ok && ((ix.Code(p249) == 5) && func() bool { p250, ok := d.Parent(p249); return ok && (ix.Code(p250) == 4) }())
	}())
}

func r34(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siren := cbc:CompanyID[@schemeID='0002']
	v_siren := rt.Filter(ix.Children(c0, 7), func(p251 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p251, "", "schemeID"), "0002", rt.Eq) })
	_ = v_siren
	// [BR-FR-10_BT-30] $siren and matches(normalize-space($siren), '^\d{9}$')
	if !(rt.Exists(v_siren) && re16.MatchString(rt.NormalizeSpace(d.FirstString(v_siren)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-10_BT-30", Flag: "warning", Message: "[BR-FR-10/BT-30] : Le SIREN du vendeur (CompanyID[@schemeID='0002']) est obligatoire et doit être composé exactement de 9 chiffres. Valeur actuelle : \"{$siren}\". Veuillez renseigner un identifiant SIREN valide.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m35(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r35(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $allNotes := string-join(./cbc:Note, '#')
	v_allNotes := rt.StringJoin(d.Strings(ix.Children(c0, 29)), "#")
	_ = v_allNotes
	// $afterBar := substring-after($allNotes, '#BAR#')
	v_afterBar := rt.SubstringAfter(v_allNotes, "#BAR#")
	_ = v_afterBar
	// $barTreatment := if (contains($afterBar, '#')) then substring-before($afterBar, '#') else $afterBar
	v_barTreatment := func() string {
		if strings.Contains(v_afterBar, "#") {
			return rt.SubstringBefore(v_afterBar, "#")
		}
		return v_afterBar
	}()
	_ = v_barTreatment
	// $siren := cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002']
	v_siren := rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 31), func(n252 rt.Node) iter.Seq[rt.Node] { return ix.Children(n252, 5) }), func(n253 rt.Node) iter.Seq[rt.Node] { return ix.Children(n253, 6) }), func(n254 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n254, 7), func(p255 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p255, "", "schemeID"), "0002", rt.Eq) })
	})
	_ = v_siren
	// [BR-FR-11_BT-47] not($barTreatment='B2B') or ($siren and matches(normalize-space($siren), '^\d{9}$'))
	if !(!rt.CmpStr(v_barTreatment, "B2B", rt.Eq) || (rt.Exists(v_siren) && re16.MatchString(rt.NormalizeSpace(d.FirstString(v_siren))))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-11_BT-47", Flag: "warning", Message: "[BR-FR-11/BT-47] : Si une note contient le code sujet BAR avec la valeur 'B2B', alors le SIREN de l’acheteur (cbc:ID[@schemeID='0002']) est obligatoire et doit être composé exactement de 9 chiffres. Valeur actuelle : \"{$siren}\". Veuillez renseigner un identifiant SIREN valide.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m36(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r36(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $endpointID := cac:AccountingCustomerParty/cac:Party/cbc:EndpointID
	v_endpointID := rt.FlatMap(rt.FlatMap(ix.Children(c0, 31), func(n256 rt.Node) iter.Seq[rt.Node] { return ix.Children(n256, 5) }), func(n257 rt.Node) iter.Seq[rt.Node] { return ix.Children(n257, 40) })
	_ = v_endpointID
	// [BR-FR-12_BT-49] normalize-space($endpointID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(v_endpointID)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-12_BT-49", Flag: "warning", Message: "[BR-FR-12/BT-49] : Le BT-49 (cbc:EndpointID) est obligatoire. Valeur actuelle : BT-49=\"{$endpointID}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m37(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r37(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $endpointID := cac:AccountingSupplierParty/cac:Party/cbc:EndpointID
	v_endpointID := rt.FlatMap(rt.FlatMap(ix.Children(c0, 4), func(n258 rt.Node) iter.Seq[rt.Node] { return ix.Children(n258, 5) }), func(n259 rt.Node) iter.Seq[rt.Node] { return ix.Children(n259, 40) })
	_ = v_endpointID
	// [BR-FR-13_BT-34] normalize-space($endpointID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(v_endpointID)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-13_BT-34", Flag: "warning", Message: "[BR-FR-13/BT-34] : Le BT-34 (cbc:EndpointID du vendeur) est obligatoire. Valeur actuelle : BT-34=\"{$endpointID}\".", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge/cac:TaxCategory
func m38(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && func() bool { p260, ok := d.Parent(node); return ok && (ix.Code(p260) == 42) }())
}

func r38(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $categoryCode := cbc:ID
	v_categoryCode := ix.Children(c0, 3)
	_ = v_categoryCode
	// [BR-FR-15_BT-95_BT-102-1] not($categoryCode) or custom:is-valid-vat-category-code($categoryCode)
	if !(!rt.Exists(v_categoryCode) || fn_custom_is_valid_vat_category_code(d, ix, g, d.FirstString(v_categoryCode))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-15_BT-95_BT-102-1", Flag: "warning", Message: "[BR-FR-15/BT-95/BT-102] : Code de catégorie de TVA invalide. Valeur actuelle : \"{$categoryCode}\". Veuillez utiliser un code valide : S, E, AE, K, G, O, Z.", Location: d.Location(c0)})
	}
	// [BR-FR-15_BT-95_BT-102-2] not($categoryCode = ('L', 'M'))
	if !(!rt.AnyStr2(d.Strings(v_categoryCode), rt.Of("L", "M"), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-15_BT-95_BT-102-2", Flag: "warning", Message: "[BR-FR-15/BT-95/BT-102] : Les codes 'L' et 'M' ne sont pas pertinents en France. Valeur actuelle : \"{$categoryCode}\".", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory
func m39(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && func() bool {
		p261, ok := d.Parent(node)
		return ok && ((ix.Code(p261) == 43) && func() bool { p262, ok := d.Parent(p261); return ok && (ix.Code(p262) == 44) }())
	}())
}

func r39(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $categoryCode := cbc:ID
	v_categoryCode := ix.Children(c0, 3)
	_ = v_categoryCode
	// [BR-FR-15_BT-118-1] not($categoryCode) or custom:is-valid-vat-category-code($categoryCode)
	if !(!rt.Exists(v_categoryCode) || fn_custom_is_valid_vat_category_code(d, ix, g, d.FirstString(v_categoryCode))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-15_BT-118-1", Flag: "warning", Message: "[BR-FR-15/BT-118] : Code de catégorie de TVA invalide. Valeur actuelle : \"{$categoryCode}\". Veuillez utiliser un code valide : S, E, AE, K, G, O, Z.", Location: d.Location(c0)})
	}
	// [BR-FR-15_BT-118-2] not($categoryCode = ('L', 'M'))
	if !(!rt.AnyStr2(d.Strings(v_categoryCode), rt.Of("L", "M"), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-15_BT-118-2", Flag: "warning", Message: "[BR-FR-15/BT-118] : Les codes 'L' et 'M' ne sont pas pertinents en France. Valeur actuelle : \"{$categoryCode}\".", Location: d.Location(c0)})
	}
}

// contexte : cac:Item/cac:ClassifiedTaxCategory
func m40(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 45) && func() bool { p263, ok := d.Parent(node); return ok && (ix.Code(p263) == 10) }())
}

func r40(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $categoryCode := cbc:ID
	v_categoryCode := ix.Children(c0, 3)
	_ = v_categoryCode
	// [BR-FR-15_BT-151-1] not($categoryCode) or custom:is-valid-vat-category-code($categoryCode)
	if !(!rt.Exists(v_categoryCode) || fn_custom_is_valid_vat_category_code(d, ix, g, d.FirstString(v_categoryCode))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-15_BT-151-1", Flag: "warning", Message: "[BR-FR-15/BT-151] : Code de catégorie de TVA invalide. Valeur actuelle : \"{$categoryCode}\". Veuillez utiliser un code valide : S, E, AE, K, G, O, Z.", Location: d.Location(c0)})
	}
	// [BR-FR-08_BT-151-2] not($categoryCode = ('L', 'M'))
	if !(!rt.AnyStr2(d.Strings(v_categoryCode), rt.Of("L", "M"), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-08_BT-151-2", Flag: "warning", Message: "[BR-FR-15/BT-151] : Les codes 'L' et 'M' ne sont pas pertinents en France. Valeur actuelle : \"{$categoryCode}\".", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge/cac:TaxCategory
func m41(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && func() bool { p264, ok := d.Parent(node); return ok && (ix.Code(p264) == 42) }())
}

func r41(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $vatRate := cbc:Percent
	v_vatRate := ix.Children(c0, 46)
	_ = v_vatRate
	// [BR-FR-16_BT-96] not($vatRate) or custom:is-valid-vat-rate($vatRate)
	if !(!rt.Exists(v_vatRate) || fn_custom_is_valid_vat_rate(d, ix, g, d.FirstString(v_vatRate))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-16_BT-96", Flag: "warning", Message: "[BR-FR-16/BT-96] : Le taux de TVA (cbc:Percent) doit être exprimé en pourcentage sans symbole « % » et faire partie des valeurs autorisées. Taux fourni : \"{$vatRate}\".", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge/cac:TaxCategory
func m42(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && func() bool { p265, ok := d.Parent(node); return ok && (ix.Code(p265) == 42) }())
}

func r42(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $vatRate := cbc:Percent
	v_vatRate := ix.Children(c0, 46)
	_ = v_vatRate
	// [BR-FR-16_BT-103] not($vatRate) or custom:is-valid-vat-rate($vatRate)
	if !(!rt.Exists(v_vatRate) || fn_custom_is_valid_vat_rate(d, ix, g, d.FirstString(v_vatRate))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-16_BT-103", Flag: "warning", Message: "[BR-FR-16/BT-103] : Le taux de TVA (cbc:Percent) doit être exprimé en pourcentage sans symbole « % » et faire partie des valeurs autorisées. Taux fourni : \"{$vatRate}\".", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory
func m43(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && func() bool {
		p266, ok := d.Parent(node)
		return ok && ((ix.Code(p266) == 43) && func() bool { p267, ok := d.Parent(p266); return ok && (ix.Code(p267) == 44) }())
	}())
}

func r43(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $vatRate := cbc:Percent
	v_vatRate := ix.Children(c0, 46)
	_ = v_vatRate
	// [BR-FR-16_BT-119] not($vatRate) or custom:is-valid-vat-rate($vatRate)
	if !(!rt.Exists(v_vatRate) || fn_custom_is_valid_vat_rate(d, ix, g, d.FirstString(v_vatRate))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-16_BT-119", Flag: "warning", Message: "[BR-FR-16/BT-119] : Le taux de TVA (cbc:Percent) doit être exprimé en pourcentage sans symbole « % » et faire partie des valeurs autorisées. Taux fourni : \"{$vatRate}\".", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory
func m44(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 45) && func() bool {
		p268, ok := d.Parent(node)
		return ok && ((ix.Code(p268) == 10) && func() bool { p269, ok := d.Parent(p268); return ok && (ix.Code(p269) == 8) }())
	}())
}

func r44(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $vatRate := cbc:Percent
	v_vatRate := ix.Children(c0, 46)
	_ = v_vatRate
	// [BR-FR-16_BT-152] not($vatRate) or custom:is-valid-vat-rate($vatRate)
	if !(!rt.Exists(v_vatRate) || fn_custom_is_valid_vat_rate(d, ix, g, d.FirstString(v_vatRate))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-16_BT-152", Flag: "warning", Message: "[BR-FR-16/BT-152] : Le taux de TVA (cbc:Percent) doit être exprimé en pourcentage sans symbole « % » et faire partie des valeurs autorisées. Taux fourni : \"{$vatRate}\".", Location: d.Location(c0)})
	}
}

// contexte : cac:AdditionalDocumentReference
func m45(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 47)
}

func r45(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $docTypeDESC := cbc:DocumentDescription
	v_docTypeDESC := ix.Children(c0, 48)
	_ = v_docTypeDESC
	// [BR-FR-17_BT-123] not($docTypeDESC) or custom:is-valid-attachment-code($docTypeDESC)
	if !(!rt.Exists(v_docTypeDESC) || fn_custom_is_valid_attachment_code(d, ix, g, d.FirstString(v_docTypeDESC))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-17_BT-123", Flag: "warning", Message: "[BR-FR-17/BT-123] : Le code de qualification de la pièce jointe \"{$docTypeDESC}\" est invalide. Il doit appartenir à la liste des codes autorisés. Veuillez corriger la valeur de BT-123.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m46(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r46(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $lisibleCount := count(cac:AdditionalDocumentReference[cbc:DocumentDescription = 'LISIBLE'])
	v_lisibleCount := rt.Count(rt.Filter(ix.Children(c0, 47), func(p270 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p270, 48)), "LISIBLE", rt.Eq) }))
	_ = v_lisibleCount
	// [BR-FR-18_BT-123] $lisibleCount le 1
	if !(rt.CmpNum(v_lisibleCount, rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-18_BT-123", Flag: "warning", Message: "[BR-FR-18/BT-123] : Il ne peut y avoir {'qu’un seul'} document additionnel (cac:AdditionalDocumentReference) dont la description (cbc:DocumentDescription) est \"LISIBLE\". Nombre de documents trouvés : {$lisibleCount}. Veuillez supprimer les doublons ou corriger les descriptions.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m47(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r47(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $allNotes := string-join(./cbc:Note, '#')
	v_allNotes := rt.StringJoin(d.Strings(ix.Children(c0, 29)), "#")
	_ = v_allNotes
	// $afterBar := substring-after($allNotes, '#BAR#')
	v_afterBar := rt.SubstringAfter(v_allNotes, "#BAR#")
	_ = v_afterBar
	// $barTreatment := if (contains($afterBar, '#')) then substring-before($afterBar, '#') else $afterBar
	v_barTreatment := func() string {
		if strings.Contains(v_afterBar, "#") {
			return rt.SubstringBefore(v_afterBar, "#")
		}
		return v_afterBar
	}()
	_ = v_barTreatment
	// $invalidNotes := $barTreatment != '' and $barTreatment != 'B2B' and $barTreatment != 'B2BINT' and $barTreatment != 'B2C' and $barTreatment != 'B2CINT' and $barTreatment != 'OUTOFSCOPE' and $barTreatment != 'ARCHIVEONLY'
	v_invalidNotes := ((((((rt.CmpStr(v_barTreatment, "", rt.Ne) && rt.CmpStr(v_barTreatment, "B2B", rt.Ne)) && rt.CmpStr(v_barTreatment, "B2BINT", rt.Ne)) && rt.CmpStr(v_barTreatment, "B2C", rt.Ne)) && rt.CmpStr(v_barTreatment, "B2CINT", rt.Ne)) && rt.CmpStr(v_barTreatment, "OUTOFSCOPE", rt.Ne)) && rt.CmpStr(v_barTreatment, "ARCHIVEONLY", rt.Ne))
	_ = v_invalidNotes
	// [BR-FR-20_BT-21] not($invalidNotes)
	if !(!v_invalidNotes) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-20_BT-21", Flag: "warning", Message: "[BR-FR-20/BT-21] : Lorsqu’une note a pour code sujet « BAR » (cbc:SubjectCode), la valeur associée (cbc:Note) doit être l’une des suivantes : B2B, B2BINT, B2C, OUTOFSCOPE, ARCHIVEONLY. Valeur fournie : \"{$barTreatment}\". Veuillez corriger la valeur ou retirer le code sujet « BAR ».", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m48(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r48(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $allNotes := string-join(./cbc:Note, '#')
	v_allNotes := rt.StringJoin(d.Strings(ix.Children(c0, 29)), "#")
	_ = v_allNotes
	// $afterBar := substring-after($allNotes, '#BAR#')
	v_afterBar := rt.SubstringAfter(v_allNotes, "#BAR#")
	_ = v_afterBar
	// $treatment := if (contains($afterBar, '#')) then substring-before($afterBar, '#') else $afterBar
	v_treatment := func() string {
		if strings.Contains(v_afterBar, "#") {
			return rt.SubstringBefore(v_afterBar, "#")
		}
		return v_afterBar
	}()
	_ = v_treatment
	// $typeCode := cbc:InvoiceTypeCode | cbc:CreditNoteTypeCode
	v_typeCode := rt.Chain(ix.Children(c0, 27), ix.Children(c0, 28))
	_ = v_typeCode
	// $siren := cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002']
	v_siren := rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 31), func(n271 rt.Node) iter.Seq[rt.Node] { return ix.Children(n271, 5) }), func(n272 rt.Node) iter.Seq[rt.Node] { return ix.Children(n272, 6) }), func(n273 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n273, 7), func(p274 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p274, "", "schemeID"), "0002", rt.Eq) })
	})
	_ = v_siren
	// $endpointID := cac:AccountingCustomerParty/cac:Party/cbc:EndpointID
	v_endpointID := rt.FlatMap(rt.FlatMap(ix.Children(c0, 31), func(n275 rt.Node) iter.Seq[rt.Node] { return ix.Children(n275, 5) }), func(n276 rt.Node) iter.Seq[rt.Node] { return ix.Children(n276, 40) })
	_ = v_endpointID
	// $schemeID := cac:AccountingCustomerParty/cac:Party/cbc:EndpointID/@schemeID
	v_schemeID := rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 31), func(n277 rt.Node) iter.Seq[rt.Node] { return ix.Children(n277, 5) }), func(n278 rt.Node) iter.Seq[rt.Node] { return ix.Children(n278, 40) }), func(n279 rt.Node) iter.Seq[string] { return d.AttrSeq(n279, "", "schemeID") })
	_ = v_schemeID
	// [BR-FR-21_BT-49] not($treatment='B2B') or $typeCode = ('389', '501', '500', '471', '473', '261', '502') or (starts-with($endpointID, $siren) and $schemeID = '0225')
	if !((!rt.CmpStr(v_treatment, "B2B", rt.Eq) || rt.AnyStr2(d.Strings(v_typeCode), rt.Of("389", "501", "500", "471", "473", "261", "502"), rt.Eq)) || (strings.HasPrefix(d.FirstString(v_endpointID), d.FirstString(v_siren)) && rt.AnyStr(v_schemeID, "0225", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-21_BT-49", Flag: "warning", Message: "[BR-FR-21/BT-49] : Si le traitement est BAR/B2B et que le type de document (cbc:InvoiceTypeCode) n’est pas en autofacture (389, 501, 500, 471, 473, 261, 502), alors le BT-49 (cbc:EndpointID) doit commencer par le SIREN (cbc:ID[@schemeID='0002']) et le schemeID doit être égal à \"0225\". Valeurs actuelles : BAR = \"{$treatment}\", EndpointID=\"{$endpointID}\", schemeID=\"{$schemeID}\", SIREN=\"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m49(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r49(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $allNotes := string-join(./cbc:Note, '#')
	v_allNotes := rt.StringJoin(d.Strings(ix.Children(c0, 29)), "#")
	_ = v_allNotes
	// $afterBar := substring-after($allNotes, '#BAR#')
	v_afterBar := rt.SubstringAfter(v_allNotes, "#BAR#")
	_ = v_afterBar
	// $treatment := if (contains($afterBar, '#')) then substring-before($afterBar, '#') else $afterBar
	v_treatment := func() string {
		if strings.Contains(v_afterBar, "#") {
			return rt.SubstringBefore(v_afterBar, "#")
		}
		return v_afterBar
	}()
	_ = v_treatment
	// $typeCode := cbc:InvoiceTypeCode | cbc:CreditNoteTypeCode
	v_typeCode := rt.Chain(ix.Children(c0, 27), ix.Children(c0, 28))
	_ = v_typeCode
	// $siren := cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID[@schemeID='0002']
	v_siren := rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 4), func(n280 rt.Node) iter.Seq[rt.Node] { return ix.Children(n280, 5) }), func(n281 rt.Node) iter.Seq[rt.Node] { return ix.Children(n281, 6) }), func(n282 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n282, 7), func(p283 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p283, "", "schemeID"), "0002", rt.Eq) })
	})
	_ = v_siren
	// $endpointID := cac:AccountingSupplierParty/cac:Party/cbc:EndpointID
	v_endpointID := rt.FlatMap(rt.FlatMap(ix.Children(c0, 4), func(n284 rt.Node) iter.Seq[rt.Node] { return ix.Children(n284, 5) }), func(n285 rt.Node) iter.Seq[rt.Node] { return ix.Children(n285, 40) })
	_ = v_endpointID
	// $schemeID := cac:AccountingSupplierParty/cac:Party/cbc:EndpointID/@schemeID
	v_schemeID := rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 4), func(n286 rt.Node) iter.Seq[rt.Node] { return ix.Children(n286, 5) }), func(n287 rt.Node) iter.Seq[rt.Node] { return ix.Children(n287, 40) }), func(n288 rt.Node) iter.Seq[string] { return d.AttrSeq(n288, "", "schemeID") })
	_ = v_schemeID
	// [BR-FR-22_BT-34] not($treatment='B2B') or not($typeCode = ('389', '501', '500', '471', '473', '261', '502')) or          (starts-with($endpointID, $siren) and $schemeID = '0225')
	if !((!rt.CmpStr(v_treatment, "B2B", rt.Eq) || !rt.AnyStr2(d.Strings(v_typeCode), rt.Of("389", "501", "500", "471", "473", "261", "502"), rt.Eq)) || (strings.HasPrefix(d.FirstString(v_endpointID), d.FirstString(v_siren)) && rt.AnyStr(v_schemeID, "0225", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-22_BT-34", Flag: "warning", Message: "[BR-FR-22/BT-34] : Si le traitement est BAR/B2B et que le type de document (cbc:InvoiceTypeCode) est en autofacture (389, 501, 500, 471, 473, 261, 502), alors le BT-34 (cbc:EndpointID du vendeur) doit commencer par le SIREN (cbc:ID[@schemeID='0002']) et le schemeID doit être égal à \"0225\". Valeurs actuelles : EndpointID=\"{$endpointID}\", schemeID=\"{$schemeID}\", SIREN=\"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingSupplierParty/cac:Party/cbc:EndpointID[@schemeID='0225'] | cn:CreditNote/cac:AccountingSupplierParty/cac:Party/cbc:EndpointID[@schemeID='0225']
func m50(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p289, ok := d.Parent(node)
		return ok && ((ix.Code(p289) == 5) && func() bool {
			p290, ok := d.Parent(p289)
			return ok && ((ix.Code(p290) == 4) && func() bool { p291, ok := d.Parent(p290); return ok && (ix.Code(p291) == 1) }())
		}())
	}()) || ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p292, ok := d.Parent(node)
		return ok && ((ix.Code(p292) == 5) && func() bool {
			p293, ok := d.Parent(p292)
			return ok && ((ix.Code(p293) == 4) && func() bool { p294, ok := d.Parent(p293); return ok && (ix.Code(p294) == 2) }())
		}())
	}())
}

func r50(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_BT-34] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_BT-34", Flag: "warning", Message: "[BR-FR-23/BT-34] : L'adresse électronique (cbc:EndpointID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingCustomerParty/cac:Party/cbc:EndpointID[@schemeID='0225'] | cn:CreditNote/cac:AccountingCustomerParty/cac:Party/cbc:EndpointID[@schemeID='0225']
func m51(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p295, ok := d.Parent(node)
		return ok && ((ix.Code(p295) == 5) && func() bool {
			p296, ok := d.Parent(p295)
			return ok && ((ix.Code(p296) == 31) && func() bool { p297, ok := d.Parent(p296); return ok && (ix.Code(p297) == 1) }())
		}())
	}()) || ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p298, ok := d.Parent(node)
		return ok && ((ix.Code(p298) == 5) && func() bool {
			p299, ok := d.Parent(p298)
			return ok && ((ix.Code(p299) == 31) && func() bool { p300, ok := d.Parent(p299); return ok && (ix.Code(p300) == 2) }())
		}())
	}())
}

func r51(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_BT-49] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_BT-49", Flag: "warning", Message: "[BR-FR-23/BT-49] : L'adresse électronique (cbc:EndpointID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingCustomerParty/cac:Party/cac:AgentParty/cbc:EndpointID[@schemeID='0225'] | cn:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:AgentParty/cbc:EndpointID[@schemeID='0225']
func m52(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p301, ok := d.Parent(node)
		return ok && ((ix.Code(p301) == 33) && func() bool {
			p302, ok := d.Parent(p301)
			return ok && ((ix.Code(p302) == 5) && func() bool {
				p303, ok := d.Parent(p302)
				return ok && ((ix.Code(p303) == 31) && func() bool { p304, ok := d.Parent(p303); return ok && (ix.Code(p304) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p305, ok := d.Parent(node)
		return ok && ((ix.Code(p305) == 33) && func() bool {
			p306, ok := d.Parent(p305)
			return ok && ((ix.Code(p306) == 5) && func() bool {
				p307, ok := d.Parent(p306)
				return ok && ((ix.Code(p307) == 31) && func() bool { p308, ok := d.Parent(p307); return ok && (ix.Code(p308) == 2) }())
			}())
		}())
	}())
}

func r52(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_EXT-FR-FE-12] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_EXT-FR-FE-12", Flag: "warning", Message: "[BR-FR-23/EXT-FR-FE-12] : L'adresse électronique (cbc:EndpointID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:PayeeParty/cbc:EndpointID[@schemeID='0225'] | cn:CreditNote/cac:PayeeParty/cbc:EndpointID[@schemeID='0225']
func m53(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p309, ok := d.Parent(node)
		return ok && ((ix.Code(p309) == 32) && func() bool { p310, ok := d.Parent(p309); return ok && (ix.Code(p310) == 1) }())
	}()) || ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p311, ok := d.Parent(node)
		return ok && ((ix.Code(p311) == 32) && func() bool { p312, ok := d.Parent(p311); return ok && (ix.Code(p312) == 2) }())
	}())
}

func r53(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_EXT-FR-FE-29] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_EXT-FR-FE-29", Flag: "warning", Message: "[BR-FR-23/EXT-FR-FE-29] : L'adresse électronique (cbc:EndpointID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:PaymentMeans/cac:PaymentMandate/cac:PayerParty/cbc:EndpointID[@schemeID='0225'] | cn:CreditNote/cac:PaymentMeans/cac:PaymentMandate/cac:PayerParty/cbc:EndpointID[@schemeID='0225']
func m54(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p313, ok := d.Parent(node)
		return ok && ((ix.Code(p313) == 34) && func() bool {
			p314, ok := d.Parent(p313)
			return ok && ((ix.Code(p314) == 35) && func() bool {
				p315, ok := d.Parent(p314)
				return ok && ((ix.Code(p315) == 36) && func() bool { p316, ok := d.Parent(p315); return ok && (ix.Code(p316) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p317, ok := d.Parent(node)
		return ok && ((ix.Code(p317) == 34) && func() bool {
			p318, ok := d.Parent(p317)
			return ok && ((ix.Code(p318) == 35) && func() bool {
				p319, ok := d.Parent(p318)
				return ok && ((ix.Code(p319) == 36) && func() bool { p320, ok := d.Parent(p319); return ok && (ix.Code(p320) == 2) }())
			}())
		}())
	}())
}

func r54(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_EXT-FR-FE-52] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_EXT-FR-FE-52", Flag: "warning", Message: "[BR-FR-23/EXT-FR-FE-52] : L'adresse électronique (cbc:EndpointID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingSupplierParty/cac:Party/cac:AgentParty/cbc:EndpointID[@schemeID='0225'] | cn:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:AgentParty/cbc:EndpointID[@schemeID='0225']
func m55(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p321, ok := d.Parent(node)
		return ok && ((ix.Code(p321) == 33) && func() bool {
			p322, ok := d.Parent(p321)
			return ok && ((ix.Code(p322) == 5) && func() bool {
				p323, ok := d.Parent(p322)
				return ok && ((ix.Code(p323) == 4) && func() bool { p324, ok := d.Parent(p323); return ok && (ix.Code(p324) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p325, ok := d.Parent(node)
		return ok && ((ix.Code(p325) == 33) && func() bool {
			p326, ok := d.Parent(p325)
			return ok && ((ix.Code(p326) == 5) && func() bool {
				p327, ok := d.Parent(p326)
				return ok && ((ix.Code(p327) == 4) && func() bool { p328, ok := d.Parent(p327); return ok && (ix.Code(p328) == 2) }())
			}())
		}())
	}())
}

func r55(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_EXT-FR-FE-75] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_EXT-FR-FE-75", Flag: "warning", Message: "[BR-FR-23/EXT-FR-FE-75] : L'adresse électronique (cbc:EndpointID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingCustomerParty/cac:Party/cac:ServiceProviderParty/cac:Party/cbc:EndpointID[@schemeID='0225'] | cn:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:ServiceProviderParty/cac:Party/cbc:EndpointID[@schemeID='0225']
func m56(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p329, ok := d.Parent(node)
		return ok && ((ix.Code(p329) == 5) && func() bool {
			p330, ok := d.Parent(p329)
			return ok && ((ix.Code(p330) == 37) && func() bool {
				p331, ok := d.Parent(p330)
				return ok && ((ix.Code(p331) == 5) && func() bool {
					p332, ok := d.Parent(p331)
					return ok && ((ix.Code(p332) == 31) && func() bool { p333, ok := d.Parent(p332); return ok && (ix.Code(p333) == 1) }())
				}())
			}())
		}())
	}()) || ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p334, ok := d.Parent(node)
		return ok && ((ix.Code(p334) == 5) && func() bool {
			p335, ok := d.Parent(p334)
			return ok && ((ix.Code(p335) == 37) && func() bool {
				p336, ok := d.Parent(p335)
				return ok && ((ix.Code(p336) == 5) && func() bool {
					p337, ok := d.Parent(p336)
					return ok && ((ix.Code(p337) == 31) && func() bool { p338, ok := d.Parent(p337); return ok && (ix.Code(p338) == 2) }())
				}())
			}())
		}())
	}())
}

func r56(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_EXT-FR-FE-98] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_EXT-FR-FE-98", Flag: "warning", Message: "[BR-FR-23/EXT-FR-FE-98] : L'adresse électronique (cbc:EndpointID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingSupplierParty/cac:Party/cac:ServiceProviderParty/cac:Party/cbc:EndpointID[@schemeID='0225'] | cn:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:ServiceProviderParty/cac:Party/cbc:EndpointID[@schemeID='0225']
func m57(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p339, ok := d.Parent(node)
		return ok && ((ix.Code(p339) == 5) && func() bool {
			p340, ok := d.Parent(p339)
			return ok && ((ix.Code(p340) == 37) && func() bool {
				p341, ok := d.Parent(p340)
				return ok && ((ix.Code(p341) == 5) && func() bool {
					p342, ok := d.Parent(p341)
					return ok && ((ix.Code(p342) == 4) && func() bool { p343, ok := d.Parent(p342); return ok && (ix.Code(p343) == 1) }())
				}())
			}())
		}())
	}()) || ((ix.Code(node) == 40) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p344, ok := d.Parent(node)
		return ok && ((ix.Code(p344) == 5) && func() bool {
			p345, ok := d.Parent(p344)
			return ok && ((ix.Code(p345) == 37) && func() bool {
				p346, ok := d.Parent(p345)
				return ok && ((ix.Code(p346) == 5) && func() bool {
					p347, ok := d.Parent(p346)
					return ok && ((ix.Code(p347) == 4) && func() bool { p348, ok := d.Parent(p347); return ok && (ix.Code(p348) == 2) }())
				}())
			}())
		}())
	}())
}

func r57(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_EXT-FR-FE-121] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_EXT-FR-FE-121", Flag: "warning", Message: "[BR-FR-23/EXT-FR-FE-121] : L'adresse électronique (cbc:EndpointID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PartyIdentification/cbc:ID[@schemeID='0224'] | cn:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PartyIdentification/cbc:ID[@schemeID='0224']
func m58(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0224", rt.Eq) && func() bool {
		p349, ok := d.Parent(node)
		return ok && ((ix.Code(p349) == 30) && func() bool {
			p350, ok := d.Parent(p349)
			return ok && ((ix.Code(p350) == 5) && func() bool {
				p351, ok := d.Parent(p350)
				return ok && ((ix.Code(p351) == 4) && func() bool { p352, ok := d.Parent(p351); return ok && (ix.Code(p352) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0224", rt.Eq) && func() bool {
		p353, ok := d.Parent(node)
		return ok && ((ix.Code(p353) == 30) && func() bool {
			p354, ok := d.Parent(p353)
			return ok && ((ix.Code(p354) == 5) && func() bool {
				p355, ok := d.Parent(p354)
				return ok && ((ix.Code(p355) == 4) && func() bool { p356, ok := d.Parent(p355); return ok && (ix.Code(p356) == 2) }())
			}())
		}())
	}())
}

func r58(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-24_BT-29] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-24_BT-29", Flag: "warning", Message: "[BR-FR-24/BT-29] : L'identifiant privé (cbc:ID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PartyIdentification/cbc:ID[@schemeID='0224'] | cn:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PartyIdentification/cbc:ID[@schemeID='0224']
func m59(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0224", rt.Eq) && func() bool {
		p357, ok := d.Parent(node)
		return ok && ((ix.Code(p357) == 30) && func() bool {
			p358, ok := d.Parent(p357)
			return ok && ((ix.Code(p358) == 5) && func() bool {
				p359, ok := d.Parent(p358)
				return ok && ((ix.Code(p359) == 31) && func() bool { p360, ok := d.Parent(p359); return ok && (ix.Code(p360) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0224", rt.Eq) && func() bool {
		p361, ok := d.Parent(node)
		return ok && ((ix.Code(p361) == 30) && func() bool {
			p362, ok := d.Parent(p361)
			return ok && ((ix.Code(p362) == 5) && func() bool {
				p363, ok := d.Parent(p362)
				return ok && ((ix.Code(p363) == 31) && func() bool { p364, ok := d.Parent(p363); return ok && (ix.Code(p364) == 2) }())
			}())
		}())
	}())
}

func r59(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-24_BT-46] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-24_BT-46", Flag: "warning", Message: "[BR-FR-24/BT-46] : L'identifiant privé (cbc:ID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingSupplierParty/cac:Party/cbc:EndpointID | cn:CreditNote/cac:AccountingSupplierParty/cac:Party/cbc:EndpointID
func m60(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && func() bool {
		p365, ok := d.Parent(node)
		return ok && ((ix.Code(p365) == 5) && func() bool {
			p366, ok := d.Parent(p365)
			return ok && ((ix.Code(p366) == 4) && func() bool { p367, ok := d.Parent(p366); return ok && (ix.Code(p367) == 1) }())
		}())
	}()) || ((ix.Code(node) == 40) && func() bool {
		p368, ok := d.Parent(node)
		return ok && ((ix.Code(p368) == 5) && func() bool {
			p369, ok := d.Parent(p368)
			return ok && ((ix.Code(p369) == 4) && func() bool { p370, ok := d.Parent(p369); return ok && (ix.Code(p370) == 2) }())
		}())
	}())
}

func r60(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_BT-34] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_BT-34", Flag: "warning", Message: "[BR-FR-25/BT-34] : L'adresse électronique (cbc:EndpointID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingCustomerParty/cac:Party/cbc:EndpointID | cn:CreditNote/cac:AccountingCustomerParty/cac:Party/cbc:EndpointID
func m61(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && func() bool {
		p371, ok := d.Parent(node)
		return ok && ((ix.Code(p371) == 5) && func() bool {
			p372, ok := d.Parent(p371)
			return ok && ((ix.Code(p372) == 31) && func() bool { p373, ok := d.Parent(p372); return ok && (ix.Code(p373) == 1) }())
		}())
	}()) || ((ix.Code(node) == 40) && func() bool {
		p374, ok := d.Parent(node)
		return ok && ((ix.Code(p374) == 5) && func() bool {
			p375, ok := d.Parent(p374)
			return ok && ((ix.Code(p375) == 31) && func() bool { p376, ok := d.Parent(p375); return ok && (ix.Code(p376) == 2) }())
		}())
	}())
}

func r61(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_BT-49] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_BT-49", Flag: "warning", Message: "[BR-FR-25/BT-49] : L'adresse électronique (cbc:EndpointID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingCustomerParty/cac:Party/cac:AgentParty/cbc:EndpointID | cn:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:AgentParty/cbc:EndpointID
func m62(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && func() bool {
		p377, ok := d.Parent(node)
		return ok && ((ix.Code(p377) == 33) && func() bool {
			p378, ok := d.Parent(p377)
			return ok && ((ix.Code(p378) == 5) && func() bool {
				p379, ok := d.Parent(p378)
				return ok && ((ix.Code(p379) == 31) && func() bool { p380, ok := d.Parent(p379); return ok && (ix.Code(p380) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 40) && func() bool {
		p381, ok := d.Parent(node)
		return ok && ((ix.Code(p381) == 33) && func() bool {
			p382, ok := d.Parent(p381)
			return ok && ((ix.Code(p382) == 5) && func() bool {
				p383, ok := d.Parent(p382)
				return ok && ((ix.Code(p383) == 31) && func() bool { p384, ok := d.Parent(p383); return ok && (ix.Code(p384) == 2) }())
			}())
		}())
	}())
}

func r62(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_EXT-FR-FE-12] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_EXT-FR-FE-12", Flag: "warning", Message: "[BR-FR-25/EXT-FR-FE-12] : L'adresse électronique (cbc:EndpointID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:PayeeParty/cbc:EndpointID | cn:CreditNote/cac:PayeeParty/cbc:EndpointID
func m63(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && func() bool {
		p385, ok := d.Parent(node)
		return ok && ((ix.Code(p385) == 32) && func() bool { p386, ok := d.Parent(p385); return ok && (ix.Code(p386) == 1) }())
	}()) || ((ix.Code(node) == 40) && func() bool {
		p387, ok := d.Parent(node)
		return ok && ((ix.Code(p387) == 32) && func() bool { p388, ok := d.Parent(p387); return ok && (ix.Code(p388) == 2) }())
	}())
}

func r63(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_EXT-FR-FE-29] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_EXT-FR-FE-29", Flag: "warning", Message: "[BR-FR-25/EXT-FR-FE-29] : L'adresse électronique (cbc:EndpointID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:PaymentMeans/cac:PaymentMandate/cac:PayerParty/cbc:EndpointID | cn:CreditNote/cac:PaymentMeans/cac:PaymentMandate/cac:PayerParty/cbc:EndpointID
func m64(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && func() bool {
		p389, ok := d.Parent(node)
		return ok && ((ix.Code(p389) == 34) && func() bool {
			p390, ok := d.Parent(p389)
			return ok && ((ix.Code(p390) == 35) && func() bool {
				p391, ok := d.Parent(p390)
				return ok && ((ix.Code(p391) == 36) && func() bool { p392, ok := d.Parent(p391); return ok && (ix.Code(p392) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 40) && func() bool {
		p393, ok := d.Parent(node)
		return ok && ((ix.Code(p393) == 34) && func() bool {
			p394, ok := d.Parent(p393)
			return ok && ((ix.Code(p394) == 35) && func() bool {
				p395, ok := d.Parent(p394)
				return ok && ((ix.Code(p395) == 36) && func() bool { p396, ok := d.Parent(p395); return ok && (ix.Code(p396) == 2) }())
			}())
		}())
	}())
}

func r64(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_EXT-FR-FE-52] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_EXT-FR-FE-52", Flag: "warning", Message: "[BR-FR-25/EXT-FR-FE-52] : L'adresse électronique (cbc:EndpointID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingSupplierParty/cac:Party/cac:AgentParty/cbc:EndpointID | cn:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:AgentParty/cbc:EndpointID
func m65(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && func() bool {
		p397, ok := d.Parent(node)
		return ok && ((ix.Code(p397) == 33) && func() bool {
			p398, ok := d.Parent(p397)
			return ok && ((ix.Code(p398) == 5) && func() bool {
				p399, ok := d.Parent(p398)
				return ok && ((ix.Code(p399) == 4) && func() bool { p400, ok := d.Parent(p399); return ok && (ix.Code(p400) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 40) && func() bool {
		p401, ok := d.Parent(node)
		return ok && ((ix.Code(p401) == 33) && func() bool {
			p402, ok := d.Parent(p401)
			return ok && ((ix.Code(p402) == 5) && func() bool {
				p403, ok := d.Parent(p402)
				return ok && ((ix.Code(p403) == 4) && func() bool { p404, ok := d.Parent(p403); return ok && (ix.Code(p404) == 2) }())
			}())
		}())
	}())
}

func r65(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_EXT-FR-FE-75] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_EXT-FR-FE-75", Flag: "warning", Message: "[BR-FR-25/EXT-FR-FE-75] : L'adresse électronique (cbc:EndpointID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingCustomerParty/cac:Party/cac:ServiceProviderParty/cac:Party/cbc:EndpointID | cn:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:ServiceProviderParty/cac:Party/cbc:EndpointID
func m66(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && func() bool {
		p405, ok := d.Parent(node)
		return ok && ((ix.Code(p405) == 5) && func() bool {
			p406, ok := d.Parent(p405)
			return ok && ((ix.Code(p406) == 37) && func() bool {
				p407, ok := d.Parent(p406)
				return ok && ((ix.Code(p407) == 5) && func() bool {
					p408, ok := d.Parent(p407)
					return ok && ((ix.Code(p408) == 31) && func() bool { p409, ok := d.Parent(p408); return ok && (ix.Code(p409) == 1) }())
				}())
			}())
		}())
	}()) || ((ix.Code(node) == 40) && func() bool {
		p410, ok := d.Parent(node)
		return ok && ((ix.Code(p410) == 5) && func() bool {
			p411, ok := d.Parent(p410)
			return ok && ((ix.Code(p411) == 37) && func() bool {
				p412, ok := d.Parent(p411)
				return ok && ((ix.Code(p412) == 5) && func() bool {
					p413, ok := d.Parent(p412)
					return ok && ((ix.Code(p413) == 31) && func() bool { p414, ok := d.Parent(p413); return ok && (ix.Code(p414) == 2) }())
				}())
			}())
		}())
	}())
}

func r66(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_EXT-FR-FE-98] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_EXT-FR-FE-98", Flag: "warning", Message: "[BR-FR-25/EXT-FR-FE-98] : L'adresse électronique (cbc:EndpointID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingSupplierParty/cac:Party/cac:ServiceProviderParty/cac:Party/cbc:EndpointID | cn:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:ServiceProviderParty/cac:Party/cbc:EndpointID
func m67(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && func() bool {
		p415, ok := d.Parent(node)
		return ok && ((ix.Code(p415) == 5) && func() bool {
			p416, ok := d.Parent(p415)
			return ok && ((ix.Code(p416) == 37) && func() bool {
				p417, ok := d.Parent(p416)
				return ok && ((ix.Code(p417) == 5) && func() bool {
					p418, ok := d.Parent(p417)
					return ok && ((ix.Code(p418) == 4) && func() bool { p419, ok := d.Parent(p418); return ok && (ix.Code(p419) == 1) }())
				}())
			}())
		}())
	}()) || ((ix.Code(node) == 40) && func() bool {
		p420, ok := d.Parent(node)
		return ok && ((ix.Code(p420) == 5) && func() bool {
			p421, ok := d.Parent(p420)
			return ok && ((ix.Code(p421) == 37) && func() bool {
				p422, ok := d.Parent(p421)
				return ok && ((ix.Code(p422) == 5) && func() bool {
					p423, ok := d.Parent(p422)
					return ok && ((ix.Code(p423) == 4) && func() bool { p424, ok := d.Parent(p423); return ok && (ix.Code(p424) == 2) }())
				}())
			}())
		}())
	}())
}

func r67(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_EXT-FR-FE-121] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_EXT-FR-FE-121", Flag: "warning", Message: "[BR-FR-25/EXT-FR-FE-121] : L'adresse électronique (cbc:EndpointID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PartyIdentification/cbc:ID[@schemeID='0224'] | cn:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PartyIdentification/cbc:ID[@schemeID='0224']
func m68(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0224", rt.Eq) && func() bool {
		p425, ok := d.Parent(node)
		return ok && ((ix.Code(p425) == 30) && func() bool {
			p426, ok := d.Parent(p425)
			return ok && ((ix.Code(p426) == 5) && func() bool {
				p427, ok := d.Parent(p426)
				return ok && ((ix.Code(p427) == 4) && func() bool { p428, ok := d.Parent(p427); return ok && (ix.Code(p428) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0224", rt.Eq) && func() bool {
		p429, ok := d.Parent(node)
		return ok && ((ix.Code(p429) == 30) && func() bool {
			p430, ok := d.Parent(p429)
			return ok && ((ix.Code(p430) == 5) && func() bool {
				p431, ok := d.Parent(p430)
				return ok && ((ix.Code(p431) == 4) && func() bool { p432, ok := d.Parent(p431); return ok && (ix.Code(p432) == 2) }())
			}())
		}())
	}())
}

func r68(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-26_BT-29] string-length(.) le 100
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(100), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-26_BT-29", Flag: "warning", Message: "[BR-FR-26/BT-29] : L'identifiant privé (cbc:ID) dépasse 100 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PartyIdentification/cbc:ID[@schemeID='0224'] | cn:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PartyIdentification/cbc:ID[@schemeID='0224']
func m69(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0224", rt.Eq) && func() bool {
		p433, ok := d.Parent(node)
		return ok && ((ix.Code(p433) == 30) && func() bool {
			p434, ok := d.Parent(p433)
			return ok && ((ix.Code(p434) == 5) && func() bool {
				p435, ok := d.Parent(p434)
				return ok && ((ix.Code(p435) == 31) && func() bool { p436, ok := d.Parent(p435); return ok && (ix.Code(p436) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0224", rt.Eq) && func() bool {
		p437, ok := d.Parent(node)
		return ok && ((ix.Code(p437) == 30) && func() bool {
			p438, ok := d.Parent(p437)
			return ok && ((ix.Code(p438) == 5) && func() bool {
				p439, ok := d.Parent(p438)
				return ok && ((ix.Code(p439) == 31) && func() bool { p440, ok := d.Parent(p439); return ok && (ix.Code(p440) == 2) }())
			}())
		}())
	}())
}

func r69(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-26_BT-46] string-length(.) le 100
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(100), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-26_BT-46", Flag: "warning", Message: "[BR-FR-26/BT-46] : L'identifiant privé (cbc:ID) dépasse 100 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:Item/cac:AdditionalItemProperty | cn:CreditNote/cac:Item/cac:AdditionalItemProperty
func m70(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 49) && func() bool {
		p441, ok := d.Parent(node)
		return ok && ((ix.Code(p441) == 10) && func() bool { p442, ok := d.Parent(p441); return ok && (ix.Code(p442) == 1) }())
	}()) || ((ix.Code(node) == 49) && func() bool {
		p443, ok := d.Parent(node)
		return ok && ((ix.Code(p443) == 10) && func() bool { p444, ok := d.Parent(p443); return ok && (ix.Code(p444) == 2) }())
	}())
}

func r70(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-27_BG-32] cbc:Name or cbc:NameCode
	if !(rt.Exists(ix.Children(c0, 50)) || rt.Exists(ix.Children(c0, 51))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-27_BG-32", Flag: "warning", Message: "[BR-FR-27/BG-32] : Le groupe Attribut d’article (BG-32) doit contenir soit un nom d’attribut d’article (BT-160 : cbc:Name), soit un code d’attribut d’article (EXT-FR-FE-159 : cbc:NameCode). Aucun des deux éléments n’a été trouvé dans le contexte /cac:Item/cac:AdditionalItemProperty. Veuillez ajouter au moins l’un des deux éléments pour respecter la structure attendue.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:Item/cac:AdditionalItemProperty/cbc:Name | cn:CreditNote/cac:Item/cac:AdditionalItemProperty/cbc:Name
func m71(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 50) && func() bool {
		p445, ok := d.Parent(node)
		return ok && ((ix.Code(p445) == 49) && func() bool {
			p446, ok := d.Parent(p445)
			return ok && ((ix.Code(p446) == 10) && func() bool { p447, ok := d.Parent(p446); return ok && (ix.Code(p447) == 1) }())
		}())
	}()) || ((ix.Code(node) == 50) && func() bool {
		p448, ok := d.Parent(node)
		return ok && ((ix.Code(p448) == 49) && func() bool {
			p449, ok := d.Parent(p448)
			return ok && ((ix.Code(p449) == 10) && func() bool { p450, ok := d.Parent(p449); return ok && (ix.Code(p450) == 2) }())
		}())
	}())
}

func r71(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-27_BT-160] normalize-space(.) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-27_BT-160", Flag: "warning", Message: "[BR-FR-27/BT-160] : Le nom d’attribut d’article (cbc:Name) ne doit pas être vide. Valeur actuelle : \"{.}\". Veuillez fournir un nom d’attribut valide ou utiliser un code à la place.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:Item/cac:AdditionalItemProperty/cbc:NameCode | cn:CreditNote/cac:Item/cac:AdditionalItemProperty/cbc:NameCode
func m72(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 51) && func() bool {
		p451, ok := d.Parent(node)
		return ok && ((ix.Code(p451) == 49) && func() bool {
			p452, ok := d.Parent(p451)
			return ok && ((ix.Code(p452) == 10) && func() bool { p453, ok := d.Parent(p452); return ok && (ix.Code(p453) == 1) }())
		}())
	}()) || ((ix.Code(node) == 51) && func() bool {
		p454, ok := d.Parent(node)
		return ok && ((ix.Code(p454) == 49) && func() bool {
			p455, ok := d.Parent(p454)
			return ok && ((ix.Code(p455) == 10) && func() bool { p456, ok := d.Parent(p455); return ok && (ix.Code(p456) == 2) }())
		}())
	}())
}

func r72(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-27_EXT-FR-FE-159] normalize-space(.) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-27_EXT-FR-FE-159", Flag: "warning", Message: "[BR-FR-27/EXT-FR-FE-159] : Le code d’attribut d’article (cbc:NameCode) ne doit pas être vide. Valeur actuelle : \"{.}\". Veuillez fournir un code d’attribut valide ou utiliser un nom à la place.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:Item/cac:AdditionalItemProperty | cn:CreditNote/cac:CreditNoteLine/cac:Item/cac:AdditionalItemProperty
func m73(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 49) && func() bool {
		p457, ok := d.Parent(node)
		return ok && ((ix.Code(p457) == 10) && func() bool {
			p458, ok := d.Parent(p457)
			return ok && ((ix.Code(p458) == 8) && func() bool { p459, ok := d.Parent(p458); return ok && (ix.Code(p459) == 1) }())
		}())
	}()) || ((ix.Code(node) == 49) && func() bool {
		p460, ok := d.Parent(node)
		return ok && ((ix.Code(p460) == 10) && func() bool {
			p461, ok := d.Parent(p460)
			return ok && ((ix.Code(p461) == 9) && func() bool { p462, ok := d.Parent(p461); return ok && (ix.Code(p462) == 2) }())
		}())
	}())
}

func r73(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-28-Value] (exists(cbc:Value) and not(exists(cbc:ValueQuantity))) or (not(exists(cbc:Value)) and (exists(cbc:ValueQuantity[@unitCode!=''])))
	if !((rt.Exists(ix.Children(c0, 52)) && !rt.Exists(ix.Children(c0, 53))) || (!rt.Exists(ix.Children(c0, 52)) && rt.Exists(rt.Filter(ix.Children(c0, 53), func(p463 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p463, "", "unitCode"), "", rt.Ne) })))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-28-Value", Flag: "warning", Message: "[BR-FR-28] : La valeur d’attribut (cbc:Value) ou la valeur (cbc:ValueQuantity avec unité de mesure) doivent être présents, mais pas les deux Valeur actuelle Value : \"{cbc:Value}\", Valeur actuelle Value Quantity : \"{cbc:ValueQuantity}\". unité de mesure : \"{cbc:ValueQuantity/@unitCode}\" Veuillez fournir une valeur d’attribut valide ou utiliser une Valeur avec unité de mesure.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AdditionalDocumentReference | cn:CreditNote/cac:AdditionalDocumentReference
func m74(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && func() bool { p464, ok := d.Parent(node); return ok && (ix.Code(p464) == 1) }()) || ((ix.Code(node) == 47) && func() bool { p465, ok := d.Parent(node); return ok && (ix.Code(p465) == 2) }())
}

func r74(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-29_BT-18] count(cbc:ID[@schemeID='AFL']) <= 1 and count(cbc:ID[@schemeID='AVV']) <= 1
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 3), func(p466 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p466, "", "schemeID"), "AFL", rt.Eq) })), rt.DecInt(1), rt.Le) && rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 3), func(p467 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p467, "", "schemeID"), "AVV", rt.Eq) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-29_BT-18", Flag: "warning", Message: "[BR-FR-29/BT-18] : Parmi les identifiants d’objets facturés (BT-18), les schémas d’identification \"AFL\" et \"AVV\" ne doivent être présents qu’une seule fois chacun. Actuellement : AFL = {count(cbc:ID[@schemeID='AFL'])} occurrence(s), AVV = {count(cbc:ID[@schemeID='AVV'])} occurrence(s). Veuillez supprimer les doublons pour respecter la règle.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AdditionalDocumentReference/cbc:ID[@schemeID='AFL'] | cn:CreditNote/cac:AdditionalDocumentReference/cbc:ID[@schemeID='AFL']
func m75(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "AFL", rt.Eq) && func() bool {
		p468, ok := d.Parent(node)
		return ok && ((ix.Code(p468) == 47) && func() bool { p469, ok := d.Parent(p468); return ok && (ix.Code(p469) == 1) }())
	}()) || ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "AFL", rt.Eq) && func() bool {
		p470, ok := d.Parent(node)
		return ok && ((ix.Code(p470) == 47) && func() bool { p471, ok := d.Parent(p470); return ok && (ix.Code(p471) == 2) }())
	}())
}

func r75(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-29_AFL] normalize-space(.) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-29_AFL", Flag: "warning", Message: "[BR-FR-29/AFL] : L’identifiant associé au schéma \"AFL\" (cbc:ID) ne doit pas être vide. Valeur actuelle : \"{.}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AdditionalDocumentReference/cbc:ID[@schemeID='AVV'] | cn:CreditNote/cac:AdditionalDocumentReference/cbc:ID[@schemeID='AVV']
func m76(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "AVV", rt.Eq) && func() bool {
		p472, ok := d.Parent(node)
		return ok && ((ix.Code(p472) == 47) && func() bool { p473, ok := d.Parent(p472); return ok && (ix.Code(p473) == 1) }())
	}()) || ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "AVV", rt.Eq) && func() bool {
		p474, ok := d.Parent(node)
		return ok && ((ix.Code(p474) == 47) && func() bool { p475, ok := d.Parent(p474); return ok && (ix.Code(p475) == 2) }())
	}())
}

func r76(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-29_AVV] normalize-space(.) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-29_AVV", Flag: "warning", Message: "[BR-FR-29/AVV] : L’identifiant associé au schéma \"AVV\" (cbc:ID) ne doit pas être vide. Valeur actuelle : \"{.}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:DocumentReference | cn:CreditNote/cac:CreditNoteLine/cac:DocumentReference
func m77(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 16) && func() bool {
		p476, ok := d.Parent(node)
		return ok && ((ix.Code(p476) == 8) && func() bool { p477, ok := d.Parent(p476); return ok && (ix.Code(p477) == 1) }())
	}()) || ((ix.Code(node) == 16) && func() bool {
		p478, ok := d.Parent(node)
		return ok && ((ix.Code(p478) == 9) && func() bool { p479, ok := d.Parent(p478); return ok && (ix.Code(p479) == 2) }())
	}())
}

func r77(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-30_BT-128] count(cbc:ID[@schemeID='AFL']) <= 1 and count(cbc:ID[@schemeID='AVV']) <= 1
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 3), func(p480 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p480, "", "schemeID"), "AFL", rt.Eq) })), rt.DecInt(1), rt.Le) && rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 3), func(p481 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p481, "", "schemeID"), "AVV", rt.Eq) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-30_BT-128", Flag: "warning", Message: "[BR-FR-30/BT-128] : Parmi les identifiants d’objets facturés à la ligne (BT-128), les schémas d’identification \"AFL\" et \"AVV\" ne doivent être présents qu’une seule fois chacun. Actuellement : AFL = {count(cbc:ID[@schemeID='AFL'])} occurrence(s), AVV = {count(cbc:ID[@schemeID='AVV'])} occurrence(s). Veuillez supprimer les doublons pour respecter la règle.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:DocumentReference/cbc:ID[@schemeID='AFL'] | cn:CreditNote/cac:CreditNoteLine/cac:DocumentReference/cbc:ID[@schemeID='AFL']
func m78(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "AFL", rt.Eq) && func() bool {
		p482, ok := d.Parent(node)
		return ok && ((ix.Code(p482) == 16) && func() bool {
			p483, ok := d.Parent(p482)
			return ok && ((ix.Code(p483) == 8) && func() bool { p484, ok := d.Parent(p483); return ok && (ix.Code(p484) == 1) }())
		}())
	}()) || ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "AFL", rt.Eq) && func() bool {
		p485, ok := d.Parent(node)
		return ok && ((ix.Code(p485) == 16) && func() bool {
			p486, ok := d.Parent(p485)
			return ok && ((ix.Code(p486) == 9) && func() bool { p487, ok := d.Parent(p486); return ok && (ix.Code(p487) == 2) }())
		}())
	}())
}

func r78(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-30_AFL] normalize-space(.) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-30_AFL", Flag: "warning", Message: "[BR-FR-30/AFL] : L’identifiant associé au schéma \"AFL\" (cbc:ID) ne doit pas être vide. Valeur actuelle : \"{.}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:DocumentReference/cbc:ID[@schemeID='AVV'] | cn:CreditNote/cac:CreditNoteLine/cac:DocumentReference/cbc:ID[@schemeID='AVV']
func m79(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "AVV", rt.Eq) && func() bool {
		p488, ok := d.Parent(node)
		return ok && ((ix.Code(p488) == 16) && func() bool {
			p489, ok := d.Parent(p488)
			return ok && ((ix.Code(p489) == 8) && func() bool { p490, ok := d.Parent(p489); return ok && (ix.Code(p490) == 1) }())
		}())
	}()) || ((ix.Code(node) == 3) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "AVV", rt.Eq) && func() bool {
		p491, ok := d.Parent(node)
		return ok && ((ix.Code(p491) == 16) && func() bool {
			p492, ok := d.Parent(p491)
			return ok && ((ix.Code(p492) == 9) && func() bool { p493, ok := d.Parent(p492); return ok && (ix.Code(p493) == 2) }())
		}())
	}())
}

func r79(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-30_AVV] normalize-space(.) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-30_AVV", Flag: "warning", Message: "[BR-FR-30/AVV] : L’identifiant associé au schéma \"AVV\" (cbc:ID) ne doit pas être vide. Valeur actuelle : \"{.}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m80(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r80(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $allBarNotes := concat(string-join(./cbc:Note[contains(., '#BAR#')], ''), '#')
	v_allBarNotes := (rt.StringJoin(d.Strings(rt.Filter(ix.Children(c0, 29), func(p494 rt.Node) bool { return strings.Contains(d.StringValue(p494), "#BAR#") })), "") + "#")
	_ = v_allBarNotes
	// $countBarB2B := (string-length($allBarNotes) - string-length(replace($allBarNotes, 'BAR#B2B#', ''))) div 8
	v_countBarB2B := rt.Div(rt.Sub(rt.StringLength(v_allBarNotes), rt.StringLength(rt.Replace(v_allBarNotes, re17, ""))), rt.DecInt(8))
	_ = v_countBarB2B
	// $countBarB2BINT := (string-length($allBarNotes) - string-length(replace($allBarNotes, 'BAR#B2BINT#', ''))) div 11
	v_countBarB2BINT := rt.Div(rt.Sub(rt.StringLength(v_allBarNotes), rt.StringLength(rt.Replace(v_allBarNotes, re18, ""))), rt.DecInt(11))
	_ = v_countBarB2BINT
	// $countBarB2C := (string-length($allBarNotes) - string-length(replace($allBarNotes, 'BAR#B2C#', ''))) div 8
	v_countBarB2C := rt.Div(rt.Sub(rt.StringLength(v_allBarNotes), rt.StringLength(rt.Replace(v_allBarNotes, re19, ""))), rt.DecInt(8))
	_ = v_countBarB2C
	// $countBarB2CINT := (string-length($allBarNotes) - string-length(replace($allBarNotes, 'BAR#B2CINT#', ''))) div 11
	v_countBarB2CINT := rt.Div(rt.Sub(rt.StringLength(v_allBarNotes), rt.StringLength(rt.Replace(v_allBarNotes, re20, ""))), rt.DecInt(11))
	_ = v_countBarB2CINT
	// $countBarOUTOFSCOPE := (string-length($allBarNotes) - string-length(replace($allBarNotes, 'BAR#OUTOFSCOPE#', ''))) div 15
	v_countBarOUTOFSCOPE := rt.Div(rt.Sub(rt.StringLength(v_allBarNotes), rt.StringLength(rt.Replace(v_allBarNotes, re21, ""))), rt.DecInt(15))
	_ = v_countBarOUTOFSCOPE
	// $countBarARCHIVEONLY := (string-length($allBarNotes) - string-length(replace($allBarNotes, 'BAR#ARCHIVEONLY#', ''))) div 16
	v_countBarARCHIVEONLY := rt.Div(rt.Sub(rt.StringLength(v_allBarNotes), rt.StringLength(rt.Replace(v_allBarNotes, re22, ""))), rt.DecInt(16))
	_ = v_countBarARCHIVEONLY
	// [BR-FR-30_BT-21] ($countBarB2B + $countBarB2BINT + $countBarB2C + $countBarB2CINT + $countBarOUTOFSCOPE + $countBarARCHIVEONLY) <= 1
	if !(rt.CmpNum(rt.Add(rt.Add(rt.Add(rt.Add(rt.Add(v_countBarB2B, v_countBarB2BINT), v_countBarB2C), v_countBarB2CINT), v_countBarOUTOFSCOPE), v_countBarARCHIVEONLY), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-30_BT-21", Flag: "warning", Message: "[BR-FR-31/BT-21] : Lorsque plusieurs notes ont le code sujet « BAR » (BT-21), Il ne peut y avoir qu'une seule valeur associée (BT-22, contenu de la note) parmi l’une des suivantes : B2B, B2BINT, B2C, B2CINT, OUTOFSCOPE, ARCHIVEONLY. Valeur fournie : B2B : {$countBarB2B} , B2BINT : {$countBarB2BINT}, B2C : {$countBarB2C}, OUTOFSCOPE : {$countBarOUTOFSCOPE}, ARCHIVEONLY : {$countBarARCHIVEONLY}\". Veuillez corriger la valeur ou retirer le code sujet « BAR ».", Location: d.Location(c0)})
	}
}

// contexte : //cac:PartyLegalEntity/cbc:CompanyID[@schemeID = '0002']
func m81(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0002", rt.Eq) && func() bool { p495, ok := d.Parent(node); return ok && (ix.Code(p495) == 6) }())
}

func r81(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-32-LEGALID] matches(normalize-space(.), '^\d{9}$')
	if !(re16.MatchString(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-32-LEGALID", Flag: "warning", Message: "[BR-FR-32/LEGALID] : Tout identifiant légal d'une Partie avec schemeID = '0002' DOIT être composé de 9 chiffres.", Location: d.Location(c0)})
	}
}

// contexte : //cac:PartyIdentification/cbc:ID[@schemeID = '0002' or @schemeID = '0231']
func m82(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && (rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0002", rt.Eq) || rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0231", rt.Eq)) && func() bool { p496, ok := d.Parent(node); return ok && (ix.Code(p496) == 30) }())
}

func r82(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-32-ID] matches(normalize-space(.), '^\d{9}$')
	if !(re16.MatchString(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-32-ID", Flag: "warning", Message: "[BR-FR-32/ID] : Tout identifiant d'une Partie avec schemeID = '0002' DOIT être composé de 9 chiffres.", Location: d.Location(c0)})
	}
}

// contexte : cn:CreditNote
func m83(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 2)
}

func r83(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $typeCode := cbc:CreditNoteTypeCode
	v_typeCode := ix.Children(c0, 28)
	_ = v_typeCode
	// $contractReference := cac:ContractDocumentReference/cbc:ID
	v_contractReference := rt.FlatMap(ix.Children(c0, 54), func(n497 rt.Node) iter.Seq[rt.Node] { return ix.Children(n497, 3) })
	_ = v_contractReference
	// $billingPeriodStart := cac:InvoicePeriod/cbc:StartDate
	v_billingPeriodStart := rt.FlatMap(ix.Children(c0, 25), func(n498 rt.Node) iter.Seq[rt.Node] { return ix.Children(n498, 24) })
	_ = v_billingPeriodStart
	// $billingPeriodEnd := cac:InvoicePeriod/cbc:EndDate
	v_billingPeriodEnd := rt.FlatMap(ix.Children(c0, 25), func(n499 rt.Node) iter.Seq[rt.Node] { return ix.Children(n499, 26) })
	_ = v_billingPeriodEnd
	// [BR-FR-CO-03_BT-3] not($typeCode = '262') or (string($contractReference) and string($billingPeriodStart) and string($billingPeriodEnd))
	if !(!rt.AnyStr(d.Strings(v_typeCode), "262", rt.Eq) || (((d.FirstString(v_contractReference) != "") && (d.FirstString(v_billingPeriodStart) != "")) && (d.FirstString(v_billingPeriodEnd) != ""))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-03_BT-3", Flag: "warning", Message: "[BR-FR-CO-03/BT-3] : Si le code type de la facture (BT-3) est égal à 262 (Avoir Remise Globale), alors : - Le numéro de contrat (BT-12) doit être présent - La période de facturation (BG-14) doit être renseignée (dates de début et de fin). Valeurs actuelles : BT-12=\"{$contractReference}\", période=\"{$billingPeriodStart} à {$billingPeriodEnd}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m84(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r84(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $typeCode := cbc:InvoiceTypeCode
	v_typeCode := ix.Children(c0, 27)
	_ = v_typeCode
	// $references := cac:BillingReference
	v_references := ix.Children(c0, 12)
	_ = v_references
	// [BR-FR-CO-04_BT-3] not($typeCode = '384' or $typeCode = '471' or $typeCode = '472' or $typeCode = '473') or count($references) = 1
	if !(!(((rt.AnyStr(d.Strings(v_typeCode), "384", rt.Eq) || rt.AnyStr(d.Strings(v_typeCode), "471", rt.Eq)) || rt.AnyStr(d.Strings(v_typeCode), "472", rt.Eq)) || rt.AnyStr(d.Strings(v_typeCode), "473", rt.Eq)) || rt.CmpNum(rt.Count(v_references), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-04_BT-3", Flag: "warning", Message: "[BR-FR-CO-04/BT-3] : Si le type de facture (BT-3) est une facture rectificative (384, 471, 472, 473), alors **une et une seule** référence à une facture antérieure (BT-25) avec sa date (BT-26) doit être présente. Nombre de références valides trouvées : {count($references)}.", Location: d.Location(c0)})
	}
}

// contexte : cn:CreditNote
func m85(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 2)
}

func r85(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $invoiceID := cbc:ID
	v_invoiceID := ix.Children(c0, 3)
	_ = v_invoiceID
	// $typeCode := cbc:CreditNoteTypeCode
	v_typeCode := ix.Children(c0, 28)
	_ = v_typeCode
	// $headerReferences := cac:BillingReference/cac:InvoiceDocumentReference
	v_headerReferences := rt.FlatMap(ix.Children(c0, 12), func(n500 rt.Node) iter.Seq[rt.Node] { return ix.Children(n500, 13) })
	_ = v_headerReferences
	// $headerRefCount := count($headerReferences[cbc:ID and cbc:IssueDate])
	v_headerRefCount := rt.Count(rt.Filter(v_headerReferences, func(p501 rt.Node) bool { return (rt.Exists(ix.Children(p501, 3)) && rt.Exists(ix.Children(p501, 19))) }))
	_ = v_headerRefCount
	// $lineCount := count(cac:CreditNoteLine[not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:ID = $invoiceID) or (cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID]/cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'DETAIL')])
	v_lineCount := rt.Count(rt.Filter(ix.Children(c0, 9), func(p502 rt.Node) bool {
		return (!rt.AnyStr2(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p502, 12), func(n503 rt.Node) iter.Seq[rt.Node] { return ix.Children(n503, 13) }), func(n504 rt.Node) iter.Seq[rt.Node] { return ix.Children(n504, 3) })), d.Strings(v_invoiceID), rt.Eq) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(p502, 12), func(p505 rt.Node) bool {
			return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p505, 13), func(n506 rt.Node) iter.Seq[rt.Node] { return ix.Children(n506, 3) })), d.Strings(v_invoiceID), rt.Eq)
		}), func(n507 rt.Node) iter.Seq[rt.Node] { return ix.Children(n507, 13) }), func(n508 rt.Node) iter.Seq[rt.Node] { return ix.Children(n508, 14) })), "DETAIL", rt.Eq))
	}))
	_ = v_lineCount
	// $lineRefCount := count(cac:CreditNoteLine[not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:ID = $invoiceID) or (cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID]/cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'DETAIL')][cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID != $invoiceID]/cac:InvoiceDocumentReference[cbc:ID and cbc:IssueDate]])
	v_lineRefCount := rt.Count(rt.Filter(rt.Filter(ix.Children(c0, 9), func(p509 rt.Node) bool {
		return (!rt.AnyStr2(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p509, 12), func(n510 rt.Node) iter.Seq[rt.Node] { return ix.Children(n510, 13) }), func(n511 rt.Node) iter.Seq[rt.Node] { return ix.Children(n511, 3) })), d.Strings(v_invoiceID), rt.Eq) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(p509, 12), func(p512 rt.Node) bool {
			return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p512, 13), func(n513 rt.Node) iter.Seq[rt.Node] { return ix.Children(n513, 3) })), d.Strings(v_invoiceID), rt.Eq)
		}), func(n514 rt.Node) iter.Seq[rt.Node] { return ix.Children(n514, 13) }), func(n515 rt.Node) iter.Seq[rt.Node] { return ix.Children(n515, 14) })), "DETAIL", rt.Eq))
	}), func(p516 rt.Node) bool {
		return rt.Exists(rt.FlatMap(rt.Filter(ix.Children(p516, 12), func(p517 rt.Node) bool {
			return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p517, 13), func(n518 rt.Node) iter.Seq[rt.Node] { return ix.Children(n518, 3) })), d.Strings(v_invoiceID), rt.Ne)
		}), func(n519 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n519, 13), func(p520 rt.Node) bool { return (rt.Exists(ix.Children(p520, 3)) && rt.Exists(ix.Children(p520, 19))) })
		}))
	}))
	_ = v_lineRefCount
	// [BR-FR-CO-05_BT-3] not($typeCode = ('261', '381', '396', '502', '503')) or ($headerRefCount ge 1 or $lineRefCount = $lineCount)
	if !(!rt.AnyStr2(d.Strings(v_typeCode), rt.Of("261", "381", "396", "502", "503"), rt.Eq) || (rt.CmpNum(v_headerRefCount, rt.DecInt(1), rt.Ge) || rt.CmpNum(v_lineRefCount, v_lineCount, rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-05_BT-3", Flag: "warning", Message: "[BR-FR-CO-05/BT-3] : Si le type de facture (BT-3) est un avoir (261, 381, 396, 502, 503), alors : - soit au moins une référence à une facture antérieure (BT-25) avec sa date (BT-26) doit être présente au niveau entête, - soit chaque ligne (BG-25) doit contenir une référence à une facture antérieure (EXT-FR-FE-136) avec sa date (EXT-FR-FE-138). Références entête trouvées : {$headerRefCount}. Nbline : {$lineCount} LineREF : {$lineRefCount} N° Facture : {$invoiceID}", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m86(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r86(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $typeCode := cbc:InvoiceTypeCode | cbc:CreditNoteTypeCode
	v_typeCode := rt.Chain(ix.Children(c0, 27), ix.Children(c0, 28))
	_ = v_typeCode
	// $billingContext := cbc:ProfileID
	v_billingContext := ix.Children(c0, 18)
	_ = v_billingContext
	// $issueDate := cbc:IssueDate
	v_issueDate := ix.Children(c0, 19)
	_ = v_issueDate
	// $dueDate := cbc:DueDate | cac:PaymentMeans/cbc:PaymentDueDate
	v_dueDate := rt.Chain(ix.Children(c0, 21), rt.FlatMap(ix.Children(c0, 36), func(n521 rt.Node) iter.Seq[rt.Node] { return ix.Children(n521, 55) }))
	_ = v_dueDate
	// [BR-FR-CO-07_BT-9] not($dueDate and not($typeCode = '386' or $typeCode = '500' or $typeCode = '503' or $billingContext = 'B2' or $billingContext = 'S2' or $billingContext = 'M2') and $dueDate < $issueDate)
	if !(!((rt.Exists(v_dueDate) && !(((((rt.AnyStr(d.Strings(v_typeCode), "386", rt.Eq) || rt.AnyStr(d.Strings(v_typeCode), "500", rt.Eq)) || rt.AnyStr(d.Strings(v_typeCode), "503", rt.Eq)) || rt.AnyStr(d.Strings(v_billingContext), "B2", rt.Eq)) || rt.AnyStr(d.Strings(v_billingContext), "S2", rt.Eq)) || rt.AnyStr(d.Strings(v_billingContext), "M2", rt.Eq))) && rt.AnyStr2(d.Strings(v_dueDate), d.Strings(v_issueDate), rt.Lt))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-07_BT-9", Flag: "warning", Message: "[BR-FR-CO-07/BT-9] : La date d’échéance (BT-9), si présente, doit être postérieure ou égale à la date de facture (BT-2), sauf si la facture est de type acompte (386, 500, 503) ou si le cadre de facturation (BT-23) est B2, S2 ou M2. Valeurs actuelles : Date facture = \"{$issueDate}\", Date échéance = \"{$dueDate}\", Type = \"{$typeCode}\", Cadre = \"{$billingContext}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m87(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r87(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $typeCode := cbc:InvoiceTypeCode | cbc:CreditNoteTypeCode
	v_typeCode := rt.Chain(ix.Children(c0, 27), ix.Children(c0, 28))
	_ = v_typeCode
	// $billingContext := cbc:ProfileID
	v_billingContext := ix.Children(c0, 18)
	_ = v_billingContext
	// [BR-FR-CO-08_BT-23] not($billingContext = 'B4' or $billingContext = 'S4' or $billingContext = 'M4') or not($typeCode = '386' or $typeCode = '500' or $typeCode = '503')
	if !(!((rt.AnyStr(d.Strings(v_billingContext), "B4", rt.Eq) || rt.AnyStr(d.Strings(v_billingContext), "S4", rt.Eq)) || rt.AnyStr(d.Strings(v_billingContext), "M4", rt.Eq)) || !((rt.AnyStr(d.Strings(v_typeCode), "386", rt.Eq) || rt.AnyStr(d.Strings(v_typeCode), "500", rt.Eq)) || rt.AnyStr(d.Strings(v_typeCode), "503", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-08_BT-23", Flag: "warning", Message: "[BR-FR-CO-08/BT-23] : Si le cadre de facturation (BT-23) est B4, S4 ou M4 (factures définitives après acompte), alors le type de facture (BT-3) ne peut pas être une facture ou un avoir d’acompte (386, 500, 503). Valeurs actuelles : BT-23=\"{$billingContext}\", BT-3=\"{$typeCode}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m88(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r88(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $billingContext := cbc:ProfileID
	v_billingContext := ix.Children(c0, 18)
	_ = v_billingContext
	// $paidAmount := cac:LegalMonetaryTotal/cbc:PrepaidAmount
	v_paidAmount := rt.FlatMap(ix.Children(c0, 56), func(n522 rt.Node) iter.Seq[rt.Node] { return ix.Children(n522, 57) })
	_ = v_paidAmount
	// $grandTotal := cac:LegalMonetaryTotal/cbc:TaxInclusiveAmount
	v_grandTotal := rt.FlatMap(ix.Children(c0, 56), func(n523 rt.Node) iter.Seq[rt.Node] { return ix.Children(n523, 58) })
	_ = v_grandTotal
	// $payableAmount := cac:LegalMonetaryTotal/cbc:PayableAmount
	v_payableAmount := rt.FlatMap(ix.Children(c0, 56), func(n524 rt.Node) iter.Seq[rt.Node] { return ix.Children(n524, 59) })
	_ = v_payableAmount
	// $dueDate := cbc:DueDate | cac:PaymentMeans/cbc:PaymentDueDate
	v_dueDate := rt.Chain(ix.Children(c0, 21), rt.FlatMap(ix.Children(c0, 36), func(n525 rt.Node) iter.Seq[rt.Node] { return ix.Children(n525, 55) }))
	_ = v_dueDate
	// [BR-FR-CO-09_BT-23-1] not($billingContext = 'B2' or $billingContext = 'S2' or $billingContext = 'M2') or (xs:decimal($paidAmount) = xs:decimal($grandTotal))
	if !(!((rt.AnyStr(d.Strings(v_billingContext), "B2", rt.Eq) || rt.AnyStr(d.Strings(v_billingContext), "S2", rt.Eq)) || rt.AnyStr(d.Strings(v_billingContext), "M2", rt.Eq)) || rt.CmpNum(d.FirstDec(v_paidAmount), d.FirstDec(v_grandTotal), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-09_BT-23-1", Flag: "warning", Message: "[BR-FR-CO-09/BT-23] : Si le cadre de facturation (BT-23) est B2, S2 ou M2 (facture déjà payée), alors le montant déjà payé (BT-113) doit être égal au montant total TTC (BT-112). Montant payé : {$paidAmount}, Montant total : {$grandTotal}.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-09_BT-23-2] not($billingContext = 'B2' or $billingContext = 'S2' or $billingContext = 'M2') or (xs:decimal($payableAmount) = 0)
	if !(!((rt.AnyStr(d.Strings(v_billingContext), "B2", rt.Eq) || rt.AnyStr(d.Strings(v_billingContext), "S2", rt.Eq)) || rt.AnyStr(d.Strings(v_billingContext), "M2", rt.Eq)) || rt.CmpNum(d.FirstDec(v_payableAmount), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-09_BT-23-2", Flag: "warning", Message: "[BR-FR-CO-09/BT-23] : Si le cadre de facturation (BT-23) est B2, S2 ou M2, alors le net à payer (BT-115) doit être égal à 0. Net à payer : {$payableAmount}.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-09_BT-23-3] not($billingContext = 'B2' or $billingContext = 'S2' or $billingContext = 'M2') or string($dueDate)
	if !(!((rt.AnyStr(d.Strings(v_billingContext), "B2", rt.Eq) || rt.AnyStr(d.Strings(v_billingContext), "S2", rt.Eq)) || rt.AnyStr(d.Strings(v_billingContext), "M2", rt.Eq)) || (d.FirstString(v_dueDate) != "")) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-09_BT-23-3", Flag: "warning", Message: "[BR-FR-CO-09/BT-23] : Si le cadre de facturation (BT-23) est B2, S2 ou M2, alors la date d’échéance (BT-9) doit être renseignée et correspondre à la date de paiement. Date d’échéance actuelle : {$dueDate}.", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party
func m89(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool { p526, ok := d.Parent(node); return ok && (ix.Code(p526) == 4) }())
}

func r89(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_BT-29-1] empty(cac:PartyIdentification/cbc:ID[not(@schemeID)])
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 30), func(n527 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n527, 3), func(p528 rt.Node) bool { return !rt.Exists(d.AttrSeq(p528, "", "schemeID")) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-29-1", Flag: "warning", Message: "[BR-FR-CO-10/BT-29] : Chaque identifiant global du vendeur (BT-29) doit avoir un attribut schemeID (BT-29-1).", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_BT-29-2] count(distinct-values(cac:PartyIdentification/cbc:ID/@schemeID)) = count(cac:PartyIdentification/cbc:ID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n529 rt.Node) iter.Seq[rt.Node] { return ix.Children(n529, 3) }), func(n530 rt.Node) iter.Seq[string] { return d.AttrSeq(n530, "", "schemeID") }))), rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n531 rt.Node) iter.Seq[rt.Node] { return ix.Children(n531, 3) }), func(n532 rt.Node) iter.Seq[string] { return d.AttrSeq(n532, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-29-2", Flag: "warning", Message: "[BR-FR-CO-10/BT-29] : Chaque schemeID ne peut apparaître qu’une seule fois dans l'identifiant privé du vendeur (BT-29).", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingCustomerParty/cac:Party
func m90(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool { p533, ok := d.Parent(node); return ok && (ix.Code(p533) == 31) }())
}

func r90(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_BT-46-1] empty(cac:PartyIdentification/cbc:ID[not(@schemeID)])
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 30), func(n534 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n534, 3), func(p535 rt.Node) bool { return !rt.Exists(d.AttrSeq(p535, "", "schemeID")) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-46-1", Flag: "warning", Message: "[BR-FR-CO-10/BT-46] : Si l’identifiant global de l'acheteur (BT-46) est renseigné, alors son schéma (BT-46-1) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_BT-46-2] count(distinct-values(cac:PartyIdentification/cbc:ID/@schemeID)) = count(cac:PartyIdentification/cbc:ID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n536 rt.Node) iter.Seq[rt.Node] { return ix.Children(n536, 3) }), func(n537 rt.Node) iter.Seq[string] { return d.AttrSeq(n537, "", "schemeID") }))), rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n538 rt.Node) iter.Seq[rt.Node] { return ix.Children(n538, 3) }), func(n539 rt.Node) iter.Seq[string] { return d.AttrSeq(n539, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-46-2", Flag: "warning", Message: "[BR-FR-CO-10/BT-46] : Chaque schemeID ne peut apparaître qu’une seule fois dans l'identifiant privé de l'acheteur (BT-46).", Location: d.Location(c0)})
	}
}

// contexte : cac:PayeeParty
func m91(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 32)
}

func r91(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_BT-60-1] empty(cac:PartyIdentification/cbc:ID[not(@schemeID)])
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 30), func(n540 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n540, 3), func(p541 rt.Node) bool { return !rt.Exists(d.AttrSeq(p541, "", "schemeID")) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-60-1", Flag: "warning", Message: "[BR-FR-CO-10/BT-60] : Si l’identifiant global du bénéficiaire (BT-60) est renseigné, alors son schéma (BT-60-1) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_BT-60-2] count(distinct-values(cac:PartyIdentification/cbc:ID/@schemeID)) = count(cac:PartyIdentification/cbc:ID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n542 rt.Node) iter.Seq[rt.Node] { return ix.Children(n542, 3) }), func(n543 rt.Node) iter.Seq[string] { return d.AttrSeq(n543, "", "schemeID") }))), rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n544 rt.Node) iter.Seq[rt.Node] { return ix.Children(n544, 3) }), func(n545 rt.Node) iter.Seq[string] { return d.AttrSeq(n545, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-60-2", Flag: "warning", Message: "[BR-FR-CO-10/BT-60] : Chaque schemeID ne peut apparaître qu’une seule fois dans l'identifiant privé du bénéficiaire (BT-60).", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingCustomerParty/cac:Party/cac:AgentParty
func m92(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 33) && func() bool {
		p546, ok := d.Parent(node)
		return ok && ((ix.Code(p546) == 5) && func() bool { p547, ok := d.Parent(p546); return ok && (ix.Code(p547) == 31) }())
	}())
}

func r92(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_EXT-FR-FE-06-1] empty(cac:PartyIdentification/cbc:ID[not(@schemeID)])
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 30), func(n548 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n548, 3), func(p549 rt.Node) bool { return !rt.Exists(d.AttrSeq(p549, "", "schemeID")) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-06-1", Flag: "warning", Message: "[BR-FR-CO-10/EXT-FR-FE-06] : Si l’identifiant global de l'agent d'acheteur (EXT-FR-FE-06) est renseigné, alors son schéma (EXT-FR-FE-07) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_EXT-FR-FE-06-2] count(distinct-values(cac:PartyIdentification/cbc:ID/@schemeID)) = count(cac:PartyIdentification/cbc:ID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n550 rt.Node) iter.Seq[rt.Node] { return ix.Children(n550, 3) }), func(n551 rt.Node) iter.Seq[string] { return d.AttrSeq(n551, "", "schemeID") }))), rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n552 rt.Node) iter.Seq[rt.Node] { return ix.Children(n552, 3) }), func(n553 rt.Node) iter.Seq[string] { return d.AttrSeq(n553, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-06-2", Flag: "warning", Message: "[BR-FR-CO-10/EXT-FR-FE-06] : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé de l'agent d'acheteur (EXT-FR-FE-06).", Location: d.Location(c0)})
	}
}

// contexte : cac:PaymentMeans/cac:PaymentMandate/cac:PayerParty
func m93(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 34) && func() bool {
		p554, ok := d.Parent(node)
		return ok && ((ix.Code(p554) == 35) && func() bool { p555, ok := d.Parent(p554); return ok && (ix.Code(p555) == 36) }())
	}())
}

func r93(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_EXT-FR-FE-46-1] empty(cac:PartyIdentification/cbc:ID[not(@schemeID)])
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 30), func(n556 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n556, 3), func(p557 rt.Node) bool { return !rt.Exists(d.AttrSeq(p557, "", "schemeID")) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-46-1", Flag: "warning", Message: "[BR-FR-CO-10/EXT-FR-FE-46] : Si l’identifiant global du payeur (EXT-FR-FE-46) est renseigné, alors son schéma (EXT-FR-FE-47) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_EXT-FR-FE-46-2] count(distinct-values(cac:PartyIdentification/cbc:ID/@schemeID)) = count(cac:PartyIdentification/cbc:ID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n558 rt.Node) iter.Seq[rt.Node] { return ix.Children(n558, 3) }), func(n559 rt.Node) iter.Seq[string] { return d.AttrSeq(n559, "", "schemeID") }))), rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n560 rt.Node) iter.Seq[rt.Node] { return ix.Children(n560, 3) }), func(n561 rt.Node) iter.Seq[string] { return d.AttrSeq(n561, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-46-2", Flag: "warning", Message: "[BR-FR-CO-10/EXT-FR-FE-46] : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé du payeur (EXT-FR-FE-46).", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party/cac:AgentParty
func m94(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 33) && func() bool {
		p562, ok := d.Parent(node)
		return ok && ((ix.Code(p562) == 5) && func() bool { p563, ok := d.Parent(p562); return ok && (ix.Code(p563) == 4) }())
	}())
}

func r94(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_EXT-FR-FE-69-1] empty(cac:PartyIdentification/cbc:ID[not(@schemeID)])
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 30), func(n564 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n564, 3), func(p565 rt.Node) bool { return !rt.Exists(d.AttrSeq(p565, "", "schemeID")) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-69-1", Flag: "warning", Message: "[BR-FR-CO-10/EXT-FR-FE-69] : Si l’identifiant global de l'agent du vendeur (EXT-FR-FE-69) est renseigné, alors son schéma (EXT-FR-FE-70) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_EXT-FR-FE-69-2] count(distinct-values(cac:PartyIdentification/cbc:ID/@schemeID)) = count(cac:PartyIdentification/cbc:ID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n566 rt.Node) iter.Seq[rt.Node] { return ix.Children(n566, 3) }), func(n567 rt.Node) iter.Seq[string] { return d.AttrSeq(n567, "", "schemeID") }))), rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n568 rt.Node) iter.Seq[rt.Node] { return ix.Children(n568, 3) }), func(n569 rt.Node) iter.Seq[string] { return d.AttrSeq(n569, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-69-2", Flag: "warning", Message: "[BR-FR-CO-10/EXT-FR-FE-69] : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé de l'agent du vendeur (EXT-FR-FE-69).", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingCustomerParty/cac:Party/cac:ServiceProviderParty/cac:Party
func m95(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p570, ok := d.Parent(node)
		return ok && ((ix.Code(p570) == 37) && func() bool {
			p571, ok := d.Parent(p570)
			return ok && ((ix.Code(p571) == 5) && func() bool { p572, ok := d.Parent(p571); return ok && (ix.Code(p572) == 31) }())
		}())
	}())
}

func r95(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_EXT-FR-FE-92-1] empty(cac:PartyIdentification/cbc:ID[not(@schemeID)])
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 30), func(n573 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n573, 3), func(p574 rt.Node) bool { return !rt.Exists(d.AttrSeq(p574, "", "schemeID")) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-92-1", Flag: "warning", Message: "[BR-FR-CO-10/EXT-FR-FE-92] : Si l’identifiant global du facturé à (EXT-FR-FE-92) est renseigné, alors son schéma (EXT-FR-FE-92-1) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_EXT-FR-FE-92-2] count(distinct-values(cac:PartyIdentification/cbc:ID/@schemeID)) = count(cac:PartyIdentification/cbc:ID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n575 rt.Node) iter.Seq[rt.Node] { return ix.Children(n575, 3) }), func(n576 rt.Node) iter.Seq[string] { return d.AttrSeq(n576, "", "schemeID") }))), rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n577 rt.Node) iter.Seq[rt.Node] { return ix.Children(n577, 3) }), func(n578 rt.Node) iter.Seq[string] { return d.AttrSeq(n578, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-92-2", Flag: "warning", Message: "[BR-FR-CO-10/EXT-FR-FE-92] : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé du facturé à (EXT-FR-FE-92).", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party/cac:ServiceProviderParty/cac:Party
func m96(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p579, ok := d.Parent(node)
		return ok && ((ix.Code(p579) == 37) && func() bool {
			p580, ok := d.Parent(p579)
			return ok && ((ix.Code(p580) == 5) && func() bool { p581, ok := d.Parent(p580); return ok && (ix.Code(p581) == 4) }())
		}())
	}())
}

func r96(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_EXT-FR-FE-115-1] empty(cac:PartyIdentification/cbc:ID[not(@schemeID)])
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 30), func(n582 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n582, 3), func(p583 rt.Node) bool { return !rt.Exists(d.AttrSeq(p583, "", "schemeID")) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-115-1", Flag: "warning", Message: "[BR-FR-CO-10/EXT-FR-FE-115] : Si l’identifiant global du facturant (EXT-FR-FE-115) est renseigné, alors son schéma (EXT-FR-FE-116) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_EXT-FR-FE-115-2] count(distinct-values(cac:PartyIdentification/cbc:ID/@schemeID)) = count(cac:PartyIdentification/cbc:ID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n584 rt.Node) iter.Seq[rt.Node] { return ix.Children(n584, 3) }), func(n585 rt.Node) iter.Seq[string] { return d.AttrSeq(n585, "", "schemeID") }))), rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 30), func(n586 rt.Node) iter.Seq[rt.Node] { return ix.Children(n586, 3) }), func(n587 rt.Node) iter.Seq[string] { return d.AttrSeq(n587, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-115-2", Flag: "warning", Message: "[BR-FR-CO-10/EXT-FR-FE-115] : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé du facturant (EXT-FR-FE-115).", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:Delivery/cac:DeliveryLocation | cn:CreditNote/cac:Delivery/cac:DeliveryLocation
func m97(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 38) && func() bool {
		p588, ok := d.Parent(node)
		return ok && ((ix.Code(p588) == 23) && func() bool { p589, ok := d.Parent(p588); return ok && (ix.Code(p589) == 1) }())
	}()) || ((ix.Code(node) == 38) && func() bool {
		p590, ok := d.Parent(node)
		return ok && ((ix.Code(p590) == 23) && func() bool { p591, ok := d.Parent(p590); return ok && (ix.Code(p591) == 2) }())
	}())
}

func r97(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_BT-71-1] empty(cbc:ID[not(@schemeID)])
	if !(!rt.Exists(rt.Filter(ix.Children(c0, 3), func(p592 rt.Node) bool { return !rt.Exists(d.AttrSeq(p592, "", "schemeID")) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-71-1", Flag: "warning", Message: "[BR-FR-CO-10/BT-71] : Si l’identifiant global du livré à (BT-71) est renseigné, alors son schéma (BT-71-1) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_BT-71-2] count(distinct-values(cbc:ID/@schemeID)) = count(cbc:ID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(ix.Children(c0, 3), func(n593 rt.Node) iter.Seq[string] { return d.AttrSeq(n593, "", "schemeID") }))), rt.Count(rt.FlatMap(ix.Children(c0, 3), func(n594 rt.Node) iter.Seq[string] { return d.AttrSeq(n594, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-71-2", Flag: "warning", Message: "[BR-FR-CO-10/BT-71] : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé du livré à (BT-71).", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:Delivery/cac:DeliveryLocation | cn:CreditNote/cac:CreditNoteLine/cac:Delivery/cac:DeliveryLocation
func m98(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 38) && func() bool {
		p595, ok := d.Parent(node)
		return ok && ((ix.Code(p595) == 23) && func() bool {
			p596, ok := d.Parent(p595)
			return ok && ((ix.Code(p596) == 8) && func() bool { p597, ok := d.Parent(p596); return ok && (ix.Code(p597) == 1) }())
		}())
	}()) || ((ix.Code(node) == 38) && func() bool {
		p598, ok := d.Parent(node)
		return ok && ((ix.Code(p598) == 23) && func() bool {
			p599, ok := d.Parent(p598)
			return ok && ((ix.Code(p599) == 9) && func() bool { p600, ok := d.Parent(p599); return ok && (ix.Code(p600) == 2) }())
		}())
	}())
}

func r98(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_EXT-FR-FE-146-1] empty(cbc:ID[not(@schemeID)])
	if !(!rt.Exists(rt.Filter(ix.Children(c0, 3), func(p601 rt.Node) bool { return !rt.Exists(d.AttrSeq(p601, "", "schemeID")) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-146-1", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-146] : Si l’identifiant global du livré à à la ligne (EXT-FR-FE-146 ) est renseigné, alors son schéma (EXT-FR-FE-148) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_EXT-FR-FE-146-2] count(distinct-values(cbc:ID/@schemeID)) = count(cbc:ID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(ix.Children(c0, 3), func(n602 rt.Node) iter.Seq[string] { return d.AttrSeq(n602, "", "schemeID") }))), rt.Count(rt.FlatMap(ix.Children(c0, 3), func(n603 rt.Node) iter.Seq[string] { return d.AttrSeq(n603, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-146-2", Flag: "warning", Message: "[BR-FR-CO-10/EXT-FR-FE-146] : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé du livré à à la ligne (EXT-FR-FE-146 ).", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m99(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r99(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $invoiceCurrency := cbc:DocumentCurrencyCode
	v_invoiceCurrency := ix.Children(c0, 60)
	_ = v_invoiceCurrency
	// $accountingCurrency := cbc:TaxCurrencyCode
	v_accountingCurrency := ix.Children(c0, 61)
	_ = v_accountingCurrency
	// $taxAmountValueEUR := cac:TaxTotal/cbc:TaxAmount[@currencyID='EUR']
	v_taxAmountValueEUR := rt.FlatMap(ix.Children(c0, 44), func(n604 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n604, 62), func(p605 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p605, "", "currencyID"), "EUR", rt.Eq) })
	})
	_ = v_taxAmountValueEUR
	// [BR-FR-CO-12_BT-5] not($invoiceCurrency != 'EUR') or ($accountingCurrency = 'EUR' and string($taxAmountValueEUR))
	if !(!rt.AnyStr(d.Strings(v_invoiceCurrency), "EUR", rt.Ne) || (rt.AnyStr(d.Strings(v_accountingCurrency), "EUR", rt.Eq) && (d.FirstString(v_taxAmountValueEUR) != ""))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-12_BT-5", Flag: "warning", Message: "[BR-FR-CO-12/BT-5] : Si la devise de facture (BT-5) est différente de EUR, alors : - la devise de comptabilité (BT-6) doit être présente et égale à EUR, - le montant de TVA en devise de comptabilité (BT-111) doit être renseigné, - et sa devise (BT-111-1) doit être égale à EUR. Valeurs actuelles : BT-5=\"{$invoiceCurrency}\", BT-6=\"{$accountingCurrency}\", BT-111=\"{$taxAmountValueEUR}\"/>\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m100(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r100(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $isAU := exists(cac:AccountingSupplierParty/cac:Party/cac:PartyIdentification/cbc:ID[@schemeID = '0231'])
	v_isAU := rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 4), func(n606 rt.Node) iter.Seq[rt.Node] { return ix.Children(n606, 5) }), func(n607 rt.Node) iter.Seq[rt.Node] { return ix.Children(n607, 30) }), func(n608 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n608, 3), func(p609 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p609, "", "schemeID"), "0231", rt.Eq) })
	}))
	_ = v_isAU
	// $allNotes := string-join(./cbc:Note, '#')
	v_allNotes := rt.StringJoin(d.Strings(ix.Children(c0, 29)), "#")
	_ = v_allNotes
	// $afterTXD := substring-after($allNotes, '#TXD#')
	v_afterTXD := rt.SubstringAfter(v_allNotes, "#TXD#")
	_ = v_afterTXD
	// $ValeurTXD := if (contains($afterTXD, '#')) then substring-before($afterTXD, '#') else $afterTXD
	v_ValeurTXD := func() string {
		if strings.Contains(v_afterTXD, "#") {
			return rt.SubstringBefore(v_afterTXD, "#")
		}
		return v_afterTXD
	}()
	_ = v_ValeurTXD
	// $hasTXDNote := $ValeurTXD='MEMBRE_ASSUJETTI_UNIQUE'
	v_hasTXDNote := rt.CmpStr(v_ValeurTXD, "MEMBRE_ASSUJETTI_UNIQUE", rt.Eq)
	_ = v_hasTXDNote
	// [BR-FR-CO-14_BT-29-1] not($isAU) or $hasTXDNote
	if !(!v_isAU || v_hasTXDNote) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-14_BT-29-1", Flag: "warning", Message: "[BR-FR-CO-14/BT-29-1] : Si le schéma d’identification du vendeur (BT-29-1) est '0231', cela signifie qu’il est membre d’un assujetti unique. Dans ce cas, une note (BG-1) avec le code sujet 'TXD' (BT-21) et le texte 'MEMBRE_ASSUJETTI_UNIQUE' (BT-22) doit être présente et non \"{$ValeurTXD}\"", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice | cn:CreditNote
func m101(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || (ix.Code(node) == 2)
}

func r101(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $isAU := exists(cac:AccountingSupplierParty/cac:Party/cac:PartyIdentification/cbc:ID[@schemeID = '0231'])
	v_isAU := rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 4), func(n610 rt.Node) iter.Seq[rt.Node] { return ix.Children(n610, 5) }), func(n611 rt.Node) iter.Seq[rt.Node] { return ix.Children(n611, 30) }), func(n612 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n612, 3), func(p613 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p613, "", "schemeID"), "0231", rt.Eq) })
	}))
	_ = v_isAU
	// $fiscalRep := cac:TaxRepresentativeParty/cac:PartyTaxScheme
	v_fiscalRep := rt.FlatMap(ix.Children(c0, 63), func(n614 rt.Node) iter.Seq[rt.Node] { return ix.Children(n614, 64) })
	_ = v_fiscalRep
	// $fiscalRepVAT := $fiscalRep/cbc:CompanyID
	v_fiscalRepVAT := rt.FlatMap(v_fiscalRep, func(n615 rt.Node) iter.Seq[rt.Node] { return ix.Children(n615, 7) })
	_ = v_fiscalRepVAT
	// [BR-FR-CO-15_BT-29-1] not($isAU) or (exists($fiscalRep) and string($fiscalRepVAT))
	if !(!v_isAU || (rt.Exists(v_fiscalRep) && (d.FirstString(v_fiscalRepVAT) != ""))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-15_BT-29-1", Flag: "warning", Message: "[BR-FR-CO-15/BT-29-1] : Si le vendeur est membre d’un assujetti unique (BT-29-1 = 0231), alors le bloc représentant fiscal (BG-11) doit être présent et contenir le numéro de TVA de l’assujetti unique (BT-63). État actuel : représentant fiscal {name($fiscalRep)}, numéro de TVA = \"{$fiscalRepVAT}\".", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AllowanceCharge/cbc:BaseAmount | cn:CreditNote/cac:AllowanceCharge/cbc:BaseAmount
func m102(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 65) && func() bool {
		p616, ok := d.Parent(node)
		return ok && ((ix.Code(p616) == 42) && func() bool { p617, ok := d.Parent(p616); return ok && (ix.Code(p617) == 1) }())
	}()) || ((ix.Code(node) == 65) && func() bool {
		p618, ok := d.Parent(node)
		return ok && ((ix.Code(p618) == 42) && func() bool { p619, ok := d.Parent(p618); return ok && (ix.Code(p619) == 2) }())
	}())
}

func r102(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-93_BT-100] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-93_BT-100", Flag: "warning", Message: "[BR-FR-DEC-01/BT-93/BT-100] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:AllowanceCharge/cbc:Amount | cn:CreditNote/cac:AllowanceCharge/cbc:Amount
func m103(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 66) && func() bool {
		p620, ok := d.Parent(node)
		return ok && ((ix.Code(p620) == 42) && func() bool { p621, ok := d.Parent(p620); return ok && (ix.Code(p621) == 1) }())
	}()) || ((ix.Code(node) == 66) && func() bool {
		p622, ok := d.Parent(node)
		return ok && ((ix.Code(p622) == 42) && func() bool { p623, ok := d.Parent(p622); return ok && (ix.Code(p623) == 2) }())
	}())
}

func r103(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-92_BT-99] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-92_BT-99", Flag: "warning", Message: "[BR-FR-DEC-01/BT-92/BT-99] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : cac:LegalMonetaryTotal/cbc:LineExtensionAmount
func m104(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 67) && func() bool { p624, ok := d.Parent(node); return ok && (ix.Code(p624) == 56) }())
}

func r104(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-106] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-106", Flag: "warning", Message: "[BR-FR-DEC-01/BT-106] : Le montant « {.} » est invalide.Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : cac:LegalMonetaryTotal/cbc:AllowanceTotalAmount
func m105(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 68) && func() bool { p625, ok := d.Parent(node); return ok && (ix.Code(p625) == 56) }())
}

func r105(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-107] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-107", Flag: "warning", Message: "[BR-FR-DEC-01/BT-107] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : cac:LegalMonetaryTotal/cbc:ChargeTotalAmount
func m106(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 69) && func() bool { p626, ok := d.Parent(node); return ok && (ix.Code(p626) == 56) }())
}

func r106(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-108] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-108", Flag: "warning", Message: "[BR-FR-DEC-01/BT-108] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : cac:LegalMonetaryTotal/cbc:TaxExclusiveAmount
func m107(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 70) && func() bool { p627, ok := d.Parent(node); return ok && (ix.Code(p627) == 56) }())
}

func r107(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-109] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-109", Flag: "warning", Message: "[BR-FR-DEC-01/BT-109] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxTotal/cbc:TaxAmount
func m108(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 62) && func() bool { p628, ok := d.Parent(node); return ok && (ix.Code(p628) == 44) }())
}

func r108(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-110] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-110", Flag: "warning", Message: "[BR-FR-DEC-01/BT-110] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxTotal/cbc:TaxAmount
func m109(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 62) && func() bool { p629, ok := d.Parent(node); return ok && (ix.Code(p629) == 44) }())
}

func r109(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-111] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-111", Flag: "warning", Message: "[BR-FR-DEC-01/BT-111] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : cac:LegalMonetaryTotal/cbc:TaxInclusiveAmount
func m110(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 58) && func() bool { p630, ok := d.Parent(node); return ok && (ix.Code(p630) == 56) }())
}

func r110(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-112] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-112", Flag: "warning", Message: "[BR-FR-DEC-01/BT-112] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : cac:LegalMonetaryTotal/cbc:PrepaidAmount
func m111(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 57) && func() bool { p631, ok := d.Parent(node); return ok && (ix.Code(p631) == 56) }())
}

func r111(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-113] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-113", Flag: "warning", Message: "[BR-FR-DEC-01/BT-113] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : cac:LegalMonetaryTotal/cbc:PayableRoundingAmount
func m112(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && func() bool { p632, ok := d.Parent(node); return ok && (ix.Code(p632) == 56) }())
}

func r112(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-114] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-114", Flag: "warning", Message: "[BR-FR-DEC-01/BT-114] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : cac:LegalMonetaryTotal/cbc:PayableAmount
func m113(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 59) && func() bool { p633, ok := d.Parent(node); return ok && (ix.Code(p633) == 56) }())
}

func r113(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-115] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-115", Flag: "warning", Message: "[BR-FR-DEC-01/BT-115] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxTotal/cac:TaxSubtotal/cbc:TaxableAmount
func m114(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 72) && func() bool {
		p634, ok := d.Parent(node)
		return ok && ((ix.Code(p634) == 43) && func() bool { p635, ok := d.Parent(p634); return ok && (ix.Code(p635) == 44) }())
	}())
}

func r114(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-116] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-116", Flag: "warning", Message: "[BR-FR-DEC-01/BT-116] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxTotal/cac:TaxSubtotal/cbc:TaxAmount
func m115(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 62) && func() bool {
		p636, ok := d.Parent(node)
		return ok && ((ix.Code(p636) == 43) && func() bool { p637, ok := d.Parent(p636); return ok && (ix.Code(p637) == 44) }())
	}())
}

func r115(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-117] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-117", Flag: "warning", Message: "[BR-FR-DEC-01/BT-117] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cbc:LineExtensionAmount | cn:CreditNote/cac:CreditNoteLine/cbc:LineExtensionAmount
func m116(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 67) && func() bool {
		p638, ok := d.Parent(node)
		return ok && ((ix.Code(p638) == 8) && func() bool { p639, ok := d.Parent(p638); return ok && (ix.Code(p639) == 1) }())
	}()) || ((ix.Code(node) == 67) && func() bool {
		p640, ok := d.Parent(node)
		return ok && ((ix.Code(p640) == 9) && func() bool { p641, ok := d.Parent(p640); return ok && (ix.Code(p641) == 2) }())
	}())
}

func r116(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-131] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-131", Flag: "warning", Message: "[BR-FR-DEC-01/BT-131] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:AllowanceCharge/cbc:Amount | cn:CreditNote/cac:CreditNoteLine/cac:AllowanceCharge/cbc:Amount
func m117(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 66) && func() bool {
		p642, ok := d.Parent(node)
		return ok && ((ix.Code(p642) == 42) && func() bool {
			p643, ok := d.Parent(p642)
			return ok && ((ix.Code(p643) == 8) && func() bool { p644, ok := d.Parent(p643); return ok && (ix.Code(p644) == 1) }())
		}())
	}()) || ((ix.Code(node) == 66) && func() bool {
		p645, ok := d.Parent(node)
		return ok && ((ix.Code(p645) == 42) && func() bool {
			p646, ok := d.Parent(p645)
			return ok && ((ix.Code(p646) == 9) && func() bool { p647, ok := d.Parent(p646); return ok && (ix.Code(p647) == 2) }())
		}())
	}())
}

func r117(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-136_BT-141] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-136_BT-141", Flag: "warning", Message: "[BR-FR-DEC-01/BT-136/BT-141] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:AllowanceCharge/cbc:BaseAmount | cn:CreditNote/cac:CreditNoteLine/cac:AllowanceCharge/cbc:BaseAmount
func m118(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 65) && func() bool {
		p648, ok := d.Parent(node)
		return ok && ((ix.Code(p648) == 42) && func() bool {
			p649, ok := d.Parent(p648)
			return ok && ((ix.Code(p649) == 8) && func() bool { p650, ok := d.Parent(p649); return ok && (ix.Code(p650) == 1) }())
		}())
	}()) || ((ix.Code(node) == 65) && func() bool {
		p651, ok := d.Parent(node)
		return ok && ((ix.Code(p651) == 42) && func() bool {
			p652, ok := d.Parent(p651)
			return ok && ((ix.Code(p652) == 9) && func() bool { p653, ok := d.Parent(p652); return ok && (ix.Code(p653) == 2) }())
		}())
	}())
}

func r118(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-137_BT-142] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-137_BT-142", Flag: "warning", Message: "[BR-FR-DEC-01/BT-137/BT-142] : Le montant « {.} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cbc:InvoicedQuantity | cn:CreditNote/cac:CreditNoteLine/cbc:CreditedQuantity
func m119(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 73) && func() bool {
		p654, ok := d.Parent(node)
		return ok && ((ix.Code(p654) == 8) && func() bool { p655, ok := d.Parent(p654); return ok && (ix.Code(p655) == 1) }())
	}()) || ((ix.Code(node) == 74) && func() bool {
		p656, ok := d.Parent(node)
		return ok && ((ix.Code(p656) == 9) && func() bool { p657, ok := d.Parent(p656); return ok && (ix.Code(p657) == 2) }())
	}())
}

func r119(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $quantity := normalize-space(.)
	v_quantity := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_quantity
	// [BR-FR-DEC-02_BT-129] custom:is-valid-decimal-19-4($quantity)
	if !(fn_custom_is_valid_decimal_19_4(d, ix, g, v_quantity)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-02_BT-129", Flag: "warning", Message: "[BR-FR-DEC-02/BT-129] : La quantité « {$quantity} » est invalide. Elle doit : - être un nombre avec au plus 4 décimales (séparateur « . »), - contenir au maximum 19 caractères (hors séparateur), - et peut commencer par un signe « - ». Veuillez corriger cette quantité pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine | cn:CreditNote/cac:CreditNoteLine
func m120(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool { p658, ok := d.Parent(node); return ok && (ix.Code(p658) == 1) }()) || ((ix.Code(node) == 9) && func() bool { p659, ok := d.Parent(node); return ok && (ix.Code(p659) == 2) }())
}

func r120(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $quantity := normalize-space(cac:Price/cbc:BaseQuantity)
	v_quantity := rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 75), func(n660 rt.Node) iter.Seq[rt.Node] { return ix.Children(n660, 76) })))
	_ = v_quantity
	// [BR-FR-DEC-02_BT-149] not($quantity) or custom:is-valid-decimal-19-4($quantity)
	if !(!(v_quantity != "") || fn_custom_is_valid_decimal_19_4(d, ix, g, v_quantity)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-02_BT-149", Flag: "warning", Message: "[BR-FR-DEC-02/BT-149] : La quantité de base du prix « {$quantity} » est invalide. Elle doit : - être un nombre avec au plus 4 décimales (séparateur « . »), - contenir au maximum 19 caractères (hors séparateur), - et peut commencer par un signe « - ». Veuillez corriger cette quantité pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine | cn:CreditNote/cac:CreditNoteLine
func m121(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool { p661, ok := d.Parent(node); return ok && (ix.Code(p661) == 1) }()) || ((ix.Code(node) == 9) && func() bool { p662, ok := d.Parent(node); return ok && (ix.Code(p662) == 2) }())
}

func r121(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(cac:Price/cbc:PriceAmount)
	v_amount := rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 75), func(n663 rt.Node) iter.Seq[rt.Node] { return ix.Children(n663, 77) })))
	_ = v_amount
	// [BR-FR-DEC-03_BT-146] not($amount) or (custom:isSpecialContractBD(/ubl:Invoice|/cn:CreditNote) and custom:is-valid-decimal-19-6($amount)) or (not(custom:isSpecialContractBD(/ubl:Invoice|/cn:CreditNote)) and custom:is-valid-decimal-19-6-positive($amount))
	if !((!(v_amount != "") || (fn_custom_isSpecialContractBD(d, ix, g, rt.Chain(g.h0(), g.h1())) && fn_custom_is_valid_decimal_19_6(d, ix, g, v_amount))) || (!fn_custom_isSpecialContractBD(d, ix, g, rt.Chain(g.h0(), g.h1())) && fn_custom_is_valid_decimal_19_6_positive(d, ix, g, v_amount))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-03_BT-146", Flag: "warning", Message: "[BR-FR-DEC-03/BT-146] : Le montant « {$amount} » est invalide. Il doit : - être un nombre strictement positif (sans signe « - »), - comporter au plus 6 décimales (séparateur « . »), - contenir au maximum 19 caractères (hors séparateur). Veuillez corriger ce montant pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:Price/cac:AllowanceCharge | cn:CreditNote/cac:CreditNoteLine/cac:Price/cac:AllowanceCharge
func m122(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 42) && func() bool {
		p664, ok := d.Parent(node)
		return ok && ((ix.Code(p664) == 75) && func() bool {
			p665, ok := d.Parent(p664)
			return ok && ((ix.Code(p665) == 8) && func() bool { p666, ok := d.Parent(p665); return ok && (ix.Code(p666) == 1) }())
		}())
	}()) || ((ix.Code(node) == 42) && func() bool {
		p667, ok := d.Parent(node)
		return ok && ((ix.Code(p667) == 75) && func() bool {
			p668, ok := d.Parent(p667)
			return ok && ((ix.Code(p668) == 9) && func() bool { p669, ok := d.Parent(p668); return ok && (ix.Code(p669) == 2) }())
		}())
	}())
}

func r122(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(cbc:Amount)
	v_amount := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 66)))
	_ = v_amount
	// [BR-FR-DEC-03_BT-147] not($amount) or (custom:isSpecialContractBD(/ubl:Invoice|/cn:CreditNote) and custom:is-valid-decimal-19-6($amount)) or (not(custom:isSpecialContractBD(/ubl:Invoice|/cn:CreditNote)) and custom:is-valid-decimal-19-6-positive($amount))
	if !((!(v_amount != "") || (fn_custom_isSpecialContractBD(d, ix, g, rt.Chain(g.h0(), g.h1())) && fn_custom_is_valid_decimal_19_6(d, ix, g, v_amount))) || (!fn_custom_isSpecialContractBD(d, ix, g, rt.Chain(g.h0(), g.h1())) && fn_custom_is_valid_decimal_19_6_positive(d, ix, g, v_amount))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-03_BT-147", Flag: "warning", Message: "[BR-FR-DEC-03/BT-147] : Le montant « {$amount} » est invalide. Il doit : - être un nombre strictement positif (sans signe « - »), - comporter au plus 6 décimales (séparateur « . »), - contenir au maximum 19 caractères (hors séparateur). Veuillez corriger ce montant pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine/cac:Price/cac:AllowanceCharge/cbc:BaseAmount | cn:CreditNote/cac:CreditNoteLine/cac:Price/cac:AllowanceCharge/cbc:BaseAmount
func m123(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 65) && func() bool {
		p670, ok := d.Parent(node)
		return ok && ((ix.Code(p670) == 42) && func() bool {
			p671, ok := d.Parent(p670)
			return ok && ((ix.Code(p671) == 75) && func() bool {
				p672, ok := d.Parent(p671)
				return ok && ((ix.Code(p672) == 8) && func() bool { p673, ok := d.Parent(p672); return ok && (ix.Code(p673) == 1) }())
			}())
		}())
	}()) || ((ix.Code(node) == 65) && func() bool {
		p674, ok := d.Parent(node)
		return ok && ((ix.Code(p674) == 42) && func() bool {
			p675, ok := d.Parent(p674)
			return ok && ((ix.Code(p675) == 75) && func() bool {
				p676, ok := d.Parent(p675)
				return ok && ((ix.Code(p676) == 9) && func() bool { p677, ok := d.Parent(p676); return ok && (ix.Code(p677) == 2) }())
			}())
		}())
	}())
}

func r123(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-03_BT-148] not($amount) or (custom:isSpecialContractBD(/ubl:Invoice|/cn:CreditNote) and custom:is-valid-decimal-19-6($amount)) or (not(custom:isSpecialContractBD(/ubl:Invoice|/cn:CreditNote)) and custom:is-valid-decimal-19-6-positive($amount))
	if !((!(v_amount != "") || (fn_custom_isSpecialContractBD(d, ix, g, rt.Chain(g.h0(), g.h1())) && fn_custom_is_valid_decimal_19_6(d, ix, g, v_amount))) || (!fn_custom_isSpecialContractBD(d, ix, g, rt.Chain(g.h0(), g.h1())) && fn_custom_is_valid_decimal_19_6_positive(d, ix, g, v_amount))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-03_BT-148", Flag: "warning", Message: "[BR-FR-DEC-03/BT-148] : Le montant « {$amount} » est invalide. Il doit : - être un nombre strictement positif (sans signe « - »), - comporter au plus 6 décimales (séparateur « . »), - contenir au maximum 19 caractères (hors séparateur). Veuillez corriger ce montant pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge/cac:TaxCategory/cbc:Percent
func m124(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 46) && func() bool {
		p678, ok := d.Parent(node)
		return ok && ((ix.Code(p678) == 41) && func() bool { p679, ok := d.Parent(p678); return ok && (ix.Code(p679) == 42) }())
	}())
}

func r124(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := normalize-space(.)
	v_rate := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_rate
	// [BR-FR-DEC-04_BT-96_BT-103] custom:is-valid-percent-4-2-positive($rate)
	if !(fn_custom_is_valid_percent_4_2_positive(d, ix, g, v_rate)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-04_BT-96_BT-103", Flag: "warning", Message: "[BR-FR-DEC-04/BT-96 ou BT-103] : Le taux de TVA « {$rate} » est invalide. Il doit : - être un nombre strictement positif (sans signe « - »), - comporter au plus 2 décimales (séparateur « . »), - contenir au maximum 4 caractères (hors séparateur). Veuillez corriger ce taux pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cbc:Percent
func m125(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 46) && func() bool {
		p680, ok := d.Parent(node)
		return ok && ((ix.Code(p680) == 41) && func() bool {
			p681, ok := d.Parent(p680)
			return ok && ((ix.Code(p681) == 43) && func() bool { p682, ok := d.Parent(p681); return ok && (ix.Code(p682) == 44) }())
		}())
	}())
}

func r125(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := normalize-space(.)
	v_rate := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_rate
	// [BR-FR-DEC-04_BT-119] custom:is-valid-percent-4-2-positive($rate)
	if !(fn_custom_is_valid_percent_4_2_positive(d, ix, g, v_rate)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-04_BT-119", Flag: "warning", Message: "[BR-FR-DEC-04/BT-119] : Le taux de TVA « {$rate} » est invalide. Il doit : - être un nombre strictement positif (sans signe « - »), - comporter au plus 2 décimales (séparateur « . »), - contenir au maximum 4 caractères (hors séparateur). Veuillez corriger ce taux pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : cac:Item/cac:ClassifiedTaxCategory/cbc:Percent
func m126(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 46) && func() bool {
		p683, ok := d.Parent(node)
		return ok && ((ix.Code(p683) == 45) && func() bool { p684, ok := d.Parent(p683); return ok && (ix.Code(p684) == 10) }())
	}())
}

func r126(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := normalize-space(.)
	v_rate := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_rate
	// [BR-FR-DEC-04_BT-152] custom:is-valid-percent-4-2-positive($rate)
	if !(fn_custom_is_valid_percent_4_2_positive(d, ix, g, v_rate)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-04_BT-152", Flag: "warning", Message: "[BR-FR-DEC-04/BT-152] : Le taux de TVA « {$rate} » est invalide. Il doit : - être un nombre strictement positif (sans signe « - »), - comporter au plus 2 décimales (séparateur « . »), - contenir au maximum 4 caractères (hors séparateur). Veuillez corriger ce taux pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine|cac:CreditNoteLine
func m127(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 8) || (ix.Code(node) == 9)
}

func r127(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-01_EXT-FR-FE-163] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote)) or (exists(cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID]) and (normalize-space(cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID]/cac:InvoiceDocumentReference/cbc:DocumentStatusCode) != ''))
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || (rt.Exists(rt.Filter(ix.Children(c0, 12), func(p685 rt.Node) bool {
		return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p685, 13), func(n686 rt.Node) iter.Seq[rt.Node] { return ix.Children(n686, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq)
	})) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(c0, 12), func(p687 rt.Node) bool {
		return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p687, 13), func(n688 rt.Node) iter.Seq[rt.Node] { return ix.Children(n688, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq)
	}), func(n689 rt.Node) iter.Seq[rt.Node] { return ix.Children(n689, 13) }), func(n690 rt.Node) iter.Seq[rt.Node] { return ix.Children(n690, 14) }))), "", rt.Ne))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-01_EXT-FR-FE-163", Flag: "fatal", Message: "[BR-FR-MV-01/EXT-FR-FE-163] : Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, chaque ligne (BG-25) doit contenir un sous-type de ligne EXT-FR-FE-163. Cadre de facturation \"{../cbc:ProfileID}\", ligne \"{cbc:ID}\". Numéro de facture : ligne \"{$invoiceID}\", Présence Bloc BillingReference avec num Fact (true / false) : \"{exists(cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID])}\". Veuillez vérifier que le sous-type est renseigné pour toutes les lignes.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice|/cn:CreditNote
func m128(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || ((ix.Code(node) == 2) && func() bool { p691, ok := d.Parent(node); return ok && (p691 == 0) }())
}

func r128(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-02_EXT-FR-FE-163] not(custom:isSpecialContractMV(/ubl:Invoice|/cn:CreditNote))          or (count((cac:InvoiceLine|cac:CreditNoteLine)/cac:BillingReference[(cac:InvoiceDocumentReference/cbc:ID = $invoiceID) and (cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP') and not(cac:BillingReferenceLine/cbc:ID)]) >= 1)
	if !(!fn_custom_isSpecialContractMV(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.CmpNum(rt.Count(rt.FlatMap(rt.Chain(ix.Children(c0, 8), ix.Children(c0, 9)), func(n692 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n692, 12), func(p693 rt.Node) bool {
			return ((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p693, 13), func(n694 rt.Node) iter.Seq[rt.Node] { return ix.Children(n694, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p693, 13), func(n695 rt.Node) iter.Seq[rt.Node] { return ix.Children(n695, 14) })), "GROUP", rt.Eq)) && !rt.Exists(rt.FlatMap(ix.Children(p693, 15), func(n696 rt.Node) iter.Seq[rt.Node] { return ix.Children(n696, 3) })))
		})
	})), rt.DecInt(1), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-02_EXT-FR-FE-163", Flag: "fatal", Message: "[BR-FR-MV-02/EXT-FR-FE-163] :,Lorsque le cadre de facturation (BT-23) est S8, B8 ou M8, la facture doit contenir au moins une ligne (BG-25) avec le sous-type de ligne EXT-FR-FE-163 égal à \"GROUP\" et sans identifiant de ligne parent EXT-FR-FE-162. Veuillez vérifier que cette ligne est présente.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice|/cn:CreditNote
func m129(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || ((ix.Code(node) == 2) && func() bool { p697, ok := d.Parent(node); return ok && (p697 == 0) }())
}

func r129(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-BD-02_EXT-FR-FE-163] not(custom:isSpecialContractBD(/ubl:Invoice|/cn:CreditNote))          or (count((cac:InvoiceLine|cac:CreditNoteLine)/cac:BillingReference[(cac:InvoiceDocumentReference/cbc:ID = $invoiceID) and (cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP') and not(cac:BillingReferenceLine/cbc:ID)]) = 2)
	if !(!fn_custom_isSpecialContractBD(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.CmpNum(rt.Count(rt.FlatMap(rt.Chain(ix.Children(c0, 8), ix.Children(c0, 9)), func(n698 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n698, 12), func(p699 rt.Node) bool {
			return ((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p699, 13), func(n700 rt.Node) iter.Seq[rt.Node] { return ix.Children(n700, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p699, 13), func(n701 rt.Node) iter.Seq[rt.Node] { return ix.Children(n701, 14) })), "GROUP", rt.Eq)) && !rt.Exists(rt.FlatMap(ix.Children(p699, 15), func(n702 rt.Node) iter.Seq[rt.Node] { return ix.Children(n702, 3) })))
		})
	})), rt.DecInt(2), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-BD-02_EXT-FR-FE-163", Flag: "fatal", Message: "BR-FR-BD-02/EXT-FR-FE-163 : Lorsque le cadre de facturation (BT-23) est S9, B9 ou M9, la facture doit contenir exactement deux ligne (BG-25) avec le sous-type de ligne (ram:LineStatusReasonCode) égal à \"GROUP\" et sans identifiant de ligne parent (ram:ParentLineID). Veuillez vérifier que cette ligne est présente.", Location: d.Location(c0)})
	}
	// [BR-FR-BD-02_BT-30] not(custom:isSpecialContractBD(/ubl:Invoice|/cn:CreditNote)) or (count((cac:InvoiceLine|cac:CreditNoteLine)/cac:BillingReference[(cac:InvoiceDocumentReference/cbc:ID = $invoiceID) and (cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP') and not(cac:BillingReferenceLine/cbc:ID)          and ../cac:Item/cac:ManufacturerParty/cac:PartyLegalEntity/cbc:CompanyID = ../../cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID]) = 1)
	if !(!fn_custom_isSpecialContractBD(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.CmpNum(rt.Count(rt.FlatMap(rt.Chain(ix.Children(c0, 8), ix.Children(c0, 9)), func(n703 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n703, 12), func(p704 rt.Node) bool {
			return (((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p704, 13), func(n705 rt.Node) iter.Seq[rt.Node] { return ix.Children(n705, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p704, 13), func(n706 rt.Node) iter.Seq[rt.Node] { return ix.Children(n706, 14) })), "GROUP", rt.Eq)) && !rt.Exists(rt.FlatMap(ix.Children(p704, 15), func(n707 rt.Node) iter.Seq[rt.Node] { return ix.Children(n707, 3) }))) && rt.AnyStr2(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(p704), func(n708 rt.Node) iter.Seq[rt.Node] { return ix.Children(n708, 10) }), func(n709 rt.Node) iter.Seq[rt.Node] { return ix.Children(n709, 11) }), func(n710 rt.Node) iter.Seq[rt.Node] { return ix.Children(n710, 6) }), func(n711 rt.Node) iter.Seq[rt.Node] { return ix.Children(n711, 7) })), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(p704), func(n712 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n712) }), func(n713 rt.Node) iter.Seq[rt.Node] { return ix.Children(n713, 4) }), func(n714 rt.Node) iter.Seq[rt.Node] { return ix.Children(n714, 5) }), func(n715 rt.Node) iter.Seq[rt.Node] { return ix.Children(n715, 6) }), func(n716 rt.Node) iter.Seq[rt.Node] { return ix.Children(n716, 7) })), rt.Eq))
		})
	})), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-BD-02_BT-30", Flag: "fatal", Message: "invoiceID : {$invoiceID} BR-FR-BD-02/BT-30 : Lorsque le cadre de facturation (BT-23) est S9, B9 ou M9, la facture doit contenir exactement deux ligne (BG-25) avec le sous-type de ligne (ram:LineStatusReasonCode) égal à \"GROUP\" et sans identifiant de ligne parent (ram:ParentLineID), pour lesquelles l'une a pour ID legal Vendeur à la ligne (EXT-FR-FE-167) l'ID légal du VENDEUR (BT-30). Veuillez vérifier qu'il y a une ligne GROUP avec ID Vendeur de ligne = ID VENDEUR (BT-30).", Location: d.Location(c0)})
	}
	// [BR-FR-BD-02_BT-47] not(custom:isSpecialContractBD(/ubl:Invoice|/cn:CreditNote)) or (count((cac:InvoiceLine|cac:CreditNoteLine)/cac:BillingReference[(cac:InvoiceDocumentReference/cbc:ID = $invoiceID) and (cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP') and not(cac:BillingReferenceLine/cbc:ID)          and ../cac:Item/cac:ManufacturerParty/cac:PartyLegalEntity/cbc:CompanyID = ../../cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID]) = 1)
	if !(!fn_custom_isSpecialContractBD(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.CmpNum(rt.Count(rt.FlatMap(rt.Chain(ix.Children(c0, 8), ix.Children(c0, 9)), func(n717 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n717, 12), func(p718 rt.Node) bool {
			return (((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p718, 13), func(n719 rt.Node) iter.Seq[rt.Node] { return ix.Children(n719, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p718, 13), func(n720 rt.Node) iter.Seq[rt.Node] { return ix.Children(n720, 14) })), "GROUP", rt.Eq)) && !rt.Exists(rt.FlatMap(ix.Children(p718, 15), func(n721 rt.Node) iter.Seq[rt.Node] { return ix.Children(n721, 3) }))) && rt.AnyStr2(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(p718), func(n722 rt.Node) iter.Seq[rt.Node] { return ix.Children(n722, 10) }), func(n723 rt.Node) iter.Seq[rt.Node] { return ix.Children(n723, 11) }), func(n724 rt.Node) iter.Seq[rt.Node] { return ix.Children(n724, 6) }), func(n725 rt.Node) iter.Seq[rt.Node] { return ix.Children(n725, 7) })), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(p718), func(n726 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n726) }), func(n727 rt.Node) iter.Seq[rt.Node] { return ix.Children(n727, 31) }), func(n728 rt.Node) iter.Seq[rt.Node] { return ix.Children(n728, 5) }), func(n729 rt.Node) iter.Seq[rt.Node] { return ix.Children(n729, 6) }), func(n730 rt.Node) iter.Seq[rt.Node] { return ix.Children(n730, 7) })), rt.Eq))
		})
	})), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-BD-02_BT-47", Flag: "fatal", Message: "invoiceID : {$invoiceID} BR-FR-BD-02/BT-47 : Lorsque le cadre de facturation (BT-23) est S9, B9 ou M9, la facture doit contenir exactement deux ligne (BG-25) avec le sous-type de ligne (ram:LineStatusReasonCode) égal à \"GROUP\" et sans identifiant de ligne parent (ram:ParentLineID), pour lesquelles l'une a pour ID légale de Vendeur à la ligne (EXT-FR-FE-167) l'ID légal de l'ACHETEUR (BT-47). Veuillez vérifier qu'il y a une ligne GROUP avec ID Vendeur de ligne = ID ACHETEUR (BT-47).", Location: d.Location(c0)})
	}
}

// contexte : (ubl:Invoice/cac:InvoiceLine|cn:CreditNote/cac:CreditNoteLine)/cac:BillingReference[(cac:InvoiceDocumentReference/cbc:ID = $invoiceID) and (cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP') and not(cac:BillingReferenceLine/cbc:ID)]
func m130(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && ((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n731 rt.Node) iter.Seq[rt.Node] { return ix.Children(n731, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n732 rt.Node) iter.Seq[rt.Node] { return ix.Children(n732, 14) })), "GROUP", rt.Eq)) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n733 rt.Node) iter.Seq[rt.Node] { return ix.Children(n733, 3) }))) && func() bool {
		p734, ok := d.Parent(node)
		return ok && ((ix.Code(p734) == 8) && func() bool { p735, ok := d.Parent(p734); return ok && (ix.Code(p735) == 1) }())
	}()) || ((ix.Code(node) == 12) && ((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n736 rt.Node) iter.Seq[rt.Node] { return ix.Children(n736, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n737 rt.Node) iter.Seq[rt.Node] { return ix.Children(n737, 14) })), "GROUP", rt.Eq)) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n738 rt.Node) iter.Seq[rt.Node] { return ix.Children(n738, 3) }))) && func() bool {
		p739, ok := d.Parent(node)
		return ok && ((ix.Code(p739) == 9) && func() bool { p740, ok := d.Parent(p739); return ok && (ix.Code(p740) == 2) }())
	}())
}

func r130(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $invcurrency := ../../cbc:DocumentCurrencyCode
	v_invcurrency := rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n741 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n741) }), func(n742 rt.Node) iter.Seq[rt.Node] { return ix.Children(n742, 60) })
	_ = v_invcurrency
	// $acccurrency := ../..//cbc:TaxCurrencyCode
	v_acccurrency := rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n743 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n743) }), func(n744 rt.Node) iter.Seq[rt.Node] { return ix.Descendants(n744, 61) })
	_ = v_acccurrency
	// [BR-FR-MV-03_EXT-FR-FE-164] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote)) or (normalize-space(../cac:Item/cac:ManufacturerParty/cac:PartyLegalEntity/cbc:RegistrationName) != '')
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n745 rt.Node) iter.Seq[rt.Node] { return ix.Children(n745, 10) }), func(n746 rt.Node) iter.Seq[rt.Node] { return ix.Children(n746, 11) }), func(n747 rt.Node) iter.Seq[rt.Node] { return ix.Children(n747, 6) }), func(n748 rt.Node) iter.Seq[rt.Node] { return ix.Children(n748, 78) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_EXT-FR-FE-164", Flag: "fatal", Message: "[BR-FR-MV-03/EXT-FR-FE-164] : Ligne : {../cbc:ID} : Valeur actuelle : \"{../cac:Item/cac:ManufacturerParty/cac:PartyLegalEntity/cbc:RegistrationName}\". Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9 et que la ligne est de type GROUP sans parent, le nom du vendeur (EXT-FR-FE-164) doit être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-MV-03_EXT-FR-FE-167] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote)) or (normalize-space(../cac:Item/cac:ManufacturerParty/cac:PartyLegalEntity/cbc:CompanyID) != '')
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n749 rt.Node) iter.Seq[rt.Node] { return ix.Children(n749, 10) }), func(n750 rt.Node) iter.Seq[rt.Node] { return ix.Children(n750, 11) }), func(n751 rt.Node) iter.Seq[rt.Node] { return ix.Children(n751, 6) }), func(n752 rt.Node) iter.Seq[rt.Node] { return ix.Children(n752, 7) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_EXT-FR-FE-167", Flag: "fatal", Message: "[BR-FR-MV-03/EXT-FR-FE-167] : Ligne : {../cbc:ID} : Valeur actuelle : \"{../cac:Item/cac:ManufacturerParty/cac:PartyLegalEntity/cbc:CompanyID}\". Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9 et que la ligne est de type GROUP sans parent, l'identifiant du vendeur (EXT-FR-FE-167) doit être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-MV-03_EXT-FR-FE-177] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote)) or (normalize-space(..//cac:Item/cac:ManufacturerParty/cac:PostalAddress/cac:Country/cbc:IdentificationCode) != '')
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n753 rt.Node) iter.Seq[rt.Node] { return ix.Descendants(n753, 10) }), func(n754 rt.Node) iter.Seq[rt.Node] { return ix.Children(n754, 11) }), func(n755 rt.Node) iter.Seq[rt.Node] { return ix.Children(n755, 79) }), func(n756 rt.Node) iter.Seq[rt.Node] { return ix.Children(n756, 80) }), func(n757 rt.Node) iter.Seq[rt.Node] { return ix.Children(n757, 81) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_EXT-FR-FE-177", Flag: "fatal", Message: "[BR-FR-MV-03/EXT-FR-FE-177] : Ligne : {../cbc:ID} : Valeur actuelle : \"{..//cac:Item/cac:ManufacturerParty/cac:PostalAddress/cac:Country/cbc:IdentificationCode}'. Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9 et que la ligne est de type GROUP sans parent, le code pays du vendeur (EXT-FR-FE-177) doit être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-MV-03_EXT-FR-FE-181] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote)) or (normalize-space(../cac:TaxTotal/cbc:TaxAmount[@currencyID = $invcurrency]) != '')
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n758 rt.Node) iter.Seq[rt.Node] { return ix.Children(n758, 44) }), func(n759 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n759, 62), func(p760 rt.Node) bool {
			return rt.AnyStr2(d.AttrSeq(p760, "", "currencyID"), d.Strings(v_invcurrency), rt.Eq)
		})
	}))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_EXT-FR-FE-181", Flag: "fatal", Message: "[BR-FR-MV-03/EXT-FR-FE-181] : Ligne : {../cbc:ID}, Valeur actuelle : \"{../cac:TaxTotal/cbc:TaxAmount[@currencyID = $invcurrency]}\". Pour une ligne GROUP sans parent, le montant total avec TVA (EXT-FR-FE-181) doit être renseigné en devise de facture.", Location: d.Location(c0)})
	}
	// [BR-FR-MV-03_EXT-FR-FE-182] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote)) or not($acccurrency) or ($acccurrency != '' and normalize-space(../cac:TaxTotal/cbc:TaxAmount[@currencyID = $acccurrency]) != '')
	if !((!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || !rt.Exists(v_acccurrency)) || (rt.AnyStr(d.Strings(v_acccurrency), "", rt.Ne) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n761 rt.Node) iter.Seq[rt.Node] { return ix.Children(n761, 44) }), func(n762 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n762, 62), func(p763 rt.Node) bool {
			return rt.AnyStr2(d.AttrSeq(p763, "", "currencyID"), d.Strings(v_acccurrency), rt.Eq)
		})
	}))), "", rt.Ne))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_EXT-FR-FE-182", Flag: "fatal", Message: "[BR-FR-MV-03/EXT-FR-FE-182] : Ligne : {../cbc:ID}, Devise de comptabilité : \"{$acccurrency}\", TVA en ligne : \"{../cac:TaxTotal/cbc:TaxAmount[@currencyID = $acccurrency]}\". Pour une ligne GROUP sans parent, le montant total avec TVA (EXT-FR-FE-182) doit être renseigné en devise de comptabilisation (BT-6) si elle est renseignée.", Location: d.Location(c0)})
	}
	// [BR-FR-MV-03_BT-128_AFL] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote)) or (normalize-space(../cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AFL']) != '')
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n764 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n764, 16), func(p765 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p765, 17)), "130", rt.Eq) })
	}), func(n766 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n766, 3), func(p767 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p767, "", "schemeID"), "AFL", rt.Eq) })
	}))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_BT-128_AFL", Flag: "fatal", Message: "[BR-FR-MV-03/BT-128] : Pour une ligne GROUP sans parent, une valeur d'objet facturé (BT-128) avec identifiant de schéma (BT-128-1) = AFL doit être présente (numéroe de sous-facture) : Ligne : {../cbc:ID}", Location: d.Location(c0)})
	}
	// [BR-FR-MV-03_BT-128_AVV] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote))            or ((normalize-space(../cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AVV']) != '')            and not(../cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AVV'] = 'M8' or ../cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AVV'] = 'S8' or ../cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AVV'] = 'B8'))
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || (rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n768 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n768, 16), func(p769 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p769, 17)), "130", rt.Eq) })
	}), func(n770 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n770, 3), func(p771 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p771, "", "schemeID"), "AVV", rt.Eq) })
	}))), "", rt.Ne) && !((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n772 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n772, 16), func(p773 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p773, 17)), "130", rt.Eq) })
	}), func(n774 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n774, 3), func(p775 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p775, "", "schemeID"), "AVV", rt.Eq) })
	})), "M8", rt.Eq) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n776 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n776, 16), func(p777 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p777, 17)), "130", rt.Eq) })
	}), func(n778 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n778, 3), func(p779 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p779, "", "schemeID"), "AVV", rt.Eq) })
	})), "S8", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n780 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n780, 16), func(p781 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p781, 17)), "130", rt.Eq) })
	}), func(n782 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n782, 3), func(p783 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p783, "", "schemeID"), "AVV", rt.Eq) })
	})), "B8", rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_BT-128_AVV", Flag: "fatal", Message: "[BR-FR-MV-03/BT-128] : Pour une ligne GROUP sans parent, une valeur d'objet facturé (ram:IssuerAssignedID) avec identifiant de schéma (ram:ReferenceTypeCode) = AVV doit être présente et différente de S8, B8, M8 ou S9, B9, M9 : Ligne : {../cbc:ID}", Location: d.Location(c0)})
	}
}

// contexte : (ubl:Invoice/cac:InvoiceLine|cn:CreditNote/cac:CreditNoteLine)/cac:BillingReference[(cac:InvoiceDocumentReference/cbc:ID = $invoiceID)][(cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP') and not(cac:BillingReferenceLine/cbc:ID)]
func m131(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n784 rt.Node) iter.Seq[rt.Node] { return ix.Children(n784, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n785 rt.Node) iter.Seq[rt.Node] { return ix.Children(n785, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n786 rt.Node) iter.Seq[rt.Node] { return ix.Children(n786, 3) }))) && func() bool {
		p787, ok := d.Parent(node)
		return ok && ((ix.Code(p787) == 8) && func() bool { p788, ok := d.Parent(p787); return ok && (ix.Code(p788) == 1) }())
	}()) || ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n789 rt.Node) iter.Seq[rt.Node] { return ix.Children(n789, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n790 rt.Node) iter.Seq[rt.Node] { return ix.Children(n790, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n791 rt.Node) iter.Seq[rt.Node] { return ix.Children(n791, 3) }))) && func() bool {
		p792, ok := d.Parent(node)
		return ok && ((ix.Code(p792) == 9) && func() bool { p793, ok := d.Parent(p792); return ok && (ix.Code(p793) == 2) }())
	}())
}

func r131(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $grouplineID := normalize-space(../cbc:ID)
	v_grouplineID := rt.NormalizeSpace(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n794 rt.Node) iter.Seq[rt.Node] { return ix.Children(n794, 3) })))
	_ = v_grouplineID
	// $sumsubline := sum((../../cac:InvoiceLine| ../../cac:CreditNoteLine)[cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID  and cac:InvoiceDocumentReference/cbc:DocumentStatusCode != 'INFORMATION' and cac:BillingReferenceLine/cbc:ID = $grouplineID]]/cbc:LineExtensionAmount)
	v_sumsubline := d.SumNodes(rt.FlatMap(rt.Filter(rt.Chain(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n795 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n795) }), func(n796 rt.Node) iter.Seq[rt.Node] { return ix.Children(n796, 8) }), rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n797 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n797) }), func(n798 rt.Node) iter.Seq[rt.Node] { return ix.Children(n798, 9) })), func(p799 rt.Node) bool {
		return rt.Exists(rt.Filter(ix.Children(p799, 12), func(p800 rt.Node) bool {
			return ((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p800, 13), func(n801 rt.Node) iter.Seq[rt.Node] { return ix.Children(n801, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p800, 13), func(n802 rt.Node) iter.Seq[rt.Node] { return ix.Children(n802, 14) })), "INFORMATION", rt.Ne)) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p800, 15), func(n803 rt.Node) iter.Seq[rt.Node] { return ix.Children(n803, 3) })), v_grouplineID, rt.Eq))
		}))
	}), func(n804 rt.Node) iter.Seq[rt.Node] { return ix.Children(n804, 67) }))
	_ = v_sumsubline
	// $numberline := count((../../cac:InvoiceLine| ../../cac:CreditNoteLine)[cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID  and cac:InvoiceDocumentReference/cbc:DocumentStatusCode != 'INFORMATION' and cac:BillingReferenceLine/cbc:ID = $grouplineID]]/cbc:LineExtensionAmount)
	v_numberline := rt.Count(rt.FlatMap(rt.Filter(rt.Chain(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n805 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n805) }), func(n806 rt.Node) iter.Seq[rt.Node] { return ix.Children(n806, 8) }), rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n807 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n807) }), func(n808 rt.Node) iter.Seq[rt.Node] { return ix.Children(n808, 9) })), func(p809 rt.Node) bool {
		return rt.Exists(rt.Filter(ix.Children(p809, 12), func(p810 rt.Node) bool {
			return ((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p810, 13), func(n811 rt.Node) iter.Seq[rt.Node] { return ix.Children(n811, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p810, 13), func(n812 rt.Node) iter.Seq[rt.Node] { return ix.Children(n812, 14) })), "INFORMATION", rt.Ne)) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p810, 15), func(n813 rt.Node) iter.Seq[rt.Node] { return ix.Children(n813, 3) })), v_grouplineID, rt.Eq))
		}))
	}), func(n814 rt.Node) iter.Seq[rt.Node] { return ix.Children(n814, 67) }))
	_ = v_numberline
	// [BR-FR-MV-05_EXT-FR-FE-BG-12] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote))          or (abs(xs:decimal(../cbc:LineExtensionAmount) - $sumsubline) <= 0.01 * $numberline)
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.CmpNum(rt.Abs(rt.Sub(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n815 rt.Node) iter.Seq[rt.Node] { return ix.Children(n815, 67) })), v_sumsubline)), rt.Mul(rt.DecLit(1, 2), v_numberline), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-05_EXT-FR-FE-BG-12", Flag: "fatal", Message: "[BR-FR-MV-05/EXT-FR-FE-BG-12] : Num Fact : {$invoiceID} - Ligne GROUP : {$grouplineID}, Somme Sous lignes : {$sumsubline}, Nbre sous-lignes: {$numberline}. Valeur actuelle : \"{../cbc:LineExtensionAmount}\". Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, le total HT (ram:LineTotalAmount) de la ligne GROUP doit être égal (tolérance ±0,01 * nombre de sous-lignes) à la somme des totaux HT des lignes enfants dont le ParentLineID correspond à l'identifiant de la ligne GROUP (ram:LineID).", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine|cn:CreditNote/cac:CreditNoteLine
func m132(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool { p816, ok := d.Parent(node); return ok && (ix.Code(p816) == 1) }()) || ((ix.Code(node) == 9) && func() bool { p817, ok := d.Parent(node); return ok && (ix.Code(p817) == 2) }())
}

func r132(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $parentlineID := cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID]/cac:BillingReferenceLine/cbc:ID
	v_parentlineID := rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(c0, 12), func(p818 rt.Node) bool {
		return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p818, 13), func(n819 rt.Node) iter.Seq[rt.Node] { return ix.Children(n819, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq)
	}), func(n820 rt.Node) iter.Seq[rt.Node] { return ix.Children(n820, 15) }), func(n821 rt.Node) iter.Seq[rt.Node] { return ix.Children(n821, 3) })
	_ = v_parentlineID
	// $legalID := normalize-space(cac:Item/cac:ManufacturerParty/cac:PartyLegalEntity/cbc:CompanyID)
	v_legalID := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 10), func(n822 rt.Node) iter.Seq[rt.Node] { return ix.Children(n822, 11) }), func(n823 rt.Node) iter.Seq[rt.Node] { return ix.Children(n823, 6) }), func(n824 rt.Node) iter.Seq[rt.Node] { return ix.Children(n824, 7) })))
	_ = v_legalID
	// $legalIDParent := normalize-space((../cac:InvoiceLine| ../cac:CreditNoteLine)[cbc:ID = $parentlineID]/cac:Item/cac:ManufacturerParty/cac:PartyLegalEntity/cbc:CompanyID)
	v_legalIDParent := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(rt.Chain(rt.FlatMap(d.ParentSeq(c0), func(n825 rt.Node) iter.Seq[rt.Node] { return ix.Children(n825, 8) }), rt.FlatMap(d.ParentSeq(c0), func(n826 rt.Node) iter.Seq[rt.Node] { return ix.Children(n826, 9) })), func(p827 rt.Node) bool {
		return rt.AnyStr2(d.Strings(ix.Children(p827, 3)), d.Strings(v_parentlineID), rt.Eq)
	}), func(n828 rt.Node) iter.Seq[rt.Node] { return ix.Children(n828, 10) }), func(n829 rt.Node) iter.Seq[rt.Node] { return ix.Children(n829, 11) }), func(n830 rt.Node) iter.Seq[rt.Node] { return ix.Children(n830, 6) }), func(n831 rt.Node) iter.Seq[rt.Node] { return ix.Children(n831, 7) })))
	_ = v_legalIDParent
	// [BR-FR-MV-06_EXT-FR-FE-167] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote))          or ($legalID != '' and (not($parentlineID) or $legalID = $legalIDParent))
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || (rt.CmpStr(v_legalID, "", rt.Ne) && (!rt.Exists(v_parentlineID) || rt.CmpStr(v_legalID, v_legalIDParent, rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-06_EXT-FR-FE-167", Flag: "fatal", Message: "[BR-FR-MV-06/EXT-FR-FE-167] : IDligne {cbc:ID}, ID parent ligne {$parentlineID}, legalID : {$legalID}, ParentlegalID : {$legalIDParent}. Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, chaque ligne (BG-25) doit contenir un identifiant légal de vendeur (ram:ID). Si la ligne a un identifiant de ligne parent (ram:ParentLineID), cet identifiant doit être identique à celui de la ligne parent.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cac:InvoiceLine|cn:CreditNote/cac:CreditNoteLine
func m133(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool { p832, ok := d.Parent(node); return ok && (ix.Code(p832) == 1) }()) || ((ix.Code(node) == 9) && func() bool { p833, ok := d.Parent(node); return ok && (ix.Code(p833) == 2) }())
}

func r133(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $parentlineID := cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID]/cac:BillingReferenceLine/cbc:ID
	v_parentlineID := rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(c0, 12), func(p834 rt.Node) bool {
		return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p834, 13), func(n835 rt.Node) iter.Seq[rt.Node] { return ix.Children(n835, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq)
	}), func(n836 rt.Node) iter.Seq[rt.Node] { return ix.Children(n836, 15) }), func(n837 rt.Node) iter.Seq[rt.Node] { return ix.Children(n837, 3) })
	_ = v_parentlineID
	// $numfact := normalize-space(cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AFL'])
	v_numfact := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.Filter(ix.Children(c0, 16), func(p838 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p838, 17)), "130", rt.Eq) }), func(n839 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n839, 3), func(p840 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p840, "", "schemeID"), "AFL", rt.Eq) })
	})))
	_ = v_numfact
	// $numfactparent := normalize-space((../cac:InvoiceLine| ../cac:CreditNoteLine)[cbc:ID = $parentlineID]/cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AFL'])
	v_numfactparent := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.Filter(rt.Chain(rt.FlatMap(d.ParentSeq(c0), func(n841 rt.Node) iter.Seq[rt.Node] { return ix.Children(n841, 8) }), rt.FlatMap(d.ParentSeq(c0), func(n842 rt.Node) iter.Seq[rt.Node] { return ix.Children(n842, 9) })), func(p843 rt.Node) bool {
		return rt.AnyStr2(d.Strings(ix.Children(p843, 3)), d.Strings(v_parentlineID), rt.Eq)
	}), func(n844 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n844, 16), func(p845 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p845, 17)), "130", rt.Eq) })
	}), func(n846 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n846, 3), func(p847 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p847, "", "schemeID"), "AFL", rt.Eq) })
	})))
	_ = v_numfactparent
	// [BR-FR-MV-07_BT-128] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote))          or ($numfact != '' and (not($parentlineID) or $numfact = $numfactparent))
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || (rt.CmpStr(v_numfact, "", rt.Ne) && (!rt.Exists(v_parentlineID) || rt.CmpStr(v_numfact, v_numfactparent, rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-07_BT-128", Flag: "fatal", Message: "[BR-FR-MV-07/BT-128] : IDligne {cbc:ID}, ID parent ligne {$parentlineID}, numfact en ligne {$numfact}, numfact ligne parent : {$numfactparent}. Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, chaque ligne (BG-25) doit contenir un numéro de facture codifié AFL (BT-128). Si la ligne a un identifiant de ligne parent (EXT-FR-FE-162), ce numéro doit être identique à celui de la ligne parent.", Location: d.Location(c0)})
	}
}

// contexte : (ubl:Invoice/cac:InvoiceLine|cn:CreditNote/cac:CreditNoteLine)[cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID]/cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'DETAIL']
func m134(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(node, 12), func(p848 rt.Node) bool {
		return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p848, 13), func(n849 rt.Node) iter.Seq[rt.Node] { return ix.Children(n849, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq)
	}), func(n850 rt.Node) iter.Seq[rt.Node] { return ix.Children(n850, 13) }), func(n851 rt.Node) iter.Seq[rt.Node] { return ix.Children(n851, 14) })), "DETAIL", rt.Eq) && func() bool { p852, ok := d.Parent(node); return ok && (ix.Code(p852) == 1) }()) || ((ix.Code(node) == 9) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(node, 12), func(p853 rt.Node) bool {
		return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p853, 13), func(n854 rt.Node) iter.Seq[rt.Node] { return ix.Children(n854, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq)
	}), func(n855 rt.Node) iter.Seq[rt.Node] { return ix.Children(n855, 13) }), func(n856 rt.Node) iter.Seq[rt.Node] { return ix.Children(n856, 14) })), "DETAIL", rt.Eq) && func() bool { p857, ok := d.Parent(node); return ok && (ix.Code(p857) == 2) }())
}

func r134(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $numfact := normalize-space(cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AFL'])
	v_numfact := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.Filter(ix.Children(c0, 16), func(p858 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p858, 17)), "130", rt.Eq) }), func(n859 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n859, 3), func(p860 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p860, "", "schemeID"), "AFL", rt.Eq) })
	})))
	_ = v_numfact
	// [BR-FR-MV-08_BT-128] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote))         or (normalize-space(cac:Item/cac:ClassifiedTaxCategory/cbc:TaxExemptionReason) != '' and $numfact != '' and starts-with(cac:Item/cac:ClassifiedTaxCategory/cbc:TaxExemptionReason, concat('#', $numfact, '#')))
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || ((rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 10), func(n861 rt.Node) iter.Seq[rt.Node] { return ix.Children(n861, 45) }), func(n862 rt.Node) iter.Seq[rt.Node] { return ix.Children(n862, 82) }))), "", rt.Ne) && rt.CmpStr(v_numfact, "", rt.Ne)) && strings.HasPrefix(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 10), func(n863 rt.Node) iter.Seq[rt.Node] { return ix.Children(n863, 45) }), func(n864 rt.Node) iter.Seq[rt.Node] { return ix.Children(n864, 82) })), ("#"+v_numfact+"#")))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-08_BT-128", Flag: "fatal", Message: "[BR-FR-MV-08/BT-128] : IDligne {cbc:ID}, Raison exemption : {cac:Item/cac:ClassifiedTaxCategory/cbc:TaxExemptionReason} - Num fact ligne: {$numfact}. Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, chaque ligne (BG-25) doit contenir une raison d'exemption TVA en texte commençant par le numéro de sous-facture en ligne entre #.", Location: d.Location(c0)})
	}
}

// contexte : (ubl:Invoice/cac:InvoiceLine|cn:CreditNote/cac:CreditNoteLine)/cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID][(cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP') and not(cac:BillingReferenceLine/cbc:ID)]
func m135(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n865 rt.Node) iter.Seq[rt.Node] { return ix.Children(n865, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n866 rt.Node) iter.Seq[rt.Node] { return ix.Children(n866, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n867 rt.Node) iter.Seq[rt.Node] { return ix.Children(n867, 3) }))) && func() bool {
		p868, ok := d.Parent(node)
		return ok && ((ix.Code(p868) == 8) && func() bool { p869, ok := d.Parent(p868); return ok && (ix.Code(p869) == 1) }())
	}()) || ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n870 rt.Node) iter.Seq[rt.Node] { return ix.Children(n870, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n871 rt.Node) iter.Seq[rt.Node] { return ix.Children(n871, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n872 rt.Node) iter.Seq[rt.Node] { return ix.Children(n872, 3) }))) && func() bool {
		p873, ok := d.Parent(node)
		return ok && ((ix.Code(p873) == 9) && func() bool { p874, ok := d.Parent(p873); return ok && (ix.Code(p874) == 2) }())
	}())
}

func r135(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $numfact := normalize-space(../cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AFL'])
	v_numfact := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n875 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n875, 16), func(p876 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p876, 17)), "130", rt.Eq) })
	}), func(n877 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n877, 3), func(p878 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p878, "", "schemeID"), "AFL", rt.Eq) })
	})))
	_ = v_numfact
	// $sumvat := sum(../../cac:TaxTotal/cac:TaxSubtotal[cac:TaxCategory/cac:TaxScheme/cbc:ID ='VAT' and starts-with(cac:TaxCategory/cbc:TaxExemptionReason,concat('#',$numfact,'#'))]/cbc:TaxAmount)
	v_sumvat := d.SumNodes(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n879 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n879) }), func(n880 rt.Node) iter.Seq[rt.Node] { return ix.Children(n880, 44) }), func(n881 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n881, 43), func(p882 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p882, 41), func(n883 rt.Node) iter.Seq[rt.Node] { return ix.Children(n883, 83) }), func(n884 rt.Node) iter.Seq[rt.Node] { return ix.Children(n884, 3) })), "VAT", rt.Eq) && strings.HasPrefix(d.FirstString(rt.FlatMap(ix.Children(p882, 41), func(n885 rt.Node) iter.Seq[rt.Node] { return ix.Children(n885, 82) })), ("#"+v_numfact+"#")))
		})
	}), func(n886 rt.Node) iter.Seq[rt.Node] { return ix.Children(n886, 62) }))
	_ = v_sumvat
	// $invcurrency := ../../cbc:DocumentCurrencyCode
	v_invcurrency := rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n887 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n887) }), func(n888 rt.Node) iter.Seq[rt.Node] { return ix.Children(n888, 60) })
	_ = v_invcurrency
	// [BR-FR-MV-09_EXT-FR-FE-181] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote))          or (abs(xs:decimal(../cac:TaxTotal/cbc:TaxAmount[@currencyID = $invcurrency]) - $sumvat) <= 0.01)
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.CmpNum(rt.Abs(rt.Sub(d.FirstDec(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n889 rt.Node) iter.Seq[rt.Node] { return ix.Children(n889, 44) }), func(n890 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n890, 62), func(p891 rt.Node) bool {
			return rt.AnyStr2(d.AttrSeq(p891, "", "currencyID"), d.Strings(v_invcurrency), rt.Eq)
		})
	})), v_sumvat)), rt.DecLit(1, 2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-09_EXT-FR-FE-181", Flag: "fatal", Message: "[BR-FR-MV-09/EXT-FR-FE-181] : Id Line Group : {../cbc:ID}, Numfact: {$numfact}, Total TVA : {../cac:TaxTotal/cbc:TaxAmount[@currencyID = $invcurrency]}, Somme TVA : {$sumvat}. Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, le montant total TVA de la ligne GROUP (EXT-FR-FE-181) doit être égal à la somme des montants de TVA des ventilations TVA (BT-117) dont la raison d'exemption (ram:ExemptionReason) commence par le numéro de facture en ligne (BT-128 avec ReferenceTypeCode = AFL) entre #.", Location: d.Location(c0)})
	}
}

// contexte : (ubl:Invoice/cac:InvoiceLine|cn:CreditNote/cac:CreditNoteLine)/cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID][(cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP') and not(cac:BillingReferenceLine/cbc:ID)]
func m136(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n892 rt.Node) iter.Seq[rt.Node] { return ix.Children(n892, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n893 rt.Node) iter.Seq[rt.Node] { return ix.Children(n893, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n894 rt.Node) iter.Seq[rt.Node] { return ix.Children(n894, 3) }))) && func() bool {
		p895, ok := d.Parent(node)
		return ok && ((ix.Code(p895) == 8) && func() bool { p896, ok := d.Parent(p895); return ok && (ix.Code(p896) == 1) }())
	}()) || ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n897 rt.Node) iter.Seq[rt.Node] { return ix.Children(n897, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n898 rt.Node) iter.Seq[rt.Node] { return ix.Children(n898, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n899 rt.Node) iter.Seq[rt.Node] { return ix.Children(n899, 3) }))) && func() bool {
		p900, ok := d.Parent(node)
		return ok && ((ix.Code(p900) == 9) && func() bool { p901, ok := d.Parent(p900); return ok && (ix.Code(p901) == 2) }())
	}())
}

func r136(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $invcurrency := ../../cbc:DocumentCurrencyCode
	v_invcurrency := rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n902 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n902) }), func(n903 rt.Node) iter.Seq[rt.Node] { return ix.Children(n903, 60) })
	_ = v_invcurrency
	// $parentlineID := ../cbc:ID
	v_parentlineID := rt.FlatMap(d.ParentSeq(c0), func(n904 rt.Node) iter.Seq[rt.Node] { return ix.Children(n904, 3) })
	_ = v_parentlineID
	// $nbligne := count((../../cac:InvoiceLine| ../../cac:CreditNoteLine)/cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID][cac:InvoiceDocumentReference/cbc:DocumentStatusCode = ('DETAIL', 'GROUP') and cac:BillingReferenceLine/cbc:ID = $parentlineID])
	v_nbligne := rt.Count(rt.FlatMap(rt.Chain(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n905 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n905) }), func(n906 rt.Node) iter.Seq[rt.Node] { return ix.Children(n906, 8) }), rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n907 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n907) }), func(n908 rt.Node) iter.Seq[rt.Node] { return ix.Children(n908, 9) })), func(n909 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n909, 12), func(p910 rt.Node) bool {
			return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p910, 13), func(n911 rt.Node) iter.Seq[rt.Node] { return ix.Children(n911, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq)
		}), func(p912 rt.Node) bool {
			return (rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p912, 13), func(n913 rt.Node) iter.Seq[rt.Node] { return ix.Children(n913, 14) })), rt.Of("DETAIL", "GROUP"), rt.Eq) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p912, 15), func(n914 rt.Node) iter.Seq[rt.Node] { return ix.Children(n914, 3) })), d.Strings(v_parentlineID), rt.Eq))
		})
	}))
	_ = v_nbligne
	// [BR-FR-MV-10_EXT-FR-FE-184] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote))          or not(../cbc:TaxInclusiveLineExtensionAmount)          or (normalize-space(../cbc:TaxInclusiveLineExtensionAmount) != ''          and abs(xs:decimal(../cbc:TaxInclusiveLineExtensionAmount)          - xs:decimal(../cbc:LineExtensionAmount)          - xs:decimal(../cac:TaxTotal/cbc:TaxAmount[@currencyID = $invcurrency])) <= 0.01 * $nbligne)
	if !((!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || !rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n915 rt.Node) iter.Seq[rt.Node] { return ix.Children(n915, 84) }))) || (rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n916 rt.Node) iter.Seq[rt.Node] { return ix.Children(n916, 84) }))), "", rt.Ne) && rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n917 rt.Node) iter.Seq[rt.Node] { return ix.Children(n917, 84) })), d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n918 rt.Node) iter.Seq[rt.Node] { return ix.Children(n918, 67) }))), d.FirstDec(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n919 rt.Node) iter.Seq[rt.Node] { return ix.Children(n919, 44) }), func(n920 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n920, 62), func(p921 rt.Node) bool {
			return rt.AnyStr2(d.AttrSeq(p921, "", "currencyID"), d.Strings(v_invcurrency), rt.Eq)
		})
	})))), rt.Mul(rt.DecLit(1, 2), v_nbligne), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-10_EXT-FR-FE-184", Flag: "fatal", Message: "[BR-FR-MV-10/EXT-FR-FE-184] : Id Line Group : {../cbc:ID}, nb sous-ligne : {$nbligne}, TTC : {../cbc:TaxInclusiveLineExtensionAmount}, TVA : {../cac:TaxTotal/cbc:TaxAmount[@currencyID = $invcurrency]}, HT : {../cbc:LineExtensionAmount} Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, si le montant total avec TVA (EXT-FR-FE-184) est présent pour une ligne GROUP sans parent, alors la différence entre ce montant et la somme du montant HT (BT-131) et du montant TVA (EXT-FR-FE-181) doit être inférieure ou égale à 0,01 × le nombre de sous-lignes DETAIL ou GROUP. Valeur actuelle : \"{.}'.", Location: d.Location(c0)})
	}
}

// contexte : (ubl:Invoice/cac:InvoiceLine|cn:CreditNote/cac:CreditNoteLine)[normalize-space(cac:Item/cac:ManufacturerParty/cac:PartyLegalEntity/cbc:CompanyID) = $sellerID]/cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID][(cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP') and not(cac:BillingReferenceLine/cbc:ID)]
func m137(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n922 rt.Node) iter.Seq[rt.Node] { return ix.Children(n922, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n923 rt.Node) iter.Seq[rt.Node] { return ix.Children(n923, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n924 rt.Node) iter.Seq[rt.Node] { return ix.Children(n924, 3) }))) && func() bool {
		p925, ok := d.Parent(node)
		return ok && ((ix.Code(p925) == 8) && rt.AnyStr(d.Strings(rt.SliceSeq(g.p53_sellerID)), rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(p925, 10), func(n926 rt.Node) iter.Seq[rt.Node] { return ix.Children(n926, 11) }), func(n927 rt.Node) iter.Seq[rt.Node] { return ix.Children(n927, 6) }), func(n928 rt.Node) iter.Seq[rt.Node] { return ix.Children(n928, 7) }))), rt.Flip(rt.Eq)) && func() bool { p929, ok := d.Parent(p925); return ok && (ix.Code(p929) == 1) }())
	}()) || ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n930 rt.Node) iter.Seq[rt.Node] { return ix.Children(n930, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n931 rt.Node) iter.Seq[rt.Node] { return ix.Children(n931, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n932 rt.Node) iter.Seq[rt.Node] { return ix.Children(n932, 3) }))) && func() bool {
		p933, ok := d.Parent(node)
		return ok && ((ix.Code(p933) == 9) && rt.AnyStr(d.Strings(rt.SliceSeq(g.p53_sellerID)), rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(p933, 10), func(n934 rt.Node) iter.Seq[rt.Node] { return ix.Children(n934, 11) }), func(n935 rt.Node) iter.Seq[rt.Node] { return ix.Children(n935, 6) }), func(n936 rt.Node) iter.Seq[rt.Node] { return ix.Children(n936, 7) }))), rt.Flip(rt.Eq)) && func() bool { p937, ok := d.Parent(p933); return ok && (ix.Code(p937) == 2) }())
	}())
}

func r137(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $numFactLine := normalize-space(../cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AFL'])
	v_numFactLine := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n938 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n938, 16), func(p939 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p939, 17)), "130", rt.Eq) })
	}), func(n940 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n940, 3), func(p941 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p941, "", "schemeID"), "AFL", rt.Eq) })
	})))
	_ = v_numFactLine
	// [BR-FR-MV-11_BT-128] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote)) or ($nbSubinvoiceSeller = 1) or ($nbSubinvoiceSeller = 0 and $numFactLine = $invoiceID) or ($nbSubinvoiceSeller > 1 and $numFactLine != $invoiceID)
	if !(((!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.CmpNum(g.p53_nbSubinvoiceSeller, rt.DecInt(1), rt.Eq)) || (rt.CmpNum(g.p53_nbSubinvoiceSeller, rt.DecInt(0), rt.Eq) && rt.AnyStr(d.Strings(rt.SliceSeq(g.p43_invoiceID)), v_numFactLine, rt.Flip(rt.Eq)))) || (rt.CmpNum(g.p53_nbSubinvoiceSeller, rt.DecInt(1), rt.Gt) && rt.AnyStr(d.Strings(rt.SliceSeq(g.p43_invoiceID)), v_numFactLine, rt.Flip(rt.Ne)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-11_BT-128", Flag: "fatal", Message: "[BR-FR-MV-11/BT-128]-ID Seller : {$sellerID}, NB ligne GROUP seller : {../cbc:ID} Numero de facture (BT-1) : {$invoiceID}, Nb de Ligne GROUP avec Num fact : {$nbSubinvoiceSeller}, NumFact de ligne : {$numFactLine}. [BR-FR-MV-11/BT-128]Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, si le Vendeur principal identifié dans le bloc Vendeur (BG-4) de la facture au travers de son identifiant légal (BT-30) dispose d'un groupe de lignes de facturation, alors il doit exister au moins une ligne (BG-25) avec sous-type de ligne (EXT-FR-FE-163) = \"GROUP\" et sans identifiant de ligne Parent (EXT-FR-FE-162), pour laquelle le numéro de facture à la ligne (Valeur de BT-128 avec BT-128-1 = AFL) est égal au numéro de facture (BT-1).", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice|/cn:CreditNote
func m138(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1) || ((ix.Code(node) == 2) && func() bool { p942, ok := d.Parent(node); return ok && (p942 == 0) }())
}

func r138(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-12_BT-128] not(custom:isSpecialContract(/ubl:Invoice|/cn:CreditNote))          or not((cac:InvoiceLine|cac:CreditNoteLine)[cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID][(cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP') and not(cac:BillingReferenceLine/cbc:ID)]]/cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AFL'][. = preceding::cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID = 'AFL']])
	if !(!fn_custom_isSpecialContract(d, ix, g, rt.Chain(g.h0(), g.h1())) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(rt.Chain(ix.Children(c0, 8), ix.Children(c0, 9)), func(p943 rt.Node) bool {
		return rt.Exists(rt.Filter(rt.Filter(ix.Children(p943, 12), func(p944 rt.Node) bool {
			return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p944, 13), func(n945 rt.Node) iter.Seq[rt.Node] { return ix.Children(n945, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq)
		}), func(p946 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p946, 13), func(n947 rt.Node) iter.Seq[rt.Node] { return ix.Children(n947, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(p946, 15), func(n948 rt.Node) iter.Seq[rt.Node] { return ix.Children(n948, 3) })))
		}))
	}), func(n949 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n949, 16), func(p950 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p950, 17)), "130", rt.Eq) })
	}), func(n951 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n951, 3), func(p952 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p952, "", "schemeID"), "AFL", rt.Eq) }), func(p953 rt.Node) bool {
			return rt.AnyStr(d.Strings(rt.FlatMap(rt.Filter(rt.Filter(d.Preceding(p953), func(x954 rt.Node) bool { return (ix.Code(x954) == 16) }), func(p955 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p955, 17)), "130", rt.Eq) }), func(n956 rt.Node) iter.Seq[rt.Node] {
				return rt.Filter(ix.Children(n956, 3), func(p957 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p957, "", "schemeID"), "AFL", rt.Eq) })
			})), d.StringValue(p953), rt.Flip(rt.Eq))
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-12_BT-128", Flag: "fatal", Message: "[BR-FR-MV-12/BT-128] : Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, les numéros de facture à la ligne (ram:IssuerAssignedID avec ReferenceTypeCode = AFL) pour les lignes GROUP sans parent doivent être uniques. Veuillez vérifier que chaque numéro est distinct.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cbc:InvoiceTypeCode|/cn:CreditNote/cbc:CreditNoteTypeCode
func m139(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && func() bool { p958, ok := d.Parent(node); return ok && (ix.Code(p958) == 1) }()) || ((ix.Code(node) == 28) && func() bool {
		p959, ok := d.Parent(node)
		return ok && ((ix.Code(p959) == 2) && func() bool { p960, ok := d.Parent(p959); return ok && (p960 == 0) }())
	}())
}

func r139(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-13_BT-3] not(custom:isSpecialContractMV(/ubl:Invoice|/cn:CreditNote))          or (normalize-space(.) != ''          and not(normalize-space(.) = ('389','261','501','500','502','471','473')))
	if !(!fn_custom_isSpecialContractMV(d, ix, g, rt.Chain(g.h0(), g.h1())) || (rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne) && !rt.AnyStr(rt.Of("389", "261", "501", "500", "502", "471", "473"), rt.NormalizeSpace(d.StringValue(c0)), rt.Flip(rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-13_BT-3", Flag: "fatal", Message: "[BR-FR-MV-13/BT-3] : Lorsque le cadre de facturation (BT-23) est S8, B8 ou M8, le code type de facture (ram:TypeCode) ne doit pas être l'un des types auto-facturés suivants : 389, 261, 501, 500, 502, 471, 473. Valeur actuelle : \"{.}'.", Location: d.Location(c0)})
	}
}

// contexte : ubl:Invoice/cbc:InvoiceTypeCode|/cn:CreditNote/cbc:CreditNoteTypeCode
func m140(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && func() bool { p961, ok := d.Parent(node); return ok && (ix.Code(p961) == 1) }()) || ((ix.Code(node) == 28) && func() bool {
		p962, ok := d.Parent(node)
		return ok && ((ix.Code(p962) == 2) && func() bool { p963, ok := d.Parent(p962); return ok && (p963 == 0) }())
	}())
}

func r140(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-BD_BT-3] not(custom:isSpecialContractBD(/ubl:Invoice|/cn:CreditNote))          or (normalize-space(.) != ''          and (normalize-space(.) = ('389','261','501','500','502','471','473')))
	if !(!fn_custom_isSpecialContractBD(d, ix, g, rt.Chain(g.h0(), g.h1())) || (rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne) && rt.AnyStr(rt.Of("389", "261", "501", "500", "502", "471", "473"), rt.NormalizeSpace(d.StringValue(c0)), rt.Flip(rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-BD_BT-3", Flag: "fatal", Message: "[BR-FR-BD-13/BT-3] : Lorsque le cadre de facturation (BT-23) est S9, B9 ou M9, le code type de facture (ram:TypeCode) DOIT être l'un des types auto-facturés suivants : 389, 261, 501, 500, 502, 471, 473. Valeur actuelle : \"{.}'.", Location: d.Location(c0)})
	}
}

// contexte : (ubl:Invoice | cn:CreditNote)[(cbc:InvoiceTypeCode | cbc:CreditNoteTypeCode) = ('384','472','381','396','503')]/(cac:InvoiceLine | cac:CreditNoteLine)/cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID][(cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP') and not(cac:BillingReferenceLine/cbc:ID)]
func m141(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n964 rt.Node) iter.Seq[rt.Node] { return ix.Children(n964, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n965 rt.Node) iter.Seq[rt.Node] { return ix.Children(n965, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n966 rt.Node) iter.Seq[rt.Node] { return ix.Children(n966, 3) }))) && func() bool {
		p967, ok := d.Parent(node)
		return ok && ((ix.Code(p967) == 8) && func() bool {
			p968, ok := d.Parent(p967)
			return ok && ((ix.Code(p968) == 1) && rt.AnyStr2(d.Strings(rt.Chain(ix.Children(p968, 27), ix.Children(p968, 28))), rt.Of("384", "472", "381", "396", "503"), rt.Eq))
		}())
	}()) || ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n969 rt.Node) iter.Seq[rt.Node] { return ix.Children(n969, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n970 rt.Node) iter.Seq[rt.Node] { return ix.Children(n970, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n971 rt.Node) iter.Seq[rt.Node] { return ix.Children(n971, 3) }))) && func() bool {
		p972, ok := d.Parent(node)
		return ok && ((ix.Code(p972) == 9) && func() bool {
			p973, ok := d.Parent(p972)
			return ok && ((ix.Code(p973) == 1) && rt.AnyStr2(d.Strings(rt.Chain(ix.Children(p973, 27), ix.Children(p973, 28))), rt.Of("384", "472", "381", "396", "503"), rt.Eq))
		}())
	}()) || ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n974 rt.Node) iter.Seq[rt.Node] { return ix.Children(n974, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n975 rt.Node) iter.Seq[rt.Node] { return ix.Children(n975, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n976 rt.Node) iter.Seq[rt.Node] { return ix.Children(n976, 3) }))) && func() bool {
		p977, ok := d.Parent(node)
		return ok && ((ix.Code(p977) == 8) && func() bool {
			p978, ok := d.Parent(p977)
			return ok && ((ix.Code(p978) == 2) && rt.AnyStr2(d.Strings(rt.Chain(ix.Children(p978, 27), ix.Children(p978, 28))), rt.Of("384", "472", "381", "396", "503"), rt.Eq))
		}())
	}()) || ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n979 rt.Node) iter.Seq[rt.Node] { return ix.Children(n979, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n980 rt.Node) iter.Seq[rt.Node] { return ix.Children(n980, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n981 rt.Node) iter.Seq[rt.Node] { return ix.Children(n981, 3) }))) && func() bool {
		p982, ok := d.Parent(node)
		return ok && ((ix.Code(p982) == 9) && func() bool {
			p983, ok := d.Parent(p982)
			return ok && ((ix.Code(p983) == 2) && rt.AnyStr2(d.Strings(rt.Chain(ix.Children(p983, 27), ix.Children(p983, 28))), rt.Of("384", "472", "381", "396", "503"), rt.Eq))
		}())
	}())
}

func r141(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-14-EXT-FR-FE-136] not(custom:isSpecialContractMV(/ubl:Invoice|/cn:CreditNote)) or exists(../cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID != $invoiceID]/cac:InvoiceDocumentReference/cbc:ID)
	if !(!fn_custom_isSpecialContractMV(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n984 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n984, 12), func(p985 rt.Node) bool {
			return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p985, 13), func(n986 rt.Node) iter.Seq[rt.Node] { return ix.Children(n986, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Ne)
		})
	}), func(n987 rt.Node) iter.Seq[rt.Node] { return ix.Children(n987, 13) }), func(n988 rt.Node) iter.Seq[rt.Node] { return ix.Children(n988, 3) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-14-EXT-FR-FE-136", Flag: "fatal", Message: "BR-FR-MV-14-EXT-FR-FE-136 : Num Facture antérieure manquant ligne {../cbc:ID} : Lorsque le cadre de facturation (BT-23) est S8, B8 ou M8, et pour les factures rectificatives et avoirs chaque ligne (BG-25) avec un sous-type de ligne (EXT-FR-FE-163) égal à \"GROUP\" et sans identifiant de ligne Parent (EXT-FR-FE-162) doit comprendre un identifiant de facture antérieure à la ligne (EXT-FR-FE-136) ainsi que sa date (EXT-FR-FE-138).", Location: d.Location(c0)})
	}
	// [BR-FR-MV-14-EXT-FR-FE-138] not(custom:isSpecialContractMV(/ubl:Invoice|/cn:CreditNote)) or exists(../cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID != $invoiceID]/cac:InvoiceDocumentReference/cbc:IssueDate)
	if !(!fn_custom_isSpecialContractMV(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n989 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n989, 12), func(p990 rt.Node) bool {
			return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p990, 13), func(n991 rt.Node) iter.Seq[rt.Node] { return ix.Children(n991, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Ne)
		})
	}), func(n992 rt.Node) iter.Seq[rt.Node] { return ix.Children(n992, 13) }), func(n993 rt.Node) iter.Seq[rt.Node] { return ix.Children(n993, 19) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-14-EXT-FR-FE-138", Flag: "fatal", Message: "BR-FR-MV-14-EXT-FR-FE-138 : Date Facture antérieure manquant ligne {../cbc:ID} : Lorsque le cadre de facturation (BT-23) est S8, B8 ou M8, et pour les factures rectificatives et avoirs chaque ligne (BG-25) avec un sous-type de ligne (EXT-FR-FE-163) égal à \"GROUP\" et sans identifiant de ligne Parent (EXT-FR-FE-162) doit comprendre un identifiant de facture antérieure à la ligne (EXT-FR-FE-136) ainsi que sa date (EXT-FR-FE-138).", Location: d.Location(c0)})
	}
}

// contexte : (ubl:Invoice | cn:CreditNote)[(cbc:InvoiceTypeCode | cbc:CreditNoteTypeCode) = ('261','471','473','502')]/(cac:InvoiceLine | cac:CreditNoteLine)/cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID = $invoiceID][(cac:InvoiceDocumentReference/cbc:DocumentStatusCode = 'GROUP') and not(cac:BillingReferenceLine/cbc:ID)]
func m142(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n994 rt.Node) iter.Seq[rt.Node] { return ix.Children(n994, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n995 rt.Node) iter.Seq[rt.Node] { return ix.Children(n995, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n996 rt.Node) iter.Seq[rt.Node] { return ix.Children(n996, 3) }))) && func() bool {
		p997, ok := d.Parent(node)
		return ok && ((ix.Code(p997) == 8) && func() bool {
			p998, ok := d.Parent(p997)
			return ok && ((ix.Code(p998) == 1) && rt.AnyStr2(d.Strings(rt.Chain(ix.Children(p998, 27), ix.Children(p998, 28))), rt.Of("261", "471", "473", "502"), rt.Eq))
		}())
	}()) || ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n999 rt.Node) iter.Seq[rt.Node] { return ix.Children(n999, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n1000 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1000, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n1001 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1001, 3) }))) && func() bool {
		p1002, ok := d.Parent(node)
		return ok && ((ix.Code(p1002) == 9) && func() bool {
			p1003, ok := d.Parent(p1002)
			return ok && ((ix.Code(p1003) == 1) && rt.AnyStr2(d.Strings(rt.Chain(ix.Children(p1003, 27), ix.Children(p1003, 28))), rt.Of("261", "471", "473", "502"), rt.Eq))
		}())
	}()) || ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n1004 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1004, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n1005 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1005, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n1006 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1006, 3) }))) && func() bool {
		p1007, ok := d.Parent(node)
		return ok && ((ix.Code(p1007) == 8) && func() bool {
			p1008, ok := d.Parent(p1007)
			return ok && ((ix.Code(p1008) == 2) && rt.AnyStr2(d.Strings(rt.Chain(ix.Children(p1008, 27), ix.Children(p1008, 28))), rt.Of("261", "471", "473", "502"), rt.Eq))
		}())
	}()) || ((ix.Code(node) == 12) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n1009 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1009, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 13), func(n1010 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1010, 14) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 15), func(n1011 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1011, 3) }))) && func() bool {
		p1012, ok := d.Parent(node)
		return ok && ((ix.Code(p1012) == 9) && func() bool {
			p1013, ok := d.Parent(p1012)
			return ok && ((ix.Code(p1013) == 2) && rt.AnyStr2(d.Strings(rt.Chain(ix.Children(p1013, 27), ix.Children(p1013, 28))), rt.Of("261", "471", "473", "502"), rt.Eq))
		}())
	}())
}

func r142(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-BD-14-EXT-FR-FE-136] not(custom:isSpecialContractBD(/ubl:Invoice|/cn:CreditNote)) or exists(../cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID != $invoiceID]/cac:InvoiceDocumentReference/cbc:ID)
	if !(!fn_custom_isSpecialContractBD(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1014 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1014, 12), func(p1015 rt.Node) bool {
			return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p1015, 13), func(n1016 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1016, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Ne)
		})
	}), func(n1017 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1017, 13) }), func(n1018 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1018, 3) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-BD-14-EXT-FR-FE-136", Flag: "fatal", Message: "BR-FR-BD-14-EXT-FR-FE-136 : Num Facture antérieure manquant ligne {../cbc:ID} : Lorsque le cadre de facturation (BT-23) est S9, B9 ou M9, et pour les factures rectificatives et avoirs chaque ligne (BG-25) avec un sous-type de ligne (EXT-FR-FE-163) égal à \"GROUP\" et sans identifiant de ligne Parent (EXT-FR-FE-162) doit comprendre un identifiant de facture antérieure à la ligne (EXT-FR-FE-136) ainsi que sa date (EXT-FR-FE-138).", Location: d.Location(c0)})
	}
	// [BR-FR-BD-14-EXT-FR-FE-138] not(custom:isSpecialContractBD(/ubl:Invoice|/cn:CreditNote)) or exists(../cac:BillingReference[cac:InvoiceDocumentReference/cbc:ID != $invoiceID]/cac:InvoiceDocumentReference/cbc:IssueDate)
	if !(!fn_custom_isSpecialContractBD(d, ix, g, rt.Chain(g.h0(), g.h1())) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1019 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1019, 12), func(p1020 rt.Node) bool {
			return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p1020, 13), func(n1021 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1021, 3) })), d.Strings(rt.SliceSeq(g.p43_invoiceID)), rt.Ne)
		})
	}), func(n1022 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1022, 13) }), func(n1023 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1023, 19) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-BD-14-EXT-FR-FE-138", Flag: "fatal", Message: "BR-FR-BD-14-EXT-FR-FE-138 : Date Facture antérieure manquant ligne {../cbc:ID} : Lorsque le cadre de facturation (BT-23) est S9, B9 ou M9, et pour les factures rectificatives et avoirs chaque ligne (BG-25) avec un sous-type de ligne (EXT-FR-FE-163) égal à \"GROUP\" et sans identifiant de ligne Parent (EXT-FR-FE-162) doit comprendre un identifiant de facture antérieure à la ligne (EXT-FR-FE-136) ainsi que sa date (EXT-FR-FE-138).", Location: d.Location(c0)})
	}
}

func dispatch(d *rt.Doc, ix *rt.Index, g *globals, n rt.Node, out *[]rt.ValidationError) {
	code := ix.Code(n)
	_ = code
	// pattern "BR-FR-01"
	switch code {
	case 3:
		if m1(d, ix, g, n) {
			r1(d, ix, g, n, out)
		} else if m2(d, ix, g, n) {
			r2(d, ix, g, n, out)
		} else if m3(d, ix, g, n) {
			r3(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-02"
	switch code {
	case 3:
		if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		} else if m5(d, ix, g, n) {
			r5(d, ix, g, n, out)
		} else if m6(d, ix, g, n) {
			r6(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-03"
	switch code {
	case 19:
		if m7(d, ix, g, n) {
			r7(d, ix, g, n, out)
		} else if m10(d, ix, g, n) {
			r10(d, ix, g, n, out)
		} else if m14(d, ix, g, n) {
			r14(d, ix, g, n, out)
		}
	case 20:
		if m8(d, ix, g, n) {
			r8(d, ix, g, n, out)
		}
	case 21:
		if m9(d, ix, g, n) {
			r9(d, ix, g, n, out)
		}
	case 22:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		} else if m15(d, ix, g, n) {
			r15(d, ix, g, n, out)
		}
	case 24:
		if m12(d, ix, g, n) {
			r12(d, ix, g, n, out)
		} else if m16(d, ix, g, n) {
			r16(d, ix, g, n, out)
		}
	case 26:
		if m13(d, ix, g, n) {
			r13(d, ix, g, n, out)
		} else if m17(d, ix, g, n) {
			r17(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-04"
	switch code {
	case 17:
		if m19(d, ix, g, n) {
			r19(d, ix, g, n, out)
		} else if m20(d, ix, g, n) {
			r20(d, ix, g, n, out)
		}
	case 27:
		if m18(d, ix, g, n) {
			r18(d, ix, g, n, out)
		}
	case 28:
		if m18(d, ix, g, n) {
			r18(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-05"
	switch code {
	case 1:
		if m21(d, ix, g, n) {
			r21(d, ix, g, n, out)
		}
	case 2:
		if m21(d, ix, g, n) {
			r21(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-06"
	switch code {
	case 1:
		if m22(d, ix, g, n) {
			r22(d, ix, g, n, out)
		}
	case 2:
		if m22(d, ix, g, n) {
			r22(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-08"
	switch code {
	case 1:
		if m23(d, ix, g, n) {
			r23(d, ix, g, n, out)
		}
	case 2:
		if m23(d, ix, g, n) {
			r23(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-09"
	switch code {
	case 5:
		if m24(d, ix, g, n) {
			r24(d, ix, g, n, out)
		} else if m25(d, ix, g, n) {
			r25(d, ix, g, n, out)
		} else if m30(d, ix, g, n) {
			r30(d, ix, g, n, out)
		} else if m31(d, ix, g, n) {
			r31(d, ix, g, n, out)
		}
	case 23:
		if m32(d, ix, g, n) {
			r32(d, ix, g, n, out)
		}
	case 32:
		if m26(d, ix, g, n) {
			r26(d, ix, g, n, out)
		}
	case 33:
		if m27(d, ix, g, n) {
			r27(d, ix, g, n, out)
		} else if m29(d, ix, g, n) {
			r29(d, ix, g, n, out)
		}
	case 34:
		if m28(d, ix, g, n) {
			r28(d, ix, g, n, out)
		}
	case 38:
		if m33(d, ix, g, n) {
			r33(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-10"
	switch code {
	case 6:
		if m34(d, ix, g, n) {
			r34(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-11"
	switch code {
	case 1:
		if m35(d, ix, g, n) {
			r35(d, ix, g, n, out)
		}
	case 2:
		if m35(d, ix, g, n) {
			r35(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-12"
	switch code {
	case 1:
		if m36(d, ix, g, n) {
			r36(d, ix, g, n, out)
		}
	case 2:
		if m36(d, ix, g, n) {
			r36(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-13"
	switch code {
	case 1:
		if m37(d, ix, g, n) {
			r37(d, ix, g, n, out)
		}
	case 2:
		if m37(d, ix, g, n) {
			r37(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-15"
	switch code {
	case 41:
		if m38(d, ix, g, n) {
			r38(d, ix, g, n, out)
		} else if m39(d, ix, g, n) {
			r39(d, ix, g, n, out)
		}
	case 45:
		if m40(d, ix, g, n) {
			r40(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-16"
	switch code {
	case 41:
		if m41(d, ix, g, n) {
			r41(d, ix, g, n, out)
		} else if m42(d, ix, g, n) {
			r42(d, ix, g, n, out)
		} else if m43(d, ix, g, n) {
			r43(d, ix, g, n, out)
		}
	case 45:
		if m44(d, ix, g, n) {
			r44(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-17"
	switch code {
	case 47:
		if m45(d, ix, g, n) {
			r45(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-18"
	switch code {
	case 1:
		if m46(d, ix, g, n) {
			r46(d, ix, g, n, out)
		}
	case 2:
		if m46(d, ix, g, n) {
			r46(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-20"
	switch code {
	case 1:
		if m47(d, ix, g, n) {
			r47(d, ix, g, n, out)
		}
	case 2:
		if m47(d, ix, g, n) {
			r47(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-21"
	switch code {
	case 1:
		if m48(d, ix, g, n) {
			r48(d, ix, g, n, out)
		}
	case 2:
		if m48(d, ix, g, n) {
			r48(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-22"
	switch code {
	case 1:
		if m49(d, ix, g, n) {
			r49(d, ix, g, n, out)
		}
	case 2:
		if m49(d, ix, g, n) {
			r49(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-23"
	switch code {
	case 40:
		if m50(d, ix, g, n) {
			r50(d, ix, g, n, out)
		} else if m51(d, ix, g, n) {
			r51(d, ix, g, n, out)
		} else if m52(d, ix, g, n) {
			r52(d, ix, g, n, out)
		} else if m53(d, ix, g, n) {
			r53(d, ix, g, n, out)
		} else if m54(d, ix, g, n) {
			r54(d, ix, g, n, out)
		} else if m55(d, ix, g, n) {
			r55(d, ix, g, n, out)
		} else if m56(d, ix, g, n) {
			r56(d, ix, g, n, out)
		} else if m57(d, ix, g, n) {
			r57(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-24"
	switch code {
	case 3:
		if m58(d, ix, g, n) {
			r58(d, ix, g, n, out)
		} else if m59(d, ix, g, n) {
			r59(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-25"
	switch code {
	case 40:
		if m60(d, ix, g, n) {
			r60(d, ix, g, n, out)
		} else if m61(d, ix, g, n) {
			r61(d, ix, g, n, out)
		} else if m62(d, ix, g, n) {
			r62(d, ix, g, n, out)
		} else if m63(d, ix, g, n) {
			r63(d, ix, g, n, out)
		} else if m64(d, ix, g, n) {
			r64(d, ix, g, n, out)
		} else if m65(d, ix, g, n) {
			r65(d, ix, g, n, out)
		} else if m66(d, ix, g, n) {
			r66(d, ix, g, n, out)
		} else if m67(d, ix, g, n) {
			r67(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-26"
	switch code {
	case 3:
		if m68(d, ix, g, n) {
			r68(d, ix, g, n, out)
		} else if m69(d, ix, g, n) {
			r69(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-27"
	switch code {
	case 49:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		}
	case 50:
		if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		}
	case 51:
		if m72(d, ix, g, n) {
			r72(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-28"
	switch code {
	case 49:
		if m73(d, ix, g, n) {
			r73(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-29"
	switch code {
	case 3:
		if m75(d, ix, g, n) {
			r75(d, ix, g, n, out)
		} else if m76(d, ix, g, n) {
			r76(d, ix, g, n, out)
		}
	case 47:
		if m74(d, ix, g, n) {
			r74(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-30"
	switch code {
	case 3:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m79(d, ix, g, n) {
			r79(d, ix, g, n, out)
		}
	case 16:
		if m77(d, ix, g, n) {
			r77(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-31"
	switch code {
	case 1:
		if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		}
	case 2:
		if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-32"
	switch code {
	case 3:
		if m82(d, ix, g, n) {
			r82(d, ix, g, n, out)
		}
	case 7:
		if m81(d, ix, g, n) {
			r81(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-03"
	switch code {
	case 2:
		if m83(d, ix, g, n) {
			r83(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-04"
	switch code {
	case 1:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 2:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-05"
	switch code {
	case 2:
		if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-07"
	switch code {
	case 1:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		}
	case 2:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-08"
	switch code {
	case 1:
		if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 2:
		if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-09"
	switch code {
	case 1:
		if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		}
	case 2:
		if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-10"
	switch code {
	case 5:
		if m89(d, ix, g, n) {
			r89(d, ix, g, n, out)
		} else if m90(d, ix, g, n) {
			r90(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		} else if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
		}
	case 32:
		if m91(d, ix, g, n) {
			r91(d, ix, g, n, out)
		}
	case 33:
		if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		}
	case 34:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 38:
		if m97(d, ix, g, n) {
			r97(d, ix, g, n, out)
		} else if m98(d, ix, g, n) {
			r98(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-12"
	switch code {
	case 1:
		if m99(d, ix, g, n) {
			r99(d, ix, g, n, out)
		}
	case 2:
		if m99(d, ix, g, n) {
			r99(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-14"
	switch code {
	case 1:
		if m100(d, ix, g, n) {
			r100(d, ix, g, n, out)
		}
	case 2:
		if m100(d, ix, g, n) {
			r100(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-15"
	switch code {
	case 1:
		if m101(d, ix, g, n) {
			r101(d, ix, g, n, out)
		}
	case 2:
		if m101(d, ix, g, n) {
			r101(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-DEC-01"
	switch code {
	case 57:
		if m111(d, ix, g, n) {
			r111(d, ix, g, n, out)
		}
	case 58:
		if m110(d, ix, g, n) {
			r110(d, ix, g, n, out)
		}
	case 59:
		if m113(d, ix, g, n) {
			r113(d, ix, g, n, out)
		}
	case 62:
		if m108(d, ix, g, n) {
			r108(d, ix, g, n, out)
		} else if m109(d, ix, g, n) {
			r109(d, ix, g, n, out)
		} else if m115(d, ix, g, n) {
			r115(d, ix, g, n, out)
		}
	case 65:
		if m102(d, ix, g, n) {
			r102(d, ix, g, n, out)
		} else if m118(d, ix, g, n) {
			r118(d, ix, g, n, out)
		}
	case 66:
		if m103(d, ix, g, n) {
			r103(d, ix, g, n, out)
		} else if m117(d, ix, g, n) {
			r117(d, ix, g, n, out)
		}
	case 67:
		if m104(d, ix, g, n) {
			r104(d, ix, g, n, out)
		} else if m116(d, ix, g, n) {
			r116(d, ix, g, n, out)
		}
	case 68:
		if m105(d, ix, g, n) {
			r105(d, ix, g, n, out)
		}
	case 69:
		if m106(d, ix, g, n) {
			r106(d, ix, g, n, out)
		}
	case 70:
		if m107(d, ix, g, n) {
			r107(d, ix, g, n, out)
		}
	case 71:
		if m112(d, ix, g, n) {
			r112(d, ix, g, n, out)
		}
	case 72:
		if m114(d, ix, g, n) {
			r114(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-DEC-02"
	switch code {
	case 8:
		if m120(d, ix, g, n) {
			r120(d, ix, g, n, out)
		}
	case 9:
		if m120(d, ix, g, n) {
			r120(d, ix, g, n, out)
		}
	case 73:
		if m119(d, ix, g, n) {
			r119(d, ix, g, n, out)
		}
	case 74:
		if m119(d, ix, g, n) {
			r119(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-DEC-03"
	switch code {
	case 8:
		if m121(d, ix, g, n) {
			r121(d, ix, g, n, out)
		}
	case 9:
		if m121(d, ix, g, n) {
			r121(d, ix, g, n, out)
		}
	case 42:
		if m122(d, ix, g, n) {
			r122(d, ix, g, n, out)
		}
	case 65:
		if m123(d, ix, g, n) {
			r123(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-DEC-04"
	switch code {
	case 46:
		if m124(d, ix, g, n) {
			r124(d, ix, g, n, out)
		} else if m125(d, ix, g, n) {
			r125(d, ix, g, n, out)
		} else if m126(d, ix, g, n) {
			r126(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-01"
	switch code {
	case 8:
		if m127(d, ix, g, n) {
			r127(d, ix, g, n, out)
		}
	case 9:
		if m127(d, ix, g, n) {
			r127(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-02"
	switch code {
	case 1:
		if m128(d, ix, g, n) {
			r128(d, ix, g, n, out)
		}
	case 2:
		if m128(d, ix, g, n) {
			r128(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-BD-02"
	switch code {
	case 1:
		if m129(d, ix, g, n) {
			r129(d, ix, g, n, out)
		}
	case 2:
		if m129(d, ix, g, n) {
			r129(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-03"
	switch code {
	case 12:
		if m130(d, ix, g, n) {
			r130(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-05"
	switch code {
	case 12:
		if m131(d, ix, g, n) {
			r131(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-06"
	switch code {
	case 8:
		if m132(d, ix, g, n) {
			r132(d, ix, g, n, out)
		}
	case 9:
		if m132(d, ix, g, n) {
			r132(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-07"
	switch code {
	case 8:
		if m133(d, ix, g, n) {
			r133(d, ix, g, n, out)
		}
	case 9:
		if m133(d, ix, g, n) {
			r133(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-08"
	switch code {
	case 8:
		if m134(d, ix, g, n) {
			r134(d, ix, g, n, out)
		}
	case 9:
		if m134(d, ix, g, n) {
			r134(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-09"
	switch code {
	case 12:
		if m135(d, ix, g, n) {
			r135(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-10"
	switch code {
	case 12:
		if m136(d, ix, g, n) {
			r136(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-11"
	switch code {
	case 12:
		if m137(d, ix, g, n) {
			r137(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-12"
	switch code {
	case 1:
		if m138(d, ix, g, n) {
			r138(d, ix, g, n, out)
		}
	case 2:
		if m138(d, ix, g, n) {
			r138(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-13"
	switch code {
	case 27:
		if m139(d, ix, g, n) {
			r139(d, ix, g, n, out)
		}
	case 28:
		if m139(d, ix, g, n) {
			r139(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-BD-13"
	switch code {
	case 27:
		if m140(d, ix, g, n) {
			r140(d, ix, g, n, out)
		}
	case 28:
		if m140(d, ix, g, n) {
			r140(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-14"
	switch code {
	case 12:
		if m141(d, ix, g, n) {
			r141(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-BD-14"
	switch code {
	case 12:
		if m142(d, ix, g, n) {
			r142(d, ix, g, n, out)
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
