// Code généré par sch2go — NE PAS MODIFIER.

package ciiextendedctcfrbrfrflux2ciiwarning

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
	AssertsTotal    = 171
	AssertsCompiled = 171
)

// Unsupported liste ce que le générateur n'a pas pu traduire.
var Unsupported = []rt.Unsupported{}

var re0 = regexp.MustCompile("^[A-Za-z0-9+\\-_/]+$")
var re1 = regexp.MustCompile(" ")
var re2 = regexp.MustCompile("^20\\d{2}(0[1-9]|1[0-2])(0[1-9]|[12]\\d|3[01])$")
var re3 = regexp.MustCompile("\\s+")
var re4 = regexp.MustCompile("^\\d{14}$")
var re5 = regexp.MustCompile("^[A-Za-z0-9+\\-_.]+$")
var re6 = regexp.MustCompile("^[-]?\\d{1,19}(\\.\\d{1,2})?$")
var re7 = regexp.MustCompile("\\.")
var re8 = regexp.MustCompile("^[-]?\\d{1,19}(\\.\\d{1,4})?$")
var re9 = regexp.MustCompile("^\\d{1,19}(\\.\\d{1,6})?$")
var re10 = regexp.MustCompile("^[-]?\\d{1,19}(\\.\\d{1,6})?$")
var re11 = regexp.MustCompile("^\\d{1,4}(\\.\\d{1,2})?$")
var re12 = regexp.MustCompile("^\\d{9}$")

// nameCode : code entier de chaque nom qualifié utilisé par les règles.
func nameCode(ns, local string) uint16 {
	switch local {
	case "ActualAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 73
		}
	case "ActualDeliverySupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 33
		}
	case "AdditionalReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 15
		}
	case "AllowanceTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 76
		}
	case "ApplicableHeaderTradeAgreement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 3
		}
	case "ApplicableHeaderTradeDelivery":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 34
		}
	case "ApplicableHeaderTradeSettlement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 22
		}
	case "ApplicableProductCharacteristic":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 58
		}
	case "ApplicableTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 27
		}
	case "AppliedTradeAllowanceCharge":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 86
		}
	case "AssociatedDocumentLineDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 11
		}
	case "BasisAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 74
		}
	case "BasisQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 83
		}
	case "BilledQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 82
		}
	case "BillingSpecifiedPeriod":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 36
		}
	case "BusinessProcessSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 20
		}
	case "BuyerAgentTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 44
		}
	case "BuyerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 42
		}
	case "CalculatedAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 80
		}
	case "CategoryCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 55
		}
	case "CategoryTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 53
		}
	case "ChargeAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 85
		}
	case "ChargeTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 77
		}
	case "Content":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 50
		}
	case "ContractReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 63
		}
	case "CountryID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 89
		}
	case "CrossIndustryInvoice":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 1
		}
	case "DateString":
		if ns == "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100" {
			return 25
		}
	case "DateTimeString":
		if ns == "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100" {
			return 23
		}
		if ns == "urn:un:unece:uncefact:data:standard:QualifiedDataType:100" {
			return 30
		}
	case "Description":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 60
		}
	case "DueDateDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 28
		}
	case "DuePayableAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 67
		}
	case "EndDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 37
		}
	case "ExchangedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 7
		}
	case "ExchangedDocumentContext":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 19
		}
	case "ExemptionReason":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 91
		}
	case "FormattedIssueDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 31
		}
	case "GlobalID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 41
		}
	case "GrandTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 66
		}
	case "GrossPriceProductTradePrice":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 87
		}
	case "ID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 6
		}
	case "IncludedNote":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 39
		}
	case "IncludedSupplyChainTradeLineItem":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 8
		}
	case "InvoiceCurrencyCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 68
		}
	case "InvoiceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 21
		}
	case "InvoiceeTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 47
		}
	case "InvoicerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 48
		}
	case "IssueDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 24
		}
	case "IssuerAssignedID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 18
		}
	case "ItemSellerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 10
		}
	case "LineID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 90
		}
	case "LineStatusReasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 12
		}
	case "LineTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 75
		}
	case "Name":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 57
		}
	case "NetPriceProductTradePrice":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 84
		}
	case "OccurrenceDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 32
		}
	case "ParentLineID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 13
		}
	case "PayeeTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 43
		}
	case "PayerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 45
		}
	case "PostalTradeAddress":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 88
		}
	case "RateApplicablePercent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 56
		}
	case "ReferenceTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 16
		}
	case "RoundingAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 79
		}
	case "SalesAgentTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 46
		}
	case "SellerTaxRepresentativeTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 71
		}
	case "SellerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 4
		}
	case "ShipToTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 49
		}
	case "SpecifiedLegalOrganization":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 5
		}
	case "SpecifiedLineTradeAgreement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 9
		}
	case "SpecifiedLineTradeDelivery":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 38
		}
	case "SpecifiedLineTradeSettlement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 14
		}
	case "SpecifiedTaxRegistration":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 72
		}
	case "SpecifiedTradeAllowanceCharge":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 54
		}
	case "SpecifiedTradePaymentTerms":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 29
		}
	case "SpecifiedTradeProduct":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 59
		}
	case "SpecifiedTradeSettlementHeaderMonetarySummation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 64
		}
	case "SpecifiedTradeSettlementLineMonetarySummation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 81
		}
	case "StartDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 35
		}
	case "SubjectCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 40
		}
	case "SupplyChainTradeTransaction":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 2
		}
	case "TaxBasisTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 78
		}
	case "TaxCurrencyCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 69
		}
	case "TaxPointDate":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 26
		}
	case "TaxTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 70
		}
	case "TotalPrepaidAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 65
		}
	case "TypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 17
		}
	case "URIID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 52
		}
	case "URIUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 51
		}
	case "Value":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 61
		}
	case "ValueMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 62
		}
	}
	return 0
}

type globals struct {
	d                      *rt.Doc
	ix                     *rt.Index
	p52_sellerID           []rt.Node
	p52_invID              []rt.Node
	p52_nbSubinvoiceSeller rt.Dec
	h0v                    []rt.Node
	h0ok                   bool
}

func newGlobals(d *rt.Doc, ix *rt.Index) *globals {
	g := &globals{d: d, ix: ix}
	// $sellerID := /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID
	g.p52_sellerID = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 1), func(n1 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1, 2) }), func(n2 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2, 3) }), func(n3 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3, 4) }), func(n4 rt.Node) iter.Seq[rt.Node] { return ix.Children(n4, 5) }), func(n5 rt.Node) iter.Seq[rt.Node] { return ix.Children(n5, 6) }))
	// $invID := /rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:ID
	g.p52_invID = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 1), func(n6 rt.Node) iter.Seq[rt.Node] { return ix.Children(n6, 7) }), func(n7 rt.Node) iter.Seq[rt.Node] { return ix.Children(n7, 6) }))
	// $nbSubinvoiceSeller := count(//ram:IncludedSupplyChainTradeLineItem[ram:SpecifiedLineTradeAgreement/ram:ItemSellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID = $sellerID       and ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP' and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]/ram:SpecifiedLineTradeSettlement/ram:AdditionalReferencedDocument[(ram:ReferenceTypeCode = 'AFL') and (ram:TypeCode = '130') and (ram:IssuerAssignedID = $invID)])
	g.p52_nbSubinvoiceSeller = rt.Count(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 8), func(p8 rt.Node) bool {
		return ((rt.AnyStr2(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(p8, 9), func(n9 rt.Node) iter.Seq[rt.Node] { return ix.Children(n9, 10) }), func(n10 rt.Node) iter.Seq[rt.Node] { return ix.Children(n10, 5) }), func(n11 rt.Node) iter.Seq[rt.Node] { return ix.Children(n11, 6) })), d.Strings(rt.SliceSeq(g.p52_sellerID)), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p8, 11), func(n12 rt.Node) iter.Seq[rt.Node] { return ix.Children(n12, 12) })), "GROUP", rt.Eq)) && !rt.Exists(rt.FlatMap(ix.Children(p8, 11), func(n13 rt.Node) iter.Seq[rt.Node] { return ix.Children(n13, 13) })))
	}), func(n14 rt.Node) iter.Seq[rt.Node] { return ix.Children(n14, 14) }), func(n15 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n15, 15), func(p16 rt.Node) bool {
			return ((rt.AnyStr(d.Strings(ix.Children(p16, 16)), "AFL", rt.Eq) && rt.AnyStr(d.Strings(ix.Children(p16, 17)), "130", rt.Eq)) && rt.AnyStr2(d.Strings(ix.Children(p16, 18)), d.Strings(rt.SliceSeq(g.p52_invID)), rt.Eq))
		})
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

// xsl:function custom:is-valid-id-format
func fn_custom_is_valid_id_format(d *rt.Doc, ix *rt.Index, g *globals, p_id string) bool {
	_, _, _ = d, ix, g
	return (((re0.MatchString(rt.NormalizeSpace(p_id)) && !re1.MatchString(p_id)) && !strings.HasPrefix(p_id, " ")) && !strings.HasSuffix(p_id, " "))
}

// xsl:function custom:is-valid-date-format
func fn_custom_is_valid_date_format(d *rt.Doc, ix *rt.Index, g *globals, p_date string) bool {
	_, _, _ = d, ix, g
	v_shortDate_17 := rt.Substring(p_date, rt.DecInt(1), true, rt.DecInt(8))
	_ = v_shortDate_17
	v_isFormatValid_18 := re2.MatchString(v_shortDate_17)
	_ = v_isFormatValid_18
	v_year_19 := rt.ParseDec(rt.Substring(v_shortDate_17, rt.DecInt(1), true, rt.DecInt(4)))
	_ = v_year_19
	v_month_20 := rt.ParseDec(rt.Substring(v_shortDate_17, rt.DecInt(5), true, rt.DecInt(2)))
	_ = v_month_20
	v_day_21 := rt.ParseDec(rt.Substring(v_shortDate_17, rt.DecInt(7), true, rt.DecInt(2)))
	_ = v_day_21
	v_isLeapYear_22 := ((rt.CmpNum(rt.Mod(v_year_19, rt.DecInt(4)), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Mod(v_year_19, rt.DecInt(100)), rt.DecInt(0), rt.Ne)) || rt.CmpNum(rt.Mod(v_year_19, rt.DecInt(400)), rt.DecInt(0), rt.Eq))
	_ = v_isLeapYear_22
	v_maxDay_23 := func() rt.Dec {
		if rt.AnyNum(rt.Of(rt.DecInt(1), rt.DecInt(3), rt.DecInt(5), rt.DecInt(7), rt.DecInt(8), rt.DecInt(10), rt.DecInt(12)), v_month_20, rt.Flip(rt.Eq)) {
			return rt.DecInt(31)
		}
		return func() rt.Dec {
			if rt.AnyNum(rt.Of(rt.DecInt(4), rt.DecInt(6), rt.DecInt(9), rt.DecInt(11)), v_month_20, rt.Flip(rt.Eq)) {
				return rt.DecInt(30)
			}
			return func() rt.Dec {
				if rt.CmpNum(v_month_20, rt.DecInt(2), rt.Eq) && v_isLeapYear_22 {
					return rt.DecInt(29)
				}
				return func() rt.Dec {
					if rt.CmpNum(v_month_20, rt.DecInt(2), rt.Eq) {
						return rt.DecInt(28)
					}
					return rt.DecInt(0)
				}()
			}()
		}()
	}()
	_ = v_maxDay_23
	return (v_isFormatValid_18 && rt.CmpNum(v_day_21, v_maxDay_23, rt.Le))
}

// xsl:function custom:is-valid-document-type-code
func fn_custom_is_valid_document_type_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_document_type_codes_24 := "380 389 393 501 386 500 384 471 472 473 261 262 381 396 502 503"
	_ = v_document_type_codes_24
	return rt.AnyStr(rt.Tokenize(v_document_type_codes_24, re3), p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-billing-mode
func fn_custom_is_valid_billing_mode(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_billing_modes_25 := "B1 S1 M1 B2 S2 M2 S3 B4 S4 M4 S5 S6 B7 S7 B8 S8 M8 B9 S9 M9"
	_ = v_billing_modes_25
	return rt.AnyStr(rt.Tokenize(v_billing_modes_25, re3), p_code, rt.Flip(rt.Eq))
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
	v_eas_codes_26 := "AN AQ AS AU EM 0002 0007 0009 0037 0060 0088 0096 0097 0106        0130 0135 0142 0147 0151 0154 0158 0170 0177 0183 0184 0188 0190        0191 0192 0193 0194 0195 0196 0198 0199 0200 0201 0202 0203 0204        0205 0208 0209 0210 0211 0212 0213 0215 0216 0217 0218 0221 0225        0230 0235 0240 9910 9913 9914 9915 9918 9919 9920 9922 9923 9924        9925 9926 9927 9928 9929 9930 9931 9932 9933 9934 9935 9936 9937        9938 9939 9940 9941 9942 9943 9944 9945 9946 9947 9948 9949 9950        9951 9952 9953 9957 9959"
	_ = v_eas_codes_26
	return rt.AnyStr(rt.Tokenize(v_eas_codes_26, re3), p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-vat-category-code
func fn_custom_is_valid_vat_category_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_validCodes_27 := rt.Of("S", "E", "AE", "K", "G", "O", "Z")
	_ = v_validCodes_27
	return rt.AnyStr(v_validCodes_27, p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-vat-rate
func fn_custom_is_valid_vat_rate(d *rt.Doc, ix *rt.Index, g *globals, p_rate string) bool {
	_, _, _ = d, ix, g
	v_validRates_28 := rt.Of("0", "0.0", "0.00", "10", "10.0", "10.00", "13", "13.0", "13.00", "20", "20.0", "20.00", "8.5", "8.50", "19.6", "19.60", "2.1", "2.10", "5.5", "5.50", "7", "7.0", "7.00", "20.6", "20.60", "1.05", "0.9", "0.90", "1.75", "9.2", "9.20", "9.6", "9.60")
	_ = v_validRates_28
	return rt.AnyStr(v_validRates_28, p_rate, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-attachment-code
func fn_custom_is_valid_attachment_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_validCodes_29 := rt.Of("RIB", "LISIBLE", "FEUILLE_DE_STYLE", "PJA", "BORDEREAU_SUIVI", "DOCUMENT_ANNEXE", "BON_LIVRAISON", "BON_COMMANDE", "BORDEREAU_SUIVI_VALIDATION", "ETAT_ACOMPTE", "FACTURE_PAIEMENT_DIRECT", "RECAPITULATIF_COTRAITANCE")
	_ = v_validCodes_29
	return rt.AnyStr(v_validCodes_29, p_code, rt.Flip(rt.Eq))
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
	return (rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(p_context, func(n30 rt.Node) iter.Seq[rt.Node] { return ix.Children(n30, 19) }), func(n31 rt.Node) iter.Seq[rt.Node] { return ix.Children(n31, 20) }), func(n32 rt.Node) iter.Seq[rt.Node] { return ix.Children(n32, 6) })) && rt.AnyStr(rt.Of("S8", "B8", "M8", "S9", "B9", "M9"), rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(p_context, func(n33 rt.Node) iter.Seq[rt.Node] { return ix.Children(n33, 19) }), func(n34 rt.Node) iter.Seq[rt.Node] { return ix.Children(n34, 20) }), func(n35 rt.Node) iter.Seq[rt.Node] { return ix.Children(n35, 6) }))), rt.Flip(rt.Eq)))
}

// xsl:function custom:isSpecialContractMV
func fn_custom_isSpecialContractMV(d *rt.Doc, ix *rt.Index, g *globals, p_context iter.Seq[rt.Node]) bool {
	_, _, _ = d, ix, g
	return (rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(p_context, func(n36 rt.Node) iter.Seq[rt.Node] { return ix.Children(n36, 19) }), func(n37 rt.Node) iter.Seq[rt.Node] { return ix.Children(n37, 20) }), func(n38 rt.Node) iter.Seq[rt.Node] { return ix.Children(n38, 6) })) && rt.AnyStr(rt.Of("S8", "B8", "M8"), rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(p_context, func(n39 rt.Node) iter.Seq[rt.Node] { return ix.Children(n39, 19) }), func(n40 rt.Node) iter.Seq[rt.Node] { return ix.Children(n40, 20) }), func(n41 rt.Node) iter.Seq[rt.Node] { return ix.Children(n41, 6) }))), rt.Flip(rt.Eq)))
}

// xsl:function custom:isSpecialContractBD
func fn_custom_isSpecialContractBD(d *rt.Doc, ix *rt.Index, g *globals, p_context iter.Seq[rt.Node]) bool {
	_, _, _ = d, ix, g
	return (rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(p_context, func(n42 rt.Node) iter.Seq[rt.Node] { return ix.Children(n42, 19) }), func(n43 rt.Node) iter.Seq[rt.Node] { return ix.Children(n43, 20) }), func(n44 rt.Node) iter.Seq[rt.Node] { return ix.Children(n44, 6) })) && rt.AnyStr(rt.Of("S9", "B9", "M9"), rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(p_context, func(n45 rt.Node) iter.Seq[rt.Node] { return ix.Children(n45, 19) }), func(n46 rt.Node) iter.Seq[rt.Node] { return ix.Children(n46, 20) }), func(n47 rt.Node) iter.Seq[rt.Node] { return ix.Children(n47, 6) }))), rt.Flip(rt.Eq)))
}

// contexte : rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:ID
func m1(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool {
		p48, ok := d.Parent(node)
		return ok && ((ix.Code(p48) == 7) && func() bool { p49, ok := d.Parent(p48); return ok && (ix.Code(p49) == 1) }())
	}())
}

func r1(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-01_BT-1] string-length(.) le 35
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(35), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-01_BT-1", Flag: "warning", Message: "BR-FR-01/BT-1 : L'identifiant de facture (ram:ID) ne doit pas dépasser 35 caractères. Valeur actuelle : \"{.}\". Veuillez vérifier que l'identifiant respecte cette limite.", Location: d.Location(c0)})
	}
	// [BR-FR-02_BT-1] custom:is-valid-id-format(.)
	if !(fn_custom_is_valid_id_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-02_BT-1", Flag: "warning", Message: "BR-FR-02/BT-1 : L'identifiant de facture (ram:ID) contient des caractères non autorisés. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles + - _ / sont autorisés, sans espaces.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceReferencedDocument/ram:IssuerAssignedID
func m2(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && func() bool {
		p50, ok := d.Parent(node)
		return ok && ((ix.Code(p50) == 21) && func() bool {
			p51, ok := d.Parent(p50)
			return ok && ((ix.Code(p51) == 22) && func() bool {
				p52, ok := d.Parent(p51)
				return ok && ((ix.Code(p52) == 2) && func() bool { p53, ok := d.Parent(p52); return ok && (ix.Code(p53) == 1) }())
			}())
		}())
	}())
}

func r2(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-01_BT-25] string-length(.) le 35
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(35), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-01_BT-25", Flag: "warning", Message: "BR-FR-01/BT-25 : L'identifiant de facture référencée (ram:IssuerAssignedID) ne doit pas dépasser 35 caractères. Valeur actuelle : \"{.}\". Veuillez vérifier que l'identifiant respecte cette limite.", Location: d.Location(c0)})
	}
	// [BR-FR-02_BT-25] custom:is-valid-id-format(.)
	if !(fn_custom_is_valid_id_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-02_BT-25", Flag: "warning", Message: "BR-FR-02/BT-25 : L'identifiant de facture référencée (ram:IssuerAssignedID) contient des caractères non autorisés. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles + - _ / sont autorisés, sans espaces.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:InvoiceReferencedDocument/ram:IssuerAssignedID
func m3(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && func() bool {
		p54, ok := d.Parent(node)
		return ok && ((ix.Code(p54) == 21) && func() bool {
			p55, ok := d.Parent(p54)
			return ok && ((ix.Code(p55) == 14) && func() bool {
				p56, ok := d.Parent(p55)
				return ok && ((ix.Code(p56) == 8) && func() bool {
					p57, ok := d.Parent(p56)
					return ok && ((ix.Code(p57) == 2) && func() bool { p58, ok := d.Parent(p57); return ok && (ix.Code(p58) == 1) }())
				}())
			}())
		}())
	}())
}

func r3(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-01_EXT-FR-FE-136] string-length(.) le 35
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(35), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-01_EXT-FR-FE-136", Flag: "warning", Message: "BR-FR-01/EXT-FR-FE-136 : L'identifiant de facture référencée en ligne (ram:IssuerAssignedID) ne doit pas dépasser 35 caractères. Valeur actuelle : \"{.}\". Veuillez vérifier que l'identifiant respecte cette limite.", Location: d.Location(c0)})
	}
	// [BR-FR-02_EXT-FR-FE-136] custom:is-valid-id-format(.)
	if !(fn_custom_is_valid_id_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-02_EXT-FR-FE-136", Flag: "warning", Message: "BR-FR-02/EXT-FR-FE-136 : L'identifiant de facture référencée en ligne (ram:IssuerAssignedID) contient des caractères non autorisés. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles + - _ / sont autorisés, sans espaces.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:IssueDateTime/udt:DateTimeString
func m4(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && func() bool {
		p59, ok := d.Parent(node)
		return ok && ((ix.Code(p59) == 24) && func() bool {
			p60, ok := d.Parent(p59)
			return ok && ((ix.Code(p60) == 7) && func() bool { p61, ok := d.Parent(p60); return ok && (ix.Code(p61) == 1) }())
		}())
	}())
}

func r4(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-2] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-2", Flag: "warning", Message: "BR-FR-03/BT-2 : La date d’émission (udt:DateTimeString) doit contenir une année comprise entre 2000 et 2099, au format AAAAMMJJ. Valeur actuelle : \"{.}\". Veuillez vérifier que l’année est correcte et que le format est conforme.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:TaxPointDate/udt:DateString
func m5(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 25) && func() bool {
		p62, ok := d.Parent(node)
		return ok && ((ix.Code(p62) == 26) && func() bool {
			p63, ok := d.Parent(p62)
			return ok && ((ix.Code(p63) == 27) && func() bool {
				p64, ok := d.Parent(p63)
				return ok && ((ix.Code(p64) == 22) && func() bool {
					p65, ok := d.Parent(p64)
					return ok && ((ix.Code(p65) == 2) && func() bool { p66, ok := d.Parent(p65); return ok && (ix.Code(p66) == 1) }())
				}())
			}())
		}())
	}())
}

func r5(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-7] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-7", Flag: "warning", Message: "BR-FR-03/BT-7 : La date de fait générateur de la taxe (udt:DateString) doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradePaymentTerms/ram:DueDateDateTime/udt:DateTimeString
func m6(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && func() bool {
		p67, ok := d.Parent(node)
		return ok && ((ix.Code(p67) == 28) && func() bool {
			p68, ok := d.Parent(p67)
			return ok && ((ix.Code(p68) == 29) && func() bool {
				p69, ok := d.Parent(p68)
				return ok && ((ix.Code(p69) == 22) && func() bool {
					p70, ok := d.Parent(p69)
					return ok && ((ix.Code(p70) == 2) && func() bool { p71, ok := d.Parent(p70); return ok && (ix.Code(p71) == 1) }())
				}())
			}())
		}())
	}())
}

func r6(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-9] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-9", Flag: "warning", Message: "BR-FR-03/BT-9 : La date d’échéance (udt:DateTimeString) doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceReferencedDocument/ram:FormattedIssueDateTime/qdt:DateTimeString
func m7(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 30) && func() bool {
		p72, ok := d.Parent(node)
		return ok && ((ix.Code(p72) == 31) && func() bool {
			p73, ok := d.Parent(p72)
			return ok && ((ix.Code(p73) == 21) && func() bool {
				p74, ok := d.Parent(p73)
				return ok && ((ix.Code(p74) == 22) && func() bool {
					p75, ok := d.Parent(p74)
					return ok && ((ix.Code(p75) == 2) && func() bool { p76, ok := d.Parent(p75); return ok && (ix.Code(p76) == 1) }())
				}())
			}())
		}())
	}())
}

func r7(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-26] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-26", Flag: "warning", Message: "BR-FR-03/BT-26 : La date d’émission de la facture référencée (qdt:DateTimeString) doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ActualDeliverySupplyChainEvent/ram:OccurrenceDateTime/udt:DateTimeString
func m8(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && func() bool {
		p77, ok := d.Parent(node)
		return ok && ((ix.Code(p77) == 32) && func() bool {
			p78, ok := d.Parent(p77)
			return ok && ((ix.Code(p78) == 33) && func() bool {
				p79, ok := d.Parent(p78)
				return ok && ((ix.Code(p79) == 34) && func() bool {
					p80, ok := d.Parent(p79)
					return ok && ((ix.Code(p80) == 2) && func() bool { p81, ok := d.Parent(p80); return ok && (ix.Code(p81) == 1) }())
				}())
			}())
		}())
	}())
}

func r8(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-72] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-72", Flag: "warning", Message: "BR-FR-03/BT-72 : La date de livraison effective (udt:DateTimeString) doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:BillingSpecifiedPeriod/ram:StartDateTime/udt:DateTimeString
func m9(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && func() bool {
		p82, ok := d.Parent(node)
		return ok && ((ix.Code(p82) == 35) && func() bool {
			p83, ok := d.Parent(p82)
			return ok && ((ix.Code(p83) == 36) && func() bool {
				p84, ok := d.Parent(p83)
				return ok && ((ix.Code(p84) == 22) && func() bool {
					p85, ok := d.Parent(p84)
					return ok && ((ix.Code(p85) == 2) && func() bool { p86, ok := d.Parent(p85); return ok && (ix.Code(p86) == 1) }())
				}())
			}())
		}())
	}())
}

func r9(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-73] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-73", Flag: "warning", Message: "BR-FR-03/BT-73 : La date de début de période de facturation (udt:DateTimeString) doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:BillingSpecifiedPeriod/ram:EndDateTime/udt:DateTimeString
func m10(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && func() bool {
		p87, ok := d.Parent(node)
		return ok && ((ix.Code(p87) == 37) && func() bool {
			p88, ok := d.Parent(p87)
			return ok && ((ix.Code(p88) == 36) && func() bool {
				p89, ok := d.Parent(p88)
				return ok && ((ix.Code(p89) == 22) && func() bool {
					p90, ok := d.Parent(p89)
					return ok && ((ix.Code(p90) == 2) && func() bool { p91, ok := d.Parent(p90); return ok && (ix.Code(p91) == 1) }())
				}())
			}())
		}())
	}())
}

func r10(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_BT-74] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_BT-74", Flag: "warning", Message: "BR-FR-03/BT-74 : La date de fin de période de facturation (udt:DateTimeString) doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:InvoiceReferencedDocument/ram:FormattedIssueDateTime/qdt:DateTimeString
func m11(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 30) && func() bool {
		p92, ok := d.Parent(node)
		return ok && ((ix.Code(p92) == 31) && func() bool {
			p93, ok := d.Parent(p92)
			return ok && ((ix.Code(p93) == 21) && func() bool {
				p94, ok := d.Parent(p93)
				return ok && ((ix.Code(p94) == 14) && func() bool {
					p95, ok := d.Parent(p94)
					return ok && ((ix.Code(p95) == 8) && func() bool {
						p96, ok := d.Parent(p95)
						return ok && ((ix.Code(p96) == 2) && func() bool { p97, ok := d.Parent(p96); return ok && (ix.Code(p97) == 1) }())
					}())
				}())
			}())
		}())
	}())
}

func r11(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_EXT-FR-FE-138] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_EXT-FR-FE-138", Flag: "warning", Message: "BR-FR-03/EXT-FR-FE-138 : La date d’émission de la facture référencée en ligne (qdt:DateTimeString) doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeDelivery/ram:ActualDeliverySupplyChainEvent/ram:OccurrenceDateTime/udt:DateTimeString
func m12(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && func() bool {
		p98, ok := d.Parent(node)
		return ok && ((ix.Code(p98) == 32) && func() bool {
			p99, ok := d.Parent(p98)
			return ok && ((ix.Code(p99) == 33) && func() bool {
				p100, ok := d.Parent(p99)
				return ok && ((ix.Code(p100) == 38) && func() bool {
					p101, ok := d.Parent(p100)
					return ok && ((ix.Code(p101) == 8) && func() bool {
						p102, ok := d.Parent(p101)
						return ok && ((ix.Code(p102) == 2) && func() bool { p103, ok := d.Parent(p102); return ok && (ix.Code(p103) == 1) }())
					}())
				}())
			}())
		}())
	}())
}

func r12(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_EXT-FR-FE-158] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_EXT-FR-FE-158", Flag: "warning", Message: "BR-FR-03/EXT-FR-FE-158 : La date de livraison effective en ligne (udt:DateTimeString) doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:BillingSpecifiedPeriod/ram:StartDateTime/udt:DateTimeString
func m13(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && func() bool {
		p104, ok := d.Parent(node)
		return ok && ((ix.Code(p104) == 35) && func() bool {
			p105, ok := d.Parent(p104)
			return ok && ((ix.Code(p105) == 36) && func() bool {
				p106, ok := d.Parent(p105)
				return ok && ((ix.Code(p106) == 14) && func() bool {
					p107, ok := d.Parent(p106)
					return ok && ((ix.Code(p107) == 8) && func() bool {
						p108, ok := d.Parent(p107)
						return ok && ((ix.Code(p108) == 2) && func() bool { p109, ok := d.Parent(p108); return ok && (ix.Code(p109) == 1) }())
					}())
				}())
			}())
		}())
	}())
}

func r13(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_EXT-FR-FE-134] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_EXT-FR-FE-134", Flag: "warning", Message: "BR-FR-03/BT-134 : La date de début de période de facturation en ligne (udt:DateTimeString) doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:BillingSpecifiedPeriod/ram:EndDateTime/udt:DateTimeString
func m14(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && func() bool {
		p110, ok := d.Parent(node)
		return ok && ((ix.Code(p110) == 37) && func() bool {
			p111, ok := d.Parent(p110)
			return ok && ((ix.Code(p111) == 36) && func() bool {
				p112, ok := d.Parent(p111)
				return ok && ((ix.Code(p112) == 14) && func() bool {
					p113, ok := d.Parent(p112)
					return ok && ((ix.Code(p113) == 8) && func() bool {
						p114, ok := d.Parent(p113)
						return ok && ((ix.Code(p114) == 2) && func() bool { p115, ok := d.Parent(p114); return ok && (ix.Code(p115) == 1) }())
					}())
				}())
			}())
		}())
	}())
}

func r14(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-03_EXT-FR-FE-135] custom:is-valid-date-format(.)
	if !(fn_custom_is_valid_date_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-03_EXT-FR-FE-135", Flag: "warning", Message: "BR-FR-03/BT-135 : La date de fin de période de facturation en ligne (udt:DateTimeString) doit contenir une année entre 2000 et 2099. Valeur actuelle : \"{.}\". Veuillez vérifier la validité de la date.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:TypeCode
func m15(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 17) && func() bool {
		p116, ok := d.Parent(node)
		return ok && ((ix.Code(p116) == 7) && func() bool { p117, ok := d.Parent(p116); return ok && (ix.Code(p117) == 1) }())
	}())
}

func r15(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-04_BT-3] custom:is-valid-document-type-code(.)
	if !(fn_custom_is_valid_document_type_code(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-04_BT-3", Flag: "warning", Message: "BR-FR-04/BT-3 : Le code type de document (ram:TypeCode) n’est pas autorisé. Valeurs acceptées : 380, 389, 393, 501, 386, 500, 384, 471, 472, 473, 261, 262, 381, 396, 502, 503. Valeur actuelle : \"{.}\". Veuillez utiliser un code conforme à la liste autorisée. Les autres codes définis dans la norme UNTDID 1001 ne doivent pas être utilisés.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceReferencedDocument/ram:TypeCode
func m16(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 17) && func() bool {
		p118, ok := d.Parent(node)
		return ok && ((ix.Code(p118) == 21) && func() bool {
			p119, ok := d.Parent(p118)
			return ok && ((ix.Code(p119) == 22) && func() bool {
				p120, ok := d.Parent(p119)
				return ok && ((ix.Code(p120) == 2) && func() bool { p121, ok := d.Parent(p120); return ok && (ix.Code(p121) == 1) }())
			}())
		}())
	}())
}

func r16(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-04_EXT-FR-FE-02] custom:is-valid-document-type-code(.)
	if !(fn_custom_is_valid_document_type_code(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-04_EXT-FR-FE-02", Flag: "warning", Message: "BR-FR-04/EXT-FR-FE-02 : Le code type de document référencé (ram:TypeCode) n’est pas autorisé. Valeurs acceptées : 380, 389, 393, 501, 386, 500, 384, 471, 472, 473, 261, 262, 381, 396, 502, 503. Valeur actuelle : \"{.}\". Veuillez utiliser un code conforme à la liste autorisée.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:InvoiceReferencedDocument/ram:TypeCode
func m17(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 17) && func() bool {
		p122, ok := d.Parent(node)
		return ok && ((ix.Code(p122) == 21) && func() bool {
			p123, ok := d.Parent(p122)
			return ok && ((ix.Code(p123) == 14) && func() bool {
				p124, ok := d.Parent(p123)
				return ok && ((ix.Code(p124) == 8) && func() bool {
					p125, ok := d.Parent(p124)
					return ok && ((ix.Code(p125) == 2) && func() bool { p126, ok := d.Parent(p125); return ok && (ix.Code(p126) == 1) }())
				}())
			}())
		}())
	}())
}

func r17(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-04_EXT-FR-FE-137] custom:is-valid-document-type-code(.)
	if !(fn_custom_is_valid_document_type_code(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-04_EXT-FR-FE-137", Flag: "warning", Message: "BR-FR-04/EXT-FR-FE-137 : Le code type de document référencé en ligne (ram:TypeCode) n’est pas autorisé. Valeurs acceptées : 380, 389, 393, 501, 386, 500, 384, 471, 472, 473, 261, 262, 381, 396, 502, 503. Valeur actuelle : \"{.}\". Veuillez utiliser un code conforme à la liste autorisée.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:ExchangedDocument
func m18(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 7) && func() bool { p127, ok := d.Parent(node); return ok && (ix.Code(p127) == 1) }())
}

func r18(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $notes := ram:IncludedNote
	v_notes := ix.Children(c0, 39)
	_ = v_notes
	// [BR-FR-05_BT-22_PMT] exists($notes[ram:SubjectCode = 'PMT'])
	if !(rt.Exists(rt.Filter(v_notes, func(p128 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p128, 40)), "PMT", rt.Eq) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-05_BT-22_PMT", Flag: "warning", Message: "BR-FR-05/BT-22 : La mention relative aux frais de recouvrement (code PMT) est absente. Elle est obligatoire dans les notes (BG-1).", Location: d.Location(c0)})
	}
	// [BR-FR-05_BT-22_PMD] exists($notes[ram:SubjectCode = 'PMD'])
	if !(rt.Exists(rt.Filter(v_notes, func(p129 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p129, 40)), "PMD", rt.Eq) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-05_BT-22_PMD", Flag: "warning", Message: "BR-FR-05/BT-22 : La mention relative aux pénalités de retard (code PMD) est absente. Elle est obligatoire dans les notes (BG-1).", Location: d.Location(c0)})
	}
	// [BR-FR-05_BT-22_AAB] exists($notes[ram:SubjectCode = 'AAB'])
	if !(rt.Exists(rt.Filter(v_notes, func(p130 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p130, 40)), "AAB", rt.Eq) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-05_BT-22_AAB", Flag: "warning", Message: "BR-FR-05/BT-22 : La mention relative à l’escompte ou à son absence (code AAB) est absente. Elle est obligatoire dans les notes (BG-1).", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:ExchangedDocument
func m19(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 7) && func() bool { p131, ok := d.Parent(node); return ok && (ix.Code(p131) == 1) }())
}

func r19(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $notes := ram:IncludedNote
	v_notes := ix.Children(c0, 39)
	_ = v_notes
	// [BR-FR-06_BT-21_PMT] count($notes[ram:SubjectCode = 'PMT']) le 1
	if !(rt.CmpNum(rt.Count(rt.Filter(v_notes, func(p132 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p132, 40)), "PMT", rt.Eq) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-06_BT-21_PMT", Flag: "warning", Message: "BR-FR-06/BT-21 : Le code sujet PMT (indemnité forfaitaire pour frais de recouvrement) ne doit apparaître qu'une seule fois dans les notes (BG-1).", Location: d.Location(c0)})
	}
	// [BR-FR-06_BT-21_PMD] count($notes[ram:SubjectCode = 'PMD']) le 1
	if !(rt.CmpNum(rt.Count(rt.Filter(v_notes, func(p133 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p133, 40)), "PMD", rt.Eq) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-06_BT-21_PMD", Flag: "warning", Message: "BR-FR-06/BT-21 : Le code sujet PMD (pénalités de retard) ne doit apparaître qu'une seule fois dans les notes (BG-1).", Location: d.Location(c0)})
	}
	// [BR-FR-06_BT-21_AAB] count($notes[ram:SubjectCode = 'AAB']) le 1
	if !(rt.CmpNum(rt.Count(rt.Filter(v_notes, func(p134 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p134, 40)), "AAB", rt.Eq) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-06_BT-21_AAB", Flag: "warning", Message: "BR-FR-06/BT-21 : Le code sujet AAB (mention d’escompte ou d’absence d’escompte) ne doit apparaître qu'une seule fois dans les notes (BG-1).", Location: d.Location(c0)})
	}
	// [BR-FR-06_BT-21_TXD] count($notes[ram:SubjectCode = 'TXD']) le 1
	if !(rt.CmpNum(rt.Count(rt.Filter(v_notes, func(p135 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p135, 40)), "TXD", rt.Eq) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-06_BT-21_TXD", Flag: "warning", Message: "BR-FR-06/BT-21 : Le code sujet TXD (mention de taxe) ne doit apparaître qu'une seule fois dans les notes (BG-1).", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:ExchangedDocumentContext
func m20(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool { p136, ok := d.Parent(node); return ok && (ix.Code(p136) == 1) }())
}

func r20(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-08_BT-23] custom:is-valid-billing-mode(ram:BusinessProcessSpecifiedDocumentContextParameter/ram:ID) and exists(ram:BusinessProcessSpecifiedDocumentContextParameter/ram:ID)
	if !(fn_custom_is_valid_billing_mode(d, ix, g, d.FirstString(rt.FlatMap(ix.Children(c0, 20), func(n137 rt.Node) iter.Seq[rt.Node] { return ix.Children(n137, 6) }))) && rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n138 rt.Node) iter.Seq[rt.Node] { return ix.Children(n138, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-08_BT-23", Flag: "warning", Message: "BR-FR-08/BT-23 : La valeur du mode de facturation (ram:ID) est absente ou n’est pas autorisée. Valeurs acceptées : B1, S1, M1, B2, S2, M2, S3, B4, S4, M4, S5, S6, B7, S7, B8, S8, M8, B9, S9, M9. Valeur actuelle : \"{ram:BusinessProcessSpecifiedDocumentContextParameter/ram:ID}\". Veuillez utiliser une valeur conforme à la liste des modes de facturation autorisés.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty
func m21(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool {
		p139, ok := d.Parent(node)
		return ok && ((ix.Code(p139) == 3) && func() bool {
			p140, ok := d.Parent(p139)
			return ok && ((ix.Code(p140) == 2) && func() bool { p141, ok := d.Parent(p140); return ok && (ix.Code(p141) == 1) }())
		}())
	}())
}

func r21(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := ram:GlobalID[@schemeID='0009']
	v_siret := rt.Filter(ix.Children(c0, 41), func(p142 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p142, "", "schemeID"), "0009", rt.Eq) })
	_ = v_siret
	// $siren := ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002']
	v_siren := rt.FlatMap(ix.Children(c0, 5), func(n143 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n143, 6), func(p144 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p144, "", "schemeID"), "0002", rt.Eq) })
	})
	_ = v_siren
	// [BR-FR-09_BT-29] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), d.FirstString(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_BT-29", Flag: "warning", Message: "BR-FR-09/BT-29 : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty
func m22(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 42) && func() bool {
		p145, ok := d.Parent(node)
		return ok && ((ix.Code(p145) == 3) && func() bool {
			p146, ok := d.Parent(p145)
			return ok && ((ix.Code(p146) == 2) && func() bool { p147, ok := d.Parent(p146); return ok && (ix.Code(p147) == 1) }())
		}())
	}())
}

func r22(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := ram:GlobalID[@schemeID='0009']
	v_siret := rt.Filter(ix.Children(c0, 41), func(p148 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p148, "", "schemeID"), "0009", rt.Eq) })
	_ = v_siret
	// $siren := ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002']
	v_siren := rt.FlatMap(ix.Children(c0, 5), func(n149 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n149, 6), func(p150 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p150, "", "schemeID"), "0002", rt.Eq) })
	})
	_ = v_siren
	// [BR-FR-09_BT-46] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), d.FirstString(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_BT-46", Flag: "warning", Message: "BR-FR-09/BT-46 : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayeeTradeParty
func m23(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 43) && func() bool {
		p151, ok := d.Parent(node)
		return ok && ((ix.Code(p151) == 22) && func() bool {
			p152, ok := d.Parent(p151)
			return ok && ((ix.Code(p152) == 2) && func() bool { p153, ok := d.Parent(p152); return ok && (ix.Code(p153) == 1) }())
		}())
	}())
}

func r23(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := ram:GlobalID[@schemeID='0009']
	v_siret := rt.Filter(ix.Children(c0, 41), func(p154 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p154, "", "schemeID"), "0009", rt.Eq) })
	_ = v_siret
	// $siren := if (string(ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'])) then ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'] else substring($siret, 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 5), func(n155 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n155, 6), func(p156 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p156, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 5), func(n157 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n157, 6), func(p158 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p158, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(v_siret), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_BT-60] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_BT-60", Flag: "warning", Message: "BR-FR-09/BT-60 : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerAgentTradeParty
func m24(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 44) && func() bool {
		p159, ok := d.Parent(node)
		return ok && ((ix.Code(p159) == 3) && func() bool {
			p160, ok := d.Parent(p159)
			return ok && ((ix.Code(p160) == 2) && func() bool { p161, ok := d.Parent(p160); return ok && (ix.Code(p161) == 1) }())
		}())
	}())
}

func r24(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := ram:GlobalID[@schemeID='0009']
	v_siret := rt.Filter(ix.Children(c0, 41), func(p162 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p162, "", "schemeID"), "0009", rt.Eq) })
	_ = v_siret
	// $siren := if (string(ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'])) then ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'] else substring($siret, 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 5), func(n163 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n163, 6), func(p164 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p164, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 5), func(n165 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n165, 6), func(p166 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p166, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(v_siret), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_EXT-FR-FE-06] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_EXT-FR-FE-06", Flag: "warning", Message: "BR-FR-09/EXT-FR-FE-06 : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayerTradeParty
func m25(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 45) && func() bool {
		p167, ok := d.Parent(node)
		return ok && ((ix.Code(p167) == 22) && func() bool {
			p168, ok := d.Parent(p167)
			return ok && ((ix.Code(p168) == 2) && func() bool { p169, ok := d.Parent(p168); return ok && (ix.Code(p169) == 1) }())
		}())
	}())
}

func r25(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := ram:GlobalID[@schemeID='0009']
	v_siret := rt.Filter(ix.Children(c0, 41), func(p170 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p170, "", "schemeID"), "0009", rt.Eq) })
	_ = v_siret
	// $siren := if (string(ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'])) then ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'] else substring($siret, 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 5), func(n171 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n171, 6), func(p172 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p172, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 5), func(n173 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n173, 6), func(p174 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p174, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(v_siret), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_EXT-FR-FE-46] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_EXT-FR-FE-46", Flag: "warning", Message: "BR-FR-09/EXT-FR-FE-46 : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SalesAgentTradeParty
func m26(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 46) && func() bool {
		p175, ok := d.Parent(node)
		return ok && ((ix.Code(p175) == 3) && func() bool {
			p176, ok := d.Parent(p175)
			return ok && ((ix.Code(p176) == 2) && func() bool { p177, ok := d.Parent(p176); return ok && (ix.Code(p177) == 1) }())
		}())
	}())
}

func r26(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := ram:GlobalID[@schemeID='0009']
	v_siret := rt.Filter(ix.Children(c0, 41), func(p178 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p178, "", "schemeID"), "0009", rt.Eq) })
	_ = v_siret
	// $siren := if (string(ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'])) then ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'] else substring($siret, 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 5), func(n179 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n179, 6), func(p180 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p180, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 5), func(n181 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n181, 6), func(p182 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p182, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(v_siret), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_EXT-FR-FE-69] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_EXT-FR-FE-69", Flag: "warning", Message: "BR-FR-09/EXT-FR-FE-69 : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceeTradeParty
func m27(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && func() bool {
		p183, ok := d.Parent(node)
		return ok && ((ix.Code(p183) == 22) && func() bool {
			p184, ok := d.Parent(p183)
			return ok && ((ix.Code(p184) == 2) && func() bool { p185, ok := d.Parent(p184); return ok && (ix.Code(p185) == 1) }())
		}())
	}())
}

func r27(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := ram:GlobalID[@schemeID='0009']
	v_siret := rt.Filter(ix.Children(c0, 41), func(p186 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p186, "", "schemeID"), "0009", rt.Eq) })
	_ = v_siret
	// $siren := if (string(ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'])) then ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'] else substring($siret, 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 5), func(n187 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n187, 6), func(p188 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p188, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 5), func(n189 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n189, 6), func(p190 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p190, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(v_siret), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_EXT-FR-FE-92] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_EXT-FR-FE-92", Flag: "warning", Message: "BR-FR-09/EXT-FR-FE-92 : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoicerTradeParty
func m28(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 48) && func() bool {
		p191, ok := d.Parent(node)
		return ok && ((ix.Code(p191) == 22) && func() bool {
			p192, ok := d.Parent(p191)
			return ok && ((ix.Code(p192) == 2) && func() bool { p193, ok := d.Parent(p192); return ok && (ix.Code(p193) == 1) }())
		}())
	}())
}

func r28(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := ram:GlobalID[@schemeID='0009']
	v_siret := rt.Filter(ix.Children(c0, 41), func(p194 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p194, "", "schemeID"), "0009", rt.Eq) })
	_ = v_siret
	// $siren := if (string(ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'])) then ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'] else substring($siret, 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 5), func(n195 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n195, 6), func(p196 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p196, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 5), func(n197 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n197, 6), func(p198 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p198, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(v_siret), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_EXT-FR-FE-115] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_EXT-FR-FE-115", Flag: "warning", Message: "BR-FR-09/EXT-FR-FE-115 : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty
func m29(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 49) && func() bool {
		p199, ok := d.Parent(node)
		return ok && ((ix.Code(p199) == 34) && func() bool {
			p200, ok := d.Parent(p199)
			return ok && ((ix.Code(p200) == 2) && func() bool { p201, ok := d.Parent(p200); return ok && (ix.Code(p201) == 1) }())
		}())
	}())
}

func r29(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := ram:GlobalID[@schemeID='0009']
	v_siret := rt.Filter(ix.Children(c0, 41), func(p202 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p202, "", "schemeID"), "0009", rt.Eq) })
	_ = v_siret
	// $siren := if (string(ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'])) then ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'] else substring($siret, 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 5), func(n203 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n203, 6), func(p204 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p204, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 5), func(n205 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n205, 6), func(p206 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p206, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(v_siret), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_BT-71] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_BT-71", Flag: "warning", Message: "BR-FR-09/BT-71 : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeDelivery/ram:ShipToTradeParty
func m30(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 49) && func() bool {
		p207, ok := d.Parent(node)
		return ok && ((ix.Code(p207) == 38) && func() bool {
			p208, ok := d.Parent(p207)
			return ok && ((ix.Code(p208) == 8) && func() bool {
				p209, ok := d.Parent(p208)
				return ok && ((ix.Code(p209) == 2) && func() bool { p210, ok := d.Parent(p209); return ok && (ix.Code(p210) == 1) }())
			}())
		}())
	}())
}

func r30(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siret := ram:GlobalID[@schemeID='0009']
	v_siret := rt.Filter(ix.Children(c0, 41), func(p211 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p211, "", "schemeID"), "0009", rt.Eq) })
	_ = v_siret
	// $siren := if (string(ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'])) then ram:SpecifiedLegalOrganization/ram:ID[@schemeID='0002'] else substring($siret, 1, 9)
	v_siren := rt.IfSeq((d.FirstString(rt.FlatMap(ix.Children(c0, 5), func(n212 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n212, 6), func(p213 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p213, "", "schemeID"), "0002", rt.Eq) })
	})) != ""), d.Strings(rt.FlatMap(ix.Children(c0, 5), func(n214 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n214, 6), func(p215 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p215, "", "schemeID"), "0002", rt.Eq) })
	})), rt.Once(rt.Substring(d.FirstString(v_siret), rt.DecInt(1), true, rt.DecInt(9))))
	_ = v_siren
	// [BR-FR-09_EXT-FR-FE-146] not($siret) or custom:check-siret-siren-coherence($siret[1], $siren)
	if !(!rt.Exists(v_siret) || fn_custom_check_siret_siren_coherence(d, ix, g, d.FirstString(rt.Nth(v_siret, 0)), rt.FirstStr(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-09_EXT-FR-FE-146", Flag: "warning", Message: "BR-FR-09/EXT-FR-FE-146 : Le SIRET doit contenir 14 chiffres et commencer par le SIREN. SIRET : \"{$siret}\", SIREN : \"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m31(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r31(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $siren := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID[@schemeID = '0002']
	v_siren := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n216 rt.Node) iter.Seq[rt.Node] { return ix.Children(n216, 3) }), func(n217 rt.Node) iter.Seq[rt.Node] { return ix.Children(n217, 4) }), func(n218 rt.Node) iter.Seq[rt.Node] { return ix.Children(n218, 5) }), func(n219 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n219, 6), func(p220 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p220, "", "schemeID"), "0002", rt.Eq) })
	})
	_ = v_siren
	// [BR-FR-10_BT-30] $siren and matches(normalize-space($siren), '^\d{9}$')
	if !(rt.Exists(v_siren) && re12.MatchString(rt.NormalizeSpace(d.FirstString(v_siren)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-10_BT-30", Flag: "warning", Message: "BR-FR-10/BT-30 : Le SIREN du vendeur (ram:ID) est obligatoire et doit être composé exactement de 9 chiffres. Valeur actuelle : \"{$siren}\". Veuillez renseigner un identifiant SIREN valide.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m32(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r32(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $barTreatment := rsm:ExchangedDocument/ram:IncludedNote[ram:SubjectCode = 'BAR']/ram:Content
	v_barTreatment := rt.FlatMap(rt.FlatMap(ix.Children(c0, 7), func(n221 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n221, 39), func(p222 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p222, 40)), "BAR", rt.Eq) })
	}), func(n223 rt.Node) iter.Seq[rt.Node] { return ix.Children(n223, 50) })
	_ = v_barTreatment
	// $siren := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:ID[@schemeID = '0002']
	v_siren := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n224 rt.Node) iter.Seq[rt.Node] { return ix.Children(n224, 3) }), func(n225 rt.Node) iter.Seq[rt.Node] { return ix.Children(n225, 42) }), func(n226 rt.Node) iter.Seq[rt.Node] { return ix.Children(n226, 5) }), func(n227 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n227, 6), func(p228 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p228, "", "schemeID"), "0002", rt.Eq) })
	})
	_ = v_siren
	// [BR-FR-11_BT-47] not($barTreatment = 'B2B') or matches($siren, '^\d{9}$')
	if !(!rt.AnyStr(d.Strings(v_barTreatment), "B2B", rt.Eq) || re12.MatchString(d.FirstString(v_siren))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-11_BT-47", Flag: "warning", Message: "BR-FR-11/BT-47 : Si une note contient le code sujet BAR avec la valeur 'B2B', alors le SIREN de l’acheteur (BT-47, ram:ID) est obligatoire et doit être composé exactement de 9 chiffres. Valeur actuelle : \"{$siren}\". Veuillez renseigner un identifiant SIREN valide.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m33(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r33(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $endpointID := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication/ram:URIID
	v_endpointID := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n229 rt.Node) iter.Seq[rt.Node] { return ix.Children(n229, 3) }), func(n230 rt.Node) iter.Seq[rt.Node] { return ix.Children(n230, 42) }), func(n231 rt.Node) iter.Seq[rt.Node] { return ix.Children(n231, 51) }), func(n232 rt.Node) iter.Seq[rt.Node] { return ix.Children(n232, 52) })
	_ = v_endpointID
	// [BR-FR-12_BT-49] string($endpointID)
	if !(d.FirstString(v_endpointID) != "") {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-12_BT-49", Flag: "warning", Message: "BR-FR-12/BT-49 : Le BT-49 est obligatoire. Valeur actuelle : BT-49=\"{$endpointID}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m34(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r34(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $endpointID := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication/ram:URIID
	v_endpointID := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n233 rt.Node) iter.Seq[rt.Node] { return ix.Children(n233, 3) }), func(n234 rt.Node) iter.Seq[rt.Node] { return ix.Children(n234, 4) }), func(n235 rt.Node) iter.Seq[rt.Node] { return ix.Children(n235, 51) }), func(n236 rt.Node) iter.Seq[rt.Node] { return ix.Children(n236, 52) })
	_ = v_endpointID
	// [BR-FR-13_BT-34] string($endpointID)
	if !(d.FirstString(v_endpointID) != "") {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-13_BT-34", Flag: "warning", Message: "BR-FR-13/BT-34 : Le BT-34 est obligatoire. Valeur actuelle : BT-34=\"{$endpointID}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:CategoryTradeTax
func m35(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 53) && func() bool {
		p237, ok := d.Parent(node)
		return ok && ((ix.Code(p237) == 54) && func() bool {
			p238, ok := d.Parent(p237)
			return ok && ((ix.Code(p238) == 22) && func() bool {
				p239, ok := d.Parent(p238)
				return ok && ((ix.Code(p239) == 2) && func() bool { p240, ok := d.Parent(p239); return ok && (ix.Code(p240) == 1) }())
			}())
		}())
	}())
}

func r35(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $categoryCode := ram:CategoryCode
	v_categoryCode := ix.Children(c0, 55)
	_ = v_categoryCode
	// [BR-FR-15_BT-95_BT-102] custom:is-valid-vat-category-code($categoryCode)
	if !(fn_custom_is_valid_vat_category_code(d, ix, g, d.FirstString(v_categoryCode))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-15_BT-95_BT-102", Flag: "warning", Message: "BR-FR-15/BT-95 ou BT-102 : Code de catégorie de TVA invalide. Valeur actuelle : \"{$categoryCode}\". Veuillez utiliser un code valide : S, E, AE, K, G, O, Z.", Location: d.Location(c0)})
	}
	// [BR-FR-15_BT-95_BT-102_LM] not($categoryCode = ('L', 'M'))
	if !(!rt.AnyStr2(d.Strings(v_categoryCode), rt.Of("L", "M"), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-15_BT-95_BT-102_LM", Flag: "warning", Message: "BR-FR-15/BT-95 ou BT-102 : Les codes 'L' et 'M' ne sont pas pertinents en France. Valeur actuelle : \"{$categoryCode}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax
func m36(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && func() bool {
		p241, ok := d.Parent(node)
		return ok && ((ix.Code(p241) == 22) && func() bool {
			p242, ok := d.Parent(p241)
			return ok && ((ix.Code(p242) == 2) && func() bool { p243, ok := d.Parent(p242); return ok && (ix.Code(p243) == 1) }())
		}())
	}())
}

func r36(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $categoryCode := ram:CategoryCode
	v_categoryCode := ix.Children(c0, 55)
	_ = v_categoryCode
	// [BR-FR-15_BT-95_BT-118] custom:is-valid-vat-category-code($categoryCode)
	if !(fn_custom_is_valid_vat_category_code(d, ix, g, d.FirstString(v_categoryCode))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-15_BT-95_BT-118", Flag: "warning", Message: "BR-FR-15/BT-118 : Code de catégorie de TVA invalide. Valeur actuelle : \"{$categoryCode}\". Veuillez utiliser un code valide : S, E, AE, K, G, O, Z.", Location: d.Location(c0)})
	}
	// [BR-FR-15_BT-95_BT-118_LM] not($categoryCode = ('L', 'M'))
	if !(!rt.AnyStr2(d.Strings(v_categoryCode), rt.Of("L", "M"), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-15_BT-95_BT-118_LM", Flag: "warning", Message: "BR-FR-15/BT-118 : Les codes 'L' et 'M' ne sont pas pertinents en France. Valeur actuelle : \"{$categoryCode}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax
func m37(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && func() bool {
		p244, ok := d.Parent(node)
		return ok && ((ix.Code(p244) == 14) && func() bool {
			p245, ok := d.Parent(p244)
			return ok && ((ix.Code(p245) == 8) && func() bool {
				p246, ok := d.Parent(p245)
				return ok && ((ix.Code(p246) == 2) && func() bool { p247, ok := d.Parent(p246); return ok && (ix.Code(p247) == 1) }())
			}())
		}())
	}())
}

func r37(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $categoryCode := ram:CategoryCode
	v_categoryCode := ix.Children(c0, 55)
	_ = v_categoryCode
	// [BR-FR-15_BT-95_BT-151] custom:is-valid-vat-category-code($categoryCode)          or (not($categoryCode) and (../../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP' or ../../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'INFORMATION'))
	if !(fn_custom_is_valid_vat_category_code(d, ix, g, d.FirstString(v_categoryCode)) || (!rt.Exists(v_categoryCode) && (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n248 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n248) }), func(n249 rt.Node) iter.Seq[rt.Node] { return ix.Children(n249, 11) }), func(n250 rt.Node) iter.Seq[rt.Node] { return ix.Children(n250, 12) })), "GROUP", rt.Eq) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n251 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n251) }), func(n252 rt.Node) iter.Seq[rt.Node] { return ix.Children(n252, 11) }), func(n253 rt.Node) iter.Seq[rt.Node] { return ix.Children(n253, 12) })), "INFORMATION", rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-15_BT-95_BT-151", Flag: "warning", Message: "BR-FR-15/BT-151 : Code de catégorie de TVA invalide. Valeur actuelle : \"{$categoryCode}\". Veuillez utiliser un code valide : S, E, AE, K, G, O, Z.", Location: d.Location(c0)})
	}
	// [BR-FR-15_BT-95_BT-151_LM] not($categoryCode = ('L', 'M'))
	if !(!rt.AnyStr2(d.Strings(v_categoryCode), rt.Of("L", "M"), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-15_BT-95_BT-151_LM", Flag: "warning", Message: "BR-FR-15/BT-151 : Les codes 'L' et 'M' ne sont pas pertinents en France. Valeur actuelle : \"{$categoryCode}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:CategoryTradeTax
func m38(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 53) && func() bool {
		p254, ok := d.Parent(node)
		return ok && ((ix.Code(p254) == 54) && func() bool {
			p255, ok := d.Parent(p254)
			return ok && ((ix.Code(p255) == 22) && func() bool {
				p256, ok := d.Parent(p255)
				return ok && ((ix.Code(p256) == 2) && func() bool { p257, ok := d.Parent(p256); return ok && (ix.Code(p257) == 1) }())
			}())
		}())
	}())
}

func r38(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := string(ram:RateApplicablePercent)
	v_rate := d.FirstString(ix.Children(c0, 56))
	_ = v_rate
	// [BR-FR-16_BT-96_BT-103] not($rate) or custom:is-valid-vat-rate($rate)
	if !(!(v_rate != "") || fn_custom_is_valid_vat_rate(d, ix, g, v_rate)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-16_BT-96_BT-103", Flag: "warning", Message: "BR-FR-16/BT-96 ou BT-103 : Le taux de TVA (BT-96) doit être exprimé en pourcentage sans symbole « % » et faire partie des valeurs autorisées. Taux fourni : \"{$rate}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax
func m39(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && func() bool {
		p258, ok := d.Parent(node)
		return ok && ((ix.Code(p258) == 22) && func() bool {
			p259, ok := d.Parent(p258)
			return ok && ((ix.Code(p259) == 2) && func() bool { p260, ok := d.Parent(p259); return ok && (ix.Code(p260) == 1) }())
		}())
	}())
}

func r39(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := string(ram:RateApplicablePercent)
	v_rate := d.FirstString(ix.Children(c0, 56))
	_ = v_rate
	// [BR-FR-16_BT-119] not($rate) or custom:is-valid-vat-rate($rate)
	if !(!(v_rate != "") || fn_custom_is_valid_vat_rate(d, ix, g, v_rate)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-16_BT-119", Flag: "warning", Message: "BR-FR-16/BT-119 : Le taux de TVA (BT-119) doit être exprimé en pourcentage sans symbole « % » et faire partie des valeurs autorisées. Taux fourni : \"{$rate}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax
func m40(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && func() bool {
		p261, ok := d.Parent(node)
		return ok && ((ix.Code(p261) == 14) && func() bool {
			p262, ok := d.Parent(p261)
			return ok && ((ix.Code(p262) == 8) && func() bool {
				p263, ok := d.Parent(p262)
				return ok && ((ix.Code(p263) == 2) && func() bool { p264, ok := d.Parent(p263); return ok && (ix.Code(p264) == 1) }())
			}())
		}())
	}())
}

func r40(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := string(ram:RateApplicablePercent)
	v_rate := d.FirstString(ix.Children(c0, 56))
	_ = v_rate
	// [BR-FR-16_BT-152] not($rate) or custom:is-valid-vat-rate($rate)
	if !(!(v_rate != "") || fn_custom_is_valid_vat_rate(d, ix, g, v_rate)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-16_BT-152", Flag: "warning", Message: "BR-FR-16/BT-152 : Le taux de TVA (BT-152) doit être exprimé en pourcentage sans symbole « % » et faire partie des valeurs autorisées. Taux fourni : \"{$rate}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:AdditionalReferencedDocument[ram:TypeCode = '916']
func m41(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyStr(d.Strings(ix.Children(node, 17)), "916", rt.Eq) && func() bool {
		p265, ok := d.Parent(node)
		return ok && ((ix.Code(p265) == 3) && func() bool {
			p266, ok := d.Parent(p265)
			return ok && ((ix.Code(p266) == 2) && func() bool { p267, ok := d.Parent(p266); return ok && (ix.Code(p267) == 1) }())
		}())
	}())
}

func r41(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $code := normalize-space(ram:Name)
	v_code := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 57)))
	_ = v_code
	// [BR-FR-17_BT-123] not($code) or custom:is-valid-attachment-code($code)
	if !(!(v_code != "") || fn_custom_is_valid_attachment_code(d, ix, g, v_code)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-17_BT-123", Flag: "warning", Message: "BR-FR-17/BT-123 : Le code de qualification de la pièce jointe \"{$code}\" est invalide. Il doit appartenir à la liste des codes autorisés. Veuillez corriger la valeur de BT-123.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m42(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r42(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $lisibleCount := count(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:AdditionalReferencedDocument[ram:Name = 'LISIBLE'])
	v_lisibleCount := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n268 rt.Node) iter.Seq[rt.Node] { return ix.Children(n268, 3) }), func(n269 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n269, 15), func(p270 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p270, 57)), "LISIBLE", rt.Eq) })
	}))
	_ = v_lisibleCount
	// [BR-FR-18_BT-123] $lisibleCount le 1
	if !(rt.CmpNum(v_lisibleCount, rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-18_BT-123", Flag: "warning", Message: "BR-FR-18/BT-123 : Il ne peut y avoir **qu’un seul** document additionnel (BG-24) dont la description (BT-123) est \"LISIBLE\". Nombre de documents trouvés : {$lisibleCount}. Veuillez supprimer les doublons ou corriger les descriptions.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:IncludedNote[ram:SubjectCode = 'BAR']
func m43(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 39) && rt.AnyStr(d.Strings(ix.Children(node, 40)), "BAR", rt.Eq) && func() bool {
		p271, ok := d.Parent(node)
		return ok && ((ix.Code(p271) == 7) && func() bool { p272, ok := d.Parent(p271); return ok && (ix.Code(p272) == 1) }())
	}())
}

func r43(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $barTreatment := ram:Content
	v_barTreatment := ix.Children(c0, 50)
	_ = v_barTreatment
	// [BR-FR-20_BT-21] custom:is-valid-bar-treatment($barTreatment)
	if !(fn_custom_is_valid_bar_treatment(d, ix, g, d.FirstString(v_barTreatment))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-20_BT-21", Flag: "warning", Message: "BR-FR-20/BT-21 : Lorsqu’une note a pour code sujet « BAR » (BT-21), la valeur associée (BT-22, contenu de la note) doit être l’une des suivantes : B2B, B2BINT, B2C, OUTOFSCOPE, ARCHIVEONLY. Valeur fournie : \"{$barTreatment}\". Veuillez corriger la valeur ou retirer le code sujet « BAR ».", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m44(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r44(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $barTreatment := rsm:ExchangedDocument/ram:IncludedNote[ram:SubjectCode = 'BAR']/ram:Content
	v_barTreatment := rt.FlatMap(rt.FlatMap(ix.Children(c0, 7), func(n273 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n273, 39), func(p274 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p274, 40)), "BAR", rt.Eq) })
	}), func(n275 rt.Node) iter.Seq[rt.Node] { return ix.Children(n275, 50) })
	_ = v_barTreatment
	// $docType := rsm:ExchangedDocument/ram:TypeCode
	v_docType := rt.FlatMap(ix.Children(c0, 7), func(n276 rt.Node) iter.Seq[rt.Node] { return ix.Children(n276, 17) })
	_ = v_docType
	// $siren := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:ID
	v_siren := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n277 rt.Node) iter.Seq[rt.Node] { return ix.Children(n277, 3) }), func(n278 rt.Node) iter.Seq[rt.Node] { return ix.Children(n278, 42) }), func(n279 rt.Node) iter.Seq[rt.Node] { return ix.Children(n279, 5) }), func(n280 rt.Node) iter.Seq[rt.Node] { return ix.Children(n280, 6) })
	_ = v_siren
	// $endpointID := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication/ram:URIID
	v_endpointID := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n281 rt.Node) iter.Seq[rt.Node] { return ix.Children(n281, 3) }), func(n282 rt.Node) iter.Seq[rt.Node] { return ix.Children(n282, 42) }), func(n283 rt.Node) iter.Seq[rt.Node] { return ix.Children(n283, 51) }), func(n284 rt.Node) iter.Seq[rt.Node] { return ix.Children(n284, 52) })
	_ = v_endpointID
	// $endpointSchemeID := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication/ram:URIID/@schemeID
	v_endpointSchemeID := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n285 rt.Node) iter.Seq[rt.Node] { return ix.Children(n285, 3) }), func(n286 rt.Node) iter.Seq[rt.Node] { return ix.Children(n286, 42) }), func(n287 rt.Node) iter.Seq[rt.Node] { return ix.Children(n287, 51) }), func(n288 rt.Node) iter.Seq[rt.Node] { return ix.Children(n288, 52) }), func(n289 rt.Node) iter.Seq[string] { return d.AttrSeq(n289, "", "schemeID") })
	_ = v_endpointSchemeID
	// $isB2B := $barTreatment = 'B2B'
	v_isB2B := rt.AnyStr(d.Strings(v_barTreatment), "B2B", rt.Eq)
	_ = v_isB2B
	// $isExcludedDocType := $docType = ('389', '501', '500', '471', '473', '261', '502')
	v_isExcludedDocType := rt.AnyStr2(d.Strings(v_docType), rt.Of("389", "501", "500", "471", "473", "261", "502"), rt.Eq)
	_ = v_isExcludedDocType
	// [BR-FR-21_BT-49] not($isB2B and not($isExcludedDocType)) or (starts-with($endpointID, $siren) and $endpointSchemeID = '0225')
	if !(!(v_isB2B && !v_isExcludedDocType) || (strings.HasPrefix(d.FirstString(v_endpointID), d.FirstString(v_siren)) && rt.AnyStr(v_endpointSchemeID, "0225", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-21_BT-49", Flag: "warning", Message: "BR-FR-21/BT-49 : Si le traitement est BAR/B2B et que le type de document (BT-3) n’est pas en autofacture (389, 501, 500, 471, 473, 261, 502), alors le BT-49 (EndpointID) doit commencer par le SIREN (BT-47) et le BT-49-1 (schemeID) doit être égal à \"0225\". Valeurs actuelles : EndpointID=\"{$endpointID}\", schemeID=\"{$endpointSchemeID}\", SIREN=\"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m45(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r45(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $barTreatment := rsm:ExchangedDocument/ram:IncludedNote[ram:SubjectCode = 'BAR']/ram:Content
	v_barTreatment := rt.FlatMap(rt.FlatMap(ix.Children(c0, 7), func(n290 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n290, 39), func(p291 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p291, 40)), "BAR", rt.Eq) })
	}), func(n292 rt.Node) iter.Seq[rt.Node] { return ix.Children(n292, 50) })
	_ = v_barTreatment
	// $docType := rsm:ExchangedDocument/ram:TypeCode
	v_docType := rt.FlatMap(ix.Children(c0, 7), func(n293 rt.Node) iter.Seq[rt.Node] { return ix.Children(n293, 17) })
	_ = v_docType
	// $siren := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID
	v_siren := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n294 rt.Node) iter.Seq[rt.Node] { return ix.Children(n294, 3) }), func(n295 rt.Node) iter.Seq[rt.Node] { return ix.Children(n295, 4) }), func(n296 rt.Node) iter.Seq[rt.Node] { return ix.Children(n296, 5) }), func(n297 rt.Node) iter.Seq[rt.Node] { return ix.Children(n297, 6) })
	_ = v_siren
	// $endpointID := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication/ram:URIID
	v_endpointID := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n298 rt.Node) iter.Seq[rt.Node] { return ix.Children(n298, 3) }), func(n299 rt.Node) iter.Seq[rt.Node] { return ix.Children(n299, 4) }), func(n300 rt.Node) iter.Seq[rt.Node] { return ix.Children(n300, 51) }), func(n301 rt.Node) iter.Seq[rt.Node] { return ix.Children(n301, 52) })
	_ = v_endpointID
	// $endpointSchemeID := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication/ram:URIID/@schemeID
	v_endpointSchemeID := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n302 rt.Node) iter.Seq[rt.Node] { return ix.Children(n302, 3) }), func(n303 rt.Node) iter.Seq[rt.Node] { return ix.Children(n303, 4) }), func(n304 rt.Node) iter.Seq[rt.Node] { return ix.Children(n304, 51) }), func(n305 rt.Node) iter.Seq[rt.Node] { return ix.Children(n305, 52) }), func(n306 rt.Node) iter.Seq[string] { return d.AttrSeq(n306, "", "schemeID") })
	_ = v_endpointSchemeID
	// $isB2B := $barTreatment = 'B2B'
	v_isB2B := rt.AnyStr(d.Strings(v_barTreatment), "B2B", rt.Eq)
	_ = v_isB2B
	// $isExcludedDocType := $docType = ('389', '501', '500', '471', '473', '261', '502')
	v_isExcludedDocType := rt.AnyStr2(d.Strings(v_docType), rt.Of("389", "501", "500", "471", "473", "261", "502"), rt.Eq)
	_ = v_isExcludedDocType
	// [BR-FR-22_BT-34] not($isB2B and $isExcludedDocType) or (starts-with($endpointID, $siren) and $endpointSchemeID = '0225')
	if !(!(v_isB2B && v_isExcludedDocType) || (strings.HasPrefix(d.FirstString(v_endpointID), d.FirstString(v_siren)) && rt.AnyStr(v_endpointSchemeID, "0225", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-22_BT-34", Flag: "warning", Message: "BR-FR-22/BT-34 : Si le traitement est BAR/B2B et que le type de document (BT-3) est en autofacture (389, 501, 500, 471, 473, 261, 502), alors le BT-34 (EndpointID du vendeur) doit commencer par le SIREN (BT-30) et le BT-34-1 (schemeID) doit être égal à \"0225\". Valeurs actuelles : EndpointID=\"{$endpointID}\", schemeID=\"{$endpointSchemeID}\", SIREN=\"{$siren}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication/ram:URIID[@schemeID='0225']
func m46(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p307, ok := d.Parent(node)
		return ok && ((ix.Code(p307) == 51) && func() bool {
			p308, ok := d.Parent(p307)
			return ok && ((ix.Code(p308) == 4) && func() bool {
				p309, ok := d.Parent(p308)
				return ok && ((ix.Code(p309) == 3) && func() bool {
					p310, ok := d.Parent(p309)
					return ok && ((ix.Code(p310) == 2) && func() bool { p311, ok := d.Parent(p310); return ok && (ix.Code(p311) == 1) }())
				}())
			}())
		}())
	}())
}

func r46(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_BT-34] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_BT-34", Flag: "warning", Message: "BR-FR-23/BT-34 : L'adresse électronique (ram:URIID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication/ram:URIID[@schemeID='0225']
func m47(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p312, ok := d.Parent(node)
		return ok && ((ix.Code(p312) == 51) && func() bool {
			p313, ok := d.Parent(p312)
			return ok && ((ix.Code(p313) == 42) && func() bool {
				p314, ok := d.Parent(p313)
				return ok && ((ix.Code(p314) == 3) && func() bool {
					p315, ok := d.Parent(p314)
					return ok && ((ix.Code(p315) == 2) && func() bool { p316, ok := d.Parent(p315); return ok && (ix.Code(p316) == 1) }())
				}())
			}())
		}())
	}())
}

func r47(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_BT-49] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_BT-49", Flag: "warning", Message: "BR-FR-23/BT-49 : L'adresse électronique (ram:URIID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerAgentTradeParty/ram:URIUniversalCommunication/ram:URIID[@schemeID='0225']
func m48(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p317, ok := d.Parent(node)
		return ok && ((ix.Code(p317) == 51) && func() bool {
			p318, ok := d.Parent(p317)
			return ok && ((ix.Code(p318) == 44) && func() bool {
				p319, ok := d.Parent(p318)
				return ok && ((ix.Code(p319) == 3) && func() bool {
					p320, ok := d.Parent(p319)
					return ok && ((ix.Code(p320) == 2) && func() bool { p321, ok := d.Parent(p320); return ok && (ix.Code(p321) == 1) }())
				}())
			}())
		}())
	}())
}

func r48(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_EXT-FR-FE-12] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_EXT-FR-FE-12", Flag: "warning", Message: "BR-FR-23/EXT-FR-FE-12 : L'adresse électronique (ram:URIID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayeeTradeParty/ram:URIUniversalCommunication/ram:URIID[@schemeID='0225']
func m49(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p322, ok := d.Parent(node)
		return ok && ((ix.Code(p322) == 51) && func() bool {
			p323, ok := d.Parent(p322)
			return ok && ((ix.Code(p323) == 43) && func() bool {
				p324, ok := d.Parent(p323)
				return ok && ((ix.Code(p324) == 22) && func() bool {
					p325, ok := d.Parent(p324)
					return ok && ((ix.Code(p325) == 2) && func() bool { p326, ok := d.Parent(p325); return ok && (ix.Code(p326) == 1) }())
				}())
			}())
		}())
	}())
}

func r49(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_EXT-FR-FE-29] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_EXT-FR-FE-29", Flag: "warning", Message: "BR-FR-23/EXT-FR-FE-29 : L'adresse électronique (ram:URIID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayerTradeParty/ram:URIUniversalCommunication/ram:URIID[@schemeID='0225']
func m50(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p327, ok := d.Parent(node)
		return ok && ((ix.Code(p327) == 51) && func() bool {
			p328, ok := d.Parent(p327)
			return ok && ((ix.Code(p328) == 45) && func() bool {
				p329, ok := d.Parent(p328)
				return ok && ((ix.Code(p329) == 22) && func() bool {
					p330, ok := d.Parent(p329)
					return ok && ((ix.Code(p330) == 2) && func() bool { p331, ok := d.Parent(p330); return ok && (ix.Code(p331) == 1) }())
				}())
			}())
		}())
	}())
}

func r50(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_EXT-FR-FE-52] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_EXT-FR-FE-52", Flag: "warning", Message: "BR-FR-23/EXT-FR-FE-52 : L'adresse électronique (ram:URIID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SalesAgentTradeParty/ram:URIUniversalCommunication/ram:URIID[@schemeID='0225']
func m51(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p332, ok := d.Parent(node)
		return ok && ((ix.Code(p332) == 51) && func() bool {
			p333, ok := d.Parent(p332)
			return ok && ((ix.Code(p333) == 46) && func() bool {
				p334, ok := d.Parent(p333)
				return ok && ((ix.Code(p334) == 3) && func() bool {
					p335, ok := d.Parent(p334)
					return ok && ((ix.Code(p335) == 2) && func() bool { p336, ok := d.Parent(p335); return ok && (ix.Code(p336) == 1) }())
				}())
			}())
		}())
	}())
}

func r51(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_EXT-FR-FE-75] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_EXT-FR-FE-75", Flag: "warning", Message: "BR-FR-23/EXT-FR-FE-75 : L'adresse électronique (ram:URIID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceeTradeParty/ram:URIUniversalCommunication/ram:URIID[@schemeID='0225']
func m52(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p337, ok := d.Parent(node)
		return ok && ((ix.Code(p337) == 51) && func() bool {
			p338, ok := d.Parent(p337)
			return ok && ((ix.Code(p338) == 47) && func() bool {
				p339, ok := d.Parent(p338)
				return ok && ((ix.Code(p339) == 22) && func() bool {
					p340, ok := d.Parent(p339)
					return ok && ((ix.Code(p340) == 2) && func() bool { p341, ok := d.Parent(p340); return ok && (ix.Code(p341) == 1) }())
				}())
			}())
		}())
	}())
}

func r52(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_EXT-FR-FE-98] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_EXT-FR-FE-98", Flag: "warning", Message: "BR-FR-23/EXT-FR-FE-98 : L'adresse électronique (ram:URIID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoicerTradeParty/ram:URIUniversalCommunication/ram:URIID[@schemeID='0225']
func m53(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0225", rt.Eq) && func() bool {
		p342, ok := d.Parent(node)
		return ok && ((ix.Code(p342) == 51) && func() bool {
			p343, ok := d.Parent(p342)
			return ok && ((ix.Code(p343) == 48) && func() bool {
				p344, ok := d.Parent(p343)
				return ok && ((ix.Code(p344) == 22) && func() bool {
					p345, ok := d.Parent(p344)
					return ok && ((ix.Code(p345) == 2) && func() bool { p346, ok := d.Parent(p345); return ok && (ix.Code(p346) == 1) }())
				}())
			}())
		}())
	}())
}

func r53(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-23_EXT-FR-FE-121] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-23_EXT-FR-FE-121", Flag: "warning", Message: "BR-FR-23/EXT-FR-FE-121 : L'adresse électronique (ram:URIID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:GlobalID[@schemeID='0224']
func m54(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0224", rt.Eq) && func() bool {
		p347, ok := d.Parent(node)
		return ok && ((ix.Code(p347) == 4) && func() bool {
			p348, ok := d.Parent(p347)
			return ok && ((ix.Code(p348) == 3) && func() bool {
				p349, ok := d.Parent(p348)
				return ok && ((ix.Code(p349) == 2) && func() bool { p350, ok := d.Parent(p349); return ok && (ix.Code(p350) == 1) }())
			}())
		}())
	}())
}

func r54(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-24_BT-29] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-24_BT-29", Flag: "warning", Message: "BR-FR-24/BT-29 : L'identifiant privé (ram:GlobalID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:GlobalID[@schemeID='0224']
func m55(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0224", rt.Eq) && func() bool {
		p351, ok := d.Parent(node)
		return ok && ((ix.Code(p351) == 42) && func() bool {
			p352, ok := d.Parent(p351)
			return ok && ((ix.Code(p352) == 3) && func() bool {
				p353, ok := d.Parent(p352)
				return ok && ((ix.Code(p353) == 2) && func() bool { p354, ok := d.Parent(p353); return ok && (ix.Code(p354) == 1) }())
			}())
		}())
	}())
}

func r55(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-24_BT-46] custom:is-valid-schemeid-format(.)
	if !(fn_custom_is_valid_schemeid_format(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-24_BT-46", Flag: "warning", Message: "BR-FR-24/BT-46 : L'identifiant privé (ram:GlobalID) ne respecte pas le format autorisé. Valeur actuelle : \"{.}\". Seuls les caractères alphanumériques et les symboles \"-\", \"_\", \".\" sont autorisés.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication/ram:URIID
func m56(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && func() bool {
		p355, ok := d.Parent(node)
		return ok && ((ix.Code(p355) == 51) && func() bool {
			p356, ok := d.Parent(p355)
			return ok && ((ix.Code(p356) == 4) && func() bool {
				p357, ok := d.Parent(p356)
				return ok && ((ix.Code(p357) == 3) && func() bool {
					p358, ok := d.Parent(p357)
					return ok && ((ix.Code(p358) == 2) && func() bool { p359, ok := d.Parent(p358); return ok && (ix.Code(p359) == 1) }())
				}())
			}())
		}())
	}())
}

func r56(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_BT-34] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_BT-34", Flag: "warning", Message: "BR-FR-25/BT-34 : L'adresse électronique (ram:URIID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication/ram:URIID
func m57(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && func() bool {
		p360, ok := d.Parent(node)
		return ok && ((ix.Code(p360) == 51) && func() bool {
			p361, ok := d.Parent(p360)
			return ok && ((ix.Code(p361) == 42) && func() bool {
				p362, ok := d.Parent(p361)
				return ok && ((ix.Code(p362) == 3) && func() bool {
					p363, ok := d.Parent(p362)
					return ok && ((ix.Code(p363) == 2) && func() bool { p364, ok := d.Parent(p363); return ok && (ix.Code(p364) == 1) }())
				}())
			}())
		}())
	}())
}

func r57(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_BT-49] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_BT-49", Flag: "warning", Message: "BR-FR-25/BT-49 : L'adresse électronique (ram:URIID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerAgentTradeParty/ram:URIUniversalCommunication/ram:URIID
func m58(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && func() bool {
		p365, ok := d.Parent(node)
		return ok && ((ix.Code(p365) == 51) && func() bool {
			p366, ok := d.Parent(p365)
			return ok && ((ix.Code(p366) == 44) && func() bool {
				p367, ok := d.Parent(p366)
				return ok && ((ix.Code(p367) == 3) && func() bool {
					p368, ok := d.Parent(p367)
					return ok && ((ix.Code(p368) == 2) && func() bool { p369, ok := d.Parent(p368); return ok && (ix.Code(p369) == 1) }())
				}())
			}())
		}())
	}())
}

func r58(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_EXT-FR-FE-12] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_EXT-FR-FE-12", Flag: "warning", Message: "BR-FR-25/EXT-FR-FE-12 : L'adresse électronique (ram:URIID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayeeTradeParty/ram:URIUniversalCommunication/ram:URIID
func m59(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && func() bool {
		p370, ok := d.Parent(node)
		return ok && ((ix.Code(p370) == 51) && func() bool {
			p371, ok := d.Parent(p370)
			return ok && ((ix.Code(p371) == 43) && func() bool {
				p372, ok := d.Parent(p371)
				return ok && ((ix.Code(p372) == 22) && func() bool {
					p373, ok := d.Parent(p372)
					return ok && ((ix.Code(p373) == 2) && func() bool { p374, ok := d.Parent(p373); return ok && (ix.Code(p374) == 1) }())
				}())
			}())
		}())
	}())
}

func r59(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_EXT-FR-FE-29] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_EXT-FR-FE-29", Flag: "warning", Message: "BR-FR-25/EXT-FR-FE-29 : L'adresse électronique (ram:URIID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayerTradeParty/ram:URIUniversalCommunication/ram:URIID
func m60(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && func() bool {
		p375, ok := d.Parent(node)
		return ok && ((ix.Code(p375) == 51) && func() bool {
			p376, ok := d.Parent(p375)
			return ok && ((ix.Code(p376) == 45) && func() bool {
				p377, ok := d.Parent(p376)
				return ok && ((ix.Code(p377) == 22) && func() bool {
					p378, ok := d.Parent(p377)
					return ok && ((ix.Code(p378) == 2) && func() bool { p379, ok := d.Parent(p378); return ok && (ix.Code(p379) == 1) }())
				}())
			}())
		}())
	}())
}

func r60(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_EXT-FR-FE-52] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_EXT-FR-FE-52", Flag: "warning", Message: "BR-FR-25/EXT-FR-FE-52 : L'adresse électronique (ram:URIID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SalesAgentTradeParty/ram:URIUniversalCommunication/ram:URIID
func m61(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && func() bool {
		p380, ok := d.Parent(node)
		return ok && ((ix.Code(p380) == 51) && func() bool {
			p381, ok := d.Parent(p380)
			return ok && ((ix.Code(p381) == 46) && func() bool {
				p382, ok := d.Parent(p381)
				return ok && ((ix.Code(p382) == 3) && func() bool {
					p383, ok := d.Parent(p382)
					return ok && ((ix.Code(p383) == 2) && func() bool { p384, ok := d.Parent(p383); return ok && (ix.Code(p384) == 1) }())
				}())
			}())
		}())
	}())
}

func r61(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_EXT-FR-FE-75] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_EXT-FR-FE-75", Flag: "warning", Message: "BR-FR-25/EXT-FR-FE-75 : L'adresse électronique (ram:URIID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceeTradeParty/ram:URIUniversalCommunication/ram:URIID
func m62(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && func() bool {
		p385, ok := d.Parent(node)
		return ok && ((ix.Code(p385) == 51) && func() bool {
			p386, ok := d.Parent(p385)
			return ok && ((ix.Code(p386) == 47) && func() bool {
				p387, ok := d.Parent(p386)
				return ok && ((ix.Code(p387) == 22) && func() bool {
					p388, ok := d.Parent(p387)
					return ok && ((ix.Code(p388) == 2) && func() bool { p389, ok := d.Parent(p388); return ok && (ix.Code(p389) == 1) }())
				}())
			}())
		}())
	}())
}

func r62(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_EXT-FR-FE-98] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_EXT-FR-FE-98", Flag: "warning", Message: "BR-FR-25/EXT-FR-FE-98 : L'adresse électronique (ram:URIID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoicerTradeParty/ram:URIUniversalCommunication/ram:URIID
func m63(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && func() bool {
		p390, ok := d.Parent(node)
		return ok && ((ix.Code(p390) == 51) && func() bool {
			p391, ok := d.Parent(p390)
			return ok && ((ix.Code(p391) == 48) && func() bool {
				p392, ok := d.Parent(p391)
				return ok && ((ix.Code(p392) == 22) && func() bool {
					p393, ok := d.Parent(p392)
					return ok && ((ix.Code(p393) == 2) && func() bool { p394, ok := d.Parent(p393); return ok && (ix.Code(p394) == 1) }())
				}())
			}())
		}())
	}())
}

func r63(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-25_EXT-FR-FE-121] string-length(.) le 125
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(125), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-25_EXT-FR-FE-121", Flag: "warning", Message: "BR-FR-25/EXT-FR-FE-121 : L'adresse électronique (ram:URIID) dépasse 125 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:GlobalID[@schemeID='0224']
func m64(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0224", rt.Eq) && func() bool {
		p395, ok := d.Parent(node)
		return ok && ((ix.Code(p395) == 4) && func() bool {
			p396, ok := d.Parent(p395)
			return ok && ((ix.Code(p396) == 3) && func() bool {
				p397, ok := d.Parent(p396)
				return ok && ((ix.Code(p397) == 2) && func() bool { p398, ok := d.Parent(p397); return ok && (ix.Code(p398) == 1) }())
			}())
		}())
	}())
}

func r64(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-26_BT-29] string-length(.) le 100
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(100), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-26_BT-29", Flag: "warning", Message: "BR-FR-26/BT-29 : L'identifiant privé (ram:GlobalID) dépasse 100 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:GlobalID[@schemeID='0224']
func m65(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0224", rt.Eq) && func() bool {
		p399, ok := d.Parent(node)
		return ok && ((ix.Code(p399) == 42) && func() bool {
			p400, ok := d.Parent(p399)
			return ok && ((ix.Code(p400) == 3) && func() bool {
				p401, ok := d.Parent(p400)
				return ok && ((ix.Code(p401) == 2) && func() bool { p402, ok := d.Parent(p401); return ok && (ix.Code(p402) == 1) }())
			}())
		}())
	}())
}

func r65(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-26_BT-46] string-length(.) le 100
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(100), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-26_BT-46", Flag: "warning", Message: "BR-FR-26/BT-46 : L'identifiant privé (ram:GlobalID) dépasse 100 caractères. Valeur actuelle : \"{.}\". Veuillez raccourcir cette valeur pour respecter la limite.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedTradeProduct/ram:ApplicableProductCharacteristic
func m66(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 58) && func() bool {
		p403, ok := d.Parent(node)
		return ok && ((ix.Code(p403) == 59) && func() bool {
			p404, ok := d.Parent(p403)
			return ok && ((ix.Code(p404) == 8) && func() bool {
				p405, ok := d.Parent(p404)
				return ok && ((ix.Code(p405) == 2) && func() bool { p406, ok := d.Parent(p405); return ok && (ix.Code(p406) == 1) }())
			}())
		}())
	}())
}

func r66(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-27_BG-32] ram:Description or ram:TypeCode
	if !(rt.Exists(ix.Children(c0, 60)) || rt.Exists(ix.Children(c0, 17))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-27_BG-32", Flag: "warning", Message: "BR-FR-27/BG-32 : Le groupe Attribut d’article (BG-32) doit contenir soit un nom d’attribut d’article (BT-160 : ram:Description), soit un code d’attribut d’article (EXT-FR-FE-159 : ram:TypeCode). Aucun des deux éléments n’a été trouvé dans le contexte ApplicableProductCharacteristic. Veuillez ajouter au moins l’un des deux éléments pour respecter la structure attendue.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedTradeProduct/ram:ApplicableProductCharacteristic/ram:Description
func m67(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 60) && func() bool {
		p407, ok := d.Parent(node)
		return ok && ((ix.Code(p407) == 58) && func() bool {
			p408, ok := d.Parent(p407)
			return ok && ((ix.Code(p408) == 59) && func() bool {
				p409, ok := d.Parent(p408)
				return ok && ((ix.Code(p409) == 8) && func() bool {
					p410, ok := d.Parent(p409)
					return ok && ((ix.Code(p410) == 2) && func() bool { p411, ok := d.Parent(p410); return ok && (ix.Code(p411) == 1) }())
				}())
			}())
		}())
	}())
}

func r67(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-27_BT-160] normalize-space(.) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-27_BT-160", Flag: "warning", Message: "BR-FR-27/BT-160 : Le nom d’attribut d’article (ram:Description) ne doit pas être vide. Valeur actuelle : \"{.}\". Veuillez fournir un nom d’attribut valide ou utiliser un code à la place.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedTradeProduct/ram:ApplicableProductCharacteristic/ram:TypeCode
func m68(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 17) && func() bool {
		p412, ok := d.Parent(node)
		return ok && ((ix.Code(p412) == 58) && func() bool {
			p413, ok := d.Parent(p412)
			return ok && ((ix.Code(p413) == 59) && func() bool {
				p414, ok := d.Parent(p413)
				return ok && ((ix.Code(p414) == 8) && func() bool {
					p415, ok := d.Parent(p414)
					return ok && ((ix.Code(p415) == 2) && func() bool { p416, ok := d.Parent(p415); return ok && (ix.Code(p416) == 1) }())
				}())
			}())
		}())
	}())
}

func r68(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-27_EXT-FR-FE-159] normalize-space(.) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-27_EXT-FR-FE-159", Flag: "warning", Message: "BR-FR-27/EXT-FR-FE-159 : Le code d’attribut d’article (ram:TypeCode) ne doit pas être vide. Valeur actuelle : \"{.}\". Veuillez fournir un code d’attribut valide ou utiliser un nom à la place.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedTradeProduct/ram:ApplicableProductCharacteristic
func m69(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 58) && func() bool {
		p417, ok := d.Parent(node)
		return ok && ((ix.Code(p417) == 59) && func() bool {
			p418, ok := d.Parent(p417)
			return ok && ((ix.Code(p418) == 8) && func() bool {
				p419, ok := d.Parent(p418)
				return ok && ((ix.Code(p419) == 2) && func() bool { p420, ok := d.Parent(p419); return ok && (ix.Code(p420) == 1) }())
			}())
		}())
	}())
}

func r69(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-28-Value] (exists(ram:Value) and not(exists(ram:ValueMeasure))) or (not(exists(ram:Value)) and (exists(ram:ValueMeasure[@unitCode!=''])))
	if !((rt.Exists(ix.Children(c0, 61)) && !rt.Exists(ix.Children(c0, 62))) || (!rt.Exists(ix.Children(c0, 61)) && rt.Exists(rt.Filter(ix.Children(c0, 62), func(p421 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p421, "", "unitCode"), "", rt.Ne) })))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-28-Value", Flag: "warning", Message: "[BR-FR-28] : La valeur d’attribut (ram:Value) ou la valeur (ram:ValueMeasure avec unité de mesure) doivent être présents, mais pas les deux Valeur actuelle Value : \"{ram:Value}\", Valeur actuelle Value Quantity : \"{ram:ValueMeasure}\". unité de mesure : \"{ram:ValueMeasure/@unitCode}\" Veuillez fournir une valeur d’attribut valide ou utiliser une Valeur avec unité de mesure.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement
func m70(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p422, ok := d.Parent(node)
		return ok && ((ix.Code(p422) == 2) && func() bool { p423, ok := d.Parent(p422); return ok && (ix.Code(p423) == 1) }())
	}())
}

func r70(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-29_BT-18] count(ram:AdditionalReferencedDocument[ram:ReferenceTypeCode='AFL']) <= 1 and count(ram:AdditionalReferencedDocument[ram:ReferenceTypeCode='AVV']) <= 1
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 15), func(p424 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p424, 16)), "AFL", rt.Eq) })), rt.DecInt(1), rt.Le) && rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 15), func(p425 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p425, 16)), "AVV", rt.Eq) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-29_BT-18", Flag: "warning", Message: "BR-FR-29/BT-18 : Parmi les identifiants d’objets facturés (BT-18), les schémas d’identification \"AFL\" et \"AVV\" ne doivent être présents qu’une seule fois chacun. Actuellement : AFL = {count(ram:AdditionalReferencedDocument[ram:ReferenceTypeCode='AFL'])} occurrence(s), AVV = {count(ram:AdditionalReferencedDocument[ram:ReferenceTypeCode='AVV'])} occurrence(s). Veuillez supprimer les doublons pour respecter la règle.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:AdditionalReferencedDocument[ram:ReferenceTypeCode='AFL']/ram:IssuerAssignedID
func m71(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && func() bool {
		p426, ok := d.Parent(node)
		return ok && ((ix.Code(p426) == 15) && rt.AnyStr(d.Strings(ix.Children(p426, 16)), "AFL", rt.Eq) && func() bool {
			p427, ok := d.Parent(p426)
			return ok && ((ix.Code(p427) == 3) && func() bool {
				p428, ok := d.Parent(p427)
				return ok && ((ix.Code(p428) == 2) && func() bool { p429, ok := d.Parent(p428); return ok && (ix.Code(p429) == 1) }())
			}())
		}())
	}())
}

func r71(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-29_AFL] normalize-space(.) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-29_AFL", Flag: "warning", Message: "BR-FR-29/AFL : L’identifiant associé au schéma \"AFL\" (ram:IssuerAssignedID) ne doit pas être vide. Valeur actuelle : \"{.}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:AdditionalReferencedDocument[ram:ReferenceTypeCode='AVV']/ram:IssuerAssignedID
func m72(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && func() bool {
		p430, ok := d.Parent(node)
		return ok && ((ix.Code(p430) == 15) && rt.AnyStr(d.Strings(ix.Children(p430, 16)), "AVV", rt.Eq) && func() bool {
			p431, ok := d.Parent(p430)
			return ok && ((ix.Code(p431) == 3) && func() bool {
				p432, ok := d.Parent(p431)
				return ok && ((ix.Code(p432) == 2) && func() bool { p433, ok := d.Parent(p432); return ok && (ix.Code(p433) == 1) }())
			}())
		}())
	}())
}

func r72(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-29_AVV] normalize-space(.) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-29_AVV", Flag: "warning", Message: "BR-FR-29/AVV : L’identifiant associé au schéma \"AVV\" (ram:IssuerAssignedID) ne doit pas être vide. Valeur actuelle : \"{.}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem
func m73(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool {
		p434, ok := d.Parent(node)
		return ok && ((ix.Code(p434) == 2) && func() bool { p435, ok := d.Parent(p434); return ok && (ix.Code(p435) == 1) }())
	}())
}

func r73(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-30_BT-128] count(ram:AdditionalReferencedDocument[ram:ReferenceTypeCode='AFL']) <= 1 and count(ram:AdditionalReferencedDocument[ram:ReferenceTypeCode='AVV']) <= 1
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 15), func(p436 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p436, 16)), "AFL", rt.Eq) })), rt.DecInt(1), rt.Le) && rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 15), func(p437 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p437, 16)), "AVV", rt.Eq) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-30_BT-128", Flag: "warning", Message: "BR-FR-30/BT-128 : Parmi les identifiants d’objets facturés à la ligne (BT-128), les schémas d’identification \"AFL\" et \"AVV\" ne doivent être présents qu’une seule fois chacun. Actuellement : AFL = {count(ram:AdditionalReferencedDocument[ram:ReferenceTypeCode='AFL'])} occurrence(s), AVV = {count(ram:AdditionalReferencedDocument[ram:ReferenceTypeCode='AVV'])} occurrence(s). Veuillez supprimer les doublons pour respecter la règle.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:AdditionalReferencedDocument[ram:ReferenceTypeCode='AFL']/ram:IssuerAssignedID
func m74(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && func() bool {
		p438, ok := d.Parent(node)
		return ok && ((ix.Code(p438) == 15) && rt.AnyStr(d.Strings(ix.Children(p438, 16)), "AFL", rt.Eq) && func() bool {
			p439, ok := d.Parent(p438)
			return ok && ((ix.Code(p439) == 8) && func() bool {
				p440, ok := d.Parent(p439)
				return ok && ((ix.Code(p440) == 2) && func() bool { p441, ok := d.Parent(p440); return ok && (ix.Code(p441) == 1) }())
			}())
		}())
	}())
}

func r74(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-30_AFL] normalize-space(.) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-30_AFL", Flag: "warning", Message: "BR-FR-30/AFL : L’identifiant associé au schéma \"AFL\" (ram:IssuerAssignedID) ne doit pas être vide. Valeur actuelle : \"{.}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:AdditionalReferencedDocument[ram:ReferenceTypeCode='AVV']/ram:IssuerAssignedID
func m75(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && func() bool {
		p442, ok := d.Parent(node)
		return ok && ((ix.Code(p442) == 15) && rt.AnyStr(d.Strings(ix.Children(p442, 16)), "AVV", rt.Eq) && func() bool {
			p443, ok := d.Parent(p442)
			return ok && ((ix.Code(p443) == 8) && func() bool {
				p444, ok := d.Parent(p443)
				return ok && ((ix.Code(p444) == 2) && func() bool { p445, ok := d.Parent(p444); return ok && (ix.Code(p445) == 1) }())
			}())
		}())
	}())
}

func r75(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-30_AVV] normalize-space(.) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-30_AVV", Flag: "warning", Message: "BR-FR-30/AVV : L’identifiant associé au schéma \"AVV\" (ram:IssuerAssignedID) ne doit pas être vide. Valeur actuelle : \"{.}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:ExchangedDocument
func m76(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 7) && func() bool { p446, ok := d.Parent(node); return ok && (ix.Code(p446) == 1) }())
}

func r76(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $barNotes := ram:IncludedNote[ram:SubjectCode = 'BAR']
	v_barNotes := rt.Filter(ix.Children(c0, 39), func(p447 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p447, 40)), "BAR", rt.Eq) })
	_ = v_barNotes
	// $barCount := count($barNotes[normalize-space(ram:Content) = 'B2B' or normalize-space(ram:Content) = 'B2BINT' or normalize-space(ram:Content) = 'B2C' or normalize-space(ram:Content) = 'B2CINT' or normalize-space(ram:Content) = 'OUTOFSCOPE' or normalize-space(ram:Content) = 'ARCHIVEONLY'])
	v_barCount := rt.Count(rt.Filter(v_barNotes, func(p448 rt.Node) bool {
		return (((((rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p448, 50))), "B2B", rt.Eq) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p448, 50))), "B2BINT", rt.Eq)) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p448, 50))), "B2C", rt.Eq)) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p448, 50))), "B2CINT", rt.Eq)) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p448, 50))), "OUTOFSCOPE", rt.Eq)) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p448, 50))), "ARCHIVEONLY", rt.Eq))
	}))
	_ = v_barCount
	// [BR-FR-31_BT-21] $barCount <= 1
	if !(rt.CmpNum(v_barCount, rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-31_BT-21", Flag: "warning", Message: "BR-FR-31/BT-21 : Lorsque plusieurs notes ont le code sujet « BAR » (BT-21), Il ne peut y avoir qu'une seule valeur associée (BT-22, contenu de la note) parmi l’une des suivantes : B2B, B2BINT, B2C, OUTOFSCOPE, ARCHIVEONLY. Valeur fournie : \"{$barNotes}\" , Nombre de valeurs présentes (pas plus de 1) : {$barCount} \"/>\". Veuillez corriger la valeur ou retirer le code sujet « BAR ».", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedLegalOrganization/ram:ID[@schemeID = '0002']
func m77(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0002", rt.Eq) && func() bool { p449, ok := d.Parent(node); return ok && (ix.Code(p449) == 5) }())
}

func r77(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-32-LEGALID] matches(normalize-space(.), '^\d{9}$')
	if !(re12.MatchString(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-32-LEGALID", Flag: "warning", Message: "BR-FR-32/LEGALID : Tout identifiant légal d'une Partie avec schemeID = '0002' DOIT être composé de 9 chiffres.", Location: d.Location(c0)})
	}
}

// contexte : //ram:GlobalID[@schemeID = '0002' or @schemeID='0231']
func m78(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && (rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0002", rt.Eq) || rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0231", rt.Eq)))
}

func r78(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-32-GLOBALID] matches(normalize-space(.), '^\d{9}$')
	if !(re12.MatchString(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-32-GLOBALID", Flag: "warning", Message: "BR-FR-32/ID : Tout identifiant d'une Partie avec schemeID = '0231' ou '0002' DOIT être composé de 9 chiffres.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m79(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r79(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $typeCode := rsm:ExchangedDocument/ram:TypeCode
	v_typeCode := rt.FlatMap(ix.Children(c0, 7), func(n450 rt.Node) iter.Seq[rt.Node] { return ix.Children(n450, 17) })
	_ = v_typeCode
	// $contractReference := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:ContractReferencedDocument/ram:IssuerAssignedID
	v_contractReference := rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n451 rt.Node) iter.Seq[rt.Node] { return ix.Children(n451, 3) }), func(n452 rt.Node) iter.Seq[rt.Node] { return ix.Children(n452, 63) }), func(n453 rt.Node) iter.Seq[rt.Node] { return ix.Children(n453, 18) })
	_ = v_contractReference
	// $billingPeriodStart := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:BillingSpecifiedPeriod/ram:StartDateTime/udt:DateTimeString
	v_billingPeriodStart := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n454 rt.Node) iter.Seq[rt.Node] { return ix.Children(n454, 22) }), func(n455 rt.Node) iter.Seq[rt.Node] { return ix.Children(n455, 36) }), func(n456 rt.Node) iter.Seq[rt.Node] { return ix.Children(n456, 35) }), func(n457 rt.Node) iter.Seq[rt.Node] { return ix.Children(n457, 23) })
	_ = v_billingPeriodStart
	// $billingPeriodEnd := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:BillingSpecifiedPeriod/ram:EndDateTime/udt:DateTimeString
	v_billingPeriodEnd := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n458 rt.Node) iter.Seq[rt.Node] { return ix.Children(n458, 22) }), func(n459 rt.Node) iter.Seq[rt.Node] { return ix.Children(n459, 36) }), func(n460 rt.Node) iter.Seq[rt.Node] { return ix.Children(n460, 37) }), func(n461 rt.Node) iter.Seq[rt.Node] { return ix.Children(n461, 23) })
	_ = v_billingPeriodEnd
	// [BR-FR-CO-03_BT-3] not($typeCode = '262') or (string($contractReference) and string($billingPeriodStart) and string($billingPeriodEnd))
	if !(!rt.AnyStr(d.Strings(v_typeCode), "262", rt.Eq) || (((d.FirstString(v_contractReference) != "") && (d.FirstString(v_billingPeriodStart) != "")) && (d.FirstString(v_billingPeriodEnd) != ""))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-03_BT-3", Flag: "warning", Message: "BR-FR-CO-03/BT-3 : Si le code type de la facture (BT-3) est égal à 262 (Avoir Remise Globale), alors : - Le numéro de contrat (BT-12) doit être présent - La période de facturation (BG-14) doit être renseignée (dates de début et de fin). Valeurs actuelles : BT-12=\"{$contractReference}\", période=\"{$billingPeriodStart} à {$billingPeriodEnd}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m80(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r80(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $typeCode := rsm:ExchangedDocument/ram:TypeCode
	v_typeCode := rt.FlatMap(ix.Children(c0, 7), func(n462 rt.Node) iter.Seq[rt.Node] { return ix.Children(n462, 17) })
	_ = v_typeCode
	// $references := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceReferencedDocument
	v_references := rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n463 rt.Node) iter.Seq[rt.Node] { return ix.Children(n463, 22) }), func(n464 rt.Node) iter.Seq[rt.Node] { return ix.Children(n464, 21) })
	_ = v_references
	// $refCount := count($references)
	v_refCount := rt.Count(v_references)
	_ = v_refCount
	// [BR-FR-CO-04_BT-4] not($typeCode = ('384', '471', '472', '473')) or $refCount = 1
	if !(!rt.AnyStr2(d.Strings(v_typeCode), rt.Of("384", "471", "472", "473"), rt.Eq) || rt.CmpNum(v_refCount, rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-04_BT-4", Flag: "warning", Message: "BR-FR-CO-04/BT-3 : Si le type de facture (BT-3) est une facture rectificative (384, 471, 472, 473), alors **une et une seule** référence à une facture antérieure (BT-25) avec sa date (BT-26) doit être présente. Nombre de références valides trouvées : {$refCount}.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m81(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r81(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $typeCode := rsm:ExchangedDocument/ram:TypeCode
	v_typeCode := rt.FlatMap(ix.Children(c0, 7), func(n465 rt.Node) iter.Seq[rt.Node] { return ix.Children(n465, 17) })
	_ = v_typeCode
	// $headerRefs := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceReferencedDocument
	v_headerRefs := rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n466 rt.Node) iter.Seq[rt.Node] { return ix.Children(n466, 22) }), func(n467 rt.Node) iter.Seq[rt.Node] { return ix.Children(n467, 21) })
	_ = v_headerRefs
	// $headerRefCount := count($headerRefs[ram:IssuerAssignedID and ram:FormattedIssueDateTime/qdt:DateTimeString])
	v_headerRefCount := rt.Count(rt.Filter(v_headerRefs, func(p468 rt.Node) bool {
		return (rt.Exists(ix.Children(p468, 18)) && rt.Exists(rt.FlatMap(ix.Children(p468, 31), func(n469 rt.Node) iter.Seq[rt.Node] { return ix.Children(n469, 30) })))
	}))
	_ = v_headerRefCount
	// $lineRefsValid := every $line in rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL'] satisfies          exists($line/ram:SpecifiedLineTradeSettlement/ram:InvoiceReferencedDocument[ram:IssuerAssignedID and ram:FormattedIssueDateTime/qdt:DateTimeString])
	v_lineRefsValid := rt.All(rt.FlatMap(ix.Children(c0, 2), func(n470 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n470, 8), func(p471 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p471, 11), func(n472 rt.Node) iter.Seq[rt.Node] { return ix.Children(n472, 12) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p471, 11), func(n473 rt.Node) iter.Seq[rt.Node] { return ix.Children(n473, 12) })), "DETAIL", rt.Eq))
		})
	}), func(v474 rt.Node) bool {
		return rt.Exists(rt.FlatMap(ix.Children(v474, 14), func(n475 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n475, 21), func(p476 rt.Node) bool {
				return (rt.Exists(ix.Children(p476, 18)) && rt.Exists(rt.FlatMap(ix.Children(p476, 31), func(n477 rt.Node) iter.Seq[rt.Node] { return ix.Children(n477, 30) })))
			})
		}))
	})
	_ = v_lineRefsValid
	// [BR-FR-CO-05_BT-3] not($typeCode = ('261', '381', '396', '502', '503')) or ($headerRefCount ge 1 or $lineRefsValid)
	if !(!rt.AnyStr2(d.Strings(v_typeCode), rt.Of("261", "381", "396", "502", "503"), rt.Eq) || (rt.CmpNum(v_headerRefCount, rt.DecInt(1), rt.Ge) || v_lineRefsValid)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-05_BT-3", Flag: "warning", Message: "BR-FR-CO-05/BT-3 : Si le type de facture (BT-3) est un avoir (261, 381, 396, 502, 503), alors : - soit au moins une référence à une facture antérieure (BT-25) avec sa date (BT-26) doit être présente au niveau entête, - soit chaque ligne (BG-25) sans subtype (EXT-FR-FE-163) ou avec subtype 'DETAIL' doit contenir une référence à une facture antérieure (EXT-FR-FE-136) avec sa date (EXT-FR-FE-138). Références entête trouvées : {$headerRefCount}.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m82(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r82(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $dueDate := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradePaymentTerms/ram:DueDateDateTime/udt:DateTimeString
	v_dueDate := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n478 rt.Node) iter.Seq[rt.Node] { return ix.Children(n478, 22) }), func(n479 rt.Node) iter.Seq[rt.Node] { return ix.Children(n479, 29) }), func(n480 rt.Node) iter.Seq[rt.Node] { return ix.Children(n480, 28) }), func(n481 rt.Node) iter.Seq[rt.Node] { return ix.Children(n481, 23) })
	_ = v_dueDate
	// $issueDate := rsm:ExchangedDocument/ram:IssueDateTime/udt:DateTimeString
	v_issueDate := rt.FlatMap(rt.FlatMap(ix.Children(c0, 7), func(n482 rt.Node) iter.Seq[rt.Node] { return ix.Children(n482, 24) }), func(n483 rt.Node) iter.Seq[rt.Node] { return ix.Children(n483, 23) })
	_ = v_issueDate
	// $typeCode := rsm:ExchangedDocument/ram:TypeCode
	v_typeCode := rt.FlatMap(ix.Children(c0, 7), func(n484 rt.Node) iter.Seq[rt.Node] { return ix.Children(n484, 17) })
	_ = v_typeCode
	// $frameworkCode := rsm:ExchangedDocumentContext/ram:BusinessProcessSpecifiedDocumentContextParameter/ram:ID
	v_frameworkCode := rt.FlatMap(rt.FlatMap(ix.Children(c0, 19), func(n485 rt.Node) iter.Seq[rt.Node] { return ix.Children(n485, 20) }), func(n486 rt.Node) iter.Seq[rt.Node] { return ix.Children(n486, 6) })
	_ = v_frameworkCode
	// [BR-FR-CO-07_BT-9] not($dueDate[normalize-space(.)]) or          ($typeCode = ('386', '500', '503') or $frameworkCode = ('B2', 'S2', 'M2') or (every $dt in $dueDate satisfies $dt ge $issueDate))
	if !(!rt.Exists(rt.Filter(v_dueDate, func(p487 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p487)) != "") })) || ((rt.AnyStr2(d.Strings(v_typeCode), rt.Of("386", "500", "503"), rt.Eq) || rt.AnyStr2(d.Strings(v_frameworkCode), rt.Of("B2", "S2", "M2"), rt.Eq)) || rt.All(v_dueDate, func(v488 rt.Node) bool { return rt.AnyStr(d.Strings(v_issueDate), d.StringValue(v488), rt.Flip(rt.Ge)) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-07_BT-9", Flag: "warning", Message: "BR-FR-CO-07/BT-9 : La date d’échéance (BT-9), si présente, doit être postérieure ou égale à la date de facture (BT-2), sauf si la facture est de type acompte (386, 500, 503) ou si le cadre de facturation (BT-23) est B2, S2 ou M2. Valeurs actuelles : Date facture = \"{$issueDate}\", Date échéance = \"{$dueDate}\", Type = \"{$typeCode}\", Cadre = \"{$frameworkCode}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m83(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r83(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $frameworkCode := rsm:ExchangedDocumentContext/ram:BusinessProcessSpecifiedDocumentContextParameter/ram:ID
	v_frameworkCode := rt.FlatMap(rt.FlatMap(ix.Children(c0, 19), func(n489 rt.Node) iter.Seq[rt.Node] { return ix.Children(n489, 20) }), func(n490 rt.Node) iter.Seq[rt.Node] { return ix.Children(n490, 6) })
	_ = v_frameworkCode
	// $typeCode := rsm:ExchangedDocument/ram:TypeCode
	v_typeCode := rt.FlatMap(ix.Children(c0, 7), func(n491 rt.Node) iter.Seq[rt.Node] { return ix.Children(n491, 17) })
	_ = v_typeCode
	// [BR-FR-CO-08_BT-23] not($frameworkCode = ('B4', 'S4', 'M4')) or not($typeCode = ('386', '500', '503'))
	if !(!rt.AnyStr2(d.Strings(v_frameworkCode), rt.Of("B4", "S4", "M4"), rt.Eq) || !rt.AnyStr2(d.Strings(v_typeCode), rt.Of("386", "500", "503"), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-08_BT-23", Flag: "warning", Message: "BR-FR-CO-08/BT-23 : Si le cadre de facturation (BT-23) est B4, S4 ou M4 (factures définitives après acompte), alors le type de facture (BT-3) ne peut pas être une facture ou un avoir d’acompte (386, 500, 503). Valeurs actuelles : BT-23=\"{$frameworkCode}\", BT-3=\"{$typeCode}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m84(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r84(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $frameworkCode := rsm:ExchangedDocumentContext/ram:BusinessProcessSpecifiedDocumentContextParameter/ram:ID
	v_frameworkCode := rt.FlatMap(rt.FlatMap(ix.Children(c0, 19), func(n492 rt.Node) iter.Seq[rt.Node] { return ix.Children(n492, 20) }), func(n493 rt.Node) iter.Seq[rt.Node] { return ix.Children(n493, 6) })
	_ = v_frameworkCode
	// $isPaidMode := $frameworkCode = ('B2', 'S2', 'M2')
	v_isPaidMode := rt.AnyStr2(d.Strings(v_frameworkCode), rt.Of("B2", "S2", "M2"), rt.Eq)
	_ = v_isPaidMode
	// $paidAmount := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TotalPrepaidAmount
	v_paidAmount := rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n494 rt.Node) iter.Seq[rt.Node] { return ix.Children(n494, 22) }), func(n495 rt.Node) iter.Seq[rt.Node] { return ix.Children(n495, 64) }), func(n496 rt.Node) iter.Seq[rt.Node] { return ix.Children(n496, 65) })
	_ = v_paidAmount
	// $totalAmount := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:GrandTotalAmount
	v_totalAmount := rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n497 rt.Node) iter.Seq[rt.Node] { return ix.Children(n497, 22) }), func(n498 rt.Node) iter.Seq[rt.Node] { return ix.Children(n498, 64) }), func(n499 rt.Node) iter.Seq[rt.Node] { return ix.Children(n499, 66) })
	_ = v_totalAmount
	// $dueAmount := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:DuePayableAmount
	v_dueAmount := rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n500 rt.Node) iter.Seq[rt.Node] { return ix.Children(n500, 22) }), func(n501 rt.Node) iter.Seq[rt.Node] { return ix.Children(n501, 64) }), func(n502 rt.Node) iter.Seq[rt.Node] { return ix.Children(n502, 67) })
	_ = v_dueAmount
	// $dueDate := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradePaymentTerms/ram:DueDateDateTime/udt:DateTimeString
	v_dueDate := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n503 rt.Node) iter.Seq[rt.Node] { return ix.Children(n503, 22) }), func(n504 rt.Node) iter.Seq[rt.Node] { return ix.Children(n504, 29) }), func(n505 rt.Node) iter.Seq[rt.Node] { return ix.Children(n505, 28) }), func(n506 rt.Node) iter.Seq[rt.Node] { return ix.Children(n506, 23) })
	_ = v_dueDate
	// [BR-FR-CO-09_BT-23-1] not($isPaidMode) or (xs:decimal($paidAmount) = xs:decimal($totalAmount))
	if !(!v_isPaidMode || rt.CmpNum(d.FirstDec(v_paidAmount), d.FirstDec(v_totalAmount), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-09_BT-23-1", Flag: "warning", Message: "BR-FR-CO-09/BT-23 : Si le cadre de facturation (BT-23) est B2, S2 ou M2 (facture déjà payée), alors le montant déjà payé (BT-113) doit être égal au montant total TTC (BT-112). Montant payé : {$paidAmount}, Montant total : {$totalAmount}.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-09_BT-23-2] not($isPaidMode) or (xs:decimal($dueAmount) = 0)
	if !(!v_isPaidMode || rt.CmpNum(d.FirstDec(v_dueAmount), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-09_BT-23-2", Flag: "warning", Message: "BR-FR-CO-09/BT-23 : Si le cadre de facturation (BT-23) est B2, S2 ou M2, alors le net à payer (BT-115) doit être égal à 0. Net à payer : {$dueAmount}.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-09_BT-23-3] not($isPaidMode) or $dueDate[normalize-space(.)]
	if !(!v_isPaidMode || rt.Exists(rt.Filter(v_dueDate, func(p507 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p507)) != "") }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-09_BT-23-3", Flag: "warning", Message: "BR-FR-CO-09/BT-23 : Si le cadre de facturation (BT-23) est B2, S2 ou M2, alors la date d’échéance (BT-9) doit être renseignée et correspondre à la date de paiement. Date d’échéance actuelle : {$dueDate}.", Location: d.Location(c0)})
	}
}

// contexte : rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty
func m85(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool {
		p508, ok := d.Parent(node)
		return ok && ((ix.Code(p508) == 3) && func() bool { p509, ok := d.Parent(p508); return ok && (ix.Code(p509) == 2) }())
	}())
}

func r85(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_BT-29-1] every $id in ram:GlobalID satisfies $id/@schemeID
	if !(rt.All(ix.Children(c0, 41), func(v510 rt.Node) bool { return rt.Exists(d.AttrSeq(v510, "", "schemeID")) })) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-29-1", Flag: "warning", Message: "BR-FR-CO-10/BT-29 : Si l’identifiant global du vendeur (BT-29) est renseigné, alors son schéma (BT-29-1) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_BT-29-2] count(distinct-values(ram:GlobalID/@schemeID)) = count(ram:GlobalID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(ix.Children(c0, 41), func(n511 rt.Node) iter.Seq[string] { return d.AttrSeq(n511, "", "schemeID") }))), rt.Count(rt.FlatMap(ix.Children(c0, 41), func(n512 rt.Node) iter.Seq[string] { return d.AttrSeq(n512, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-29-2", Flag: "warning", Message: "BR-FR-CO-10/BT-29 : Chaque schemeID ne peut apparaître qu’une seule fois dans l'identifiant privé du vendeur (BT-29).", Location: d.Location(c0)})
	}
}

// contexte : rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty
func m86(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 42) && func() bool {
		p513, ok := d.Parent(node)
		return ok && ((ix.Code(p513) == 3) && func() bool { p514, ok := d.Parent(p513); return ok && (ix.Code(p514) == 2) }())
	}())
}

func r86(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_BT-46-1] every $id in ram:GlobalID satisfies $id/@schemeID
	if !(rt.All(ix.Children(c0, 41), func(v515 rt.Node) bool { return rt.Exists(d.AttrSeq(v515, "", "schemeID")) })) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-46-1", Flag: "warning", Message: "BR-FR-CO-10/BT-46 : Si l’identifiant global de l'acheteur (BT-46) est renseigné, alors son schéma (BT-46-1) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_BT-46-2] count(distinct-values(ram:GlobalID/@schemeID)) = count(ram:GlobalID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(ix.Children(c0, 41), func(n516 rt.Node) iter.Seq[string] { return d.AttrSeq(n516, "", "schemeID") }))), rt.Count(rt.FlatMap(ix.Children(c0, 41), func(n517 rt.Node) iter.Seq[string] { return d.AttrSeq(n517, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-46-2", Flag: "warning", Message: "BR-FR-CO-10/BT-46 : Chaque schemeID ne peut apparaître qu’une seule fois dans l'identifiant privé de l'acheteur (BT-46).", Location: d.Location(c0)})
	}
}

// contexte : rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayeeTradeParty
func m87(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 43) && func() bool {
		p518, ok := d.Parent(node)
		return ok && ((ix.Code(p518) == 22) && func() bool { p519, ok := d.Parent(p518); return ok && (ix.Code(p519) == 2) }())
	}())
}

func r87(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_BT-60-1] every $id in ram:GlobalID satisfies $id/@schemeID
	if !(rt.All(ix.Children(c0, 41), func(v520 rt.Node) bool { return rt.Exists(d.AttrSeq(v520, "", "schemeID")) })) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-60-1", Flag: "warning", Message: "BR-FR-CO-10/BT-60 : Si l’identifiant global du bénéficiaire (BT-60) est renseigné, alors son schéma (BT-60-1) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_BT-60-2] count(distinct-values(ram:GlobalID/@schemeID)) = count(ram:GlobalID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(ix.Children(c0, 41), func(n521 rt.Node) iter.Seq[string] { return d.AttrSeq(n521, "", "schemeID") }))), rt.Count(rt.FlatMap(ix.Children(c0, 41), func(n522 rt.Node) iter.Seq[string] { return d.AttrSeq(n522, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-60-2", Flag: "warning", Message: "BR-FR-CO-10/BT-60 : Chaque schemeID ne peut apparaître qu’une seule fois dans l'identifiant privé du bénéficiaire (BT-60).", Location: d.Location(c0)})
	}
}

// contexte : rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerAgentTradeParty
func m88(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 44) && func() bool {
		p523, ok := d.Parent(node)
		return ok && ((ix.Code(p523) == 3) && func() bool { p524, ok := d.Parent(p523); return ok && (ix.Code(p524) == 2) }())
	}())
}

func r88(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_EXT-FR-FE-06-1] every $id in ram:GlobalID satisfies $id/@schemeID
	if !(rt.All(ix.Children(c0, 41), func(v525 rt.Node) bool { return rt.Exists(d.AttrSeq(v525, "", "schemeID")) })) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-06-1", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-06 : Si l’identifiant global de l'agent d'acheteur (EXT-FR-FE-06) est renseigné, alors son schéma (EXT-FR-FE-07) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_EXT-FR-FE-06-2] count(distinct-values(ram:GlobalID/@schemeID)) = count(ram:GlobalID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(ix.Children(c0, 41), func(n526 rt.Node) iter.Seq[string] { return d.AttrSeq(n526, "", "schemeID") }))), rt.Count(rt.FlatMap(ix.Children(c0, 41), func(n527 rt.Node) iter.Seq[string] { return d.AttrSeq(n527, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-06-2", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-06 : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé de l'agent d'acheteur (EXT-FR-FE-06).", Location: d.Location(c0)})
	}
}

// contexte : rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayerTradeParty
func m89(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 45) && func() bool {
		p528, ok := d.Parent(node)
		return ok && ((ix.Code(p528) == 22) && func() bool { p529, ok := d.Parent(p528); return ok && (ix.Code(p529) == 2) }())
	}())
}

func r89(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_EXT-FR-FE-46-1] every $id in ram:GlobalID satisfies $id/@schemeID
	if !(rt.All(ix.Children(c0, 41), func(v530 rt.Node) bool { return rt.Exists(d.AttrSeq(v530, "", "schemeID")) })) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-46-1", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-46 : Si l’identifiant global du payeur (EXT-FR-FE-46) est renseigné, alors son schéma (EXT-FR-FE-47) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_EXT-FR-FE-46-2] count(distinct-values(ram:GlobalID/@schemeID)) = count(ram:GlobalID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(ix.Children(c0, 41), func(n531 rt.Node) iter.Seq[string] { return d.AttrSeq(n531, "", "schemeID") }))), rt.Count(rt.FlatMap(ix.Children(c0, 41), func(n532 rt.Node) iter.Seq[string] { return d.AttrSeq(n532, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-46-2", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-46 : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé du payeur (EXT-FR-FE-46).", Location: d.Location(c0)})
	}
}

// contexte : rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SalesAgentTradeParty
func m90(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 46) && func() bool {
		p533, ok := d.Parent(node)
		return ok && ((ix.Code(p533) == 3) && func() bool { p534, ok := d.Parent(p533); return ok && (ix.Code(p534) == 2) }())
	}())
}

func r90(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_EXT-FR-FE-69-1] every $id in ram:GlobalID satisfies $id/@schemeID
	if !(rt.All(ix.Children(c0, 41), func(v535 rt.Node) bool { return rt.Exists(d.AttrSeq(v535, "", "schemeID")) })) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-69-1", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-69 : Si l’identifiant global de l'agent du vendeur (EXT-FR-FE-69) est renseigné, alors son schéma (EXT-FR-FE-70) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_EXT-FR-FE-69-2] count(distinct-values(ram:GlobalID/@schemeID)) = count(ram:GlobalID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(ix.Children(c0, 41), func(n536 rt.Node) iter.Seq[string] { return d.AttrSeq(n536, "", "schemeID") }))), rt.Count(rt.FlatMap(ix.Children(c0, 41), func(n537 rt.Node) iter.Seq[string] { return d.AttrSeq(n537, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-69-2", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-69 : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé de l'agent du vendeur (EXT-FR-FE-69).", Location: d.Location(c0)})
	}
}

// contexte : rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceeTradeParty
func m91(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && func() bool {
		p538, ok := d.Parent(node)
		return ok && ((ix.Code(p538) == 22) && func() bool { p539, ok := d.Parent(p538); return ok && (ix.Code(p539) == 2) }())
	}())
}

func r91(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_EXT-FR-FE-92-1] every $id in ram:GlobalID satisfies $id/@schemeID
	if !(rt.All(ix.Children(c0, 41), func(v540 rt.Node) bool { return rt.Exists(d.AttrSeq(v540, "", "schemeID")) })) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-92-1", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-92 : Si l’identifiant global du facturé à (EXT-FR-FE-92) est renseigné, alors son schéma (EXT-FR-FE-92-1) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_EXT-FR-FE-92-2] count(distinct-values(ram:GlobalID/@schemeID)) = count(ram:GlobalID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(ix.Children(c0, 41), func(n541 rt.Node) iter.Seq[string] { return d.AttrSeq(n541, "", "schemeID") }))), rt.Count(rt.FlatMap(ix.Children(c0, 41), func(n542 rt.Node) iter.Seq[string] { return d.AttrSeq(n542, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-92-2", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-92 : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé du facturé à (EXT-FR-FE-92).", Location: d.Location(c0)})
	}
}

// contexte : rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoicerTradeParty
func m92(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 48) && func() bool {
		p543, ok := d.Parent(node)
		return ok && ((ix.Code(p543) == 22) && func() bool { p544, ok := d.Parent(p543); return ok && (ix.Code(p544) == 2) }())
	}())
}

func r92(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_EXT-FR-FE-115-1] every $id in ram:GlobalID satisfies $id/@schemeID
	if !(rt.All(ix.Children(c0, 41), func(v545 rt.Node) bool { return rt.Exists(d.AttrSeq(v545, "", "schemeID")) })) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-115-1", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-115 : Si l’identifiant global du facturant (EXT-FR-FE-115) est renseigné, alors son schéma (EXT-FR-FE-116) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_EXT-FR-FE-115-2] count(distinct-values(ram:GlobalID/@schemeID)) = count(ram:GlobalID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(ix.Children(c0, 41), func(n546 rt.Node) iter.Seq[string] { return d.AttrSeq(n546, "", "schemeID") }))), rt.Count(rt.FlatMap(ix.Children(c0, 41), func(n547 rt.Node) iter.Seq[string] { return d.AttrSeq(n547, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-115-2", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-115 : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé du facturant (EXT-FR-FE-115).", Location: d.Location(c0)})
	}
}

// contexte : rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty
func m93(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 49) && func() bool {
		p548, ok := d.Parent(node)
		return ok && ((ix.Code(p548) == 34) && func() bool { p549, ok := d.Parent(p548); return ok && (ix.Code(p549) == 2) }())
	}())
}

func r93(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_BT-71-1] every $id in ram:GlobalID satisfies $id/@schemeID
	if !(rt.All(ix.Children(c0, 41), func(v550 rt.Node) bool { return rt.Exists(d.AttrSeq(v550, "", "schemeID")) })) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-71-1", Flag: "warning", Message: "BR-FR-CO-10/BT-71 : Si l’identifiant global du livré à (BT-71) est renseigné, alors son schéma (BT-71-1) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_BT-71-2] count(distinct-values(ram:GlobalID/@schemeID)) = count(ram:GlobalID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(ix.Children(c0, 41), func(n551 rt.Node) iter.Seq[string] { return d.AttrSeq(n551, "", "schemeID") }))), rt.Count(rt.FlatMap(ix.Children(c0, 41), func(n552 rt.Node) iter.Seq[string] { return d.AttrSeq(n552, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_BT-71-2", Flag: "warning", Message: "BR-FR-CO-10/BT-71 : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé du livré à (BT-71).", Location: d.Location(c0)})
	}
}

// contexte : rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeDelivery/ram:ShipToTradeParty
func m94(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 49) && func() bool {
		p553, ok := d.Parent(node)
		return ok && ((ix.Code(p553) == 38) && func() bool {
			p554, ok := d.Parent(p553)
			return ok && ((ix.Code(p554) == 8) && func() bool { p555, ok := d.Parent(p554); return ok && (ix.Code(p555) == 2) }())
		}())
	}())
}

func r94(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CO-10_EXT-FR-FE-146-1] every $id in ram:GlobalID satisfies $id/@schemeID
	if !(rt.All(ix.Children(c0, 41), func(v556 rt.Node) bool { return rt.Exists(d.AttrSeq(v556, "", "schemeID")) })) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-146-1", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-146 : Si l’identifiant global du livré à à la ligne (EXT-FR-FE-146 ) est renseigné, alors son schéma (EXT-FR-FE-148) doit également être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-CO-10_EXT-FR-FE-146-2] count(distinct-values(ram:GlobalID/@schemeID)) = count(ram:GlobalID/@schemeID)
	if !(rt.CmpNum(rt.Count(rt.Distinct(rt.FlatMap(ix.Children(c0, 41), func(n557 rt.Node) iter.Seq[string] { return d.AttrSeq(n557, "", "schemeID") }))), rt.Count(rt.FlatMap(ix.Children(c0, 41), func(n558 rt.Node) iter.Seq[string] { return d.AttrSeq(n558, "", "schemeID") })), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-10_EXT-FR-FE-146-2", Flag: "warning", Message: "BR-FR-CO-10/EXT-FR-FE-146 : Chaque schemeID ne peut apparaître qu’une seule fois ans l'identifiant privé du livré à à la ligne (EXT-FR-FE-146 ).", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m95(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r95(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $invoiceCurrency := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode
	v_invoiceCurrency := rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n559 rt.Node) iter.Seq[rt.Node] { return ix.Children(n559, 22) }), func(n560 rt.Node) iter.Seq[rt.Node] { return ix.Children(n560, 68) })
	_ = v_invoiceCurrency
	// $accountingCurrency := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode
	v_accountingCurrency := rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n561 rt.Node) iter.Seq[rt.Node] { return ix.Children(n561, 22) }), func(n562 rt.Node) iter.Seq[rt.Node] { return ix.Children(n562, 69) })
	_ = v_accountingCurrency
	// $taxAmountEUR := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount[@currencyID='EUR']
	v_taxAmountEUR := rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n563 rt.Node) iter.Seq[rt.Node] { return ix.Children(n563, 22) }), func(n564 rt.Node) iter.Seq[rt.Node] { return ix.Children(n564, 64) }), func(n565 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n565, 70), func(p566 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p566, "", "currencyID"), "EUR", rt.Eq) })
	})
	_ = v_taxAmountEUR
	// [BR-FR-CO-12_BT-5] not($invoiceCurrency != 'EUR') or          ($accountingCurrency = 'EUR' and string($taxAmountEUR))
	if !(!rt.AnyStr(d.Strings(v_invoiceCurrency), "EUR", rt.Ne) || (rt.AnyStr(d.Strings(v_accountingCurrency), "EUR", rt.Eq) && (d.FirstString(v_taxAmountEUR) != ""))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-12_BT-5", Flag: "warning", Message: "BR-FR-CO-12/BT-5 : Si la devise de facture (BT-5) est différente de EUR, alors : - la devise de comptabilité (BT-6) doit être présente et égale à EUR, - le montant de TVA en devise de comptabilité (BT-111) doit être renseigné, - et sa devise (BT-111-1) doit être égale à EUR. Valeurs actuelles : BT-5=\"{$invoiceCurrency}\", BT-6=\"{$accountingCurrency}\", BT-111=\"{$taxAmountEUR}\"/>\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m96(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r96(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $isAU := exists(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:GlobalID[@schemeID = '0231'])
	v_isAU := rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n567 rt.Node) iter.Seq[rt.Node] { return ix.Children(n567, 3) }), func(n568 rt.Node) iter.Seq[rt.Node] { return ix.Children(n568, 4) }), func(n569 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n569, 41), func(p570 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p570, "", "schemeID"), "0231", rt.Eq) })
	}))
	_ = v_isAU
	// $hasTXDNote := exists(rsm:ExchangedDocument/ram:IncludedNote[ram:SubjectCode = 'TXD' and ram:Content = 'MEMBRE_ASSUJETTI_UNIQUE'])
	v_hasTXDNote := rt.Exists(rt.FlatMap(ix.Children(c0, 7), func(n571 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n571, 39), func(p572 rt.Node) bool {
			return (rt.AnyStr(d.Strings(ix.Children(p572, 40)), "TXD", rt.Eq) && rt.AnyStr(d.Strings(ix.Children(p572, 50)), "MEMBRE_ASSUJETTI_UNIQUE", rt.Eq))
		})
	}))
	_ = v_hasTXDNote
	// [BR-FR-CO-14_BT-29-1] not($isAU) or $hasTXDNote
	if !(!v_isAU || v_hasTXDNote) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-14_BT-29-1", Flag: "warning", Message: "BR-FR-CO-14/BT-29-1 : Si le schéma d’identification du vendeur (BT-29-1) est '0231', cela signifie qu’il est membre d’un assujetti unique. Dans ce cas, une note (BG-1) avec le code sujet 'TXD' (BT-21) et le texte 'MEMBRE_ASSUJETTI_UNIQUE' (BT-22) doit être présente.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice
func m97(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r97(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $isAU := some $id in ./rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:GlobalID satisfies $id/@schemeID = '0231'
	v_isAU := rt.Any(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n573 rt.Node) iter.Seq[rt.Node] { return ix.Children(n573, 3) }), func(n574 rt.Node) iter.Seq[rt.Node] { return ix.Children(n574, 4) }), func(n575 rt.Node) iter.Seq[rt.Node] { return ix.Children(n575, 41) }), func(v576 rt.Node) bool { return rt.AnyStr(d.AttrSeq(v576, "", "schemeID"), "0231", rt.Eq) })
	_ = v_isAU
	// $fiscalRep := rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty
	v_fiscalRep := rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n577 rt.Node) iter.Seq[rt.Node] { return ix.Children(n577, 3) }), func(n578 rt.Node) iter.Seq[rt.Node] { return ix.Children(n578, 71) })
	_ = v_fiscalRep
	// $fiscalVAT := $fiscalRep/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	v_fiscalVAT := rt.FlatMap(rt.FlatMap(v_fiscalRep, func(n579 rt.Node) iter.Seq[rt.Node] { return ix.Children(n579, 72) }), func(n580 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n580, 6), func(p581 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p581, "", "schemeID"), "VA", rt.Eq) })
	})
	_ = v_fiscalVAT
	// [BR-FR-CO-15_BT-29-1] not($isAU) or (exists($fiscalRep) and string($fiscalVAT))
	if !(!v_isAU || (rt.Exists(v_fiscalRep) && (d.FirstString(v_fiscalVAT) != ""))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CO-15_BT-29-1", Flag: "warning", Message: "BR-FR-CO-15/BT-29-1 : Si le vendeur est membre d’un assujetti unique (BT-29-1 = 0231), alors le bloc représentant fiscal (BG-11) doit être présent et contenir le numéro de TVA de l’assujetti unique (BT-63). État actuel : représentant fiscal {if (exists($fiscalRep)) then 'présent' else 'absent'}, numéro de TVA = \"{$fiscalVAT}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:ActualAmount
func m98(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 73) && func() bool {
		p582, ok := d.Parent(node)
		return ok && ((ix.Code(p582) == 54) && func() bool {
			p583, ok := d.Parent(p582)
			return ok && ((ix.Code(p583) == 22) && func() bool {
				p584, ok := d.Parent(p583)
				return ok && ((ix.Code(p584) == 2) && func() bool { p585, ok := d.Parent(p584); return ok && (ix.Code(p585) == 1) }())
			}())
		}())
	}())
}

func r98(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-92_BT-99] custom:is-valid-decimal-19-2(normalize-space(.))
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-92_BT-99", Flag: "warning", Message: "BR-FR-DEC-01/BT-92/BT-99 : Le montant « <value-of select=\".\"/> » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:BasisAmount
func m99(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 74) && func() bool {
		p586, ok := d.Parent(node)
		return ok && ((ix.Code(p586) == 54) && func() bool {
			p587, ok := d.Parent(p586)
			return ok && ((ix.Code(p587) == 22) && func() bool {
				p588, ok := d.Parent(p587)
				return ok && ((ix.Code(p588) == 2) && func() bool {
					p589, ok := d.Parent(p588)
					return ok && ((ix.Code(p589) == 1) && func() bool { p590, ok := d.Parent(p589); return ok && (p590 == 0) }())
				}())
			}())
		}())
	}())
}

func r99(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-93_BT-100] custom:is-valid-decimal-19-2(normalize-space(.))
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-93_BT-100", Flag: "warning", Message: "BR-FR-DEC-01/BT-93 : Le montant « <value-of select=\".\"/> » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:LineTotalAmount
func m100(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 75) && func() bool {
		p591, ok := d.Parent(node)
		return ok && ((ix.Code(p591) == 64) && func() bool {
			p592, ok := d.Parent(p591)
			return ok && ((ix.Code(p592) == 22) && func() bool {
				p593, ok := d.Parent(p592)
				return ok && ((ix.Code(p593) == 2) && func() bool {
					p594, ok := d.Parent(p593)
					return ok && ((ix.Code(p594) == 1) && func() bool { p595, ok := d.Parent(p594); return ok && (p595 == 0) }())
				}())
			}())
		}())
	}())
}

func r100(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-106] custom:is-valid-decimal-19-2(normalize-space(.))
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-106", Flag: "warning", Message: "BR-FR-DEC-01/BT-106 : Le montant « <value-of select=\".\"/> » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:AllowanceTotalAmount
func m101(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 76) && func() bool {
		p596, ok := d.Parent(node)
		return ok && ((ix.Code(p596) == 64) && func() bool {
			p597, ok := d.Parent(p596)
			return ok && ((ix.Code(p597) == 22) && func() bool {
				p598, ok := d.Parent(p597)
				return ok && ((ix.Code(p598) == 2) && func() bool {
					p599, ok := d.Parent(p598)
					return ok && ((ix.Code(p599) == 1) && func() bool { p600, ok := d.Parent(p599); return ok && (p600 == 0) }())
				}())
			}())
		}())
	}())
}

func r101(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-107] custom:is-valid-decimal-19-2(normalize-space(.))
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-107", Flag: "warning", Message: "BR-FR-DEC-01/BT-107 : Le montant « <value-of select=\".\"/> » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:ChargeTotalAmount
func m102(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 77) && func() bool {
		p601, ok := d.Parent(node)
		return ok && ((ix.Code(p601) == 64) && func() bool {
			p602, ok := d.Parent(p601)
			return ok && ((ix.Code(p602) == 22) && func() bool {
				p603, ok := d.Parent(p602)
				return ok && ((ix.Code(p603) == 2) && func() bool {
					p604, ok := d.Parent(p603)
					return ok && ((ix.Code(p604) == 1) && func() bool { p605, ok := d.Parent(p604); return ok && (p605 == 0) }())
				}())
			}())
		}())
	}())
}

func r102(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-108] custom:is-valid-decimal-19-2(normalize-space(.))
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-108", Flag: "warning", Message: "BR-FR-DEC-01/BT-108 : Le montant « <value-of select=\".\"/> » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxBasisTotalAmount
func m103(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 78) && func() bool {
		p606, ok := d.Parent(node)
		return ok && ((ix.Code(p606) == 64) && func() bool {
			p607, ok := d.Parent(p606)
			return ok && ((ix.Code(p607) == 22) && func() bool {
				p608, ok := d.Parent(p607)
				return ok && ((ix.Code(p608) == 2) && func() bool {
					p609, ok := d.Parent(p608)
					return ok && ((ix.Code(p609) == 1) && func() bool { p610, ok := d.Parent(p609); return ok && (p610 == 0) }())
				}())
			}())
		}())
	}())
}

func r103(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-109] custom:is-valid-decimal-19-2(normalize-space(.))
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-109", Flag: "warning", Message: "BR-FR-DEC-01/BT-109 : Le montant « <value-of select=\".\"/> » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount
func m104(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 70) && func() bool {
		p611, ok := d.Parent(node)
		return ok && ((ix.Code(p611) == 64) && func() bool {
			p612, ok := d.Parent(p611)
			return ok && ((ix.Code(p612) == 22) && func() bool {
				p613, ok := d.Parent(p612)
				return ok && ((ix.Code(p613) == 2) && func() bool {
					p614, ok := d.Parent(p613)
					return ok && ((ix.Code(p614) == 1) && func() bool { p615, ok := d.Parent(p614); return ok && (p615 == 0) }())
				}())
			}())
		}())
	}())
}

func r104(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-110] custom:is-valid-decimal-19-2(normalize-space(.))
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-110", Flag: "warning", Message: "BR-FR-DEC-01/BT-110 : Le montant « <value-of select=\".\"/> » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount
func m105(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 70) && func() bool {
		p616, ok := d.Parent(node)
		return ok && ((ix.Code(p616) == 64) && func() bool {
			p617, ok := d.Parent(p616)
			return ok && ((ix.Code(p617) == 22) && func() bool {
				p618, ok := d.Parent(p617)
				return ok && ((ix.Code(p618) == 2) && func() bool {
					p619, ok := d.Parent(p618)
					return ok && ((ix.Code(p619) == 1) && func() bool { p620, ok := d.Parent(p619); return ok && (p620 == 0) }())
				}())
			}())
		}())
	}())
}

func r105(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-111] custom:is-valid-decimal-19-2(normalize-space(.))
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-111", Flag: "warning", Message: "BR-FR-DEC-01/BT-111 : Le montant « <value-of select=\".\"/> » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:GrandTotalAmount
func m106(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 66) && func() bool {
		p621, ok := d.Parent(node)
		return ok && ((ix.Code(p621) == 64) && func() bool {
			p622, ok := d.Parent(p621)
			return ok && ((ix.Code(p622) == 22) && func() bool {
				p623, ok := d.Parent(p622)
				return ok && ((ix.Code(p623) == 2) && func() bool {
					p624, ok := d.Parent(p623)
					return ok && ((ix.Code(p624) == 1) && func() bool { p625, ok := d.Parent(p624); return ok && (p625 == 0) }())
				}())
			}())
		}())
	}())
}

func r106(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-112] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-112", Flag: "warning", Message: "BR-FR-DEC-01/BT-112 : Le montant « {$amount} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TotalPrepaidAmount
func m107(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 65) && func() bool {
		p626, ok := d.Parent(node)
		return ok && ((ix.Code(p626) == 64) && func() bool {
			p627, ok := d.Parent(p626)
			return ok && ((ix.Code(p627) == 22) && func() bool {
				p628, ok := d.Parent(p627)
				return ok && ((ix.Code(p628) == 2) && func() bool {
					p629, ok := d.Parent(p628)
					return ok && ((ix.Code(p629) == 1) && func() bool { p630, ok := d.Parent(p629); return ok && (p630 == 0) }())
				}())
			}())
		}())
	}())
}

func r107(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-113] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-113", Flag: "warning", Message: "BR-FR-DEC-01/BT-113 : Le montant « {$amount} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:RoundingAmount
func m108(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 79) && func() bool {
		p631, ok := d.Parent(node)
		return ok && ((ix.Code(p631) == 64) && func() bool {
			p632, ok := d.Parent(p631)
			return ok && ((ix.Code(p632) == 22) && func() bool {
				p633, ok := d.Parent(p632)
				return ok && ((ix.Code(p633) == 2) && func() bool {
					p634, ok := d.Parent(p633)
					return ok && ((ix.Code(p634) == 1) && func() bool { p635, ok := d.Parent(p634); return ok && (p635 == 0) }())
				}())
			}())
		}())
	}())
}

func r108(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-114] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-114", Flag: "warning", Message: "BR-FR-DEC-01/BT-114 : Le montant « {$amount} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:DuePayableAmount
func m109(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 67) && func() bool {
		p636, ok := d.Parent(node)
		return ok && ((ix.Code(p636) == 64) && func() bool {
			p637, ok := d.Parent(p636)
			return ok && ((ix.Code(p637) == 22) && func() bool {
				p638, ok := d.Parent(p637)
				return ok && ((ix.Code(p638) == 2) && func() bool {
					p639, ok := d.Parent(p638)
					return ok && ((ix.Code(p639) == 1) && func() bool { p640, ok := d.Parent(p639); return ok && (p640 == 0) }())
				}())
			}())
		}())
	}())
}

func r109(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-115] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-115", Flag: "warning", Message: "BR-FR-DEC-01/BT-115 : Le montant « {$amount} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:BasisAmount
func m110(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 74) && func() bool {
		p641, ok := d.Parent(node)
		return ok && ((ix.Code(p641) == 27) && func() bool {
			p642, ok := d.Parent(p641)
			return ok && ((ix.Code(p642) == 22) && func() bool {
				p643, ok := d.Parent(p642)
				return ok && ((ix.Code(p643) == 2) && func() bool {
					p644, ok := d.Parent(p643)
					return ok && ((ix.Code(p644) == 1) && func() bool { p645, ok := d.Parent(p644); return ok && (p645 == 0) }())
				}())
			}())
		}())
	}())
}

func r110(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-116] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-116", Flag: "warning", Message: "BR-FR-DEC-01/BT-116 : Le montant « {$amount} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CalculatedAmount
func m111(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 80) && func() bool {
		p646, ok := d.Parent(node)
		return ok && ((ix.Code(p646) == 27) && func() bool {
			p647, ok := d.Parent(p646)
			return ok && ((ix.Code(p647) == 22) && func() bool {
				p648, ok := d.Parent(p647)
				return ok && ((ix.Code(p648) == 2) && func() bool {
					p649, ok := d.Parent(p648)
					return ok && ((ix.Code(p649) == 1) && func() bool { p650, ok := d.Parent(p649); return ok && (p650 == 0) }())
				}())
			}())
		}())
	}())
}

func r111(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-117] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-117", Flag: "warning", Message: "BR-FR-DEC-01/BT-117 : Le montant « {$amount} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount
func m112(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 75) && func() bool {
		p651, ok := d.Parent(node)
		return ok && ((ix.Code(p651) == 81) && func() bool {
			p652, ok := d.Parent(p651)
			return ok && ((ix.Code(p652) == 14) && func() bool {
				p653, ok := d.Parent(p652)
				return ok && ((ix.Code(p653) == 8) && func() bool {
					p654, ok := d.Parent(p653)
					return ok && ((ix.Code(p654) == 2) && func() bool {
						p655, ok := d.Parent(p654)
						return ok && ((ix.Code(p655) == 1) && func() bool { p656, ok := d.Parent(p655); return ok && (p656 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r112(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-131] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-131", Flag: "warning", Message: "BR-FR-DEC-01/BT-131 : Le montant « {$amount} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:ActualAmount
func m113(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 73) && func() bool {
		p657, ok := d.Parent(node)
		return ok && ((ix.Code(p657) == 54) && func() bool {
			p658, ok := d.Parent(p657)
			return ok && ((ix.Code(p658) == 14) && func() bool {
				p659, ok := d.Parent(p658)
				return ok && ((ix.Code(p659) == 8) && func() bool {
					p660, ok := d.Parent(p659)
					return ok && ((ix.Code(p660) == 2) && func() bool {
						p661, ok := d.Parent(p660)
						return ok && ((ix.Code(p661) == 1) && func() bool { p662, ok := d.Parent(p661); return ok && (p662 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r113(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-136_BT-141] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-136_BT-141", Flag: "warning", Message: "BR-FR-DEC-01/BT-136 : Le montant « {$amount} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:BasisAmount
func m114(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 74) && func() bool {
		p663, ok := d.Parent(node)
		return ok && ((ix.Code(p663) == 54) && func() bool {
			p664, ok := d.Parent(p663)
			return ok && ((ix.Code(p664) == 14) && func() bool {
				p665, ok := d.Parent(p664)
				return ok && ((ix.Code(p665) == 8) && func() bool {
					p666, ok := d.Parent(p665)
					return ok && ((ix.Code(p666) == 2) && func() bool {
						p667, ok := d.Parent(p666)
						return ok && ((ix.Code(p667) == 1) && func() bool { p668, ok := d.Parent(p667); return ok && (p668 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r114(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-01_BT-137_BT-142] custom:is-valid-decimal-19-2($amount)
	if !(fn_custom_is_valid_decimal_19_2(d, ix, g, v_amount)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-01_BT-137_BT-142", Flag: "warning", Message: "BR-FR-DEC-01/BT-137 : Le montant « {$amount} » est invalide. Il doit comporter au plus 2 décimales, être exprimé avec un point comme séparateur, et ne pas dépasser 19 caractères (hors séparateur). Le signe « - » est autorisé. Veuillez corriger ce montant.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeDelivery/ram:BilledQuantity
func m115(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 82) && func() bool {
		p669, ok := d.Parent(node)
		return ok && ((ix.Code(p669) == 38) && func() bool {
			p670, ok := d.Parent(p669)
			return ok && ((ix.Code(p670) == 8) && func() bool {
				p671, ok := d.Parent(p670)
				return ok && ((ix.Code(p671) == 2) && func() bool { p672, ok := d.Parent(p671); return ok && (ix.Code(p672) == 1) }())
			}())
		}())
	}())
}

func r115(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $quantity := normalize-space(.)
	v_quantity := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_quantity
	// [BR-FR-DEC-02_BT-129] custom:is-valid-decimal-19-4($quantity)
	if !(fn_custom_is_valid_decimal_19_4(d, ix, g, v_quantity)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-02_BT-129", Flag: "warning", Message: "BR-FR-DEC-02/BT-129 : La quantité « {$quantity} » est invalide. Elle doit : - être un nombre avec au plus 4 décimales (séparateur « . »), - contenir au maximum 19 caractères (hors séparateur), - et peut commencer par un signe « - ». Veuillez corriger cette quantité pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeAgreement/ram:NetPriceProductTradePrice/ram:BasisQuantity
func m116(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 83) && func() bool {
		p673, ok := d.Parent(node)
		return ok && ((ix.Code(p673) == 84) && func() bool {
			p674, ok := d.Parent(p673)
			return ok && ((ix.Code(p674) == 9) && func() bool {
				p675, ok := d.Parent(p674)
				return ok && ((ix.Code(p675) == 8) && func() bool {
					p676, ok := d.Parent(p675)
					return ok && ((ix.Code(p676) == 2) && func() bool { p677, ok := d.Parent(p676); return ok && (ix.Code(p677) == 1) }())
				}())
			}())
		}())
	}())
}

func r116(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $quantity := normalize-space(.)
	v_quantity := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_quantity
	// [BR-FR-DEC-02_BT-149] custom:is-valid-decimal-19-4($quantity)
	if !(fn_custom_is_valid_decimal_19_4(d, ix, g, v_quantity)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-02_BT-149", Flag: "warning", Message: "BR-FR-DEC-02/BT-149 : La quantité « {$quantity} » est invalide. Elle doit : - être un nombre avec au plus 4 décimales (séparateur « . »), - contenir au maximum 19 caractères (hors séparateur), - et peut commencer par un signe « - ». Veuillez corriger cette quantité pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeAgreement/ram:NetPriceProductTradePrice/ram:ChargeAmount
func m117(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 85) && func() bool {
		p678, ok := d.Parent(node)
		return ok && ((ix.Code(p678) == 84) && func() bool {
			p679, ok := d.Parent(p678)
			return ok && ((ix.Code(p679) == 9) && func() bool {
				p680, ok := d.Parent(p679)
				return ok && ((ix.Code(p680) == 8) && func() bool {
					p681, ok := d.Parent(p680)
					return ok && ((ix.Code(p681) == 2) && func() bool { p682, ok := d.Parent(p681); return ok && (ix.Code(p682) == 1) }())
				}())
			}())
		}())
	}())
}

func r117(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-03_BT-146] (custom:isSpecialContractBD(/rsm:CrossIndustryInvoice) and custom:is-valid-decimal-19-6($amount)) or (not(custom:isSpecialContractBD(/rsm:CrossIndustryInvoice)) and custom:is-valid-decimal-19-6-positive($amount))
	if !((fn_custom_isSpecialContractBD(d, ix, g, g.h0()) && fn_custom_is_valid_decimal_19_6(d, ix, g, v_amount)) || (!fn_custom_isSpecialContractBD(d, ix, g, g.h0()) && fn_custom_is_valid_decimal_19_6_positive(d, ix, g, v_amount))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-03_BT-146", Flag: "warning", Message: "BR-FR-DEC-03/BT-146 : Le montant « {$amount} » est invalide. Il doit : - être un nombre strictement positif (sans signe « - »), sauf si Cadre de Facturation (BT-23) est S9, M9 ou B9 (bi-directionnel) - comporter au plus 6 décimales (séparateur « . »), - contenir au maximum 19 caractères (hors séparateur). Veuillez corriger ce montant pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeAgreement/ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ActualAmount
func m118(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 73) && func() bool {
		p683, ok := d.Parent(node)
		return ok && ((ix.Code(p683) == 86) && func() bool {
			p684, ok := d.Parent(p683)
			return ok && ((ix.Code(p684) == 87) && func() bool {
				p685, ok := d.Parent(p684)
				return ok && ((ix.Code(p685) == 9) && func() bool {
					p686, ok := d.Parent(p685)
					return ok && ((ix.Code(p686) == 8) && func() bool {
						p687, ok := d.Parent(p686)
						return ok && ((ix.Code(p687) == 2) && func() bool { p688, ok := d.Parent(p687); return ok && (ix.Code(p688) == 1) }())
					}())
				}())
			}())
		}())
	}())
}

func r118(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-03_BT-147] (custom:isSpecialContractBD(/rsm:CrossIndustryInvoice) and custom:is-valid-decimal-19-6($amount)) or (not(custom:isSpecialContractBD(/rsm:CrossIndustryInvoice)) and custom:is-valid-decimal-19-6-positive($amount))
	if !((fn_custom_isSpecialContractBD(d, ix, g, g.h0()) && fn_custom_is_valid_decimal_19_6(d, ix, g, v_amount)) || (!fn_custom_isSpecialContractBD(d, ix, g, g.h0()) && fn_custom_is_valid_decimal_19_6_positive(d, ix, g, v_amount))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-03_BT-147", Flag: "warning", Message: "BR-FR-DEC-03/BT-147 : Le montant « {$amount} » est invalide. Il doit : - être un nombre strictement positif (sans signe « - »), sauf si Cadre de Facturation (BT-23) est S9, M9 ou B9 (bi-directionnel) - comporter au plus 6 décimales (séparateur « . »), - contenir au maximum 19 caractères (hors séparateur). Veuillez corriger ce montant pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeAgreement/ram:GrossPriceProductTradePrice/ram:ChargeAmount
func m119(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 85) && func() bool {
		p689, ok := d.Parent(node)
		return ok && ((ix.Code(p689) == 87) && func() bool {
			p690, ok := d.Parent(p689)
			return ok && ((ix.Code(p690) == 9) && func() bool {
				p691, ok := d.Parent(p690)
				return ok && ((ix.Code(p691) == 8) && func() bool {
					p692, ok := d.Parent(p691)
					return ok && ((ix.Code(p692) == 2) && func() bool { p693, ok := d.Parent(p692); return ok && (ix.Code(p693) == 1) }())
				}())
			}())
		}())
	}())
}

func r119(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $amount := normalize-space(.)
	v_amount := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_amount
	// [BR-FR-DEC-03_BT-148] (custom:isSpecialContractBD(/rsm:CrossIndustryInvoice) and custom:is-valid-decimal-19-6($amount)) or (not(custom:isSpecialContractBD(/rsm:CrossIndustryInvoice)) and custom:is-valid-decimal-19-6-positive($amount))
	if !((fn_custom_isSpecialContractBD(d, ix, g, g.h0()) && fn_custom_is_valid_decimal_19_6(d, ix, g, v_amount)) || (!fn_custom_isSpecialContractBD(d, ix, g, g.h0()) && fn_custom_is_valid_decimal_19_6_positive(d, ix, g, v_amount))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-03_BT-148", Flag: "warning", Message: "BR-FR-DEC-03/BT-148 : Le montant « {$amount} » est invalide. Il doit : - être un nombre strictement positif (sans signe « - »), sauf si Cadre de Facturation (BT-23) est S9, M9 ou B9 (bi-directionnel) - comporter au plus 6 décimales (séparateur « . »), - contenir au maximum 19 caractères (hors séparateur). Veuillez corriger ce montant pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:CategoryTradeTax/ram:RateApplicablePercent
func m120(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 56) && func() bool {
		p694, ok := d.Parent(node)
		return ok && ((ix.Code(p694) == 53) && func() bool {
			p695, ok := d.Parent(p694)
			return ok && ((ix.Code(p695) == 54) && func() bool {
				p696, ok := d.Parent(p695)
				return ok && ((ix.Code(p696) == 22) && func() bool {
					p697, ok := d.Parent(p696)
					return ok && ((ix.Code(p697) == 2) && func() bool { p698, ok := d.Parent(p697); return ok && (ix.Code(p698) == 1) }())
				}())
			}())
		}())
	}())
}

func r120(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := normalize-space(.)
	v_rate := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_rate
	// [BR-FR-DEC-04_BT-96_BT-103] custom:is-valid-percent-4-2-positive($rate)
	if !(fn_custom_is_valid_percent_4_2_positive(d, ix, g, v_rate)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-04_BT-96_BT-103", Flag: "warning", Message: "BR-FR-DEC-04/BT-96 ou BT-103 : Le taux de TVA « {$rate} » est invalide. Il doit : - être un nombre strictement positif (sans signe « - »), - comporter au plus 2 décimales (séparateur « . »), - contenir au maximum 4 caractères (hors séparateur). Veuillez corriger ce taux pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:RateApplicablePercent
func m121(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 56) && func() bool {
		p699, ok := d.Parent(node)
		return ok && ((ix.Code(p699) == 27) && func() bool {
			p700, ok := d.Parent(p699)
			return ok && ((ix.Code(p700) == 22) && func() bool {
				p701, ok := d.Parent(p700)
				return ok && ((ix.Code(p701) == 2) && func() bool { p702, ok := d.Parent(p701); return ok && (ix.Code(p702) == 1) }())
			}())
		}())
	}())
}

func r121(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := normalize-space(.)
	v_rate := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_rate
	// [BR-FR-DEC-04_BT-119] custom:is-valid-percent-4-2-positive($rate)
	if !(fn_custom_is_valid_percent_4_2_positive(d, ix, g, v_rate)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-04_BT-119", Flag: "warning", Message: "BR-FR-DEC-04/BT-119 : Le taux de TVA « {$rate} » est invalide. Il doit : - être un nombre strictement positif (sans signe « - »), - comporter au plus 2 décimales (séparateur « . »), - contenir au maximum 4 caractères (hors séparateur). Veuillez corriger ce taux pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:RateApplicablePercent
func m122(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 56) && func() bool {
		p703, ok := d.Parent(node)
		return ok && ((ix.Code(p703) == 27) && func() bool {
			p704, ok := d.Parent(p703)
			return ok && ((ix.Code(p704) == 14) && func() bool {
				p705, ok := d.Parent(p704)
				return ok && ((ix.Code(p705) == 8) && func() bool {
					p706, ok := d.Parent(p705)
					return ok && ((ix.Code(p706) == 2) && func() bool { p707, ok := d.Parent(p706); return ok && (ix.Code(p707) == 1) }())
				}())
			}())
		}())
	}())
}

func r122(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := normalize-space(.)
	v_rate := rt.NormalizeSpace(d.StringValue(c0))
	_ = v_rate
	// [BR-FR-DEC-04_BT-152] custom:is-valid-percent-4-2-positive($rate)
	if !(fn_custom_is_valid_percent_4_2_positive(d, ix, g, v_rate)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-DEC-04_BT-152", Flag: "warning", Message: "BR-FR-DEC-04/BT-152 : Le taux de TVA « {$rate} » est invalide. Il doit : - être un nombre strictement positif (sans signe « - »), - comporter au plus 2 décimales (séparateur « . »), - contenir au maximum 4 caractères (hors séparateur). Veuillez corriger ce taux pour respecter le format requis.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode
func m123(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool {
		p708, ok := d.Parent(node)
		return ok && ((ix.Code(p708) == 11) && func() bool {
			p709, ok := d.Parent(p708)
			return ok && ((ix.Code(p709) == 8) && func() bool {
				p710, ok := d.Parent(p709)
				return ok && ((ix.Code(p710) == 2) && func() bool { p711, ok := d.Parent(p710); return ok && (ix.Code(p711) == 1) }())
			}())
		}())
	}())
}

func r123(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-01_EXT-FR-FE-163] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice))          or (normalize-space(.) != '')
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-01_EXT-FR-FE-163", Flag: "fatal", Message: "BR-FR-MV-01/EXT-FR-FE-163 : Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, chaque ligne (BG-25) doit contenir un sous-type de ligne (ram:LineStatusReasonCode). Valeur actuelle : \"{.}\". Veuillez vérifier que le sous-type est renseigné, Veuillez vérifier que le sous-type est renseigné pour toutes les lignes.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction
func m124(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p712, ok := d.Parent(node); return ok && (ix.Code(p712) == 1) }())
}

func r124(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-02_EXT-FR-FE-163] not(custom:isSpecialContractMV(/rsm:CrossIndustryInvoice)) or (count(ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP' and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]) >= 1)
	if !(!fn_custom_isSpecialContractMV(d, ix, g, g.h0()) || rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 8), func(p713 rt.Node) bool {
		return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p713, 11), func(n714 rt.Node) iter.Seq[rt.Node] { return ix.Children(n714, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(p713, 11), func(n715 rt.Node) iter.Seq[rt.Node] { return ix.Children(n715, 13) })))
	})), rt.DecInt(1), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-02_EXT-FR-FE-163", Flag: "fatal", Message: "BR-FR-MV-02/EXT-FR-FE-163 : Lorsque le cadre de facturation (BT-23) est S8, B8 ou M8, la facture doit contenir au moins une ligne (BG-25) avec le sous-type de ligne (ram:LineStatusReasonCode) égal à \"GROUP\" et sans identifiant de ligne parent (ram:ParentLineID). Veuillez vérifier que cette ligne est présente.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction
func m125(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p716, ok := d.Parent(node); return ok && (ix.Code(p716) == 1) }())
}

func r125(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-BD-02_EXT-FR-FE-163] not(custom:isSpecialContractBD(/rsm:CrossIndustryInvoice)) or (count(ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP' and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]) = 2)
	if !(!fn_custom_isSpecialContractBD(d, ix, g, g.h0()) || rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 8), func(p717 rt.Node) bool {
		return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p717, 11), func(n718 rt.Node) iter.Seq[rt.Node] { return ix.Children(n718, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(p717, 11), func(n719 rt.Node) iter.Seq[rt.Node] { return ix.Children(n719, 13) })))
	})), rt.DecInt(2), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-BD-02_EXT-FR-FE-163", Flag: "fatal", Message: "BR-FR-BD-02/EXT-FR-FE-163 : Lorsque le cadre de facturation (BT-23) est S9, B9 ou M9, la facture doit contenir exactement deux ligne (BG-25) avec le sous-type de ligne (ram:LineStatusReasonCode) égal à \"GROUP\" et sans identifiant de ligne parent (ram:ParentLineID). Veuillez vérifier que cette ligne est présente.", Location: d.Location(c0)})
	}
	// [BR-FR-BD-02_BT-31] not(custom:isSpecialContractBD(/rsm:CrossIndustryInvoice)) or (count(ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP' and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)        and ram:SpecifiedLineTradeAgreement/ram:ItemSellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID = ../ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID]) = 1)
	if !(!fn_custom_isSpecialContractBD(d, ix, g, g.h0()) || rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 8), func(p720 rt.Node) bool {
		return ((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p720, 11), func(n721 rt.Node) iter.Seq[rt.Node] { return ix.Children(n721, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(p720, 11), func(n722 rt.Node) iter.Seq[rt.Node] { return ix.Children(n722, 13) }))) && rt.AnyStr2(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(p720, 9), func(n723 rt.Node) iter.Seq[rt.Node] { return ix.Children(n723, 10) }), func(n724 rt.Node) iter.Seq[rt.Node] { return ix.Children(n724, 5) }), func(n725 rt.Node) iter.Seq[rt.Node] { return ix.Children(n725, 6) })), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(p720), func(n726 rt.Node) iter.Seq[rt.Node] { return ix.Children(n726, 3) }), func(n727 rt.Node) iter.Seq[rt.Node] { return ix.Children(n727, 4) }), func(n728 rt.Node) iter.Seq[rt.Node] { return ix.Children(n728, 5) }), func(n729 rt.Node) iter.Seq[rt.Node] { return ix.Children(n729, 6) })), rt.Eq))
	})), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-BD-02_BT-31", Flag: "fatal", Message: "BR-FR-BD-02/BT-31 : Lorsque le cadre de facturation (BT-23) est S9, B9 ou M9, la facture doit contenir exactement deux ligne (BG-25) avec le sous-type de ligne (ram:LineStatusReasonCode) égal à \"GROUP\" et sans identifiant de ligne parent (ram:ParentLineID), pour lesquelles l'une a pour ID legal Vendeur à la ligne (EXT-FR-FE-167) l'ID légal du VENDEUR (BT-30). Veuillez vérifier qu'il y a une ligne GROUP avec ID Vendeur de ligne = ID VENDEUR (BT-30).", Location: d.Location(c0)})
	}
	// [BR-FR-BD-02_BT-47] not(custom:isSpecialContractBD(/rsm:CrossIndustryInvoice)) or (count(ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP' and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)        and ram:SpecifiedLineTradeAgreement/ram:ItemSellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID = ../ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:ID]) = 1)
	if !(!fn_custom_isSpecialContractBD(d, ix, g, g.h0()) || rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 8), func(p730 rt.Node) bool {
		return ((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p730, 11), func(n731 rt.Node) iter.Seq[rt.Node] { return ix.Children(n731, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(p730, 11), func(n732 rt.Node) iter.Seq[rt.Node] { return ix.Children(n732, 13) }))) && rt.AnyStr2(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(p730, 9), func(n733 rt.Node) iter.Seq[rt.Node] { return ix.Children(n733, 10) }), func(n734 rt.Node) iter.Seq[rt.Node] { return ix.Children(n734, 5) }), func(n735 rt.Node) iter.Seq[rt.Node] { return ix.Children(n735, 6) })), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(p730), func(n736 rt.Node) iter.Seq[rt.Node] { return ix.Children(n736, 3) }), func(n737 rt.Node) iter.Seq[rt.Node] { return ix.Children(n737, 42) }), func(n738 rt.Node) iter.Seq[rt.Node] { return ix.Children(n738, 5) }), func(n739 rt.Node) iter.Seq[rt.Node] { return ix.Children(n739, 6) })), rt.Eq))
	})), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-BD-02_BT-47", Flag: "fatal", Message: "BR-FR-BD-02/BT-47 : Lorsque le cadre de facturation (BT-23) est S9, B9 ou M9, la facture doit contenir exactement deux ligne (BG-25) avec le sous-type de ligne (ram:LineStatusReasonCode) égal à \"GROUP\" et sans identifiant de ligne parent (ram:ParentLineID), pour lesquelles l'une a pour ID légale de Vendeur à la ligne (EXT-FR-FE-167) l'ID légal de l'ACHETEUR (BT-47). Veuillez vérifier qu'il y a une ligne GROUP avec ID Vendeur de ligne = ID ACHETEUR (BT-47).", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP' and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]
func m126(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 11), func(n740 rt.Node) iter.Seq[rt.Node] { return ix.Children(n740, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 11), func(n741 rt.Node) iter.Seq[rt.Node] { return ix.Children(n741, 13) }))) && func() bool {
		p742, ok := d.Parent(node)
		return ok && ((ix.Code(p742) == 2) && func() bool { p743, ok := d.Parent(p742); return ok && (ix.Code(p743) == 1) }())
	}())
}

func r126(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $invcurrency := ../ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode
	v_invcurrency := rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n744 rt.Node) iter.Seq[rt.Node] { return ix.Children(n744, 22) }), func(n745 rt.Node) iter.Seq[rt.Node] { return ix.Children(n745, 68) })
	_ = v_invcurrency
	// $acccurrency := ../ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode
	v_acccurrency := rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n746 rt.Node) iter.Seq[rt.Node] { return ix.Children(n746, 22) }), func(n747 rt.Node) iter.Seq[rt.Node] { return ix.Children(n747, 69) })
	_ = v_acccurrency
	// [BR-FR-MV-03_EXT-FR-FE-164] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice)) or (normalize-space(./ram:SpecifiedLineTradeAgreement/ram:ItemSellerTradeParty/ram:Name) != '')
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 9), func(n748 rt.Node) iter.Seq[rt.Node] { return ix.Children(n748, 10) }), func(n749 rt.Node) iter.Seq[rt.Node] { return ix.Children(n749, 57) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_EXT-FR-FE-164", Flag: "fatal", Message: "BR-FR-MV-03/EXT-FR-FE-164 : Ligne : {./ram:AssociatedDocumentLineDocument/ram:LineID} : Valeur actuelle : \"{./ram:SpecifiedLineTradeAgreement/ram:ItemSellerTradeParty/ram:Name}\". Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9 et que la ligne est de type GROUP sans parent, le nom du vendeur (ram:Name) doit être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-MV-03_EXT-FR-FE-167] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice)) or (normalize-space(./ram:SpecifiedLineTradeAgreement/ram:ItemSellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID) != '')
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 9), func(n750 rt.Node) iter.Seq[rt.Node] { return ix.Children(n750, 10) }), func(n751 rt.Node) iter.Seq[rt.Node] { return ix.Children(n751, 5) }), func(n752 rt.Node) iter.Seq[rt.Node] { return ix.Children(n752, 6) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_EXT-FR-FE-167", Flag: "fatal", Message: "BR-FR-MV-03/EXT-FR-FE-167 : Ligne : {./ram:AssociatedDocumentLineDocument/ram:LineID} : Valeur actuelle : \"{./ram:SpecifiedLineTradeAgreement/ram:ItemSellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID}\". Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9 et que la ligne est de type GROUP sans parent, l'identifiant du vendeur (ram:ID) doit être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-MV-03_EXT-FR-FE-177] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice)) or (normalize-space(./ram:SpecifiedLineTradeAgreement/ram:ItemSellerTradeParty/ram:PostalTradeAddress/ram:CountryID) != '')
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 9), func(n753 rt.Node) iter.Seq[rt.Node] { return ix.Children(n753, 10) }), func(n754 rt.Node) iter.Seq[rt.Node] { return ix.Children(n754, 88) }), func(n755 rt.Node) iter.Seq[rt.Node] { return ix.Children(n755, 89) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_EXT-FR-FE-177", Flag: "fatal", Message: "BR-FR-MV-03/EXT-FR-FE-177 : Ligne : {./ram:AssociatedDocumentLineDocument/ram:LineID} : Valeur actuelle : \"{./ram:SpecifiedLineTradeAgreement/ram:ItemSellerTradeParty/ram:PostalTradeAddress/ram:CountryID}'. Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9 et que la ligne est de type GROUP sans parent, le code pays du vendeur (ram:CountryID) doit être renseigné.", Location: d.Location(c0)})
	}
	// [BR-FR-MV-03_EXT-FR-FE-181] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice)) or (normalize-space(./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TaxTotalAmount[@currencyID = $invcurrency]) != '')
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n756 rt.Node) iter.Seq[rt.Node] { return ix.Children(n756, 81) }), func(n757 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n757, 70), func(p758 rt.Node) bool {
			return rt.AnyStr2(d.AttrSeq(p758, "", "currencyID"), d.Strings(v_invcurrency), rt.Eq)
		})
	}))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_EXT-FR-FE-181", Flag: "fatal", Message: "BR-FR-MV-03/EXT-FR-FE-181 : Ligne : {./ram:AssociatedDocumentLineDocument/ram:LineID}, Valeur actuelle : \"{./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TaxTotalAmount[@currencyID = $invcurrency]}\". Pour une ligne GROUP sans parent, le montant total avec TVA (ram:TaxTotalAmount) doit être renseigné en devise de facture.", Location: d.Location(c0)})
	}
	// [BR-FR-MV-03_EXT-FR-FE-182] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice)) or not($acccurrency) or ($acccurrency != '' and normalize-space(./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TaxTotalAmount[@currencyID = $acccurrency]) != '')
	if !((!fn_custom_isSpecialContract(d, ix, g, g.h0()) || !rt.Exists(v_acccurrency)) || (rt.AnyStr(d.Strings(v_acccurrency), "", rt.Ne) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n759 rt.Node) iter.Seq[rt.Node] { return ix.Children(n759, 81) }), func(n760 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n760, 70), func(p761 rt.Node) bool {
			return rt.AnyStr2(d.AttrSeq(p761, "", "currencyID"), d.Strings(v_acccurrency), rt.Eq)
		})
	}))), "", rt.Ne))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_EXT-FR-FE-182", Flag: "fatal", Message: "BR-FR-MV-03/EXT-FR-FE-182 : Ligne : {./ram:AssociatedDocumentLineDocument/ram:LineID}, Devise de comptabilité : \"{$acccurrency}\", TVA en ligne : \"{./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TaxTotalAmount[@currencyID = $acccurrency]}\". Pour une ligne GROUP sans parent, le montant total avec TVA (ram:TaxTotalAmount) doit être renseigné en devise de comptabilisation (BT-6) si elle est renseignée.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[       ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP'       and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]/ram:SpecifiedLineTradeSettlement/ram:AdditionalReferencedDocument[ram:ReferenceTypeCode = 'AFL']
func m127(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyStr(d.Strings(ix.Children(node, 16)), "AFL", rt.Eq) && func() bool {
		p762, ok := d.Parent(node)
		return ok && ((ix.Code(p762) == 14) && func() bool {
			p763, ok := d.Parent(p762)
			return ok && ((ix.Code(p763) == 8) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p763, 11), func(n764 rt.Node) iter.Seq[rt.Node] { return ix.Children(n764, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(p763, 11), func(n765 rt.Node) iter.Seq[rt.Node] { return ix.Children(n765, 13) }))) && func() bool {
				p766, ok := d.Parent(p763)
				return ok && ((ix.Code(p766) == 2) && func() bool { p767, ok := d.Parent(p766); return ok && (ix.Code(p767) == 1) }())
			}())
		}())
	}())
}

func r127(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-03_BT-128_AFL] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice)) or ((./ram:TypeCode = '130') and (normalize-space(./ram:IssuerAssignedID) != ''))
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || (rt.AnyStr(d.Strings(ix.Children(c0, 17)), "130", rt.Eq) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 18))), "", rt.Ne))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_BT-128_AFL", Flag: "fatal", Message: "BR-FR-MV-03/BT-128 : Pour une ligne GROUP sans parent, une valeur d'objet facturé (ram:IssuerAssignedID) avec identifiant de schéma (ram:ReferenceTypeCode) = AFL doit être présente. Valeur actuelle : \"{./ram:IssuerAssignedID}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[       ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP'        and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]/ram:SpecifiedLineTradeSettlement/ram:AdditionalReferencedDocument[ram:ReferenceTypeCode = 'AVV']
func m128(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyStr(d.Strings(ix.Children(node, 16)), "AVV", rt.Eq) && func() bool {
		p768, ok := d.Parent(node)
		return ok && ((ix.Code(p768) == 14) && func() bool {
			p769, ok := d.Parent(p768)
			return ok && ((ix.Code(p769) == 8) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p769, 11), func(n770 rt.Node) iter.Seq[rt.Node] { return ix.Children(n770, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(p769, 11), func(n771 rt.Node) iter.Seq[rt.Node] { return ix.Children(n771, 13) }))) && func() bool {
				p772, ok := d.Parent(p769)
				return ok && ((ix.Code(p772) == 2) && func() bool { p773, ok := d.Parent(p772); return ok && (ix.Code(p773) == 1) }())
			}())
		}())
	}())
}

func r128(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-03_BT-128_AVV] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice)) or ((./ram:TypeCode = '130') and (normalize-space(./ram:IssuerAssignedID) != '') and not(./ram:IssuerAssignedID = 'M8' or ./ram:IssuerAssignedID = 'S8' or ./ram:IssuerAssignedID = 'B8'))
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || ((rt.AnyStr(d.Strings(ix.Children(c0, 17)), "130", rt.Eq) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 18))), "", rt.Ne)) && !((rt.AnyStr(d.Strings(ix.Children(c0, 18)), "M8", rt.Eq) || rt.AnyStr(d.Strings(ix.Children(c0, 18)), "S8", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 18)), "B8", rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-03_BT-128_AVV", Flag: "fatal", Message: "BR-FR-MV-03/BT-128 : Pour une ligne GROUP sans parent, une valeur d'objet facturé (BT-128 : ram:IssuerAssignedID) avec identifiant de schéma (BT-128-1 : ram:ReferenceTypeCode) = AVV doit être présente et différente de M8/S8/B8. Valeur actuelle : \"{ram:IssuerAssignedID}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[       ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP'       and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]
func m129(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 11), func(n774 rt.Node) iter.Seq[rt.Node] { return ix.Children(n774, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 11), func(n775 rt.Node) iter.Seq[rt.Node] { return ix.Children(n775, 13) }))) && func() bool {
		p776, ok := d.Parent(node)
		return ok && ((ix.Code(p776) == 2) && func() bool { p777, ok := d.Parent(p776); return ok && (ix.Code(p777) == 1) }())
	}())
}

func r129(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $grouplineID := normalize-space(./ram:AssociatedDocumentLineDocument/ram:LineID)
	v_grouplineID := rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 11), func(n778 rt.Node) iter.Seq[rt.Node] { return ix.Children(n778, 90) })))
	_ = v_grouplineID
	// $sumsubline := sum(../ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:ParentLineID= $grouplineID and ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode != 'INFORMATION']         /ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount)
	v_sumsubline := d.SumNodes(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n779 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n779, 8), func(p780 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p780, 11), func(n781 rt.Node) iter.Seq[rt.Node] { return ix.Children(n781, 13) })), v_grouplineID, rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p780, 11), func(n782 rt.Node) iter.Seq[rt.Node] { return ix.Children(n782, 12) })), "INFORMATION", rt.Ne))
		})
	}), func(n783 rt.Node) iter.Seq[rt.Node] { return ix.Children(n783, 14) }), func(n784 rt.Node) iter.Seq[rt.Node] { return ix.Children(n784, 81) }), func(n785 rt.Node) iter.Seq[rt.Node] { return ix.Children(n785, 75) }))
	_ = v_sumsubline
	// $numberline := count(../ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:ParentLineID= $grouplineID  and ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode != 'INFORMATION']         /ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount)
	v_numberline := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n786 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n786, 8), func(p787 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p787, 11), func(n788 rt.Node) iter.Seq[rt.Node] { return ix.Children(n788, 13) })), v_grouplineID, rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p787, 11), func(n789 rt.Node) iter.Seq[rt.Node] { return ix.Children(n789, 12) })), "INFORMATION", rt.Ne))
		})
	}), func(n790 rt.Node) iter.Seq[rt.Node] { return ix.Children(n790, 14) }), func(n791 rt.Node) iter.Seq[rt.Node] { return ix.Children(n791, 81) }), func(n792 rt.Node) iter.Seq[rt.Node] { return ix.Children(n792, 75) }))
	_ = v_numberline
	// [BR-FR-MV-05_EXT-FR-FE-BG-12] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice))          or (abs(xs:decimal(ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount) - $sumsubline) <= 0.01 * $numberline)
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || rt.CmpNum(rt.Abs(rt.Sub(d.FirstDec(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n793 rt.Node) iter.Seq[rt.Node] { return ix.Children(n793, 81) }), func(n794 rt.Node) iter.Seq[rt.Node] { return ix.Children(n794, 75) })), v_sumsubline)), rt.Mul(rt.DecLit(1, 2), v_numberline), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-05_EXT-FR-FE-BG-12", Flag: "fatal", Message: "BR-FR-MV-05/EXT-FR-FE-BG-12 : Ligne GROUP : {$grouplineID}, Somme Sous lignes : {$sumsubline}, Nbre sous-lignes: {$numberline}. Valeur actuelle : \"{ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount}\". Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, le total HT (BT-131 : ram:LineTotalAmount) de la ligne GROUP doit être égal (tolérance ±0,01 * nombre de sous-lignes) à la somme des totaux HT des lignes enfants dont le ParentLineID correspond à l'identifiant de la ligne GROUP (ram:LineID).", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem
func m130(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool {
		p795, ok := d.Parent(node)
		return ok && ((ix.Code(p795) == 2) && func() bool { p796, ok := d.Parent(p795); return ok && (ix.Code(p796) == 1) }())
	}())
}

func r130(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $parentlineID := ./ram:AssociatedDocumentLineDocument/ram:ParentLineID
	v_parentlineID := rt.FlatMap(ix.Children(c0, 11), func(n797 rt.Node) iter.Seq[rt.Node] { return ix.Children(n797, 13) })
	_ = v_parentlineID
	// $legalID := normalize-space(./ram:SpecifiedLineTradeAgreement/ram:ItemSellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID)
	v_legalID := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 9), func(n798 rt.Node) iter.Seq[rt.Node] { return ix.Children(n798, 10) }), func(n799 rt.Node) iter.Seq[rt.Node] { return ix.Children(n799, 5) }), func(n800 rt.Node) iter.Seq[rt.Node] { return ix.Children(n800, 6) })))
	_ = v_legalID
	// $legalIDParent := normalize-space(../ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineID = $parentlineID]/ram:SpecifiedLineTradeAgreement/ram:ItemSellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID)
	v_legalIDParent := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n801 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n801, 8), func(p802 rt.Node) bool {
			return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p802, 11), func(n803 rt.Node) iter.Seq[rt.Node] { return ix.Children(n803, 90) })), d.Strings(v_parentlineID), rt.Eq)
		})
	}), func(n804 rt.Node) iter.Seq[rt.Node] { return ix.Children(n804, 9) }), func(n805 rt.Node) iter.Seq[rt.Node] { return ix.Children(n805, 10) }), func(n806 rt.Node) iter.Seq[rt.Node] { return ix.Children(n806, 5) }), func(n807 rt.Node) iter.Seq[rt.Node] { return ix.Children(n807, 6) })))
	_ = v_legalIDParent
	// [BR-FR-MV-06_EXT-FR-FE-167] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice))          or ($legalID != '' and (not($parentlineID) or $legalID = $legalIDParent))
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || (rt.CmpStr(v_legalID, "", rt.Ne) && (!rt.Exists(v_parentlineID) || rt.CmpStr(v_legalID, v_legalIDParent, rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-06_EXT-FR-FE-167", Flag: "fatal", Message: "BR-FR-MV-06/EXT-FR-FE-167 : IDligne {./ram:AssociatedDocumentLineDocument/ram:LineID}, ID parent ligne {$parentlineID}, legalID : {$legalID}, ParentlegalID : {$legalIDParent}. Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, chaque ligne (BG-25) doit contenir un identifiant légal de vendeur (ram:ID). Si la ligne a un identifiant de ligne parent (ram:ParentLineID), cet identifiant doit être identique à celui de la ligne parent.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem
func m131(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool {
		p808, ok := d.Parent(node)
		return ok && ((ix.Code(p808) == 2) && func() bool { p809, ok := d.Parent(p808); return ok && (ix.Code(p809) == 1) }())
	}())
}

func r131(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $parentlineID := ./ram:AssociatedDocumentLineDocument/ram:ParentLineID
	v_parentlineID := rt.FlatMap(ix.Children(c0, 11), func(n810 rt.Node) iter.Seq[rt.Node] { return ix.Children(n810, 13) })
	_ = v_parentlineID
	// $numfact := normalize-space(./ram:SpecifiedLineTradeSettlement/ram:AdditionalReferencedDocument[(ram:ReferenceTypeCode = 'AFL') and (ram:TypeCode = '130')]/ram:IssuerAssignedID)
	v_numfact := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n811 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n811, 15), func(p812 rt.Node) bool {
			return (rt.AnyStr(d.Strings(ix.Children(p812, 16)), "AFL", rt.Eq) && rt.AnyStr(d.Strings(ix.Children(p812, 17)), "130", rt.Eq))
		})
	}), func(n813 rt.Node) iter.Seq[rt.Node] { return ix.Children(n813, 18) })))
	_ = v_numfact
	// $numfactparent := normalize-space(../ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineID = $parentlineID]/ram:SpecifiedLineTradeSettlement/ram:AdditionalReferencedDocument[(ram:ReferenceTypeCode = 'AFL') and (ram:TypeCode = '130')]/ram:IssuerAssignedID)
	v_numfactparent := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n814 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n814, 8), func(p815 rt.Node) bool {
			return rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p815, 11), func(n816 rt.Node) iter.Seq[rt.Node] { return ix.Children(n816, 90) })), d.Strings(v_parentlineID), rt.Eq)
		})
	}), func(n817 rt.Node) iter.Seq[rt.Node] { return ix.Children(n817, 14) }), func(n818 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n818, 15), func(p819 rt.Node) bool {
			return (rt.AnyStr(d.Strings(ix.Children(p819, 16)), "AFL", rt.Eq) && rt.AnyStr(d.Strings(ix.Children(p819, 17)), "130", rt.Eq))
		})
	}), func(n820 rt.Node) iter.Seq[rt.Node] { return ix.Children(n820, 18) })))
	_ = v_numfactparent
	// [BR-FR-MV-07_BT-128] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice))          or ($numfact != '' and (not($parentlineID) or $numfact = $numfactparent))
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || (rt.CmpStr(v_numfact, "", rt.Ne) && (!rt.Exists(v_parentlineID) || rt.CmpStr(v_numfact, v_numfactparent, rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-07_BT-128", Flag: "fatal", Message: "BR-FR-MV-07/BT-128 : IDligne {./ram:AssociatedDocumentLineDocument/ram:LineID}, ID parent ligne {$parentlineID}, numfact en ligne {$numfact}, numfact ligne parent : {$numfactparent}. Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, chaque ligne (BG-25) doit contenir un numéro de facture codifié AFL (ram:IssuerAssignedID). Si la ligne a un identifiant de ligne parent (ram:ParentLineID), ce numéro doit être identique à celui de la ligne parent.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']
func m132(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 11), func(n821 rt.Node) iter.Seq[rt.Node] { return ix.Children(n821, 12) })), "DETAIL", rt.Eq) && func() bool {
		p822, ok := d.Parent(node)
		return ok && ((ix.Code(p822) == 2) && func() bool { p823, ok := d.Parent(p822); return ok && (ix.Code(p823) == 1) }())
	}())
}

func r132(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $numfact := normalize-space(./ram:SpecifiedLineTradeSettlement/ram:AdditionalReferencedDocument[(ram:ReferenceTypeCode = 'AFL') and (ram:TypeCode = '130')]/ram:IssuerAssignedID)
	v_numfact := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n824 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n824, 15), func(p825 rt.Node) bool {
			return (rt.AnyStr(d.Strings(ix.Children(p825, 16)), "AFL", rt.Eq) && rt.AnyStr(d.Strings(ix.Children(p825, 17)), "130", rt.Eq))
		})
	}), func(n826 rt.Node) iter.Seq[rt.Node] { return ix.Children(n826, 18) })))
	_ = v_numfact
	// [BR-FR-MV-08_BT-128] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice))         or (normalize-space(./ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReason) != '' and $numfact != '' and starts-with(./ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReason, concat('#', $numfact, '#')))
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || ((rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n827 rt.Node) iter.Seq[rt.Node] { return ix.Children(n827, 27) }), func(n828 rt.Node) iter.Seq[rt.Node] { return ix.Children(n828, 91) }))), "", rt.Ne) && rt.CmpStr(v_numfact, "", rt.Ne)) && strings.HasPrefix(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n829 rt.Node) iter.Seq[rt.Node] { return ix.Children(n829, 27) }), func(n830 rt.Node) iter.Seq[rt.Node] { return ix.Children(n830, 91) })), ("#"+v_numfact+"#")))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-08_BT-128", Flag: "fatal", Message: "BR-FR-MV-08/BT-128 : IDligne {./ram:AssociatedDocumentLineDocument/ram:LineID}, Raison exemption : {./ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReason} / Num fact ligne: {$numfact}. Lorsque le cadre de facturation (BT-23) est S8, B8 ou M8, chaque ligne (BG-25) doit contenir une raison d'exemption TVA en texte commençant par le numéro de sous-facture en ligne entre #.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[       ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP'       and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]
func m133(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 11), func(n831 rt.Node) iter.Seq[rt.Node] { return ix.Children(n831, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 11), func(n832 rt.Node) iter.Seq[rt.Node] { return ix.Children(n832, 13) }))) && func() bool {
		p833, ok := d.Parent(node)
		return ok && ((ix.Code(p833) == 2) && func() bool { p834, ok := d.Parent(p833); return ok && (ix.Code(p834) == 1) }())
	}())
}

func r133(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $numfact := normalize-space(./ram:SpecifiedLineTradeSettlement/ram:AdditionalReferencedDocument[(ram:ReferenceTypeCode = 'AFL') and (ram:TypeCode = '130')]/ram:IssuerAssignedID)
	v_numfact := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n835 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n835, 15), func(p836 rt.Node) bool {
			return (rt.AnyStr(d.Strings(ix.Children(p836, 16)), "AFL", rt.Eq) && rt.AnyStr(d.Strings(ix.Children(p836, 17)), "130", rt.Eq))
		})
	}), func(n837 rt.Node) iter.Seq[rt.Node] { return ix.Children(n837, 18) })))
	_ = v_numfact
	// $sumvat := sum(../ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[(ram:TypeCode = 'VAT') and starts-with(ram:ExemptionReason,concat('#',$numfact,'#'))]/ram:CalculatedAmount)
	v_sumvat := d.SumNodes(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n838 rt.Node) iter.Seq[rt.Node] { return ix.Children(n838, 22) }), func(n839 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n839, 27), func(p840 rt.Node) bool {
			return (rt.AnyStr(d.Strings(ix.Children(p840, 17)), "VAT", rt.Eq) && strings.HasPrefix(d.FirstString(ix.Children(p840, 91)), ("#"+v_numfact+"#")))
		})
	}), func(n841 rt.Node) iter.Seq[rt.Node] { return ix.Children(n841, 80) }))
	_ = v_sumvat
	// $invcurrency := ../ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode
	v_invcurrency := rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n842 rt.Node) iter.Seq[rt.Node] { return ix.Children(n842, 22) }), func(n843 rt.Node) iter.Seq[rt.Node] { return ix.Children(n843, 68) })
	_ = v_invcurrency
	// [BR-FR-MV-09_EXT-FR-FE-181] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice))          or (abs(xs:decimal(./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TaxTotalAmount[@currencyID = $invcurrency]) - $sumvat) <= 0.01)
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || rt.CmpNum(rt.Abs(rt.Sub(d.FirstDec(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n844 rt.Node) iter.Seq[rt.Node] { return ix.Children(n844, 81) }), func(n845 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n845, 70), func(p846 rt.Node) bool {
			return rt.AnyStr2(d.AttrSeq(p846, "", "currencyID"), d.Strings(v_invcurrency), rt.Eq)
		})
	})), v_sumvat)), rt.DecLit(1, 2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-09_EXT-FR-FE-181", Flag: "fatal", Message: "BR-FR-MV-09/EXT-FR-FE-181 : Id Line Group : {./ram:AssociatedDocumentLineDocument/ram:LineID}, Numfact: {$numfact}, Total TVA : {./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TaxTotalAmount[@currencyID = $invcurrency]}, Somme TVA : {$sumvat}. Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, le montant total TVA de la ligne GROUP (EXT-FR-FE-181) doit être égal à la somme des montants de TVA des ventilations TVA (BT-117) dont la raison d'exemption (ram:ExemptionReason) commence par le numéro de facture en ligne (BT-128 avec ReferenceTypeCode = AFL) entre #.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP'       and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]
func m134(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 11), func(n847 rt.Node) iter.Seq[rt.Node] { return ix.Children(n847, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 11), func(n848 rt.Node) iter.Seq[rt.Node] { return ix.Children(n848, 13) }))) && func() bool {
		p849, ok := d.Parent(node)
		return ok && ((ix.Code(p849) == 2) && func() bool { p850, ok := d.Parent(p849); return ok && (ix.Code(p850) == 1) }())
	}())
}

func r134(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $invcurrency := ../ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode
	v_invcurrency := rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n851 rt.Node) iter.Seq[rt.Node] { return ix.Children(n851, 22) }), func(n852 rt.Node) iter.Seq[rt.Node] { return ix.Children(n852, 68) })
	_ = v_invcurrency
	// $parentlineID := ./ram:AssociatedDocumentLineDocument/ram:LineID
	v_parentlineID := rt.FlatMap(ix.Children(c0, 11), func(n853 rt.Node) iter.Seq[rt.Node] { return ix.Children(n853, 90) })
	_ = v_parentlineID
	// $nbligne := count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:ParentLineID = $parentlineID and ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = ('DETAIL', 'GROUP')])
	v_nbligne := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 1), func(n858 rt.Node) iter.Seq[rt.Node] { return ix.Children(n858, 2) }), func(n859 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n859, 8), func(p860 rt.Node) bool {
			return (rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p860, 11), func(n861 rt.Node) iter.Seq[rt.Node] { return ix.Children(n861, 13) })), d.Strings(v_parentlineID), rt.Eq) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p860, 11), func(n862 rt.Node) iter.Seq[rt.Node] { return ix.Children(n862, 12) })), rt.Of("DETAIL", "GROUP"), rt.Eq))
		})
	}))
	_ = v_nbligne
	// [BR-FR-MV-10_EXT-FR-FE-184] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice))          or not(./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:GrandTotalAmount)         or (normalize-space(./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:GrandTotalAmount) != ''          and abs(xs:decimal(./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:GrandTotalAmount)          - xs:decimal(./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount)          - xs:decimal(./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TaxTotalAmount[@currencyID = $invcurrency])) <= 0.01 * $nbligne)
	if !((!fn_custom_isSpecialContract(d, ix, g, g.h0()) || !rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n863 rt.Node) iter.Seq[rt.Node] { return ix.Children(n863, 81) }), func(n864 rt.Node) iter.Seq[rt.Node] { return ix.Children(n864, 66) }))) || (rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n865 rt.Node) iter.Seq[rt.Node] { return ix.Children(n865, 81) }), func(n866 rt.Node) iter.Seq[rt.Node] { return ix.Children(n866, 66) }))), "", rt.Ne) && rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(d.FirstDec(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n867 rt.Node) iter.Seq[rt.Node] { return ix.Children(n867, 81) }), func(n868 rt.Node) iter.Seq[rt.Node] { return ix.Children(n868, 66) })), d.FirstDec(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n869 rt.Node) iter.Seq[rt.Node] { return ix.Children(n869, 81) }), func(n870 rt.Node) iter.Seq[rt.Node] { return ix.Children(n870, 75) }))), d.FirstDec(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n871 rt.Node) iter.Seq[rt.Node] { return ix.Children(n871, 81) }), func(n872 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n872, 70), func(p873 rt.Node) bool {
			return rt.AnyStr2(d.AttrSeq(p873, "", "currencyID"), d.Strings(v_invcurrency), rt.Eq)
		})
	})))), rt.Mul(rt.DecLit(1, 2), v_nbligne), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-10_EXT-FR-FE-184", Flag: "fatal", Message: "BR-FR-MV-10/EXT-FR-FE-184 : Id Line Group : {./ram:AssociatedDocumentLineDocument/ram:LineID}, nb sous-ligne : {$nbligne}, TTC : {./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:GrandTotalAmount}, TVA : {./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TaxTotalAmount[@currencyID = $invcurrency]}, HT : {./ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount} Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, si le montant total avec TVA (ram:GrandTotalAmount) est présent pour une ligne GROUP sans parent, alors la différence entre ce montant et la somme du montant HT (ram:LineTotalAmount) et du montant TVA (ram:TaxTotalAmount) doit être inférieure ou égale à 0,01 × le nombre de sous-lignes DETAIL ou GROUP. Valeur actuelle : \"{.}'.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[ram:SpecifiedLineTradeAgreement/ram:ItemSellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID = $sellerID       and ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP' and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]
func m135(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && ((rt.AnyStr2(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(node, 9), func(n874 rt.Node) iter.Seq[rt.Node] { return ix.Children(n874, 10) }), func(n875 rt.Node) iter.Seq[rt.Node] { return ix.Children(n875, 5) }), func(n876 rt.Node) iter.Seq[rt.Node] { return ix.Children(n876, 6) })), d.Strings(rt.SliceSeq(g.p52_sellerID)), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 11), func(n877 rt.Node) iter.Seq[rt.Node] { return ix.Children(n877, 12) })), "GROUP", rt.Eq)) && !rt.Exists(rt.FlatMap(ix.Children(node, 11), func(n878 rt.Node) iter.Seq[rt.Node] { return ix.Children(n878, 13) }))) && func() bool {
		p879, ok := d.Parent(node)
		return ok && ((ix.Code(p879) == 2) && func() bool { p880, ok := d.Parent(p879); return ok && (ix.Code(p880) == 1) }())
	}())
}

func r135(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $numFactLine := normalize-space(ram:SpecifiedLineTradeSettlement/ram:AdditionalReferencedDocument[(ram:ReferenceTypeCode = 'AFL') and (ram:TypeCode = '130')]/ram:IssuerAssignedID)
	v_numFactLine := rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n881 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n881, 15), func(p882 rt.Node) bool {
			return (rt.AnyStr(d.Strings(ix.Children(p882, 16)), "AFL", rt.Eq) && rt.AnyStr(d.Strings(ix.Children(p882, 17)), "130", rt.Eq))
		})
	}), func(n883 rt.Node) iter.Seq[rt.Node] { return ix.Children(n883, 18) })))
	_ = v_numFactLine
	// [BR-FR-MV-11_BT-128] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice)) or ($nbSubinvoiceSeller = 1) or ($nbSubinvoiceSeller = 0 and $numFactLine = $invID) or ($nbSubinvoiceSeller > 1 and $numFactLine != $invID)
	if !(((!fn_custom_isSpecialContract(d, ix, g, g.h0()) || rt.CmpNum(g.p52_nbSubinvoiceSeller, rt.DecInt(1), rt.Eq)) || (rt.CmpNum(g.p52_nbSubinvoiceSeller, rt.DecInt(0), rt.Eq) && rt.AnyStr(d.Strings(rt.SliceSeq(g.p52_invID)), v_numFactLine, rt.Flip(rt.Eq)))) || (rt.CmpNum(g.p52_nbSubinvoiceSeller, rt.DecInt(1), rt.Gt) && rt.AnyStr(d.Strings(rt.SliceSeq(g.p52_invID)), v_numFactLine, rt.Flip(rt.Ne)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-11_BT-128", Flag: "fatal", Message: "BR-FR-MV-11/BT-128 : ID Seller : {$sellerID}, NB ligne GROUP seller : {./ram:AssociatedDocumentLineDocument/ram:LineID} Numero de facture (BT-1) : {$invID}, Nb de Ligne GROUP avec Num fact : {$nbSubinvoiceSeller}, NumFact de ligne : {$numFactLine}. [BR-FR-MV-11/BT-128]Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, si le Vendeur principal identifié dans le bloc Vendeur (BG-4) de la facture au travers de son identifiant légal (BT-30) dispose d'un groupe de lignes de facturation, alors il doit exister au moins une ligne (BG-25) avec sous-type de ligne (EXT-FR-FE-163) = \"GROUP\" et sans identifiant de ligne Parent (EXT-FR-FE-162), pour laquelle le numéro de facture à la ligne (Valeur de BT-128 avec BT-128-1 = AFL) est égal au numéro de facture (BT-1).", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction
func m136(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p884, ok := d.Parent(node); return ok && (ix.Code(p884) == 1) }())
}

func r136(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-12_BT-128] not(custom:isSpecialContract(/rsm:CrossIndustryInvoice))          or not(ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP' and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]         /ram:SpecifiedLineTradeSettlement/ram:AdditionalReferencedDocument[(ram:ReferenceTypeCode = 'AFL') and (ram:TypeCode = '130')]         /ram:IssuerAssignedID[. = preceding::ram:IssuerAssignedID])
	if !(!fn_custom_isSpecialContract(d, ix, g, g.h0()) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(c0, 8), func(p885 rt.Node) bool {
		return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p885, 11), func(n886 rt.Node) iter.Seq[rt.Node] { return ix.Children(n886, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(p885, 11), func(n887 rt.Node) iter.Seq[rt.Node] { return ix.Children(n887, 13) })))
	}), func(n888 rt.Node) iter.Seq[rt.Node] { return ix.Children(n888, 14) }), func(n889 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n889, 15), func(p890 rt.Node) bool {
			return (rt.AnyStr(d.Strings(ix.Children(p890, 16)), "AFL", rt.Eq) && rt.AnyStr(d.Strings(ix.Children(p890, 17)), "130", rt.Eq))
		})
	}), func(n891 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n891, 18), func(p892 rt.Node) bool {
			return rt.AnyStr(d.Strings(rt.Filter(d.Preceding(p892), func(x893 rt.Node) bool { return (ix.Code(x893) == 18) })), d.StringValue(p892), rt.Flip(rt.Eq))
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-12_BT-128", Flag: "fatal", Message: "BR-FR-MV-12/BT-128 : Lorsque le cadre de facturation (BT-23) est S8, B8, M8 ou S9, B9, M9, les numéros de facture à la ligne (ram:IssuerAssignedID avec ReferenceTypeCode = AFL) pour les lignes GROUP sans parent doivent être uniques. Veuillez vérifier que chaque numéro est distinct.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:TypeCode
func m137(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 17) && func() bool {
		p894, ok := d.Parent(node)
		return ok && ((ix.Code(p894) == 7) && func() bool { p895, ok := d.Parent(p894); return ok && (ix.Code(p895) == 1) }())
	}())
}

func r137(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-13_BT-3] not(custom:isSpecialContractMV(/rsm:CrossIndustryInvoice))          or (normalize-space(.) != ''          and not(. = '389' or . = '261' or . = '501' or . = '500' or . = '502' or . = '471' or . = '473'))
	if !(!fn_custom_isSpecialContractMV(d, ix, g, g.h0()) || (rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne) && !((((((rt.CmpStr(d.StringValue(c0), "389", rt.Eq) || rt.CmpStr(d.StringValue(c0), "261", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "501", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "500", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "502", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "471", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "473", rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-13_BT-3", Flag: "fatal", Message: "BR-FR-MV-13/BT-3 : Lorsque le cadre de facturation (BT-23) est S8, B8 ou M8, le code type de facture (ram:TypeCode) ne doit pas être l'un des types auto-facturés suivants : 389, 261, 501, 500, 502, 471, 473. Valeur actuelle : \"{.}'.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:TypeCode
func m138(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 17) && func() bool {
		p896, ok := d.Parent(node)
		return ok && ((ix.Code(p896) == 7) && func() bool { p897, ok := d.Parent(p896); return ok && (ix.Code(p897) == 1) }())
	}())
}

func r138(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-BD-13_BT-3] not(custom:isSpecialContractBD(/rsm:CrossIndustryInvoice))          or (normalize-space(.) != ''          and (normalize-space(.)) = ('389','261','501','500','502','471','473'))
	if !(!fn_custom_isSpecialContractBD(d, ix, g, g.h0()) || (rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne) && rt.AnyStr(rt.Of("389", "261", "501", "500", "502", "471", "473"), rt.NormalizeSpace(d.StringValue(c0)), rt.Flip(rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-BD-13_BT-3", Flag: "fatal", Message: "BR-FR-BD-13/BT-3 : Lorsque le cadre de facturation (BT-23) est S9, B9 ou M9, le code type de facture (ram:TypeCode) DOIT être l'un des types auto-facturés suivants : 389, 261, 501, 500, 502, 471, 473. Valeur actuelle : \"{.}'.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice[rsm:ExchangedDocument/ram:TypeCode = ('384','472','381','396','503')]/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP' and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]
func m139(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 11), func(n898 rt.Node) iter.Seq[rt.Node] { return ix.Children(n898, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 11), func(n899 rt.Node) iter.Seq[rt.Node] { return ix.Children(n899, 13) }))) && func() bool {
		p900, ok := d.Parent(node)
		return ok && ((ix.Code(p900) == 2) && func() bool {
			p901, ok := d.Parent(p900)
			return ok && ((ix.Code(p901) == 1) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p901, 7), func(n902 rt.Node) iter.Seq[rt.Node] { return ix.Children(n902, 17) })), rt.Of("384", "472", "381", "396", "503"), rt.Eq))
		}())
	}())
}

func r139(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-MV-14-EXT-FR-FE-136] not(custom:isSpecialContractMV(/rsm:CrossIndustryInvoice)) or exists(ram:SpecifiedLineTradeSettlement/ram:InvoiceReferencedDocument/ram:IssuerAssignedID)
	if !(!fn_custom_isSpecialContractMV(d, ix, g, g.h0()) || rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n903 rt.Node) iter.Seq[rt.Node] { return ix.Children(n903, 21) }), func(n904 rt.Node) iter.Seq[rt.Node] { return ix.Children(n904, 18) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-14-EXT-FR-FE-136", Flag: "fatal", Message: "BR-FR-MV-14-EXT-FR-FE-136 : Num Facture antérieure manquant ligne {ram:AssociatedDocumentLineDocument/ram:LineID} : Lorsque le cadre de facturation (BT-23) est S8, B8 ou M8, et pour les factures rectificatives et avoirs chaque ligne (BG-25) avec un sous-type de ligne (EXT-FR-FE-163) égal à \"GROUP\" et sans identifiant de ligne Parent (EXT-FR-FE-162) doit comprendre un identifiant de facture antérieure à la ligne (EXT-FR-FE-136) ainsi que sa date (EXT-FR-FE-138).", Location: d.Location(c0)})
	}
	// [BR-FR-MV-14-EXT-FR-FE-138] not(custom:isSpecialContractMV(/rsm:CrossIndustryInvoice)) or exists(ram:SpecifiedLineTradeSettlement/ram:InvoiceReferencedDocument/ram:FormattedIssueDateTime/qdt:DateTimeString)
	if !(!fn_custom_isSpecialContractMV(d, ix, g, g.h0()) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n905 rt.Node) iter.Seq[rt.Node] { return ix.Children(n905, 21) }), func(n906 rt.Node) iter.Seq[rt.Node] { return ix.Children(n906, 31) }), func(n907 rt.Node) iter.Seq[rt.Node] { return ix.Children(n907, 30) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-MV-14-EXT-FR-FE-138", Flag: "fatal", Message: "BR-FR-MV-14-EXT-FR-FE-138 : Date Facture antérieure manquant ligne {ram:AssociatedDocumentLineDocument/ram:LineID} : Lorsque le cadre de facturation (BT-23) est S8, B8 ou M8, et pour les factures rectificatives et avoirs chaque ligne (BG-25) avec un sous-type de ligne (EXT-FR-FE-163) égal à \"GROUP\" et sans identifiant de ligne Parent (EXT-FR-FE-162) doit comprendre un identifiant de facture antérieure à la ligne (EXT-FR-FE-136) ainsi que sa date (EXT-FR-FE-138).", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossIndustryInvoice[rsm:ExchangedDocument/ram:TypeCode = ('261','471','473','502')]/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP' and not(ram:AssociatedDocumentLineDocument/ram:ParentLineID)]
func m140(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 11), func(n908 rt.Node) iter.Seq[rt.Node] { return ix.Children(n908, 12) })), "GROUP", rt.Eq) && !rt.Exists(rt.FlatMap(ix.Children(node, 11), func(n909 rt.Node) iter.Seq[rt.Node] { return ix.Children(n909, 13) }))) && func() bool {
		p910, ok := d.Parent(node)
		return ok && ((ix.Code(p910) == 2) && func() bool {
			p911, ok := d.Parent(p910)
			return ok && ((ix.Code(p911) == 1) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p911, 7), func(n912 rt.Node) iter.Seq[rt.Node] { return ix.Children(n912, 17) })), rt.Of("261", "471", "473", "502"), rt.Eq))
		}())
	}())
}

func r140(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-BD-14-EXT-FR-FE-136] not(custom:isSpecialContractBD(/rsm:CrossIndustryInvoice)) or exists(ram:SpecifiedLineTradeSettlement/ram:InvoiceReferencedDocument/ram:IssuerAssignedID)
	if !(!fn_custom_isSpecialContractBD(d, ix, g, g.h0()) || rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n913 rt.Node) iter.Seq[rt.Node] { return ix.Children(n913, 21) }), func(n914 rt.Node) iter.Seq[rt.Node] { return ix.Children(n914, 18) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-BD-14-EXT-FR-FE-136", Flag: "fatal", Message: "BR-FR-BD-14-EXT-FR-FE-136 : Num Facture antérieure manquant ligne {ram:AssociatedDocumentLineDocument/ram:LineID} : Lorsque le cadre de facturation (BT-23) est S9, B9 ou M9, et pour les factures rectificatives et avoirs chaque ligne (BG-25) avec un sous-type de ligne (EXT-FR-FE-163) égal à \"GROUP\" et sans identifiant de ligne Parent (EXT-FR-FE-162) doit comprendre un identifiant de facture antérieure à la ligne (EXT-FR-FE-136) ainsi que sa date (EXT-FR-FE-138).", Location: d.Location(c0)})
	}
	// [BR-FR-BD-14-EXT-FR-FE-138] not(custom:isSpecialContractBD(/rsm:CrossIndustryInvoice)) or exists(ram:SpecifiedLineTradeSettlement/ram:InvoiceReferencedDocument/ram:FormattedIssueDateTime/qdt:DateTimeString)
	if !(!fn_custom_isSpecialContractBD(d, ix, g, g.h0()) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n915 rt.Node) iter.Seq[rt.Node] { return ix.Children(n915, 21) }), func(n916 rt.Node) iter.Seq[rt.Node] { return ix.Children(n916, 31) }), func(n917 rt.Node) iter.Seq[rt.Node] { return ix.Children(n917, 30) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-BD-14-EXT-FR-FE-138", Flag: "fatal", Message: "BR-FR-BD-14-EXT-FR-FE-138 : Date Facture antérieure manquant ligne {ram:AssociatedDocumentLineDocument/ram:LineID} : Lorsque le cadre de facturation (BT-23) est S9, B9 ou M9, et pour les factures rectificatives et avoirs chaque ligne (BG-25) avec un sous-type de ligne (EXT-FR-FE-163) égal à \"GROUP\" et sans identifiant de ligne Parent (EXT-FR-FE-162) doit comprendre un identifiant de facture antérieure à la ligne (EXT-FR-FE-136) ainsi que sa date (EXT-FR-FE-138).", Location: d.Location(c0)})
	}
}

func dispatch(d *rt.Doc, ix *rt.Index, g *globals, n rt.Node, out *[]rt.ValidationError) {
	code := ix.Code(n)
	_ = code
	// pattern "BR-FR-01_BR-FR-02"
	switch code {
	case 6:
		if m1(d, ix, g, n) {
			r1(d, ix, g, n, out)
		}
	case 18:
		if m2(d, ix, g, n) {
			r2(d, ix, g, n, out)
		} else if m3(d, ix, g, n) {
			r3(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-03"
	switch code {
	case 23:
		if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		} else if m6(d, ix, g, n) {
			r6(d, ix, g, n, out)
		} else if m8(d, ix, g, n) {
			r8(d, ix, g, n, out)
		} else if m9(d, ix, g, n) {
			r9(d, ix, g, n, out)
		} else if m10(d, ix, g, n) {
			r10(d, ix, g, n, out)
		} else if m12(d, ix, g, n) {
			r12(d, ix, g, n, out)
		} else if m13(d, ix, g, n) {
			r13(d, ix, g, n, out)
		} else if m14(d, ix, g, n) {
			r14(d, ix, g, n, out)
		}
	case 25:
		if m5(d, ix, g, n) {
			r5(d, ix, g, n, out)
		}
	case 30:
		if m7(d, ix, g, n) {
			r7(d, ix, g, n, out)
		} else if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-04"
	switch code {
	case 17:
		if m15(d, ix, g, n) {
			r15(d, ix, g, n, out)
		} else if m16(d, ix, g, n) {
			r16(d, ix, g, n, out)
		} else if m17(d, ix, g, n) {
			r17(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-05"
	switch code {
	case 7:
		if m18(d, ix, g, n) {
			r18(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-06"
	switch code {
	case 7:
		if m19(d, ix, g, n) {
			r19(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-08"
	switch code {
	case 19:
		if m20(d, ix, g, n) {
			r20(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-09"
	switch code {
	case 4:
		if m21(d, ix, g, n) {
			r21(d, ix, g, n, out)
		}
	case 42:
		if m22(d, ix, g, n) {
			r22(d, ix, g, n, out)
		}
	case 43:
		if m23(d, ix, g, n) {
			r23(d, ix, g, n, out)
		}
	case 44:
		if m24(d, ix, g, n) {
			r24(d, ix, g, n, out)
		}
	case 45:
		if m25(d, ix, g, n) {
			r25(d, ix, g, n, out)
		}
	case 46:
		if m26(d, ix, g, n) {
			r26(d, ix, g, n, out)
		}
	case 47:
		if m27(d, ix, g, n) {
			r27(d, ix, g, n, out)
		}
	case 48:
		if m28(d, ix, g, n) {
			r28(d, ix, g, n, out)
		}
	case 49:
		if m29(d, ix, g, n) {
			r29(d, ix, g, n, out)
		} else if m30(d, ix, g, n) {
			r30(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-10"
	switch code {
	case 1:
		if m31(d, ix, g, n) {
			r31(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-11"
	switch code {
	case 1:
		if m32(d, ix, g, n) {
			r32(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-12"
	switch code {
	case 1:
		if m33(d, ix, g, n) {
			r33(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-13"
	switch code {
	case 1:
		if m34(d, ix, g, n) {
			r34(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-15"
	switch code {
	case 27:
		if m36(d, ix, g, n) {
			r36(d, ix, g, n, out)
		} else if m37(d, ix, g, n) {
			r37(d, ix, g, n, out)
		}
	case 53:
		if m35(d, ix, g, n) {
			r35(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-16"
	switch code {
	case 27:
		if m39(d, ix, g, n) {
			r39(d, ix, g, n, out)
		} else if m40(d, ix, g, n) {
			r40(d, ix, g, n, out)
		}
	case 53:
		if m38(d, ix, g, n) {
			r38(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-17"
	switch code {
	case 15:
		if m41(d, ix, g, n) {
			r41(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-18"
	switch code {
	case 1:
		if m42(d, ix, g, n) {
			r42(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-20"
	switch code {
	case 39:
		if m43(d, ix, g, n) {
			r43(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-21"
	switch code {
	case 1:
		if m44(d, ix, g, n) {
			r44(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-22"
	switch code {
	case 1:
		if m45(d, ix, g, n) {
			r45(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-23"
	switch code {
	case 52:
		if m46(d, ix, g, n) {
			r46(d, ix, g, n, out)
		} else if m47(d, ix, g, n) {
			r47(d, ix, g, n, out)
		} else if m48(d, ix, g, n) {
			r48(d, ix, g, n, out)
		} else if m49(d, ix, g, n) {
			r49(d, ix, g, n, out)
		} else if m50(d, ix, g, n) {
			r50(d, ix, g, n, out)
		} else if m51(d, ix, g, n) {
			r51(d, ix, g, n, out)
		} else if m52(d, ix, g, n) {
			r52(d, ix, g, n, out)
		} else if m53(d, ix, g, n) {
			r53(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-24"
	switch code {
	case 41:
		if m54(d, ix, g, n) {
			r54(d, ix, g, n, out)
		} else if m55(d, ix, g, n) {
			r55(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-25"
	switch code {
	case 52:
		if m56(d, ix, g, n) {
			r56(d, ix, g, n, out)
		} else if m57(d, ix, g, n) {
			r57(d, ix, g, n, out)
		} else if m58(d, ix, g, n) {
			r58(d, ix, g, n, out)
		} else if m59(d, ix, g, n) {
			r59(d, ix, g, n, out)
		} else if m60(d, ix, g, n) {
			r60(d, ix, g, n, out)
		} else if m61(d, ix, g, n) {
			r61(d, ix, g, n, out)
		} else if m62(d, ix, g, n) {
			r62(d, ix, g, n, out)
		} else if m63(d, ix, g, n) {
			r63(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-26"
	switch code {
	case 41:
		if m64(d, ix, g, n) {
			r64(d, ix, g, n, out)
		} else if m65(d, ix, g, n) {
			r65(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-27"
	switch code {
	case 17:
		if m68(d, ix, g, n) {
			r68(d, ix, g, n, out)
		}
	case 58:
		if m66(d, ix, g, n) {
			r66(d, ix, g, n, out)
		}
	case 60:
		if m67(d, ix, g, n) {
			r67(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-28"
	switch code {
	case 58:
		if m69(d, ix, g, n) {
			r69(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-29"
	switch code {
	case 3:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		}
	case 18:
		if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m72(d, ix, g, n) {
			r72(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-30"
	switch code {
	case 8:
		if m73(d, ix, g, n) {
			r73(d, ix, g, n, out)
		}
	case 18:
		if m74(d, ix, g, n) {
			r74(d, ix, g, n, out)
		} else if m75(d, ix, g, n) {
			r75(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-31"
	switch code {
	case 7:
		if m76(d, ix, g, n) {
			r76(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-32"
	switch code {
	case 6:
		if m77(d, ix, g, n) {
			r77(d, ix, g, n, out)
		}
	case 41:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-03"
	switch code {
	case 1:
		if m79(d, ix, g, n) {
			r79(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-04"
	switch code {
	case 1:
		if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-05"
	switch code {
	case 1:
		if m81(d, ix, g, n) {
			r81(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-07"
	switch code {
	case 1:
		if m82(d, ix, g, n) {
			r82(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-08"
	switch code {
	case 1:
		if m83(d, ix, g, n) {
			r83(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-09"
	switch code {
	case 1:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-10"
	switch code {
	case 4:
		if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		}
	case 42:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		}
	case 43:
		if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 44:
		if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		}
	case 45:
		if m89(d, ix, g, n) {
			r89(d, ix, g, n, out)
		}
	case 46:
		if m90(d, ix, g, n) {
			r90(d, ix, g, n, out)
		}
	case 47:
		if m91(d, ix, g, n) {
			r91(d, ix, g, n, out)
		}
	case 48:
		if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		}
	case 49:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-12"
	switch code {
	case 1:
		if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-14"
	switch code {
	case 1:
		if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CO-15"
	switch code {
	case 1:
		if m97(d, ix, g, n) {
			r97(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-DEC-01"
	switch code {
	case 65:
		if m107(d, ix, g, n) {
			r107(d, ix, g, n, out)
		}
	case 66:
		if m106(d, ix, g, n) {
			r106(d, ix, g, n, out)
		}
	case 67:
		if m109(d, ix, g, n) {
			r109(d, ix, g, n, out)
		}
	case 70:
		if m104(d, ix, g, n) {
			r104(d, ix, g, n, out)
		} else if m105(d, ix, g, n) {
			r105(d, ix, g, n, out)
		}
	case 73:
		if m98(d, ix, g, n) {
			r98(d, ix, g, n, out)
		} else if m113(d, ix, g, n) {
			r113(d, ix, g, n, out)
		}
	case 74:
		if m99(d, ix, g, n) {
			r99(d, ix, g, n, out)
		} else if m110(d, ix, g, n) {
			r110(d, ix, g, n, out)
		} else if m114(d, ix, g, n) {
			r114(d, ix, g, n, out)
		}
	case 75:
		if m100(d, ix, g, n) {
			r100(d, ix, g, n, out)
		} else if m112(d, ix, g, n) {
			r112(d, ix, g, n, out)
		}
	case 76:
		if m101(d, ix, g, n) {
			r101(d, ix, g, n, out)
		}
	case 77:
		if m102(d, ix, g, n) {
			r102(d, ix, g, n, out)
		}
	case 78:
		if m103(d, ix, g, n) {
			r103(d, ix, g, n, out)
		}
	case 79:
		if m108(d, ix, g, n) {
			r108(d, ix, g, n, out)
		}
	case 80:
		if m111(d, ix, g, n) {
			r111(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-DEC-02"
	switch code {
	case 82:
		if m115(d, ix, g, n) {
			r115(d, ix, g, n, out)
		}
	case 83:
		if m116(d, ix, g, n) {
			r116(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-DEC-03"
	switch code {
	case 73:
		if m118(d, ix, g, n) {
			r118(d, ix, g, n, out)
		}
	case 85:
		if m117(d, ix, g, n) {
			r117(d, ix, g, n, out)
		} else if m119(d, ix, g, n) {
			r119(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-DEC-04"
	switch code {
	case 56:
		if m120(d, ix, g, n) {
			r120(d, ix, g, n, out)
		} else if m121(d, ix, g, n) {
			r121(d, ix, g, n, out)
		} else if m122(d, ix, g, n) {
			r122(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-01"
	switch code {
	case 12:
		if m123(d, ix, g, n) {
			r123(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-02"
	switch code {
	case 2:
		if m124(d, ix, g, n) {
			r124(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-BD-02"
	switch code {
	case 2:
		if m125(d, ix, g, n) {
			r125(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-03"
	switch code {
	case 8:
		if m126(d, ix, g, n) {
			r126(d, ix, g, n, out)
		}
	case 15:
		if m127(d, ix, g, n) {
			r127(d, ix, g, n, out)
		} else if m128(d, ix, g, n) {
			r128(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-05"
	switch code {
	case 8:
		if m129(d, ix, g, n) {
			r129(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-06"
	switch code {
	case 8:
		if m130(d, ix, g, n) {
			r130(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-07"
	switch code {
	case 8:
		if m131(d, ix, g, n) {
			r131(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-08"
	switch code {
	case 8:
		if m132(d, ix, g, n) {
			r132(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-09"
	switch code {
	case 8:
		if m133(d, ix, g, n) {
			r133(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-10"
	switch code {
	case 8:
		if m134(d, ix, g, n) {
			r134(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-11"
	switch code {
	case 8:
		if m135(d, ix, g, n) {
			r135(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-12"
	switch code {
	case 2:
		if m136(d, ix, g, n) {
			r136(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-13"
	switch code {
	case 17:
		if m137(d, ix, g, n) {
			r137(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-BD-13"
	switch code {
	case 17:
		if m138(d, ix, g, n) {
			r138(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-MV-14"
	switch code {
	case 8:
		if m139(d, ix, g, n) {
			r139(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-BD-14"
	switch code {
	case 8:
		if m140(d, ix, g, n) {
			r140(d, ix, g, n, out)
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
