// Code généré par sch2go — NE PAS MODIFIER.

package cdarbrfrcdvcdarwarning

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
	AssertsTotal    = 43
	AssertsCompiled = 43
)

// Unsupported liste ce que le générateur n'a pas pu traduire.
var Unsupported = []rt.Unsupported{}

var re0 = regexp.MustCompile("^[A-Za-z0-9+\\-_/]+$")
var re1 = regexp.MustCompile(" ")
var re2 = regexp.MustCompile("^20\\d{2}(0[1-9]|1[0-2])(0[1-9]|[12]\\d|3[01])$")
var re3 = regexp.MustCompile("\\s+")
var re4 = regexp.MustCompile("^\\d{14}$")
var re5 = regexp.MustCompile("^[-]?\\d{1,19}(\\.\\d{1,2})?$")
var re6 = regexp.MustCompile("\\.")
var re7 = regexp.MustCompile("^[-]?\\d{1,19}(\\.\\d{1,4})?$")
var re8 = regexp.MustCompile("^\\d{1,19}(\\.\\d{1,6})?$")
var re9 = regexp.MustCompile("^\\d{1,4}(\\.\\d{1,2})?$")

// nameCode : code entier de chaque nom qualifié utilisé par les règles.
func nameCode(ns, local string) uint16 {
	switch local {
	case "AcknowledgementDocument":
		if ns == "urn:un:unece:uncefact:data:standard:CrossDomainAcknowledgementAndResponse:100" {
			return 3
		}
	case "BusinessProcessSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 26
		}
	case "CrossDomainAcknowledgementAndResponse":
		if ns == "urn:un:unece:uncefact:data:standard:CrossDomainAcknowledgementAndResponse:100" {
			return 6
		}
	case "ExchangedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:CrossDomainAcknowledgementAndResponse:100" {
			return 8
		}
	case "ExchangedDocumentContext":
		if ns == "urn:un:unece:uncefact:data:standard:CrossDomainAcknowledgementAndResponse:100" {
			return 5
		}
	case "FormattedIssueDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 18
		}
	case "GlobalID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 10
		}
	case "GuidelineSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 4
		}
	case "ID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 7
		}
	case "IssueDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 12
		}
	case "IssuerAssignedID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 17
		}
	case "IssuerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 14
		}
	case "ProcessConditionCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 19
		}
	case "ReasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 24
		}
	case "RecipientTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 9
		}
	case "ReferenceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 2
		}
	case "RequestedActionCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 28
		}
	case "RoleCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 11
		}
	case "SenderTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 13
		}
	case "SequenceNumeric":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 25
		}
	case "SpecifiedDocumentCharacteristic":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 21
		}
	case "SpecifiedDocumentStatus":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 20
		}
	case "StatusCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 27
		}
	case "TypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 1
		}
	case "URIID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 16
		}
	case "URIUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 15
		}
	case "ValueAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 22
		}
	case "ValuePercent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 23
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
	h2v  []rt.Node
	h2ok bool
	h3v  []rt.Node
	h3ok bool
	h4v  []rt.Node
	h4ok bool
}

func newGlobals(d *rt.Doc, ix *rt.Index) *globals {
	g := &globals{d: d, ix: ix}
	return g
}

func (g *globals) h0() iter.Seq[rt.Node] {
	if !g.h0ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h0v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 6), func(n52 rt.Node) iter.Seq[rt.Node] { return ix.Children(n52, 3) }), func(n53 rt.Node) iter.Seq[rt.Node] { return ix.Children(n53, 2) }), func(n54 rt.Node) iter.Seq[rt.Node] { return ix.Children(n54, 19) }))
		g.h0ok = true
	}
	return rt.SliceSeq(g.h0v)
}

func (g *globals) h1() iter.Seq[rt.Node] {
	if !g.h1ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h1v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 6), func(n156 rt.Node) iter.Seq[rt.Node] { return ix.Children(n156, 8) }), func(n157 rt.Node) iter.Seq[rt.Node] { return ix.Children(n157, 13) }), func(n158 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n158, 10), func(p159 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p159, "", "schemeID"), "0238", rt.Eq) })
		}))
		g.h1ok = true
	}
	return rt.SliceSeq(g.h1v)
}

func (g *globals) h2() iter.Seq[rt.Node] {
	if !g.h2ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h2v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 8), func(n167 rt.Node) iter.Seq[rt.Node] { return ix.Children(n167, 13) }), func(n168 rt.Node) iter.Seq[rt.Node] { return ix.Children(n168, 10) }))
		g.h2ok = true
	}
	return rt.SliceSeq(g.h2v)
}

func (g *globals) h3() iter.Seq[rt.Node] {
	if !g.h3ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h3v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 8), func(n169 rt.Node) iter.Seq[rt.Node] { return ix.Children(n169, 13) }), func(n170 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n170, 10), func(p171 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p171, "", "schemeID"), "0238", rt.Eq) })
		}))
		g.h3ok = true
	}
	return rt.SliceSeq(g.h3v)
}

func (g *globals) h4() iter.Seq[rt.Node] {
	if !g.h4ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h4v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 8), func(n172 rt.Node) iter.Seq[rt.Node] { return ix.Children(n172, 13) }), func(n173 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n173, 10), func(p174 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p174, "", "schemeID"), "0238", rt.Eq) })
		}))
		g.h4ok = true
	}
	return rt.SliceSeq(g.h4v)
}

// xsl:function custom:is-valid-id-format
func fn_custom_is_valid_id_format(d *rt.Doc, ix *rt.Index, g *globals, p_id string) bool {
	_, _, _ = d, ix, g
	return (((re0.MatchString(rt.NormalizeSpace(p_id)) && !re1.MatchString(p_id)) && !strings.HasPrefix(p_id, " ")) && !strings.HasSuffix(p_id, " "))
}

// xsl:function custom:is-valid-date-format
func fn_custom_is_valid_date_format(d *rt.Doc, ix *rt.Index, g *globals, p_date string) bool {
	_, _, _ = d, ix, g
	v_isFormatValid_1 := re2.MatchString(p_date)
	_ = v_isFormatValid_1
	v_year_2 := rt.ParseDec(rt.Substring(p_date, rt.DecInt(1), true, rt.DecInt(4)))
	_ = v_year_2
	v_month_3 := rt.ParseDec(rt.Substring(p_date, rt.DecInt(5), true, rt.DecInt(2)))
	_ = v_month_3
	v_day_4 := rt.ParseDec(rt.Substring(p_date, rt.DecInt(7), true, rt.DecInt(2)))
	_ = v_day_4
	v_isLeapYear_5 := ((rt.CmpNum(rt.Mod(v_year_2, rt.DecInt(4)), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Mod(v_year_2, rt.DecInt(100)), rt.DecInt(0), rt.Ne)) || rt.CmpNum(rt.Mod(v_year_2, rt.DecInt(400)), rt.DecInt(0), rt.Eq))
	_ = v_isLeapYear_5
	v_maxDay_6 := func() rt.Dec {
		if rt.AnyNum(rt.Of(rt.DecInt(1), rt.DecInt(3), rt.DecInt(5), rt.DecInt(7), rt.DecInt(8), rt.DecInt(10), rt.DecInt(12)), v_month_3, rt.Flip(rt.Eq)) {
			return rt.DecInt(31)
		}
		return func() rt.Dec {
			if rt.AnyNum(rt.Of(rt.DecInt(4), rt.DecInt(6), rt.DecInt(9), rt.DecInt(11)), v_month_3, rt.Flip(rt.Eq)) {
				return rt.DecInt(30)
			}
			return func() rt.Dec {
				if rt.CmpNum(v_month_3, rt.DecInt(2), rt.Eq) && v_isLeapYear_5 {
					return rt.DecInt(29)
				}
				return func() rt.Dec {
					if rt.CmpNum(v_month_3, rt.DecInt(2), rt.Eq) {
						return rt.DecInt(28)
					}
					return rt.DecInt(0)
				}()
			}()
		}()
	}()
	_ = v_maxDay_6
	return (v_isFormatValid_1 && rt.CmpNum(v_day_4, v_maxDay_6, rt.Le))
}

// xsl:function custom:is-valid-document-type-code
func fn_custom_is_valid_document_type_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_document_type_codes_7 := "380 389 393 501 386 500 384 471 472 473 261 262 381 396 502 503"
	_ = v_document_type_codes_7
	return rt.AnyStr(rt.Tokenize(v_document_type_codes_7, re3), p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-billing-mode
func fn_custom_is_valid_billing_mode(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_billing_modes_8 := "B1 S1 M1 B2 S2 S3 M2 B4 S4 M4 S5 S6 B7 S7 B8 S8 M8 B9 S9 M9"
	_ = v_billing_modes_8
	return rt.AnyStr(rt.Tokenize(v_billing_modes_8, re3), p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:check-siret-siren-coherence
func fn_custom_check_siret_siren_coherence(d *rt.Doc, ix *rt.Index, g *globals, p_siret string, p_siren string) bool {
	_, _, _ = d, ix, g
	return (re4.MatchString(p_siret) && rt.CmpStr(rt.Substring(p_siret, rt.DecInt(1), true, rt.DecInt(9)), p_siren, rt.Eq))
}

// xsl:function custom:is-valid-bar-treatment
func fn_custom_is_valid_bar_treatment(d *rt.Doc, ix *rt.Index, g *globals, p_value string) bool {
	_, _, _ = d, ix, g
	return rt.AnyStr(rt.Of("B2B", "B2BINT", "B2C", "OUTOFSCOPE", "ARCHIVEONLY"), p_value, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-eas-code
func fn_custom_is_valid_eas_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_eas_codes_9 := "AN AQ AS AU EM 0002 0007 0009 0037 0060 0088 0096 0097 0106        0130 0135 0142 0147 0151 0154 0158 0170 0177 0183 0184 0188 0190        0191 0192 0193 0194 0195 0196 0198 0199 0200 0201 0202 0203 0204        0205 0208 0209 0210 0211 0212 0213 0215 0216 0217 0218 0221 0225        0230 0235 0240 0242 0244 0245 0246 0248        9910 9913 9914 9915 9918 9919 9920 9922 9923 9924        9925 9926 9927 9928 9929 9930 9931 9932 9933 9934 9935 9936 9937        9938 9939 9940 9941 9942 9943 9944 9945 9946 9947 9948 9949 9950        9951 9952 9953 9957 9959"
	_ = v_eas_codes_9
	return rt.AnyStr(rt.Tokenize(v_eas_codes_9, re3), p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-vat-category-code
func fn_custom_is_valid_vat_category_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_validCodes_10 := rt.Of("S", "E", "AE", "K", "G", "O", "Z")
	_ = v_validCodes_10
	return rt.AnyStr(v_validCodes_10, p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-vat-rate
func fn_custom_is_valid_vat_rate(d *rt.Doc, ix *rt.Index, g *globals, p_rate string) bool {
	_, _, _ = d, ix, g
	v_validRates_11 := rt.Of("0", "0.0", "0.00", "10", "10.0", "10.00", "13", "13.0", "13.00", "20", "20.0", "20.00", "8.5", "8.50", "19.6", "19.60", "2.1", "2.10", "5.5", "5.50", "7", "7.0", "7.00", "20.6", "20.60", "1.05", "0.9", "0.90", "1.75", "9.2", "9.20", "9.6", "9.60")
	_ = v_validRates_11
	return rt.AnyStr(v_validRates_11, p_rate, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-attachment-code
func fn_custom_is_valid_attachment_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_validCodes_12 := rt.Of("RIB", "LISIBLE", "FEUILLE_DE_STYLE", "PJA", "BORDEREAU_SUIVI", "DOCUMENT_ANNEXE", "BON_LIVRAISON", "BON_COMMANDE", "BORDEREAU_SUIVI_VALIDATION", "ETAT_ACOMPTE", "FACTURE_PAIEMENT_DIRECT")
	_ = v_validCodes_12
	return rt.AnyStr(v_validCodes_12, p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-schemeid-format
func fn_custom_is_valid_schemeid_format(d *rt.Doc, ix *rt.Index, g *globals, p_value string) bool {
	_, _, _ = d, ix, g
	return re0.MatchString(p_value)
}

// xsl:function custom:is-valid-decimal-19-2
func fn_custom_is_valid_decimal_19_2(d *rt.Doc, ix *rt.Index, g *globals, p_amount string) bool {
	_, _, _ = d, ix, g
	return (re5.MatchString(p_amount) && rt.CmpNum(rt.StringLength(rt.Replace(p_amount, re6, "")), rt.DecInt(19), rt.Le))
}

// xsl:function custom:is-valid-decimal-19-4
func fn_custom_is_valid_decimal_19_4(d *rt.Doc, ix *rt.Index, g *globals, p_quantity string) bool {
	_, _, _ = d, ix, g
	return (re7.MatchString(p_quantity) && rt.CmpNum(rt.StringLength(rt.Replace(p_quantity, re6, "")), rt.DecInt(19), rt.Le))
}

// xsl:function custom:is-valid-decimal-19-6-positive
func fn_custom_is_valid_decimal_19_6_positive(d *rt.Doc, ix *rt.Index, g *globals, p_amount string) bool {
	_, _, _ = d, ix, g
	return (re8.MatchString(p_amount) && rt.CmpNum(rt.StringLength(rt.Replace(p_amount, re6, "")), rt.DecInt(19), rt.Le))
}

// xsl:function custom:is-valid-percent-4-2-positive
func fn_custom_is_valid_percent_4_2_positive(d *rt.Doc, ix *rt.Index, g *globals, p_percent string) bool {
	_, _, _ = d, ix, g
	return (re9.MatchString(p_percent) && rt.CmpNum(rt.StringLength(rt.Replace(p_percent, re6, "")), rt.DecInt(4), rt.Le))
}

// xsl:function custom:is-valid-invoice-status-code
func fn_custom_is_valid_invoice_status_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_invoice_status_codes_13 := "200 201 202 203 204 205 206 207 208 209 210 211 212 213 214                220 221 224 225 226 227 228                250 251                300 301 400 401 500 501 601"
	_ = v_invoice_status_codes_13
	return rt.AnyStr(rt.Tokenize(v_invoice_status_codes_13, re3), p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-status-reason-code
func fn_custom_is_valid_status_reason_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_status_reason_codes_14 := "RETRAIT_MAN_SERV ST_CT_NON_DECLAR SUPPR_COMP_AVOIR TRANSF_PMNT_REGIE CONTACT_ACHTR NON_TRANSMISE JUSTIF_ABS ROUTAGE_ERR AUTRE COORD_BANC_ERR TX_TVA_ERR MONTANTTOTAL_ERR CALCUL_ERR NON_CONFORME DOUBLON DEST_INC DEST_ERR TRANSAC_INC EMMET_INC CONTRAT_TERM DOUBLE_FACT CMD_ERR ADR_ERR SIRET_ERR CODE_ROUTAGE_ERR REF_CT_ABSENT REF_ERR PU_ERR REM_ERR QTE_ERR ART_ERR MODPAI_ERR QUALITE_ERR LIVR_INCOMP REJ_SEMAN REJ_UNI REJ_COH REJ_ADR REJ_CONT_B2G REJ_REF_PJ REJ_ASS_PJ IRR_VIDE_F IRR_TYPE_F IRR_SYNTAX IRR_TAILLE_PJ IRR_NOM_PJ IRR_VID_PJ IRR_EXT_DOC IRR_TAILLE_F IRR_ANTIVIRUS IRR_NOM_F"
	_ = v_status_reason_codes_14
	return rt.AnyStr(rt.Tokenize(v_status_reason_codes_14, re3), p_code, rt.Flip(rt.Eq))
}

// xsl:function custom:is-valid-invoice-action-code
func fn_custom_is_valid_invoice_action_code(d *rt.Doc, ix *rt.Index, g *globals, p_code string) bool {
	_, _, _ = d, ix, g
	v_invoice_action_codes_15 := "NOA PIN NIN CNF CNP CNA OTH"
	_ = v_invoice_action_codes_15
	return rt.AnyStr(rt.Tokenize(v_invoice_action_codes_15, re3), p_code, rt.Flip(rt.Eq))
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:TypeCode
func m1(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 1) && func() bool {
		p16, ok := d.Parent(node)
		return ok && ((ix.Code(p16) == 2) && func() bool { p17, ok := d.Parent(p16); return ok && (ix.Code(p17) == 3) }())
	}())
}

func r1(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-04_MDT-91] custom:is-valid-document-type-code(.)
	if !(fn_custom_is_valid_document_type_code(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-04_MDT-91", Flag: "warning", Message: "[BR-FR-04/MDT-91] : Le code de type de document \"{.}\" n'est pas autorisé selon les spécifications françaises. Veuillez utiliser un code parmi ceux définis dans la documentation (ex. : 380, 389, 393, etc.).", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocumentContext/ram:GuidelineSpecifiedDocumentContextParameter
func m2(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool { p18, ok := d.Parent(node); return ok && (ix.Code(p18) == 5) }())
}

func r2(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-01_MDG-3] .
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-01_MDG-3", Flag: "warning", Message: "[BR-FR-CDV-01/MDG-3] : Le paramètre de contexte MDG-3 est obligatoire dans le document. Veuillez vous assurer que l'élément ram:GuidelineSpecifiedDocumentContextParameter est bien présent et correctement renseigné.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossDomainAcknowledgementAndResponse/rsm:ExchangedDocumentContext
func m3(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool { p19, ok := d.Parent(node); return ok && (ix.Code(p19) == 6) }())
}

func r3(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-02_MDT-3] ./ram:GuidelineSpecifiedDocumentContextParameter/ram:ID = 'urn.cpro.gouv.fr:1p0:CDV:invoice'          or (./ram:GuidelineSpecifiedDocumentContextParameter/ram:ID = 'urn.cpro.gouv.fr:1p0:CDV:einvoicingF2' and count(../rsm:ExchangedDocument/ram:RecipientTradeParty/ram:GlobalID) = 1 and ../rsm:ExchangedDocument/ram:RecipientTradeParty/ram:GlobalID[@schemeID='0238'] = '0000' and ../rsm:ExchangedDocument/ram:RecipientTradeParty/ram:RoleCode = 'DFH')
	if !(rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 4), func(n20 rt.Node) iter.Seq[rt.Node] { return ix.Children(n20, 7) })), "urn.cpro.gouv.fr:1p0:CDV:invoice", rt.Eq) || (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 4), func(n21 rt.Node) iter.Seq[rt.Node] { return ix.Children(n21, 7) })), "urn.cpro.gouv.fr:1p0:CDV:einvoicingF2", rt.Eq) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n22 rt.Node) iter.Seq[rt.Node] { return ix.Children(n22, 8) }), func(n23 rt.Node) iter.Seq[rt.Node] { return ix.Children(n23, 9) }), func(n24 rt.Node) iter.Seq[rt.Node] { return ix.Children(n24, 10) })), rt.DecInt(1), rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n25 rt.Node) iter.Seq[rt.Node] { return ix.Children(n25, 8) }), func(n26 rt.Node) iter.Seq[rt.Node] { return ix.Children(n26, 9) }), func(n27 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n27, 10), func(p28 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p28, "", "schemeID"), "0238", rt.Eq) })
	})), "0000", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n29 rt.Node) iter.Seq[rt.Node] { return ix.Children(n29, 8) }), func(n30 rt.Node) iter.Seq[rt.Node] { return ix.Children(n30, 9) }), func(n31 rt.Node) iter.Seq[rt.Node] { return ix.Children(n31, 11) })), "DFH", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-02_MDT-3", Flag: "warning", Message: "[BR-FR-CDV-02/MDT-3] : La valeur de MDT-3 doit être : - \"urn.cpro.gouv.fr:1p0:CDV:invoice\", ou - \"urn.cpro.gouv.fr:1p0:CDV:einvoicingF2\" **uniquement si** il y a un unique Destinataire (Recipent) et que c'est le PPF : GlobalID = 0000 avec @shemeId = 0238 et CodeRole = DFH. Valeurs actuelles : \"{./ram:GuidelineSpecifiedDocumentContextParameter/ram:ID}\". Nombre de Recipient : \"{count(../rsm:ExchangedDocument/ram:RecipientTradeParty/ram:GlobalID)}\" - GlobalID : \"{../rsm:ExchangedDocument/ram:RecipientTradeParty/ram:GlobalID}\" - @shemeID : \"{../rsm:ExchangedDocument/ram:RecipientTradeParty/ram:GlobalID/@schemeID}\" - CodeRole : \"{../rsm:ExchangedDocument/ram:RecipientTradeParty/ram:RoleCode}\" Veuillez corriger cette valeur pour respecter les spécifications du format CDV.", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocument
func m4(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 8)
}

func r4(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-03_MDT-4] ram:ID
	if !(rt.Exists(ix.Children(c0, 7))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-03_MDT-4", Flag: "warning", Message: "[BR-FR-CDV-03/MDT-4] : L'identifiant du document (ram:ID) est obligatoire. Veuillez vous assurer que l'élément \"ram:ID\" est bien présent dans \"rsm:ExchangedDocument\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocument/ram:IssueDateTime
func m5(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool { p32, ok := d.Parent(node); return ok && (ix.Code(p32) == 8) }())
}

func r5(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-04_MDG-4] .
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-04_MDG-4", Flag: "warning", Message: "[BR-FR-CDV-04/MDG-4] : La date d’émission du document (MDG-4) est obligatoire. Veuillez vous assurer que l’élément \"ram:IssueDateTime\" est bien présent dans \"rsm:ExchangedDocument\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocument/ram:SenderTradeParty
func m6(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 13) && func() bool { p33, ok := d.Parent(node); return ok && (ix.Code(p33) == 8) }())
}

func r6(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-05_MDG-9] .
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-05_MDG-9", Flag: "warning", Message: "[BR-FR-CDV-05/MDG-9] : Le partenaire commercial émetteur (MDG-9) est obligatoire. Veuillez vous assurer que l’élément \"ram:SenderTradeParty\" est bien présent dans \"rsm:ExchangedDocument\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocument/ram:SenderTradeParty/ram:RoleCode
func m7(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 11) && func() bool {
		p34, ok := d.Parent(node)
		return ok && ((ix.Code(p34) == 13) && func() bool { p35, ok := d.Parent(p34); return ok && (ix.Code(p35) == 8) }())
	}())
}

func r7(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-06_MDT-21] .
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-06_MDT-21", Flag: "warning", Message: "[BR-FR-CDV-06/MDT-21] : Le rôle du partenaire commercial émetteur (MDT-21) est obligatoire. Veuillez vous assurer que l’élément \"ram:RoleCode\" est bien présent dans \"rsm:ExchangedDocument/ram:SenderTradeParty\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocument/ram:IssuerTradeParty
func m8(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool { p36, ok := d.Parent(node); return ok && (ix.Code(p36) == 8) }())
}

func r8(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-07_MDT-38_yes] ../../rsm:AcknowledgementDocument/ram:TypeCode != '23' or ram:GlobalID
	if !(rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n37 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n37) }), func(n38 rt.Node) iter.Seq[rt.Node] { return ix.Children(n38, 3) }), func(n39 rt.Node) iter.Seq[rt.Node] { return ix.Children(n39, 1) })), "23", rt.Ne) || rt.Exists(ix.Children(c0, 10))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-07_MDT-38_yes", Flag: "warning", Message: "[BR-FR-CDV-07/MDT-38] : Lorsque le rôle du partenaire commercial émetteur (MDT-77) est égal à \"23\", l'identifiant (MDT-38) doit être renseigné. Veuillez vous assurer que l'élément \"ram:GlobalID\" est présent dans \"ram:IssuerTradeParty\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocument/ram:IssuerTradeParty
func m9(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool { p40, ok := d.Parent(node); return ok && (ix.Code(p40) == 8) }())
}

func r9(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-07_MDT-38_no] (../../rsm:AcknowledgementDocument/ram:TypeCode != '305' or count(../ram:RecipientTradeParty/ram:RoleCode='DFH') ge 0) or not(ram:GlobalID)
	if !((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n41 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n41) }), func(n42 rt.Node) iter.Seq[rt.Node] { return ix.Children(n42, 3) }), func(n43 rt.Node) iter.Seq[rt.Node] { return ix.Children(n43, 1) })), "305", rt.Ne) || rt.CmpNum(rt.DecInt(1), rt.DecInt(0), rt.Ge)) || !rt.Exists(ix.Children(c0, 10))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-07_MDT-38_no", Flag: "warning", Message: "[BR-FR-CDV-07/MDT-38] : Lorsque le rôle du partenaire commercial émetteur (MDT-77) est égal à \"305\", l'identifiant (MDT-38) ne doit pas être renseigné. Veuillez retirer l'élément \"ram:GlobalID\" de \"ram:IssuerTradeParty\" dans ce cas.", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocument/ram:RecipientTradeParty
func m10(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool { p46, ok := d.Parent(node); return ok && (ix.Code(p46) == 8) }())
}

func r10(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-08_MDT-73] (ram:RoleCode = 'WK' or ram:RoleCode = 'DFH') or ram:URIUniversalCommunication/ram:URIID
	if !((rt.AnyStr(d.Strings(ix.Children(c0, 11)), "WK", rt.Eq) || rt.AnyStr(d.Strings(ix.Children(c0, 11)), "DFH", rt.Eq)) || rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n47 rt.Node) iter.Seq[rt.Node] { return ix.Children(n47, 16) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-08_MDT-73", Flag: "warning", Message: "[BR-FR-CDV-08/MDT-73] : Lorsque le rôle du destinataire (MDT-59) est différent de \"WK\" ou \"DFH\", l'adresse électronique du destinataire (MDT-73) est obligatoire. Veuillez vous assurer que l’élément \"ram:URIID\" est bien présent dans \"ram:URIUniversalCommunication\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:TypeCode
func m11(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 1) && func() bool { p48, ok := d.Parent(node); return ok && (ix.Code(p48) == 3) }())
}

func r11(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-09_MDT-77] . = '23' or . = '305'
	if !(rt.CmpStr(d.StringValue(c0), "23", rt.Eq) || rt.CmpStr(d.StringValue(c0), "305", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-09_MDT-77", Flag: "warning", Message: "[BR-FR-CDV-09/MDT-77] : Le code de type de document (MDT-77) est obligatoire et doit être égal à \"23\" ou \"305\". Valeur actuelle : \"{.}\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:IssuerAssignedID
func m12(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 17) && func() bool {
		p49, ok := d.Parent(node)
		return ok && ((ix.Code(p49) == 2) && func() bool { p50, ok := d.Parent(p49); return ok && (ix.Code(p50) == 3) }())
	}())
}

func r12(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-10_MDT-87] .
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-10_MDT-87", Flag: "warning", Message: "[BR-FR-CDV-10/MDT-87] : L'identifiant de la facture référencée (MDT-87) est obligatoire. Veuillez vous assurer que l’élément \"ram:IssuerAssignedID\" est bien présent dans \"rsm:ReferenceReferencedDocument\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument
func m13(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p51, ok := d.Parent(node); return ok && (ix.Code(p51) == 3) }())
}

func r13(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-11_MDG-35] exists(ram:FormattedIssueDateTime) or /rsm:CrossDomainAcknowledgementAndResponse/rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:ProcessConditionCode = '501'
	if !(rt.Exists(ix.Children(c0, 18)) || rt.AnyStr(d.Strings(g.h0()), "501", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-11_MDG-35", Flag: "warning", Message: "[BR-FR-CDV-11/MDG-35] : La date d’émission formatée de la facture référencée (MDG-35) est obligatoire, sauf si MDT-105 (code statut) est égal à \"501\" (IRRECEVABLE).", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument
func m14(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p55, ok := d.Parent(node); return ok && (ix.Code(p55) == 3) }())
}

func r14(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-12_MDT-105] exists(ram:ProcessConditionCode)
	if !(rt.Exists(ix.Children(c0, 19))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-12_MDT-105", Flag: "warning", Message: "[BR-FR-CDV-12/MDT-105] : Le code de condition de traitement (MDT-105) est obligatoire. Veuillez vous assurer que l’élément \"ram:ProcessConditionCode\" est bien présent dans \"rsm:ReferenceReferencedDocument\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:IssuerTradeParty
func m15(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool {
		p56, ok := d.Parent(node)
		return ok && ((ix.Code(p56) == 2) && func() bool { p57, ok := d.Parent(p56); return ok && (ix.Code(p57) == 3) }())
	}())
}

func r15(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-13_MDT-129] (ram:GlobalID!='') or ../ram:ProcessConditionCode = '501'
	if !(rt.AnyStr(d.Strings(ix.Children(c0, 10)), "", rt.Ne) || rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n58 rt.Node) iter.Seq[rt.Node] { return ix.Children(n58, 19) })), "501", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-13_MDT-129", Flag: "warning", Message: "[BR-FR-CDV-13/MDT-129] : L'identifiant du vendeur émetteur de la facture (en direct ou pour son compte) (MDT-129) est obligatoire, sauf si MDT-105 est égal à \"501\". En cas de présence, une valeur au moins doit correspondre à l'Identifiant légal du VENDEUR tel que présent dans la facture en BT-30.", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-13_MDT-129-2] ram:GlobalID[@schemeID='0002']!='' or ../ram:ProcessConditionCode = '501'
	if !(rt.AnyStr(d.Strings(rt.Filter(ix.Children(c0, 10), func(p59 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p59, "", "schemeID"), "0002", rt.Eq) })), "", rt.Ne) || rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n60 rt.Node) iter.Seq[rt.Node] { return ix.Children(n60, 19) })), "501", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-13_MDT-129-2", Flag: "warning", Message: "[BR-FR-CDV-13/MDT-129-2] : WARNING - MDT-105 est différent de \"501\" et il n'y a pas de MDT-129 (ID legal du Vendeur) avec un schemeID = 0002 pour un SIREN. C'est une erreur sauf si le Vendeur n'est pas assujetti à la TVA.", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument
func m16(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p61, ok := d.Parent(node); return ok && (ix.Code(p61) == 3) }())
}

func r16(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-14_MDT-207] not(ram:ProcessConditionCode = '212') or          ((count(ram:SpecifiedDocumentStatus/ram:SpecifiedDocumentCharacteristic[ram:TypeCode = 'MEN']) ge 1 )         and (count(ram:SpecifiedDocumentStatus/ram:SpecifiedDocumentCharacteristic[ram:TypeCode = 'MEN']) = count(ram:SpecifiedDocumentStatus/ram:SpecifiedDocumentCharacteristic[ram:TypeCode = 'MEN' and ram:ValueAmount and ram:ValuePercent])))
	if !(!rt.AnyStr(d.Strings(ix.Children(c0, 19)), "212", rt.Eq) || (rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 20), func(n62 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n62, 21), func(p63 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p63, 1)), "MEN", rt.Eq) })
	})), rt.DecInt(1), rt.Ge) && rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 20), func(n64 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n64, 21), func(p65 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p65, 1)), "MEN", rt.Eq) })
	})), rt.Count(rt.FlatMap(ix.Children(c0, 20), func(n66 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n66, 21), func(p67 rt.Node) bool {
			return ((rt.AnyStr(d.Strings(ix.Children(p67, 1)), "MEN", rt.Eq) && rt.Exists(ix.Children(p67, 22))) && rt.Exists(ix.Children(p67, 23)))
		})
	})), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-14_MDT-207", Flag: "warning", Message: "[BR-FR-CDV-14/MDT-207] : Si le statut est \"Encaissé\" (MDT-105 = 212), ALORS il doit y avoir au moins 1 Bloc MDG-43 avec une valeur de MDT-207 = MEN et tous les blocs MDG-43 avec une valeur MDT-207 = \"MEN\" doivent contenir une valeur MDT-215 (Montant) et une valeur de MDT-224 (pourcentage de TVA). Veuillez vérifier la présence et le contenu de ces éléments.", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:ProcessConditionCode
func m17(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool {
		p68, ok := d.Parent(node)
		return ok && ((ix.Code(p68) == 2) && func() bool { p69, ok := d.Parent(p68); return ok && (ix.Code(p69) == 3) }())
	}())
}

func r17(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-15_MDT-113] not((.) = '210' or (.) = '213' or (.) = '501' or (.) = '207' or (.) = '206' or (.) = '208') or (((.) = '210' or (.) = '213' or (.) = '501' or (.) = '207' or (.) = '206' or (.) = '208') and ../ram:SpecifiedDocumentStatus/ram:ReasonCode)
	if !(!(((((rt.CmpStr(d.StringValue(c0), "210", rt.Eq) || rt.CmpStr(d.StringValue(c0), "213", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "501", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "207", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "206", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "208", rt.Eq)) || ((((((rt.CmpStr(d.StringValue(c0), "210", rt.Eq) || rt.CmpStr(d.StringValue(c0), "213", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "501", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "207", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "206", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "208", rt.Eq)) && rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n70 rt.Node) iter.Seq[rt.Node] { return ix.Children(n70, 20) }), func(n71 rt.Node) iter.Seq[rt.Node] { return ix.Children(n71, 24) })))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-15_MDT-113", Flag: "warning", Message: "[BR-FR-CDV-15/MDT-113] : Code Statut : \"{.}\" : lorsque le statut (MDT-105 ou MDT-115) est égal à 210 (Refusée), 123 (Rejetée), 501 (Irrecevable), 207 (Litige), 206 (Suspendue) pu 208 (Approuvée Partiellement), lors un MOTIF (MDT-113) DOIT être présent. Veuillez vérifier la présence et le contenu du MOTIF (MDT-113).", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:SpecifiedDocumentStatus
func m18(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && func() bool {
		p72, ok := d.Parent(node)
		return ok && ((ix.Code(p72) == 2) && func() bool { p73, ok := d.Parent(p72); return ok && (ix.Code(p73) == 3) }())
	}())
}

func r18(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-16_MDT-124-2] exists(ram:SequenceNumeric)
	if !(rt.Exists(ix.Children(c0, 25))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-16_MDT-124-2", Flag: "warning", Message: "[BR-FR-CDV-16/MDT-124-2] : Le numéro incrémental de détail de statut (MDT-124-2) est obligatoire si un détail de statut (MDG-37) est présent.", Location: d.Location(c0)})
	}
}

// contexte : rsm:CrossDomainAcknowledgementAndResponse/rsm:ExchangedDocumentContext
func m19(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool { p74, ok := d.Parent(node); return ok && (ix.Code(p74) == 6) }())
}

func r19(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $TestPPF := (count(../rsm:ExchangedDocument/ram:RecipientTradeParty/ram:GlobalID) = 1 and ../rsm:ExchangedDocument/ram:RecipientTradeParty/ram:GlobalID[@schemeID='0238'] = '0000' and ../rsm:ExchangedDocument/ram:RecipientTradeParty/ram:RoleCode = 'DFH')
	v_TestPPF := ((rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n75 rt.Node) iter.Seq[rt.Node] { return ix.Children(n75, 8) }), func(n76 rt.Node) iter.Seq[rt.Node] { return ix.Children(n76, 9) }), func(n77 rt.Node) iter.Seq[rt.Node] { return ix.Children(n77, 10) })), rt.DecInt(1), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n78 rt.Node) iter.Seq[rt.Node] { return ix.Children(n78, 8) }), func(n79 rt.Node) iter.Seq[rt.Node] { return ix.Children(n79, 9) }), func(n80 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n80, 10), func(p81 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p81, "", "schemeID"), "0238", rt.Eq) })
	})), "0000", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n82 rt.Node) iter.Seq[rt.Node] { return ix.Children(n82, 8) }), func(n83 rt.Node) iter.Seq[rt.Node] { return ix.Children(n83, 9) }), func(n84 rt.Node) iter.Seq[rt.Node] { return ix.Children(n84, 11) })), "DFH", rt.Eq))
	_ = v_TestPPF
	// [BR-FR-CDV-CL-01_MDT-2] (not($TestPPF) and (ram:BusinessProcessSpecifiedDocumentContextParameter/ram:ID = ('REGULATED' ,'NON_REGULATED','B2C' ,'B2CINT','B2BINT', 'OUTOFSCOPE'))) or ($TestPPF and (string-length(normalize-space(ram:BusinessProcessSpecifiedDocumentContextParameter/ram:ID)) <= 3))
	if !((!v_TestPPF && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 26), func(n85 rt.Node) iter.Seq[rt.Node] { return ix.Children(n85, 7) })), rt.Of("REGULATED", "NON_REGULATED", "B2C", "B2CINT", "B2BINT", "OUTOFSCOPE"), rt.Eq)) || (v_TestPPF && rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 26), func(n86 rt.Node) iter.Seq[rt.Node] { return ix.Children(n86, 7) })))), rt.DecInt(3), rt.Le))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-01_MDT-2", Flag: "warning", Message: "[BR-FR-CDV-CL-01/MDT-2] : La valeur de MDT-2 doit être l'une des suivantes : \"REGULATED\", \"NON_REGULATED\", \"B2C\", \"B2CINT\", \"B2BINT\", \"OUTOFSCOPE\" sauf pour un CDV pour le PPF pourlequel le nombre de caractères DOIT être inférieur à 3. Valeur actuelle : CDV PPF ? (true) : \"{$TestPPF}\" - Valeur MDT-2 : \"{ram:BusinessProcessSpecifiedDocumentContextParameter/ram:ID}\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocument
func m20(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 8)
}

func r20(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-CL-02_MDT-21_305] not(../rsm:AcknowledgementDocument/ram:TypeCode = '305') or          ram:SenderTradeParty/ram:RoleCode = 'WK'
	if !(!rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n87 rt.Node) iter.Seq[rt.Node] { return ix.Children(n87, 3) }), func(n88 rt.Node) iter.Seq[rt.Node] { return ix.Children(n88, 1) })), "305", rt.Eq) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 13), func(n89 rt.Node) iter.Seq[rt.Node] { return ix.Children(n89, 11) })), "WK", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-02_MDT-21_305", Flag: "warning", Message: "[BR-FR-CDV-CL-02/MDT-21] : Lorsque le statut (MDT-77) est \"305\", le rôle du partenaire commercial émetteur (MDT-21) doit être \"WK\". Valeur actuelle : \"{ram:SenderTradeParty/ram:RoleCode}\".", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-CL-02_MDT-21_23] not(../rsm:AcknowledgementDocument/ram:TypeCode = '23') or          ram:SenderTradeParty/ram:RoleCode = 'BY' or         ram:SenderTradeParty/ram:RoleCode = 'AB' or         ram:SenderTradeParty/ram:RoleCode = 'DL' or         ram:SenderTradeParty/ram:RoleCode = 'SE' or         ram:SenderTradeParty/ram:RoleCode = 'SR' or         ram:SenderTradeParty/ram:RoleCode = 'WK' or         ram:SenderTradeParty/ram:RoleCode = 'PE' or         ram:SenderTradeParty/ram:RoleCode = 'PR' or         ram:SenderTradeParty/ram:RoleCode = 'II' or         ram:SenderTradeParty/ram:RoleCode = 'IV'
	if !((((((((((!rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n90 rt.Node) iter.Seq[rt.Node] { return ix.Children(n90, 3) }), func(n91 rt.Node) iter.Seq[rt.Node] { return ix.Children(n91, 1) })), "23", rt.Eq) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 13), func(n92 rt.Node) iter.Seq[rt.Node] { return ix.Children(n92, 11) })), "BY", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 13), func(n93 rt.Node) iter.Seq[rt.Node] { return ix.Children(n93, 11) })), "AB", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 13), func(n94 rt.Node) iter.Seq[rt.Node] { return ix.Children(n94, 11) })), "DL", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 13), func(n95 rt.Node) iter.Seq[rt.Node] { return ix.Children(n95, 11) })), "SE", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 13), func(n96 rt.Node) iter.Seq[rt.Node] { return ix.Children(n96, 11) })), "SR", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 13), func(n97 rt.Node) iter.Seq[rt.Node] { return ix.Children(n97, 11) })), "WK", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 13), func(n98 rt.Node) iter.Seq[rt.Node] { return ix.Children(n98, 11) })), "PE", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 13), func(n99 rt.Node) iter.Seq[rt.Node] { return ix.Children(n99, 11) })), "PR", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 13), func(n100 rt.Node) iter.Seq[rt.Node] { return ix.Children(n100, 11) })), "II", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 13), func(n101 rt.Node) iter.Seq[rt.Node] { return ix.Children(n101, 11) })), "IV", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-02_MDT-21_23", Flag: "warning", Message: "[BR-FR-CDV-CL-02/MDT-21] : Lorsque le statut (MDT-77) est \"23\", le rôle du partenaire commercial émetteur (MDT-21) doit être dans la liste suivante : \"BY\", \"AB\", \"DL\", \"SE\", \"SR\", \"WK\", \"PE\", \"PR\", \"II\", \"IV\". Valeur actuelle : \"{ram:SenderTradeParty/ram:RoleCode}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocument
func m21(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 8)
}

func r21(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-CL-03_MDT-40_305] not(../rsm:AcknowledgementDocument/ram:TypeCode = '305') or          ram:IssuerTradeParty/ram:RoleCode = 'WK'
	if !(!rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n102 rt.Node) iter.Seq[rt.Node] { return ix.Children(n102, 3) }), func(n103 rt.Node) iter.Seq[rt.Node] { return ix.Children(n103, 1) })), "305", rt.Eq) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 14), func(n104 rt.Node) iter.Seq[rt.Node] { return ix.Children(n104, 11) })), "WK", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-03_MDT-40_305", Flag: "warning", Message: "[BR-FR-CDV-CL-03/MDT-40] : Lorsque le statut (MDT-77) est \"305\", le rôle du partenaire commercial émetteur (MDT-40) doit être \"WK\". Valeur actuelle : \"{ram:IssuerTradeParty/ram:RoleCode}\".", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-CL-03_MDT-40_23] not(../rsm:AcknowledgementDocument/ram:TypeCode = '23') or          ram:IssuerTradeParty/ram:RoleCode = 'BY' or         ram:IssuerTradeParty/ram:RoleCode = 'AB' or         ram:IssuerTradeParty/ram:RoleCode = 'DL' or         ram:IssuerTradeParty/ram:RoleCode = 'SE' or         ram:IssuerTradeParty/ram:RoleCode = 'SR' or         ram:IssuerTradeParty/ram:RoleCode = 'PE' or         ram:IssuerTradeParty/ram:RoleCode = 'PR' or         ram:IssuerTradeParty/ram:RoleCode = 'II' or         ram:IssuerTradeParty/ram:RoleCode = 'IV'
	if !(((((((((!rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n105 rt.Node) iter.Seq[rt.Node] { return ix.Children(n105, 3) }), func(n106 rt.Node) iter.Seq[rt.Node] { return ix.Children(n106, 1) })), "23", rt.Eq) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 14), func(n107 rt.Node) iter.Seq[rt.Node] { return ix.Children(n107, 11) })), "BY", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 14), func(n108 rt.Node) iter.Seq[rt.Node] { return ix.Children(n108, 11) })), "AB", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 14), func(n109 rt.Node) iter.Seq[rt.Node] { return ix.Children(n109, 11) })), "DL", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 14), func(n110 rt.Node) iter.Seq[rt.Node] { return ix.Children(n110, 11) })), "SE", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 14), func(n111 rt.Node) iter.Seq[rt.Node] { return ix.Children(n111, 11) })), "SR", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 14), func(n112 rt.Node) iter.Seq[rt.Node] { return ix.Children(n112, 11) })), "PE", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 14), func(n113 rt.Node) iter.Seq[rt.Node] { return ix.Children(n113, 11) })), "PR", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 14), func(n114 rt.Node) iter.Seq[rt.Node] { return ix.Children(n114, 11) })), "II", rt.Eq)) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 14), func(n115 rt.Node) iter.Seq[rt.Node] { return ix.Children(n115, 11) })), "IV", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-03_MDT-40_23", Flag: "warning", Message: "[BR-FR-CDV-CL-03/MDT-40] : Lorsque le statut (MDT-77) est \"23\", le rôle du partenaire commercial émetteur (MDT-40) doit être dans la liste suivante : \"BY\", \"AB\", \"DL\", \"SE\", \"SR\", \"PE\", \"PR\", \"II\", \"IV\". Valeur actuelle : \"{ram:IssuerTradeParty/ram:RoleCode}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocument/ram:RecipientTradeParty/ram:RoleCode
func m22(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 11) && func() bool {
		p116, ok := d.Parent(node)
		return ok && ((ix.Code(p116) == 9) && func() bool { p117, ok := d.Parent(p116); return ok && (ix.Code(p117) == 8) }())
	}())
}

func r22(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-CL-04_MDT-59] . = 'BY' or . = 'AB' or . = 'DL' or . = 'SE' or . = 'SR' or          . = 'PE' or . = 'PR' or . = 'II' or . = 'IV' or . = 'WK' or . = 'DFH'
	if !((((((((((rt.CmpStr(d.StringValue(c0), "BY", rt.Eq) || rt.CmpStr(d.StringValue(c0), "AB", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DL", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "SE", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "SR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "PE", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "PR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "II", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "IV", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "WK", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DFH", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-04_MDT-59", Flag: "warning", Message: "[BR-FR-CDV-CL-04/MDT-59] : Le rôle du partenaire commercial destinataire (MDT-59) doit être dans la liste suivante : \"BY\", \"AB\", \"DL\", \"SE\", \"SR\", \"PE\", \"PR\", \"II\", \"IV\", \"WK\", \"DFH\". Valeur actuelle : \"{.}\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument
func m23(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p118, ok := d.Parent(node); return ok && (ix.Code(p118) == 3) }())
}

func r23(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-CL-05_MDT-88_305] ../ram:TypeCode != '305' or          ram:StatusCode = '10' or          ram:StatusCode = '51' or          ram:StatusCode = '43' or          ram:StatusCode = '8' or          ram:StatusCode = '48' or         not(ram:StatusCode)
	if !((((((rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n119 rt.Node) iter.Seq[rt.Node] { return ix.Children(n119, 1) })), "305", rt.Ne) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "10", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "51", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "43", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "8", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "48", rt.Eq)) || !rt.Exists(ix.Children(c0, 27))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-05_MDT-88_305", Flag: "warning", Message: "[BR-FR-CDV-CL-05/MDT-88] : Lorsque MDT-77 = \"305\" (Phase Transmission), siprésent, MDT-88 doit être l’un des codes suivants : \"10\", \"51\", \"43\", \"8\", \"48\". Valeur actuelle : \"{ram:StatusCode}\".", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-CL-05_MDT-88_23] ../ram:TypeCode != '23' or          ram:StatusCode = '45' or          ram:StatusCode = '39' or          ram:StatusCode = '37' or          ram:StatusCode = '50' or          ram:StatusCode = '49' or          ram:StatusCode = '47' or          ram:StatusCode = '46' or          ram:StatusCode = '1'or         ram:StatusCode = '5'or         not(ram:StatusCode)
	if !((((((((((rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n120 rt.Node) iter.Seq[rt.Node] { return ix.Children(n120, 1) })), "23", rt.Ne) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "45", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "39", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "37", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "50", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "49", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "47", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "46", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "1", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 27)), "5", rt.Eq)) || !rt.Exists(ix.Children(c0, 27))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-05_MDT-88_23", Flag: "warning", Message: "[BR-FR-CDV-CL-05/MDT-88] : Lorsque MDT-77 = \"23\" (Phase Traitement), si présent, MDT-88 doit être l’un des codes suivants : \"45\", \"39\", \"37\", \"50\", \"49\", \"47\", \"46\", \"1\", \"5\" (pour les autres statuts) Valeur actuelle : \"{ram:StatusCode}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:ProcessConditionCode
func m24(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool {
		p121, ok := d.Parent(node)
		return ok && ((ix.Code(p121) == 2) && func() bool { p122, ok := d.Parent(p121); return ok && (ix.Code(p122) == 3) }())
	}())
}

func r24(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-CL-06_MDT-105] custom:is-valid-invoice-status-code(.)
	if !(fn_custom_is_valid_invoice_status_code(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-06_MDT-105", Flag: "warning", Message: "[BR-FR-CDV-CL-06/MDT-105] : Le code de statut de facture (MDT-105) doit être dans la liste des codes autorisés : \"200\", \"201\", ..., \"228\". Valeur actuelle : \"{.}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:SpecifiedDocumentStatus/ram:ProcessConditionCode
func m25(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool {
		p123, ok := d.Parent(node)
		return ok && ((ix.Code(p123) == 20) && func() bool {
			p124, ok := d.Parent(p123)
			return ok && ((ix.Code(p124) == 2) && func() bool { p125, ok := d.Parent(p124); return ok && (ix.Code(p125) == 3) }())
		}())
	}())
}

func r25(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-CL-06_MDT-115] custom:is-valid-invoice-status-code(.)
	if !(fn_custom_is_valid_invoice_status_code(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-06_MDT-115", Flag: "warning", Message: "[BR-FR-CDV-CL-06/MDT-115] : Le code de statut de facture (MDT-115) doit être dans la liste des codes autorisés : \"200\", \"201\", ..., \"228\". Valeur actuelle : \"{.}\".", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:IssuerTradeParty/ram:RoleCode
func m26(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 11) && func() bool {
		p126, ok := d.Parent(node)
		return ok && ((ix.Code(p126) == 14) && func() bool {
			p127, ok := d.Parent(p126)
			return ok && ((ix.Code(p127) == 2) && func() bool { p128, ok := d.Parent(p127); return ok && (ix.Code(p128) == 3) }())
		}())
	}())
}

func r26(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-CL-07_MDT-132] . = 'SE'
	if !(rt.CmpStr(d.StringValue(c0), "SE", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-07_MDT-132", Flag: "warning", Message: "[BR-FR-CDV-CL-07/MDT-132] : Le rôle du partenaire commercial émetteur (MDT-132) doit être \"SE\" (Vendeur). Valeur actuelle : \"{.}\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:RecipientTradeParty/ram:RoleCode
func m27(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 11) && func() bool {
		p129, ok := d.Parent(node)
		return ok && ((ix.Code(p129) == 9) && func() bool {
			p130, ok := d.Parent(p129)
			return ok && ((ix.Code(p130) == 2) && func() bool { p131, ok := d.Parent(p130); return ok && (ix.Code(p131) == 3) }())
		}())
	}())
}

func r27(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-CL-08_MDT-158] . = 'BY' or . = 'AB' or . = 'DL' or . = 'SE' or . = 'SR' or          . = 'WK' or . = 'DFH' or . = 'PE' or . = 'PR' or          . = 'II' or . = 'IV'
	if !((((((((((rt.CmpStr(d.StringValue(c0), "BY", rt.Eq) || rt.CmpStr(d.StringValue(c0), "AB", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DL", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "SE", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "SR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "WK", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DFH", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "PE", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "PR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "II", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "IV", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-08_MDT-158", Flag: "warning", Message: "[BR-FR-CDV-CL-08/MDT-158] : Le rôle du partenaire commercial destinataire (MDT-158) doit être dans la liste suivante : \"BY\", \"AB\", \"DL\", \"SE\", \"SR\", \"WK\", \"DFH\", \"PE\", \"PR\", \"II\", \"IV\". Valeur actuelle : \"{.}\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:SpecifiedDocumentStatus/ram:ReasonCode
func m28(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && func() bool {
		p132, ok := d.Parent(node)
		return ok && ((ix.Code(p132) == 20) && func() bool {
			p133, ok := d.Parent(p132)
			return ok && ((ix.Code(p133) == 2) && func() bool { p134, ok := d.Parent(p133); return ok && (ix.Code(p134) == 3) }())
		}())
	}())
}

func r28(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-CL-09_MDT-113] custom:is-valid-status-reason-code(.)
	if !(fn_custom_is_valid_status_reason_code(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-09_MDT-113", Flag: "warning", Message: "[BR-FR-CDV-CL-09/MDT-113] : Le code motif de statut (MDT-113) : \"{.}\" n'est pas dans la liste des codes autorisés : \"RETRAIT_MAN_SERV\", \"ST_CT_NON_DECLAR\", \"SUPPR_COMP_AVOIR\", \"TRANSF_PMNT_REGIE\", \"CONTACT_ACHTR\", \"NON_TRANSMISE\", \"JUSTIF_ABS\", \"ROUTAGE_ERR\", \"AUTRE\", \"COORD_BANC_ERR\", \"TX_TVA_ERR\", \"MONTANTTOTAL_ERR\", \"CALCUL_ERR\", \"NON_CONFORME\", \"DOUBLON\", \"DEST_INC\", \"DEST_ERR\", \"TRANSAC_INC\", \"EMMET_INC\", \"CONTRAT_TERM\", \"DOUBLE_FACT\", \"CMD_ERR\", \"ADR_ERR\", \"SIRET_ERR\", \"CODE_ROUTAGE_ERR\", \"REF_CT_ABSENT\", \"REF_ERR\", \"PU_ERR\", \"REM_ERR\", \"QTE_ERR\", \"ART_ERR\", \"MODPAI_ERR\", \"QUALITE_ERR\", \"LIVR_INCOMP\", \"REJ_SEMAN\", \"REJ_UNI\", \"REJ_COH\", \"REJ_ADR\", \"REJ_CONT_B2G\", \"REJ_REF_PJ\", \"REJ_ASS_PJ\", \"IRR_VIDE_F\", \"IRR_TYPE_F\", \"IRR_SYNTAX\", \"IRR_TAILLE_PJ\", \"IRR_NOM_PJ\", \"IRR_VID_PJ\", \"IRR_EXT_DOC\", \"IRR_TAILLE_F\", \"IRR_ANTIVIRUS\", \"IRR_NOM_F\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-CL-09_MDT-113_200] (../../ram:ProcessConditionCode != '200' and (not(../ram:ProcessConditionCode) or ../ram:ProcessConditionCode != '200' )) or (../../ram:ProcessConditionCode = '200' and ../ram:ProcessConditionCode != '200' )         or (.) = 'NON_TRANSMISE'
	if !(((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n135 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n135) }), func(n136 rt.Node) iter.Seq[rt.Node] { return ix.Children(n136, 19) })), "200", rt.Ne) && (!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n137 rt.Node) iter.Seq[rt.Node] { return ix.Children(n137, 19) })) || rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n138 rt.Node) iter.Seq[rt.Node] { return ix.Children(n138, 19) })), "200", rt.Ne))) || (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n139 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n139) }), func(n140 rt.Node) iter.Seq[rt.Node] { return ix.Children(n140, 19) })), "200", rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n141 rt.Node) iter.Seq[rt.Node] { return ix.Children(n141, 19) })), "200", rt.Ne))) || rt.CmpStr(d.StringValue(c0), "NON_TRANSMISE", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-09_MDT-113_200", Flag: "warning", Message: "[BR-FR-CDV-CL-09/MDT-113_200] : Le code motif de statut (MDT-113) : \"{.}\", n'est pas dans la liste des codes autorisés pour le statut DÉPOSÉE (200) : \"NON_TRANSMISE\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-CL-09_MDT-113_213] (../../ram:ProcessConditionCode != '213' and (not(../ram:ProcessConditionCode) or ../ram:ProcessConditionCode != '213' )) or (../../ram:ProcessConditionCode = '213' and ../ram:ProcessConditionCode != '213' )         or (.) = 'MONTANTTOTAL_ERR' or (.) = 'CALCUL_ERR' or (.) = 'DOUBLON' or (.) = 'DEST_INC' or (.) = 'ADR_ERR'         or (.) = 'REJ_SEMAN' or (.) = 'REJ_UNI' or (.) = 'REJ_COH' or (.) = 'REJ_ADR' or (.) = 'REJ_CONT_B2G' or (.) = 'REJ_REF_PJ' or (.) = 'REJ_ASS_PJ'
	if !((((((((((((((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n142 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n142) }), func(n143 rt.Node) iter.Seq[rt.Node] { return ix.Children(n143, 19) })), "213", rt.Ne) && (!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n144 rt.Node) iter.Seq[rt.Node] { return ix.Children(n144, 19) })) || rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n145 rt.Node) iter.Seq[rt.Node] { return ix.Children(n145, 19) })), "213", rt.Ne))) || (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n146 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n146) }), func(n147 rt.Node) iter.Seq[rt.Node] { return ix.Children(n147, 19) })), "213", rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n148 rt.Node) iter.Seq[rt.Node] { return ix.Children(n148, 19) })), "213", rt.Ne))) || rt.CmpStr(d.StringValue(c0), "MONTANTTOTAL_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CALCUL_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DOUBLON", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DEST_INC", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "ADR_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REJ_SEMAN", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REJ_UNI", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REJ_COH", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REJ_ADR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REJ_CONT_B2G", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REJ_REF_PJ", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REJ_ASS_PJ", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-09_MDT-113_213", Flag: "warning", Message: "[BR-FR-CDV-CL-09/MDT-113_213] : Le code motif de statut (MDT-113) : \"{.}\", n'est pas dans la liste des codes autorisés pour le statut REJETÉE (213) : \"MONTANTTOTAL_ERR\", \"CALCUL_ERR\", \"DOUBLON\", \"DEST_INC\", \"ADR_ERR\", \"REJ_SEMAN\", \"REJ_UNI\", \"REJ_COH\", \"REJ_ADR\", \"REJ_CONT_B2G\", \"REJ_REF_PJ\", \"REJ_ASS_PJ\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-CL-09_MDT-113_210] (../../ram:ProcessConditionCode != '210' and (not(../ram:ProcessConditionCode) or ../ram:ProcessConditionCode != '210' )) or (../../ram:ProcessConditionCode = '210' and ../ram:ProcessConditionCode != '210' )         or (/rsm:CrossDomainAcknowledgementAndResponse/rsm:ExchangedDocument/ram:SenderTradeParty/ram:GlobalID[@schemeID = '0238'] = '9999')          or (.) = 'TX_TVA_ERR' or (.) = 'MONTANTTOTAL_ERR' or (.) = 'CALCUL_ERR' or (.) = 'NON_CONFORME' or (.) = 'DOUBLON' or (.) = 'DEST_ERR'         or (.) = 'TRANSAC_INC' or (.) = 'EMMET_INC' or (.) = 'CONTRAT_TERM' or (.) = 'DOUBLE_FACT' or (.) = 'CMD_ERR' or (.) = 'ADR_ERR' or (.) = 'REF_CT_ABSENT'
	if !((((((((((((((((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n149 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n149) }), func(n150 rt.Node) iter.Seq[rt.Node] { return ix.Children(n150, 19) })), "210", rt.Ne) && (!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n151 rt.Node) iter.Seq[rt.Node] { return ix.Children(n151, 19) })) || rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n152 rt.Node) iter.Seq[rt.Node] { return ix.Children(n152, 19) })), "210", rt.Ne))) || (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n153 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n153) }), func(n154 rt.Node) iter.Seq[rt.Node] { return ix.Children(n154, 19) })), "210", rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n155 rt.Node) iter.Seq[rt.Node] { return ix.Children(n155, 19) })), "210", rt.Ne))) || rt.AnyStr(d.Strings(g.h1()), "9999", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "TX_TVA_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "MONTANTTOTAL_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CALCUL_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "NON_CONFORME", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DOUBLON", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DEST_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "TRANSAC_INC", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "EMMET_INC", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CONTRAT_TERM", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DOUBLE_FACT", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CMD_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "ADR_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REF_CT_ABSENT", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-09_MDT-113_210", Flag: "warning", Message: "[BR-FR-CDV-CL-09/MDT-113_210] : Le code motif de statut (MDT-113) : \"{.}\", n'est pas dans la liste des codes autorisés pour le statut REFUSÉE (210) : \"TX_TVA_ERR\", \"MONTANTTOTAL_ERR\", \"CALCUL_ERR\", \"NON_CONFORME\", \"DOUBLON\", \"DEST_ERR\", \"TRANSAC_INC\", \"EMMET_INC\", \"CONTRAT_TERM\", \"DOUBLE_FACT\", \"CMD_ERR\", \"ADR_ERR\", \"REF_CT_ABSENT\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-CL-09_MDT-113_210B2G] (../../ram:ProcessConditionCode != '210' and (not(../ram:ProcessConditionCode) or ../ram:ProcessConditionCode != '210' )) or (../../ram:ProcessConditionCode = '210' and ../ram:ProcessConditionCode != '210' )         or not(exists(//rsm:ExchangedDocument/ram:SenderTradeParty/ram:GlobalID)) or not(//rsm:ExchangedDocument/ram:SenderTradeParty/ram:GlobalID[@schemeID = '0238'] = '9999')         or (//rsm:ExchangedDocument/ram:SenderTradeParty/ram:GlobalID[@schemeID = '0238'] = '9999'         and ((.) = 'RETRAIT_MAN_SERV' or (.) = 'ST_CT_NON_DECLAR' or (.) = 'SUPPR_COMP_AVOIR' or (.) = 'TRANSF_PMNT_REGIE' or (.) = 'AUTRE' or (.) = 'COORD_BANC_ERR'         or (.) = 'TX_TVA_ERR' or (.) = 'MONTANTTOTAL_ERR' or (.) = 'CALCUL_ERR' or (.) = 'NON_CONFORME' or (.) = 'DOUBLON' or (.) = 'DEST_ERR'         or (.) = 'TRANSAC_INC' or (.) = 'EMMET_INC' or (.) = 'CONTRAT_TERM' or (.) = 'DOUBLE_FACT' or (.) = 'CMD_ERR' or (.) = 'ADR_ERR' or (.) = 'REF_CT_ABSENT' or (.) = 'LIVR_INCOMP'))
	if !(((((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n160 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n160) }), func(n161 rt.Node) iter.Seq[rt.Node] { return ix.Children(n161, 19) })), "210", rt.Ne) && (!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n162 rt.Node) iter.Seq[rt.Node] { return ix.Children(n162, 19) })) || rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n163 rt.Node) iter.Seq[rt.Node] { return ix.Children(n163, 19) })), "210", rt.Ne))) || (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n164 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n164) }), func(n165 rt.Node) iter.Seq[rt.Node] { return ix.Children(n165, 19) })), "210", rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n166 rt.Node) iter.Seq[rt.Node] { return ix.Children(n166, 19) })), "210", rt.Ne))) || !rt.Exists(g.h2())) || !rt.AnyStr(d.Strings(g.h3()), "9999", rt.Eq)) || (rt.AnyStr(d.Strings(g.h4()), "9999", rt.Eq) && (((((((((((((((((((rt.CmpStr(d.StringValue(c0), "RETRAIT_MAN_SERV", rt.Eq) || rt.CmpStr(d.StringValue(c0), "ST_CT_NON_DECLAR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "SUPPR_COMP_AVOIR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "TRANSF_PMNT_REGIE", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "AUTRE", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "COORD_BANC_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "TX_TVA_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "MONTANTTOTAL_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CALCUL_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "NON_CONFORME", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DOUBLON", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DEST_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "TRANSAC_INC", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "EMMET_INC", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CONTRAT_TERM", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DOUBLE_FACT", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CMD_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "ADR_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REF_CT_ABSENT", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "LIVR_INCOMP", rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-09_MDT-113_210B2G", Flag: "warning", Message: "[BR-FR-CDV-CL-09/MDT-113_210B2G] : SEULEMENT B2G : Le code motif de statut (MDT-113) : \"{.}\", n'est pas dans la liste des codes autorisés pour le statut REFUSÉE B2G (210) : \"RETRAIT_MAN_SERV\", \"ST_CT_NON_DECLAR\", \"SUPPR_COMP_AVOIR\", \"TRANSF_PMNT_REGIE\", \"CONTACT_ACHTR\", \"AUTRE\", \"COORD_BANC_ERR\", \"TX_TVA_ERR\", \"MONTANTTOTAL_ERR\", \"CALCUL_ERR\", \"NON_CONFORME\", \"DOUBLON\", \"DEST_ERR\", \"TRANSAC_INC\", \"EMMET_INC\", \"CONTRAT_TERM\", \"DOUBLE_FACT\", \"CMD_ERR\", \"ADR_ERR\", \"REF_CT_ABSENT\", \"LIVR_INCOMP\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-CL-09_MDT-113_207] (../../ram:ProcessConditionCode != '207' and (not(../ram:ProcessConditionCode) or ../ram:ProcessConditionCode != '207' )) or (../../ram:ProcessConditionCode = '207' and ../ram:ProcessConditionCode != '207' )         or (.) = 'AUTRE' or (.) = 'COORD_BANC_ERR' or (.) = 'TX_TVA_ERR' or (.) = 'MONTANTTOTAL_ERR' or (.) = 'CALCUL_ERR' or (.) = 'NON_CONFORME' or (.) = 'DOUBLON'         or (.) = 'DEST_INC' or (.) = 'DEST_ERR' or (.) = 'TRANSAC_INC' or (.) = 'EMMET_INC' or (.) = 'CONTRAT_TERM' or (.) = 'DOUBLE_FACT' or (.) = 'CMD_ERR'         or (.) = 'ADR_ERR' or (.) = 'SIRET_ERR' or (.) = 'CODE_ROUTAGE_ERR' or (.) = 'REF_CT_ABSENT' or (.) = 'REF_ERR' or (.) = 'PU_ERR' or (.) = 'REM_ERR'         or (.) = 'QTE_ERR' or (.) = 'ART_ERR' or (.) = 'MODPAI_ERR' or (.) = 'QUALITE_ERR' or (.) = 'LIVR_INCOMP'
	if !((((((((((((((((((((((((((((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n175 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n175) }), func(n176 rt.Node) iter.Seq[rt.Node] { return ix.Children(n176, 19) })), "207", rt.Ne) && (!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n177 rt.Node) iter.Seq[rt.Node] { return ix.Children(n177, 19) })) || rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n178 rt.Node) iter.Seq[rt.Node] { return ix.Children(n178, 19) })), "207", rt.Ne))) || (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n179 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n179) }), func(n180 rt.Node) iter.Seq[rt.Node] { return ix.Children(n180, 19) })), "207", rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n181 rt.Node) iter.Seq[rt.Node] { return ix.Children(n181, 19) })), "207", rt.Ne))) || rt.CmpStr(d.StringValue(c0), "AUTRE", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "COORD_BANC_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "TX_TVA_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "MONTANTTOTAL_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CALCUL_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "NON_CONFORME", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DOUBLON", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DEST_INC", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DEST_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "TRANSAC_INC", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "EMMET_INC", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CONTRAT_TERM", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DOUBLE_FACT", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CMD_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "ADR_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "SIRET_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CODE_ROUTAGE_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REF_CT_ABSENT", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REF_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "PU_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REM_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "QTE_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "ART_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "MODPAI_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "QUALITE_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "LIVR_INCOMP", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-09_MDT-113_207", Flag: "warning", Message: "[BR-FR-CDV-CL-09/MDT-113_207] : Le code motif de statut (MDT-113) : \"{.}\", n'est pas dans la liste des codes autorisés pour le statut LITIGE (207) : \"AUTRE\", \"COORD_BANC_ERR\", \"TX_TVA_ERR\", \"MONTANTTOTAL_ERR\", \"CALCUL_ERR\", \"NON_CONFORME\", \"DOUBLON\", \"DEST_INC\", \"DEST_ERR\", \"TRANSAC_INC\", \"EMMET_INC\", \"CONTRAT_TERM\", \"DOUBLE_FACT\", \"CMD_ERR\", \"ADR_ERR\", \"SIRET_ERR\", \"CODE_ROUTAGE_ERR\", \"REF_CT_ABSENT\", \"REF_ERR\", \"PU_ERR\", \"REM_ERR\", \"QTE_ERR\", \"ART_ERR\", \"MODPAI_ERR\", \"QUALITE_ERR\", \"LIVR_INCOMP\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-CL-09_MDT-113_206] (../../ram:ProcessConditionCode != '206' and (not(../ram:ProcessConditionCode) or ../ram:ProcessConditionCode != '206' )) or (../../ram:ProcessConditionCode = '206' and ../ram:ProcessConditionCode != '206' )         or (.) = 'AUTRE' or (.) = 'CMD_ERR' or (.) = 'SIRET_ERR' or (.) = 'CODE_ROUTAGE_ERR' or (.) = 'REF_CT_ABSENT' or (.) = 'REF_ERR' or (.) = 'PU_ERR' or (.) = 'REM_ERR'         or (.) = 'QTE_ERR' or (.) = 'ART_ERR' or (.) = 'MODPAI_ERR' or (.) = 'QUALITE_ERR' or (.) = 'LIVR_INCOMP'
	if !(((((((((((((((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n182 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n182) }), func(n183 rt.Node) iter.Seq[rt.Node] { return ix.Children(n183, 19) })), "206", rt.Ne) && (!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n184 rt.Node) iter.Seq[rt.Node] { return ix.Children(n184, 19) })) || rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n185 rt.Node) iter.Seq[rt.Node] { return ix.Children(n185, 19) })), "206", rt.Ne))) || (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n186 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n186) }), func(n187 rt.Node) iter.Seq[rt.Node] { return ix.Children(n187, 19) })), "206", rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n188 rt.Node) iter.Seq[rt.Node] { return ix.Children(n188, 19) })), "206", rt.Ne))) || rt.CmpStr(d.StringValue(c0), "AUTRE", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CMD_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "SIRET_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CODE_ROUTAGE_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REF_CT_ABSENT", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REF_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "PU_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REM_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "QTE_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "ART_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "MODPAI_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "QUALITE_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "LIVR_INCOMP", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-09_MDT-113_206", Flag: "warning", Message: "[BR-FR-CDV-CL-09/MDT-113_206] : Le code motif de statut (MDT-113) : \"{.}\", n'est pas dans la liste des codes autorisés pour le statut APPROUVÉE PARTIELLEMENT (206) : \"AUTRE\", \"CMD_ERR\", \"SIRET_ERR\", \"CODE_ROUTAGE_ERR\", \"REF_CT_ABSENT\", \"REF_ERR\", \"PU_ERR\", \"REM_ERR\", \"QTE_ERR\", \"ART_ERR\", \"MODPAI_ERR\", \"QUALITE_ERR\", \"LIVR_INCOMP\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-CL-09_MDT-113_208] (../../ram:ProcessConditionCode != '208' and (not(../ram:ProcessConditionCode) or ../ram:ProcessConditionCode != '208' )) or (../../ram:ProcessConditionCode = '208' and ../ram:ProcessConditionCode != '208' )         or (.) = 'JUSTIF_ABS' or (.) = 'COORD_BANC_ERR' or (.) = 'CMD_ERR' or (.) = 'SIRET_ERR' or (.) = 'CODE_ROUTAGE_ERR' or (.) = 'REF_CT_ABSENT' or (.) = 'REF_ERR'
	if !(((((((((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n189 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n189) }), func(n190 rt.Node) iter.Seq[rt.Node] { return ix.Children(n190, 19) })), "208", rt.Ne) && (!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n191 rt.Node) iter.Seq[rt.Node] { return ix.Children(n191, 19) })) || rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n192 rt.Node) iter.Seq[rt.Node] { return ix.Children(n192, 19) })), "208", rt.Ne))) || (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n193 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n193) }), func(n194 rt.Node) iter.Seq[rt.Node] { return ix.Children(n194, 19) })), "208", rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n195 rt.Node) iter.Seq[rt.Node] { return ix.Children(n195, 19) })), "208", rt.Ne))) || rt.CmpStr(d.StringValue(c0), "JUSTIF_ABS", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "COORD_BANC_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CMD_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "SIRET_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CODE_ROUTAGE_ERR", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REF_CT_ABSENT", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REF_ERR", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-09_MDT-113_208", Flag: "warning", Message: "[BR-FR-CDV-CL-09/MDT-113_208] : Le code motif de statut (MDT-113) : \"{.}\", n'est pas dans la liste des codes autorisés pour le statut SUSPENDUE (208) : \"JUSTIF_ABS\", \"COORD_BANC_ERR\", \"CMD_ERR\", \"SIRET_ERR\", \"CODE_ROUTAGE_ERR\", \"REF_CT_ABSENT\", \"REF_ERR\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-CL-09_MDT-113_221] (../../ram:ProcessConditionCode != '221' and (not(../ram:ProcessConditionCode) or ../ram:ProcessConditionCode != '221' )) or (../../ram:ProcessConditionCode = '221' and ../ram:ProcessConditionCode != '221' )         or (.) = 'ROUTAGE_ERR'
	if !(((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n196 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n196) }), func(n197 rt.Node) iter.Seq[rt.Node] { return ix.Children(n197, 19) })), "221", rt.Ne) && (!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n198 rt.Node) iter.Seq[rt.Node] { return ix.Children(n198, 19) })) || rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n199 rt.Node) iter.Seq[rt.Node] { return ix.Children(n199, 19) })), "221", rt.Ne))) || (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n200 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n200) }), func(n201 rt.Node) iter.Seq[rt.Node] { return ix.Children(n201, 19) })), "221", rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n202 rt.Node) iter.Seq[rt.Node] { return ix.Children(n202, 19) })), "221", rt.Ne))) || rt.CmpStr(d.StringValue(c0), "ROUTAGE_ERR", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-09_MDT-113_221", Flag: "warning", Message: "[BR-FR-CDV-CL-09/MDT-113_221] : Le code motif de statut (MDT-113) : \"{.}\", n'est pas dans la liste des codes autorisés pour le statut ERREUR_ROUTAGE (221) : \"ROUTAGE_ERR\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
	// [BR-FR-CDV-CL-09_MDT-113_501] (../../ram:ProcessConditionCode != '501' and (not(../ram:ProcessConditionCode) or ../ram:ProcessConditionCode != '501' )) or (../../ram:ProcessConditionCode = '501' and ../ram:ProcessConditionCode != '501' )         or (.) = 'IRR_VIDE_F'  or (.) = 'IRR_TYPE_F'  or (.) = 'IRR_SYNTAX'  or (.) = 'IRR_TAILLE_PJ'  or (.) = 'IRR_NOM_PJ'  or (.) = 'IRR_VID_PJ'  or (.) = 'IRR_EXT_DOC'  or (.) = 'IRR_TAILLE_F'  or (.) = 'IRR_ANTIVIRUS'  or (.) = 'IRR_NOM_F'
	if !((((((((((((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n203 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n203) }), func(n204 rt.Node) iter.Seq[rt.Node] { return ix.Children(n204, 19) })), "501", rt.Ne) && (!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n205 rt.Node) iter.Seq[rt.Node] { return ix.Children(n205, 19) })) || rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n206 rt.Node) iter.Seq[rt.Node] { return ix.Children(n206, 19) })), "501", rt.Ne))) || (rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n207 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n207) }), func(n208 rt.Node) iter.Seq[rt.Node] { return ix.Children(n208, 19) })), "501", rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(d.ParentSeq(c0), func(n209 rt.Node) iter.Seq[rt.Node] { return ix.Children(n209, 19) })), "501", rt.Ne))) || rt.CmpStr(d.StringValue(c0), "IRR_VIDE_F", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "IRR_TYPE_F", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "IRR_SYNTAX", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "IRR_TAILLE_PJ", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "IRR_NOM_PJ", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "IRR_VID_PJ", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "IRR_EXT_DOC", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "IRR_TAILLE_F", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "IRR_ANTIVIRUS", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "IRR_NOM_F", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-09_MDT-113_501", Flag: "warning", Message: "[BR-FR-CDV-CL-09/MDT-113_501] : Le code motif de statut (MDT-113) : \"{.}\", n'est pas dans la liste des codes autorisés pour le statut IRRECEVABLE (501) : \"IRR_VIDE_F\", \"IRR_TYPE_F\", \"IRR_SYNTAX\", \"IRR_TAILLE_PJ\", \"IRR_NOM_PJ\", \"IRR_VID_PJ\", \"IRR_EXT_DOC, \"IRR_TAILLE_F\", \"IRR_ANTIVIRUS\", \"IRR_NOM_F\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:SpecifiedDocumentStatus/ram:RequestedActionCode
func m29(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && func() bool {
		p210, ok := d.Parent(node)
		return ok && ((ix.Code(p210) == 20) && func() bool {
			p211, ok := d.Parent(p210)
			return ok && ((ix.Code(p211) == 2) && func() bool { p212, ok := d.Parent(p211); return ok && (ix.Code(p212) == 3) }())
		}())
	}())
}

func r29(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-CL-10_MDT-121] custom:is-valid-invoice-action-code(.)
	if !(fn_custom_is_valid_invoice_action_code(d, ix, g, d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-10_MDT-121", Flag: "warning", Message: "[BR-FR-CDV-CL-10/MDT-121] : Le code d'action de facture (MDT-121) doit être dans la liste des codes autorisés : \"NOA\", \"PIN\", \"NIN\", \"CNF\", \"CNP\", \"CNA\", \"OTH\". Valeur actuelle : \"{.}\". Veuillez corriger cette valeur si nécessaire.", Location: d.Location(c0)})
	}
}

// contexte : rsm:AcknowledgementDocument/ram:ReferenceReferencedDocument/ram:SpecifiedDocumentStatus/ram:SpecifiedDocumentCharacteristic/ram:TypeCode
func m30(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 1) && func() bool {
		p213, ok := d.Parent(node)
		return ok && ((ix.Code(p213) == 21) && func() bool {
			p214, ok := d.Parent(p213)
			return ok && ((ix.Code(p214) == 20) && func() bool {
				p215, ok := d.Parent(p214)
				return ok && ((ix.Code(p215) == 2) && func() bool { p216, ok := d.Parent(p215); return ok && (ix.Code(p216) == 3) }())
			}())
		}())
	}())
}

func r30(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FR-CDV-CL-11_MDT-207] . = 'MEN' or . = 'MPA' or . = 'RAP' or . = 'ESC' or . = 'RAB' or . = 'REM' or . = 'MAP' or . = 'MAPTTC' or . = 'MNA' or . = 'MNATTC' or . = 'CBB' or . = 'DIV' or . = 'DVA' or . = 'MAJ'
	if !(((((((((((((rt.CmpStr(d.StringValue(c0), "MEN", rt.Eq) || rt.CmpStr(d.StringValue(c0), "MPA", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "RAP", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "ESC", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "RAB", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "REM", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "MAP", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "MAPTTC", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "MNA", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "MNATTC", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "CBB", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DIV", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "DVA", rt.Eq)) || rt.CmpStr(d.StringValue(c0), "MAJ", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FR-CDV-CL-11_MDT-207", Flag: "warning", Message: "[BR-FR-CDV-CL-11/MDT-207] : La valeur du TypeCode (MDT-207) doit appartenir à la liste fermée des codes autorisés : MEN, MPA, RAP, ESC, RAB, REM, MAP, MAPTTC, MNA, MNATTC, CBB, DIV, DVA, MAJ. Valeur actuelle : \"{.}\". Veuillez corriger cette valeur si elle ne correspond pas à un code valide.", Location: d.Location(c0)})
	}
}

func dispatch(d *rt.Doc, ix *rt.Index, g *globals, n rt.Node, out *[]rt.ValidationError) {
	code := ix.Code(n)
	_ = code
	// pattern "BR-FR-04"
	switch code {
	case 1:
		if m1(d, ix, g, n) {
			r1(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-01"
	switch code {
	case 4:
		if m2(d, ix, g, n) {
			r2(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-02"
	switch code {
	case 5:
		if m3(d, ix, g, n) {
			r3(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-03"
	switch code {
	case 8:
		if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-04"
	switch code {
	case 12:
		if m5(d, ix, g, n) {
			r5(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-05"
	switch code {
	case 13:
		if m6(d, ix, g, n) {
			r6(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-06"
	switch code {
	case 11:
		if m7(d, ix, g, n) {
			r7(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-07"
	switch code {
	case 14:
		if m8(d, ix, g, n) {
			r8(d, ix, g, n, out)
		} else if m9(d, ix, g, n) {
			r9(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-08"
	switch code {
	case 9:
		if m10(d, ix, g, n) {
			r10(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-09"
	switch code {
	case 1:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-10"
	switch code {
	case 17:
		if m12(d, ix, g, n) {
			r12(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-11"
	switch code {
	case 2:
		if m13(d, ix, g, n) {
			r13(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-12"
	switch code {
	case 2:
		if m14(d, ix, g, n) {
			r14(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-13"
	switch code {
	case 14:
		if m15(d, ix, g, n) {
			r15(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-14"
	switch code {
	case 2:
		if m16(d, ix, g, n) {
			r16(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-15"
	switch code {
	case 19:
		if m17(d, ix, g, n) {
			r17(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-16"
	switch code {
	case 20:
		if m18(d, ix, g, n) {
			r18(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-CL-01"
	switch code {
	case 5:
		if m19(d, ix, g, n) {
			r19(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-CL-02"
	switch code {
	case 8:
		if m20(d, ix, g, n) {
			r20(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-CL-03"
	switch code {
	case 8:
		if m21(d, ix, g, n) {
			r21(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-CL-04"
	switch code {
	case 11:
		if m22(d, ix, g, n) {
			r22(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-CL-05"
	switch code {
	case 2:
		if m23(d, ix, g, n) {
			r23(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-CL-06"
	switch code {
	case 19:
		if m24(d, ix, g, n) {
			r24(d, ix, g, n, out)
		} else if m25(d, ix, g, n) {
			r25(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-CL-07"
	switch code {
	case 11:
		if m26(d, ix, g, n) {
			r26(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-CL-08"
	switch code {
	case 11:
		if m27(d, ix, g, n) {
			r27(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-CL-09"
	switch code {
	case 24:
		if m28(d, ix, g, n) {
			r28(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-CL-10"
	switch code {
	case 28:
		if m29(d, ix, g, n) {
			r29(d, ix, g, n, out)
		}
	}
	// pattern "BR-FR-CDV-CL-11"
	switch code {
	case 1:
		if m30(d, ix, g, n) {
			r30(d, ix, g, n, out)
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
