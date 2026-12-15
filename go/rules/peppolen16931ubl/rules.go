// Code généré par sch2go — NE PAS MODIFIER.

package peppolen16931ubl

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
	AssertsTotal    = 294
	AssertsCompiled = 294
)

// Unsupported liste ce que le générateur n'a pas pu traduire.
var Unsupported = []rt.Unsupported{}

var re0 = regexp.MustCompile("-")
var re1 = regexp.MustCompile("\\s")
var re2 = regexp.MustCompile("^\\d+$")
var re3 = regexp.MustCompile("^[0-9]{11}$")
var re4 = regexp.MustCompile("^[0-9]{13}$")
var re5 = regexp.MustCompile("^[0-9]{9}$")
var re6 = regexp.MustCompile("^[01][0-9]{9}$")
var re7 = regexp.MustCompile("^BE[01][0-9]{9}$")
var re8 = regexp.MustCompile("^[0-9]{8}$")
var re9 = regexp.MustCompile("^[0-9]{20}$")
var re10 = regexp.MustCompile("^NL[0-9]{9}B[0-9]{2}$")
var re11 = regexp.MustCompile("^[0-9]{12}$")
var re12 = regexp.MustCompile("^LU[0-9]{8}$")
var re13 = regexp.MustCompile("^[0-9]{9}MVA$")
var re14 = regexp.MustCompile("^[0-9]{7,8}$")
var re15 = regexp.MustCompile("^[A-Z0-9]{11,16}$")
var re16 = regexp.MustCompile("\\|")
var re17 = regexp.MustCompile("/")
var re18 = regexp.MustCompile("^(0?[1-9]|[12][0-9]|3[01])[-\\\\/ ]?(0?[1-9]|1[0-2])[-\\\\/ ]?(19|20)[0-9]{2}")
var re19 = regexp.MustCompile("^[1-9]([0-9]*)")
var re20 = regexp.MustCompile("(\\r?\\n)")
var re21 = regexp.MustCompile("(^|\\r?\\n)#(SKONTO)#TAGE=([0-9]+#PROZENT=[0-9]+\\.[0-9]{2})(#BASISBETRAG=-?[0-9]+\\.[0-9]{2})?#$")
var re22 = regexp.MustCompile("#.+#")
var re23 = regexp.MustCompile("^\\s*\\n")
var re24 = regexp.MustCompile("^([a-zA-Z])([a-zA-Z0-9+.-])+:.*")
var re25 = regexp.MustCompile(".*([0-9].*){3,}.*")
var re26 = regexp.MustCompile("^[^@\\s]+@([^@.\\s]+\\.)+[^@.\\s]+$")
var re27 = regexp.MustCompile("([ \\n\\r\\t\\s])")
var re28 = regexp.MustCompile("^[A-Z]{2}[0-9]{2}[a-zA-Z0-9]{0,30}$")

// nameCode : code entier de chaque nom qualifié utilisé par les règles.
func nameCode(ns, local string) uint16 {
	switch local {
	case "AccountingCustomerParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 12
		}
	case "AccountingSupplierParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 2
		}
	case "ActualDeliveryDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 99
		}
	case "AdditionalDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 17
		}
	case "AdditionalItemProperty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 102
		}
	case "Address":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 93
		}
	case "AllowanceCharge":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 28
		}
	case "AllowanceChargeReason":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 70
		}
	case "AllowanceChargeReasonCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 69
		}
	case "AllowanceTotalAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 43
		}
	case "Amount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 33
		}
	case "Attachment":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 77
		}
	case "BaseAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 30
		}
	case "BaseQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 54
		}
	case "BillingReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 83
		}
	case "BuyerReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 20
		}
	case "CardAccount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 96
		}
	case "ChargeIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 34
		}
	case "ChargeTotalAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 44
		}
	case "CityName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 58
		}
	case "ClassifiedTaxCategory":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 72
		}
	case "CommodityClassification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 67
		}
	case "CompanyID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 7
		}
	case "Contact":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 90
		}
	case "Country":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 10
		}
	case "CreditNote":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2" {
			return 14
		}
	case "CreditNoteLine":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 32
		}
	case "CreditNoteTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 81
		}
	case "CreditedQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 52
		}
	case "CustomizationID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 22
		}
	case "Delivery":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 95
		}
	case "DeliveryLocation":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 94
		}
	case "DeliveryParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 105
		}
	case "DescriptionCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 97
		}
	case "DocumentCurrencyCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 13
		}
	case "DocumentDescription":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 76
		}
	case "DocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 55
		}
	case "DocumentTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 18
		}
	case "DueDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 82
		}
	case "ElectronicMail":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 92
		}
	case "EmbeddedDocumentBinaryObject":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 88
		}
	case "EndDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 50
		}
	case "EndpointID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 27
		}
	case "ExternalReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 78
		}
	case "FinancialInstitutionBranch":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 63
		}
	case "ID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 6
		}
	case "IdentificationCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 11
		}
	case "Invoice":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" {
			return 15
		}
	case "InvoiceDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 84
		}
	case "InvoiceLine":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 31
		}
	case "InvoicePeriod":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 49
		}
	case "InvoiceTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 80
		}
	case "InvoicedQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 51
		}
	case "IssueDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 16
		}
	case "Item":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 66
		}
	case "ItemClassificationCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 68
		}
	case "LegalMonetaryTotal":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 61
		}
	case "LineExtensionAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 40
		}
	case "LineID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 85
		}
	case "MultiplierFactorNumeric":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 29
		}
	case "Name":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 75
		}
	case "Note":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 19
		}
	case "OrderLineReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 86
		}
	case "OrderReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 21
		}
	case "OriginCountry":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 104
		}
	case "Party":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 3
		}
	case "PartyIdentification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 56
		}
	case "PartyLegalEntity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 60
		}
	case "PartyName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 74
		}
	case "PartyTaxScheme":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 4
		}
	case "PayableAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 47
		}
	case "PayableRoundingAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 46
		}
	case "PayeeFinancialAccount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 62
		}
	case "PayeeParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 89
		}
	case "PayerFinancialAccount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 64
		}
	case "PaymentID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 65
		}
	case "PaymentMandate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 37
		}
	case "PaymentMeans":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 35
		}
	case "PaymentMeansCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 36
		}
	case "PaymentTerms":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 87
		}
	case "Percent":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 73
		}
	case "PostalAddress":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 9
		}
	case "PostalZone":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 59
		}
	case "PrepaidAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 45
		}
	case "Price":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 53
		}
	case "PriceAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 38
		}
	case "ProfileID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 1
		}
	case "RegistrationName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 101
		}
	case "StartDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 48
		}
	case "StreetName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 57
		}
	case "TaxAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 26
		}
	case "TaxCategory":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 71
		}
	case "TaxCurrencyCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 25
		}
	case "TaxExclusiveAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 41
		}
	case "TaxExemptionReasonCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 100
		}
	case "TaxInclusiveAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 42
		}
	case "TaxPointDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 98
		}
	case "TaxRepresentativeParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 8
		}
	case "TaxScheme":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 5
		}
	case "TaxSubtotal":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 24
		}
	case "TaxTotal":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 23
		}
	case "TaxableAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 39
		}
	case "Telephone":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 91
		}
	case "URI":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 79
		}
	case "Value":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 103
		}
	}
	return 0
}

type globals struct {
	d                                *rt.Doc
	ix                               *rt.Index
	g_profile                        string
	g_supplierCountry                string
	g_customerCountry                string
	g_supplierCountryIsDE            bool
	g_customerCountryIsDE            bool
	g_documentCurrencyCode           []rt.Node
	g_isGreekSender                  bool
	g_isGreekReceiver                bool
	g_isGreekSenderandReceiver       bool
	g_accountingSupplierCountry      string
	p3_supplierPostalCountryIsSK     bool
	p3_customerPostalCountryIsSK     bool
	p5_DKSupplierCountry             string
	p5_DKCustomerCountry             string
	p8_dateRegExp                    string
	p8_tokenizedUblIssueDate         []string
	p10_SupplierCountry              string
	p10_CustomerCountry              string
	p11_supplierCountryIsNL          bool
	p11_customerCountryIsNL          bool
	p11_taxRepresentativeCountryIsNL bool
	p12_XR_SKONTO_REGEX              string
	p12_XR_EMAIL_REGEX               string
	p12_XR_TELEPHONE_REGEX           string
	p12_XR_URL_REGEX                 string
	p14_ISO3166                      []string
	p14_ISO4217                      []string
	p14_MIMECODE                     []string
	p14_UNCL2005                     []string
	p14_UNCL5189                     []string
	p14_UNCL7161                     []string
	p14_UNCL5305                     []string
	p14_eaid                         []string
	h0v                              []rt.Node
	h0ok                             bool
	h1v                              []rt.Node
	h1ok                             bool
	h2v                              []rt.Node
	h2ok                             bool
	h3v                              []rt.Node
	h3ok                             bool
	h4v                              []rt.Node
	h4ok                             bool
	h5v                              []rt.Node
	h5ok                             bool
	h6v                              []rt.Node
	h6ok                             bool
	h7v                              []rt.Node
	h7ok                             bool
	h8v                              []rt.Node
	h8ok                             bool
	h9v                              []rt.Node
	h9ok                             bool
	h10v                             []rt.Node
	h10ok                            bool
	h11v                             []string
	h11ok                            bool
	h12v                             []string
	h12ok                            bool
	h13v                             []rt.Node
	h13ok                            bool
	h14v                             []rt.Node
	h14ok                            bool
	h15v                             []rt.Node
	h15ok                            bool
	h16v                             []rt.Node
	h16ok                            bool
	h17v                             []rt.Node
	h17ok                            bool
	h18v                             []rt.Node
	h18ok                            bool
}

func newGlobals(d *rt.Doc, ix *rt.Index) *globals {
	g := &globals{d: d, ix: ix}
	// $profile :=         if (normalize-space(/*/cbc:ProfileID) = (         'urn:fdc:peppol.eu:2017:poacc:billing:01:1.0',         'urn:peppol:france:billing:regulated',         'urn:peppol:france:billing:non-regulated'        ))        then '01'        else if (normalize-space(/*/cbc:ProfileID) = 'urn:peppol:bis:billing_with_response')        then '02'        else 'Unknown'
	g.g_profile = func() string {
		if rt.AnyStr(rt.Of("urn:fdc:peppol.eu:2017:poacc:billing:01:1.0", "urn:peppol:france:billing:regulated", "urn:peppol:france:billing:non-regulated"), rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x1 rt.Node) bool { return d.IsElem(x1) }), func(n2 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2, 1) }))), rt.Flip(rt.Eq)) {
			return "01"
		}
		return func() string {
			if rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x3 rt.Node) bool { return d.IsElem(x3) }), func(n4 rt.Node) iter.Seq[rt.Node] { return ix.Children(n4, 1) }))), "urn:peppol:bis:billing_with_response", rt.Eq) {
				return "02"
			}
			return "Unknown"
		}()
	}()
	// $supplierCountry :=        if ((/*/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 1, 2))[1]) then         upper-case(normalize-space((/*/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 1, 2))[1]))       else         if ((/*/cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 1, 2))[1]) then           upper-case(normalize-space((/*/cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 1, 2))[1]))         else           if (/*/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode) then             upper-case(normalize-space(/*/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode))           else             'XX'
	g.g_supplierCountry = func() string {
		if rt.EbvStrs(rt.Nth(rt.Map(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x5 rt.Node) bool { return d.IsElem(x5) }), func(n6 rt.Node) iter.Seq[rt.Node] { return ix.Children(n6, 2) }), func(n7 rt.Node) iter.Seq[rt.Node] { return ix.Children(n7, 3) }), func(n8 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n8, 4), func(p9 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p9, 5), func(n10 rt.Node) iter.Seq[rt.Node] { return ix.Children(n10, 6) })), "VAT", rt.Eq)
			})
		}), func(m11 rt.Node) string {
			return rt.Substring(d.FirstString(ix.Children(m11, 7)), rt.DecInt(1), true, rt.DecInt(2))
		}), 0)) {
			return rt.UpperCase(rt.NormalizeSpace(rt.FirstStr(rt.Nth(rt.Map(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x12 rt.Node) bool { return d.IsElem(x12) }), func(n13 rt.Node) iter.Seq[rt.Node] { return ix.Children(n13, 2) }), func(n14 rt.Node) iter.Seq[rt.Node] { return ix.Children(n14, 3) }), func(n15 rt.Node) iter.Seq[rt.Node] {
				return rt.Filter(ix.Children(n15, 4), func(p16 rt.Node) bool {
					return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p16, 5), func(n17 rt.Node) iter.Seq[rt.Node] { return ix.Children(n17, 6) })), "VAT", rt.Eq)
				})
			}), func(m18 rt.Node) string {
				return rt.Substring(d.FirstString(ix.Children(m18, 7)), rt.DecInt(1), true, rt.DecInt(2))
			}), 0))))
		}
		return func() string {
			if rt.EbvStrs(rt.Nth(rt.Map(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x19 rt.Node) bool { return d.IsElem(x19) }), func(n20 rt.Node) iter.Seq[rt.Node] { return ix.Children(n20, 8) }), func(n21 rt.Node) iter.Seq[rt.Node] {
				return rt.Filter(ix.Children(n21, 4), func(p22 rt.Node) bool {
					return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p22, 5), func(n23 rt.Node) iter.Seq[rt.Node] { return ix.Children(n23, 6) })), "VAT", rt.Eq)
				})
			}), func(m24 rt.Node) string {
				return rt.Substring(d.FirstString(ix.Children(m24, 7)), rt.DecInt(1), true, rt.DecInt(2))
			}), 0)) {
				return rt.UpperCase(rt.NormalizeSpace(rt.FirstStr(rt.Nth(rt.Map(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x25 rt.Node) bool { return d.IsElem(x25) }), func(n26 rt.Node) iter.Seq[rt.Node] { return ix.Children(n26, 8) }), func(n27 rt.Node) iter.Seq[rt.Node] {
					return rt.Filter(ix.Children(n27, 4), func(p28 rt.Node) bool {
						return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p28, 5), func(n29 rt.Node) iter.Seq[rt.Node] { return ix.Children(n29, 6) })), "VAT", rt.Eq)
					})
				}), func(m30 rt.Node) string {
					return rt.Substring(d.FirstString(ix.Children(m30, 7)), rt.DecInt(1), true, rt.DecInt(2))
				}), 0))))
			}
			return func() string {
				if rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x31 rt.Node) bool { return d.IsElem(x31) }), func(n32 rt.Node) iter.Seq[rt.Node] { return ix.Children(n32, 2) }), func(n33 rt.Node) iter.Seq[rt.Node] { return ix.Children(n33, 3) }), func(n34 rt.Node) iter.Seq[rt.Node] { return ix.Children(n34, 9) }), func(n35 rt.Node) iter.Seq[rt.Node] { return ix.Children(n35, 10) }), func(n36 rt.Node) iter.Seq[rt.Node] { return ix.Children(n36, 11) })) {
					return rt.UpperCase(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x37 rt.Node) bool { return d.IsElem(x37) }), func(n38 rt.Node) iter.Seq[rt.Node] { return ix.Children(n38, 2) }), func(n39 rt.Node) iter.Seq[rt.Node] { return ix.Children(n39, 3) }), func(n40 rt.Node) iter.Seq[rt.Node] { return ix.Children(n40, 9) }), func(n41 rt.Node) iter.Seq[rt.Node] { return ix.Children(n41, 10) }), func(n42 rt.Node) iter.Seq[rt.Node] { return ix.Children(n42, 11) }))))
				}
				return "XX"
			}()
		}()
	}()
	// $customerCountry :=    if ((/*/cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 1, 2))[1]) then   upper-case(normalize-space((/*/cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 1, 2))[1]))   else   if (/*/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode) then   upper-case(normalize-space(/*/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode))   else   'XX'
	g.g_customerCountry = func() string {
		if rt.EbvStrs(rt.Nth(rt.Map(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x43 rt.Node) bool { return d.IsElem(x43) }), func(n44 rt.Node) iter.Seq[rt.Node] { return ix.Children(n44, 12) }), func(n45 rt.Node) iter.Seq[rt.Node] { return ix.Children(n45, 3) }), func(n46 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n46, 4), func(p47 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p47, 5), func(n48 rt.Node) iter.Seq[rt.Node] { return ix.Children(n48, 6) })), "VAT", rt.Eq)
			})
		}), func(m49 rt.Node) string {
			return rt.Substring(d.FirstString(ix.Children(m49, 7)), rt.DecInt(1), true, rt.DecInt(2))
		}), 0)) {
			return rt.UpperCase(rt.NormalizeSpace(rt.FirstStr(rt.Nth(rt.Map(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x50 rt.Node) bool { return d.IsElem(x50) }), func(n51 rt.Node) iter.Seq[rt.Node] { return ix.Children(n51, 12) }), func(n52 rt.Node) iter.Seq[rt.Node] { return ix.Children(n52, 3) }), func(n53 rt.Node) iter.Seq[rt.Node] {
				return rt.Filter(ix.Children(n53, 4), func(p54 rt.Node) bool {
					return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p54, 5), func(n55 rt.Node) iter.Seq[rt.Node] { return ix.Children(n55, 6) })), "VAT", rt.Eq)
				})
			}), func(m56 rt.Node) string {
				return rt.Substring(d.FirstString(ix.Children(m56, 7)), rt.DecInt(1), true, rt.DecInt(2))
			}), 0))))
		}
		return func() string {
			if rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x57 rt.Node) bool { return d.IsElem(x57) }), func(n58 rt.Node) iter.Seq[rt.Node] { return ix.Children(n58, 12) }), func(n59 rt.Node) iter.Seq[rt.Node] { return ix.Children(n59, 3) }), func(n60 rt.Node) iter.Seq[rt.Node] { return ix.Children(n60, 9) }), func(n61 rt.Node) iter.Seq[rt.Node] { return ix.Children(n61, 10) }), func(n62 rt.Node) iter.Seq[rt.Node] { return ix.Children(n62, 11) })) {
				return rt.UpperCase(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x63 rt.Node) bool { return d.IsElem(x63) }), func(n64 rt.Node) iter.Seq[rt.Node] { return ix.Children(n64, 12) }), func(n65 rt.Node) iter.Seq[rt.Node] { return ix.Children(n65, 3) }), func(n66 rt.Node) iter.Seq[rt.Node] { return ix.Children(n66, 9) }), func(n67 rt.Node) iter.Seq[rt.Node] { return ix.Children(n67, 10) }), func(n68 rt.Node) iter.Seq[rt.Node] { return ix.Children(n68, 11) }))))
			}
			return "XX"
		}()
	}()
	// $supplierCountryIsDE := (upper-case(normalize-space(/*/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode)) = 'DE')
	g.g_supplierCountryIsDE = rt.CmpStr(rt.UpperCase(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x69 rt.Node) bool { return d.IsElem(x69) }), func(n70 rt.Node) iter.Seq[rt.Node] { return ix.Children(n70, 2) }), func(n71 rt.Node) iter.Seq[rt.Node] { return ix.Children(n71, 3) }), func(n72 rt.Node) iter.Seq[rt.Node] { return ix.Children(n72, 9) }), func(n73 rt.Node) iter.Seq[rt.Node] { return ix.Children(n73, 10) }), func(n74 rt.Node) iter.Seq[rt.Node] { return ix.Children(n74, 11) })))), "DE", rt.Eq)
	// $customerCountryIsDE := (upper-case(normalize-space(/*/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode)) = 'DE')
	g.g_customerCountryIsDE = rt.CmpStr(rt.UpperCase(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x75 rt.Node) bool { return d.IsElem(x75) }), func(n76 rt.Node) iter.Seq[rt.Node] { return ix.Children(n76, 12) }), func(n77 rt.Node) iter.Seq[rt.Node] { return ix.Children(n77, 3) }), func(n78 rt.Node) iter.Seq[rt.Node] { return ix.Children(n78, 9) }), func(n79 rt.Node) iter.Seq[rt.Node] { return ix.Children(n79, 10) }), func(n80 rt.Node) iter.Seq[rt.Node] { return ix.Children(n80, 11) })))), "DE", rt.Eq)
	// $documentCurrencyCode := /*/cbc:DocumentCurrencyCode
	g.g_documentCurrencyCode = rt.Collect(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x81 rt.Node) bool { return d.IsElem(x81) }), func(n82 rt.Node) iter.Seq[rt.Node] { return ix.Children(n82, 13) }))
	// $isGreekSender := ($supplierCountry ='GR') or ($supplierCountry ='EL')
	g.g_isGreekSender = (rt.CmpStr(g.g_supplierCountry, "GR", rt.Eq) || rt.CmpStr(g.g_supplierCountry, "EL", rt.Eq))
	// $isGreekReceiver := ($customerCountry ='GR') or ($customerCountry ='EL')
	g.g_isGreekReceiver = (rt.CmpStr(g.g_customerCountry, "GR", rt.Eq) || rt.CmpStr(g.g_customerCountry, "EL", rt.Eq))
	// $isGreekSenderandReceiver := $isGreekSender and $isGreekReceiver
	g.g_isGreekSenderandReceiver = (g.g_isGreekSender && g.g_isGreekReceiver)
	// $accountingSupplierCountry :=      if (/*/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 1, 2)) then     upper-case(normalize-space(/*/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 1, 2)))     else     if (/*/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode) then     upper-case(normalize-space(/*/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode))     else     'XX'
	g.g_accountingSupplierCountry = func() string {
		if rt.EbvStrs(rt.Map(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x83 rt.Node) bool { return d.IsElem(x83) }), func(n84 rt.Node) iter.Seq[rt.Node] { return ix.Children(n84, 2) }), func(n85 rt.Node) iter.Seq[rt.Node] { return ix.Children(n85, 3) }), func(n86 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n86, 4), func(p87 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p87, 5), func(n88 rt.Node) iter.Seq[rt.Node] { return ix.Children(n88, 6) })), "VAT", rt.Eq)
			})
		}), func(m89 rt.Node) string {
			return rt.Substring(d.FirstString(ix.Children(m89, 7)), rt.DecInt(1), true, rt.DecInt(2))
		})) {
			return rt.UpperCase(rt.NormalizeSpace(rt.FirstStr(rt.Map(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x90 rt.Node) bool { return d.IsElem(x90) }), func(n91 rt.Node) iter.Seq[rt.Node] { return ix.Children(n91, 2) }), func(n92 rt.Node) iter.Seq[rt.Node] { return ix.Children(n92, 3) }), func(n93 rt.Node) iter.Seq[rt.Node] {
				return rt.Filter(ix.Children(n93, 4), func(p94 rt.Node) bool {
					return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p94, 5), func(n95 rt.Node) iter.Seq[rt.Node] { return ix.Children(n95, 6) })), "VAT", rt.Eq)
				})
			}), func(m96 rt.Node) string {
				return rt.Substring(d.FirstString(ix.Children(m96, 7)), rt.DecInt(1), true, rt.DecInt(2))
			}))))
		}
		return func() string {
			if rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x97 rt.Node) bool { return d.IsElem(x97) }), func(n98 rt.Node) iter.Seq[rt.Node] { return ix.Children(n98, 2) }), func(n99 rt.Node) iter.Seq[rt.Node] { return ix.Children(n99, 3) }), func(n100 rt.Node) iter.Seq[rt.Node] { return ix.Children(n100, 9) }), func(n101 rt.Node) iter.Seq[rt.Node] { return ix.Children(n101, 10) }), func(n102 rt.Node) iter.Seq[rt.Node] { return ix.Children(n102, 11) })) {
				return rt.UpperCase(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x103 rt.Node) bool { return d.IsElem(x103) }), func(n104 rt.Node) iter.Seq[rt.Node] { return ix.Children(n104, 2) }), func(n105 rt.Node) iter.Seq[rt.Node] { return ix.Children(n105, 3) }), func(n106 rt.Node) iter.Seq[rt.Node] { return ix.Children(n106, 9) }), func(n107 rt.Node) iter.Seq[rt.Node] { return ix.Children(n107, 10) }), func(n108 rt.Node) iter.Seq[rt.Node] { return ix.Children(n108, 11) }))))
			}
			return "XX"
		}()
	}()
	// $supplierPostalCountryIsSK := upper-case(normalize-space(/*/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode)) = 'SK'
	g.p3_supplierPostalCountryIsSK = rt.CmpStr(rt.UpperCase(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x109 rt.Node) bool { return d.IsElem(x109) }), func(n110 rt.Node) iter.Seq[rt.Node] { return ix.Children(n110, 2) }), func(n111 rt.Node) iter.Seq[rt.Node] { return ix.Children(n111, 3) }), func(n112 rt.Node) iter.Seq[rt.Node] { return ix.Children(n112, 9) }), func(n113 rt.Node) iter.Seq[rt.Node] { return ix.Children(n113, 10) }), func(n114 rt.Node) iter.Seq[rt.Node] { return ix.Children(n114, 11) })))), "SK", rt.Eq)
	// $customerPostalCountryIsSK := upper-case(normalize-space(/*/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode)) = 'SK'
	g.p3_customerPostalCountryIsSK = rt.CmpStr(rt.UpperCase(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x115 rt.Node) bool { return d.IsElem(x115) }), func(n116 rt.Node) iter.Seq[rt.Node] { return ix.Children(n116, 12) }), func(n117 rt.Node) iter.Seq[rt.Node] { return ix.Children(n117, 3) }), func(n118 rt.Node) iter.Seq[rt.Node] { return ix.Children(n118, 9) }), func(n119 rt.Node) iter.Seq[rt.Node] { return ix.Children(n119, 10) }), func(n120 rt.Node) iter.Seq[rt.Node] { return ix.Children(n120, 11) })))), "SK", rt.Eq)
	// $DKSupplierCountry := concat(ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode, ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode)
	g.p5_DKSupplierCountry = (d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n121 rt.Node) iter.Seq[rt.Node] { return ix.Children(n121, 2) }), func(n122 rt.Node) iter.Seq[rt.Node] { return ix.Children(n122, 3) }), func(n123 rt.Node) iter.Seq[rt.Node] { return ix.Children(n123, 9) }), func(n124 rt.Node) iter.Seq[rt.Node] { return ix.Children(n124, 10) }), func(n125 rt.Node) iter.Seq[rt.Node] { return ix.Children(n125, 11) })) + d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 15), func(n126 rt.Node) iter.Seq[rt.Node] { return ix.Children(n126, 2) }), func(n127 rt.Node) iter.Seq[rt.Node] { return ix.Children(n127, 3) }), func(n128 rt.Node) iter.Seq[rt.Node] { return ix.Children(n128, 9) }), func(n129 rt.Node) iter.Seq[rt.Node] { return ix.Children(n129, 10) }), func(n130 rt.Node) iter.Seq[rt.Node] { return ix.Children(n130, 11) })))
	// $DKCustomerCountry := concat(ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode, ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode)
	g.p5_DKCustomerCountry = (d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n131 rt.Node) iter.Seq[rt.Node] { return ix.Children(n131, 12) }), func(n132 rt.Node) iter.Seq[rt.Node] { return ix.Children(n132, 3) }), func(n133 rt.Node) iter.Seq[rt.Node] { return ix.Children(n133, 9) }), func(n134 rt.Node) iter.Seq[rt.Node] { return ix.Children(n134, 10) }), func(n135 rt.Node) iter.Seq[rt.Node] { return ix.Children(n135, 11) })) + d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 15), func(n136 rt.Node) iter.Seq[rt.Node] { return ix.Children(n136, 12) }), func(n137 rt.Node) iter.Seq[rt.Node] { return ix.Children(n137, 3) }), func(n138 rt.Node) iter.Seq[rt.Node] { return ix.Children(n138, 9) }), func(n139 rt.Node) iter.Seq[rt.Node] { return ix.Children(n139, 10) }), func(n140 rt.Node) iter.Seq[rt.Node] { return ix.Children(n140, 11) })))
	// $dateRegExp := '^(0?[1-9]|[12][0-9]|3[01])[-\\/ ]?(0?[1-9]|1[0-2])[-\\/ ]?(19|20)[0-9]{2}'
	g.p8_dateRegExp = "^(0?[1-9]|[12][0-9]|3[01])[-\\\\/ ]?(0?[1-9]|1[0-2])[-\\\\/ ]?(19|20)[0-9]{2}"
	// $tokenizedUblIssueDate := tokenize(/*/cbc:IssueDate,'-')
	g.p8_tokenizedUblIssueDate = rt.Collect(rt.Tokenize(d.FirstString(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x141 rt.Node) bool { return d.IsElem(x141) }), func(n142 rt.Node) iter.Seq[rt.Node] { return ix.Children(n142, 16) })), re0))
	// $SupplierCountry := concat(ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode, ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode)
	g.p10_SupplierCountry = (d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n143 rt.Node) iter.Seq[rt.Node] { return ix.Children(n143, 2) }), func(n144 rt.Node) iter.Seq[rt.Node] { return ix.Children(n144, 3) }), func(n145 rt.Node) iter.Seq[rt.Node] { return ix.Children(n145, 9) }), func(n146 rt.Node) iter.Seq[rt.Node] { return ix.Children(n146, 10) }), func(n147 rt.Node) iter.Seq[rt.Node] { return ix.Children(n147, 11) })) + d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 15), func(n148 rt.Node) iter.Seq[rt.Node] { return ix.Children(n148, 2) }), func(n149 rt.Node) iter.Seq[rt.Node] { return ix.Children(n149, 3) }), func(n150 rt.Node) iter.Seq[rt.Node] { return ix.Children(n150, 9) }), func(n151 rt.Node) iter.Seq[rt.Node] { return ix.Children(n151, 10) }), func(n152 rt.Node) iter.Seq[rt.Node] { return ix.Children(n152, 11) })))
	// $CustomerCountry := concat(ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode, ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode)
	g.p10_CustomerCountry = (d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n153 rt.Node) iter.Seq[rt.Node] { return ix.Children(n153, 12) }), func(n154 rt.Node) iter.Seq[rt.Node] { return ix.Children(n154, 3) }), func(n155 rt.Node) iter.Seq[rt.Node] { return ix.Children(n155, 9) }), func(n156 rt.Node) iter.Seq[rt.Node] { return ix.Children(n156, 10) }), func(n157 rt.Node) iter.Seq[rt.Node] { return ix.Children(n157, 11) })) + d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 15), func(n158 rt.Node) iter.Seq[rt.Node] { return ix.Children(n158, 12) }), func(n159 rt.Node) iter.Seq[rt.Node] { return ix.Children(n159, 3) }), func(n160 rt.Node) iter.Seq[rt.Node] { return ix.Children(n160, 9) }), func(n161 rt.Node) iter.Seq[rt.Node] { return ix.Children(n161, 10) }), func(n162 rt.Node) iter.Seq[rt.Node] { return ix.Children(n162, 11) })))
	// $supplierCountryIsNL := (upper-case(normalize-space(/*/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode)) = 'NL')
	g.p11_supplierCountryIsNL = rt.CmpStr(rt.UpperCase(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x163 rt.Node) bool { return d.IsElem(x163) }), func(n164 rt.Node) iter.Seq[rt.Node] { return ix.Children(n164, 2) }), func(n165 rt.Node) iter.Seq[rt.Node] { return ix.Children(n165, 3) }), func(n166 rt.Node) iter.Seq[rt.Node] { return ix.Children(n166, 9) }), func(n167 rt.Node) iter.Seq[rt.Node] { return ix.Children(n167, 10) }), func(n168 rt.Node) iter.Seq[rt.Node] { return ix.Children(n168, 11) })))), "NL", rt.Eq)
	// $customerCountryIsNL := (upper-case(normalize-space(/*/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode)) = 'NL')
	g.p11_customerCountryIsNL = rt.CmpStr(rt.UpperCase(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x169 rt.Node) bool { return d.IsElem(x169) }), func(n170 rt.Node) iter.Seq[rt.Node] { return ix.Children(n170, 12) }), func(n171 rt.Node) iter.Seq[rt.Node] { return ix.Children(n171, 3) }), func(n172 rt.Node) iter.Seq[rt.Node] { return ix.Children(n172, 9) }), func(n173 rt.Node) iter.Seq[rt.Node] { return ix.Children(n173, 10) }), func(n174 rt.Node) iter.Seq[rt.Node] { return ix.Children(n174, 11) })))), "NL", rt.Eq)
	// $taxRepresentativeCountryIsNL := (upper-case(normalize-space(/*/cac:TaxRepresentativeParty/cac:PostalAddress/cac:Country/cbc:IdentificationCode)) = 'NL')
	g.p11_taxRepresentativeCountryIsNL = rt.CmpStr(rt.UpperCase(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x175 rt.Node) bool { return d.IsElem(x175) }), func(n176 rt.Node) iter.Seq[rt.Node] { return ix.Children(n176, 8) }), func(n177 rt.Node) iter.Seq[rt.Node] { return ix.Children(n177, 9) }), func(n178 rt.Node) iter.Seq[rt.Node] { return ix.Children(n178, 10) }), func(n179 rt.Node) iter.Seq[rt.Node] { return ix.Children(n179, 11) })))), "NL", rt.Eq)
	// $XR-SKONTO-REGEX := '(^|\r?\n)#(SKONTO)#TAGE=([0-9]+#PROZENT=[0-9]+\.[0-9]{2})(#BASISBETRAG=-?[0-9]+\.[0-9]{2})?#$'
	g.p12_XR_SKONTO_REGEX = "(^|\\r?\\n)#(SKONTO)#TAGE=([0-9]+#PROZENT=[0-9]+\\.[0-9]{2})(#BASISBETRAG=-?[0-9]+\\.[0-9]{2})?#$"
	// $XR-EMAIL-REGEX := '^[^@\s]+@([^@.\s]+\.)+[^@.\s]+$'
	g.p12_XR_EMAIL_REGEX = "^[^@\\s]+@([^@.\\s]+\\.)+[^@.\\s]+$"
	// $XR-TELEPHONE-REGEX := '.*([0-9].*){3,}.*'
	g.p12_XR_TELEPHONE_REGEX = ".*([0-9].*){3,}.*"
	// $XR-URL-REGEX := '^([a-zA-Z])([a-zA-Z0-9+.-])+:.*'
	g.p12_XR_URL_REGEX = "^([a-zA-Z])([a-zA-Z0-9+.-])+:.*"
	// $ISO3166 := tokenize('AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS YE YT ZA ZM ZW 1A XI', '\s')
	g.p14_ISO3166 = rt.Collect(rt.Tokenize("AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS YE YT ZA ZM ZW 1A XI", re1))
	// $ISO4217 := tokenize('AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STN SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VED VES VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XDR XOF XPD XPF XPT XSU XTS XUA YER ZAR ZMW ZWG XXX CNH XCG', '\s')
	g.p14_ISO4217 = rt.Collect(rt.Tokenize("AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STN SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VED VES VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XDR XOF XPD XPF XPT XSU XTS XUA YER ZAR ZMW ZWG XXX CNH XCG", re1))
	// $MIMECODE := tokenize('application/pdf image/png image/jpeg text/csv application/vnd.openxmlformats-officedocument.spreadsheetml.sheet application/vnd.oasis.opendocument.spreadsheet', '\s')
	g.p14_MIMECODE = rt.Collect(rt.Tokenize("application/pdf image/png image/jpeg text/csv application/vnd.openxmlformats-officedocument.spreadsheetml.sheet application/vnd.oasis.opendocument.spreadsheet", re1))
	// $UNCL2005 := tokenize('3 35 432', '\s')
	g.p14_UNCL2005 = rt.Collect(rt.Tokenize("3 35 432", re1))
	// $UNCL5189 := tokenize('41 42 60 62 63 64 65 66 67 68 70 71 88 95 100 102 103 104 105', '\s')
	g.p14_UNCL5189 = rt.Collect(rt.Tokenize("41 42 60 62 63 64 65 66 67 68 70 71 88 95 100 102 103 104 105", re1))
	// $UNCL7161 := tokenize('AA AAA AAC AAD AAE AAF AAH AAI AAS AAT AAV AAY AAZ ABA ABB ABC ABD ABF ABK ABL ABN ABR ABS ABT ABU ACF ACG ACH ACI ACJ ACK ACL ACM ACS ADC ADE ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADT ADW ADY ADZ AEA AEB AEC AED AEF AEH AEI AEJ AEK AEL AEM AEN AEO AEP AES AET AEU AEV AEW AEX AEY AEZ AJ AU CA CAB CAD CAE CAF CAI CAJ CAK CAL CAM CAN CAO CAP CAQ CAR CAS CAT CAU CAV CAW CAX CAY CAZ CD CG CS CT DAB DAC DAD DAF DAG DAH DAI DAJ DAK DAL DAM DAN DAO DAP DAQ DL EG EP ER FAA FAB FAC FC FH FI GAA HAA HD HH IAA IAB ID IF IR IS KO L1 LA LAA LAB LF MAE MI ML NAA OA PA PAA PC PL PRV RAB RAC RAD RAF RE RF RH RV SA SAA SAD SAE SAI SG SH SM SU TAB TAC TT TV V1 V2 WH XAA YY ZZZ', '\s')
	g.p14_UNCL7161 = rt.Collect(rt.Tokenize("AA AAA AAC AAD AAE AAF AAH AAI AAS AAT AAV AAY AAZ ABA ABB ABC ABD ABF ABK ABL ABN ABR ABS ABT ABU ACF ACG ACH ACI ACJ ACK ACL ACM ACS ADC ADE ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADT ADW ADY ADZ AEA AEB AEC AED AEF AEH AEI AEJ AEK AEL AEM AEN AEO AEP AES AET AEU AEV AEW AEX AEY AEZ AJ AU CA CAB CAD CAE CAF CAI CAJ CAK CAL CAM CAN CAO CAP CAQ CAR CAS CAT CAU CAV CAW CAX CAY CAZ CD CG CS CT DAB DAC DAD DAF DAG DAH DAI DAJ DAK DAL DAM DAN DAO DAP DAQ DL EG EP ER FAA FAB FAC FC FH FI GAA HAA HD HH IAA IAB ID IF IR IS KO L1 LA LAA LAB LF MAE MI ML NAA OA PA PAA PC PL PRV RAB RAC RAD RAF RE RF RH RV SA SAA SAD SAE SAI SG SH SM SU TAB TAC TT TV V1 V2 WH XAA YY ZZZ", re1))
	// $UNCL5305 := tokenize('AE E S Z G O K L M B', '\s')
	g.p14_UNCL5305 = rt.Collect(rt.Tokenize("AE E S Z G O K L M B", re1))
	// $eaid := tokenize('0002 0007 0009 0060 0088 0096 0097 0106 0130 0135 0142 0151 0158 0183 0184 0188 0190 0191 0192 0195 0196 0198 0199 0200 0201 0204 0208 0209 0210 0211 0216 0218 0221 0225 0230 0235 0240 0242 0244 0245 0246 0248 9910 9913 9914 9915 9918 9919 9920 9922 9923 9924 9925 9926 9927 9928 9929 9930 9931 9932 9933 9934 9935 9936 9937 9938 9939 9940 9941 9942 9943 9944 9945 9946 9947 9948 9949 9950 9951 9952 9953 9957 9959', '\s')
	g.p14_eaid = rt.Collect(rt.Tokenize("0002 0007 0009 0060 0088 0096 0097 0106 0130 0135 0142 0151 0158 0183 0184 0188 0190 0191 0192 0195 0196 0198 0199 0200 0201 0204 0208 0209 0210 0211 0216 0218 0221 0225 0230 0235 0240 0242 0244 0245 0246 0248 9910 9913 9914 9915 9918 9919 9920 9922 9923 9924 9925 9926 9927 9928 9929 9930 9931 9932 9933 9934 9935 9936 9937 9938 9939 9940 9941 9942 9943 9944 9945 9946 9947 9948 9949 9950 9951 9952 9953 9957 9959", re1))
	return g
}

func (g *globals) h0() iter.Seq[rt.Node] {
	if !g.h0ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h0v = rt.Collect(ix.Children(rt.Node(0), 15))
		g.h0ok = true
	}
	return rt.SliceSeq(g.h0v)
}

func (g *globals) h1() iter.Seq[rt.Node] {
	if !g.h1ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h1v = rt.Collect(ix.Children(rt.Node(0), 14))
		g.h1ok = true
	}
	return rt.SliceSeq(g.h1v)
}

func (g *globals) h2() iter.Seq[rt.Node] {
	if !g.h2ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h2v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 2), func(n478 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n478, 3), func(p479 rt.Node) bool {
				return (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p479, 9), func(n480 rt.Node) iter.Seq[rt.Node] { return ix.Children(n480, 10) }), func(n481 rt.Node) iter.Seq[rt.Node] { return ix.Children(n481, 11) })), "SE", rt.Eq) && rt.AnyStr(rt.Map(rt.Filter(ix.Children(p479, 4), func(p482 rt.Node) bool {
					return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p482, 5), func(n483 rt.Node) iter.Seq[rt.Node] { return ix.Children(n483, 6) })), "VAT", rt.Eq)
				}), func(m484 rt.Node) string {
					return rt.Substring(d.FirstString(ix.Children(m484, 7)), rt.DecInt(1), true, rt.DecInt(2))
				}), "SE", rt.Eq))
			})
		}))
		g.h2ok = true
	}
	return rt.SliceSeq(g.h2v)
}

func (g *globals) h3() iter.Seq[rt.Node] {
	if !g.h3ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h3v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 12), func(n485 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n485, 3), func(p486 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p486, 9), func(n487 rt.Node) iter.Seq[rt.Node] { return ix.Children(n487, 10) }), func(n488 rt.Node) iter.Seq[rt.Node] { return ix.Children(n488, 11) })), "SE", rt.Eq)
			})
		}))
		g.h3ok = true
	}
	return rt.SliceSeq(g.h3v)
}

func (g *globals) h4() iter.Seq[rt.Node] {
	if !g.h4ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h4v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 2), func(n489 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n489, 3), func(p490 rt.Node) bool {
				return (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p490, 9), func(n491 rt.Node) iter.Seq[rt.Node] { return ix.Children(n491, 10) }), func(n492 rt.Node) iter.Seq[rt.Node] { return ix.Children(n492, 11) })), "SE", rt.Eq) && rt.AnyStr(rt.Map(rt.Filter(ix.Children(p490, 4), func(p493 rt.Node) bool {
					return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p493, 5), func(n494 rt.Node) iter.Seq[rt.Node] { return ix.Children(n494, 6) })), "VAT", rt.Eq)
				}), func(m495 rt.Node) string {
					return rt.Substring(d.FirstString(ix.Children(m495, 7)), rt.DecInt(1), true, rt.DecInt(2))
				}), "SE", rt.Eq))
			})
		}))
		g.h4ok = true
	}
	return rt.SliceSeq(g.h4v)
}

func (g *globals) h5() iter.Seq[rt.Node] {
	if !g.h5ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h5v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 12), func(n496 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n496, 3), func(p497 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p497, 9), func(n498 rt.Node) iter.Seq[rt.Node] { return ix.Children(n498, 10) }), func(n499 rt.Node) iter.Seq[rt.Node] { return ix.Children(n499, 11) })), "SE", rt.Eq)
			})
		}))
		g.h5ok = true
	}
	return rt.SliceSeq(g.h5v)
}

func (g *globals) h6() iter.Seq[rt.Node] {
	if !g.h6ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h6v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 2), func(n502 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n502, 3), func(p503 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p503, 9), func(n504 rt.Node) iter.Seq[rt.Node] { return ix.Children(n504, 10) }), func(n505 rt.Node) iter.Seq[rt.Node] { return ix.Children(n505, 11) })), "SE", rt.Eq)
			})
		}))
		g.h6ok = true
	}
	return rt.SliceSeq(g.h6v)
}

func (g *globals) h7() iter.Seq[rt.Node] {
	if !g.h7ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h7v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 2), func(n510 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n510, 3), func(p511 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p511, 9), func(n512 rt.Node) iter.Seq[rt.Node] { return ix.Children(n512, 10) }), func(n513 rt.Node) iter.Seq[rt.Node] { return ix.Children(n513, 11) })), "SE", rt.Eq)
			})
		}))
		g.h7ok = true
	}
	return rt.SliceSeq(g.h7v)
}

func (g *globals) h8() iter.Seq[rt.Node] {
	if !g.h8ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h8v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 2), func(n516 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n516, 3), func(p517 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p517, 9), func(n518 rt.Node) iter.Seq[rt.Node] { return ix.Children(n518, 10) }), func(n519 rt.Node) iter.Seq[rt.Node] { return ix.Children(n519, 11) })), "SE", rt.Eq)
			})
		}))
		g.h8ok = true
	}
	return rt.SliceSeq(g.h8v)
}

func (g *globals) h9() iter.Seq[rt.Node] {
	if !g.h9ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h9v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 2), func(n520 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n520, 3), func(p521 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p521, 9), func(n522 rt.Node) iter.Seq[rt.Node] { return ix.Children(n522, 10) }), func(n523 rt.Node) iter.Seq[rt.Node] { return ix.Children(n523, 11) })), "SE", rt.Eq)
			})
		}))
		g.h9ok = true
	}
	return rt.SliceSeq(g.h9v)
}

func (g *globals) h10() iter.Seq[rt.Node] {
	if !g.h10ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h10v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 12), func(n524 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n524, 3), func(p525 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p525, 9), func(n526 rt.Node) iter.Seq[rt.Node] { return ix.Children(n526, 10) }), func(n527 rt.Node) iter.Seq[rt.Node] { return ix.Children(n527, 11) })), "SE", rt.Eq)
			})
		}))
		g.h10ok = true
	}
	return rt.SliceSeq(g.h10v)
}

func (g *globals) h11() iter.Seq[string] {
	if !g.h11ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h11v = rt.Collect(rt.Map(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x532 rt.Node) bool { return d.IsElem(x532) }), func(n533 rt.Node) iter.Seq[rt.Node] { return ix.Children(n533, 2) }), func(n534 rt.Node) iter.Seq[rt.Node] { return ix.Children(n534, 3) }), func(n535 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n535, 4), func(p536 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p536, 5), func(n537 rt.Node) iter.Seq[rt.Node] { return ix.Children(n537, 6) })), "VAT", rt.Eq)
			})
		}), func(m538 rt.Node) string {
			return rt.Substring(d.FirstString(ix.Children(m538, 7)), rt.DecInt(3), true, rt.DecInt(9))
		}))
		g.h11ok = true
	}
	return rt.SliceSeq(g.h11v)
}

func (g *globals) h12() iter.Seq[string] {
	if !g.h12ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h12v = rt.Collect(rt.Map(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x539 rt.Node) bool { return d.IsElem(x539) }), func(n540 rt.Node) iter.Seq[rt.Node] { return ix.Children(n540, 8) }), func(n541 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n541, 4), func(p542 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p542, 5), func(n543 rt.Node) iter.Seq[rt.Node] { return ix.Children(n543, 6) })), "VAT", rt.Eq)
			})
		}), func(m544 rt.Node) string {
			return rt.Substring(d.FirstString(ix.Children(m544, 7)), rt.DecInt(3), true, rt.DecInt(9))
		}))
		g.h12ok = true
	}
	return rt.SliceSeq(g.h12v)
}

func (g *globals) h13() iter.Seq[rt.Node] {
	if !g.h13ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h13v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x560 rt.Node) bool { return d.IsElem(x560) }), func(n561 rt.Node) iter.Seq[rt.Node] { return ix.Children(n561, 2) }), func(n562 rt.Node) iter.Seq[rt.Node] { return ix.Children(n562, 3) }), func(n563 rt.Node) iter.Seq[rt.Node] { return ix.Children(n563, 9) }), func(n564 rt.Node) iter.Seq[rt.Node] { return ix.Children(n564, 10) }), func(n565 rt.Node) iter.Seq[rt.Node] { return ix.Children(n565, 11) }))
		g.h13ok = true
	}
	return rt.SliceSeq(g.h13v)
}

func (g *globals) h14() iter.Seq[rt.Node] {
	if !g.h14ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h14v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x567 rt.Node) bool { return d.IsElem(x567) }), func(n568 rt.Node) iter.Seq[rt.Node] { return ix.Children(n568, 2) }), func(n569 rt.Node) iter.Seq[rt.Node] { return ix.Children(n569, 3) }), func(n570 rt.Node) iter.Seq[rt.Node] { return ix.Children(n570, 9) }), func(n571 rt.Node) iter.Seq[rt.Node] { return ix.Children(n571, 10) }), func(n572 rt.Node) iter.Seq[rt.Node] { return ix.Children(n572, 11) }))
		g.h14ok = true
	}
	return rt.SliceSeq(g.h14v)
}

func (g *globals) h15() iter.Seq[rt.Node] {
	if !g.h15ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h15v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x579 rt.Node) bool { return d.IsElem(x579) }), func(n580 rt.Node) iter.Seq[rt.Node] { return ix.Children(n580, 2) }), func(n581 rt.Node) iter.Seq[rt.Node] { return ix.Children(n581, 3) }), func(n582 rt.Node) iter.Seq[rt.Node] { return ix.Children(n582, 9) }), func(n583 rt.Node) iter.Seq[rt.Node] { return ix.Children(n583, 10) }), func(n584 rt.Node) iter.Seq[rt.Node] { return ix.Children(n584, 11) }))
		g.h15ok = true
	}
	return rt.SliceSeq(g.h15v)
}

func (g *globals) h16() iter.Seq[rt.Node] {
	if !g.h16ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h16v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x653 rt.Node) bool { return d.IsElem(x653) }), func(n654 rt.Node) iter.Seq[rt.Node] { return ix.Children(n654, 83) }), func(n655 rt.Node) iter.Seq[rt.Node] { return ix.Children(n655, 84) }), func(n656 rt.Node) iter.Seq[rt.Node] { return ix.Children(n656, 6) }))
		g.h16ok = true
	}
	return rt.SliceSeq(g.h16v)
}

func (g *globals) h17() iter.Seq[rt.Node] {
	if !g.h17ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h17v = rt.Collect(ix.Descendants(rt.Node(0), 35))
		g.h17ok = true
	}
	return rt.SliceSeq(g.h17v)
}

func (g *globals) h18() iter.Seq[rt.Node] {
	if !g.h18ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h18v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.Filter(d.Children(rt.Node(0)), func(x669 rt.Node) bool { return d.IsElem(x669) }), func(n670 rt.Node) iter.Seq[rt.Node] { return ix.Children(n670, 21) }), func(n671 rt.Node) iter.Seq[rt.Node] { return ix.Children(n671, 6) }))
		g.h18ok = true
	}
	return rt.SliceSeq(g.h18v)
}

// xsl:function u:gln
func fn_u_gln(d *rt.Doc, ix *rt.Index, g *globals, p_val string) bool {
	_, _, _ = d, ix, g
	v_length_180 := rt.Sub(rt.StringLength(p_val), rt.DecInt(1))
	_ = v_length_180
	v_digits_181 := rt.Reverse(rt.Map(rt.Codepoints(rt.Substring(p_val, rt.DecInt(0), true, rt.Add(v_length_180, rt.DecInt(1)))), func(v182 rt.Dec) rt.Dec { return rt.Sub(v182, rt.DecInt(48)) }))
	_ = v_digits_181
	v_weightedSum_183 := rt.SumDecs(rt.Map(rt.Range(rt.DecInt(0), rt.Sub(v_length_180, rt.DecInt(1))), func(v184 rt.Dec) rt.Dec {
		return rt.Mul(rt.FirstNum(rt.At(v_digits_181, rt.Add(v184, rt.DecInt(1)))), rt.Add(rt.DecInt(1), rt.Mul(rt.Mod(rt.Add(v184, rt.DecInt(1)), rt.DecInt(2)), rt.DecInt(2))))
	}))
	_ = v_weightedSum_183
	return rt.CmpNum(rt.Mod(rt.Sub(rt.DecInt(10), rt.Mod(v_weightedSum_183, rt.DecInt(10))), rt.DecInt(10)), rt.ParseDec(rt.Substring(p_val, rt.Add(v_length_180, rt.DecInt(1)), true, rt.DecInt(1))), rt.Eq)
}

// xsl:function u:slack
func fn_u_slack(d *rt.Doc, ix *rt.Index, g *globals, p_exp rt.Dec, p_val rt.Dec, p_slack rt.Dec) bool {
	_, _, _ = d, ix, g
	return (rt.CmpNum(rt.Add(p_exp, p_slack), p_val, rt.Ge) && rt.CmpNum(rt.Sub(p_exp, p_slack), p_val, rt.Le))
}

// xsl:function u:mod11
func fn_u_mod11(d *rt.Doc, ix *rt.Index, g *globals, p_val string) bool {
	_, _, _ = d, ix, g
	v_length_185 := rt.Sub(rt.StringLength(p_val), rt.DecInt(1))
	_ = v_length_185
	v_digits_186 := rt.Reverse(rt.Map(rt.Codepoints(rt.Substring(p_val, rt.DecInt(0), true, rt.Add(v_length_185, rt.DecInt(1)))), func(v187 rt.Dec) rt.Dec { return rt.Sub(v187, rt.DecInt(48)) }))
	_ = v_digits_186
	v_weightedSum_188 := rt.SumDecs(rt.Map(rt.Range(rt.DecInt(0), rt.Sub(v_length_185, rt.DecInt(1))), func(v189 rt.Dec) rt.Dec {
		return rt.Mul(rt.FirstNum(rt.At(v_digits_186, rt.Add(v189, rt.DecInt(1)))), rt.Add(rt.Mod(v189, rt.DecInt(6)), rt.DecInt(2)))
	}))
	_ = v_weightedSum_188
	return (rt.CmpNum(rt.ParseDec(p_val), rt.DecInt(0), rt.Gt) && rt.CmpNum(rt.Mod(rt.Sub(rt.DecInt(11), rt.Mod(v_weightedSum_188, rt.DecInt(11))), rt.DecInt(11)), rt.ParseDec(rt.Substring(p_val, rt.Add(v_length_185, rt.DecInt(1)), true, rt.DecInt(1))), rt.Eq))
}

// xsl:function u:mod97-0208
func fn_u_mod97_0208(d *rt.Doc, ix *rt.Index, g *globals, p_val string) bool {
	_, _, _ = d, ix, g
	v_checkdigits_190 := rt.Substring(p_val, rt.DecInt(9), true, rt.DecInt(2))
	_ = v_checkdigits_190
	v_calculated_digits_191 := rt.NumToStr(rt.Sub(rt.DecInt(97), rt.Mod(rt.ParseInt(rt.Substring(p_val, rt.DecInt(1), true, rt.DecInt(8))), rt.DecInt(97))))
	_ = v_calculated_digits_191
	return rt.CmpNum(rt.ParseDec(v_checkdigits_190), rt.ParseDec(v_calculated_digits_191), rt.Eq)
}

// xsl:function u:checkCodiceIPA
func fn_u_checkCodiceIPA(d *rt.Doc, ix *rt.Index, g *globals, p_arg string) bool {
	_, _, _ = d, ix, g
	v_allowed_characters_192 := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	_ = v_allowed_characters_192
	return func() bool {
		if rt.CmpNum(rt.StringLength(rt.Translate(p_arg, v_allowed_characters_192, "")), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.StringLength(p_arg), rt.DecInt(6), rt.Eq) {
			return true
		}
		return false
	}()
}

// xsl:function u:checkCF
func fn_u_checkCF(d *rt.Doc, ix *rt.Index, g *globals, p_arg string) bool {
	_, _, _ = d, ix, g
	return func() bool {
		if rt.CmpNum(rt.StringLength(p_arg), rt.DecInt(16), rt.Eq) || rt.CmpNum(rt.StringLength(p_arg), rt.DecInt(11), rt.Eq) {
			return func() bool {
				if rt.CmpNum(rt.StringLength(p_arg), rt.DecInt(16), rt.Eq) {
					return func() bool {
						if fn_u_checkCF16(d, ix, g, p_arg) {
							return true
						}
						return false
					}()
				}
				return func() bool {
					if rt.CastableInt(p_arg) {
						return true
					}
					return false
				}()
			}()
		}
		return false
	}()
}

// xsl:function u:checkCF16
func fn_u_checkCF16(d *rt.Doc, ix *rt.Index, g *globals, p_arg string) bool {
	_, _, _ = d, ix, g
	v_allowed_characters_193 := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	_ = v_allowed_characters_193
	return func() bool {
		if (((((rt.CmpNum(rt.StringLength(rt.Translate(rt.Substring(p_arg, rt.DecInt(1), true, rt.DecInt(6)), v_allowed_characters_193, "")), rt.DecInt(0), rt.Eq) && rt.CastableInt(rt.Substring(p_arg, rt.DecInt(7), true, rt.DecInt(2)))) && rt.CmpNum(rt.StringLength(rt.Translate(rt.Substring(p_arg, rt.DecInt(9), true, rt.DecInt(1)), v_allowed_characters_193, "")), rt.DecInt(0), rt.Eq)) && rt.CastableInt(rt.Substring(p_arg, rt.DecInt(10), true, rt.DecInt(2)))) && true) && rt.CastableInt(rt.Substring(p_arg, rt.DecInt(15), true, rt.DecInt(1)))) && rt.CmpNum(rt.StringLength(rt.Translate(rt.Substring(p_arg, rt.DecInt(16), true, rt.DecInt(1)), v_allowed_characters_193, "")), rt.DecInt(0), rt.Eq) {
			return true
		}
		return false
	}()
}

// xsl:function u:checkPIVAseIT
func fn_u_checkPIVAseIT(d *rt.Doc, ix *rt.Index, g *globals, p_arg string) bool {
	_, _, _ = d, ix, g
	v_paese_194 := rt.Substring(p_arg, rt.DecInt(1), true, rt.DecInt(2))
	_ = v_paese_194
	v_codice_195 := rt.Substring(p_arg, rt.DecInt(3), false, rt.Dec{})
	_ = v_codice_195
	return func() bool {
		if rt.CmpStr(v_paese_194, "IT", rt.Eq) || rt.CmpStr(v_paese_194, "it", rt.Eq) {
			return func() bool {
				if rt.CmpNum(rt.StringLength(v_codice_195), rt.DecInt(11), rt.Eq) && func() bool {
					if rt.CmpNum(fn_u_checkPIVA(d, ix, g, v_codice_195), rt.DecInt(0), rt.Ne) {
						return false
					}
					return true
				}() {
					return true
				}
				return false
			}()
		}
		return true
	}()
}

// xsl:function u:checkPIVA
func fn_u_checkPIVA(d *rt.Doc, ix *rt.Index, g *globals, p_arg string) rt.Dec {
	_, _, _ = d, ix, g
	return func() rt.Dec {
		if !rt.CastableInt(p_arg) {
			return rt.DecInt(1)
		}
		return rt.Mod(fn_u_addPIVA(d, ix, g, p_arg, rt.Trunc(rt.DecInt(0))), rt.DecInt(10))
	}()
}

// xsl:function u:addPIVA
func fn_u_addPIVA(d *rt.Doc, ix *rt.Index, g *globals, p_arg string, p_pari rt.Dec) rt.Dec {
	_, _, _ = d, ix, g
	v_tappo_196 := func() rt.Dec {
		if !rt.CastableInt(p_arg) {
			return rt.DecInt(0)
		}
		return rt.DecInt(1)
	}()
	_ = v_tappo_196
	v_mapper_197 := func() rt.Dec {
		if rt.CmpNum(v_tappo_196, rt.DecInt(0), rt.Eq) {
			return rt.DecInt(0)
		}
		return func() rt.Dec {
			if rt.CmpNum(p_pari, rt.DecInt(1), rt.Eq) {
				return rt.ParseInt(rt.Substring("0246813579", rt.Add(rt.ParseInt(rt.Substring(p_arg, rt.DecInt(1), true, rt.DecInt(1))), rt.DecInt(1)), true, rt.DecInt(1)))
			}
			return rt.ParseInt(rt.Substring(p_arg, rt.DecInt(1), true, rt.DecInt(1)))
		}()
	}()
	_ = v_mapper_197
	return func() rt.Dec {
		if rt.CmpNum(v_tappo_196, rt.DecInt(0), rt.Eq) {
			return v_mapper_197
		}
		return rt.Add(rt.Trunc(v_mapper_197), fn_u_addPIVA(d, ix, g, rt.Substring(p_arg, rt.DecInt(2), false, rt.Dec{}), func() rt.Dec {
			if rt.CmpNum(p_pari, rt.DecInt(0), rt.Eq) {
				return rt.DecInt(1)
			}
			return rt.DecInt(0)
		}()))
	}()
}

// xsl:function u:abn
func fn_u_abn(d *rt.Doc, ix *rt.Index, g *globals, p_val string) bool {
	_, _, _ = d, ix, g
	return rt.CmpNum(rt.Mod(rt.Add(rt.Add(rt.Add(rt.Add(rt.Add(rt.Add(rt.Add(rt.Add(rt.Add(rt.Add(rt.Mul(rt.Sub(rt.FirstNum(rt.Codepoints(rt.Substring(p_val, rt.DecInt(1), true, rt.DecInt(1)))), rt.DecInt(49)), rt.DecInt(10)), rt.Mul(rt.Sub(rt.FirstNum(rt.Codepoints(rt.Substring(p_val, rt.DecInt(2), true, rt.DecInt(1)))), rt.DecInt(48)), rt.DecInt(1))), rt.Mul(rt.Sub(rt.FirstNum(rt.Codepoints(rt.Substring(p_val, rt.DecInt(3), true, rt.DecInt(1)))), rt.DecInt(48)), rt.DecInt(3))), rt.Mul(rt.Sub(rt.FirstNum(rt.Codepoints(rt.Substring(p_val, rt.DecInt(4), true, rt.DecInt(1)))), rt.DecInt(48)), rt.DecInt(5))), rt.Mul(rt.Sub(rt.FirstNum(rt.Codepoints(rt.Substring(p_val, rt.DecInt(5), true, rt.DecInt(1)))), rt.DecInt(48)), rt.DecInt(7))), rt.Mul(rt.Sub(rt.FirstNum(rt.Codepoints(rt.Substring(p_val, rt.DecInt(6), true, rt.DecInt(1)))), rt.DecInt(48)), rt.DecInt(9))), rt.Mul(rt.Sub(rt.FirstNum(rt.Codepoints(rt.Substring(p_val, rt.DecInt(7), true, rt.DecInt(1)))), rt.DecInt(48)), rt.DecInt(11))), rt.Mul(rt.Sub(rt.FirstNum(rt.Codepoints(rt.Substring(p_val, rt.DecInt(8), true, rt.DecInt(1)))), rt.DecInt(48)), rt.DecInt(13))), rt.Mul(rt.Sub(rt.FirstNum(rt.Codepoints(rt.Substring(p_val, rt.DecInt(9), true, rt.DecInt(1)))), rt.DecInt(48)), rt.DecInt(15))), rt.Mul(rt.Sub(rt.FirstNum(rt.Codepoints(rt.Substring(p_val, rt.DecInt(10), true, rt.DecInt(1)))), rt.DecInt(48)), rt.DecInt(17))), rt.Mul(rt.Sub(rt.FirstNum(rt.Codepoints(rt.Substring(p_val, rt.DecInt(11), true, rt.DecInt(1)))), rt.DecInt(48)), rt.DecInt(19))), rt.DecInt(89)), rt.DecInt(0), rt.Eq)
}

// xsl:function u:TinVerification
func fn_u_TinVerification(d *rt.Doc, ix *rt.Index, g *globals, p_val string) bool {
	_, _, _ = d, ix, g
	v_digits_198 := rt.Map(rt.Codepoints(p_val), func(v199 rt.Dec) string { return rt.CodepointsToString(rt.NumSeq(v199)) })
	_ = v_digits_198
	v_checksum_200 := rt.Add(rt.Add(rt.Add(rt.Add(rt.Add(rt.Add(rt.Add(rt.Mul(rt.ParseDec(rt.FirstStr(rt.Nth(v_digits_198, 7))), rt.DecInt(2)), rt.Mul(rt.ParseDec(rt.FirstStr(rt.Nth(v_digits_198, 6))), rt.DecInt(4))), rt.Mul(rt.ParseDec(rt.FirstStr(rt.Nth(v_digits_198, 5))), rt.DecInt(8))), rt.Mul(rt.ParseDec(rt.FirstStr(rt.Nth(v_digits_198, 4))), rt.DecInt(16))), rt.Mul(rt.ParseDec(rt.FirstStr(rt.Nth(v_digits_198, 3))), rt.DecInt(32))), rt.Mul(rt.ParseDec(rt.FirstStr(rt.Nth(v_digits_198, 2))), rt.DecInt(64))), rt.Mul(rt.ParseDec(rt.FirstStr(rt.Nth(v_digits_198, 1))), rt.DecInt(128))), rt.Mul(rt.ParseDec(rt.FirstStr(rt.Nth(v_digits_198, 0))), rt.DecInt(256)))
	_ = v_checksum_200
	return rt.CmpNum(rt.Mod(rt.Mod(v_checksum_200, rt.DecInt(11)), rt.DecInt(10)), rt.ParseDec(rt.FirstStr(rt.Nth(v_digits_198, 8))), rt.Eq)
}

// xsl:function u:checkSEOrgnr
func fn_u_checkSEOrgnr(d *rt.Doc, ix *rt.Index, g *globals, p_number string) bool {
	_, _, _ = d, ix, g
	if !re2.MatchString(p_number) {
		return false
	} else {
		v_mainPart_201 := rt.Substring(p_number, rt.DecInt(1), true, rt.DecInt(9))
		_ = v_mainPart_201
		v_checkDigit_202 := rt.Substring(p_number, rt.DecInt(10), true, rt.DecInt(1))
		_ = v_checkDigit_202
		v_sum_203 := rt.Trunc(rt.SumDecs(rt.Map(rt.Range(rt.DecInt(1), rt.StringLength(v_mainPart_201)), func(v204 rt.Dec) rt.Dec {
			return func() rt.Dec {
				if rt.CmpNum(rt.Mod(v204, rt.DecInt(2)), rt.DecInt(1), rt.Eq) {
					return rt.Add(rt.Mod(rt.Mul(rt.ParseDec(rt.Substring(v_mainPart_201, rt.Add(rt.Sub(rt.StringLength(v_mainPart_201), v204), rt.DecInt(1)), true, rt.DecInt(1))), rt.DecInt(2)), rt.DecInt(10)), rt.IDiv(rt.Mul(rt.ParseDec(rt.Substring(v_mainPart_201, rt.Add(rt.Sub(rt.StringLength(v_mainPart_201), v204), rt.DecInt(1)), true, rt.DecInt(1))), rt.DecInt(2)), rt.DecInt(10)))
				}
				return rt.ParseDec(rt.Substring(v_mainPart_201, rt.Add(rt.Sub(rt.StringLength(v_mainPart_201), v204), rt.DecInt(1)), true, rt.DecInt(1)))
			}()
		})))
		_ = v_sum_203
		v_calculatedCheckDigit_205 := rt.Mod(rt.Sub(rt.DecInt(10), rt.Mod(v_sum_203, rt.DecInt(10))), rt.DecInt(10))
		_ = v_calculatedCheckDigit_205
		return rt.CmpNum(v_calculatedCheckDigit_205, rt.ParseDec(v_checkDigit_202), rt.Eq)
	}
}

// xsl:function u:mod89-LU_VAT
func fn_u_mod89_LU_VAT(d *rt.Doc, ix *rt.Index, g *globals, p_val string) bool {
	_, _, _ = d, ix, g
	v_normalized_206 := rt.UpperCase(rt.NormalizeSpace(p_val))
	_ = v_normalized_206
	v_base_207 := rt.Substring(v_normalized_206, rt.DecInt(3), true, rt.DecInt(6))
	_ = v_base_207
	v_checkdigits_208 := rt.Substring(v_normalized_206, rt.DecInt(9), true, rt.DecInt(2))
	_ = v_checkdigits_208
	v_calculated_209 := rt.FormatInteger(rt.Mod(rt.ParseInt(v_base_207), rt.DecInt(89)), "00")
	_ = v_calculated_209
	return rt.CmpStr(v_checkdigits_208, v_calculated_209, rt.Eq)
}

// xsl:function u:check-lux-0240
func fn_u_check_lux_0240(d *rt.Doc, ix *rt.Index, g *globals, p_val string) bool {
	_, _, _ = d, ix, g
	if !re3.MatchString(p_val) {
		return false
	} else {
		v_typecode_210 := rt.ParseInt(rt.Substring(p_val, rt.DecInt(5), true, rt.DecInt(2)))
		_ = v_typecode_210
		if !(rt.CmpNum(v_typecode_210, rt.DecInt(20), rt.Ge) && rt.CmpNum(v_typecode_210, rt.DecInt(99), rt.Le)) {
			return false
		} else {
			v_digits_211 := rt.Map(rt.Codepoints(p_val), func(v212 rt.Dec) rt.Dec { return rt.Sub(v212, rt.DecInt(48)) })
			_ = v_digits_211
			v_weights_213 := rt.Of(rt.DecInt(5), rt.DecInt(4), rt.DecInt(3), rt.DecInt(2), rt.DecInt(7), rt.DecInt(6), rt.DecInt(5), rt.DecInt(4), rt.DecInt(3), rt.DecInt(2))
			_ = v_weights_213
			v_wsum_214 := rt.SumDecs(rt.Map(rt.Range(rt.DecInt(1), rt.DecInt(10)), func(v215 rt.Dec) rt.Dec {
				return rt.Mul(rt.FirstNum(rt.At(v_digits_211, v215)), rt.FirstNum(rt.At(v_weights_213, v215)))
			}))
			_ = v_wsum_214
			v_remainder_216 := rt.Mod(v_wsum_214, rt.DecInt(11))
			_ = v_remainder_216
			v_exp11_217 := func() rt.Dec {
				if rt.CmpNum(v_remainder_216, rt.DecInt(0), rt.Eq) {
					return rt.DecInt(0)
				}
				return rt.Sub(rt.DecInt(11), v_remainder_216)
			}()
			_ = v_exp11_217
			v_exp12_218 := func() rt.Dec {
				if rt.CmpNum(v_remainder_216, rt.DecInt(0), rt.Eq) {
					return rt.DecInt(1)
				}
				return func() rt.Dec {
					if rt.CmpNum(v_remainder_216, rt.DecInt(1), rt.Eq) {
						return rt.DecInt(0)
					}
					return rt.Sub(rt.DecInt(12), v_remainder_216)
				}()
			}()
			_ = v_exp12_218
			v_checkdigit_219 := rt.Nth(v_digits_211, 10)
			_ = v_checkdigit_219
			v_valid_220 := func() bool {
				if rt.CmpNum(v_typecode_210, rt.DecInt(24), rt.Eq) {
					return (rt.AnyNum(v_checkdigit_219, v_exp11_217, rt.Eq) || rt.AnyNum(v_checkdigit_219, v_exp12_218, rt.Eq))
				}
				return rt.AnyNum(v_checkdigit_219, v_exp11_217, rt.Eq)
			}()
			_ = v_valid_220
			return v_valid_220
		}
	}
}

// contexte : //*[not(*) and not(normalize-space())]
func m1(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (d.IsElem(node) && (!rt.Exists(rt.Filter(d.Children(node), func(x221 rt.Node) bool { return d.IsElem(x221) })) && !(rt.NormalizeSpace(d.StringValue(node)) != "")))
}

func r1(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R008] false()
	if !(false) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R008", Flag: "fatal", Message: "[PEPPOL-EN16931-R008]-Document MUST not contain empty elements.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote
func m2(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 14)
}

func r2(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R080] (count(cac:AdditionalDocumentReference[cbc:DocumentTypeCode='50']) <= 1)
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 17), func(p222 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p222, 18)), "50", rt.Eq) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R080", Flag: "fatal", Message: "[PEPPOL-EN16931-R080]-Only one project reference is allowed on document level", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote | ubl-invoice:Invoice
func m3(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 14) || (ix.Code(node) == 15)
}

func r3(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R001] cbc:ProfileID
	if !(rt.Exists(ix.Children(c0, 1))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R001", Flag: "fatal", Message: "[PEPPOL-EN16931-R001]-Business process MUST be provided.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R007] $profile != 'Unknown'
	if !(rt.CmpStr(g.g_profile, "Unknown", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R007", Flag: "fatal", Message: "[PEPPOL-EN16931-R007]-Business process MUST have an approved identifier.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R002] count(cbc:Note) <= 1 or ($supplierCountryIsDE and $customerCountryIsDE)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 19)), rt.DecInt(1), rt.Le) || (g.g_supplierCountryIsDE && g.g_customerCountryIsDE)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R002", Flag: "fatal", Message: "[PEPPOL-EN16931-R002]-No more than one note is allowed on document level, unless both the buyer and seller are German organizations.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R003] cbc:BuyerReference or cac:OrderReference/cbc:ID
	if !(rt.Exists(ix.Children(c0, 20)) || rt.Exists(rt.FlatMap(ix.Children(c0, 21), func(n223 rt.Node) iter.Seq[rt.Node] { return ix.Children(n223, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R003", Flag: "fatal", Message: "[PEPPOL-EN16931-R003]-A buyer reference or purchase order reference MUST be provided.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R004] starts-with(normalize-space(cbc:CustomizationID/text()), 'urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0') and not(contains(normalize-space(cbc:CustomizationID/text()), '::'))
	if !(strings.HasPrefix(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 22), func(n224 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n224), func(x225 rt.Node) bool { return d.IsText(x225) })
	}))), "urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0") && !strings.Contains(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 22), func(n226 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n226), func(x227 rt.Node) bool { return d.IsText(x227) })
	}))), "::")) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R004", Flag: "fatal", Message: "[PEPPOL-EN16931-R004]-Specification identifier MUST begin with the value 'urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0' and follow the format rules for the identifier.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R053] count(cac:TaxTotal[cac:TaxSubtotal]) = 1
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 23), func(p228 rt.Node) bool { return rt.Exists(ix.Children(p228, 24)) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R053", Flag: "fatal", Message: "[PEPPOL-EN16931-R053]-Only one tax total with tax subtotals MUST be provided.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R054] count(cac:TaxTotal[not(cac:TaxSubtotal)]) = (if (cbc:TaxCurrencyCode) then 1 else 0)
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 23), func(p229 rt.Node) bool { return !rt.Exists(ix.Children(p229, 24)) })), func() rt.Dec {
		if rt.Exists(ix.Children(c0, 25)) {
			return rt.DecInt(1)
		}
		return rt.DecInt(0)
	}(), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R054", Flag: "fatal", Message: "[PEPPOL-EN16931-R054]-Only one tax total without tax subtotals MUST be provided when tax currency code is provided.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R055] not(cbc:TaxCurrencyCode) or (cac:TaxTotal/cbc:TaxAmount[@currencyID=normalize-space(../../cbc:TaxCurrencyCode)] <= 0 and cac:TaxTotal/cbc:TaxAmount[@currencyID=normalize-space(../../cbc:DocumentCurrencyCode)] <= 0) or (cac:TaxTotal/cbc:TaxAmount[@currencyID=normalize-space(../../cbc:TaxCurrencyCode)] >= 0 and cac:TaxTotal/cbc:TaxAmount[@currencyID=normalize-space(../../cbc:DocumentCurrencyCode)] >= 0)
	if !((!rt.Exists(ix.Children(c0, 25)) || (rt.AnyNum(d.Decs(rt.FlatMap(ix.Children(c0, 23), func(n230 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n230, 26), func(p231 rt.Node) bool {
			return rt.AnyStr(d.AttrSeq(p231, "", "currencyID"), rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(d.ParentSeq(p231), func(n232 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n232) }), func(n233 rt.Node) iter.Seq[rt.Node] { return ix.Children(n233, 25) }))), rt.Eq)
		})
	})), rt.DecInt(0), rt.Le) && rt.AnyNum(d.Decs(rt.FlatMap(ix.Children(c0, 23), func(n234 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n234, 26), func(p235 rt.Node) bool {
			return rt.AnyStr(d.AttrSeq(p235, "", "currencyID"), rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(d.ParentSeq(p235), func(n236 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n236) }), func(n237 rt.Node) iter.Seq[rt.Node] { return ix.Children(n237, 13) }))), rt.Eq)
		})
	})), rt.DecInt(0), rt.Le))) || (rt.AnyNum(d.Decs(rt.FlatMap(ix.Children(c0, 23), func(n238 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n238, 26), func(p239 rt.Node) bool {
			return rt.AnyStr(d.AttrSeq(p239, "", "currencyID"), rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(d.ParentSeq(p239), func(n240 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n240) }), func(n241 rt.Node) iter.Seq[rt.Node] { return ix.Children(n241, 25) }))), rt.Eq)
		})
	})), rt.DecInt(0), rt.Ge) && rt.AnyNum(d.Decs(rt.FlatMap(ix.Children(c0, 23), func(n242 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n242, 26), func(p243 rt.Node) bool {
			return rt.AnyStr(d.AttrSeq(p243, "", "currencyID"), rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(d.ParentSeq(p243), func(n244 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n244) }), func(n245 rt.Node) iter.Seq[rt.Node] { return ix.Children(n245, 13) }))), rt.Eq)
		})
	})), rt.DecInt(0), rt.Ge))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R055", Flag: "fatal", Message: "[PEPPOL-EN16931-R055]-Invoice total VAT amount and Invoice total VAT amount in accounting currency MUST have the same operational sign", Location: d.Location(c0)})
	}
}

// contexte : cbc:TaxCurrencyCode
func m4(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 25)
}

func r4(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R005] not(normalize-space(text()) = normalize-space(../cbc:DocumentCurrencyCode/text()))
	if !(!rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.Filter(d.Children(c0), func(x246 rt.Node) bool { return d.IsText(x246) }))), rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n247 rt.Node) iter.Seq[rt.Node] { return ix.Children(n247, 13) }), func(n248 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n248), func(x249 rt.Node) bool { return d.IsText(x249) })
	}))), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R005", Flag: "fatal", Message: "[PEPPOL-EN16931-R005]-VAT accounting currency code MUST be different from invoice currency code when provided.", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingCustomerParty/cac:Party
func m5(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool { p250, ok := d.Parent(node); return ok && (ix.Code(p250) == 12) }())
}

func r5(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R010] cbc:EndpointID
	if !(rt.Exists(ix.Children(c0, 27))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R010", Flag: "fatal", Message: "[PEPPOL-EN16931-R010]-Buyer electronic address MUST be provided", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party
func m6(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool { p251, ok := d.Parent(node); return ok && (ix.Code(p251) == 2) }())
}

func r6(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R020] cbc:EndpointID
	if !(rt.Exists(ix.Children(c0, 27))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R020", Flag: "fatal", Message: "[PEPPOL-EN16931-R020]-Seller electronic address MUST be provided", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AllowanceCharge[cbc:MultiplierFactorNumeric and not(cbc:BaseAmount)] | ubl-invoice:Invoice/cac:InvoiceLine/cac:AllowanceCharge[cbc:MultiplierFactorNumeric and not(cbc:BaseAmount)] | ubl-creditnote:CreditNote/cac:AllowanceCharge[cbc:MultiplierFactorNumeric and not(cbc:BaseAmount)] | ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:AllowanceCharge[cbc:MultiplierFactorNumeric and not(cbc:BaseAmount)]
func m7(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && (rt.Exists(ix.Children(node, 29)) && !rt.Exists(ix.Children(node, 30))) && func() bool { p252, ok := d.Parent(node); return ok && (ix.Code(p252) == 15) }()) || ((ix.Code(node) == 28) && (rt.Exists(ix.Children(node, 29)) && !rt.Exists(ix.Children(node, 30))) && func() bool {
		p253, ok := d.Parent(node)
		return ok && ((ix.Code(p253) == 31) && func() bool { p254, ok := d.Parent(p253); return ok && (ix.Code(p254) == 15) }())
	}()) || ((ix.Code(node) == 28) && (rt.Exists(ix.Children(node, 29)) && !rt.Exists(ix.Children(node, 30))) && func() bool { p255, ok := d.Parent(node); return ok && (ix.Code(p255) == 14) }()) || ((ix.Code(node) == 28) && (rt.Exists(ix.Children(node, 29)) && !rt.Exists(ix.Children(node, 30))) && func() bool {
		p256, ok := d.Parent(node)
		return ok && ((ix.Code(p256) == 32) && func() bool { p257, ok := d.Parent(p256); return ok && (ix.Code(p257) == 14) }())
	}())
}

func r7(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R041] false()
	if !(false) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R041", Flag: "fatal", Message: "[PEPPOL-EN16931-R041]-Allowance/charge base amount MUST be provided when allowance/charge percentage is provided.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AllowanceCharge[not(cbc:MultiplierFactorNumeric) and cbc:BaseAmount] | ubl-invoice:Invoice/cac:InvoiceLine/cac:AllowanceCharge[not(cbc:MultiplierFactorNumeric) and cbc:BaseAmount] | ubl-creditnote:CreditNote/cac:AllowanceCharge[not(cbc:MultiplierFactorNumeric) and cbc:BaseAmount] | ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:AllowanceCharge[not(cbc:MultiplierFactorNumeric) and cbc:BaseAmount]
func m8(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && (!rt.Exists(ix.Children(node, 29)) && rt.Exists(ix.Children(node, 30))) && func() bool { p258, ok := d.Parent(node); return ok && (ix.Code(p258) == 15) }()) || ((ix.Code(node) == 28) && (!rt.Exists(ix.Children(node, 29)) && rt.Exists(ix.Children(node, 30))) && func() bool {
		p259, ok := d.Parent(node)
		return ok && ((ix.Code(p259) == 31) && func() bool { p260, ok := d.Parent(p259); return ok && (ix.Code(p260) == 15) }())
	}()) || ((ix.Code(node) == 28) && (!rt.Exists(ix.Children(node, 29)) && rt.Exists(ix.Children(node, 30))) && func() bool { p261, ok := d.Parent(node); return ok && (ix.Code(p261) == 14) }()) || ((ix.Code(node) == 28) && (!rt.Exists(ix.Children(node, 29)) && rt.Exists(ix.Children(node, 30))) && func() bool {
		p262, ok := d.Parent(node)
		return ok && ((ix.Code(p262) == 32) && func() bool { p263, ok := d.Parent(p262); return ok && (ix.Code(p263) == 14) }())
	}())
}

func r8(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R042] false()
	if !(false) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R042", Flag: "fatal", Message: "[PEPPOL-EN16931-R042]-Allowance/charge percentage MUST be provided when allowance/charge base amount is provided.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AllowanceCharge | ubl-invoice:Invoice/cac:InvoiceLine/cac:AllowanceCharge | ubl-creditnote:CreditNote/cac:AllowanceCharge | ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:AllowanceCharge
func m9(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && func() bool { p264, ok := d.Parent(node); return ok && (ix.Code(p264) == 15) }()) || ((ix.Code(node) == 28) && func() bool {
		p265, ok := d.Parent(node)
		return ok && ((ix.Code(p265) == 31) && func() bool { p266, ok := d.Parent(p265); return ok && (ix.Code(p266) == 15) }())
	}()) || ((ix.Code(node) == 28) && func() bool { p267, ok := d.Parent(node); return ok && (ix.Code(p267) == 14) }()) || ((ix.Code(node) == 28) && func() bool {
		p268, ok := d.Parent(node)
		return ok && ((ix.Code(p268) == 32) && func() bool { p269, ok := d.Parent(p268); return ok && (ix.Code(p269) == 14) }())
	}())
}

func r9(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R040]            not(cbc:MultiplierFactorNumeric and cbc:BaseAmount) or u:slack(if (cbc:Amount) then             cbc:Amount           else             0, (xs:decimal(cbc:BaseAmount) * xs:decimal(cbc:MultiplierFactorNumeric)) div 100, 0.02)
	if !(!(rt.Exists(ix.Children(c0, 29)) && rt.Exists(ix.Children(c0, 30))) || rt.ExtSlack(rt.ParseDec(rt.FirstStr(rt.IfSeq(rt.Exists(ix.Children(c0, 33)), d.Strings(ix.Children(c0, 33)), rt.Once(rt.NumToStr(rt.DecInt(0)))))), rt.Div(rt.Mul(d.FirstDec(ix.Children(c0, 30)), d.FirstDec(ix.Children(c0, 29))), rt.DecInt(100)), rt.DecLit(2, 2))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R040", Flag: "fatal", Message: "[PEPPOL-EN16931-R040]-Allowance/charge amount must equal base amount * percentage/100 if base amount and percentage exists", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R043] normalize-space(cbc:ChargeIndicator/text()) = 'true' or normalize-space(cbc:ChargeIndicator/text()) = 'false'
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 34), func(n270 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n270), func(x271 rt.Node) bool { return d.IsText(x271) })
	}))), "true", rt.Eq) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 34), func(n272 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n272), func(x273 rt.Node) bool { return d.IsText(x273) })
	}))), "false", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R043", Flag: "fatal", Message: "[PEPPOL-EN16931-R043]-Allowance/charge ChargeIndicator value MUST equal 'true' or 'false'", Location: d.Location(c0)})
	}
}

// contexte :          cac:PaymentMeans[some $code in tokenize('49 59', '\s')           satisfies normalize-space(cbc:PaymentMeansCode) = $code]
func m10(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 35) && rt.Any(rt.Tokenize("49 59", re1), func(v274 string) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 36))), v274, rt.Eq)
	}))
}

func r10(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R061] cac:PaymentMandate/cbc:ID
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 37), func(n275 rt.Node) iter.Seq[rt.Node] { return ix.Children(n275, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R061", Flag: "fatal", Message: "[PEPPOL-EN16931-R061]-Mandate reference MUST be provided for direct debit.", Location: d.Location(c0)})
	}
}

// contexte : cbc:Amount | cbc:BaseAmount | cbc:PriceAmount | cac:TaxTotal[cac:TaxSubtotal]/cbc:TaxAmount | cac:TaxSubtotal/cbc:TaxAmount | cbc:TaxableAmount | cbc:LineExtensionAmount | cbc:TaxExclusiveAmount | cbc:TaxInclusiveAmount | cbc:AllowanceTotalAmount | cbc:ChargeTotalAmount | cbc:PrepaidAmount | cbc:PayableRoundingAmount | cbc:PayableAmount
func m11(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 33) || (ix.Code(node) == 30) || (ix.Code(node) == 38) || ((ix.Code(node) == 26) && func() bool {
		p276, ok := d.Parent(node)
		return ok && ((ix.Code(p276) == 23) && rt.Exists(ix.Children(p276, 24)))
	}()) || ((ix.Code(node) == 26) && func() bool { p277, ok := d.Parent(node); return ok && (ix.Code(p277) == 24) }()) || (ix.Code(node) == 39) || (ix.Code(node) == 40) || (ix.Code(node) == 41) || (ix.Code(node) == 42) || (ix.Code(node) == 43) || (ix.Code(node) == 44) || (ix.Code(node) == 45) || (ix.Code(node) == 46) || (ix.Code(node) == 47)
}

func r11(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R051] @currencyID = $documentCurrencyCode
	if !(rt.AnyStr2(d.AttrSeq(c0, "", "currencyID"), d.Strings(rt.SliceSeq(g.g_documentCurrencyCode)), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R051", Flag: "fatal", Message: "[PEPPOL-EN16931-R051]-All currencyID attributes must have the same value as the invoice currency code (BT-5), except for the invoice total VAT amount in accounting currency (BT-111).", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice[cac:InvoicePeriod/cbc:StartDate]/cac:InvoiceLine/cac:InvoicePeriod/cbc:StartDate | ubl-creditnote:CreditNote[cac:InvoicePeriod/cbc:StartDate]/cac:CreditNoteLine/cac:InvoicePeriod/cbc:StartDate
func m12(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 48) && func() bool {
		p278, ok := d.Parent(node)
		return ok && ((ix.Code(p278) == 49) && func() bool {
			p279, ok := d.Parent(p278)
			return ok && ((ix.Code(p279) == 31) && func() bool {
				p280, ok := d.Parent(p279)
				return ok && ((ix.Code(p280) == 15) && rt.Exists(rt.FlatMap(ix.Children(p280, 49), func(n281 rt.Node) iter.Seq[rt.Node] { return ix.Children(n281, 48) })))
			}())
		}())
	}()) || ((ix.Code(node) == 48) && func() bool {
		p282, ok := d.Parent(node)
		return ok && ((ix.Code(p282) == 49) && func() bool {
			p283, ok := d.Parent(p282)
			return ok && ((ix.Code(p283) == 32) && func() bool {
				p284, ok := d.Parent(p283)
				return ok && ((ix.Code(p284) == 14) && rt.Exists(rt.FlatMap(ix.Children(p284, 49), func(n285 rt.Node) iter.Seq[rt.Node] { return ix.Children(n285, 48) })))
			}())
		}())
	}())
}

func r12(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R110] xs:date(text()) >= xs:date(../../../cac:InvoicePeriod/cbc:StartDate)
	if !(rt.AnyStr2(rt.Map(d.Strings(rt.Filter(d.Children(c0), func(x286 rt.Node) bool { return d.IsText(x286) })), rt.ToDate), rt.Map(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n287 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n287) }), func(n288 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n288) }), func(n289 rt.Node) iter.Seq[rt.Node] { return ix.Children(n289, 49) }), func(n290 rt.Node) iter.Seq[rt.Node] { return ix.Children(n290, 48) })), rt.ToDate), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R110", Flag: "fatal", Message: "[PEPPOL-EN16931-R110]-Start date of line period MUST be within invoice period.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice[cac:InvoicePeriod/cbc:EndDate]/cac:InvoiceLine/cac:InvoicePeriod/cbc:EndDate | ubl-creditnote:CreditNote[cac:InvoicePeriod/cbc:EndDate]/cac:CreditNoteLine/cac:InvoicePeriod/cbc:EndDate
func m13(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 50) && func() bool {
		p291, ok := d.Parent(node)
		return ok && ((ix.Code(p291) == 49) && func() bool {
			p292, ok := d.Parent(p291)
			return ok && ((ix.Code(p292) == 31) && func() bool {
				p293, ok := d.Parent(p292)
				return ok && ((ix.Code(p293) == 15) && rt.Exists(rt.FlatMap(ix.Children(p293, 49), func(n294 rt.Node) iter.Seq[rt.Node] { return ix.Children(n294, 50) })))
			}())
		}())
	}()) || ((ix.Code(node) == 50) && func() bool {
		p295, ok := d.Parent(node)
		return ok && ((ix.Code(p295) == 49) && func() bool {
			p296, ok := d.Parent(p295)
			return ok && ((ix.Code(p296) == 32) && func() bool {
				p297, ok := d.Parent(p296)
				return ok && ((ix.Code(p297) == 14) && rt.Exists(rt.FlatMap(ix.Children(p297, 49), func(n298 rt.Node) iter.Seq[rt.Node] { return ix.Children(n298, 50) })))
			}())
		}())
	}())
}

func r13(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R111] xs:date(text()) <= xs:date(../../../cac:InvoicePeriod/cbc:EndDate)
	if !(rt.AnyStr2(rt.Map(d.Strings(rt.Filter(d.Children(c0), func(x299 rt.Node) bool { return d.IsText(x299) })), rt.ToDate), rt.Map(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n300 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n300) }), func(n301 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n301) }), func(n302 rt.Node) iter.Seq[rt.Node] { return ix.Children(n302, 49) }), func(n303 rt.Node) iter.Seq[rt.Node] { return ix.Children(n303, 50) })), rt.ToDate), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R111", Flag: "fatal", Message: "[PEPPOL-EN16931-R111]-End date of line period MUST be within invoice period.", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine | cac:CreditNoteLine
func m14(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 31) || (ix.Code(node) == 32)
}

func r14(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $lineExtensionAmount :=            if (cbc:LineExtensionAmount) then             xs:decimal(cbc:LineExtensionAmount)           else             0
	v_lineExtensionAmount := func() rt.Dec {
		if rt.Exists(ix.Children(c0, 40)) {
			return d.FirstDec(ix.Children(c0, 40))
		}
		return rt.DecInt(0)
	}()
	_ = v_lineExtensionAmount
	// $quantity :=            if (/ubl-invoice:Invoice) then             (if (cbc:InvoicedQuantity) then               xs:decimal(cbc:InvoicedQuantity)             else               1)           else             (if (cbc:CreditedQuantity) then               xs:decimal(cbc:CreditedQuantity)             else               1)
	v_quantity := func() rt.Dec {
		if rt.Exists(g.h0()) {
			return func() rt.Dec {
				if rt.Exists(ix.Children(c0, 51)) {
					return d.FirstDec(ix.Children(c0, 51))
				}
				return rt.DecInt(1)
			}()
		}
		return func() rt.Dec {
			if rt.Exists(ix.Children(c0, 52)) {
				return d.FirstDec(ix.Children(c0, 52))
			}
			return rt.DecInt(1)
		}()
	}()
	_ = v_quantity
	// $priceAmount :=            if (cac:Price/cbc:PriceAmount) then             xs:decimal(cac:Price/cbc:PriceAmount)           else             0
	v_priceAmount := func() rt.Dec {
		if rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n304 rt.Node) iter.Seq[rt.Node] { return ix.Children(n304, 38) })) {
			return d.FirstDec(rt.FlatMap(ix.Children(c0, 53), func(n305 rt.Node) iter.Seq[rt.Node] { return ix.Children(n305, 38) }))
		}
		return rt.DecInt(0)
	}()
	_ = v_priceAmount
	// $baseQuantity :=            if (cac:Price/cbc:BaseQuantity and xs:decimal(cac:Price/cbc:BaseQuantity) != 0) then             xs:decimal(cac:Price/cbc:BaseQuantity)           else             1
	v_baseQuantity := func() rt.Dec {
		if rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n306 rt.Node) iter.Seq[rt.Node] { return ix.Children(n306, 54) })) && rt.CmpNum(d.FirstDec(rt.FlatMap(ix.Children(c0, 53), func(n307 rt.Node) iter.Seq[rt.Node] { return ix.Children(n307, 54) })), rt.DecInt(0), rt.Ne) {
			return d.FirstDec(rt.FlatMap(ix.Children(c0, 53), func(n308 rt.Node) iter.Seq[rt.Node] { return ix.Children(n308, 54) }))
		}
		return rt.DecInt(1)
	}()
	_ = v_baseQuantity
	// $allowancesTotal :=            if (cac:AllowanceCharge[normalize-space(cbc:ChargeIndicator) = 'false']) then             round(sum(cac:AllowanceCharge[normalize-space(cbc:ChargeIndicator) = 'false']/cbc:Amount/xs:decimal(.)) * 10 * 10) div 100           else             0
	v_allowancesTotal := func() rt.Dec {
		if rt.Exists(rt.Filter(ix.Children(c0, 28), func(p309 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p309, 34))), "false", rt.Eq)
		})) {
			return rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.Filter(ix.Children(c0, 28), func(p310 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p310, 34))), "false", rt.Eq)
			}), func(n311 rt.Node) iter.Seq[rt.Node] { return ix.Children(n311, 33) }), func(m312 rt.Node) rt.Dec { return d.NodeDec(m312) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))
		}
		return rt.DecInt(0)
	}()
	_ = v_allowancesTotal
	// $chargesTotal :=            if (cac:AllowanceCharge[normalize-space(cbc:ChargeIndicator) = 'true']) then             round(sum(cac:AllowanceCharge[normalize-space(cbc:ChargeIndicator) = 'true']/cbc:Amount/xs:decimal(.)) * 10 * 10) div 100           else             0
	v_chargesTotal := func() rt.Dec {
		if rt.Exists(rt.Filter(ix.Children(c0, 28), func(p313 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p313, 34))), "true", rt.Eq)
		})) {
			return rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.Filter(ix.Children(c0, 28), func(p314 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p314, 34))), "true", rt.Eq)
			}), func(n315 rt.Node) iter.Seq[rt.Node] { return ix.Children(n315, 33) }), func(m316 rt.Node) rt.Dec { return d.NodeDec(m316) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))
		}
		return rt.DecInt(0)
	}()
	_ = v_chargesTotal
	// [PEPPOL-EN16931-R120] u:slack($lineExtensionAmount, ($quantity * ($priceAmount div $baseQuantity)) + $chargesTotal - $allowancesTotal, 0.02)
	if !(rt.ExtSlack(v_lineExtensionAmount, rt.Sub(rt.Add(rt.Mul(v_quantity, rt.Div(v_priceAmount, v_baseQuantity)), v_chargesTotal), v_allowancesTotal), rt.DecLit(2, 2))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R120", Flag: "fatal", Message: "[PEPPOL-EN16931-R120]-Invoice line net amount MUST equal (Invoiced quantity * (Item net price/item price base quantity) + Sum of invoice line charge amount - sum of invoice line allowance amount", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R121] not(cac:Price/cbc:BaseQuantity) or xs:decimal(cac:Price/cbc:BaseQuantity) > 0
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n317 rt.Node) iter.Seq[rt.Node] { return ix.Children(n317, 54) })) || rt.CmpNum(d.FirstDec(rt.FlatMap(ix.Children(c0, 53), func(n318 rt.Node) iter.Seq[rt.Node] { return ix.Children(n318, 54) })), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R121", Flag: "fatal", Message: "[PEPPOL-EN16931-R121]-Base quantity MUST be a positive number above zero.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R100] (count(cac:DocumentReference) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 55)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R100", Flag: "fatal", Message: "[PEPPOL-EN16931-R100]-Only one invoiced object is allowed pr line", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R101] (not(cac:DocumentReference) or (cac:DocumentReference/cbc:DocumentTypeCode='130'))
	if !(!rt.Exists(ix.Children(c0, 55)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 55), func(n319 rt.Node) iter.Seq[rt.Node] { return ix.Children(n319, 18) })), "130", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R101", Flag: "fatal", Message: "[PEPPOL-EN16931-R101]-Element Document reference can only be used for Invoice line object", Location: d.Location(c0)})
	}
}

// contexte : cac:Price/cac:AllowanceCharge
func m15(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && func() bool { p320, ok := d.Parent(node); return ok && (ix.Code(p320) == 53) }())
}

func r15(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R044] normalize-space(cbc:ChargeIndicator) = 'false'
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 34))), "false", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R044", Flag: "fatal", Message: "[PEPPOL-EN16931-R044]-Charge on price level is NOT allowed. Only value 'false' allowed.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R046] not(cbc:BaseAmount) or xs:decimal(../cbc:PriceAmount) = xs:decimal(cbc:BaseAmount) - xs:decimal(cbc:Amount)
	if !(!rt.Exists(ix.Children(c0, 30)) || rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n321 rt.Node) iter.Seq[rt.Node] { return ix.Children(n321, 38) })), rt.Sub(d.FirstDec(ix.Children(c0, 30)), d.FirstDec(ix.Children(c0, 33))), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R046", Flag: "fatal", Message: "[PEPPOL-EN16931-R046]-Item net price MUST equal (Gross price - Allowance amount) when gross price is provided.", Location: d.Location(c0)})
	}
}

// contexte : cac:Price/cbc:BaseQuantity[@unitCode]
func m16(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.Exists(d.AttrSeq(node, "", "unitCode")) && func() bool { p322, ok := d.Parent(node); return ok && (ix.Code(p322) == 53) }())
}

func r16(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $hasQuantity := ../../cbc:InvoicedQuantity or ../../cbc:CreditedQuantity
	v_hasQuantity := (rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n323 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n323) }), func(n324 rt.Node) iter.Seq[rt.Node] { return ix.Children(n324, 51) })) || rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n325 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n325) }), func(n326 rt.Node) iter.Seq[rt.Node] { return ix.Children(n326, 52) })))
	_ = v_hasQuantity
	// $quantity :=            if (/ubl-invoice:Invoice) then             ../../cbc:InvoicedQuantity           else             ../../cbc:CreditedQuantity
	v_quantity := rt.IfSeq(rt.Exists(g.h0()), rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n327 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n327) }), func(n328 rt.Node) iter.Seq[rt.Node] { return ix.Children(n328, 51) }), rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n329 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n329) }), func(n330 rt.Node) iter.Seq[rt.Node] { return ix.Children(n330, 52) }))
	_ = v_quantity
	// [PEPPOL-EN16931-R130] not($hasQuantity) or @unitCode = $quantity/@unitCode
	if !(!v_hasQuantity || rt.AnyStr2(d.AttrSeq(c0, "", "unitCode"), rt.FlatMap(v_quantity, func(n331 rt.Node) iter.Seq[string] { return d.AttrSeq(n331, "", "unitCode") }), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R130", Flag: "fatal", Message: "[PEPPOL-EN16931-R130]-Unit code of price base quantity MUST be same as invoiced quantity.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0088'] | cac:PartyIdentification/cbc:ID[@schemeID = '0088'] | cbc:CompanyID[@schemeID = '0088']
func m17(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0088", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0088", rt.Eq) && func() bool { p332, ok := d.Parent(node); return ok && (ix.Code(p332) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0088", rt.Eq))
}

func r17(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R040] matches(normalize-space(), '^[0-9]{13}$') and u:gln(normalize-space())
	if !(re4.MatchString(rt.NormalizeSpace(d.StringValue(c0))) && rt.ExtGLN(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R040", Flag: "fatal", Message: "[PEPPOL-COMMON-R040]-GLN13 MUST have a valid format according to GS1 rules.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0192'] | cac:PartyIdentification/cbc:ID[@schemeID = '0192'] | cbc:CompanyID[@schemeID = '0192']
func m18(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0192", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0192", rt.Eq) && func() bool { p333, ok := d.Parent(node); return ok && (ix.Code(p333) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0192", rt.Eq))
}

func r18(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R041] matches(normalize-space(), '^[0-9]{9}$') and u:mod11(normalize-space())
	if !(re5.MatchString(rt.NormalizeSpace(d.StringValue(c0))) && rt.ExtMod11(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R041", Flag: "fatal", Message: "[PEPPOL-COMMON-R041]-Norwegian organization number MUST be stated in the correct format.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0184'] | cac:PartyIdentification/cbc:ID[@schemeID = '0184'] | cbc:CompanyID[@schemeID = '0184']
func m19(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0184", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0184", rt.Eq) && func() bool { p334, ok := d.Parent(node); return ok && (ix.Code(p334) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0184", rt.Eq))
}

func r19(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R042] (string-length(string()) = 10 and substring(string(), 1, 2) = 'DK' and string-length(translate(substring(string(), 3, 8), '1234567890', '')) = 0)                or               (string-length(string()) = 8) and (string-length(translate(substring(string(), 1, 8),'1234567890', '')) = 0)
	if !(((rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(10), rt.Eq) && rt.CmpStr(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(2)), "DK", rt.Eq)) && rt.CmpNum(rt.StringLength(rt.Translate(rt.Substring(d.StringValue(c0), rt.DecInt(3), true, rt.DecInt(8)), "1234567890", "")), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(8), rt.Eq) && rt.CmpNum(rt.StringLength(rt.Translate(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(8)), "1234567890", "")), rt.DecInt(0), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R042", Flag: "fatal", Message: "[PEPPOL-COMMON-R042]-Danish organization number (CVR) MUST be stated in the correct format.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0096'] | cac:PartyIdentification/cbc:ID[@schemeID = '0096'] | cbc:CompanyID[@schemeID = '0096']
func m20(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0096", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0096", rt.Eq) && func() bool { p335, ok := d.Parent(node); return ok && (ix.Code(p335) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0096", rt.Eq))
}

func r20(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R052] (string-length(string()) = 10) and (string-length(translate(substring(string(), 1, 10),'1234567890', '')) = 0)
	if !(rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(10), rt.Eq) && rt.CmpNum(rt.StringLength(rt.Translate(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(10)), "1234567890", "")), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R052", Flag: "fatal", Message: "[PEPPOL-COMMON-R052]-Danish chamber of commerce number (P) MUST be stated in the correct format.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0198'] | cac:PartyIdentification/cbc:ID[@schemeID = '0198'] | cbc:CompanyID[@schemeID = '0198']
func m21(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0198", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0198", rt.Eq) && func() bool { p336, ok := d.Parent(node); return ok && (ix.Code(p336) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0198", rt.Eq))
}

func r21(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R053] (string-length(string()) = 10 and substring(string(), 1, 2) = 'DK' and string-length(translate(substring(string(), 3, 8), '1234567890', '')) = 0)
	if !((rt.CmpNum(rt.StringLength(d.StringValue(c0)), rt.DecInt(10), rt.Eq) && rt.CmpStr(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(2)), "DK", rt.Eq)) && rt.CmpNum(rt.StringLength(rt.Translate(rt.Substring(d.StringValue(c0), rt.DecInt(3), true, rt.DecInt(8)), "1234567890", "")), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R053", Flag: "fatal", Message: "[PEPPOL-COMMON-R053]-Danish ERSTORG number (SE) MUST be stated in the correct format.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0208'] | cac:PartyIdentification/cbc:ID[@schemeID = '0208'] | cbc:CompanyID[@schemeID = '0208']
func m22(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0208", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0208", rt.Eq) && func() bool { p337, ok := d.Parent(node); return ok && (ix.Code(p337) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0208", rt.Eq))
}

func r22(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R043] matches(normalize-space(), '^[01][0-9]{9}$') and u:mod97-0208(normalize-space())
	if !(re6.MatchString(rt.NormalizeSpace(d.StringValue(c0))) && rt.ExtMod97BE(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R043", Flag: "fatal", Message: "[PEPPOL-COMMON-R043]-Belgian enterprise number MUST be stated in the correct format.", Location: d.Location(c0)})
	}
}

// contexte : cac:PartyTaxScheme                    [normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']                    /cbc:CompanyID                    [starts-with(upper-case(normalize-space(.)), 'BE')]
func m23(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 7) && strings.HasPrefix(rt.UpperCase(rt.NormalizeSpace(d.StringValue(node))), "BE") && func() bool {
		p338, ok := d.Parent(node)
		return ok && ((ix.Code(p338) == 4) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p338, 5), func(n339 rt.Node) iter.Seq[rt.Node] { return ix.Children(n339, 6) }))), "VAT", rt.Eq))
	}())
}

func r23(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R062]  matches(upper-case(normalize-space(.)), '^BE[01][0-9]{9}$') and u:mod97-0208(substring(upper-case(normalize-space(.)), 3))
	if !(re7.MatchString(rt.UpperCase(rt.NormalizeSpace(d.StringValue(c0)))) && rt.ExtMod97BE(rt.Substring(rt.UpperCase(rt.NormalizeSpace(d.StringValue(c0))), rt.DecInt(3), false, rt.Dec{}))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R062", Flag: "warning", Message: "[PEPPOL-COMMON-R062]-Belgian VAT number MUST be stated in the correct format.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0201'] | cac:PartyIdentification/cbc:ID[@schemeID = '0201'] | cbc:CompanyID[@schemeID = '0201']
func m24(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0201", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0201", rt.Eq) && func() bool { p340, ok := d.Parent(node); return ok && (ix.Code(p340) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0201", rt.Eq))
}

func r24(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R044] u:checkCodiceIPA(normalize-space())
	if !(fn_u_checkCodiceIPA(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R044", Flag: "warning", Message: "[PEPPOL-COMMON-R044]-IPA Code (Codice Univoco Unità Organizzativa) SHOULD be stated in the correct format", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0210'] | cac:PartyIdentification/cbc:ID[@schemeID = '0210'] | cbc:CompanyID[@schemeID = '0210']
func m25(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0210", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0210", rt.Eq) && func() bool { p341, ok := d.Parent(node); return ok && (ix.Code(p341) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0210", rt.Eq))
}

func r25(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R045] u:checkCF(normalize-space())
	if !(fn_u_checkCF(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R045", Flag: "warning", Message: "[PEPPOL-COMMON-R045]-Tax Code (Codice Fiscale) SHOULD be stated in the correct format", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '9907']
func m26(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "9907", rt.Eq))
}

func r26(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R046] u:checkCF(normalize-space())
	if !(fn_u_checkCF(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R046", Flag: "warning", Message: "[PEPPOL-COMMON-R046]-Tax Code (Codice Fiscale) SHOULD be stated in the correct format", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0211'] | cac:PartyIdentification/cbc:ID[@schemeID = '0211'] | cbc:CompanyID[@schemeID = '0211']
func m27(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0211", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0211", rt.Eq) && func() bool { p342, ok := d.Parent(node); return ok && (ix.Code(p342) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0211", rt.Eq))
}

func r27(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R047] u:checkPIVAseIT(normalize-space())
	if !(fn_u_checkPIVAseIT(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R047", Flag: "warning", Message: "[PEPPOL-COMMON-R047]-Italian VAT Code (Partita Iva) SHOULD be stated in the correct format", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0007'] | cac:PartyIdentification/cbc:ID[@schemeID = '0007'] | cbc:CompanyID[@schemeID = '0007']
func m28(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0007", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0007", rt.Eq) && func() bool { p343, ok := d.Parent(node); return ok && (ix.Code(p343) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0007", rt.Eq))
}

func r28(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R049] string-length(normalize-space()) = 10 and string(number(normalize-space())) != 'NaN' and u:checkSEOrgnr(normalize-space())
	if !((rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.StringValue(c0))), rt.DecInt(10), rt.Eq) && rt.CmpStr(rt.NumToStrNaN(rt.ParseDec(rt.NormalizeSpace(d.StringValue(c0)))), "NaN", rt.Ne)) && rt.ExtCheckSEOrgnr(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R049", Flag: "fatal", Message: "[PEPPOL-COMMON-R049]-Swedish organization number MUST be stated in the correct format.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0151'] | cac:PartyIdentification/cbc:ID[@schemeID = '0151'] | cbc:CompanyID[@schemeID = '0151']
func m29(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0151", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0151", rt.Eq) && func() bool { p344, ok := d.Parent(node); return ok && (ix.Code(p344) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0151", rt.Eq))
}

func r29(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R050] matches(normalize-space(), '^[0-9]{11}$') and u:abn(normalize-space())
	if !(re3.MatchString(rt.NormalizeSpace(d.StringValue(c0))) && rt.ExtABN(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R050", Flag: "fatal", Message: "[PEPPOL-COMMON-R050]-Australian Business Number (ABN) MUST be stated in the correct format.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0106'] | cac:PartyIdentification/cbc:ID[@schemeID = '0106'] | cbc:CompanyID[@schemeID = '0106']
func m30(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0106", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0106", rt.Eq) && func() bool { p345, ok := d.Parent(node); return ok && (ix.Code(p345) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0106", rt.Eq))
}

func r30(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R054] matches(normalize-space(), '^[0-9]{8}$')
	if !(re8.MatchString(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R054", Flag: "fatal", Message: "[PEPPOL-COMMON-R054]-Dutch Chamber of Commerce (KVK) numbers (0106) MUST be stated in the correct format (12345678).", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0190'] | cac:PartyIdentification/cbc:ID[@schemeID = '0190'] | cbc:CompanyID[@schemeID = '0190']
func m31(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0190", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0190", rt.Eq) && func() bool { p346, ok := d.Parent(node); return ok && (ix.Code(p346) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0190", rt.Eq))
}

func r31(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R055] matches(normalize-space(), '^[0-9]{20}$')
	if !(re9.MatchString(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R055", Flag: "fatal", Message: "[PEPPOL-COMMON-R055]-Dutch organization identification numbers (0190) MUST be stated in the correct format (12345678901234567890).", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '9944'] | cac:PartyIdentification/cbc:ID[@schemeID = '9944'] | cbc:CompanyID[@schemeID = '9944']
func m32(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "9944", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "9944", rt.Eq) && func() bool { p347, ok := d.Parent(node); return ok && (ix.Code(p347) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "9944", rt.Eq))
}

func r32(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R056-1] matches(normalize-space(), '^NL[0-9]{9}B[0-9]{2}$')
	if !(re10.MatchString(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R056-1", Flag: "fatal", Message: "[PEPPOL-COMMON-R056-1]-Dutch VAT numbers (9944) MUST be stated in the correct format (NL123456789B12).", Location: d.Location(c0)})
	}
}

// contexte : cac:PartyTaxScheme                    [normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']                    /cbc:CompanyID                    [starts-with(normalize-space(.), 'NL')]
func m33(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 7) && strings.HasPrefix(rt.NormalizeSpace(d.StringValue(node)), "NL") && func() bool {
		p348, ok := d.Parent(node)
		return ok && ((ix.Code(p348) == 4) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p348, 5), func(n349 rt.Node) iter.Seq[rt.Node] { return ix.Children(n349, 6) }))), "VAT", rt.Eq))
	}())
}

func r33(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R056-2] matches(normalize-space(.), '^NL[0-9]{9}B[0-9]{2}$')
	if !(re10.MatchString(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R056-2", Flag: "fatal", Message: "[PEPPOL-COMMON-R056-2]-Dutch VAT numbers MUST have the format (NL123456789B12).", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0217'] | cac:PartyIdentification/cbc:ID[@schemeID = '0217'] | cbc:CompanyID[@schemeID = '0217']
func m34(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0217", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0217", rt.Eq) && func() bool { p350, ok := d.Parent(node); return ok && (ix.Code(p350) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0217", rt.Eq))
}

func r34(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R057] matches(normalize-space(), '^[0-9]{12}$')
	if !(re11.MatchString(rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R057", Flag: "fatal", Message: "[PEPPOL-COMMON-R057]-Dutch Chamber of Commerce Establishment numbers (0217) MUST be stated in the correct format (123456789012).", Location: d.Location(c0)})
	}
}

// contexte : cac:PartyTaxScheme                    [normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']                    /cbc:CompanyID                    [starts-with(upper-case(normalize-space(.)), 'LU')]
func m35(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 7) && strings.HasPrefix(rt.UpperCase(rt.NormalizeSpace(d.StringValue(node))), "LU") && func() bool {
		p351, ok := d.Parent(node)
		return ok && ((ix.Code(p351) == 4) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p351, 5), func(n352 rt.Node) iter.Seq[rt.Node] { return ix.Children(n352, 6) }))), "VAT", rt.Eq))
	}())
}

func r35(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R058] matches(upper-case(normalize-space(.)), '^LU[0-9]{8}$') and u:mod89-LU_VAT(.)
	if !(re12.MatchString(rt.UpperCase(rt.NormalizeSpace(d.StringValue(c0)))) && rt.ExtMod89LU(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R058", Flag: "warning", Message: "[PEPPOL-COMMON-R058]-Luxembourg VAT number MUST be stated in the correct format.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID = '0240'] | cac:PartyIdentification/cbc:ID[@schemeID = '0240'] | cbc:CompanyID[@schemeID = '0240']
func m36(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0240", rt.Eq)) || ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0240", rt.Eq) && func() bool { p353, ok := d.Parent(node); return ok && (ix.Code(p353) == 56) }()) || ((ix.Code(node) == 7) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "0240", rt.Eq))
}

func r36(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-COMMON-R059] u:check-lux-0240(normalize-space(.))
	if !(fn_u_check_lux_0240(d, ix, g, rt.NormalizeSpace(d.StringValue(c0)))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-COMMON-R059", Flag: "warning", Message: "[PEPPOL-COMMON-R059]-Luxembourg Register of Legal Persons number (Matricule) MUST be stated in the correct format.", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party/cac:PostalAddress[$supplierPostalCountryIsSK and $customerPostalCountryIsSK]
func m37(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && (g.p3_supplierPostalCountryIsSK && g.p3_customerPostalCountryIsSK) && func() bool {
		p354, ok := d.Parent(node)
		return ok && ((ix.Code(p354) == 3) && func() bool { p355, ok := d.Parent(p354); return ok && (ix.Code(p355) == 2) }())
	}())
}

func r37(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [SK-R-002] cbc:StreetName
	if !(rt.Exists(ix.Children(c0, 57))) {
		*out = append(*out, rt.ValidationError{ID: "SK-R-002", Flag: "warning", Message: "[SK-R-002]-For domestic Slovak transactions, BT-35 Seller street name shall be provided.", Location: d.Location(c0)})
	}
	// [SK-R-003] cbc:CityName
	if !(rt.Exists(ix.Children(c0, 58))) {
		*out = append(*out, rt.ValidationError{ID: "SK-R-003", Flag: "warning", Message: "[SK-R-003]-For domestic Slovak transactions, BT-37 Seller city name shall be provided.", Location: d.Location(c0)})
	}
	// [SK-R-004] cbc:PostalZone
	if !(rt.Exists(ix.Children(c0, 59))) {
		*out = append(*out, rt.ValidationError{ID: "SK-R-004", Flag: "warning", Message: "[SK-R-004]-For domestic Slovak transactions, BT-38 Seller postal code shall be provided.", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingCustomerParty/cac:Party/cac:PostalAddress[$supplierPostalCountryIsSK and $customerPostalCountryIsSK]
func m38(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && (g.p3_supplierPostalCountryIsSK && g.p3_customerPostalCountryIsSK) && func() bool {
		p356, ok := d.Parent(node)
		return ok && ((ix.Code(p356) == 3) && func() bool { p357, ok := d.Parent(p356); return ok && (ix.Code(p357) == 12) }())
	}())
}

func r38(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [SK-R-005] cbc:StreetName
	if !(rt.Exists(ix.Children(c0, 57))) {
		*out = append(*out, rt.ValidationError{ID: "SK-R-005", Flag: "warning", Message: "[SK-R-005]-For domestic Slovak transactions, BT-50 Buyer street name shall be provided.", Location: d.Location(c0)})
	}
	// [SK-R-006] cbc:CityName
	if !(rt.Exists(ix.Children(c0, 58))) {
		*out = append(*out, rt.ValidationError{ID: "SK-R-006", Flag: "warning", Message: "[SK-R-006]-For domestic Slovak transactions, BT-52 Buyer city name shall be provided.", Location: d.Location(c0)})
	}
	// [SK-R-007] cbc:PostalZone
	if !(rt.Exists(ix.Children(c0, 59))) {
		*out = append(*out, rt.ValidationError{ID: "SK-R-007", Flag: "warning", Message: "[SK-R-007]-For domestic Slovak transactions, BT-53 Buyer postal code shall be provided.", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party[$supplierCountry = 'NO']
func m39(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && rt.CmpStr(g.g_supplierCountry, "NO", rt.Eq) && func() bool { p358, ok := d.Parent(node); return ok && (ix.Code(p358) == 2) }())
}

func r39(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [NO-R-002] normalize-space(cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) = 'TAX']/cbc:CompanyID) = 'Foretaksregisteret'
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.Filter(ix.Children(c0, 4), func(p359 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p359, 5), func(n360 rt.Node) iter.Seq[rt.Node] { return ix.Children(n360, 6) }))), "TAX", rt.Eq)
	}), func(n361 rt.Node) iter.Seq[rt.Node] { return ix.Children(n361, 7) }))), "Foretaksregisteret", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "NO-R-002", Flag: "warning", Message: "[NO-R-002]-For Norwegian suppliers, most invoice issuers are required to append \"Foretaksregisteret\" to their invoice. \"Dersom selger er aksjeselskap, allmennaksjeselskap eller filial av utenlandsk selskap skal også ordet «Foretaksregisteret» fremgå av salgsdokumentet, jf. foretaksregisterloven § 10-2.\"", Location: d.Location(c0)})
	}
	// [NO-R-001] cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']/substring(cbc:CompanyID, 1, 2)='NO' and matches(cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']/substring(cbc:CompanyID,3), '^[0-9]{9}MVA$')           and u:mod11(substring(cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']/cbc:CompanyID, 3, 9)) or not(cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']/substring(cbc:CompanyID, 1, 2)='NO')
	if !(((rt.AnyStr(rt.Map(rt.Filter(ix.Children(c0, 4), func(p362 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p362, 5), func(n363 rt.Node) iter.Seq[rt.Node] { return ix.Children(n363, 6) }))), "VAT", rt.Eq)
	}), func(m364 rt.Node) string {
		return rt.Substring(d.FirstString(ix.Children(m364, 7)), rt.DecInt(1), true, rt.DecInt(2))
	}), "NO", rt.Eq) && re13.MatchString(rt.FirstStr(rt.Map(rt.Filter(ix.Children(c0, 4), func(p365 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p365, 5), func(n366 rt.Node) iter.Seq[rt.Node] { return ix.Children(n366, 6) }))), "VAT", rt.Eq)
	}), func(m367 rt.Node) string {
		return rt.Substring(d.FirstString(ix.Children(m367, 7)), rt.DecInt(3), false, rt.Dec{})
	})))) && rt.ExtMod11(rt.Substring(d.FirstString(rt.FlatMap(rt.Filter(ix.Children(c0, 4), func(p368 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p368, 5), func(n369 rt.Node) iter.Seq[rt.Node] { return ix.Children(n369, 6) }))), "VAT", rt.Eq)
	}), func(n370 rt.Node) iter.Seq[rt.Node] { return ix.Children(n370, 7) })), rt.DecInt(3), true, rt.DecInt(9)))) || !rt.AnyStr(rt.Map(rt.Filter(ix.Children(c0, 4), func(p371 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p371, 5), func(n372 rt.Node) iter.Seq[rt.Node] { return ix.Children(n372, 6) }))), "VAT", rt.Eq)
	}), func(m373 rt.Node) string {
		return rt.Substring(d.FirstString(ix.Children(m373, 7)), rt.DecInt(1), true, rt.DecInt(2))
	}), "NO", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "NO-R-001", Flag: "fatal", Message: "[NO-R-001]-For Norwegian suppliers, a VAT number MUST be the country code prefix NO followed by a valid Norwegian organization number (nine numbers) followed by the letters MVA.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote[$DKSupplierCountry = 'DK'] | ubl-invoice:Invoice[$DKSupplierCountry = 'DK']
func m40(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && rt.CmpStr(g.p5_DKSupplierCountry, "DK", rt.Eq)) || ((ix.Code(node) == 15) && rt.CmpStr(g.p5_DKSupplierCountry, "DK", rt.Eq))
}

func r40(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DK-R-002] (normalize-space(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID/text()) != '')
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n374 rt.Node) iter.Seq[rt.Node] { return ix.Children(n374, 3) }), func(n375 rt.Node) iter.Seq[rt.Node] { return ix.Children(n375, 60) }), func(n376 rt.Node) iter.Seq[rt.Node] { return ix.Children(n376, 7) }), func(n377 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n377), func(x378 rt.Node) bool { return d.IsText(x378) })
	}))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-002", Flag: "fatal", Message: "[DK-R-002]-Danish suppliers MUST provide legal entity (CVR-number)", Location: d.Location(c0)})
	}
	// [DK-R-014] not(((boolean(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID))           and (normalize-space(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID/@schemeID) != '0184'))       )
	if !(!(rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n379 rt.Node) iter.Seq[rt.Node] { return ix.Children(n379, 3) }), func(n380 rt.Node) iter.Seq[rt.Node] { return ix.Children(n380, 60) }), func(n381 rt.Node) iter.Seq[rt.Node] { return ix.Children(n381, 7) })) && rt.CmpStr(rt.NormalizeSpace(rt.FirstStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n382 rt.Node) iter.Seq[rt.Node] { return ix.Children(n382, 3) }), func(n383 rt.Node) iter.Seq[rt.Node] { return ix.Children(n383, 60) }), func(n384 rt.Node) iter.Seq[rt.Node] { return ix.Children(n384, 7) }), func(n385 rt.Node) iter.Seq[string] { return d.AttrSeq(n385, "", "schemeID") }))), "0184", rt.Ne))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-014", Flag: "fatal", Message: "[DK-R-014]-For Danish Suppliers it is mandatory to specify schemeID as \"0184\" (DK CVR-number) when PartyLegalEntity/CompanyID is used for AccountingSupplierParty", Location: d.Location(c0)})
	}
	// [DK-R-016] not((boolean(/ubl-creditnote:CreditNote) and ($DKCustomerCountry = 'DK'))       and (number(cac:LegalMonetaryTotal/cbc:PayableAmount/text()) < 0)       )
	if !(!((rt.Exists(g.h1()) && rt.CmpStr(g.p5_DKCustomerCountry, "DK", rt.Eq)) && rt.CmpNum(d.FirstDec(rt.FlatMap(rt.FlatMap(ix.Children(c0, 61), func(n386 rt.Node) iter.Seq[rt.Node] { return ix.Children(n386, 47) }), func(n387 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n387), func(x388 rt.Node) bool { return d.IsText(x388) })
	})), rt.DecInt(0), rt.Lt))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-016", Flag: "fatal", Message: "[DK-R-016]-For Danish Suppliers, a Credit note cannot have a negative total (PayableAmount)", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote[$DKSupplierCountry = 'DK' and $DKCustomerCountry = 'DK']/cac:AccountingSupplierParty/cac:Party/cac:PartyIdentification | ubl-creditnote:CreditNote[$DKSupplierCountry = 'DK' and $DKCustomerCountry = 'DK']/cac:AccountingCustomerParty/cac:Party/cac:PartyIdentification | ubl-invoice:Invoice[$DKSupplierCountry = 'DK' and $DKCustomerCountry = 'DK']/cac:AccountingSupplierParty/cac:Party/cac:PartyIdentification | ubl-invoice:Invoice[$DKSupplierCountry = 'DK' and $DKCustomerCountry = 'DK']/cac:AccountingCustomerParty/cac:Party/cac:PartyIdentification
func m41(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 56) && func() bool {
		p389, ok := d.Parent(node)
		return ok && ((ix.Code(p389) == 3) && func() bool {
			p390, ok := d.Parent(p389)
			return ok && ((ix.Code(p390) == 2) && func() bool {
				p391, ok := d.Parent(p390)
				return ok && ((ix.Code(p391) == 14) && (rt.CmpStr(g.p5_DKSupplierCountry, "DK", rt.Eq) && rt.CmpStr(g.p5_DKCustomerCountry, "DK", rt.Eq)))
			}())
		}())
	}()) || ((ix.Code(node) == 56) && func() bool {
		p392, ok := d.Parent(node)
		return ok && ((ix.Code(p392) == 3) && func() bool {
			p393, ok := d.Parent(p392)
			return ok && ((ix.Code(p393) == 12) && func() bool {
				p394, ok := d.Parent(p393)
				return ok && ((ix.Code(p394) == 14) && (rt.CmpStr(g.p5_DKSupplierCountry, "DK", rt.Eq) && rt.CmpStr(g.p5_DKCustomerCountry, "DK", rt.Eq)))
			}())
		}())
	}()) || ((ix.Code(node) == 56) && func() bool {
		p395, ok := d.Parent(node)
		return ok && ((ix.Code(p395) == 3) && func() bool {
			p396, ok := d.Parent(p395)
			return ok && ((ix.Code(p396) == 2) && func() bool {
				p397, ok := d.Parent(p396)
				return ok && ((ix.Code(p397) == 15) && (rt.CmpStr(g.p5_DKSupplierCountry, "DK", rt.Eq) && rt.CmpStr(g.p5_DKCustomerCountry, "DK", rt.Eq)))
			}())
		}())
	}()) || ((ix.Code(node) == 56) && func() bool {
		p398, ok := d.Parent(node)
		return ok && ((ix.Code(p398) == 3) && func() bool {
			p399, ok := d.Parent(p398)
			return ok && ((ix.Code(p399) == 12) && func() bool {
				p400, ok := d.Parent(p399)
				return ok && ((ix.Code(p400) == 15) && (rt.CmpStr(g.p5_DKSupplierCountry, "DK", rt.Eq) && rt.CmpStr(g.p5_DKCustomerCountry, "DK", rt.Eq)))
			}())
		}())
	}())
}

func r41(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DK-R-013] not((boolean(cbc:ID))        and (normalize-space(cbc:ID/@schemeID) = '')       )
	if !(!(rt.Exists(ix.Children(c0, 6)) && rt.CmpStr(rt.NormalizeSpace(rt.FirstStr(rt.FlatMap(ix.Children(c0, 6), func(n401 rt.Node) iter.Seq[string] { return d.AttrSeq(n401, "", "schemeID") }))), "", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-013", Flag: "fatal", Message: "[DK-R-013]-For Danish Suppliers it is mandatory to use schemeID when PartyIdentification/ID is used for AccountingCustomerParty or AccountingSupplierParty", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice[$DKSupplierCountry = 'DK' and $DKCustomerCountry = 'DK']/cac:PaymentMeans
func m42(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 35) && func() bool {
		p402, ok := d.Parent(node)
		return ok && ((ix.Code(p402) == 15) && (rt.CmpStr(g.p5_DKSupplierCountry, "DK", rt.Eq) && rt.CmpStr(g.p5_DKCustomerCountry, "DK", rt.Eq)))
	}())
}

func r42(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DK-R-005] contains(' 1 10 31 42 48 49 50 58 59 93 97 ', concat(' ', cbc:PaymentMeansCode, ' '))
	if !(strings.Contains(" 1 10 31 42 48 49 50 58 59 93 97 ", (" " + d.FirstString(ix.Children(c0, 36)) + " "))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-005", Flag: "fatal", Message: "[DK-R-005]-For Danish suppliers the following Payment means codes are allowed: 1, 10, 31, 42, 48, 49, 50, 58, 59, 93 and 97", Location: d.Location(c0)})
	}
	// [DK-R-006] not(((cbc:PaymentMeansCode = '31') or (cbc:PaymentMeansCode = '42'))       and not((normalize-space(cac:PayeeFinancialAccount/cbc:ID/text()) != '') and (normalize-space(cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch/cbc:ID/text()) != ''))       )
	if !(!((rt.AnyStr(d.Strings(ix.Children(c0, 36)), "31", rt.Eq) || rt.AnyStr(d.Strings(ix.Children(c0, 36)), "42", rt.Eq)) && !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 62), func(n403 rt.Node) iter.Seq[rt.Node] { return ix.Children(n403, 6) }), func(n404 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n404), func(x405 rt.Node) bool { return d.IsText(x405) })
	}))), "", rt.Ne) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 62), func(n406 rt.Node) iter.Seq[rt.Node] { return ix.Children(n406, 63) }), func(n407 rt.Node) iter.Seq[rt.Node] { return ix.Children(n407, 6) }), func(n408 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n408), func(x409 rt.Node) bool { return d.IsText(x409) })
	}))), "", rt.Ne)))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-006", Flag: "fatal", Message: "[DK-R-006]-For Danish suppliers bank account and registration account is mandatory if payment means is 31 or 42", Location: d.Location(c0)})
	}
	// [DK-R-007] not((cbc:PaymentMeansCode = '49')       and not((normalize-space(cac:PaymentMandate/cbc:ID/text()) != '')           and (normalize-space(cac:PaymentMandate/cac:PayerFinancialAccount/cbc:ID/text()) != ''))       )
	if !(!(rt.AnyStr(d.Strings(ix.Children(c0, 36)), "49", rt.Eq) && !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 37), func(n410 rt.Node) iter.Seq[rt.Node] { return ix.Children(n410, 6) }), func(n411 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n411), func(x412 rt.Node) bool { return d.IsText(x412) })
	}))), "", rt.Ne) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 37), func(n413 rt.Node) iter.Seq[rt.Node] { return ix.Children(n413, 64) }), func(n414 rt.Node) iter.Seq[rt.Node] { return ix.Children(n414, 6) }), func(n415 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n415), func(x416 rt.Node) bool { return d.IsText(x416) })
	}))), "", rt.Ne)))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-007", Flag: "fatal", Message: "[DK-R-007]-For Danish suppliers PaymentMandate/ID and PayerFinancialAccount/ID are mandatory when payment means is 49", Location: d.Location(c0)})
	}
	// [DK-R-008] not((cbc:PaymentMeansCode = '50')       and not(((substring(cbc:PaymentID, 1, 3) = '01#')           or (substring(cbc:PaymentID, 1, 3) = '04#')           or (substring(cbc:PaymentID, 1, 3) = '15#'))         and matches(cac:PayeeFinancialAccount/cbc:ID, '^[0-9]{7,8}$')         )       )
	if !(!(rt.AnyStr(d.Strings(ix.Children(c0, 36)), "50", rt.Eq) && !(((rt.CmpStr(rt.Substring(d.FirstString(ix.Children(c0, 65)), rt.DecInt(1), true, rt.DecInt(3)), "01#", rt.Eq) || rt.CmpStr(rt.Substring(d.FirstString(ix.Children(c0, 65)), rt.DecInt(1), true, rt.DecInt(3)), "04#", rt.Eq)) || rt.CmpStr(rt.Substring(d.FirstString(ix.Children(c0, 65)), rt.DecInt(1), true, rt.DecInt(3)), "15#", rt.Eq)) && re14.MatchString(d.FirstString(rt.FlatMap(ix.Children(c0, 62), func(n417 rt.Node) iter.Seq[rt.Node] { return ix.Children(n417, 6) })))))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-008", Flag: "fatal", Message: "[DK-R-008]-For Danish Suppliers PaymentID is mandatory and MUST start with 01#, 04# or 15# (kortartkode), and PayeeFinancialAccount/ID (Giro kontonummer) is mandatory and must be 7 or 8 numerical characters long, when payment means equals 50 (Giro)", Location: d.Location(c0)})
	}
	// [DK-R-009] not((cbc:PaymentMeansCode = '50')       and ((substring(cbc:PaymentID, 1, 3) = '04#')          or (substring(cbc:PaymentID, 1, 3)  = '15#'))       and not(string-length(cbc:PaymentID) = 19)       )
	if !(!((rt.AnyStr(d.Strings(ix.Children(c0, 36)), "50", rt.Eq) && (rt.CmpStr(rt.Substring(d.FirstString(ix.Children(c0, 65)), rt.DecInt(1), true, rt.DecInt(3)), "04#", rt.Eq) || rt.CmpStr(rt.Substring(d.FirstString(ix.Children(c0, 65)), rt.DecInt(1), true, rt.DecInt(3)), "15#", rt.Eq))) && !rt.CmpNum(rt.StringLength(d.FirstString(ix.Children(c0, 65))), rt.DecInt(19), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-009", Flag: "fatal", Message: "[DK-R-009]-For Danish Suppliers if the PaymentID is prefixed with 04# or 15# the 16 digits instruction Id must be added to the PaymentID eg. \"04#1234567890123456\" when Payment means equals 50 (Giro)", Location: d.Location(c0)})
	}
	// [DK-R-010] not((cbc:PaymentMeansCode = '93')       and not(((substring(cbc:PaymentID, 1, 3) = '71#')           or (substring(cbc:PaymentID, 1, 3) = '73#')           or (substring(cbc:PaymentID, 1, 3) = '75#'))         and (string-length(cac:PayeeFinancialAccount/cbc:ID/text()) = 8)         )       )
	if !(!(rt.AnyStr(d.Strings(ix.Children(c0, 36)), "93", rt.Eq) && !(((rt.CmpStr(rt.Substring(d.FirstString(ix.Children(c0, 65)), rt.DecInt(1), true, rt.DecInt(3)), "71#", rt.Eq) || rt.CmpStr(rt.Substring(d.FirstString(ix.Children(c0, 65)), rt.DecInt(1), true, rt.DecInt(3)), "73#", rt.Eq)) || rt.CmpStr(rt.Substring(d.FirstString(ix.Children(c0, 65)), rt.DecInt(1), true, rt.DecInt(3)), "75#", rt.Eq)) && rt.CmpNum(rt.StringLength(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 62), func(n418 rt.Node) iter.Seq[rt.Node] { return ix.Children(n418, 6) }), func(n419 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n419), func(x420 rt.Node) bool { return d.IsText(x420) })
	}))), rt.DecInt(8), rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-010", Flag: "fatal", Message: "[DK-R-010]-For Danish Suppliers using PaymentMeansCode 93, PaymentID is mandatory. The first three characters of the PaymentID MUST be 71#, 73# or 75# (kortartskode), and PayeeFinancialAccount/ID MUST be exactly 8 characters long.", Location: d.Location(c0)})
	}
	// [DK-R-011] not((cbc:PaymentMeansCode = '93')       and ((substring(cbc:PaymentID, 1, 3) = '71#')          or (substring(cbc:PaymentID, 1, 3)  = '75#'))       and not((string-length(cbc:PaymentID) = 18)          or (string-length(cbc:PaymentID) = 19))       )
	if !(!((rt.AnyStr(d.Strings(ix.Children(c0, 36)), "93", rt.Eq) && (rt.CmpStr(rt.Substring(d.FirstString(ix.Children(c0, 65)), rt.DecInt(1), true, rt.DecInt(3)), "71#", rt.Eq) || rt.CmpStr(rt.Substring(d.FirstString(ix.Children(c0, 65)), rt.DecInt(1), true, rt.DecInt(3)), "75#", rt.Eq))) && !(rt.CmpNum(rt.StringLength(d.FirstString(ix.Children(c0, 65))), rt.DecInt(18), rt.Eq) || rt.CmpNum(rt.StringLength(d.FirstString(ix.Children(c0, 65))), rt.DecInt(19), rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-011", Flag: "fatal", Message: "[DK-R-011]-For Danish Suppliers if the PaymentID is prefixed with 71# or 75# the 15-16 digits instruction Id must be added to the PaymentID eg. \"71#1234567890123456\" when payment Method equals 93 (FIK)", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote[$DKSupplierCountry = 'DK' and $DKCustomerCountry = 'DK']/cac:AccountingCustomerParty/cac:Party | ubl-invoice:Invoice[$DKSupplierCountry = 'DK' and $DKCustomerCountry = 'DK']/cac:AccountingCustomerParty/cac:Party
func m43(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p421, ok := d.Parent(node)
		return ok && ((ix.Code(p421) == 12) && func() bool {
			p422, ok := d.Parent(p421)
			return ok && ((ix.Code(p422) == 14) && (rt.CmpStr(g.p5_DKSupplierCountry, "DK", rt.Eq) && rt.CmpStr(g.p5_DKCustomerCountry, "DK", rt.Eq)))
		}())
	}()) || ((ix.Code(node) == 3) && func() bool {
		p423, ok := d.Parent(node)
		return ok && ((ix.Code(p423) == 12) && func() bool {
			p424, ok := d.Parent(p423)
			return ok && ((ix.Code(p424) == 15) && (rt.CmpStr(g.p5_DKSupplierCountry, "DK", rt.Eq) && rt.CmpStr(g.p5_DKCustomerCountry, "DK", rt.Eq)))
		}())
	}())
}

func r43(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DK-R-017] not(((boolean(cac:PartyLegalEntity/cbc:CompanyID)) and (normalize-space(cac:PartyLegalEntity/cbc:CompanyID/@schemeID) != '0184')))
	if !(!(rt.Exists(rt.FlatMap(ix.Children(c0, 60), func(n425 rt.Node) iter.Seq[rt.Node] { return ix.Children(n425, 7) })) && rt.CmpStr(rt.NormalizeSpace(rt.FirstStr(rt.FlatMap(rt.FlatMap(ix.Children(c0, 60), func(n426 rt.Node) iter.Seq[rt.Node] { return ix.Children(n426, 7) }), func(n427 rt.Node) iter.Seq[string] { return d.AttrSeq(n427, "", "schemeID") }))), "0184", rt.Ne))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-017", Flag: "fatal", Message: "[DK-R-017]-For Danish Customers it is mandatory to specify schemeID as \"0184\" (DK CVR-number) when PartyLegalEntity/CompanyID is used for AccountingCustomerParty", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote[$DKSupplierCountry = 'DK' and $DKCustomerCountry = 'DK']/cac:CreditNoteLine | ubl-invoice:Invoice[$DKSupplierCountry = 'DK' and $DKCustomerCountry = 'DK']/cac:InvoiceLine
func m44(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 32) && func() bool {
		p428, ok := d.Parent(node)
		return ok && ((ix.Code(p428) == 14) && (rt.CmpStr(g.p5_DKSupplierCountry, "DK", rt.Eq) && rt.CmpStr(g.p5_DKCustomerCountry, "DK", rt.Eq)))
	}()) || ((ix.Code(node) == 31) && func() bool {
		p429, ok := d.Parent(node)
		return ok && ((ix.Code(p429) == 15) && (rt.CmpStr(g.p5_DKSupplierCountry, "DK", rt.Eq) && rt.CmpStr(g.p5_DKCustomerCountry, "DK", rt.Eq)))
	}())
}

func r44(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DK-R-003] not((cac:Item/cac:CommodityClassification/cbc:ItemClassificationCode/@listID = 'TST')       and not((cac:Item/cac:CommodityClassification/cbc:ItemClassificationCode/@listVersionID = '19.05.01')           or (cac:Item/cac:CommodityClassification/cbc:ItemClassificationCode/@listVersionID = '19.0501')                                or (cac:Item/cac:CommodityClassification/cbc:ItemClassificationCode/@listVersionID = '26.08.01')                                or (cac:Item/cac:CommodityClassification/cbc:ItemClassificationCode/@listVersionID = '26.0801')           )       )
	if !(!(rt.AnyStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 66), func(n430 rt.Node) iter.Seq[rt.Node] { return ix.Children(n430, 67) }), func(n431 rt.Node) iter.Seq[rt.Node] { return ix.Children(n431, 68) }), func(n432 rt.Node) iter.Seq[string] { return d.AttrSeq(n432, "", "listID") }), "TST", rt.Eq) && !(((rt.AnyStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 66), func(n433 rt.Node) iter.Seq[rt.Node] { return ix.Children(n433, 67) }), func(n434 rt.Node) iter.Seq[rt.Node] { return ix.Children(n434, 68) }), func(n435 rt.Node) iter.Seq[string] { return d.AttrSeq(n435, "", "listVersionID") }), "19.05.01", rt.Eq) || rt.AnyStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 66), func(n436 rt.Node) iter.Seq[rt.Node] { return ix.Children(n436, 67) }), func(n437 rt.Node) iter.Seq[rt.Node] { return ix.Children(n437, 68) }), func(n438 rt.Node) iter.Seq[string] { return d.AttrSeq(n438, "", "listVersionID") }), "19.0501", rt.Eq)) || rt.AnyStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 66), func(n439 rt.Node) iter.Seq[rt.Node] { return ix.Children(n439, 67) }), func(n440 rt.Node) iter.Seq[rt.Node] { return ix.Children(n440, 68) }), func(n441 rt.Node) iter.Seq[string] { return d.AttrSeq(n441, "", "listVersionID") }), "26.08.01", rt.Eq)) || rt.AnyStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 66), func(n442 rt.Node) iter.Seq[rt.Node] { return ix.Children(n442, 67) }), func(n443 rt.Node) iter.Seq[rt.Node] { return ix.Children(n443, 68) }), func(n444 rt.Node) iter.Seq[string] { return d.AttrSeq(n444, "", "listVersionID") }), "26.0801", rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-003", Flag: "fatal", Message: "[DK-R-003]-If ItemClassification is provided from Danish suppliers, UNSPSC version 19.05.01 or 26.08.01 MUST be used.", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[$DKSupplierCountry = 'DK' and $DKCustomerCountry = 'DK']
func m45(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && (rt.CmpStr(g.p5_DKSupplierCountry, "DK", rt.Eq) && rt.CmpStr(g.p5_DKCustomerCountry, "DK", rt.Eq)))
}

func r45(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DK-R-004] not((cbc:AllowanceChargeReasonCode = 'ZZZ')       and not(((string-length(normalize-space(cbc:AllowanceChargeReason/text())) = 4)         and (number(cbc:AllowanceChargeReason) >= 0)         and (number(cbc:AllowanceChargeReason) <= 9999)) or         (((cbc:AllowanceChargeReason and contains(cbc:AllowanceChargeReason, '#')                                   and not(starts-with(cbc:AllowanceChargeReason, '#'))                                   and not(ends-with(cbc:AllowanceChargeReason, '#')))) )                                )      )
	if !(!(rt.AnyStr(d.Strings(ix.Children(c0, 69)), "ZZZ", rt.Eq) && !(((rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 70), func(n445 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n445), func(x446 rt.Node) bool { return d.IsText(x446) })
	})))), rt.DecInt(4), rt.Eq) && rt.CmpNum(d.FirstDec(ix.Children(c0, 70)), rt.DecInt(0), rt.Ge)) && rt.CmpNum(d.FirstDec(ix.Children(c0, 70)), rt.DecInt(9999), rt.Le)) || (((rt.Exists(ix.Children(c0, 70)) && strings.Contains(d.FirstString(ix.Children(c0, 70)), "#")) && !strings.HasPrefix(d.FirstString(ix.Children(c0, 70)), "#")) && !strings.HasSuffix(d.FirstString(ix.Children(c0, 70)), "#"))))) {
		*out = append(*out, rt.ValidationError{ID: "DK-R-004", Flag: "fatal", Message: "[DK-R-004]-When specifying non-VAT Taxes for Danish customers, Danish suppliers MUST use the AllowanceChargeReasonCode=\"ZZZ\" and MUST be specified in AllowanceChargeReason; Either as the 4-digit Tax category or must include a #, but the # is not allowed as first and last character", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party[$supplierCountry = 'IT']/cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) != 'VAT']
func m46(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(node, 5), func(n447 rt.Node) iter.Seq[rt.Node] { return ix.Children(n447, 6) }))), "VAT", rt.Ne) && func() bool {
		p448, ok := d.Parent(node)
		return ok && ((ix.Code(p448) == 3) && rt.CmpStr(g.g_supplierCountry, "IT", rt.Eq) && func() bool { p449, ok := d.Parent(p448); return ok && (ix.Code(p449) == 2) }())
	}())
}

func r46(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [IT-R-001] matches(normalize-space(cbc:CompanyID),'^[A-Z0-9]{11,16}$')
	if !(re15.MatchString(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 7))))) {
		*out = append(*out, rt.ValidationError{ID: "IT-R-001", Flag: "fatal", Message: "[IT-R-001]-BT-32 (Seller tax registration identifier) - For Italian suppliers BT-32 minimum length 11 and maximum length shall be 16. Per i fornitori italiani il BT-32 deve avere una lunghezza tra 11 e 16 caratteri", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party[$supplierCountry = 'IT']
func m47(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && rt.CmpStr(g.g_supplierCountry, "IT", rt.Eq) && func() bool { p450, ok := d.Parent(node); return ok && (ix.Code(p450) == 2) }())
}

func r47(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [IT-R-002] cac:PostalAddress/cbc:StreetName
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 9), func(n451 rt.Node) iter.Seq[rt.Node] { return ix.Children(n451, 57) }))) {
		*out = append(*out, rt.ValidationError{ID: "IT-R-002", Flag: "fatal", Message: "[IT-R-002]-BT-35 (Seller address line 1) - Italian suppliers MUST provide the postal address line 1 - I fornitori italiani devono indicare l'indirizzo postale.", Location: d.Location(c0)})
	}
	// [IT-R-003] cac:PostalAddress/cbc:CityName
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 9), func(n452 rt.Node) iter.Seq[rt.Node] { return ix.Children(n452, 58) }))) {
		*out = append(*out, rt.ValidationError{ID: "IT-R-003", Flag: "fatal", Message: "[IT-R-003]-BT-37 (Seller city) - Italian suppliers MUST provide the postal address city - I fornitori italiani devono indicare la città di residenza.", Location: d.Location(c0)})
	}
	// [IT-R-004] cac:PostalAddress/cbc:PostalZone
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 9), func(n453 rt.Node) iter.Seq[rt.Node] { return ix.Children(n453, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "IT-R-004", Flag: "fatal", Message: "[IT-R-004]-BT-38 (Seller post code) - Italian suppliers MUST provide the postal address post code - I fornitori italiani devono indicare il CAP di residenza.", Location: d.Location(c0)})
	}
}

// contexte : //cac:AccountingSupplierParty/cac:Party[cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'SE' and cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 1, 2) = 'SE']
func m48(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(node, 9), func(n454 rt.Node) iter.Seq[rt.Node] { return ix.Children(n454, 10) }), func(n455 rt.Node) iter.Seq[rt.Node] { return ix.Children(n455, 11) })), "SE", rt.Eq) && rt.AnyStr(rt.Map(rt.Filter(ix.Children(node, 4), func(p456 rt.Node) bool {
		return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p456, 5), func(n457 rt.Node) iter.Seq[rt.Node] { return ix.Children(n457, 6) })), "VAT", rt.Eq)
	}), func(m458 rt.Node) string {
		return rt.Substring(d.FirstString(ix.Children(m458, 7)), rt.DecInt(1), true, rt.DecInt(2))
	}), "SE", rt.Eq)) && func() bool { p459, ok := d.Parent(node); return ok && (ix.Code(p459) == 2) }())
}

func r48(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [SE-R-001] string-length(normalize-space(cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/cbc:CompanyID)) = 14
	if !(rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.Filter(ix.Children(c0, 4), func(p460 rt.Node) bool {
		return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p460, 5), func(n461 rt.Node) iter.Seq[rt.Node] { return ix.Children(n461, 6) })), "VAT", rt.Eq)
	}), func(n462 rt.Node) iter.Seq[rt.Node] { return ix.Children(n462, 7) })))), rt.DecInt(14), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-001", Flag: "fatal", Message: "[SE-R-001]-For Swedish suppliers, Swedish VAT-numbers must consist of 14 characters.", Location: d.Location(c0)})
	}
	// [SE-R-002] string(number(substring(cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/cbc:CompanyID, 3, 12))) != 'NaN'
	if !(rt.CmpStr(rt.NumToStrNaN(rt.ParseDec(rt.Substring(d.FirstString(rt.FlatMap(rt.Filter(ix.Children(c0, 4), func(p463 rt.Node) bool {
		return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p463, 5), func(n464 rt.Node) iter.Seq[rt.Node] { return ix.Children(n464, 6) })), "VAT", rt.Eq)
	}), func(n465 rt.Node) iter.Seq[rt.Node] { return ix.Children(n465, 7) })), rt.DecInt(3), true, rt.DecInt(12)))), "NaN", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-002", Flag: "fatal", Message: "[SE-R-002]-For Swedish suppliers, the Swedish VAT-numbers must have the trailing 12 characters in numeric form", Location: d.Location(c0)})
	}
}

// contexte : //cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity[../cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'SE' and cbc:CompanyID]
func m49(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 60) && (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(node), func(n466 rt.Node) iter.Seq[rt.Node] { return ix.Children(n466, 9) }), func(n467 rt.Node) iter.Seq[rt.Node] { return ix.Children(n467, 10) }), func(n468 rt.Node) iter.Seq[rt.Node] { return ix.Children(n468, 11) })), "SE", rt.Eq) && rt.Exists(ix.Children(node, 7))) && func() bool {
		p469, ok := d.Parent(node)
		return ok && ((ix.Code(p469) == 3) && func() bool { p470, ok := d.Parent(p469); return ok && (ix.Code(p470) == 2) }())
	}())
}

func r49(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [SE-R-003] string(number(cbc:CompanyID)) != 'NaN'
	if !(rt.CmpStr(rt.NumToStrNaN(d.FirstDec(ix.Children(c0, 7))), "NaN", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-003", Flag: "fatal", Message: "[SE-R-003]-Swedish organisation numbers SHOULD be numeric.", Location: d.Location(c0)})
	}
	// [SE-R-004] string-length(normalize-space(cbc:CompanyID)) = 10
	if !(rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 7)))), rt.DecInt(10), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-004", Flag: "fatal", Message: "[SE-R-004]-Swedish organisation numbers consist of 10 characters.", Location: d.Location(c0)})
	}
	// [SE-R-013] u:checkSEOrgnr(normalize-space(cbc:CompanyID))
	if !(rt.ExtCheckSEOrgnr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 7))))) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-013", Flag: "fatal", Message: "[SE-R-013]-The last digit of a Swedish organization number must be valid according to the Luhn algorithm.", Location: d.Location(c0)})
	}
}

// contexte : //cac:AccountingSupplierParty/cac:Party[cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'SE' and exists(cac:PartyLegalEntity/cbc:CompanyID)]/cac:PartyTaxScheme[normalize-space(upper-case(cac:TaxScheme/cbc:ID)) != 'VAT']/cbc:CompanyID
func m50(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 7) && func() bool {
		p471, ok := d.Parent(node)
		return ok && ((ix.Code(p471) == 4) && rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(rt.FlatMap(ix.Children(p471, 5), func(n472 rt.Node) iter.Seq[rt.Node] { return ix.Children(n472, 6) })))), "VAT", rt.Ne) && func() bool {
			p473, ok := d.Parent(p471)
			return ok && ((ix.Code(p473) == 3) && (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p473, 9), func(n474 rt.Node) iter.Seq[rt.Node] { return ix.Children(n474, 10) }), func(n475 rt.Node) iter.Seq[rt.Node] { return ix.Children(n475, 11) })), "SE", rt.Eq) && rt.Exists(rt.FlatMap(ix.Children(p473, 60), func(n476 rt.Node) iter.Seq[rt.Node] { return ix.Children(n476, 7) }))) && func() bool { p477, ok := d.Parent(p473); return ok && (ix.Code(p477) == 2) }())
		}())
	}())
}

func r50(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [SE-R-005] normalize-space(upper-case(.)) = 'GODKÄND FÖR F-SKATT'
	if !(rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.StringValue(c0))), "GODKÄND FÖR F-SKATT", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-005", Flag: "fatal", Message: "[SE-R-005]-For Swedish suppliers, when using Seller tax registration identifier, 'Godkänd för F-skatt' must be stated", Location: d.Location(c0)})
	}
}

// contexte : //cac:TaxCategory[//cac:AccountingSupplierParty/cac:Party[cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'SE' and cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 1, 2) = 'SE'] and //cac:AccountingCustomerParty/cac:Party[cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'SE'] and cbc:ID = 'S'] | //cac:ClassifiedTaxCategory[//cac:AccountingSupplierParty/cac:Party[cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'SE' and cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 1, 2) = 'SE'] and //cac:AccountingCustomerParty/cac:Party[cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'SE'] and cbc:ID = 'S']
func m51(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && ((rt.Exists(g.h2()) && rt.Exists(g.h3())) && rt.AnyStr(d.Strings(ix.Children(node, 6)), "S", rt.Eq))) || ((ix.Code(node) == 72) && ((rt.Exists(g.h4()) && rt.Exists(g.h5())) && rt.AnyStr(d.Strings(ix.Children(node, 6)), "S", rt.Eq)))
}

func r51(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [SE-R-006] number(cbc:Percent) = 25 or number(cbc:Percent) = 12 or number(cbc:Percent) = 6
	if !((rt.CmpNum(d.FirstDec(ix.Children(c0, 73)), rt.DecInt(25), rt.Eq) || rt.CmpNum(d.FirstDec(ix.Children(c0, 73)), rt.DecInt(12), rt.Eq)) || rt.CmpNum(d.FirstDec(ix.Children(c0, 73)), rt.DecInt(6), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-006", Flag: "fatal", Message: "[SE-R-006]-For Swedish suppliers invoicing Swedish buyers, only standard VAT rate of 6, 12 or 25 are used", Location: d.Location(c0)})
	}
}

// contexte : //cac:PaymentMeans[//cac:AccountingSupplierParty/cac:Party[cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'SE'] and normalize-space(cbc:PaymentMeansCode) = '30' and normalize-space(cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch/cbc:ID) = 'SE:PLUSGIRO']/cac:PayeeFinancialAccount/cbc:ID
func m52(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool {
		p500, ok := d.Parent(node)
		return ok && ((ix.Code(p500) == 62) && func() bool {
			p501, ok := d.Parent(p500)
			return ok && ((ix.Code(p501) == 35) && ((rt.Exists(g.h6()) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p501, 36))), "30", rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p501, 62), func(n506 rt.Node) iter.Seq[rt.Node] { return ix.Children(n506, 63) }), func(n507 rt.Node) iter.Seq[rt.Node] { return ix.Children(n507, 6) }))), "SE:PLUSGIRO", rt.Eq)))
		}())
	}())
}

func r52(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [SE-R-007] string(number(normalize-space(.))) != 'NaN'
	if !(rt.CmpStr(rt.NumToStrNaN(rt.ParseDec(rt.NormalizeSpace(d.StringValue(c0)))), "NaN", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-007", Flag: "warning", Message: "[SE-R-007]-For Swedish suppliers using Plusgiro, the Account ID SHOULD be numeric", Location: d.Location(c0)})
	}
	// [SE-R-010] string-length(normalize-space(.)) >= 2 and string-length(normalize-space(.)) <= 8
	if !(rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.StringValue(c0))), rt.DecInt(2), rt.Ge) && rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.StringValue(c0))), rt.DecInt(8), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-010", Flag: "warning", Message: "[SE-R-010]-For Swedish suppliers using Plusgiro, the Account ID SHOULD have 2-8 characters", Location: d.Location(c0)})
	}
}

// contexte : //cac:PaymentMeans[//cac:AccountingSupplierParty/cac:Party[cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'SE'] and normalize-space(cbc:PaymentMeansCode) = '30' and normalize-space(cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch/cbc:ID) = 'SE:BANKGIRO']/cac:PayeeFinancialAccount/cbc:ID
func m53(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool {
		p508, ok := d.Parent(node)
		return ok && ((ix.Code(p508) == 62) && func() bool {
			p509, ok := d.Parent(p508)
			return ok && ((ix.Code(p509) == 35) && ((rt.Exists(g.h7()) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p509, 36))), "30", rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p509, 62), func(n514 rt.Node) iter.Seq[rt.Node] { return ix.Children(n514, 63) }), func(n515 rt.Node) iter.Seq[rt.Node] { return ix.Children(n515, 6) }))), "SE:BANKGIRO", rt.Eq)))
		}())
	}())
}

func r53(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [SE-R-008] string(number(normalize-space(.))) != 'NaN'
	if !(rt.CmpStr(rt.NumToStrNaN(rt.ParseDec(rt.NormalizeSpace(d.StringValue(c0)))), "NaN", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-008", Flag: "warning", Message: "[SE-R-008]-For Swedish suppliers using Bankgiro, the Account ID SHOULD be numeric", Location: d.Location(c0)})
	}
	// [SE-R-009] string-length(normalize-space(.)) = 7 or string-length(normalize-space(.)) = 8
	if !(rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.StringValue(c0))), rt.DecInt(7), rt.Eq) || rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.StringValue(c0))), rt.DecInt(8), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-009", Flag: "warning", Message: "[SE-R-009]-For Swedish suppliers using Bankgiro, the Account ID SHOULD have 7-8 characters", Location: d.Location(c0)})
	}
}

// contexte : //cac:PaymentMeans[//cac:AccountingSupplierParty/cac:Party[cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'SE'] and (cbc:PaymentMeansCode = normalize-space('50') or cbc:PaymentMeansCode = normalize-space('56'))]
func m54(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 35) && (rt.Exists(g.h8()) && (rt.AnyStr(d.Strings(ix.Children(node, 36)), rt.NormalizeSpace("50"), rt.Eq) || rt.AnyStr(d.Strings(ix.Children(node, 36)), rt.NormalizeSpace("56"), rt.Eq))))
}

func r54(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [SE-R-011] false()
	if !(false) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-011", Flag: "warning", Message: "[SE-R-011]-For Swedish suppliers using Swedish Bankgiro or Plusgiro, the proper way to indicate this is to use Code 30 for PaymentMeans and FinancialInstitutionBranch ID with code SE:BANKGIRO or SE:PLUSGIRO", Location: d.Location(c0)})
	}
}

// contexte : //cac:PaymentMeans[//cac:AccountingSupplierParty/cac:Party[cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'SE']  and //cac:AccountingCustomerParty/cac:Party[cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'SE'] and (cbc:PaymentMeansCode = normalize-space('31'))]
func m55(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 35) && ((rt.Exists(g.h9()) && rt.Exists(g.h10())) && rt.AnyStr(d.Strings(ix.Children(node, 36)), rt.NormalizeSpace("31"), rt.Eq)))
}

func r55(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [SE-R-012] false()
	if !(false) {
		*out = append(*out, rt.ValidationError{ID: "SE-R-012", Flag: "warning", Message: "[SE-R-012]-For domestic transactions between Swedish trading partners, credit transfer SHOULD be indicated by PaymentMeansCode=\"30\"", Location: d.Location(c0)})
	}
}

// contexte : /ubl-invoice:Invoice/cbc:ID[$isGreekSender] | /ubl-creditnote:CreditNote/cbc:ID[$isGreekSender]
func m56(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && g.g_isGreekSender && func() bool {
		p528, ok := d.Parent(node)
		return ok && ((ix.Code(p528) == 15) && func() bool { p529, ok := d.Parent(p528); return ok && (p529 == 0) }())
	}()) || ((ix.Code(node) == 6) && g.g_isGreekSender && func() bool {
		p530, ok := d.Parent(node)
		return ok && ((ix.Code(p530) == 14) && func() bool { p531, ok := d.Parent(p530); return ok && (p531 == 0) }())
	}())
}

func r56(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $IdSegments := tokenize(.,'\|')
	v_IdSegments := rt.Tokenize(d.StringValue(c0), re16)
	_ = v_IdSegments
	// $tokenizedIdDate := tokenize($IdSegments[2],'/')
	v_tokenizedIdDate := rt.Tokenize(rt.FirstStr(rt.Nth(v_IdSegments, 1)), re17)
	_ = v_tokenizedIdDate
	// [GR-R-001-1] count($IdSegments) = 6
	if !(rt.CmpNum(rt.Count(v_IdSegments), rt.DecInt(6), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-001-1", Flag: "fatal", Message: "[GR-R-001-1]- When the Supplier is Greek, the Invoice Id MUST consist of 6 segments", Location: d.Location(c0)})
	}
	// [GR-R-001-2] string-length(normalize-space($IdSegments[1])) = 9                                  and u:TinVerification($IdSegments[1])                                  and ($IdSegments[1] = /*/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 3, 9)                                  or $IdSegments[1] = /*/cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/cbc:ID = 'VAT']/substring(cbc:CompanyID, 3, 9) )
	if !((rt.CmpNum(rt.StringLength(rt.NormalizeSpace(rt.FirstStr(rt.Nth(v_IdSegments, 0)))), rt.DecInt(9), rt.Eq) && rt.ExtTinVerification(rt.FirstStr(rt.Nth(v_IdSegments, 0)))) && (rt.AnyStr2(rt.Nth(v_IdSegments, 0), g.h11(), rt.Eq) || rt.AnyStr2(rt.Nth(v_IdSegments, 0), g.h12(), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-001-2", Flag: "fatal", Message: "[GR-R-001-2]-When the Supplier is Greek, the Invoice Id first segment must be a valid TIN Number and match either the Supplier's or the Tax Representative's Tin Number", Location: d.Location(c0)})
	}
	// [GR-R-001-3] string-length(normalize-space($IdSegments[2]))>0                                  and matches($IdSegments[2],$dateRegExp)                                  and ($tokenizedIdDate[1] = $tokenizedUblIssueDate[3]                                    and $tokenizedIdDate[2] = $tokenizedUblIssueDate[2]                                    and $tokenizedIdDate[3] = $tokenizedUblIssueDate[1])
	if !((rt.CmpNum(rt.StringLength(rt.NormalizeSpace(rt.FirstStr(rt.Nth(v_IdSegments, 1)))), rt.DecInt(0), rt.Gt) && re18.MatchString(rt.FirstStr(rt.Nth(v_IdSegments, 1)))) && ((rt.AnyStr2(rt.Nth(v_tokenizedIdDate, 0), rt.Nth(rt.SliceSeq(g.p8_tokenizedUblIssueDate), 2), rt.Eq) && rt.AnyStr2(rt.Nth(v_tokenizedIdDate, 1), rt.Nth(rt.SliceSeq(g.p8_tokenizedUblIssueDate), 1), rt.Eq)) && rt.AnyStr2(rt.Nth(v_tokenizedIdDate, 2), rt.Nth(rt.SliceSeq(g.p8_tokenizedUblIssueDate), 0), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-001-3", Flag: "fatal", Message: "[GR-R-001-3]-When the Supplier is Greek, the Invoice Id second segment must be a valid Date that matches the invoice Issue Date", Location: d.Location(c0)})
	}
	// [GR-R-001-4] string-length(normalize-space($IdSegments[3]))>0 and string(number($IdSegments[3])) != 'NaN' and xs:integer($IdSegments[3]) >= 0
	if !((rt.CmpNum(rt.StringLength(rt.NormalizeSpace(rt.FirstStr(rt.Nth(v_IdSegments, 2)))), rt.DecInt(0), rt.Gt) && rt.CmpStr(rt.NumToStrNaN(rt.ParseDec(rt.FirstStr(rt.Nth(v_IdSegments, 2)))), "NaN", rt.Ne)) && rt.CmpNum(rt.ParseInt(rt.FirstStr(rt.Nth(v_IdSegments, 2))), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-001-4", Flag: "fatal", Message: "[GR-R-001-4]-When Supplier is Greek, the Invoice Id third segment must be a positive integer", Location: d.Location(c0)})
	}
	// [GR-R-001-6] string-length($IdSegments[5]) > 0
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(rt.Nth(v_IdSegments, 4))), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-001-6", Flag: "fatal", Message: "[GR-R-001-6]-When Supplier is Greek, the Invoice Id fifth segment must not be empty", Location: d.Location(c0)})
	}
	// [GR-R-001-7] string-length($IdSegments[6]) > 0
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(rt.Nth(v_IdSegments, 5))), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-001-7", Flag: "fatal", Message: "[GR-R-001-7]-When Supplier is Greek, the Invoice Id sixth segment must not be empty", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty[$isGreekSender]/cac:Party
func m57(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool { p545, ok := d.Parent(node); return ok && ((ix.Code(p545) == 2) && g.g_isGreekSender) }())
}

func r57(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [GR-R-002] string-length(./cac:PartyName/cbc:Name)>0
	if !(rt.CmpNum(rt.StringLength(d.FirstString(rt.FlatMap(ix.Children(c0, 74), func(n546 rt.Node) iter.Seq[rt.Node] { return ix.Children(n546, 75) }))), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-002", Flag: "fatal", Message: "[GR-R-002]-Greek Suppliers must provide their full name as they are registered in the Greek Business Registry (G.E.MH.) as a legal entity or in the Tax Registry as a natural person", Location: d.Location(c0)})
	}
	// [GR-S-011] count(cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']/cbc:CompanyID)=1 and                             substring(cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']/cbc:CompanyID,1,2) = 'EL' and                             u:TinVerification(substring(cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']/cbc:CompanyID,3))
	if !((rt.CmpNum(rt.Count(rt.FlatMap(rt.Filter(ix.Children(c0, 4), func(p547 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p547, 5), func(n548 rt.Node) iter.Seq[rt.Node] { return ix.Children(n548, 6) }))), "VAT", rt.Eq)
	}), func(n549 rt.Node) iter.Seq[rt.Node] { return ix.Children(n549, 7) })), rt.DecInt(1), rt.Eq) && rt.CmpStr(rt.Substring(d.FirstString(rt.FlatMap(rt.Filter(ix.Children(c0, 4), func(p550 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p550, 5), func(n551 rt.Node) iter.Seq[rt.Node] { return ix.Children(n551, 6) }))), "VAT", rt.Eq)
	}), func(n552 rt.Node) iter.Seq[rt.Node] { return ix.Children(n552, 7) })), rt.DecInt(1), true, rt.DecInt(2)), "EL", rt.Eq)) && rt.ExtTinVerification(rt.Substring(d.FirstString(rt.FlatMap(rt.Filter(ix.Children(c0, 4), func(p553 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p553, 5), func(n554 rt.Node) iter.Seq[rt.Node] { return ix.Children(n554, 6) }))), "VAT", rt.Eq)
	}), func(n555 rt.Node) iter.Seq[rt.Node] { return ix.Children(n555, 7) })), rt.DecInt(3), false, rt.Dec{}))) {
		*out = append(*out, rt.ValidationError{ID: "GR-S-011", Flag: "warning", Message: "[GR-S-011]-Greek suppliers SHOULD provide their Seller Tax Registration Number, prefixed by the country code", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty[$isGreekSender]/cac:Party/cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']/cbc:CompanyID
func m58(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 7) && func() bool {
		p556, ok := d.Parent(node)
		return ok && ((ix.Code(p556) == 4) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p556, 5), func(n557 rt.Node) iter.Seq[rt.Node] { return ix.Children(n557, 6) }))), "VAT", rt.Eq) && func() bool {
			p558, ok := d.Parent(p556)
			return ok && ((ix.Code(p558) == 3) && func() bool { p559, ok := d.Parent(p558); return ok && ((ix.Code(p559) == 2) && g.g_isGreekSender) }())
		}())
	}())
}

func r58(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [GR-R-003] substring(.,1,2) = 'EL' and u:TinVerification(substring(.,3))
	if !(rt.CmpStr(rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(2)), "EL", rt.Eq) && rt.ExtTinVerification(rt.Substring(d.StringValue(c0), rt.DecInt(3), false, rt.Dec{}))) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-003", Flag: "fatal", Message: "[GR-R-003]-For the Greek Suppliers, the VAT must start with 'EL' and must be a valid TIN number", Location: d.Location(c0)})
	}
}

// contexte : /ubl-invoice:Invoice[$isGreekSender and ( /*/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'GR')] | /ubl-creditnote:CreditNote[$isGreekSender and ( /*/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'GR')]
func m59(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && (g.g_isGreekSender && rt.AnyStr(d.Strings(g.h13()), "GR", rt.Eq)) && func() bool { p566, ok := d.Parent(node); return ok && (p566 == 0) }()) || ((ix.Code(node) == 14) && (g.g_isGreekSender && rt.AnyStr(d.Strings(g.h14()), "GR", rt.Eq)) && func() bool { p573, ok := d.Parent(node); return ok && (p573 == 0) }())
}

func r59(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [GR-R-004-1] count(cac:AdditionalDocumentReference[cbc:DocumentDescription = '##M.AR.K##'])=1
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 17), func(p574 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p574, 76)), "##M.AR.K##", rt.Eq) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-004-1", Flag: "fatal", Message: "[GR-R-004-1]- When Supplier is Greek, there must be one MARK Number", Location: d.Location(c0)})
	}
	// [GR-S-008-1] count(cac:AdditionalDocumentReference[cbc:DocumentDescription = '##INVOICE|URL##'])=1
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 17), func(p575 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p575, 76)), "##INVOICE|URL##", rt.Eq) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "GR-S-008-1", Flag: "warning", Message: "[GR-S-008-1]-When Supplier is Greek, there SHOULD be one invoice url", Location: d.Location(c0)})
	}
	// [GR-R-008-2] (count(cac:AdditionalDocumentReference[cbc:DocumentDescription = '##INVOICE|URL##']) = 0 ) or (count(cac:AdditionalDocumentReference[cbc:DocumentDescription = '##INVOICE|URL##']) = 1 )
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 17), func(p576 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p576, 76)), "##INVOICE|URL##", rt.Eq) })), rt.DecInt(0), rt.Eq) || rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 17), func(p577 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p577, 76)), "##INVOICE|URL##", rt.Eq) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-008-2", Flag: "fatal", Message: "[GR-R-008-2]-When Supplier is Greek, there MUST be no more than one invoice url", Location: d.Location(c0)})
	}
}

// contexte : cac:AdditionalDocumentReference[$isGreekSender and ( /*/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:IdentificationCode = 'GR') and cbc:DocumentDescription = '##M.AR.K##']/cbc:ID
func m60(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool {
		p578, ok := d.Parent(node)
		return ok && ((ix.Code(p578) == 17) && ((g.g_isGreekSender && rt.AnyStr(d.Strings(g.h15()), "GR", rt.Eq)) && rt.AnyStr(d.Strings(ix.Children(p578, 76)), "##M.AR.K##", rt.Eq)))
	}())
}

func r60(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [GR-R-004-2] matches(.,'^[1-9]([0-9]*)')
	if !(re19.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-004-2", Flag: "fatal", Message: "[GR-R-004-2]-When Supplier is Greek, the MARK Number must be a positive integer", Location: d.Location(c0)})
	}
}

// contexte : cac:AdditionalDocumentReference[$isGreekSender and cbc:DocumentDescription = '##INVOICE|URL##']
func m61(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 17) && (g.g_isGreekSender && rt.AnyStr(d.Strings(ix.Children(node, 76)), "##INVOICE|URL##", rt.Eq)))
}

func r61(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [GR-R-008-3] string-length(normalize-space(cac:Attachment/cac:ExternalReference/cbc:URI))>0
	if !(rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 77), func(n585 rt.Node) iter.Seq[rt.Node] { return ix.Children(n585, 78) }), func(n586 rt.Node) iter.Seq[rt.Node] { return ix.Children(n586, 79) })))), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-008-3", Flag: "fatal", Message: "[GR-R-008-3]-When Supplier is Greek and the INVOICE URL Document reference exists, the External Reference URI MUST be present", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingCustomerParty[$isGreekSender]/cac:Party
func m62(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool { p587, ok := d.Parent(node); return ok && ((ix.Code(p587) == 12) && g.g_isGreekSender) }())
}

func r62(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [GR-R-005] string-length(./cac:PartyName/cbc:Name)>0
	if !(rt.CmpNum(rt.StringLength(d.FirstString(rt.FlatMap(ix.Children(c0, 74), func(n588 rt.Node) iter.Seq[rt.Node] { return ix.Children(n588, 75) }))), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-005", Flag: "fatal", Message: "[GR-R-005]-Greek Suppliers must provide the full name of the buyer", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party[$accountingSupplierCountry='GR' or $accountingSupplierCountry='EL']/cbc:EndpointID
func m63(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && func() bool {
		p589, ok := d.Parent(node)
		return ok && ((ix.Code(p589) == 3) && (rt.CmpStr(g.g_accountingSupplierCountry, "GR", rt.Eq) || rt.CmpStr(g.g_accountingSupplierCountry, "EL", rt.Eq)) && func() bool { p590, ok := d.Parent(p589); return ok && (ix.Code(p590) == 2) }())
	}())
}

func r63(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [GR-R-009] ./@schemeID='9933' and u:TinVerification(.)
	if !(rt.AnyStr(d.AttrSeq(c0, "", "schemeID"), "9933", rt.Eq) && rt.ExtTinVerification(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-009", Flag: "fatal", Message: "[GR-R-009]-Greek suppliers that send an invoice through the PEPPOL network must use a correct TIN number as an electronic address according to PEPPOL Electronic Address Identifier scheme (schemeID 9933).", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingCustomerParty[$isGreekSenderandReceiver]/cac:Party
func m64(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p591, ok := d.Parent(node)
		return ok && ((ix.Code(p591) == 12) && g.g_isGreekSenderandReceiver)
	}())
}

func r64(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [GR-R-006] count(cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']/cbc:CompanyID)=1 and                             substring(cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']/cbc:CompanyID,1,2) = 'EL' and                             u:TinVerification(substring(cac:PartyTaxScheme[normalize-space(cac:TaxScheme/cbc:ID) = 'VAT']/cbc:CompanyID,3))
	if !((rt.CmpNum(rt.Count(rt.FlatMap(rt.Filter(ix.Children(c0, 4), func(p592 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p592, 5), func(n593 rt.Node) iter.Seq[rt.Node] { return ix.Children(n593, 6) }))), "VAT", rt.Eq)
	}), func(n594 rt.Node) iter.Seq[rt.Node] { return ix.Children(n594, 7) })), rt.DecInt(1), rt.Eq) && rt.CmpStr(rt.Substring(d.FirstString(rt.FlatMap(rt.Filter(ix.Children(c0, 4), func(p595 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p595, 5), func(n596 rt.Node) iter.Seq[rt.Node] { return ix.Children(n596, 6) }))), "VAT", rt.Eq)
	}), func(n597 rt.Node) iter.Seq[rt.Node] { return ix.Children(n597, 7) })), rt.DecInt(1), true, rt.DecInt(2)), "EL", rt.Eq)) && rt.ExtTinVerification(rt.Substring(d.FirstString(rt.FlatMap(rt.Filter(ix.Children(c0, 4), func(p598 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p598, 5), func(n599 rt.Node) iter.Seq[rt.Node] { return ix.Children(n599, 6) }))), "VAT", rt.Eq)
	}), func(n600 rt.Node) iter.Seq[rt.Node] { return ix.Children(n600, 7) })), rt.DecInt(3), false, rt.Dec{}))) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-006", Flag: "fatal", Message: "[GR-R-006]-Greek Suppliers must provide the VAT number of the buyer, if the buyer is Greek", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingCustomerParty[$isGreekSenderandReceiver]/cac:Party/cbc:EndpointID
func m65(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && func() bool {
		p601, ok := d.Parent(node)
		return ok && ((ix.Code(p601) == 3) && func() bool {
			p602, ok := d.Parent(p601)
			return ok && ((ix.Code(p602) == 12) && g.g_isGreekSenderandReceiver)
		}())
	}())
}

func r65(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [GR-R-010] ./@schemeID='9933' and u:TinVerification(.)
	if !(rt.AnyStr(d.AttrSeq(c0, "", "schemeID"), "9933", rt.Eq) && rt.ExtTinVerification(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "GR-R-010", Flag: "fatal", Message: "[GR-R-010]-Greek Suppliers that send an invoice through the PEPPOL network to a greek buyer must use a correct TIN number as an electronic address according to PEPPOL Electronic Address Identifier scheme (SchemeID 9933)", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote[$SupplierCountry = 'IS'] | ubl-invoice:Invoice[$SupplierCountry = 'IS']
func m66(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && rt.CmpStr(g.p10_SupplierCountry, "IS", rt.Eq)) || ((ix.Code(node) == 15) && rt.CmpStr(g.p10_SupplierCountry, "IS", rt.Eq))
}

func r66(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [IS-R-001] ( ( not(contains(normalize-space(cbc:InvoiceTypeCode),' ')) and contains( ' 380 381 ',concat(' ',normalize-space(cbc:InvoiceTypeCode),' ') ) ) ) or ( ( not(contains(normalize-space(cbc:CreditNoteTypeCode),' ')) and contains( ' 380 381 ',concat(' ',normalize-space(cbc:CreditNoteTypeCode),' ') ) ) )
	if !((!strings.Contains(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 80))), " ") && strings.Contains(" 380 381 ", (" "+rt.NormalizeSpace(d.FirstString(ix.Children(c0, 80)))+" "))) || (!strings.Contains(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 81))), " ") && strings.Contains(" 380 381 ", (" "+rt.NormalizeSpace(d.FirstString(ix.Children(c0, 81)))+" ")))) {
		*out = append(*out, rt.ValidationError{ID: "IS-R-001", Flag: "warning", Message: "[IS-R-001]-If seller is icelandic then invoice type SHOULD be 380 or 381 — Ef seljandi er íslenskur þá ætti gerð reiknings (BT-3) að vera sölureikningur (380) eða kreditreikningur (381).", Location: d.Location(c0)})
	}
	// [IS-R-002] exists(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID) and cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID/@schemeID = '0196'
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n603 rt.Node) iter.Seq[rt.Node] { return ix.Children(n603, 3) }), func(n604 rt.Node) iter.Seq[rt.Node] { return ix.Children(n604, 60) }), func(n605 rt.Node) iter.Seq[rt.Node] { return ix.Children(n605, 7) })) && rt.AnyStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n606 rt.Node) iter.Seq[rt.Node] { return ix.Children(n606, 3) }), func(n607 rt.Node) iter.Seq[rt.Node] { return ix.Children(n607, 60) }), func(n608 rt.Node) iter.Seq[rt.Node] { return ix.Children(n608, 7) }), func(n609 rt.Node) iter.Seq[string] { return d.AttrSeq(n609, "", "schemeID") }), "0196", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "IS-R-002", Flag: "fatal", Message: "[IS-R-002]-If seller is icelandic then it shall contain sellers legal id — Ef seljandi er íslenskur þá skal reikningur innihalda íslenska kennitölu seljanda (BT-30).", Location: d.Location(c0)})
	}
	// [IS-R-003] exists(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:StreetName) and exists(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:PostalZone)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n610 rt.Node) iter.Seq[rt.Node] { return ix.Children(n610, 3) }), func(n611 rt.Node) iter.Seq[rt.Node] { return ix.Children(n611, 9) }), func(n612 rt.Node) iter.Seq[rt.Node] { return ix.Children(n612, 57) })) && rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n613 rt.Node) iter.Seq[rt.Node] { return ix.Children(n613, 3) }), func(n614 rt.Node) iter.Seq[rt.Node] { return ix.Children(n614, 9) }), func(n615 rt.Node) iter.Seq[rt.Node] { return ix.Children(n615, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "IS-R-003", Flag: "fatal", Message: "[IS-R-003]-If seller is icelandic then it shall contain his address with street name and zip code — Ef seljandi er íslenskur þá skal heimilisfang seljanda innihalda götuheiti og póstnúmer (BT-35 og BT-38).", Location: d.Location(c0)})
	}
	// [IS-R-006] exists(cac:PaymentMeans[cbc:PaymentMeansCode = '9']/cac:PayeeFinancialAccount/cbc:ID)        and string-length(normalize-space(cac:PaymentMeans[cbc:PaymentMeansCode = '9']/cac:PayeeFinancialAccount/cbc:ID)) = 12        or not(exists(cac:PaymentMeans[cbc:PaymentMeansCode = '9']))
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(c0, 35), func(p616 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p616, 36)), "9", rt.Eq) }), func(n617 rt.Node) iter.Seq[rt.Node] { return ix.Children(n617, 62) }), func(n618 rt.Node) iter.Seq[rt.Node] { return ix.Children(n618, 6) })) && rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(c0, 35), func(p619 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p619, 36)), "9", rt.Eq) }), func(n620 rt.Node) iter.Seq[rt.Node] { return ix.Children(n620, 62) }), func(n621 rt.Node) iter.Seq[rt.Node] { return ix.Children(n621, 6) })))), rt.DecInt(12), rt.Eq)) || !rt.Exists(rt.Filter(ix.Children(c0, 35), func(p622 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p622, 36)), "9", rt.Eq) }))) {
		*out = append(*out, rt.ValidationError{ID: "IS-R-006", Flag: "fatal", Message: "[IS-R-006]-If seller is icelandic and payment means code is 9 then a 12 digit account id must exist — Ef seljandi er íslenskur og greiðslumáti (BT-81) er krafa (kóti 9) þá skal koma fram 12 stafa númer (bankanúmer, höfuðbók 66 og reikningsnúmer) (BT-84)", Location: d.Location(c0)})
	}
	// [IS-R-007] exists(cac:PaymentMeans[cbc:PaymentMeansCode = '42']/cac:PayeeFinancialAccount/cbc:ID)        and string-length(normalize-space(cac:PaymentMeans[cbc:PaymentMeansCode = '42']/cac:PayeeFinancialAccount/cbc:ID)) = 12        or not(exists(cac:PaymentMeans[cbc:PaymentMeansCode = '42']))
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(c0, 35), func(p623 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p623, 36)), "42", rt.Eq) }), func(n624 rt.Node) iter.Seq[rt.Node] { return ix.Children(n624, 62) }), func(n625 rt.Node) iter.Seq[rt.Node] { return ix.Children(n625, 6) })) && rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Children(c0, 35), func(p626 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p626, 36)), "42", rt.Eq) }), func(n627 rt.Node) iter.Seq[rt.Node] { return ix.Children(n627, 62) }), func(n628 rt.Node) iter.Seq[rt.Node] { return ix.Children(n628, 6) })))), rt.DecInt(12), rt.Eq)) || !rt.Exists(rt.Filter(ix.Children(c0, 35), func(p629 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p629, 36)), "42", rt.Eq) }))) {
		*out = append(*out, rt.ValidationError{ID: "IS-R-007", Flag: "fatal", Message: "[IS-R-007]-If seller is icelandic and payment means code is 42 then a 12 digit account id must exist — Ef seljandi er íslenskur og greiðslumáti (BT-81) er millifærsla (kóti 42) þá skal koma fram 12 stafa reikningnúmer (BT-84)", Location: d.Location(c0)})
	}
	// [IS-R-008] (exists(cac:AdditionalDocumentReference[cbc:DocumentDescription = 'EINDAGI']) and string-length(cac:AdditionalDocumentReference[cbc:DocumentDescription = 'EINDAGI']/cbc:ID) = 10 and (string(cac:AdditionalDocumentReference[cbc:DocumentDescription = 'EINDAGI']/cbc:ID) castable as xs:date)) or not(exists(cac:AdditionalDocumentReference[cbc:DocumentDescription = 'EINDAGI']))
	if !(((rt.Exists(rt.Filter(ix.Children(c0, 17), func(p630 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p630, 76)), "EINDAGI", rt.Eq) })) && rt.CmpNum(rt.StringLength(d.FirstString(rt.FlatMap(rt.Filter(ix.Children(c0, 17), func(p631 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p631, 76)), "EINDAGI", rt.Eq) }), func(n632 rt.Node) iter.Seq[rt.Node] { return ix.Children(n632, 6) }))), rt.DecInt(10), rt.Eq)) && rt.IsDate(d.FirstString(rt.FlatMap(rt.Filter(ix.Children(c0, 17), func(p633 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p633, 76)), "EINDAGI", rt.Eq) }), func(n634 rt.Node) iter.Seq[rt.Node] { return ix.Children(n634, 6) })))) || !rt.Exists(rt.Filter(ix.Children(c0, 17), func(p635 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p635, 76)), "EINDAGI", rt.Eq) }))) {
		*out = append(*out, rt.ValidationError{ID: "IS-R-008", Flag: "fatal", Message: "[IS-R-008]-If seller is icelandic and invoice contains supporting description EINDAGI then the id form must be YYYY-MM-DD — Ef seljandi er íslenskur þá skal eindagi (BT-122, DocumentDescription = EINDAGI) vera á forminu YYYY-MM-DD.", Location: d.Location(c0)})
	}
	// [IS-R-009] (exists(cac:AdditionalDocumentReference[cbc:DocumentDescription = 'EINDAGI']) and exists(cbc:DueDate)) or not(exists(cac:AdditionalDocumentReference[cbc:DocumentDescription = 'EINDAGI']))
	if !((rt.Exists(rt.Filter(ix.Children(c0, 17), func(p636 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p636, 76)), "EINDAGI", rt.Eq) })) && rt.Exists(ix.Children(c0, 82))) || !rt.Exists(rt.Filter(ix.Children(c0, 17), func(p637 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p637, 76)), "EINDAGI", rt.Eq) }))) {
		*out = append(*out, rt.ValidationError{ID: "IS-R-009", Flag: "fatal", Message: "[IS-R-009]-If seller is icelandic and invoice contains supporting description EINDAGI invoice must have due date — Ef seljandi er íslenskur þá skal reikningur sem inniheldur eindaga (BT-122, DocumentDescription = EINDAGI) einnig hafa gjalddaga (BT-9).", Location: d.Location(c0)})
	}
	// [IS-R-010] (exists(cac:AdditionalDocumentReference[cbc:DocumentDescription = 'EINDAGI']) and (cbc:DueDate) <= (cac:AdditionalDocumentReference[cbc:DocumentDescription = 'EINDAGI']/cbc:ID)) or not(exists(cac:AdditionalDocumentReference[cbc:DocumentDescription = 'EINDAGI']))
	if !((rt.Exists(rt.Filter(ix.Children(c0, 17), func(p638 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p638, 76)), "EINDAGI", rt.Eq) })) && rt.AnyStr2(d.Strings(ix.Children(c0, 82)), d.Strings(rt.FlatMap(rt.Filter(ix.Children(c0, 17), func(p639 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p639, 76)), "EINDAGI", rt.Eq) }), func(n640 rt.Node) iter.Seq[rt.Node] { return ix.Children(n640, 6) })), rt.Le)) || !rt.Exists(rt.Filter(ix.Children(c0, 17), func(p641 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p641, 76)), "EINDAGI", rt.Eq) }))) {
		*out = append(*out, rt.ValidationError{ID: "IS-R-010", Flag: "fatal", Message: "[IS-R-010]-If seller is icelandic and invoice contains supporting description EINDAGI the id date must be same or later than due date — Ef seljandi er íslenskur þá skal eindagi (BT-122, DocumentDescription = EINDAGI) skal vera sami eða síðar en gjalddagi (BT-9) ef eindagi er til staðar.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote[$SupplierCountry = 'IS' and $CustomerCountry = 'IS']/cac:AccountingCustomerParty | ubl-invoice:Invoice[$SupplierCountry = 'IS' and $CustomerCountry = 'IS']/cac:AccountingCustomerParty
func m67(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool {
		p642, ok := d.Parent(node)
		return ok && ((ix.Code(p642) == 14) && (rt.CmpStr(g.p10_SupplierCountry, "IS", rt.Eq) && rt.CmpStr(g.p10_CustomerCountry, "IS", rt.Eq)))
	}()) || ((ix.Code(node) == 12) && func() bool {
		p643, ok := d.Parent(node)
		return ok && ((ix.Code(p643) == 15) && (rt.CmpStr(g.p10_SupplierCountry, "IS", rt.Eq) && rt.CmpStr(g.p10_CustomerCountry, "IS", rt.Eq)))
	}())
}

func r67(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [IS-R-004] exists(cac:Party/cac:PartyLegalEntity/cbc:CompanyID) and cac:Party/cac:PartyLegalEntity/cbc:CompanyID/@schemeID = '0196'
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 3), func(n644 rt.Node) iter.Seq[rt.Node] { return ix.Children(n644, 60) }), func(n645 rt.Node) iter.Seq[rt.Node] { return ix.Children(n645, 7) })) && rt.AnyStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 3), func(n646 rt.Node) iter.Seq[rt.Node] { return ix.Children(n646, 60) }), func(n647 rt.Node) iter.Seq[rt.Node] { return ix.Children(n647, 7) }), func(n648 rt.Node) iter.Seq[string] { return d.AttrSeq(n648, "", "schemeID") }), "0196", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "IS-R-004", Flag: "fatal", Message: "[IS-R-004]-If seller and buyer are icelandic then the invoice shall contain the buyers icelandic legal identifier — Ef seljandi og kaupandi eru íslenskir þá skal reikningurinn innihalda íslenska kennitölu kaupanda (BT-47).", Location: d.Location(c0)})
	}
	// [IS-R-005] exists(cac:Party/cac:PostalAddress/cbc:StreetName) and exists(cac:Party/cac:PostalAddress/cbc:PostalZone)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 3), func(n649 rt.Node) iter.Seq[rt.Node] { return ix.Children(n649, 9) }), func(n650 rt.Node) iter.Seq[rt.Node] { return ix.Children(n650, 57) })) && rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 3), func(n651 rt.Node) iter.Seq[rt.Node] { return ix.Children(n651, 9) }), func(n652 rt.Node) iter.Seq[rt.Node] { return ix.Children(n652, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "IS-R-005", Flag: "fatal", Message: "[IS-R-005]-If seller and buyer are icelandic then the invoice shall contain the buyers address with street name and zip code — Ef seljandi og kaupandi eru íslenskir þá skal heimilisfang kaupanda innihalda götuheiti og póstnúmer (BT-50 og BT-53)", Location: d.Location(c0)})
	}
}

// contexte : cbc:CreditNoteTypeCode[$supplierCountryIsNL]
func m68(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 81) && g.p11_supplierCountryIsNL)
}

func r68(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [NL-R-001] /*/cac:BillingReference/cac:InvoiceDocumentReference/cbc:ID
	if !(rt.Exists(g.h16())) {
		*out = append(*out, rt.ValidationError{ID: "NL-R-001", Flag: "fatal", Message: "[NL-R-001]-For suppliers in the Netherlands, if the document is a creditnote, the document MUST contain an invoice reference (cac:BillingReference/cac:InvoiceDocumentReference/cbc:ID)", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party/cac:PostalAddress[$supplierCountryIsNL]
func m69(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && g.p11_supplierCountryIsNL && func() bool {
		p657, ok := d.Parent(node)
		return ok && ((ix.Code(p657) == 3) && func() bool { p658, ok := d.Parent(p657); return ok && (ix.Code(p658) == 2) }())
	}())
}

func r69(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [NL-R-002] cbc:StreetName and cbc:CityName and cbc:PostalZone
	if !((rt.Exists(ix.Children(c0, 57)) && rt.Exists(ix.Children(c0, 58))) && rt.Exists(ix.Children(c0, 59))) {
		*out = append(*out, rt.ValidationError{ID: "NL-R-002", Flag: "fatal", Message: "[NL-R-002]-For suppliers in the Netherlands the supplier's address (cac:AccountingSupplierParty/cac:Party/cac:PostalAddress) MUST contain street name (cbc:StreetName), city (cbc:CityName) and post code (cbc:PostalZone)", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID[$supplierCountryIsNL]
func m70(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 7) && g.p11_supplierCountryIsNL && func() bool {
		p659, ok := d.Parent(node)
		return ok && ((ix.Code(p659) == 60) && func() bool {
			p660, ok := d.Parent(p659)
			return ok && ((ix.Code(p660) == 3) && func() bool { p661, ok := d.Parent(p660); return ok && (ix.Code(p661) == 2) }())
		}())
	}())
}

func r70(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [NL-R-003] (contains(concat(' ', string-join(@schemeID, ' '), ' '), ' 0106 ') or contains(concat(' ', string-join(@schemeID, ' '), ' '), ' 0190 ')) and (normalize-space(.) != '')
	if !((strings.Contains((" "+rt.StringJoin(d.AttrSeq(c0, "", "schemeID"), " ")+" "), " 0106 ") || strings.Contains((" "+rt.StringJoin(d.AttrSeq(c0, "", "schemeID"), " ")+" "), " 0190 ")) && rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "NL-R-003", Flag: "fatal", Message: "[NL-R-003]-For suppliers in the Netherlands, the legal entity identifier MUST be either a KVK or OIN number (schemeID 0106 or 0190)", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingCustomerParty/cac:Party/cac:PostalAddress[$supplierCountryIsNL and $customerCountryIsNL]
func m71(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && (g.p11_supplierCountryIsNL && g.p11_customerCountryIsNL) && func() bool {
		p662, ok := d.Parent(node)
		return ok && ((ix.Code(p662) == 3) && func() bool { p663, ok := d.Parent(p662); return ok && (ix.Code(p663) == 12) }())
	}())
}

func r71(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [NL-R-004] cbc:StreetName and cbc:CityName and cbc:PostalZone
	if !((rt.Exists(ix.Children(c0, 57)) && rt.Exists(ix.Children(c0, 58))) && rt.Exists(ix.Children(c0, 59))) {
		*out = append(*out, rt.ValidationError{ID: "NL-R-004", Flag: "fatal", Message: "[NL-R-004]-For suppliers in the Netherlands, if the customer is in the Netherlands, the customer address (cac:AccountingCustomerParty/cac:Party/cac:PostalAddress) MUST contain the street name (cbc:StreetName), the city (cbc:CityName) and post code (cbc:PostalZone)", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID[$supplierCountryIsNL and $customerCountryIsNL]
func m72(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 7) && (g.p11_supplierCountryIsNL && g.p11_customerCountryIsNL) && func() bool {
		p664, ok := d.Parent(node)
		return ok && ((ix.Code(p664) == 60) && func() bool {
			p665, ok := d.Parent(p664)
			return ok && ((ix.Code(p665) == 3) && func() bool { p666, ok := d.Parent(p665); return ok && (ix.Code(p666) == 12) }())
		}())
	}())
}

func r72(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [NL-R-005] (contains(concat(' ', string-join(@schemeID, ' '), ' '), ' 0106 ') or contains(concat(' ', string-join(@schemeID, ' '), ' '), ' 0190 ')) and (normalize-space(.) != '')
	if !((strings.Contains((" "+rt.StringJoin(d.AttrSeq(c0, "", "schemeID"), " ")+" "), " 0106 ") || strings.Contains((" "+rt.StringJoin(d.AttrSeq(c0, "", "schemeID"), " ")+" "), " 0190 ")) && rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "NL-R-005", Flag: "fatal", Message: "[NL-R-005]-For suppliers in the Netherlands, if the customer is in the Netherlands, the customer's legal entity identifier MUST be either a KVK or OIN number (schemeID 0106 or 0190)", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxRepresentativeParty/cac:PostalAddress[$supplierCountryIsNL and $taxRepresentativeCountryIsNL]
func m73(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && (g.p11_supplierCountryIsNL && g.p11_taxRepresentativeCountryIsNL) && func() bool { p667, ok := d.Parent(node); return ok && (ix.Code(p667) == 8) }())
}

func r73(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [NL-R-006] cbc:StreetName and cbc:CityName and cbc:PostalZone
	if !((rt.Exists(ix.Children(c0, 57)) && rt.Exists(ix.Children(c0, 58))) && rt.Exists(ix.Children(c0, 59))) {
		*out = append(*out, rt.ValidationError{ID: "NL-R-006", Flag: "fatal", Message: "[NL-R-006]-For suppliers in the Netherlands, if the fiscal representative is in the Netherlands, the representative's address (cac:TaxRepresentativeParty/cac:PostalAddress) MUST contain street name (cbc:StreetName), city (cbc:CityName) and post code (cbc:PostalZone)", Location: d.Location(c0)})
	}
}

// contexte : cac:LegalMonetaryTotal[$supplierCountryIsNL]
func m74(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && g.p11_supplierCountryIsNL)
}

func r74(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [NL-R-007] (/ubl-invoice:Invoice and xs:decimal(cbc:PayableAmount) <= 0.0) or (/ubl-creditnote:CreditNote and xs:decimal(cbc:PayableAmount) >= 0.0) or (//cac:PaymentMeans)
	if !(((rt.Exists(g.h0()) && rt.CmpNum(d.FirstDec(ix.Children(c0, 47)), rt.DecLit(0, 1), rt.Le)) || (rt.Exists(g.h1()) && rt.CmpNum(d.FirstDec(ix.Children(c0, 47)), rt.DecLit(0, 1), rt.Ge))) || rt.Exists(g.h17())) {
		*out = append(*out, rt.ValidationError{ID: "NL-R-007", Flag: "fatal", Message: "[NL-R-007]-For suppliers in the Netherlands, the supplier MUST provide a means of payment (cac:PaymentMeans) if the payment is from customer to supplier", Location: d.Location(c0)})
	}
}

// contexte : cac:PaymentMeans[$supplierCountryIsNL and $customerCountryIsNL]
func m75(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 35) && (g.p11_supplierCountryIsNL && g.p11_customerCountryIsNL))
}

func r75(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [NL-R-008] normalize-space(cbc:PaymentMeansCode) = '30' or         normalize-space(cbc:PaymentMeansCode) = '48' or         normalize-space(cbc:PaymentMeansCode) = '49' or         normalize-space(cbc:PaymentMeansCode) = '57' or         normalize-space(cbc:PaymentMeansCode) = '58' or         normalize-space(cbc:PaymentMeansCode) = '59'
	if !(((((rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 36))), "30", rt.Eq) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 36))), "48", rt.Eq)) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 36))), "49", rt.Eq)) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 36))), "57", rt.Eq)) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 36))), "58", rt.Eq)) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 36))), "59", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "NL-R-008", Flag: "fatal", Message: "[NL-R-008]-For suppliers in the Netherlands, if the customer is in the Netherlands, the payment means code (cac:PaymentMeans/cbc:PaymentMeansCode) MUST be one of 30, 48, 49, 57, 58 or 59", Location: d.Location(c0)})
	}
}

// contexte : cac:OrderLineReference/cbc:LineID[$supplierCountryIsNL]
func m76(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 85) && g.p11_supplierCountryIsNL && func() bool { p668, ok := d.Parent(node); return ok && (ix.Code(p668) == 86) }())
}

func r76(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [NL-R-009] exists(/*/cac:OrderReference/cbc:ID)
	if !(rt.Exists(g.h18())) {
		*out = append(*out, rt.ValidationError{ID: "NL-R-009", Flag: "fatal", Message: "[NL-R-009]-For suppliers in the Netherlands, if an order line reference (cac:OrderLineReference/cbc:LineID) is used, there must be an order reference on the document level (cac:OrderReference/cbc:ID)", Location: d.Location(c0)})
	}
}

// contexte : (/ubl-invoice:Invoice | /ubl-creditnote:CreditNote)[$supplierCountryIsDE and $customerCountryIsDE]
func m77(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool { p672, ok := d.Parent(node); return ok && (p672 == 0) }()) || ((ix.Code(node) == 14) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool { p673, ok := d.Parent(node); return ok && (p673 == 0) }())
}

func r77(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $supportedVATCodes := ('S', 'Z', 'E', 'AE', 'K', 'G', 'L', 'M')
	v_supportedVATCodes := rt.Of("S", "Z", "E", "AE", "K", "G", "L", "M")
	_ = v_supportedVATCodes
	// $BT-31orBT-32Path := cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID[boolean(normalize-space(.))]
	v_BT_31orBT_32Path := rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n674 rt.Node) iter.Seq[rt.Node] { return ix.Children(n674, 3) }), func(n675 rt.Node) iter.Seq[rt.Node] { return ix.Children(n675, 4) }), func(n676 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n676, 7), func(p677 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p677)) != "") })
	})
	_ = v_BT_31orBT_32Path
	// $BT-95-UBL-Inv := cac:AllowanceCharge/cac:TaxCategory/cbc:ID[ancestor::cac:AllowanceCharge/cbc:ChargeIndicator = 'false' and         following-sibling::cac:TaxScheme/cbc:ID = 'VAT']
	v_BT_95_UBL_Inv := rt.FlatMap(rt.FlatMap(ix.Children(c0, 28), func(n678 rt.Node) iter.Seq[rt.Node] { return ix.Children(n678, 71) }), func(n679 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n679, 6), func(p680 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(rt.Filter(d.Ancestors(p680, false), func(x681 rt.Node) bool { return (ix.Code(x681) == 28) }), func(n682 rt.Node) iter.Seq[rt.Node] { return ix.Children(n682, 34) })), "false", rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(rt.Filter(d.FollowingSiblings(p680), func(x683 rt.Node) bool { return (ix.Code(x683) == 5) }), func(n684 rt.Node) iter.Seq[rt.Node] { return ix.Children(n684, 6) })), "VAT", rt.Eq))
		})
	})
	_ = v_BT_95_UBL_Inv
	// $BT-95-UBL-CN := cac:AllowanceCharge/cac:TaxCategory/cbc:ID[ancestor::cac:AllowanceCharge/cbc:ChargeIndicator = 'false']
	v_BT_95_UBL_CN := rt.FlatMap(rt.FlatMap(ix.Children(c0, 28), func(n685 rt.Node) iter.Seq[rt.Node] { return ix.Children(n685, 71) }), func(n686 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n686, 6), func(p687 rt.Node) bool {
			return rt.AnyStr(d.Strings(rt.FlatMap(rt.Filter(d.Ancestors(p687, false), func(x688 rt.Node) bool { return (ix.Code(x688) == 28) }), func(n689 rt.Node) iter.Seq[rt.Node] { return ix.Children(n689, 34) })), "false", rt.Eq)
		})
	})
	_ = v_BT_95_UBL_CN
	// $BT-102 := cac:AllowanceCharge/cac:TaxCategory/cbc:ID[ancestor::cac:AllowanceCharge/cbc:ChargeIndicator = 'true']
	v_BT_102 := rt.FlatMap(rt.FlatMap(ix.Children(c0, 28), func(n690 rt.Node) iter.Seq[rt.Node] { return ix.Children(n690, 71) }), func(n691 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n691, 6), func(p692 rt.Node) bool {
			return rt.AnyStr(d.Strings(rt.FlatMap(rt.Filter(d.Ancestors(p692, false), func(x693 rt.Node) bool { return (ix.Code(x693) == 28) }), func(n694 rt.Node) iter.Seq[rt.Node] { return ix.Children(n694, 34) })), "true", rt.Eq)
		})
	})
	_ = v_BT_102
	// $BT-151 := (cac:InvoiceLine | cac:CreditNoteLine)/cac:Item/cac:ClassifiedTaxCategory/cbc:ID
	v_BT_151 := rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 31), ix.Children(c0, 32)), func(n695 rt.Node) iter.Seq[rt.Node] { return ix.Children(n695, 66) }), func(n696 rt.Node) iter.Seq[rt.Node] { return ix.Children(n696, 72) }), func(n697 rt.Node) iter.Seq[rt.Node] { return ix.Children(n697, 6) })
	_ = v_BT_151
	// $supportedInvAndCNTypeCodes := ('326', '380', '384', '389', '381', '875', '876', '877')
	v_supportedInvAndCNTypeCodes := rt.Of("326", "380", "384", "389", "381", "875", "876", "877")
	_ = v_supportedInvAndCNTypeCodes
	// [DE-R-001] cac:PaymentMeans
	if !(rt.Exists(ix.Children(c0, 35))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-001", Flag: "fatal", Message: "[DE-R-001]-If both supplier and customer are located in Germany, an invoice shall contain information on \"PAYMENT INSTRUCTIONS\" (BG-16).", Location: d.Location(c0)})
	}
	// [DE-R-015] cbc:BuyerReference[boolean(normalize-space(.))]
	if !(rt.Exists(rt.Filter(ix.Children(c0, 20), func(p698 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p698)) != "") }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-015", Flag: "fatal", Message: "[DE-R-015]-If both supplier and customer are located in Germany, the element \"Buyer reference\" (BT-10) shall be provided.", Location: d.Location(c0)})
	}
	// [DE-R-016]          (not(           ($BT-95-UBL-Inv = $supportedVATCodes or $BT-95-UBL-CN = $supportedVATCodes) or           ($BT-102 = $supportedVATCodes) or           ($BT-151 = $supportedVATCodes)         ) or         (cac:TaxRepresentativeParty, $BT-31orBT-32Path))
	if !(!(((rt.AnyStr2(d.Strings(v_BT_95_UBL_Inv), v_supportedVATCodes, rt.Eq) || rt.AnyStr2(d.Strings(v_BT_95_UBL_CN), v_supportedVATCodes, rt.Eq)) || rt.AnyStr2(d.Strings(v_BT_102), v_supportedVATCodes, rt.Eq)) || rt.AnyStr2(d.Strings(v_BT_151), v_supportedVATCodes, rt.Eq)) || rt.Exists(rt.Chain(ix.Children(c0, 8), v_BT_31orBT_32Path))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-016", Flag: "fatal", Message: "[DE-R-016]-If both supplier and customer are located in Germany, and if one of the VAT codes S, Z, E, AE, K, G, L, or M is used, an invoice shall contain at least one of the following elements: \"Seller VAT identifier\" (BT-31) or \"Seller tax registration identifier\" (BT-32) or \"SELLER TAX REPRESENTATIVE PARTY\" (BG-11).", Location: d.Location(c0)})
	}
	// [DE-R-017] normalize-space(cbc:InvoiceTypeCode) = $supportedInvAndCNTypeCodes         or normalize-space(cbc:CreditNoteTypeCode) = $supportedInvAndCNTypeCodes
	if !(rt.AnyStr(v_supportedInvAndCNTypeCodes, rt.NormalizeSpace(d.FirstString(ix.Children(c0, 80))), rt.Flip(rt.Eq)) || rt.AnyStr(v_supportedInvAndCNTypeCodes, rt.NormalizeSpace(d.FirstString(ix.Children(c0, 81))), rt.Flip(rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-017", Flag: "warning", Message: "[DE-R-017]-If both supplier and customer are located in Germany, the element \"Invoice type code\" (BT-3) SHOULD only contain the following values from code list UNTDID 1001: 326 (Partial invoice), 380 (Commercial invoice), 384 (Corrected invoice), 389 (Self-billed invoice), 381 (Credit note), 875 (Partial construction invoice), 876 (Partial final construction invoice), 877 (Final construction invoice).", Location: d.Location(c0)})
	}
	// [DE-R-018] every $line in             cac:PaymentTerms/cbc:Note[1]/tokenize(. , '(\r?\n)')[starts-with( normalize-space(.) , '#')]              satisfies matches ( normalize-space ($line), $XR-SKONTO-REGEX)                                  and                                 matches( cac:PaymentTerms/cbc:Note[1]/tokenize(. ,  '#.+#')[last()], '^\s*\n' )
	if !(rt.All(rt.FlatMap(rt.FlatMap(ix.Children(c0, 87), func(n699 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n699, 19), 0) }), func(m700 rt.Node) iter.Seq[string] {
		return rt.Filter(rt.Tokenize(d.StringValue(m700), re20), func(p701 string) bool { return strings.HasPrefix(rt.NormalizeSpace(p701), "#") })
	}), func(v702 string) bool {
		return (re21.MatchString(rt.NormalizeSpace(v702)) && re23.MatchString(rt.FirstStr(rt.FlatMap(rt.FlatMap(ix.Children(c0, 87), func(n703 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n703, 19), 0) }), func(m704 rt.Node) iter.Seq[string] { return rt.Last(rt.Tokenize(d.StringValue(m704), re22)) }))))
	})) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-018", Flag: "fatal", Message: "[DE-R-018]-If both supplier and customer are located in Germany, information on cash discounts for prompt payment (Skonto) shall be provided within the element \"Payment terms\" BT-20 in the following way: First segment \"SKONTO\", second segment amount of days (\"TAGE=N\"), third segment percentage (\"PROZENT=N\"). Percentage must be separated by dot with two decimal places. In case the base value of the invoiced amount is not provided in BT-115 but as a partial amount, the base value shall be provided as fourth segment \"BASISBETRAG=N\" as semantic data type amount. Each entry shall start with a #, the segments must be separated by # and a row shall end with a #. A complete statement on cash discount for prompt payment shall end with a XML-conformant line break. All statements on cash discount for prompt payment shall be given in capital letters. Additional whitespaces (blanks, tabulators or line breaks) are not allowed. Other characters or texts than defined above are not allowed.", Location: d.Location(c0)})
	}
	// [DE-R-022] count(cac:AdditionalDocumentReference) =                      count(cac:AdditionalDocumentReference[not(./cac:Attachment/cbc:EmbeddedDocumentBinaryObject/@filename = preceding-sibling::cac:AdditionalDocumentReference/cac:Attachment/cbc:EmbeddedDocumentBinaryObject/@filename)])
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 17)), rt.Count(rt.Filter(ix.Children(c0, 17), func(p705 rt.Node) bool {
		return !rt.AnyStr2(rt.FlatMap(rt.FlatMap(ix.Children(p705, 77), func(n706 rt.Node) iter.Seq[rt.Node] { return ix.Children(n706, 88) }), func(n707 rt.Node) iter.Seq[string] { return d.AttrSeq(n707, "", "filename") }), rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Filter(d.PrecedingSiblings(p705), func(x708 rt.Node) bool { return (ix.Code(x708) == 17) }), func(n709 rt.Node) iter.Seq[rt.Node] { return ix.Children(n709, 77) }), func(n710 rt.Node) iter.Seq[rt.Node] { return ix.Children(n710, 88) }), func(n711 rt.Node) iter.Seq[string] { return d.AttrSeq(n711, "", "filename") }), rt.Eq)
	})), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-022", Flag: "fatal", Message: "[DE-R-022]-If both supplier and customer are located in Germany, attached documents provided with an invoice in \"ADDITIONAL SUPPORTING DOCUMENTS\" (BG-24) shall have a unique filename (non case-sensitive) within the element ″Attached document″ (BT-125).", Location: d.Location(c0)})
	}
	// [DE-R-026] ((not(normalize-space(cbc:InvoiceTypeCode) = '384' or normalize-space(cbc:CreditNoteTypeCode) = '384') or                     (cac:BillingReference/cac:InvoiceDocumentReference)))
	if !(!(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 80))), "384", rt.Eq) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 81))), "384", rt.Eq)) || rt.Exists(rt.FlatMap(ix.Children(c0, 83), func(n712 rt.Node) iter.Seq[rt.Node] { return ix.Children(n712, 84) }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-026", Flag: "warning", Message: "[DE-R-026]-If both supplier and customer are located in Germany, and if \"Invoice type code\" (BT-3) contains the code 384 (Corrected invoice), \"PRECEDING INVOICE REFERENCE\" (BG-3) SHOULD be provided at least once.", Location: d.Location(c0)})
	}
	// [DE-R-030] not(cac:PaymentMeans/cac:PaymentMandate)                        or (cac:AccountingSupplierParty/cac:Party/cac:PartyIdentification/cbc:ID[@schemeID='SEPA']                          | cac:PayeeParty/cac:PartyIdentification/cbc:ID[@schemeID='SEPA'])
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 35), func(n713 rt.Node) iter.Seq[rt.Node] { return ix.Children(n713, 37) })) || rt.Exists(rt.Chain(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 2), func(n714 rt.Node) iter.Seq[rt.Node] { return ix.Children(n714, 3) }), func(n715 rt.Node) iter.Seq[rt.Node] { return ix.Children(n715, 56) }), func(n716 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n716, 6), func(p717 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p717, "", "schemeID"), "SEPA", rt.Eq) })
	}), rt.FlatMap(rt.FlatMap(ix.Children(c0, 89), func(n718 rt.Node) iter.Seq[rt.Node] { return ix.Children(n718, 56) }), func(n719 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n719, 6), func(p720 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p720, "", "schemeID"), "SEPA", rt.Eq) })
	})))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-030", Flag: "fatal", Message: "[DE-R-030]-If both supplier and customer are located in Germany, and if the group \"DIRECT DEBIT\" (BG-19) is delivered, the element \"Bank assigned creditor identifier\" (BT-90) shall be provided.", Location: d.Location(c0)})
	}
	// [DE-R-031] not(cac:PaymentMeans/cac:PaymentMandate) or (cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 35), func(n721 rt.Node) iter.Seq[rt.Node] { return ix.Children(n721, 37) })) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 35), func(n722 rt.Node) iter.Seq[rt.Node] { return ix.Children(n722, 37) }), func(n723 rt.Node) iter.Seq[rt.Node] { return ix.Children(n723, 64) }), func(n724 rt.Node) iter.Seq[rt.Node] { return ix.Children(n724, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-031", Flag: "fatal", Message: "[DE-R-031]-If both supplier and customer are located in Germany, and if the group \"DIRECT DEBIT\" (BG-19) is delivered, the element \"Debited account identifier\" (BT-91) shall be provided.", Location: d.Location(c0)})
	}
}

// contexte : (/ubl-invoice:Invoice/cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference | /ubl-creditnote:CreditNote/cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference)[$supplierCountryIsDE and $customerCountryIsDE]
func m78(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 78) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p725, ok := d.Parent(node)
		return ok && ((ix.Code(p725) == 77) && func() bool {
			p726, ok := d.Parent(p725)
			return ok && ((ix.Code(p726) == 17) && func() bool {
				p727, ok := d.Parent(p726)
				return ok && ((ix.Code(p727) == 15) && func() bool { p728, ok := d.Parent(p727); return ok && (p728 == 0) }())
			}())
		}())
	}()) || ((ix.Code(node) == 78) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p729, ok := d.Parent(node)
		return ok && ((ix.Code(p729) == 77) && func() bool {
			p730, ok := d.Parent(p729)
			return ok && ((ix.Code(p730) == 17) && func() bool {
				p731, ok := d.Parent(p730)
				return ok && ((ix.Code(p731) == 14) && func() bool { p732, ok := d.Parent(p731); return ok && (p732 == 0) }())
			}())
		}())
	}())
}

func r78(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DE-R-T02] matches(normalize-space(cbc:URI), $XR-URL-REGEX)
	if !(re24.MatchString(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 79))))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-T02", Flag: "fatal", Message: "[DE-R-T02]-If both supplier and customer are located in Germany, BT-124 \"External document location\" MUST contain an absolute URL with valid scheme.", Location: d.Location(c0)})
	}
}

// contexte : (/ubl-invoice:Invoice/cac:AccountingSupplierParty | /ubl-creditnote:CreditNote/cac:AccountingSupplierParty)[$supplierCountryIsDE and $customerCountryIsDE]
func m79(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p733, ok := d.Parent(node)
		return ok && ((ix.Code(p733) == 15) && func() bool { p734, ok := d.Parent(p733); return ok && (p734 == 0) }())
	}()) || ((ix.Code(node) == 2) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p735, ok := d.Parent(node)
		return ok && ((ix.Code(p735) == 14) && func() bool { p736, ok := d.Parent(p735); return ok && (p736 == 0) }())
	}())
}

func r79(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DE-R-002] cac:Party/cac:Contact
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 3), func(n737 rt.Node) iter.Seq[rt.Node] { return ix.Children(n737, 90) }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-002", Flag: "fatal", Message: "[DE-R-002]-If both supplier and customer are located in Germany, the group \"SELLER CONTACT\" (BG-6) shall be provided.", Location: d.Location(c0)})
	}
}

// contexte : (/ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress | /ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress)[$supplierCountryIsDE and $customerCountryIsDE]
func m80(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p738, ok := d.Parent(node)
		return ok && ((ix.Code(p738) == 3) && func() bool {
			p739, ok := d.Parent(p738)
			return ok && ((ix.Code(p739) == 2) && func() bool {
				p740, ok := d.Parent(p739)
				return ok && ((ix.Code(p740) == 15) && func() bool { p741, ok := d.Parent(p740); return ok && (p741 == 0) }())
			}())
		}())
	}()) || ((ix.Code(node) == 9) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p742, ok := d.Parent(node)
		return ok && ((ix.Code(p742) == 3) && func() bool {
			p743, ok := d.Parent(p742)
			return ok && ((ix.Code(p743) == 2) && func() bool {
				p744, ok := d.Parent(p743)
				return ok && ((ix.Code(p744) == 14) && func() bool { p745, ok := d.Parent(p744); return ok && (p745 == 0) }())
			}())
		}())
	}())
}

func r80(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DE-R-003] cbc:CityName[boolean(normalize-space(.))]
	if !(rt.Exists(rt.Filter(ix.Children(c0, 58), func(p746 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p746)) != "") }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-003", Flag: "fatal", Message: "[DE-R-003]-If both supplier and customer are located in Germany, the element \"Seller city\" (BT-37) shall be provided.", Location: d.Location(c0)})
	}
	// [DE-R-004] cbc:PostalZone[boolean(normalize-space(.))]
	if !(rt.Exists(rt.Filter(ix.Children(c0, 59), func(p747 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p747)) != "") }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-004", Flag: "fatal", Message: "[DE-R-004]-If both supplier and customer are located in Germany, the element \"Seller post code\" (BT-38) shall be provided.", Location: d.Location(c0)})
	}
}

// contexte : (/ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:Contact | /ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:Contact)[$supplierCountryIsDE and $customerCountryIsDE]
func m81(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 90) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p748, ok := d.Parent(node)
		return ok && ((ix.Code(p748) == 3) && func() bool {
			p749, ok := d.Parent(p748)
			return ok && ((ix.Code(p749) == 2) && func() bool {
				p750, ok := d.Parent(p749)
				return ok && ((ix.Code(p750) == 15) && func() bool { p751, ok := d.Parent(p750); return ok && (p751 == 0) }())
			}())
		}())
	}()) || ((ix.Code(node) == 90) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p752, ok := d.Parent(node)
		return ok && ((ix.Code(p752) == 3) && func() bool {
			p753, ok := d.Parent(p752)
			return ok && ((ix.Code(p753) == 2) && func() bool {
				p754, ok := d.Parent(p753)
				return ok && ((ix.Code(p754) == 14) && func() bool { p755, ok := d.Parent(p754); return ok && (p755 == 0) }())
			}())
		}())
	}())
}

func r81(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DE-R-005] cbc:Name[boolean(normalize-space(.))]
	if !(rt.Exists(rt.Filter(ix.Children(c0, 75), func(p756 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p756)) != "") }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-005", Flag: "fatal", Message: "[DE-R-005]-If both supplier and customer are located in Germany, the element \"Seller contact point\" (BT-41) shall be provided.", Location: d.Location(c0)})
	}
	// [DE-R-006] cbc:Telephone[boolean(normalize-space(.))]
	if !(rt.Exists(rt.Filter(ix.Children(c0, 91), func(p757 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p757)) != "") }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-006", Flag: "fatal", Message: "[DE-R-006]-If both supplier and customer are located in Germany, the element \"Seller contact telephone number\" (BT-42) shall be provided.", Location: d.Location(c0)})
	}
	// [DE-R-007] cbc:ElectronicMail[boolean(normalize-space(.))]
	if !(rt.Exists(rt.Filter(ix.Children(c0, 92), func(p758 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p758)) != "") }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-007", Flag: "fatal", Message: "[DE-R-007]-If both supplier and customer are located in Germany, the element \"Seller contact email address\" (BT-43) shall be provided.", Location: d.Location(c0)})
	}
	// [DE-R-027] matches(normalize-space(cbc:Telephone), $XR-TELEPHONE-REGEX)
	if !(re25.MatchString(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 91))))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-027", Flag: "warning", Message: "[DE-R-027]-If both supplier and customer are located in Germany, \"Seller contact telephone number\" (BT-42) SHOULD contain a valid telephone number. A valid telephone SHOULD consist of 3 digits minimum.", Location: d.Location(c0)})
	}
	// [DE-R-028] matches(normalize-space(cbc:ElectronicMail), $XR-EMAIL-REGEX)
	if !(re26.MatchString(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 92))))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-028", Flag: "warning", Message: "[DE-R-028]-If both supplier and customer are located in Germany, \"Seller contact email address\" (BT-43) SHOULD contain exactly one @-sign, which SHOULD not be framed by a whitespace or a dot but by at least two characters on each side. A dot SHOULD not be the first or last character.", Location: d.Location(c0)})
	}
}

// contexte : (/ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress | /ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress)[$supplierCountryIsDE and $customerCountryIsDE]
func m82(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p759, ok := d.Parent(node)
		return ok && ((ix.Code(p759) == 3) && func() bool {
			p760, ok := d.Parent(p759)
			return ok && ((ix.Code(p760) == 12) && func() bool {
				p761, ok := d.Parent(p760)
				return ok && ((ix.Code(p761) == 15) && func() bool { p762, ok := d.Parent(p761); return ok && (p762 == 0) }())
			}())
		}())
	}()) || ((ix.Code(node) == 9) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p763, ok := d.Parent(node)
		return ok && ((ix.Code(p763) == 3) && func() bool {
			p764, ok := d.Parent(p763)
			return ok && ((ix.Code(p764) == 12) && func() bool {
				p765, ok := d.Parent(p764)
				return ok && ((ix.Code(p765) == 14) && func() bool { p766, ok := d.Parent(p765); return ok && (p766 == 0) }())
			}())
		}())
	}())
}

func r82(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DE-R-008] cbc:CityName[boolean(normalize-space(.))]
	if !(rt.Exists(rt.Filter(ix.Children(c0, 58), func(p767 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p767)) != "") }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-008", Flag: "fatal", Message: "[DE-R-008]-If both supplier and customer are located in Germany, the element \"Buyer city\" (BT-52) shall be provided.", Location: d.Location(c0)})
	}
	// [DE-R-009] cbc:PostalZone[boolean(normalize-space(.))]
	if !(rt.Exists(rt.Filter(ix.Children(c0, 59), func(p768 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p768)) != "") }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-009", Flag: "fatal", Message: "[DE-R-009]-If both supplier and customer are located in Germany, the element \"Buyer post code\" (BT-53) shall be provided.", Location: d.Location(c0)})
	}
}

// contexte : (/ubl-invoice:Invoice/cac:Delivery/cac:DeliveryLocation/cac:Address | /ubl-creditnote:CreditNote/cac:Delivery/cac:DeliveryLocation/cac:Address)[$supplierCountryIsDE and $customerCountryIsDE]
func m83(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 93) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p769, ok := d.Parent(node)
		return ok && ((ix.Code(p769) == 94) && func() bool {
			p770, ok := d.Parent(p769)
			return ok && ((ix.Code(p770) == 95) && func() bool {
				p771, ok := d.Parent(p770)
				return ok && ((ix.Code(p771) == 15) && func() bool { p772, ok := d.Parent(p771); return ok && (p772 == 0) }())
			}())
		}())
	}()) || ((ix.Code(node) == 93) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p773, ok := d.Parent(node)
		return ok && ((ix.Code(p773) == 94) && func() bool {
			p774, ok := d.Parent(p773)
			return ok && ((ix.Code(p774) == 95) && func() bool {
				p775, ok := d.Parent(p774)
				return ok && ((ix.Code(p775) == 14) && func() bool { p776, ok := d.Parent(p775); return ok && (p776 == 0) }())
			}())
		}())
	}())
}

func r83(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DE-R-010] cbc:CityName[boolean(normalize-space(.))]
	if !(rt.Exists(rt.Filter(ix.Children(c0, 58), func(p777 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p777)) != "") }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-010", Flag: "fatal", Message: "[DE-R-010]-If both supplier and customer are located in Germany, the element \"Deliver to city\" (BT-77) shall be provided if the group \"DELIVER TO ADDRESS\" (BG-15) is delivered.", Location: d.Location(c0)})
	}
	// [DE-R-011] cbc:PostalZone[boolean(normalize-space(.))]
	if !(rt.Exists(rt.Filter(ix.Children(c0, 59), func(p778 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p778)) != "") }))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-011", Flag: "fatal", Message: "[DE-R-011]-If both supplier and customer are located in Germany, the element \"Deliver to post code\" (BT-78) shall be provided if the group \"DELIVER TO ADDRESS\" (BG-15) is delivered.", Location: d.Location(c0)})
	}
}

// contexte : (/ubl-invoice:Invoice/cac:PaymentMeans[normalize-space(cbc:PaymentMeansCode) = ('30','58')] | /ubl-creditnote:CreditNote/cac:PaymentMeans[normalize-space(cbc:PaymentMeansCode) = ('30','58')])[$supplierCountryIsDE and $customerCountryIsDE]
func m84(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 35) && rt.AnyStr(rt.Of("30", "58"), rt.NormalizeSpace(d.FirstString(ix.Children(node, 36))), rt.Flip(rt.Eq)) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p779, ok := d.Parent(node)
		return ok && ((ix.Code(p779) == 15) && func() bool { p780, ok := d.Parent(p779); return ok && (p780 == 0) }())
	}()) || ((ix.Code(node) == 35) && rt.AnyStr(rt.Of("30", "58"), rt.NormalizeSpace(d.FirstString(ix.Children(node, 36))), rt.Flip(rt.Eq)) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p781, ok := d.Parent(node)
		return ok && ((ix.Code(p781) == 14) && func() bool { p782, ok := d.Parent(p781); return ok && (p782 == 0) }())
	}())
}

func r84(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DE-R-019] not(normalize-space(cbc:PaymentMeansCode) = '58') or                     matches(normalize-space(replace(cac:PayeeFinancialAccount/cbc:ID, '([ \n\r\t\s])', '')), '^[A-Z]{2}[0-9]{2}[a-zA-Z0-9]{0,30}$') and                     xs:integer(string-join(for $cp in string-to-codepoints(concat(substring(normalize-space(replace(cac:PayeeFinancialAccount/cbc:ID, '([ \n\r\t\s])', '')),5),upper-case(substring(normalize-space(replace(cac:PayeeFinancialAccount/cbc:ID, '([ \n\r\t\s])', '')),1,2)),substring(normalize-space(replace(cac:PayeeFinancialAccount/cbc:ID, '([ \n\r\t\s])', '')),3,2))) return  (if($cp > 64) then string($cp - 55) else  string($cp - 48)),'')) mod 97 = 1
	if !(!rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 36))), "58", rt.Eq) || (re28.MatchString(rt.NormalizeSpace(rt.Replace(d.FirstString(rt.FlatMap(ix.Children(c0, 62), func(n783 rt.Node) iter.Seq[rt.Node] { return ix.Children(n783, 6) })), re27, ""))) && rt.CmpNum(rt.Mod(rt.ParseInt(rt.StringJoin(rt.Map(rt.Codepoints((rt.Substring(rt.NormalizeSpace(rt.Replace(d.FirstString(rt.FlatMap(ix.Children(c0, 62), func(n784 rt.Node) iter.Seq[rt.Node] { return ix.Children(n784, 6) })), re27, "")), rt.DecInt(5), false, rt.Dec{})+rt.UpperCase(rt.Substring(rt.NormalizeSpace(rt.Replace(d.FirstString(rt.FlatMap(ix.Children(c0, 62), func(n785 rt.Node) iter.Seq[rt.Node] { return ix.Children(n785, 6) })), re27, "")), rt.DecInt(1), true, rt.DecInt(2)))+rt.Substring(rt.NormalizeSpace(rt.Replace(d.FirstString(rt.FlatMap(ix.Children(c0, 62), func(n786 rt.Node) iter.Seq[rt.Node] { return ix.Children(n786, 6) })), re27, "")), rt.DecInt(3), true, rt.DecInt(2)))), func(v787 rt.Dec) string {
		return func() string {
			if rt.CmpNum(v787, rt.DecInt(64), rt.Gt) {
				return rt.NumToStr(rt.Sub(v787, rt.DecInt(55)))
			}
			return rt.NumToStr(rt.Sub(v787, rt.DecInt(48)))
		}()
	}), "")), rt.DecInt(97)), rt.DecInt(1), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-019", Flag: "warning", Message: "[DE-R-019]-If both supplier and customer are located in Germany, the element \"Payment account identifier\" (BT-84) SHOULD contain a valid IBAN if code 58 SEPA is provided in \"Payment means type code\" (BT-81).", Location: d.Location(c0)})
	}
	// [DE-R-023-1] cac:PayeeFinancialAccount
	if !(rt.Exists(ix.Children(c0, 62))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-023-1", Flag: "fatal", Message: "[DE-R-023-1]-If both supplier and customer are German, if \"Payment means type code\" (BT-81) contains a code for credit transfer (30, 58), \"CREDIT TRANSFER\" (BG-17) shall be provided.", Location: d.Location(c0)})
	}
	// [DE-R-023-2] not(cac:CardAccount) and                     not(cac:PaymentMandate)
	if !(!rt.Exists(ix.Children(c0, 96)) && !rt.Exists(ix.Children(c0, 37))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-023-2", Flag: "fatal", Message: "[DE-R-023-2]-If both supplier and customer are located in Germany, and if \"Payment means type code\" (BT-81) contains a code for credit transfer (30, 58), BG-18 and BG-19 shall not be provided.", Location: d.Location(c0)})
	}
}

// contexte : (/ubl-invoice:Invoice/cac:PaymentMeans[normalize-space(cbc:PaymentMeansCode) = ('48','54','55')] |/ubl-creditnote:CreditNote/cac:PaymentMeans[normalize-space(cbc:PaymentMeansCode) = ('48','54','55')])[$supplierCountryIsDE and $customerCountryIsDE]
func m85(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 35) && rt.AnyStr(rt.Of("48", "54", "55"), rt.NormalizeSpace(d.FirstString(ix.Children(node, 36))), rt.Flip(rt.Eq)) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p788, ok := d.Parent(node)
		return ok && ((ix.Code(p788) == 15) && func() bool { p789, ok := d.Parent(p788); return ok && (p789 == 0) }())
	}()) || ((ix.Code(node) == 35) && rt.AnyStr(rt.Of("48", "54", "55"), rt.NormalizeSpace(d.FirstString(ix.Children(node, 36))), rt.Flip(rt.Eq)) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p790, ok := d.Parent(node)
		return ok && ((ix.Code(p790) == 14) && func() bool { p791, ok := d.Parent(p790); return ok && (p791 == 0) }())
	}())
}

func r85(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DE-R-024-1] cac:CardAccount
	if !(rt.Exists(ix.Children(c0, 96))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-024-1", Flag: "fatal", Message: "[DE-R-024-1]-If both supplier and customer are located in Germany, and if \"Payment means type code\" (BT-81) contains a code for payment card (48, 54, 55), \"PAYMENT CARD INFORMATION\" (BG-18) shall be provided.", Location: d.Location(c0)})
	}
	// [DE-R-024-2] not(cac:PayeeFinancialAccount) and                     not(cac:PaymentMandate)
	if !(!rt.Exists(ix.Children(c0, 62)) && !rt.Exists(ix.Children(c0, 37))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-024-2", Flag: "fatal", Message: "[DE-R-024-2]-If both supplier and customer are located in Germany, and if \"Payment means type code\" (BT-81) contains a code for payment card (48, 54, 55), BG-17 and BG-19 shall not be provided.", Location: d.Location(c0)})
	}
}

// contexte : (/ubl-invoice:Invoice/cac:PaymentMeans[normalize-space(cbc:PaymentMeansCode) = '59'] | /ubl-creditnote:CreditNote/cac:PaymentMeans[normalize-space(cbc:PaymentMeansCode) = '59'])[$supplierCountryIsDE and $customerCountryIsDE]
func m86(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 35) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 36))), "59", rt.Eq) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p792, ok := d.Parent(node)
		return ok && ((ix.Code(p792) == 15) && func() bool { p793, ok := d.Parent(p792); return ok && (p793 == 0) }())
	}()) || ((ix.Code(node) == 35) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 36))), "59", rt.Eq) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p794, ok := d.Parent(node)
		return ok && ((ix.Code(p794) == 14) && func() bool { p795, ok := d.Parent(p794); return ok && (p795 == 0) }())
	}())
}

func r86(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DE-R-020] not(normalize-space(cbc:PaymentMeansCode) = '59') or                     matches(normalize-space(replace(cac:PaymentMandate/cac:PayerFinancialAccount/cbc:ID, '([ \n\r\t\s])', '')), '^[A-Z]{2}[0-9]{2}[a-zA-Z0-9]{0,30}$') and                     xs:decimal(string-join(for $cp in string-to-codepoints(concat(substring(normalize-space(replace(cac:PaymentMandate/cac:PayerFinancialAccount/cbc:ID, '([ \n\r\t\s])', '')),5),upper-case(substring(normalize-space(replace(cac:PaymentMandate/cac:PayerFinancialAccount/cbc:ID, '([ \n\r\t\s])', '')),1,2)),substring(normalize-space(replace(cac:PaymentMandate/cac:PayerFinancialAccount/cbc:ID, '([ \n\r\t\s])', '')),3,2))) return  (if($cp > 64) then string($cp - 55) else  string($cp - 48)),'')) mod 97 = 1
	if !(!rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 36))), "59", rt.Eq) || (re28.MatchString(rt.NormalizeSpace(rt.Replace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 37), func(n796 rt.Node) iter.Seq[rt.Node] { return ix.Children(n796, 64) }), func(n797 rt.Node) iter.Seq[rt.Node] { return ix.Children(n797, 6) })), re27, ""))) && rt.CmpNum(rt.Mod(rt.ParseDec(rt.StringJoin(rt.Map(rt.Codepoints((rt.Substring(rt.NormalizeSpace(rt.Replace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 37), func(n798 rt.Node) iter.Seq[rt.Node] { return ix.Children(n798, 64) }), func(n799 rt.Node) iter.Seq[rt.Node] { return ix.Children(n799, 6) })), re27, "")), rt.DecInt(5), false, rt.Dec{})+rt.UpperCase(rt.Substring(rt.NormalizeSpace(rt.Replace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 37), func(n800 rt.Node) iter.Seq[rt.Node] { return ix.Children(n800, 64) }), func(n801 rt.Node) iter.Seq[rt.Node] { return ix.Children(n801, 6) })), re27, "")), rt.DecInt(1), true, rt.DecInt(2)))+rt.Substring(rt.NormalizeSpace(rt.Replace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 37), func(n802 rt.Node) iter.Seq[rt.Node] { return ix.Children(n802, 64) }), func(n803 rt.Node) iter.Seq[rt.Node] { return ix.Children(n803, 6) })), re27, "")), rt.DecInt(3), true, rt.DecInt(2)))), func(v804 rt.Dec) string {
		return func() string {
			if rt.CmpNum(v804, rt.DecInt(64), rt.Gt) {
				return rt.NumToStr(rt.Sub(v804, rt.DecInt(55)))
			}
			return rt.NumToStr(rt.Sub(v804, rt.DecInt(48)))
		}()
	}), "")), rt.DecInt(97)), rt.DecInt(1), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-020", Flag: "warning", Message: "[DE-R-020]-If both supplier and customer are located in Germany, the element \"Debited account identifier\" (BT-91) SHOULD contain a valid IBAN if code 59 SEPA is provided in \"Payment means type code\" (BT-81).", Location: d.Location(c0)})
	}
	// [DE-R-025-1] cac:PaymentMandate
	if !(rt.Exists(ix.Children(c0, 37))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-025-1", Flag: "fatal", Message: "[DE-R-025-1]-If both supplier and customer are located in Germany, and if \"Payment means type code\" (BT-81) contains a code for direct debit (59), \"DIRECT DEBIT\" (BG-19) shall be provided.", Location: d.Location(c0)})
	}
	// [DE-R-025-2] not(cac:PayeeFinancialAccount) and                     not(cac:CardAccount)
	if !(!rt.Exists(ix.Children(c0, 62)) && !rt.Exists(ix.Children(c0, 96))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-025-2", Flag: "fatal", Message: "[DE-R-025-2]-If both supplier and customer are located in Germany, and if \"Payment means type code\" (BT-81) contains a code for direct debit (59), BG-17 and BG-18 shall not be provided.", Location: d.Location(c0)})
	}
}

// contexte : (/ubl-invoice:Invoice/cac:TaxTotal/cac:TaxSubtotal | /ubl-creditnote:CreditNote/cac:TaxTotal/cac:TaxSubtotal)[$supplierCountryIsDE and $customerCountryIsDE]
func m87(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p805, ok := d.Parent(node)
		return ok && ((ix.Code(p805) == 23) && func() bool {
			p806, ok := d.Parent(p805)
			return ok && ((ix.Code(p806) == 15) && func() bool { p807, ok := d.Parent(p806); return ok && (p807 == 0) }())
		}())
	}()) || ((ix.Code(node) == 24) && (g.g_supplierCountryIsDE && g.g_customerCountryIsDE) && func() bool {
		p808, ok := d.Parent(node)
		return ok && ((ix.Code(p808) == 23) && func() bool {
			p809, ok := d.Parent(p808)
			return ok && ((ix.Code(p809) == 14) && func() bool { p810, ok := d.Parent(p809); return ok && (p810 == 0) }())
		}())
	}())
}

func r87(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [DE-R-014] cac:TaxCategory/cbc:Percent[boolean(normalize-space(.))]
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n811 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n811, 73), func(p812 rt.Node) bool { return (rt.NormalizeSpace(d.StringValue(p812)) != "") })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "DE-R-014", Flag: "fatal", Message: "[DE-R-014]-If both supplier and customer are located in Germany, the element \"VAT category rate\" (BT-119) shall be provided.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice[$supplierCountry = 'SK' and $customerCountry = 'SK']
func m88(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && (rt.CmpStr(g.g_supplierCountry, "SK", rt.Eq) && rt.CmpStr(g.g_customerCountry, "SK", rt.Eq)))
}

func r88(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [SK-R-001] not(normalize-space(cbc:InvoiceTypeCode) = '384') or cac:BillingReference
	if !(!rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 80))), "384", rt.Eq) || rt.Exists(ix.Children(c0, 83))) {
		*out = append(*out, rt.ValidationError{ID: "SK-R-001", Flag: "warning", Message: "[SK-R-001]-If both supplier and customer are located in Slovakia, and if \"Invoice type code\" (BT-3) contains the code 384 (Corrected invoice), \"Preceding invoice reference\" (BG-3) SHOULD be provided at least once.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EmbeddedDocumentBinaryObject[@mimeCode]
func m89(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 88) && rt.Exists(d.AttrSeq(node, "", "mimeCode")))
}

func r89(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-CL001]            some $code in $MIMECODE             satisfies @mimeCode = $code
	if !(rt.Any(rt.SliceSeq(g.p14_MIMECODE), func(v813 string) bool { return rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), v813, rt.Eq) })) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-CL001", Flag: "fatal", Message: "[PEPPOL-EN16931-CL001]-Mime code MUST be according to subset of IANA code list.", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator = 'false']/cbc:AllowanceChargeReasonCode
func m90(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 69) && func() bool {
		p814, ok := d.Parent(node)
		return ok && ((ix.Code(p814) == 28) && rt.AnyStr(d.Strings(ix.Children(p814, 34)), "false", rt.Eq))
	}())
}

func r90(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-CL002]            some $code in $UNCL5189             satisfies normalize-space(text()) = $code
	if !(rt.Any(rt.SliceSeq(g.p14_UNCL5189), func(v815 string) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.Filter(d.Children(c0), func(x816 rt.Node) bool { return d.IsText(x816) }))), v815, rt.Eq)
	})) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-CL002", Flag: "fatal", Message: "[PEPPOL-EN16931-CL002]-Reason code MUST be according to subset of UNCL 5189 D.16B.", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator = 'true']/cbc:AllowanceChargeReasonCode
func m91(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 69) && func() bool {
		p817, ok := d.Parent(node)
		return ok && ((ix.Code(p817) == 28) && rt.AnyStr(d.Strings(ix.Children(p817, 34)), "true", rt.Eq))
	}())
}

func r91(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-CL003]            some $code in $UNCL7161             satisfies normalize-space(text()) = $code
	if !(rt.Any(rt.SliceSeq(g.p14_UNCL7161), func(v818 string) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.Filter(d.Children(c0), func(x819 rt.Node) bool { return d.IsText(x819) }))), v818, rt.Eq)
	})) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-CL003", Flag: "fatal", Message: "[PEPPOL-EN16931-CL003]-Reason code MUST be according to UNCL 7161 D.16B.", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoicePeriod/cbc:DescriptionCode
func m92(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 97) && func() bool { p820, ok := d.Parent(node); return ok && (ix.Code(p820) == 49) }())
}

func r92(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-CL006]            some $code in $UNCL2005             satisfies normalize-space(text()) = $code
	if !(rt.Any(rt.SliceSeq(g.p14_UNCL2005), func(v821 string) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.Filter(d.Children(c0), func(x822 rt.Node) bool { return d.IsText(x822) }))), v821, rt.Eq)
	})) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-CL006", Flag: "fatal", Message: "[PEPPOL-EN16931-CL006]-Invoice period description code MUST be according to UNCL 2005 D.16B.", Location: d.Location(c0)})
	}
}

// contexte : cbc:Amount | cbc:BaseAmount | cbc:PriceAmount | cbc:TaxAmount | cbc:TaxableAmount | cbc:LineExtensionAmount | cbc:TaxExclusiveAmount | cbc:TaxInclusiveAmount | cbc:AllowanceTotalAmount | cbc:ChargeTotalAmount | cbc:PrepaidAmount | cbc:PayableRoundingAmount | cbc:PayableAmount
func m93(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 33) || (ix.Code(node) == 30) || (ix.Code(node) == 38) || (ix.Code(node) == 26) || (ix.Code(node) == 39) || (ix.Code(node) == 40) || (ix.Code(node) == 41) || (ix.Code(node) == 42) || (ix.Code(node) == 43) || (ix.Code(node) == 44) || (ix.Code(node) == 45) || (ix.Code(node) == 46) || (ix.Code(node) == 47)
}

func r93(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-CL007]            some $code in $ISO4217             satisfies @currencyID = $code
	if !(rt.Any(rt.SliceSeq(g.p14_ISO4217), func(v823 string) bool { return rt.AnyStr(d.AttrSeq(c0, "", "currencyID"), v823, rt.Eq) })) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-CL007", Flag: "fatal", Message: "[PEPPOL-EN16931-CL007]-Currency code must be according to ISO 4217:2005", Location: d.Location(c0)})
	}
}

// contexte : cbc:InvoiceTypeCode
func m94(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 80)
}

func r94(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-P0100]            not($profile = ('01','02')) or (some $code in tokenize('71 80 82 84 102 218 219 326 331 380 382 383 384 386 388 389 393 395 553 575 623 780 817 870 875 876 877', '\s')             satisfies normalize-space(text()) = $code)
	if !(!rt.AnyStr(rt.Of("01", "02"), g.g_profile, rt.Flip(rt.Eq)) || rt.Any(rt.Tokenize("71 80 82 84 102 218 219 326 331 380 382 383 384 386 388 389 393 395 553 575 623 780 817 870 875 876 877", re1), func(v824 string) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.Filter(d.Children(c0), func(x825 rt.Node) bool { return d.IsText(x825) }))), v824, rt.Eq)
	})) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-P0100", Flag: "fatal", Message: "[PEPPOL-EN16931-P0100]-Invoice type code MUST be set according to the profile.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-P0112] not(normalize-space(.) = '326' or normalize-space(.) = '384' or normalize-space(.) = '389') or ($supplierCountryIsDE and $customerCountryIsDE) or (normalize-space(.) = '384' and $supplierCountry = 'SK' and $customerCountry = 'SK')
	if !((!((rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "326", rt.Eq) || rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "384", rt.Eq)) || rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "389", rt.Eq)) || (g.g_supplierCountryIsDE && g.g_customerCountryIsDE)) || ((rt.CmpStr(rt.NormalizeSpace(d.StringValue(c0)), "384", rt.Eq) && rt.CmpStr(g.g_supplierCountry, "SK", rt.Eq)) && rt.CmpStr(g.g_customerCountry, "SK", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-P0112", Flag: "fatal", Message: "[PEPPOL-EN16931-P0112]-Invoice type codes 326 and 389 are only allowed when both buyer and seller are German organizations. Invoice type code 384 is only allowed when both buyer and seller are German organizations or both are Slovak organizations.", Location: d.Location(c0)})
	}
}

// contexte : cbc:CreditNoteTypeCode
func m95(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 81)
}

func r95(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-P0101]            not($profile = ('01','02')) or (some $code in tokenize('381 396 81 83 532', '\s')             satisfies normalize-space(text()) = $code)
	if !(!rt.AnyStr(rt.Of("01", "02"), g.g_profile, rt.Flip(rt.Eq)) || rt.Any(rt.Tokenize("381 396 81 83 532", re1), func(v826 string) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.Filter(d.Children(c0), func(x827 rt.Node) bool { return d.IsText(x827) }))), v826, rt.Eq)
	})) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-P0101", Flag: "fatal", Message: "[PEPPOL-EN16931-P0101]-Credit note type code MUST be set according to the profile.", Location: d.Location(c0)})
	}
}

// contexte : cbc:IssueDate | cbc:DueDate | cbc:TaxPointDate | cbc:StartDate | cbc:EndDate | cbc:ActualDeliveryDate
func m96(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 16) || (ix.Code(node) == 82) || (ix.Code(node) == 98) || (ix.Code(node) == 48) || (ix.Code(node) == 50) || (ix.Code(node) == 99)
}

func r96(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-F001] string-length(text()) = 10 and (string(.) castable as xs:date)
	if !(rt.CmpNum(rt.StringLength(d.FirstString(rt.Filter(d.Children(c0), func(x828 rt.Node) bool { return d.IsText(x828) }))), rt.DecInt(10), rt.Eq) && rt.IsDate(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-F001", Flag: "fatal", Message: "[PEPPOL-EN16931-F001]-A date MUST be formatted YYYY-MM-DD.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID]
func m97(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && rt.Exists(d.AttrSeq(node, "", "schemeID")))
}

func r97(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-CL008]          some $code in $eaid         satisfies @schemeID = $code
	if !(rt.Any(rt.SliceSeq(g.p14_eaid), func(v829 string) bool { return rt.AnyStr(d.AttrSeq(c0, "", "schemeID"), v829, rt.Eq) })) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-CL008", Flag: "fatal", Message: "[PEPPOL-EN16931-CL008]-Electronic address identifier scheme must be from the codelist \"Electronic Address Identifier Scheme\"", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxCategory[upper-case(cbc:TaxExemptionReasonCode)='VATEX-EU-G']
func m98(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 100))), "VATEX-EU-G", rt.Eq))
}

func r98(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-P0104] normalize-space(cbc:ID)='G'
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 6))), "G", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-P0104", Flag: "fatal", Message: "[PEPPOL-EN16931-P0104]-Tax Category G MUST be used when exemption reason code is VATEX-EU-G", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxCategory[upper-case(cbc:TaxExemptionReasonCode)='VATEX-EU-O']
func m99(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 100))), "VATEX-EU-O", rt.Eq))
}

func r99(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-P0105] normalize-space(cbc:ID)='O'
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 6))), "O", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-P0105", Flag: "fatal", Message: "[PEPPOL-EN16931-P0105]-Tax Category O MUST be used when exemption reason code is VATEX-EU-O", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxCategory[upper-case(cbc:TaxExemptionReasonCode)='VATEX-EU-IC']
func m100(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 100))), "VATEX-EU-IC", rt.Eq))
}

func r100(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-P0106] normalize-space(cbc:ID)='K'
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 6))), "K", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-P0106", Flag: "fatal", Message: "[PEPPOL-EN16931-P0106]-Tax Category K MUST be used when exemption reason code is VATEX-EU-IC", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxCategory[upper-case(cbc:TaxExemptionReasonCode)='VATEX-EU-AE']
func m101(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 100))), "VATEX-EU-AE", rt.Eq))
}

func r101(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-P0107] normalize-space(cbc:ID)='AE'
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 6))), "AE", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-P0107", Flag: "fatal", Message: "[PEPPOL-EN16931-P0107]-Tax Category AE MUST be used when exemption reason code is VATEX-EU-AE", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxCategory[upper-case(cbc:TaxExemptionReasonCode)='VATEX-EU-D']
func m102(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 100))), "VATEX-EU-D", rt.Eq))
}

func r102(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-P0108] normalize-space(cbc:ID)='E'
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 6))), "E", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-P0108", Flag: "fatal", Message: "[PEPPOL-EN16931-P0108]-Tax Category E MUST be used when exemption reason code is VATEX-EU-D", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxCategory[upper-case(cbc:TaxExemptionReasonCode)='VATEX-EU-F']
func m103(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 100))), "VATEX-EU-F", rt.Eq))
}

func r103(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-P0109] normalize-space(cbc:ID)='E'
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 6))), "E", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-P0109", Flag: "fatal", Message: "[PEPPOL-EN16931-P0109]-Tax Category E MUST be used when exemption reason code is VATEX-EU-F", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxCategory[upper-case(cbc:TaxExemptionReasonCode)='VATEX-EU-I']
func m104(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 100))), "VATEX-EU-I", rt.Eq))
}

func r104(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-P0110] normalize-space(cbc:ID)='E'
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 6))), "E", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-P0110", Flag: "fatal", Message: "[PEPPOL-EN16931-P0110]-Tax Category E MUST be used when exemption reason code is VATEX-EU-I", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxCategory[upper-case(cbc:TaxExemptionReasonCode)='VATEX-EU-J']
func m105(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 100))), "VATEX-EU-J", rt.Eq))
}

func r105(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-P0111] normalize-space(cbc:ID)='E'
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 6))), "E", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-P0111", Flag: "fatal", Message: "[PEPPOL-EN16931-P0111]-Tax Category E MUST be used when exemption reason code is VATEX-EU-J", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote
func m106(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 14)
}

func r106(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R205] count(cbc:CreditNoteTypeCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 81)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R205", Flag: "fatal", Message: "[PEPPOL-EN16931-R205]-ubl-creditnote:CreditNote MUST contain exactly one cbc:CreditNoteTypeCode.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R206] count(cbc:CustomizationID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 22)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R206", Flag: "fatal", Message: "[PEPPOL-EN16931-R206]-ubl-creditnote:CreditNote MUST contain exactly one cbc:CustomizationID.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R207] count(cbc:DocumentCurrencyCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 13)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R207", Flag: "fatal", Message: "[PEPPOL-EN16931-R207]-ubl-creditnote:CreditNote MUST contain exactly one cbc:DocumentCurrencyCode.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R208] count(cbc:ProfileID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 1)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R208", Flag: "fatal", Message: "[PEPPOL-EN16931-R208]-ubl-creditnote:CreditNote MUST contain exactly one cbc:ProfileID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingCustomerParty
func m107(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool { p830, ok := d.Parent(node); return ok && (ix.Code(p830) == 14) }())
}

func r107(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R141] count(cac:Party) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 3)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R141", Flag: "fatal", Message: "[PEPPOL-EN16931-R141]-ubl-creditnote:CreditNote/cac:AccountingCustomerParty MUST contain exactly one cac:Party.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party
func m108(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p831, ok := d.Parent(node)
		return ok && ((ix.Code(p831) == 12) && func() bool { p832, ok := d.Parent(p831); return ok && (ix.Code(p832) == 14) }())
	}())
}

func r108(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R142] count(cac:PartyLegalEntity) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 60)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R142", Flag: "fatal", Message: "[PEPPOL-EN16931-R142]-ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party MUST contain exactly one cac:PartyLegalEntity.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R146] count(cac:PostalAddress) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R146", Flag: "fatal", Message: "[PEPPOL-EN16931-R146]-ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party MUST contain exactly one cac:PostalAddress.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R150] count(cbc:EndpointID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 27)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R150", Flag: "fatal", Message: "[PEPPOL-EN16931-R150]-ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party MUST contain exactly one cbc:EndpointID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity
func m109(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 60) && func() bool {
		p833, ok := d.Parent(node)
		return ok && ((ix.Code(p833) == 3) && func() bool {
			p834, ok := d.Parent(p833)
			return ok && ((ix.Code(p834) == 12) && func() bool { p835, ok := d.Parent(p834); return ok && (ix.Code(p835) == 14) }())
		}())
	}())
}

func r109(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R143] count(cbc:RegistrationName) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 101)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R143", Flag: "fatal", Message: "[PEPPOL-EN16931-R143]-ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity MUST contain exactly one cbc:RegistrationName.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme
func m110(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool {
		p836, ok := d.Parent(node)
		return ok && ((ix.Code(p836) == 3) && func() bool {
			p837, ok := d.Parent(p836)
			return ok && ((ix.Code(p837) == 12) && func() bool { p838, ok := d.Parent(p837); return ok && (ix.Code(p838) == 14) }())
		}())
	}())
}

func r110(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R145] count(cbc:CompanyID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 7)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R145", Flag: "fatal", Message: "[PEPPOL-EN16931-R145]-ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme MUST contain exactly one cbc:CompanyID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme
func m111(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p839, ok := d.Parent(node)
		return ok && ((ix.Code(p839) == 4) && func() bool {
			p840, ok := d.Parent(p839)
			return ok && ((ix.Code(p840) == 3) && func() bool {
				p841, ok := d.Parent(p840)
				return ok && ((ix.Code(p841) == 12) && func() bool { p842, ok := d.Parent(p841); return ok && (ix.Code(p842) == 14) }())
			}())
		}())
	}())
}

func r111(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R144] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R144", Flag: "fatal", Message: "[PEPPOL-EN16931-R144]-ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress
func m112(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p843, ok := d.Parent(node)
		return ok && ((ix.Code(p843) == 3) && func() bool {
			p844, ok := d.Parent(p843)
			return ok && ((ix.Code(p844) == 12) && func() bool { p845, ok := d.Parent(p844); return ok && (ix.Code(p845) == 14) }())
		}())
	}())
}

func r112(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R148] count(cac:Country) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 10)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R148", Flag: "fatal", Message: "[PEPPOL-EN16931-R148]-ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress MUST contain exactly one cac:Country.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country
func m113(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 10) && func() bool {
		p846, ok := d.Parent(node)
		return ok && ((ix.Code(p846) == 9) && func() bool {
			p847, ok := d.Parent(p846)
			return ok && ((ix.Code(p847) == 3) && func() bool {
				p848, ok := d.Parent(p847)
				return ok && ((ix.Code(p848) == 12) && func() bool { p849, ok := d.Parent(p848); return ok && (ix.Code(p849) == 14) }())
			}())
		}())
	}())
}

func r113(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R149] count(cbc:IdentificationCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 11)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R149", Flag: "fatal", Message: "[PEPPOL-EN16931-R149]-ubl-creditnote:CreditNote/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country MUST contain exactly one cbc:IdentificationCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingSupplierParty
func m114(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p850, ok := d.Parent(node); return ok && (ix.Code(p850) == 14) }())
}

func r114(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R151] count(cac:Party) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 3)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R151", Flag: "fatal", Message: "[PEPPOL-EN16931-R151]-ubl-creditnote:CreditNote/cac:AccountingSupplierParty MUST contain exactly one cac:Party.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party
func m115(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p851, ok := d.Parent(node)
		return ok && ((ix.Code(p851) == 2) && func() bool { p852, ok := d.Parent(p851); return ok && (ix.Code(p852) == 14) }())
	}())
}

func r115(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R152] count(cac:PartyLegalEntity) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 60)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R152", Flag: "fatal", Message: "[PEPPOL-EN16931-R152]-ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party MUST contain exactly one cac:PartyLegalEntity.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R156] count(cac:PostalAddress) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R156", Flag: "fatal", Message: "[PEPPOL-EN16931-R156]-ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party MUST contain exactly one cac:PostalAddress.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R160] count(cbc:EndpointID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 27)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R160", Flag: "fatal", Message: "[PEPPOL-EN16931-R160]-ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party MUST contain exactly one cbc:EndpointID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity
func m116(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 60) && func() bool {
		p853, ok := d.Parent(node)
		return ok && ((ix.Code(p853) == 3) && func() bool {
			p854, ok := d.Parent(p853)
			return ok && ((ix.Code(p854) == 2) && func() bool { p855, ok := d.Parent(p854); return ok && (ix.Code(p855) == 14) }())
		}())
	}())
}

func r116(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R153] count(cbc:RegistrationName) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 101)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R153", Flag: "fatal", Message: "[PEPPOL-EN16931-R153]-ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity MUST contain exactly one cbc:RegistrationName.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme
func m117(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool {
		p856, ok := d.Parent(node)
		return ok && ((ix.Code(p856) == 3) && func() bool {
			p857, ok := d.Parent(p856)
			return ok && ((ix.Code(p857) == 2) && func() bool { p858, ok := d.Parent(p857); return ok && (ix.Code(p858) == 14) }())
		}())
	}())
}

func r117(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R155] count(cbc:CompanyID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 7)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R155", Flag: "fatal", Message: "[PEPPOL-EN16931-R155]-ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme MUST contain exactly one cbc:CompanyID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme
func m118(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p859, ok := d.Parent(node)
		return ok && ((ix.Code(p859) == 4) && func() bool {
			p860, ok := d.Parent(p859)
			return ok && ((ix.Code(p860) == 3) && func() bool {
				p861, ok := d.Parent(p860)
				return ok && ((ix.Code(p861) == 2) && func() bool { p862, ok := d.Parent(p861); return ok && (ix.Code(p862) == 14) }())
			}())
		}())
	}())
}

func r118(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R154] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R154", Flag: "fatal", Message: "[PEPPOL-EN16931-R154]-ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress
func m119(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p863, ok := d.Parent(node)
		return ok && ((ix.Code(p863) == 3) && func() bool {
			p864, ok := d.Parent(p863)
			return ok && ((ix.Code(p864) == 2) && func() bool { p865, ok := d.Parent(p864); return ok && (ix.Code(p865) == 14) }())
		}())
	}())
}

func r119(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R158] count(cac:Country) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 10)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R158", Flag: "fatal", Message: "[PEPPOL-EN16931-R158]-ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress MUST contain exactly one cac:Country.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country
func m120(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 10) && func() bool {
		p866, ok := d.Parent(node)
		return ok && ((ix.Code(p866) == 9) && func() bool {
			p867, ok := d.Parent(p866)
			return ok && ((ix.Code(p867) == 3) && func() bool {
				p868, ok := d.Parent(p867)
				return ok && ((ix.Code(p868) == 2) && func() bool { p869, ok := d.Parent(p868); return ok && (ix.Code(p869) == 14) }())
			}())
		}())
	}())
}

func r120(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R159] count(cbc:IdentificationCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 11)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R159", Flag: "fatal", Message: "[PEPPOL-EN16931-R159]-ubl-creditnote:CreditNote/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country MUST contain exactly one cbc:IdentificationCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference
func m121(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 78) && func() bool {
		p870, ok := d.Parent(node)
		return ok && ((ix.Code(p870) == 77) && func() bool {
			p871, ok := d.Parent(p870)
			return ok && ((ix.Code(p871) == 17) && func() bool { p872, ok := d.Parent(p871); return ok && (ix.Code(p872) == 14) }())
		}())
	}())
}

func r121(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R161] count(cbc:URI) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 79)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R161", Flag: "fatal", Message: "[PEPPOL-EN16931-R161]-ubl-creditnote:CreditNote/cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference MUST contain exactly one cbc:URI.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AllowanceCharge
func m122(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && func() bool { p873, ok := d.Parent(node); return ok && (ix.Code(p873) == 14) }())
}

func r122(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R162] count(cac:TaxCategory) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 71)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R162", Flag: "fatal", Message: "[PEPPOL-EN16931-R162]-ubl-creditnote:CreditNote/cac:AllowanceCharge MUST contain exactly one cac:TaxCategory.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AllowanceCharge/cac:TaxCategory
func m123(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && func() bool {
		p874, ok := d.Parent(node)
		return ok && ((ix.Code(p874) == 28) && func() bool { p875, ok := d.Parent(p874); return ok && (ix.Code(p875) == 14) }())
	}())
}

func r123(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R165] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R165", Flag: "fatal", Message: "[PEPPOL-EN16931-R165]-ubl-creditnote:CreditNote/cac:AllowanceCharge/cac:TaxCategory MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:AllowanceCharge/cac:TaxCategory/cac:TaxScheme
func m124(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p876, ok := d.Parent(node)
		return ok && ((ix.Code(p876) == 71) && func() bool {
			p877, ok := d.Parent(p876)
			return ok && ((ix.Code(p877) == 28) && func() bool { p878, ok := d.Parent(p877); return ok && (ix.Code(p878) == 14) }())
		}())
	}())
}

func r124(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R164] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R164", Flag: "fatal", Message: "[PEPPOL-EN16931-R164]-ubl-creditnote:CreditNote/cac:AllowanceCharge/cac:TaxCategory/cac:TaxScheme MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:BillingReference
func m125(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 83) && func() bool { p879, ok := d.Parent(node); return ok && (ix.Code(p879) == 14) }())
}

func r125(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R166] count(cac:InvoiceDocumentReference) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 84)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R166", Flag: "fatal", Message: "[PEPPOL-EN16931-R166]-ubl-creditnote:CreditNote/cac:BillingReference MUST contain exactly one cac:InvoiceDocumentReference.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:CreditNoteLine
func m126(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 32) && func() bool { p880, ok := d.Parent(node); return ok && (ix.Code(p880) == 14) }())
}

func r126(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R168] count(cac:Item) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 66)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R168", Flag: "fatal", Message: "[PEPPOL-EN16931-R168]-ubl-creditnote:CreditNote/cac:CreditNoteLine MUST contain exactly one cac:Item.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R177] count(cac:Price) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 53)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R177", Flag: "fatal", Message: "[PEPPOL-EN16931-R177]-ubl-creditnote:CreditNote/cac:CreditNoteLine MUST contain exactly one cac:Price.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R178] count(cbc:CreditedQuantity) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 52)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R178", Flag: "fatal", Message: "[PEPPOL-EN16931-R178]-ubl-creditnote:CreditNote/cac:CreditNoteLine MUST contain exactly one cbc:CreditedQuantity.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R179] count(cbc:LineExtensionAmount) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 40)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R179", Flag: "fatal", Message: "[PEPPOL-EN16931-R179]-ubl-creditnote:CreditNote/cac:CreditNoteLine MUST contain exactly one cbc:LineExtensionAmount.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:DocumentReference
func m127(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 55) && func() bool {
		p881, ok := d.Parent(node)
		return ok && ((ix.Code(p881) == 32) && func() bool { p882, ok := d.Parent(p881); return ok && (ix.Code(p882) == 14) }())
	}())
}

func r127(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R167] count(cbc:DocumentTypeCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 18)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R167", Flag: "fatal", Message: "[PEPPOL-EN16931-R167]-ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:DocumentReference MUST contain exactly one cbc:DocumentTypeCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item
func m128(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 66) && func() bool {
		p883, ok := d.Parent(node)
		return ok && ((ix.Code(p883) == 32) && func() bool { p884, ok := d.Parent(p883); return ok && (ix.Code(p884) == 14) }())
	}())
}

func r128(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R170] count(cac:ClassifiedTaxCategory) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 72)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R170", Flag: "fatal", Message: "[PEPPOL-EN16931-R170]-ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item MUST contain exactly one cac:ClassifiedTaxCategory.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R176] count(cbc:Name) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 75)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R176", Flag: "fatal", Message: "[PEPPOL-EN16931-R176]-ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item MUST contain exactly one cbc:Name.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item/cac:AdditionalItemProperty
func m129(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 102) && func() bool {
		p885, ok := d.Parent(node)
		return ok && ((ix.Code(p885) == 66) && func() bool {
			p886, ok := d.Parent(p885)
			return ok && ((ix.Code(p886) == 32) && func() bool { p887, ok := d.Parent(p886); return ok && (ix.Code(p887) == 14) }())
		}())
	}())
}

func r129(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R169] count(cbc:Value) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 103)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R169", Flag: "fatal", Message: "[PEPPOL-EN16931-R169]-ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item/cac:AdditionalItemProperty MUST contain exactly one cbc:Value.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory
func m130(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 72) && func() bool {
		p888, ok := d.Parent(node)
		return ok && ((ix.Code(p888) == 66) && func() bool {
			p889, ok := d.Parent(p888)
			return ok && ((ix.Code(p889) == 32) && func() bool { p890, ok := d.Parent(p889); return ok && (ix.Code(p890) == 14) }())
		}())
	}())
}

func r130(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R173] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R173", Flag: "fatal", Message: "[PEPPOL-EN16931-R173]-ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory/cac:TaxScheme
func m131(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p891, ok := d.Parent(node)
		return ok && ((ix.Code(p891) == 72) && func() bool {
			p892, ok := d.Parent(p891)
			return ok && ((ix.Code(p892) == 66) && func() bool {
				p893, ok := d.Parent(p892)
				return ok && ((ix.Code(p893) == 32) && func() bool { p894, ok := d.Parent(p893); return ok && (ix.Code(p894) == 14) }())
			}())
		}())
	}())
}

func r131(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R172] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R172", Flag: "fatal", Message: "[PEPPOL-EN16931-R172]-ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory/cac:TaxScheme MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item/cac:CommodityClassification
func m132(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 67) && func() bool {
		p895, ok := d.Parent(node)
		return ok && ((ix.Code(p895) == 66) && func() bool {
			p896, ok := d.Parent(p895)
			return ok && ((ix.Code(p896) == 32) && func() bool { p897, ok := d.Parent(p896); return ok && (ix.Code(p897) == 14) }())
		}())
	}())
}

func r132(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R174] count(cbc:ItemClassificationCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 68)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R174", Flag: "fatal", Message: "[PEPPOL-EN16931-R174]-ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item/cac:CommodityClassification MUST contain exactly one cbc:ItemClassificationCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item/cac:OriginCountry
func m133(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 104) && func() bool {
		p898, ok := d.Parent(node)
		return ok && ((ix.Code(p898) == 66) && func() bool {
			p899, ok := d.Parent(p898)
			return ok && ((ix.Code(p899) == 32) && func() bool { p900, ok := d.Parent(p899); return ok && (ix.Code(p900) == 14) }())
		}())
	}())
}

func r133(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R175] count(cbc:IdentificationCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 11)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R175", Flag: "fatal", Message: "[PEPPOL-EN16931-R175]-ubl-creditnote:CreditNote/cac:CreditNoteLine/cac:Item/cac:OriginCountry MUST contain exactly one cbc:IdentificationCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:Delivery/cac:DeliveryLocation/cac:Address
func m134(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 93) && func() bool {
		p901, ok := d.Parent(node)
		return ok && ((ix.Code(p901) == 94) && func() bool {
			p902, ok := d.Parent(p901)
			return ok && ((ix.Code(p902) == 95) && func() bool { p903, ok := d.Parent(p902); return ok && (ix.Code(p903) == 14) }())
		}())
	}())
}

func r134(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R181] count(cac:Country) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 10)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R181", Flag: "fatal", Message: "[PEPPOL-EN16931-R181]-ubl-creditnote:CreditNote/cac:Delivery/cac:DeliveryLocation/cac:Address MUST contain exactly one cac:Country.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:Delivery/cac:DeliveryLocation/cac:Address/cac:Country
func m135(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 10) && func() bool {
		p904, ok := d.Parent(node)
		return ok && ((ix.Code(p904) == 93) && func() bool {
			p905, ok := d.Parent(p904)
			return ok && ((ix.Code(p905) == 94) && func() bool {
				p906, ok := d.Parent(p905)
				return ok && ((ix.Code(p906) == 95) && func() bool { p907, ok := d.Parent(p906); return ok && (ix.Code(p907) == 14) }())
			}())
		}())
	}())
}

func r135(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R182] count(cbc:IdentificationCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 11)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R182", Flag: "fatal", Message: "[PEPPOL-EN16931-R182]-ubl-creditnote:CreditNote/cac:Delivery/cac:DeliveryLocation/cac:Address/cac:Country MUST contain exactly one cbc:IdentificationCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:Delivery/cac:DeliveryParty
func m136(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 105) && func() bool {
		p908, ok := d.Parent(node)
		return ok && ((ix.Code(p908) == 95) && func() bool { p909, ok := d.Parent(p908); return ok && (ix.Code(p909) == 14) }())
	}())
}

func r136(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R183] count(cac:PartyName) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 74)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R183", Flag: "fatal", Message: "[PEPPOL-EN16931-R183]-ubl-creditnote:CreditNote/cac:Delivery/cac:DeliveryParty MUST contain exactly one cac:PartyName.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:LegalMonetaryTotal
func m137(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && func() bool { p910, ok := d.Parent(node); return ok && (ix.Code(p910) == 14) }())
}

func r137(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R184] count(cbc:LineExtensionAmount) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 40)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R184", Flag: "fatal", Message: "[PEPPOL-EN16931-R184]-ubl-creditnote:CreditNote/cac:LegalMonetaryTotal MUST contain exactly one cbc:LineExtensionAmount.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R185] count(cbc:TaxExclusiveAmount) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 41)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R185", Flag: "fatal", Message: "[PEPPOL-EN16931-R185]-ubl-creditnote:CreditNote/cac:LegalMonetaryTotal MUST contain exactly one cbc:TaxExclusiveAmount.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R186] count(cbc:TaxInclusiveAmount) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 42)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R186", Flag: "fatal", Message: "[PEPPOL-EN16931-R186]-ubl-creditnote:CreditNote/cac:LegalMonetaryTotal MUST contain exactly one cbc:TaxInclusiveAmount.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:PayeeParty
func m138(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 89) && func() bool { p911, ok := d.Parent(node); return ok && (ix.Code(p911) == 14) }())
}

func r138(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R188] count(cac:PartyName) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 74)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R188", Flag: "fatal", Message: "[PEPPOL-EN16931-R188]-ubl-creditnote:CreditNote/cac:PayeeParty MUST contain exactly one cac:PartyName.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:PayeeParty/cac:PartyLegalEntity
func m139(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 60) && func() bool {
		p912, ok := d.Parent(node)
		return ok && ((ix.Code(p912) == 89) && func() bool { p913, ok := d.Parent(p912); return ok && (ix.Code(p913) == 14) }())
	}())
}

func r139(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R187] count(cbc:CompanyID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 7)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R187", Flag: "fatal", Message: "[PEPPOL-EN16931-R187]-ubl-creditnote:CreditNote/cac:PayeeParty/cac:PartyLegalEntity MUST contain exactly one cbc:CompanyID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:PaymentMeans/cac:PayeeFinancialAccount
func m140(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 62) && func() bool {
		p914, ok := d.Parent(node)
		return ok && ((ix.Code(p914) == 35) && func() bool { p915, ok := d.Parent(p914); return ok && (ix.Code(p915) == 14) }())
	}())
}

func r140(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R190] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R190", Flag: "fatal", Message: "[PEPPOL-EN16931-R190]-ubl-creditnote:CreditNote/cac:PaymentMeans/cac:PayeeFinancialAccount MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:PaymentMeans/cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch
func m141(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 63) && func() bool {
		p916, ok := d.Parent(node)
		return ok && ((ix.Code(p916) == 62) && func() bool {
			p917, ok := d.Parent(p916)
			return ok && ((ix.Code(p917) == 35) && func() bool { p918, ok := d.Parent(p917); return ok && (ix.Code(p918) == 14) }())
		}())
	}())
}

func r141(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R189] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R189", Flag: "fatal", Message: "[PEPPOL-EN16931-R189]-ubl-creditnote:CreditNote/cac:PaymentMeans/cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount
func m142(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 64) && func() bool {
		p919, ok := d.Parent(node)
		return ok && ((ix.Code(p919) == 37) && func() bool {
			p920, ok := d.Parent(p919)
			return ok && ((ix.Code(p920) == 35) && func() bool { p921, ok := d.Parent(p920); return ok && (ix.Code(p921) == 14) }())
		}())
	}())
}

func r142(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R191] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R191", Flag: "fatal", Message: "[PEPPOL-EN16931-R191]-ubl-creditnote:CreditNote/cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:PaymentTerms
func m143(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 87) && func() bool { p922, ok := d.Parent(node); return ok && (ix.Code(p922) == 14) }())
}

func r143(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R192] count(cbc:Note) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 19)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R192", Flag: "fatal", Message: "[PEPPOL-EN16931-R192]-ubl-creditnote:CreditNote/cac:PaymentTerms MUST contain exactly one cbc:Note.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:TaxRepresentativeParty
func m144(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool { p923, ok := d.Parent(node); return ok && (ix.Code(p923) == 14) }())
}

func r144(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R193] count(cac:PartyName) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 74)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R193", Flag: "fatal", Message: "[PEPPOL-EN16931-R193]-ubl-creditnote:CreditNote/cac:TaxRepresentativeParty MUST contain exactly one cac:PartyName.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R194] count(cac:PartyTaxScheme) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 4)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R194", Flag: "fatal", Message: "[PEPPOL-EN16931-R194]-ubl-creditnote:CreditNote/cac:TaxRepresentativeParty MUST contain exactly one cac:PartyTaxScheme.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R197] count(cac:PostalAddress) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R197", Flag: "fatal", Message: "[PEPPOL-EN16931-R197]-ubl-creditnote:CreditNote/cac:TaxRepresentativeParty MUST contain exactly one cac:PostalAddress.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:TaxRepresentativeParty/cac:PartyTaxScheme
func m145(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool {
		p924, ok := d.Parent(node)
		return ok && ((ix.Code(p924) == 8) && func() bool { p925, ok := d.Parent(p924); return ok && (ix.Code(p925) == 14) }())
	}())
}

func r145(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R196] count(cbc:CompanyID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 7)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R196", Flag: "fatal", Message: "[PEPPOL-EN16931-R196]-ubl-creditnote:CreditNote/cac:TaxRepresentativeParty/cac:PartyTaxScheme MUST contain exactly one cbc:CompanyID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:TaxRepresentativeParty/cac:PartyTaxScheme/cac:TaxScheme
func m146(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p926, ok := d.Parent(node)
		return ok && ((ix.Code(p926) == 4) && func() bool {
			p927, ok := d.Parent(p926)
			return ok && ((ix.Code(p927) == 8) && func() bool { p928, ok := d.Parent(p927); return ok && (ix.Code(p928) == 14) }())
		}())
	}())
}

func r146(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R195] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R195", Flag: "fatal", Message: "[PEPPOL-EN16931-R195]-ubl-creditnote:CreditNote/cac:TaxRepresentativeParty/cac:PartyTaxScheme/cac:TaxScheme MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:TaxRepresentativeParty/cac:PostalAddress
func m147(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p929, ok := d.Parent(node)
		return ok && ((ix.Code(p929) == 8) && func() bool { p930, ok := d.Parent(p929); return ok && (ix.Code(p930) == 14) }())
	}())
}

func r147(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R199] count(cac:Country) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 10)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R199", Flag: "fatal", Message: "[PEPPOL-EN16931-R199]-ubl-creditnote:CreditNote/cac:TaxRepresentativeParty/cac:PostalAddress MUST contain exactly one cac:Country.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:TaxRepresentativeParty/cac:PostalAddress/cac:Country
func m148(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 10) && func() bool {
		p931, ok := d.Parent(node)
		return ok && ((ix.Code(p931) == 9) && func() bool {
			p932, ok := d.Parent(p931)
			return ok && ((ix.Code(p932) == 8) && func() bool { p933, ok := d.Parent(p932); return ok && (ix.Code(p933) == 14) }())
		}())
	}())
}

func r148(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R200] count(cbc:IdentificationCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 11)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R200", Flag: "fatal", Message: "[PEPPOL-EN16931-R200]-ubl-creditnote:CreditNote/cac:TaxRepresentativeParty/cac:PostalAddress/cac:Country MUST contain exactly one cbc:IdentificationCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:TaxTotal/cac:TaxSubtotal
func m149(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && func() bool {
		p934, ok := d.Parent(node)
		return ok && ((ix.Code(p934) == 23) && func() bool { p935, ok := d.Parent(p934); return ok && (ix.Code(p935) == 14) }())
	}())
}

func r149(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R204] count(cbc:TaxableAmount) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 39)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R204", Flag: "fatal", Message: "[PEPPOL-EN16931-R204]-ubl-creditnote:CreditNote/cac:TaxTotal/cac:TaxSubtotal MUST contain exactly one cbc:TaxableAmount.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory
func m150(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && func() bool {
		p936, ok := d.Parent(node)
		return ok && ((ix.Code(p936) == 24) && func() bool {
			p937, ok := d.Parent(p936)
			return ok && ((ix.Code(p937) == 23) && func() bool { p938, ok := d.Parent(p937); return ok && (ix.Code(p938) == 14) }())
		}())
	}())
}

func r150(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R203] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R203", Flag: "fatal", Message: "[PEPPOL-EN16931-R203]-ubl-creditnote:CreditNote/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-creditnote:CreditNote/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cac:TaxScheme
func m151(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p939, ok := d.Parent(node)
		return ok && ((ix.Code(p939) == 71) && func() bool {
			p940, ok := d.Parent(p939)
			return ok && ((ix.Code(p940) == 24) && func() bool {
				p941, ok := d.Parent(p940)
				return ok && ((ix.Code(p941) == 23) && func() bool { p942, ok := d.Parent(p941); return ok && (ix.Code(p942) == 14) }())
			}())
		}())
	}())
}

func r151(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R202] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R202", Flag: "fatal", Message: "[PEPPOL-EN16931-R202]-ubl-creditnote:CreditNote/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cac:TaxScheme MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice
func m152(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 15)
}

func r152(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R273] count(cbc:CustomizationID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 22)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R273", Flag: "fatal", Message: "[PEPPOL-EN16931-R273]-ubl-invoice:Invoice MUST contain exactly one cbc:CustomizationID.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R274] count(cbc:DocumentCurrencyCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 13)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R274", Flag: "fatal", Message: "[PEPPOL-EN16931-R274]-ubl-invoice:Invoice MUST contain exactly one cbc:DocumentCurrencyCode.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R275] count(cbc:InvoiceTypeCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 80)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R275", Flag: "fatal", Message: "[PEPPOL-EN16931-R275]-ubl-invoice:Invoice MUST contain exactly one cbc:InvoiceTypeCode.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R276] count(cbc:ProfileID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 1)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R276", Flag: "fatal", Message: "[PEPPOL-EN16931-R276]-ubl-invoice:Invoice MUST contain exactly one cbc:ProfileID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingCustomerParty
func m153(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool { p943, ok := d.Parent(node); return ok && (ix.Code(p943) == 15) }())
}

func r153(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R210] count(cac:Party) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 3)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R210", Flag: "fatal", Message: "[PEPPOL-EN16931-R210]-ubl-invoice:Invoice/cac:AccountingCustomerParty MUST contain exactly one cac:Party.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party
func m154(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p944, ok := d.Parent(node)
		return ok && ((ix.Code(p944) == 12) && func() bool { p945, ok := d.Parent(p944); return ok && (ix.Code(p945) == 15) }())
	}())
}

func r154(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R211] count(cac:PartyLegalEntity) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 60)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R211", Flag: "fatal", Message: "[PEPPOL-EN16931-R211]-ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party MUST contain exactly one cac:PartyLegalEntity.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R215] count(cac:PostalAddress) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R215", Flag: "fatal", Message: "[PEPPOL-EN16931-R215]-ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party MUST contain exactly one cac:PostalAddress.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R219] count(cbc:EndpointID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 27)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R219", Flag: "fatal", Message: "[PEPPOL-EN16931-R219]-ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party MUST contain exactly one cbc:EndpointID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity
func m155(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 60) && func() bool {
		p946, ok := d.Parent(node)
		return ok && ((ix.Code(p946) == 3) && func() bool {
			p947, ok := d.Parent(p946)
			return ok && ((ix.Code(p947) == 12) && func() bool { p948, ok := d.Parent(p947); return ok && (ix.Code(p948) == 15) }())
		}())
	}())
}

func r155(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R212] count(cbc:RegistrationName) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 101)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R212", Flag: "fatal", Message: "[PEPPOL-EN16931-R212]-ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity MUST contain exactly one cbc:RegistrationName.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme
func m156(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool {
		p949, ok := d.Parent(node)
		return ok && ((ix.Code(p949) == 3) && func() bool {
			p950, ok := d.Parent(p949)
			return ok && ((ix.Code(p950) == 12) && func() bool { p951, ok := d.Parent(p950); return ok && (ix.Code(p951) == 15) }())
		}())
	}())
}

func r156(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R214] count(cbc:CompanyID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 7)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R214", Flag: "fatal", Message: "[PEPPOL-EN16931-R214]-ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme MUST contain exactly one cbc:CompanyID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme
func m157(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p952, ok := d.Parent(node)
		return ok && ((ix.Code(p952) == 4) && func() bool {
			p953, ok := d.Parent(p952)
			return ok && ((ix.Code(p953) == 3) && func() bool {
				p954, ok := d.Parent(p953)
				return ok && ((ix.Code(p954) == 12) && func() bool { p955, ok := d.Parent(p954); return ok && (ix.Code(p955) == 15) }())
			}())
		}())
	}())
}

func r157(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R213] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R213", Flag: "fatal", Message: "[PEPPOL-EN16931-R213]-ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress
func m158(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p956, ok := d.Parent(node)
		return ok && ((ix.Code(p956) == 3) && func() bool {
			p957, ok := d.Parent(p956)
			return ok && ((ix.Code(p957) == 12) && func() bool { p958, ok := d.Parent(p957); return ok && (ix.Code(p958) == 15) }())
		}())
	}())
}

func r158(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R217] count(cac:Country) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 10)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R217", Flag: "fatal", Message: "[PEPPOL-EN16931-R217]-ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress MUST contain exactly one cac:Country.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country
func m159(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 10) && func() bool {
		p959, ok := d.Parent(node)
		return ok && ((ix.Code(p959) == 9) && func() bool {
			p960, ok := d.Parent(p959)
			return ok && ((ix.Code(p960) == 3) && func() bool {
				p961, ok := d.Parent(p960)
				return ok && ((ix.Code(p961) == 12) && func() bool { p962, ok := d.Parent(p961); return ok && (ix.Code(p962) == 15) }())
			}())
		}())
	}())
}

func r159(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R218] count(cbc:IdentificationCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 11)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R218", Flag: "fatal", Message: "[PEPPOL-EN16931-R218]-ubl-invoice:Invoice/cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country MUST contain exactly one cbc:IdentificationCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingSupplierParty
func m160(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p963, ok := d.Parent(node); return ok && (ix.Code(p963) == 15) }())
}

func r160(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R220] count(cac:Party) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 3)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R220", Flag: "fatal", Message: "[PEPPOL-EN16931-R220]-ubl-invoice:Invoice/cac:AccountingSupplierParty MUST contain exactly one cac:Party.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party
func m161(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p964, ok := d.Parent(node)
		return ok && ((ix.Code(p964) == 2) && func() bool { p965, ok := d.Parent(p964); return ok && (ix.Code(p965) == 15) }())
	}())
}

func r161(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R221] count(cac:PartyLegalEntity) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 60)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R221", Flag: "fatal", Message: "[PEPPOL-EN16931-R221]-ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party MUST contain exactly one cac:PartyLegalEntity.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R225] count(cac:PostalAddress) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R225", Flag: "fatal", Message: "[PEPPOL-EN16931-R225]-ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party MUST contain exactly one cac:PostalAddress.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R229] count(cbc:EndpointID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 27)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R229", Flag: "fatal", Message: "[PEPPOL-EN16931-R229]-ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party MUST contain exactly one cbc:EndpointID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity
func m162(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 60) && func() bool {
		p966, ok := d.Parent(node)
		return ok && ((ix.Code(p966) == 3) && func() bool {
			p967, ok := d.Parent(p966)
			return ok && ((ix.Code(p967) == 2) && func() bool { p968, ok := d.Parent(p967); return ok && (ix.Code(p968) == 15) }())
		}())
	}())
}

func r162(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R222] count(cbc:RegistrationName) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 101)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R222", Flag: "fatal", Message: "[PEPPOL-EN16931-R222]-ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity MUST contain exactly one cbc:RegistrationName.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme
func m163(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool {
		p969, ok := d.Parent(node)
		return ok && ((ix.Code(p969) == 3) && func() bool {
			p970, ok := d.Parent(p969)
			return ok && ((ix.Code(p970) == 2) && func() bool { p971, ok := d.Parent(p970); return ok && (ix.Code(p971) == 15) }())
		}())
	}())
}

func r163(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R224] count(cbc:CompanyID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 7)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R224", Flag: "fatal", Message: "[PEPPOL-EN16931-R224]-ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme MUST contain exactly one cbc:CompanyID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme
func m164(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p972, ok := d.Parent(node)
		return ok && ((ix.Code(p972) == 4) && func() bool {
			p973, ok := d.Parent(p972)
			return ok && ((ix.Code(p973) == 3) && func() bool {
				p974, ok := d.Parent(p973)
				return ok && ((ix.Code(p974) == 2) && func() bool { p975, ok := d.Parent(p974); return ok && (ix.Code(p975) == 15) }())
			}())
		}())
	}())
}

func r164(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R223] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R223", Flag: "fatal", Message: "[PEPPOL-EN16931-R223]-ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress
func m165(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p976, ok := d.Parent(node)
		return ok && ((ix.Code(p976) == 3) && func() bool {
			p977, ok := d.Parent(p976)
			return ok && ((ix.Code(p977) == 2) && func() bool { p978, ok := d.Parent(p977); return ok && (ix.Code(p978) == 15) }())
		}())
	}())
}

func r165(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R227] count(cac:Country) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 10)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R227", Flag: "fatal", Message: "[PEPPOL-EN16931-R227]-ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress MUST contain exactly one cac:Country.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country
func m166(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 10) && func() bool {
		p979, ok := d.Parent(node)
		return ok && ((ix.Code(p979) == 9) && func() bool {
			p980, ok := d.Parent(p979)
			return ok && ((ix.Code(p980) == 3) && func() bool {
				p981, ok := d.Parent(p980)
				return ok && ((ix.Code(p981) == 2) && func() bool { p982, ok := d.Parent(p981); return ok && (ix.Code(p982) == 15) }())
			}())
		}())
	}())
}

func r166(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R228] count(cbc:IdentificationCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 11)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R228", Flag: "fatal", Message: "[PEPPOL-EN16931-R228]-ubl-invoice:Invoice/cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country MUST contain exactly one cbc:IdentificationCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference
func m167(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 78) && func() bool {
		p983, ok := d.Parent(node)
		return ok && ((ix.Code(p983) == 77) && func() bool {
			p984, ok := d.Parent(p983)
			return ok && ((ix.Code(p984) == 17) && func() bool { p985, ok := d.Parent(p984); return ok && (ix.Code(p985) == 15) }())
		}())
	}())
}

func r167(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R230] count(cbc:URI) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 79)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R230", Flag: "fatal", Message: "[PEPPOL-EN16931-R230]-ubl-invoice:Invoice/cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference MUST contain exactly one cbc:URI.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AllowanceCharge
func m168(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && func() bool { p986, ok := d.Parent(node); return ok && (ix.Code(p986) == 15) }())
}

func r168(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R231] count(cac:TaxCategory) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 71)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R231", Flag: "fatal", Message: "[PEPPOL-EN16931-R231]-ubl-invoice:Invoice/cac:AllowanceCharge MUST contain exactly one cac:TaxCategory.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AllowanceCharge/cac:TaxCategory
func m169(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && func() bool {
		p987, ok := d.Parent(node)
		return ok && ((ix.Code(p987) == 28) && func() bool { p988, ok := d.Parent(p987); return ok && (ix.Code(p988) == 15) }())
	}())
}

func r169(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R234] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R234", Flag: "fatal", Message: "[PEPPOL-EN16931-R234]-ubl-invoice:Invoice/cac:AllowanceCharge/cac:TaxCategory MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:AllowanceCharge/cac:TaxCategory/cac:TaxScheme
func m170(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p989, ok := d.Parent(node)
		return ok && ((ix.Code(p989) == 71) && func() bool {
			p990, ok := d.Parent(p989)
			return ok && ((ix.Code(p990) == 28) && func() bool { p991, ok := d.Parent(p990); return ok && (ix.Code(p991) == 15) }())
		}())
	}())
}

func r170(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R233] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R233", Flag: "fatal", Message: "[PEPPOL-EN16931-R233]-ubl-invoice:Invoice/cac:AllowanceCharge/cac:TaxCategory/cac:TaxScheme MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:BillingReference
func m171(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 83) && func() bool { p992, ok := d.Parent(node); return ok && (ix.Code(p992) == 15) }())
}

func r171(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R235] count(cac:InvoiceDocumentReference) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 84)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R235", Flag: "fatal", Message: "[PEPPOL-EN16931-R235]-ubl-invoice:Invoice/cac:BillingReference MUST contain exactly one cac:InvoiceDocumentReference.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:Delivery/cac:DeliveryLocation/cac:Address
func m172(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 93) && func() bool {
		p993, ok := d.Parent(node)
		return ok && ((ix.Code(p993) == 94) && func() bool {
			p994, ok := d.Parent(p993)
			return ok && ((ix.Code(p994) == 95) && func() bool { p995, ok := d.Parent(p994); return ok && (ix.Code(p995) == 15) }())
		}())
	}())
}

func r172(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R237] count(cac:Country) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 10)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R237", Flag: "fatal", Message: "[PEPPOL-EN16931-R237]-ubl-invoice:Invoice/cac:Delivery/cac:DeliveryLocation/cac:Address MUST contain exactly one cac:Country.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:Delivery/cac:DeliveryLocation/cac:Address/cac:Country
func m173(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 10) && func() bool {
		p996, ok := d.Parent(node)
		return ok && ((ix.Code(p996) == 93) && func() bool {
			p997, ok := d.Parent(p996)
			return ok && ((ix.Code(p997) == 94) && func() bool {
				p998, ok := d.Parent(p997)
				return ok && ((ix.Code(p998) == 95) && func() bool { p999, ok := d.Parent(p998); return ok && (ix.Code(p999) == 15) }())
			}())
		}())
	}())
}

func r173(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R238] count(cbc:IdentificationCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 11)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R238", Flag: "fatal", Message: "[PEPPOL-EN16931-R238]-ubl-invoice:Invoice/cac:Delivery/cac:DeliveryLocation/cac:Address/cac:Country MUST contain exactly one cbc:IdentificationCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:Delivery/cac:DeliveryParty
func m174(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 105) && func() bool {
		p1000, ok := d.Parent(node)
		return ok && ((ix.Code(p1000) == 95) && func() bool { p1001, ok := d.Parent(p1000); return ok && (ix.Code(p1001) == 15) }())
	}())
}

func r174(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R239] count(cac:PartyName) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 74)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R239", Flag: "fatal", Message: "[PEPPOL-EN16931-R239]-ubl-invoice:Invoice/cac:Delivery/cac:DeliveryParty MUST contain exactly one cac:PartyName.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:InvoiceLine
func m175(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 31) && func() bool { p1002, ok := d.Parent(node); return ok && (ix.Code(p1002) == 15) }())
}

func r175(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R249] count(cac:Price) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 53)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R249", Flag: "fatal", Message: "[PEPPOL-EN16931-R249]-ubl-invoice:Invoice/cac:InvoiceLine MUST contain exactly one cac:Price.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R250] count(cbc:InvoicedQuantity) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 51)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R250", Flag: "fatal", Message: "[PEPPOL-EN16931-R250]-ubl-invoice:Invoice/cac:InvoiceLine MUST contain exactly one cbc:InvoicedQuantity.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:InvoiceLine/cac:DocumentReference
func m176(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 55) && func() bool {
		p1003, ok := d.Parent(node)
		return ok && ((ix.Code(p1003) == 31) && func() bool { p1004, ok := d.Parent(p1003); return ok && (ix.Code(p1004) == 15) }())
	}())
}

func r176(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R240] count(cbc:DocumentTypeCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 18)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R240", Flag: "fatal", Message: "[PEPPOL-EN16931-R240]-ubl-invoice:Invoice/cac:InvoiceLine/cac:DocumentReference MUST contain exactly one cbc:DocumentTypeCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:InvoiceLine/cac:Item
func m177(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 66) && func() bool {
		p1005, ok := d.Parent(node)
		return ok && ((ix.Code(p1005) == 31) && func() bool { p1006, ok := d.Parent(p1005); return ok && (ix.Code(p1006) == 15) }())
	}())
}

func r177(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R242] count(cac:ClassifiedTaxCategory) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 72)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R242", Flag: "fatal", Message: "[PEPPOL-EN16931-R242]-ubl-invoice:Invoice/cac:InvoiceLine/cac:Item MUST contain exactly one cac:ClassifiedTaxCategory.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R248] count(cbc:Name) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 75)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R248", Flag: "fatal", Message: "[PEPPOL-EN16931-R248]-ubl-invoice:Invoice/cac:InvoiceLine/cac:Item MUST contain exactly one cbc:Name.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:InvoiceLine/cac:Item/cac:AdditionalItemProperty
func m178(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 102) && func() bool {
		p1007, ok := d.Parent(node)
		return ok && ((ix.Code(p1007) == 66) && func() bool {
			p1008, ok := d.Parent(p1007)
			return ok && ((ix.Code(p1008) == 31) && func() bool { p1009, ok := d.Parent(p1008); return ok && (ix.Code(p1009) == 15) }())
		}())
	}())
}

func r178(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R241] count(cbc:Value) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 103)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R241", Flag: "fatal", Message: "[PEPPOL-EN16931-R241]-ubl-invoice:Invoice/cac:InvoiceLine/cac:Item/cac:AdditionalItemProperty MUST contain exactly one cbc:Value.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory
func m179(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 72) && func() bool {
		p1010, ok := d.Parent(node)
		return ok && ((ix.Code(p1010) == 66) && func() bool {
			p1011, ok := d.Parent(p1010)
			return ok && ((ix.Code(p1011) == 31) && func() bool { p1012, ok := d.Parent(p1011); return ok && (ix.Code(p1012) == 15) }())
		}())
	}())
}

func r179(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R245] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R245", Flag: "fatal", Message: "[PEPPOL-EN16931-R245]-ubl-invoice:Invoice/cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory/cac:TaxScheme
func m180(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p1013, ok := d.Parent(node)
		return ok && ((ix.Code(p1013) == 72) && func() bool {
			p1014, ok := d.Parent(p1013)
			return ok && ((ix.Code(p1014) == 66) && func() bool {
				p1015, ok := d.Parent(p1014)
				return ok && ((ix.Code(p1015) == 31) && func() bool { p1016, ok := d.Parent(p1015); return ok && (ix.Code(p1016) == 15) }())
			}())
		}())
	}())
}

func r180(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R244] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R244", Flag: "fatal", Message: "[PEPPOL-EN16931-R244]-ubl-invoice:Invoice/cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory/cac:TaxScheme MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:InvoiceLine/cac:Item/cac:CommodityClassification
func m181(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 67) && func() bool {
		p1017, ok := d.Parent(node)
		return ok && ((ix.Code(p1017) == 66) && func() bool {
			p1018, ok := d.Parent(p1017)
			return ok && ((ix.Code(p1018) == 31) && func() bool { p1019, ok := d.Parent(p1018); return ok && (ix.Code(p1019) == 15) }())
		}())
	}())
}

func r181(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R246] count(cbc:ItemClassificationCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 68)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R246", Flag: "fatal", Message: "[PEPPOL-EN16931-R246]-ubl-invoice:Invoice/cac:InvoiceLine/cac:Item/cac:CommodityClassification MUST contain exactly one cbc:ItemClassificationCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:InvoiceLine/cac:Item/cac:OriginCountry
func m182(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 104) && func() bool {
		p1020, ok := d.Parent(node)
		return ok && ((ix.Code(p1020) == 66) && func() bool {
			p1021, ok := d.Parent(p1020)
			return ok && ((ix.Code(p1021) == 31) && func() bool { p1022, ok := d.Parent(p1021); return ok && (ix.Code(p1022) == 15) }())
		}())
	}())
}

func r182(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R247] count(cbc:IdentificationCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 11)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R247", Flag: "fatal", Message: "[PEPPOL-EN16931-R247]-ubl-invoice:Invoice/cac:InvoiceLine/cac:Item/cac:OriginCountry MUST contain exactly one cbc:IdentificationCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:LegalMonetaryTotal
func m183(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && func() bool { p1023, ok := d.Parent(node); return ok && (ix.Code(p1023) == 15) }())
}

func r183(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R252] count(cbc:LineExtensionAmount) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 40)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R252", Flag: "fatal", Message: "[PEPPOL-EN16931-R252]-ubl-invoice:Invoice/cac:LegalMonetaryTotal MUST contain exactly one cbc:LineExtensionAmount.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R253] count(cbc:TaxExclusiveAmount) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 41)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R253", Flag: "fatal", Message: "[PEPPOL-EN16931-R253]-ubl-invoice:Invoice/cac:LegalMonetaryTotal MUST contain exactly one cbc:TaxExclusiveAmount.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R254] count(cbc:TaxInclusiveAmount) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 42)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R254", Flag: "fatal", Message: "[PEPPOL-EN16931-R254]-ubl-invoice:Invoice/cac:LegalMonetaryTotal MUST contain exactly one cbc:TaxInclusiveAmount.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:PayeeParty
func m184(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 89) && func() bool { p1024, ok := d.Parent(node); return ok && (ix.Code(p1024) == 15) }())
}

func r184(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R256] count(cac:PartyName) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 74)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R256", Flag: "fatal", Message: "[PEPPOL-EN16931-R256]-ubl-invoice:Invoice/cac:PayeeParty MUST contain exactly one cac:PartyName.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:PayeeParty/cac:PartyLegalEntity
func m185(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 60) && func() bool {
		p1025, ok := d.Parent(node)
		return ok && ((ix.Code(p1025) == 89) && func() bool { p1026, ok := d.Parent(p1025); return ok && (ix.Code(p1026) == 15) }())
	}())
}

func r185(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R255] count(cbc:CompanyID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 7)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R255", Flag: "fatal", Message: "[PEPPOL-EN16931-R255]-ubl-invoice:Invoice/cac:PayeeParty/cac:PartyLegalEntity MUST contain exactly one cbc:CompanyID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:PaymentMeans/cac:PayeeFinancialAccount
func m186(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 62) && func() bool {
		p1027, ok := d.Parent(node)
		return ok && ((ix.Code(p1027) == 35) && func() bool { p1028, ok := d.Parent(p1027); return ok && (ix.Code(p1028) == 15) }())
	}())
}

func r186(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R258] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R258", Flag: "fatal", Message: "[PEPPOL-EN16931-R258]-ubl-invoice:Invoice/cac:PaymentMeans/cac:PayeeFinancialAccount MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:PaymentMeans/cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch
func m187(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 63) && func() bool {
		p1029, ok := d.Parent(node)
		return ok && ((ix.Code(p1029) == 62) && func() bool {
			p1030, ok := d.Parent(p1029)
			return ok && ((ix.Code(p1030) == 35) && func() bool { p1031, ok := d.Parent(p1030); return ok && (ix.Code(p1031) == 15) }())
		}())
	}())
}

func r187(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R257] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R257", Flag: "fatal", Message: "[PEPPOL-EN16931-R257]-ubl-invoice:Invoice/cac:PaymentMeans/cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount
func m188(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 64) && func() bool {
		p1032, ok := d.Parent(node)
		return ok && ((ix.Code(p1032) == 37) && func() bool {
			p1033, ok := d.Parent(p1032)
			return ok && ((ix.Code(p1033) == 35) && func() bool { p1034, ok := d.Parent(p1033); return ok && (ix.Code(p1034) == 15) }())
		}())
	}())
}

func r188(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R259] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R259", Flag: "fatal", Message: "[PEPPOL-EN16931-R259]-ubl-invoice:Invoice/cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:PaymentTerms
func m189(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 87) && func() bool { p1035, ok := d.Parent(node); return ok && (ix.Code(p1035) == 15) }())
}

func r189(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R260] count(cbc:Note) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 19)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R260", Flag: "fatal", Message: "[PEPPOL-EN16931-R260]-ubl-invoice:Invoice/cac:PaymentTerms MUST contain exactly one cbc:Note.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:TaxRepresentativeParty
func m190(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool { p1036, ok := d.Parent(node); return ok && (ix.Code(p1036) == 15) }())
}

func r190(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R261] count(cac:PartyName) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 74)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R261", Flag: "fatal", Message: "[PEPPOL-EN16931-R261]-ubl-invoice:Invoice/cac:TaxRepresentativeParty MUST contain exactly one cac:PartyName.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R262] count(cac:PartyTaxScheme) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 4)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R262", Flag: "fatal", Message: "[PEPPOL-EN16931-R262]-ubl-invoice:Invoice/cac:TaxRepresentativeParty MUST contain exactly one cac:PartyTaxScheme.", Location: d.Location(c0)})
	}
	// [PEPPOL-EN16931-R265] count(cac:PostalAddress) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R265", Flag: "fatal", Message: "[PEPPOL-EN16931-R265]-ubl-invoice:Invoice/cac:TaxRepresentativeParty MUST contain exactly one cac:PostalAddress.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:TaxRepresentativeParty/cac:PartyTaxScheme
func m191(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool {
		p1037, ok := d.Parent(node)
		return ok && ((ix.Code(p1037) == 8) && func() bool { p1038, ok := d.Parent(p1037); return ok && (ix.Code(p1038) == 15) }())
	}())
}

func r191(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R264] count(cbc:CompanyID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 7)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R264", Flag: "fatal", Message: "[PEPPOL-EN16931-R264]-ubl-invoice:Invoice/cac:TaxRepresentativeParty/cac:PartyTaxScheme MUST contain exactly one cbc:CompanyID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:TaxRepresentativeParty/cac:PartyTaxScheme/cac:TaxScheme
func m192(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p1039, ok := d.Parent(node)
		return ok && ((ix.Code(p1039) == 4) && func() bool {
			p1040, ok := d.Parent(p1039)
			return ok && ((ix.Code(p1040) == 8) && func() bool { p1041, ok := d.Parent(p1040); return ok && (ix.Code(p1041) == 15) }())
		}())
	}())
}

func r192(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R263] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R263", Flag: "fatal", Message: "[PEPPOL-EN16931-R263]-ubl-invoice:Invoice/cac:TaxRepresentativeParty/cac:PartyTaxScheme/cac:TaxScheme MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:TaxRepresentativeParty/cac:PostalAddress
func m193(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p1042, ok := d.Parent(node)
		return ok && ((ix.Code(p1042) == 8) && func() bool { p1043, ok := d.Parent(p1042); return ok && (ix.Code(p1043) == 15) }())
	}())
}

func r193(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R267] count(cac:Country) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 10)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R267", Flag: "fatal", Message: "[PEPPOL-EN16931-R267]-ubl-invoice:Invoice/cac:TaxRepresentativeParty/cac:PostalAddress MUST contain exactly one cac:Country.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:TaxRepresentativeParty/cac:PostalAddress/cac:Country
func m194(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 10) && func() bool {
		p1044, ok := d.Parent(node)
		return ok && ((ix.Code(p1044) == 9) && func() bool {
			p1045, ok := d.Parent(p1044)
			return ok && ((ix.Code(p1045) == 8) && func() bool { p1046, ok := d.Parent(p1045); return ok && (ix.Code(p1046) == 15) }())
		}())
	}())
}

func r194(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R268] count(cbc:IdentificationCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 11)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R268", Flag: "fatal", Message: "[PEPPOL-EN16931-R268]-ubl-invoice:Invoice/cac:TaxRepresentativeParty/cac:PostalAddress/cac:Country MUST contain exactly one cbc:IdentificationCode.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:TaxTotal/cac:TaxSubtotal
func m195(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && func() bool {
		p1047, ok := d.Parent(node)
		return ok && ((ix.Code(p1047) == 23) && func() bool { p1048, ok := d.Parent(p1047); return ok && (ix.Code(p1048) == 15) }())
	}())
}

func r195(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R272] count(cbc:TaxableAmount) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 39)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R272", Flag: "fatal", Message: "[PEPPOL-EN16931-R272]-ubl-invoice:Invoice/cac:TaxTotal/cac:TaxSubtotal MUST contain exactly one cbc:TaxableAmount.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory
func m196(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 71) && func() bool {
		p1049, ok := d.Parent(node)
		return ok && ((ix.Code(p1049) == 24) && func() bool {
			p1050, ok := d.Parent(p1049)
			return ok && ((ix.Code(p1050) == 23) && func() bool { p1051, ok := d.Parent(p1050); return ok && (ix.Code(p1051) == 15) }())
		}())
	}())
}

func r196(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R271] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R271", Flag: "fatal", Message: "[PEPPOL-EN16931-R271]-ubl-invoice:Invoice/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

// contexte : ubl-invoice:Invoice/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cac:TaxScheme
func m197(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p1052, ok := d.Parent(node)
		return ok && ((ix.Code(p1052) == 71) && func() bool {
			p1053, ok := d.Parent(p1052)
			return ok && ((ix.Code(p1053) == 24) && func() bool {
				p1054, ok := d.Parent(p1053)
				return ok && ((ix.Code(p1054) == 23) && func() bool { p1055, ok := d.Parent(p1054); return ok && (ix.Code(p1055) == 15) }())
			}())
		}())
	}())
}

func r197(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [PEPPOL-EN16931-R270] count(cbc:ID) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "PEPPOL-EN16931-R270", Flag: "fatal", Message: "[PEPPOL-EN16931-R270]-ubl-invoice:Invoice/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cac:TaxScheme MUST contain exactly one cbc:ID.", Location: d.Location(c0)})
	}
}

func dispatch(d *rt.Doc, ix *rt.Index, g *globals, n rt.Node, out *[]rt.ValidationError) {
	code := ix.Code(n)
	_ = code
	// pattern "pattern71"
	switch code {
	default:
		if m1(d, ix, g, n) {
			r1(d, ix, g, n, out)
		}
	}
	// pattern "pattern75"
	switch code {
	case 14:
		if m2(d, ix, g, n) {
			r2(d, ix, g, n, out)
		}
	}
	// pattern "pattern77"
	switch code {
	case 3:
		if m5(d, ix, g, n) {
			r5(d, ix, g, n, out)
		} else if m6(d, ix, g, n) {
			r6(d, ix, g, n, out)
		}
	case 6:
		if m17(d, ix, g, n) {
			r17(d, ix, g, n, out)
		} else if m18(d, ix, g, n) {
			r18(d, ix, g, n, out)
		} else if m19(d, ix, g, n) {
			r19(d, ix, g, n, out)
		} else if m20(d, ix, g, n) {
			r20(d, ix, g, n, out)
		} else if m21(d, ix, g, n) {
			r21(d, ix, g, n, out)
		} else if m22(d, ix, g, n) {
			r22(d, ix, g, n, out)
		} else if m24(d, ix, g, n) {
			r24(d, ix, g, n, out)
		} else if m25(d, ix, g, n) {
			r25(d, ix, g, n, out)
		} else if m27(d, ix, g, n) {
			r27(d, ix, g, n, out)
		} else if m28(d, ix, g, n) {
			r28(d, ix, g, n, out)
		} else if m29(d, ix, g, n) {
			r29(d, ix, g, n, out)
		} else if m30(d, ix, g, n) {
			r30(d, ix, g, n, out)
		} else if m31(d, ix, g, n) {
			r31(d, ix, g, n, out)
		} else if m32(d, ix, g, n) {
			r32(d, ix, g, n, out)
		} else if m34(d, ix, g, n) {
			r34(d, ix, g, n, out)
		} else if m36(d, ix, g, n) {
			r36(d, ix, g, n, out)
		}
	case 7:
		if m17(d, ix, g, n) {
			r17(d, ix, g, n, out)
		} else if m18(d, ix, g, n) {
			r18(d, ix, g, n, out)
		} else if m19(d, ix, g, n) {
			r19(d, ix, g, n, out)
		} else if m20(d, ix, g, n) {
			r20(d, ix, g, n, out)
		} else if m21(d, ix, g, n) {
			r21(d, ix, g, n, out)
		} else if m22(d, ix, g, n) {
			r22(d, ix, g, n, out)
		} else if m23(d, ix, g, n) {
			r23(d, ix, g, n, out)
		} else if m24(d, ix, g, n) {
			r24(d, ix, g, n, out)
		} else if m25(d, ix, g, n) {
			r25(d, ix, g, n, out)
		} else if m27(d, ix, g, n) {
			r27(d, ix, g, n, out)
		} else if m28(d, ix, g, n) {
			r28(d, ix, g, n, out)
		} else if m29(d, ix, g, n) {
			r29(d, ix, g, n, out)
		} else if m30(d, ix, g, n) {
			r30(d, ix, g, n, out)
		} else if m31(d, ix, g, n) {
			r31(d, ix, g, n, out)
		} else if m32(d, ix, g, n) {
			r32(d, ix, g, n, out)
		} else if m33(d, ix, g, n) {
			r33(d, ix, g, n, out)
		} else if m34(d, ix, g, n) {
			r34(d, ix, g, n, out)
		} else if m35(d, ix, g, n) {
			r35(d, ix, g, n, out)
		} else if m36(d, ix, g, n) {
			r36(d, ix, g, n, out)
		}
	case 14:
		if m3(d, ix, g, n) {
			r3(d, ix, g, n, out)
		}
	case 15:
		if m3(d, ix, g, n) {
			r3(d, ix, g, n, out)
		}
	case 25:
		if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		}
	case 26:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 27:
		if m17(d, ix, g, n) {
			r17(d, ix, g, n, out)
		} else if m18(d, ix, g, n) {
			r18(d, ix, g, n, out)
		} else if m19(d, ix, g, n) {
			r19(d, ix, g, n, out)
		} else if m20(d, ix, g, n) {
			r20(d, ix, g, n, out)
		} else if m21(d, ix, g, n) {
			r21(d, ix, g, n, out)
		} else if m22(d, ix, g, n) {
			r22(d, ix, g, n, out)
		} else if m24(d, ix, g, n) {
			r24(d, ix, g, n, out)
		} else if m25(d, ix, g, n) {
			r25(d, ix, g, n, out)
		} else if m26(d, ix, g, n) {
			r26(d, ix, g, n, out)
		} else if m27(d, ix, g, n) {
			r27(d, ix, g, n, out)
		} else if m28(d, ix, g, n) {
			r28(d, ix, g, n, out)
		} else if m29(d, ix, g, n) {
			r29(d, ix, g, n, out)
		} else if m30(d, ix, g, n) {
			r30(d, ix, g, n, out)
		} else if m31(d, ix, g, n) {
			r31(d, ix, g, n, out)
		} else if m32(d, ix, g, n) {
			r32(d, ix, g, n, out)
		} else if m34(d, ix, g, n) {
			r34(d, ix, g, n, out)
		} else if m36(d, ix, g, n) {
			r36(d, ix, g, n, out)
		}
	case 28:
		if m7(d, ix, g, n) {
			r7(d, ix, g, n, out)
		} else if m8(d, ix, g, n) {
			r8(d, ix, g, n, out)
		} else if m9(d, ix, g, n) {
			r9(d, ix, g, n, out)
		} else if m15(d, ix, g, n) {
			r15(d, ix, g, n, out)
		}
	case 30:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 31:
		if m14(d, ix, g, n) {
			r14(d, ix, g, n, out)
		}
	case 32:
		if m14(d, ix, g, n) {
			r14(d, ix, g, n, out)
		}
	case 33:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 35:
		if m10(d, ix, g, n) {
			r10(d, ix, g, n, out)
		}
	case 38:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 39:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 40:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 41:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 42:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 43:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 44:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 45:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 46:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 47:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 48:
		if m12(d, ix, g, n) {
			r12(d, ix, g, n, out)
		}
	case 50:
		if m13(d, ix, g, n) {
			r13(d, ix, g, n, out)
		}
	case 54:
		if m16(d, ix, g, n) {
			r16(d, ix, g, n, out)
		}
	}
	// pattern "pattern83"
	switch code {
	case 9:
		if m37(d, ix, g, n) {
			r37(d, ix, g, n, out)
		} else if m38(d, ix, g, n) {
			r38(d, ix, g, n, out)
		}
	}
	// pattern "pattern85"
	switch code {
	case 3:
		if m39(d, ix, g, n) {
			r39(d, ix, g, n, out)
		}
	}
	// pattern "pattern89"
	switch code {
	case 3:
		if m43(d, ix, g, n) {
			r43(d, ix, g, n, out)
		}
	case 14:
		if m40(d, ix, g, n) {
			r40(d, ix, g, n, out)
		}
	case 15:
		if m40(d, ix, g, n) {
			r40(d, ix, g, n, out)
		}
	case 28:
		if m45(d, ix, g, n) {
			r45(d, ix, g, n, out)
		}
	case 31:
		if m44(d, ix, g, n) {
			r44(d, ix, g, n, out)
		}
	case 32:
		if m44(d, ix, g, n) {
			r44(d, ix, g, n, out)
		}
	case 35:
		if m42(d, ix, g, n) {
			r42(d, ix, g, n, out)
		}
	case 56:
		if m41(d, ix, g, n) {
			r41(d, ix, g, n, out)
		}
	}
	// pattern "pattern93"
	switch code {
	case 3:
		if m47(d, ix, g, n) {
			r47(d, ix, g, n, out)
		}
	case 4:
		if m46(d, ix, g, n) {
			r46(d, ix, g, n, out)
		}
	}
	// pattern "pattern97"
	switch code {
	case 3:
		if m48(d, ix, g, n) {
			r48(d, ix, g, n, out)
		}
	case 6:
		if m52(d, ix, g, n) {
			r52(d, ix, g, n, out)
		} else if m53(d, ix, g, n) {
			r53(d, ix, g, n, out)
		}
	case 7:
		if m50(d, ix, g, n) {
			r50(d, ix, g, n, out)
		}
	case 35:
		if m54(d, ix, g, n) {
			r54(d, ix, g, n, out)
		} else if m55(d, ix, g, n) {
			r55(d, ix, g, n, out)
		}
	case 60:
		if m49(d, ix, g, n) {
			r49(d, ix, g, n, out)
		}
	case 71:
		if m51(d, ix, g, n) {
			r51(d, ix, g, n, out)
		}
	case 72:
		if m51(d, ix, g, n) {
			r51(d, ix, g, n, out)
		}
	}
	// pattern "pattern115"
	switch code {
	case 3:
		if m57(d, ix, g, n) {
			r57(d, ix, g, n, out)
		} else if m62(d, ix, g, n) {
			r62(d, ix, g, n, out)
		}
	case 6:
		if m56(d, ix, g, n) {
			r56(d, ix, g, n, out)
		} else if m60(d, ix, g, n) {
			r60(d, ix, g, n, out)
		}
	case 7:
		if m58(d, ix, g, n) {
			r58(d, ix, g, n, out)
		}
	case 14:
		if m59(d, ix, g, n) {
			r59(d, ix, g, n, out)
		}
	case 15:
		if m59(d, ix, g, n) {
			r59(d, ix, g, n, out)
		}
	case 17:
		if m61(d, ix, g, n) {
			r61(d, ix, g, n, out)
		}
	case 27:
		if m63(d, ix, g, n) {
			r63(d, ix, g, n, out)
		}
	}
	// pattern "pattern119"
	switch code {
	case 3:
		if m64(d, ix, g, n) {
			r64(d, ix, g, n, out)
		}
	case 27:
		if m65(d, ix, g, n) {
			r65(d, ix, g, n, out)
		}
	}
	// pattern "pattern123"
	switch code {
	case 12:
		if m67(d, ix, g, n) {
			r67(d, ix, g, n, out)
		}
	case 14:
		if m66(d, ix, g, n) {
			r66(d, ix, g, n, out)
		}
	case 15:
		if m66(d, ix, g, n) {
			r66(d, ix, g, n, out)
		}
	}
	// pattern "pattern127"
	switch code {
	case 7:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m72(d, ix, g, n) {
			r72(d, ix, g, n, out)
		}
	case 9:
		if m69(d, ix, g, n) {
			r69(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m73(d, ix, g, n) {
			r73(d, ix, g, n, out)
		}
	case 35:
		if m75(d, ix, g, n) {
			r75(d, ix, g, n, out)
		}
	case 61:
		if m74(d, ix, g, n) {
			r74(d, ix, g, n, out)
		}
	case 81:
		if m68(d, ix, g, n) {
			r68(d, ix, g, n, out)
		}
	case 85:
		if m76(d, ix, g, n) {
			r76(d, ix, g, n, out)
		}
	}
	// pattern "german-rules"
	switch code {
	case 2:
		if m79(d, ix, g, n) {
			r79(d, ix, g, n, out)
		}
	case 9:
		if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m82(d, ix, g, n) {
			r82(d, ix, g, n, out)
		}
	case 14:
		if m77(d, ix, g, n) {
			r77(d, ix, g, n, out)
		}
	case 15:
		if m77(d, ix, g, n) {
			r77(d, ix, g, n, out)
		}
	case 24:
		if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 35:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		}
	case 78:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		}
	case 90:
		if m81(d, ix, g, n) {
			r81(d, ix, g, n, out)
		}
	case 93:
		if m83(d, ix, g, n) {
			r83(d, ix, g, n, out)
		}
	}
	// pattern "pattern135"
	switch code {
	case 15:
		if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		}
	}
	// pattern "pattern139"
	switch code {
	case 16:
		if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
		}
	case 26:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 27:
		if m97(d, ix, g, n) {
			r97(d, ix, g, n, out)
		}
	case 30:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 33:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 38:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 39:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 40:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 41:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 42:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 43:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 44:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 45:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 46:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 47:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 48:
		if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
		}
	case 50:
		if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
		}
	case 69:
		if m90(d, ix, g, n) {
			r90(d, ix, g, n, out)
		} else if m91(d, ix, g, n) {
			r91(d, ix, g, n, out)
		}
	case 71:
		if m98(d, ix, g, n) {
			r98(d, ix, g, n, out)
		} else if m99(d, ix, g, n) {
			r99(d, ix, g, n, out)
		} else if m100(d, ix, g, n) {
			r100(d, ix, g, n, out)
		} else if m101(d, ix, g, n) {
			r101(d, ix, g, n, out)
		} else if m102(d, ix, g, n) {
			r102(d, ix, g, n, out)
		} else if m103(d, ix, g, n) {
			r103(d, ix, g, n, out)
		} else if m104(d, ix, g, n) {
			r104(d, ix, g, n, out)
		} else if m105(d, ix, g, n) {
			r105(d, ix, g, n, out)
		}
	case 80:
		if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		}
	case 81:
		if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 82:
		if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
		}
	case 88:
		if m89(d, ix, g, n) {
			r89(d, ix, g, n, out)
		}
	case 97:
		if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		}
	case 98:
		if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
		}
	case 99:
		if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
		}
	}
	// pattern "inferred-mandatory-cardinality"
	switch code {
	case 2:
		if m114(d, ix, g, n) {
			r114(d, ix, g, n, out)
		} else if m160(d, ix, g, n) {
			r160(d, ix, g, n, out)
		}
	case 3:
		if m108(d, ix, g, n) {
			r108(d, ix, g, n, out)
		} else if m115(d, ix, g, n) {
			r115(d, ix, g, n, out)
		} else if m154(d, ix, g, n) {
			r154(d, ix, g, n, out)
		} else if m161(d, ix, g, n) {
			r161(d, ix, g, n, out)
		}
	case 4:
		if m110(d, ix, g, n) {
			r110(d, ix, g, n, out)
		} else if m117(d, ix, g, n) {
			r117(d, ix, g, n, out)
		} else if m145(d, ix, g, n) {
			r145(d, ix, g, n, out)
		} else if m156(d, ix, g, n) {
			r156(d, ix, g, n, out)
		} else if m163(d, ix, g, n) {
			r163(d, ix, g, n, out)
		} else if m191(d, ix, g, n) {
			r191(d, ix, g, n, out)
		}
	case 5:
		if m111(d, ix, g, n) {
			r111(d, ix, g, n, out)
		} else if m118(d, ix, g, n) {
			r118(d, ix, g, n, out)
		} else if m124(d, ix, g, n) {
			r124(d, ix, g, n, out)
		} else if m131(d, ix, g, n) {
			r131(d, ix, g, n, out)
		} else if m146(d, ix, g, n) {
			r146(d, ix, g, n, out)
		} else if m151(d, ix, g, n) {
			r151(d, ix, g, n, out)
		} else if m157(d, ix, g, n) {
			r157(d, ix, g, n, out)
		} else if m164(d, ix, g, n) {
			r164(d, ix, g, n, out)
		} else if m170(d, ix, g, n) {
			r170(d, ix, g, n, out)
		} else if m180(d, ix, g, n) {
			r180(d, ix, g, n, out)
		} else if m192(d, ix, g, n) {
			r192(d, ix, g, n, out)
		} else if m197(d, ix, g, n) {
			r197(d, ix, g, n, out)
		}
	case 8:
		if m144(d, ix, g, n) {
			r144(d, ix, g, n, out)
		} else if m190(d, ix, g, n) {
			r190(d, ix, g, n, out)
		}
	case 9:
		if m112(d, ix, g, n) {
			r112(d, ix, g, n, out)
		} else if m119(d, ix, g, n) {
			r119(d, ix, g, n, out)
		} else if m147(d, ix, g, n) {
			r147(d, ix, g, n, out)
		} else if m158(d, ix, g, n) {
			r158(d, ix, g, n, out)
		} else if m165(d, ix, g, n) {
			r165(d, ix, g, n, out)
		} else if m193(d, ix, g, n) {
			r193(d, ix, g, n, out)
		}
	case 10:
		if m113(d, ix, g, n) {
			r113(d, ix, g, n, out)
		} else if m120(d, ix, g, n) {
			r120(d, ix, g, n, out)
		} else if m135(d, ix, g, n) {
			r135(d, ix, g, n, out)
		} else if m148(d, ix, g, n) {
			r148(d, ix, g, n, out)
		} else if m159(d, ix, g, n) {
			r159(d, ix, g, n, out)
		} else if m166(d, ix, g, n) {
			r166(d, ix, g, n, out)
		} else if m173(d, ix, g, n) {
			r173(d, ix, g, n, out)
		} else if m194(d, ix, g, n) {
			r194(d, ix, g, n, out)
		}
	case 12:
		if m107(d, ix, g, n) {
			r107(d, ix, g, n, out)
		} else if m153(d, ix, g, n) {
			r153(d, ix, g, n, out)
		}
	case 14:
		if m106(d, ix, g, n) {
			r106(d, ix, g, n, out)
		}
	case 15:
		if m152(d, ix, g, n) {
			r152(d, ix, g, n, out)
		}
	case 24:
		if m149(d, ix, g, n) {
			r149(d, ix, g, n, out)
		} else if m195(d, ix, g, n) {
			r195(d, ix, g, n, out)
		}
	case 28:
		if m122(d, ix, g, n) {
			r122(d, ix, g, n, out)
		} else if m168(d, ix, g, n) {
			r168(d, ix, g, n, out)
		}
	case 31:
		if m175(d, ix, g, n) {
			r175(d, ix, g, n, out)
		}
	case 32:
		if m126(d, ix, g, n) {
			r126(d, ix, g, n, out)
		}
	case 55:
		if m127(d, ix, g, n) {
			r127(d, ix, g, n, out)
		} else if m176(d, ix, g, n) {
			r176(d, ix, g, n, out)
		}
	case 60:
		if m109(d, ix, g, n) {
			r109(d, ix, g, n, out)
		} else if m116(d, ix, g, n) {
			r116(d, ix, g, n, out)
		} else if m139(d, ix, g, n) {
			r139(d, ix, g, n, out)
		} else if m155(d, ix, g, n) {
			r155(d, ix, g, n, out)
		} else if m162(d, ix, g, n) {
			r162(d, ix, g, n, out)
		} else if m185(d, ix, g, n) {
			r185(d, ix, g, n, out)
		}
	case 61:
		if m137(d, ix, g, n) {
			r137(d, ix, g, n, out)
		} else if m183(d, ix, g, n) {
			r183(d, ix, g, n, out)
		}
	case 62:
		if m140(d, ix, g, n) {
			r140(d, ix, g, n, out)
		} else if m186(d, ix, g, n) {
			r186(d, ix, g, n, out)
		}
	case 63:
		if m141(d, ix, g, n) {
			r141(d, ix, g, n, out)
		} else if m187(d, ix, g, n) {
			r187(d, ix, g, n, out)
		}
	case 64:
		if m142(d, ix, g, n) {
			r142(d, ix, g, n, out)
		} else if m188(d, ix, g, n) {
			r188(d, ix, g, n, out)
		}
	case 66:
		if m128(d, ix, g, n) {
			r128(d, ix, g, n, out)
		} else if m177(d, ix, g, n) {
			r177(d, ix, g, n, out)
		}
	case 67:
		if m132(d, ix, g, n) {
			r132(d, ix, g, n, out)
		} else if m181(d, ix, g, n) {
			r181(d, ix, g, n, out)
		}
	case 71:
		if m123(d, ix, g, n) {
			r123(d, ix, g, n, out)
		} else if m150(d, ix, g, n) {
			r150(d, ix, g, n, out)
		} else if m169(d, ix, g, n) {
			r169(d, ix, g, n, out)
		} else if m196(d, ix, g, n) {
			r196(d, ix, g, n, out)
		}
	case 72:
		if m130(d, ix, g, n) {
			r130(d, ix, g, n, out)
		} else if m179(d, ix, g, n) {
			r179(d, ix, g, n, out)
		}
	case 78:
		if m121(d, ix, g, n) {
			r121(d, ix, g, n, out)
		} else if m167(d, ix, g, n) {
			r167(d, ix, g, n, out)
		}
	case 83:
		if m125(d, ix, g, n) {
			r125(d, ix, g, n, out)
		} else if m171(d, ix, g, n) {
			r171(d, ix, g, n, out)
		}
	case 87:
		if m143(d, ix, g, n) {
			r143(d, ix, g, n, out)
		} else if m189(d, ix, g, n) {
			r189(d, ix, g, n, out)
		}
	case 89:
		if m138(d, ix, g, n) {
			r138(d, ix, g, n, out)
		} else if m184(d, ix, g, n) {
			r184(d, ix, g, n, out)
		}
	case 93:
		if m134(d, ix, g, n) {
			r134(d, ix, g, n, out)
		} else if m172(d, ix, g, n) {
			r172(d, ix, g, n, out)
		}
	case 102:
		if m129(d, ix, g, n) {
			r129(d, ix, g, n, out)
		} else if m178(d, ix, g, n) {
			r178(d, ix, g, n, out)
		}
	case 104:
		if m133(d, ix, g, n) {
			r133(d, ix, g, n, out)
		} else if m182(d, ix, g, n) {
			r182(d, ix, g, n, out)
		}
	case 105:
		if m136(d, ix, g, n) {
			r136(d, ix, g, n, out)
		} else if m174(d, ix, g, n) {
			r174(d, ix, g, n, out)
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
