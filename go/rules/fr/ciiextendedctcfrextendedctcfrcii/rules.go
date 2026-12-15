// Code généré par sch2go — NE PAS MODIFIER.

package ciiextendedctcfrextendedctcfrcii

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
	AssertsTotal    = 773
	AssertsCompiled = 773
)

// Unsupported liste ce que le générateur n'a pas pu traduire.
var Unsupported = []rt.Unsupported{}

var re0 = regexp.MustCompile("^\\s*(\\d{4})(1[0-2]|0[1-9]){1}(3[01]|[12][0-9]|0[1-9]){1}\\s*$")

// nameCode : code entier de chaque nom qualifié utilisé par les règles.
func nameCode(ns, local string) uint16 {
	switch local {
	case "AccountName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 303
		}
	case "ActualAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 22
		}
	case "ActualDeliverySupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 86
		}
	case "ActualDespatchSupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 209
		}
	case "ActualPickUpSupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 210
		}
	case "ActualReceiptSupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 212
		}
	case "ActualTradeCurrencyExchange":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 187
		}
	case "AdditionalReferenceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 162
		}
	case "AdditionalReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 3
		}
	case "AdditionalStreetName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 370
		}
	case "AllowanceChargeBasisAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 337
		}
	case "AllowanceTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 41
		}
	case "AmountTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 232
		}
	case "ApplicableHeaderTradeAgreement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 52
		}
	case "ApplicableHeaderTradeDelivery":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 12
		}
	case "ApplicableHeaderTradeSettlement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 21
		}
	case "ApplicableMaterialGoodsCharacteristic":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 145
		}
	case "ApplicableProductCharacteristic":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 73
		}
	case "ApplicableProductCharacteristicCondition":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 143
		}
	case "ApplicableReferencedStandard":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 144
		}
	case "ApplicableTradeDeliveryTerms":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 169
		}
	case "ApplicableTradePaymentDiscountTerms":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 313
		}
	case "ApplicableTradePaymentPenaltyTerms":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 312
		}
	case "ApplicableTradeSettlementFinancialCard":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 5
		}
	case "ApplicableTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 61
		}
	case "ApplicationSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 96
		}
	case "AppliedAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 44
		}
	case "AppliedTradeAllowanceCharge":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 181
		}
	case "AppliedTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 85
		}
	case "AreaDensityMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 126
		}
	case "AssociatedDocumentLineDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 37
		}
	case "AssociatedReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 192
		}
	case "AssociatedRegisteredTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 257
		}
	case "AttachedSpecifiedBinaryFile":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 333
		}
	case "AttachmentBinaryObject":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 272
		}
	case "AttentionOf":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 367
		}
	case "AuthorizedLegalRegistration":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 240
		}
	case "BIMSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 94
		}
	case "BasisAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 27
		}
	case "BasisQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 184
		}
	case "BilledQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 66
		}
	case "BillingSpecifiedPeriod":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 70
		}
	case "BrandName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 128
		}
	case "BrandOwnerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 164
		}
	case "BuildingName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 360
		}
	case "BuildingNumber":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 369
		}
	case "BusinessProcessSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 93
		}
	case "BuyerAssignedAccountantTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 260
		}
	case "BuyerDeductibleTaxSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 349
		}
	case "BuyerNonDeductibleTaxSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 350
		}
	case "BuyerOrderReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 264
		}
	case "BuyerReference":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 167
		}
	case "BuyerRepayableTaxSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 346
		}
	case "BuyerRequisitionerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 168
		}
	case "BuyerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 55
		}
	case "CalculatedAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 81
		}
	case "CalculatedRate":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 334
		}
	case "CalculationPercent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 183
		}
	case "CalculationSequenceNumeric":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 335
		}
	case "CareOf":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 368
		}
	case "CategoryCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 24
		}
	case "CategoryName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 343
		}
	case "CategoryTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 23
		}
	case "CertificationEvidenceReferenceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 152
		}
	case "ChangeReason":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 179
		}
	case "ChannelCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 246
		}
	case "ChargeAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 69
		}
	case "ChargeFreeQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 199
		}
	case "ChargeIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 18
		}
	case "ChargeTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 42
		}
	case "CitySubDivisionName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 364
		}
	case "ClassCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 2
		}
	case "ClassName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 148
		}
	case "ClassProductCharacteristic":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 150
		}
	case "ClearingSystemName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 304
		}
	case "ColourCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 132
		}
	case "ColourDescription":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 133
		}
	case "CompleteDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 354
		}
	case "CompleteNumber":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 251
		}
	case "ConsumptionReportReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 213
		}
	case "Content":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 114
		}
	case "ContentCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 111
		}
	case "ContentTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 141
		}
	case "ContinuousIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 358
		}
	case "ContractReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 173
		}
	case "ControlRequirementIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 102
		}
	case "CopyIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 100
		}
	case "CostReferenceDimensionPattern":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 233
		}
	case "CountryID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 17
		}
	case "CountryName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 365
		}
	case "CountrySubDivisionID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 366
		}
	case "CreditAvailableAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 300
		}
	case "CreditLimitAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 299
		}
	case "CreditReason":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 288
		}
	case "CreditReasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 287
		}
	case "CreditorReferenceIssuerID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 283
		}
	case "CreditorReferenceType":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 282
		}
	case "CreditorReferenceTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 281
		}
	case "CrossIndustryInvoice":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 14
		}
	case "CurrencyCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 338
		}
	case "CustomsDutyIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 340
		}
	case "DateTime":
		if ns == "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100" {
			return 99
		}
	case "DateTimeString":
		if ns == "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100" {
			return 51
		}
	case "DefinedTradeContact":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 241
		}
	case "DeliveryNoteReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 279
		}
	case "DeliveryTradeLocation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 190
		}
	case "DeliveryTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 170
		}
	case "DemandForecastReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 174
		}
	case "DepartmentName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 271
		}
	case "Description":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 60
		}
	case "DescriptionBinaryObject":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 273
		}
	case "DescriptionCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 115
		}
	case "DesignatedProductClassification":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 1
		}
	case "Designation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 134
		}
	case "DespatchAdviceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 332
		}
	case "DespatchedQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 203
		}
	case "DirectTelephoneUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 247
		}
	case "DiscountIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 218
		}
	case "DrainedNetWeightMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 130
		}
	case "DueDateDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 59
		}
	case "DueDateTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 89
		}
	case "DuePayableAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 32
		}
	case "DurationMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 352
		}
	case "EarliestOccurrenceDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 276
		}
	case "EffectiveSpecifiedPeriod":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 112
		}
	case "EmailURIUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 250
		}
	case "EndDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 71
		}
	case "EndItemName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 125
		}
	case "EndItemTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 124
		}
	case "EndPointURIUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 258
		}
	case "ExchangedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 49
		}
	case "ExchangedDocumentContext":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 47
		}
	case "ExemptionReason":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 83
		}
	case "ExemptionReasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 84
		}
	case "ExpiryDate":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 296
		}
	case "FactoringAgreementReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 316
		}
	case "FactoringListReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 317
		}
	case "FaxUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 249
		}
	case "FormattedCancellationAnnouncedLaunchDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 135
		}
	case "FormattedIssueDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 331
		}
	case "FormattedLatestProductDataChangeDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 136
		}
	case "FromEventCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 306
		}
	case "GlobalID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 64
		}
	case "GrandTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 31
		}
	case "GrossLineTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 224
		}
	case "GrossPriceProductTradePrice":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 176
		}
	case "GrossWeightMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 122
		}
	case "GuaranteeMethodCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 293
		}
	case "GuidelineSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 48
		}
	case "IBANID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 10
		}
	case "ID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 6
		}
	case "IncludedNote":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 109
		}
	case "IncludedReferencedProduct":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 165
		}
	case "IncludedSpecifiedMarketplace":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 195
		}
	case "IncludedSubordinateTradeLineItem":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 118
		}
	case "IncludedSupplyChainPackaging":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 205
		}
	case "IncludedSupplyChainTradeLineItem":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 36
		}
	case "IncludedTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 188
		}
	case "InclusiveIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 353
		}
	case "Indicator":
		if ns == "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100" {
			return 19
		}
	case "IndicatorString":
		if ns == "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100" {
			return 219
		}
	case "IndividualTradeProductInstance":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 151
		}
	case "Information":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 325
		}
	case "InformationAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 221
		}
	case "InformationNote":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 166
		}
	case "InspectionReferenceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 153
		}
	case "InstantMessagingUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 254
		}
	case "InstructionTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 308
		}
	case "InterestRatePercent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 301
		}
	case "InvoiceApplicableTradeCurrencyExchange":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 290
		}
	case "InvoiceCurrencyCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 35
		}
	case "InvoiceDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 285
		}
	case "InvoiceIssuerReference":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 216
		}
	case "InvoiceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 78
		}
	case "IssueDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 50
		}
	case "IssuerAssignedID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 4
		}
	case "IssuerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 113
		}
	case "ItemBuyerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 194
		}
	case "JobTitle":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 242
		}
	case "Jurisdiction":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 339
		}
	case "LanguageID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 103
		}
	case "LatestOccurrenceDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 275
		}
	case "LegalClassificationCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 239
		}
	case "LegalRightsOwnerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 163
		}
	case "LetterOfCreditReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 315
		}
	case "LineFive":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 362
		}
	case "LineFour":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 361
		}
	case "LineID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 62
		}
	case "LineStatusCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 117
		}
	case "LineStatusReasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 38
		}
	case "LineTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 29
		}
	case "LineTotalBasisAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 336
		}
	case "LinearSpatialDimension":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 156
		}
	case "LocationFinancialInstitutionAddress":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 305
		}
	case "LogoAssociatedSpecifiedBinaryFile":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 259
		}
	case "MSDSReferenceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 161
		}
	case "ManufacturerAssignedID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 119
		}
	case "ManufacturerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 159
		}
	case "MaximumLinearSpatialDimension":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 158
		}
	case "MaximumQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 178
		}
	case "MeasurementMethodCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 137
		}
	case "MessageStandardSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 98
		}
	case "MicrochipIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 295
		}
	case "MinimumLinearSpatialDimension":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 157
		}
	case "MinimumQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 177
		}
	case "MobileTelephoneUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 248
		}
	case "Name":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 54
		}
	case "NetIncludingTaxesLineTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 226
		}
	case "NetLineTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 225
		}
	case "NetPriceProductTradePrice":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 68
		}
	case "NetWeightMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 121
		}
	case "NextInvoiceDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 286
		}
	case "OccurrenceDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 87
		}
	case "OccurrenceLogisticsLocation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 278
		}
	case "OccurrenceSpecifiedPeriod":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 277
		}
	case "OpenIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 355
		}
	case "OrderResponseReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 265
		}
	case "OrderUnitConversionFactorNumeric":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 180
		}
	case "OriginTradeCountry":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 154
		}
	case "PackageQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 200
		}
	case "PackingListReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 214
		}
	case "ParentLineID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 116
		}
	case "PartialPaymentAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 311
		}
	case "PartialPaymentPercent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 309
		}
	case "PayableSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 229
		}
	case "PayeePartyCreditorFinancialAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 7
		}
	case "PayeeTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 76
		}
	case "PayerPartyDebtorFinancialAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 302
		}
	case "PayerSpecifiedDebtorFinancialInstitution":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 90
		}
	case "PaymentApplicableTradeCurrencyExchange":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 291
		}
	case "PaymentChannelCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 292
		}
	case "PaymentCurrencyCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 284
		}
	case "PaymentMeansID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 310
		}
	case "PaymentMethodCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 294
		}
	case "PaymentReference":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 215
		}
	case "PersonID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 244
		}
	case "PersonName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 270
		}
	case "PlaceApplicableTradeLocation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 351
		}
	case "PostOfficeBox":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 359
		}
	case "PostalTradeAddress":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 16
		}
	case "PrepaidIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 185
		}
	case "PresentationSpecifiedBinaryFile":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 160
		}
	case "PreviousDeliverySupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 280
		}
	case "PreviousRevisionID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 108
		}
	case "PriceListReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 267
		}
	case "ProFormaInvoiceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 314
		}
	case "ProductEndUserTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 262
		}
	case "ProductGroupID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 123
		}
	case "ProductUnitQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 201
		}
	case "ProductValueExcludingTobaccoTaxInformationAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 323
		}
	case "ProductWeightLossInformationAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 227
		}
	case "PromotionalDealReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 175
		}
	case "ProprietaryID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 11
		}
	case "PurchaseConditionsReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 268
		}
	case "PurchaseSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 234
		}
	case "Purpose":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 101
		}
	case "PurposeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 104
		}
	case "QuotationReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 172
		}
	case "RateApplicablePercent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 82
		}
	case "Reason":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 25
		}
	case "ReasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 26
		}
	case "ReceivableSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 230
		}
	case "ReceivedQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 198
		}
	case "Reference":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 237
		}
	case "ReferenceTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 329
		}
	case "RelatedSupplyChainConsignment":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 206
		}
	case "RelevantTradeLocation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 171
		}
	case "RequestedDeliverySupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 211
		}
	case "RequestedQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 197
		}
	case "RequisitionerReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 193
		}
	case "Responsibility":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 243
		}
	case "RetailValueExcludingTaxInformationAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 321
		}
	case "RevisionDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 105
		}
	case "RevisionID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 107
		}
	case "RoleCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 238
		}
	case "RoundingAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 46
		}
	case "SalesSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 235
		}
	case "ScenarioSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 95
		}
	case "SeasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 356
		}
	case "SectionName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 330
		}
	case "SellerAssignedAccountantTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 261
		}
	case "SellerAssignedID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 327
		}
	case "SellerOrderReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 263
		}
	case "SellerPayableTaxSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 347
		}
	case "SellerRefundableTaxSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 348
		}
	case "SellerTaxRepresentativeTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 80
		}
	case "SellerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 53
		}
	case "SequenceNumeric":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 182
		}
	case "ServiceSupplyTradeCountry":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 345
		}
	case "SetTriggerCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 231
		}
	case "SettlementPeriodMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 307
		}
	case "ShipFromTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 208
		}
	case "ShipToTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 15
		}
	case "SpecifiedAdvancePayment":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 318
		}
	case "SpecifiedContactPerson":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 256
		}
	case "SpecifiedDeliveryAdjustment":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 204
		}
	case "SpecifiedDocumentVersion":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 326
		}
	case "SpecifiedFinancialAdjustment":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 228
		}
	case "SpecifiedLegalOrganization":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 77
		}
	case "SpecifiedLineTradeAgreement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 67
		}
	case "SpecifiedLineTradeDelivery":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 65
		}
	case "SpecifiedLineTradeSettlement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 39
		}
	case "SpecifiedLogisticsServiceCharge":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 43
		}
	case "SpecifiedNote":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 255
		}
	case "SpecifiedProcuringProject":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 269
		}
	case "SpecifiedTaxRegistration":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 79
		}
	case "SpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 344
		}
	case "SpecifiedTradeAllowanceCharge":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 20
		}
	case "SpecifiedTradePaymentTerms":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 58
		}
	case "SpecifiedTradeProduct":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 63
		}
	case "SpecifiedTradeSettlementFinancialCard":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 236
		}
	case "SpecifiedTradeSettlementHeaderMonetarySummation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 28
		}
	case "SpecifiedTradeSettlementLineMonetarySummation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 40
		}
	case "SpecifiedTradeSettlementPaymentMeans":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 8
		}
	case "SpecifiedTransactionID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 91
		}
	case "StartDateFlexibilityCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 357
		}
	case "StartDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 72
		}
	case "StatusCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 328
		}
	case "StreetName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 363
		}
	case "SubBrandName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 129
		}
	case "SubClassCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 149
		}
	case "Subject":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 110
		}
	case "SubjectCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 371
		}
	case "SubordinateTradeCountrySubDivision":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 155
		}
	case "SubsetSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 97
		}
	case "SubtotalCalculatedTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 220
		}
	case "SupplyChainTradeTransaction":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 13
		}
	case "SupplyInstructionReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 266
		}
	case "SystemID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 146
		}
	case "SystemName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 147
		}
	case "TaxApplicableTradeCurrencyExchange":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 289
		}
	case "TaxBasisAllowanceRate":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 341
		}
	case "TaxBasisTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 30
		}
	case "TaxCurrencyCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 33
		}
	case "TaxPointDate":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 88
		}
	case "TaxTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 34
		}
	case "TelephoneUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 245
		}
	case "TelexUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 252
		}
	case "TestIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 92
		}
	case "TheoreticalWeightMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 202
		}
	case "TotalAdjustmentAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 217
		}
	case "TotalAllowanceChargeAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 222
		}
	case "TotalDepositFeeInformationAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 322
		}
	case "TotalDiscountAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 320
		}
	case "TotalPrepaidAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 45
		}
	case "TotalRetailValueInformationAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 223
		}
	case "TradeComparisonReferencePrice":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 191
		}
	case "TradeName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 120
		}
	case "Type":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 342
		}
	case "TypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 9
		}
	case "URIID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 57
		}
	case "URIUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 56
		}
	case "UltimateCustomerOrderReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 196
		}
	case "UltimatePayeeTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 319
		}
	case "UltimateShipToTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 207
		}
	case "UnitBasisAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 186
		}
	case "UnitQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 274
		}
	case "UseDescription":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 127
		}
	case "VOIPUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 253
		}
	case "ValidFromDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 298
		}
	case "ValiditySpecifiedPeriod":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 189
		}
	case "ValuationBreakdownStatement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 324
		}
	case "Value":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 74
		}
	case "ValueCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 138
		}
	case "ValueDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 139
		}
	case "ValueIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 140
		}
	case "ValueMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 75
		}
	case "ValueSpecifiedBinaryFile":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 142
		}
	case "VariableMeasureIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 131
		}
	case "VerificationNumeric":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 297
		}
	case "VersionID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 106
		}
	}
	return 0
}

type globals struct {
	d      *rt.Doc
	ix     *rt.Index
	h0v    []rt.Node
	h0ok   bool
	h1v    []rt.Node
	h1ok   bool
	h2v    []rt.Node
	h2ok   bool
	h3v    []rt.Node
	h3ok   bool
	h4v    []rt.Node
	h4ok   bool
	h5v    []rt.Node
	h5ok   bool
	h6v    []rt.Dec
	h6ok   bool
	h7v    []rt.Node
	h7ok   bool
	h8v    []rt.Dec
	h8ok   bool
	h9v    []rt.Dec
	h9ok   bool
	h10v   []rt.Dec
	h10ok  bool
	h11v   []rt.Dec
	h11ok  bool
	h12v   []rt.Dec
	h12ok  bool
	h13v   []rt.Node
	h13ok  bool
	h14v   []rt.Node
	h14ok  bool
	h15v   []rt.Node
	h15ok  bool
	h16v   []rt.Node
	h16ok  bool
	h17v   []rt.Node
	h17ok  bool
	h18v   []rt.Node
	h18ok  bool
	h19v   []rt.Node
	h19ok  bool
	h20v   []rt.Node
	h20ok  bool
	h21v   []rt.Node
	h21ok  bool
	h22v   []rt.Node
	h22ok  bool
	h23v   []rt.Node
	h23ok  bool
	h24v   []rt.Node
	h24ok  bool
	h25v   []rt.Node
	h25ok  bool
	h26v   []rt.Node
	h26ok  bool
	h27v   []rt.Node
	h27ok  bool
	h28v   []rt.Node
	h28ok  bool
	h29v   []rt.Node
	h29ok  bool
	h30v   []rt.Node
	h30ok  bool
	h31v   []rt.Node
	h31ok  bool
	h32v   []rt.Node
	h32ok  bool
	h33v   []rt.Node
	h33ok  bool
	h34v   []rt.Node
	h34ok  bool
	h35v   []rt.Node
	h35ok  bool
	h36v   []rt.Node
	h36ok  bool
	h37v   []rt.Node
	h37ok  bool
	h38v   []rt.Node
	h38ok  bool
	h39v   []rt.Node
	h39ok  bool
	h40v   []rt.Node
	h40ok  bool
	h41v   []rt.Node
	h41ok  bool
	h42v   []rt.Node
	h42ok  bool
	h43v   []rt.Node
	h43ok  bool
	h44v   []rt.Node
	h44ok  bool
	h45v   []rt.Node
	h45ok  bool
	h46v   []rt.Node
	h46ok  bool
	h47v   []rt.Node
	h47ok  bool
	h48v   []rt.Node
	h48ok  bool
	h49v   []rt.Node
	h49ok  bool
	h50v   []rt.Node
	h50ok  bool
	h51v   []rt.Node
	h51ok  bool
	h52v   []rt.Node
	h52ok  bool
	h53v   []rt.Node
	h53ok  bool
	h54v   []rt.Node
	h54ok  bool
	h55v   []rt.Node
	h55ok  bool
	h56v   []rt.Node
	h56ok  bool
	h57v   []rt.Node
	h57ok  bool
	h58v   []rt.Node
	h58ok  bool
	h59v   []rt.Node
	h59ok  bool
	h60v   []rt.Node
	h60ok  bool
	h61v   []rt.Node
	h61ok  bool
	h62v   []rt.Node
	h62ok  bool
	h63v   []rt.Node
	h63ok  bool
	h64v   []rt.Node
	h64ok  bool
	h65v   []rt.Node
	h65ok  bool
	h66v   []rt.Node
	h66ok  bool
	h67v   []rt.Node
	h67ok  bool
	h68v   []rt.Node
	h68ok  bool
	h69v   []rt.Node
	h69ok  bool
	h70v   []rt.Node
	h70ok  bool
	h71v   []rt.Node
	h71ok  bool
	h72v   []rt.Node
	h72ok  bool
	h73v   []rt.Node
	h73ok  bool
	h74v   []rt.Node
	h74ok  bool
	h75v   []rt.Node
	h75ok  bool
	h76v   []rt.Node
	h76ok  bool
	h77v   []rt.Node
	h77ok  bool
	h78v   []rt.Node
	h78ok  bool
	h79v   []rt.Node
	h79ok  bool
	h80v   []rt.Node
	h80ok  bool
	h81v   []rt.Node
	h81ok  bool
	h82v   []rt.Node
	h82ok  bool
	h83v   []rt.Node
	h83ok  bool
	h84v   []rt.Node
	h84ok  bool
	h85v   []rt.Node
	h85ok  bool
	h86v   []rt.Node
	h86ok  bool
	h87v   []rt.Node
	h87ok  bool
	h88v   []rt.Node
	h88ok  bool
	h89v   []rt.Node
	h89ok  bool
	h90v   []rt.Node
	h90ok  bool
	h91v   []rt.Node
	h91ok  bool
	h92v   []rt.Node
	h92ok  bool
	h93v   []rt.Node
	h93ok  bool
	h94v   []rt.Node
	h94ok  bool
	h95v   []rt.Node
	h95ok  bool
	h96v   []rt.Node
	h96ok  bool
	h97v   []rt.Node
	h97ok  bool
	h98v   []rt.Node
	h98ok  bool
	h99v   []rt.Node
	h99ok  bool
	h100v  []rt.Node
	h100ok bool
	h101v  []rt.Node
	h101ok bool
	h102v  []rt.Node
	h102ok bool
	h103v  []rt.Node
	h103ok bool
	h104v  []rt.Node
	h104ok bool
	h105v  []rt.Node
	h105ok bool
	h106v  []rt.Node
	h106ok bool
	h107v  []rt.Node
	h107ok bool
	h108v  []rt.Node
	h108ok bool
	h109v  []rt.Node
	h109ok bool
	h110v  []rt.Node
	h110ok bool
	h111v  []rt.Node
	h111ok bool
	h112v  []rt.Node
	h112ok bool
	h113v  []rt.Node
	h113ok bool
	h114v  []rt.Node
	h114ok bool
	h115v  []rt.Node
	h115ok bool
	h116v  []rt.Node
	h116ok bool
	h117v  []rt.Node
	h117ok bool
	h118v  []rt.Node
	h118ok bool
	h119v  []rt.Node
	h119ok bool
	h120v  []rt.Node
	h120ok bool
	h121v  []rt.Node
	h121ok bool
	h122v  []rt.Node
	h122ok bool
	h123v  []rt.Node
	h123ok bool
	h124v  []rt.Node
	h124ok bool
	h125v  []rt.Node
	h125ok bool
	h126v  []rt.Node
	h126ok bool
	h127v  []rt.Dec
	h127ok bool
	h128v  []rt.Dec
	h128ok bool
	h129v  []rt.Dec
	h129ok bool
	h130v  []rt.Node
	h130ok bool
	h131v  []rt.Node
	h131ok bool
	h132v  []rt.Dec
	h132ok bool
	h133v  []rt.Node
	h133ok bool
	h134v  []rt.Node
	h134ok bool
	h135v  []rt.Node
	h135ok bool
	h136v  []rt.Node
	h136ok bool
	h137v  []rt.Node
	h137ok bool
	h138v  []rt.Node
	h138ok bool
	h139v  []rt.Node
	h139ok bool
	h140v  []rt.Node
	h140ok bool
	h141v  []rt.Node
	h141ok bool
	h142v  []rt.Node
	h142ok bool
	h143v  []rt.Node
	h143ok bool
	h144v  []rt.Node
	h144ok bool
	h145v  []rt.Node
	h145ok bool
	h146v  []rt.Node
	h146ok bool
	h147v  []rt.Node
	h147ok bool
	h148v  []rt.Node
	h148ok bool
	h149v  []rt.Node
	h149ok bool
	h150v  []rt.Node
	h150ok bool
	h151v  []rt.Node
	h151ok bool
	h152v  []rt.Node
	h152ok bool
	h153v  []string
	h153ok bool
}

func newGlobals(d *rt.Doc, ix *rt.Index) *globals {
	g := &globals{d: d, ix: ix}
	return g
}

func (g *globals) h0() iter.Seq[rt.Node] {
	if !g.h0ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h0v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n32 rt.Node) iter.Seq[rt.Node] { return ix.Children(n32, 13) }), func(n33 rt.Node) iter.Seq[rt.Node] { return ix.Children(n33, 21) }), func(n34 rt.Node) iter.Seq[rt.Node] { return ix.Children(n34, 33) }))
		g.h0ok = true
	}
	return rt.SliceSeq(g.h0v)
}

func (g *globals) h1() iter.Seq[rt.Node] {
	if !g.h1ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h1v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n35 rt.Node) iter.Seq[rt.Node] { return ix.Children(n35, 13) }), func(n36 rt.Node) iter.Seq[rt.Node] { return ix.Children(n36, 21) }), func(n37 rt.Node) iter.Seq[rt.Node] { return ix.Children(n37, 33) }))
		g.h1ok = true
	}
	return rt.SliceSeq(g.h1v)
}

func (g *globals) h2() iter.Seq[rt.Node] {
	if !g.h2ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h2v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n39 rt.Node) iter.Seq[rt.Node] { return ix.Children(n39, 13) }), func(n40 rt.Node) iter.Seq[rt.Node] { return ix.Children(n40, 21) }), func(n41 rt.Node) iter.Seq[rt.Node] { return ix.Children(n41, 33) }))
		g.h2ok = true
	}
	return rt.SliceSeq(g.h2v)
}

func (g *globals) h3() iter.Seq[rt.Node] {
	if !g.h3ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h3v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n42 rt.Node) iter.Seq[rt.Node] { return ix.Children(n42, 13) }), func(n43 rt.Node) iter.Seq[rt.Node] { return ix.Children(n43, 21) }), func(n44 rt.Node) iter.Seq[rt.Node] { return ix.Children(n44, 33) }))
		g.h3ok = true
	}
	return rt.SliceSeq(g.h3v)
}

func (g *globals) h4() iter.Seq[rt.Node] {
	if !g.h4ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h4v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n45 rt.Node) iter.Seq[rt.Node] { return ix.Children(n45, 13) }), func(n46 rt.Node) iter.Seq[rt.Node] { return ix.Children(n46, 21) }), func(n47 rt.Node) iter.Seq[rt.Node] { return ix.Children(n47, 35) }))
		g.h4ok = true
	}
	return rt.SliceSeq(g.h4v)
}

func (g *globals) h5() iter.Seq[rt.Node] {
	if !g.h5ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h5v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n66 rt.Node) iter.Seq[rt.Node] { return ix.Children(n66, 13) }), func(n67 rt.Node) iter.Seq[rt.Node] { return ix.Children(n67, 21) }), func(n68 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n68, 20), func(p69 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p69, 18), func(n70 rt.Node) iter.Seq[rt.Node] { return ix.Children(n70, 19) })), "false", rt.Eq)
			})
		}))
		g.h5ok = true
	}
	return rt.SliceSeq(g.h5v)
}

func (g *globals) h6() iter.Seq[rt.Dec] {
	if !g.h6ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h6v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n71 rt.Node) iter.Seq[rt.Node] { return ix.Children(n71, 13) }), func(n72 rt.Node) iter.Seq[rt.Node] { return ix.Children(n72, 21) }), func(n73 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n73, 20), func(p74 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p74, 18), func(n75 rt.Node) iter.Seq[rt.Node] { return ix.Children(n75, 19) })), "false", rt.Eq)
			})
		}), func(n76 rt.Node) iter.Seq[rt.Node] { return ix.Children(n76, 22) }), func(m77 rt.Node) rt.Dec { return d.NodeDec(m77) }))
		g.h6ok = true
	}
	return rt.SliceSeq(g.h6v)
}

func (g *globals) h7() iter.Seq[rt.Node] {
	if !g.h7ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h7v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n88 rt.Node) iter.Seq[rt.Node] { return ix.Children(n88, 13) }), func(n89 rt.Node) iter.Seq[rt.Node] { return ix.Children(n89, 21) }), func(n90 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n90, 20), func(p91 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p91, 18), func(n92 rt.Node) iter.Seq[rt.Node] { return ix.Children(n92, 19) })), "true", rt.Eq)
			})
		}))
		g.h7ok = true
	}
	return rt.SliceSeq(g.h7v)
}

func (g *globals) h8() iter.Seq[rt.Dec] {
	if !g.h8ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h8v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n93 rt.Node) iter.Seq[rt.Node] { return ix.Children(n93, 13) }), func(n94 rt.Node) iter.Seq[rt.Node] { return ix.Children(n94, 21) }), func(n95 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n95, 20), func(p96 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p96, 18), func(n97 rt.Node) iter.Seq[rt.Node] { return ix.Children(n97, 19) })), "true", rt.Eq)
			})
		}), func(n98 rt.Node) iter.Seq[rt.Node] { return ix.Children(n98, 22) }), func(m99 rt.Node) rt.Dec { return d.NodeDec(m99) }))
		g.h8ok = true
	}
	return rt.SliceSeq(g.h8v)
}

func (g *globals) h9() iter.Seq[rt.Dec] {
	if !g.h9ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h9v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n100 rt.Node) iter.Seq[rt.Node] { return ix.Children(n100, 13) }), func(n101 rt.Node) iter.Seq[rt.Node] { return ix.Children(n101, 21) }), func(n102 rt.Node) iter.Seq[rt.Node] { return ix.Children(n102, 43) }), func(n103 rt.Node) iter.Seq[rt.Node] { return ix.Children(n103, 44) }), func(m104 rt.Node) rt.Dec { return d.NodeDec(m104) }))
		g.h9ok = true
	}
	return rt.SliceSeq(g.h9v)
}

func (g *globals) h10() iter.Seq[rt.Dec] {
	if !g.h10ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h10v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n127 rt.Node) iter.Seq[rt.Node] { return ix.Children(n127, 13) }), func(n128 rt.Node) iter.Seq[rt.Node] { return ix.Children(n128, 21) }), func(n129 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n129, 20), func(p130 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p130, 18), func(n131 rt.Node) iter.Seq[rt.Node] { return ix.Children(n131, 19) })), "false", rt.Eq)
			})
		}), func(n132 rt.Node) iter.Seq[rt.Node] { return ix.Children(n132, 22) }), func(m133 rt.Node) rt.Dec { return d.NodeDec(m133) }))
		g.h10ok = true
	}
	return rt.SliceSeq(g.h10v)
}

func (g *globals) h11() iter.Seq[rt.Dec] {
	if !g.h11ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h11v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n135 rt.Node) iter.Seq[rt.Node] { return ix.Children(n135, 13) }), func(n136 rt.Node) iter.Seq[rt.Node] { return ix.Children(n136, 21) }), func(n137 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n137, 20), func(p138 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p138, 18), func(n139 rt.Node) iter.Seq[rt.Node] { return ix.Children(n139, 19) })), "true", rt.Eq)
			})
		}), func(n140 rt.Node) iter.Seq[rt.Node] { return ix.Children(n140, 22) }), func(m141 rt.Node) rt.Dec { return d.NodeDec(m141) }))
		g.h11ok = true
	}
	return rt.SliceSeq(g.h11v)
}

func (g *globals) h12() iter.Seq[rt.Dec] {
	if !g.h12ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h12v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n142 rt.Node) iter.Seq[rt.Node] { return ix.Children(n142, 13) }), func(n143 rt.Node) iter.Seq[rt.Node] { return ix.Children(n143, 21) }), func(n144 rt.Node) iter.Seq[rt.Node] { return ix.Children(n144, 43) }), func(n145 rt.Node) iter.Seq[rt.Node] { return ix.Children(n145, 44) }), func(m146 rt.Node) rt.Dec { return d.NodeDec(m146) }))
		g.h12ok = true
	}
	return rt.SliceSeq(g.h12v)
}

func (g *globals) h13() iter.Seq[rt.Node] {
	if !g.h13ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h13v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n195 rt.Node) iter.Seq[rt.Node] { return ix.Children(n195, 13) }), func(n196 rt.Node) iter.Seq[rt.Node] { return ix.Children(n196, 21) }), func(n197 rt.Node) iter.Seq[rt.Node] { return ix.Children(n197, 35) }))
		g.h13ok = true
	}
	return rt.SliceSeq(g.h13v)
}

func (g *globals) h14() iter.Seq[rt.Node] {
	if !g.h14ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h14v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n198 rt.Node) iter.Seq[rt.Node] { return ix.Children(n198, 13) }), func(n199 rt.Node) iter.Seq[rt.Node] { return ix.Children(n199, 21) }), func(n200 rt.Node) iter.Seq[rt.Node] { return ix.Children(n200, 35) }))
		g.h14ok = true
	}
	return rt.SliceSeq(g.h14v)
}

func (g *globals) h15() iter.Seq[rt.Node] {
	if !g.h15ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h15v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n202 rt.Node) iter.Seq[rt.Node] { return ix.Children(n202, 13) }), func(n203 rt.Node) iter.Seq[rt.Node] { return ix.Children(n203, 21) }), func(n204 rt.Node) iter.Seq[rt.Node] { return ix.Children(n204, 33) }))
		g.h15ok = true
	}
	return rt.SliceSeq(g.h15v)
}

func (g *globals) h16() iter.Seq[rt.Node] {
	if !g.h16ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h16v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n205 rt.Node) iter.Seq[rt.Node] { return ix.Children(n205, 13) }), func(n206 rt.Node) iter.Seq[rt.Node] { return ix.Children(n206, 21) }), func(n207 rt.Node) iter.Seq[rt.Node] { return ix.Children(n207, 33) }))
		g.h16ok = true
	}
	return rt.SliceSeq(g.h16v)
}

func (g *globals) h17() iter.Seq[rt.Node] {
	if !g.h17ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h17v = rt.Collect(ix.Descendants(rt.Node(0), 36))
		g.h17ok = true
	}
	return rt.SliceSeq(g.h17v)
}

func (g *globals) h18() iter.Seq[rt.Node] {
	if !g.h18ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h18v = rt.Collect(ix.Descendants(rt.Node(0), 32))
		g.h18ok = true
	}
	return rt.SliceSeq(g.h18v)
}

func (g *globals) h19() iter.Seq[rt.Node] {
	if !g.h19ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h19v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 58), func(n254 rt.Node) iter.Seq[rt.Node] { return ix.Children(n254, 59) }))
		g.h19ok = true
	}
	return rt.SliceSeq(g.h19v)
}

func (g *globals) h20() iter.Seq[rt.Node] {
	if !g.h20ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h20v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 58), func(n255 rt.Node) iter.Seq[rt.Node] { return ix.Children(n255, 60) }))
		g.h20ok = true
	}
	return rt.SliceSeq(g.h20v)
}

func (g *globals) h21() iter.Seq[rt.Node] {
	if !g.h21ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h21v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n256 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n256, 61), func(p257 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p257, 24)), "S", rt.Eq) })
		}))
		g.h21ok = true
	}
	return rt.SliceSeq(g.h21v)
}

func (g *globals) h22() iter.Seq[rt.Node] {
	if !g.h22ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h22v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p258 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p258), func(n259 rt.Node) iter.Seq[rt.Node] { return ix.Children(n259, 37) }), func(n260 rt.Node) iter.Seq[rt.Node] { return ix.Children(n260, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p258), func(n261 rt.Node) iter.Seq[rt.Node] { return ix.Children(n261, 37) }), func(n262 rt.Node) iter.Seq[rt.Node] { return ix.Children(n262, 38) })), "DETAIL", rt.Eq))
		}), func(n263 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n263, 61), func(p264 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p264, 24)), "S", rt.Eq) })
		}))
		g.h22ok = true
	}
	return rt.SliceSeq(g.h22v)
}

func (g *globals) h23() iter.Seq[rt.Node] {
	if !g.h23ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h23v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p265 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p265, 24)), "S", rt.Eq) }))
		g.h23ok = true
	}
	return rt.SliceSeq(g.h23v)
}

func (g *globals) h24() iter.Seq[rt.Node] {
	if !g.h24ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h24v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n266 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n266, 61), func(p267 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p267, 24)), "S", rt.Eq) })
		}))
		g.h24ok = true
	}
	return rt.SliceSeq(g.h24v)
}

func (g *globals) h25() iter.Seq[rt.Node] {
	if !g.h25ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h25v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p268 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p268), func(n269 rt.Node) iter.Seq[rt.Node] { return ix.Children(n269, 37) }), func(n270 rt.Node) iter.Seq[rt.Node] { return ix.Children(n270, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p268), func(n271 rt.Node) iter.Seq[rt.Node] { return ix.Children(n271, 37) }), func(n272 rt.Node) iter.Seq[rt.Node] { return ix.Children(n272, 38) })), "DETAIL", rt.Eq))
		}), func(n273 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n273, 61), func(p274 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p274, 24)), "S", rt.Eq) })
		}))
		g.h25ok = true
	}
	return rt.SliceSeq(g.h25v)
}

func (g *globals) h26() iter.Seq[rt.Node] {
	if !g.h26ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h26v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p275 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p275, 24)), "S", rt.Eq) }))
		g.h26ok = true
	}
	return rt.SliceSeq(g.h26v)
}

func (g *globals) h27() iter.Seq[rt.Node] {
	if !g.h27ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h27v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n276 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n276, 61), func(p277 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p277, 24)), "Z", rt.Eq) })
		}))
		g.h27ok = true
	}
	return rt.SliceSeq(g.h27v)
}

func (g *globals) h28() iter.Seq[rt.Node] {
	if !g.h28ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h28v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p278 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p278), func(n279 rt.Node) iter.Seq[rt.Node] { return ix.Children(n279, 37) }), func(n280 rt.Node) iter.Seq[rt.Node] { return ix.Children(n280, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p278), func(n281 rt.Node) iter.Seq[rt.Node] { return ix.Children(n281, 37) }), func(n282 rt.Node) iter.Seq[rt.Node] { return ix.Children(n282, 38) })), "DETAIL", rt.Eq))
		}), func(n283 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n283, 61), func(p284 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p284, 24)), "Z", rt.Eq) })
		}))
		g.h28ok = true
	}
	return rt.SliceSeq(g.h28v)
}

func (g *globals) h29() iter.Seq[rt.Node] {
	if !g.h29ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h29v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p285 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p285, 24)), "Z", rt.Eq) }))
		g.h29ok = true
	}
	return rt.SliceSeq(g.h29v)
}

func (g *globals) h30() iter.Seq[rt.Node] {
	if !g.h30ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h30v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n286 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n286, 61), func(p287 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p287, 24)), "Z", rt.Eq) })
		}))
		g.h30ok = true
	}
	return rt.SliceSeq(g.h30v)
}

func (g *globals) h31() iter.Seq[rt.Node] {
	if !g.h31ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h31v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p288 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p288), func(n289 rt.Node) iter.Seq[rt.Node] { return ix.Children(n289, 37) }), func(n290 rt.Node) iter.Seq[rt.Node] { return ix.Children(n290, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p288), func(n291 rt.Node) iter.Seq[rt.Node] { return ix.Children(n291, 37) }), func(n292 rt.Node) iter.Seq[rt.Node] { return ix.Children(n292, 38) })), "DETAIL", rt.Eq))
		}), func(n293 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n293, 61), func(p294 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p294, 24)), "Z", rt.Eq) })
		}))
		g.h31ok = true
	}
	return rt.SliceSeq(g.h31v)
}

func (g *globals) h32() iter.Seq[rt.Node] {
	if !g.h32ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h32v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p295 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p295, 24)), "Z", rt.Eq) }))
		g.h32ok = true
	}
	return rt.SliceSeq(g.h32v)
}

func (g *globals) h33() iter.Seq[rt.Node] {
	if !g.h33ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h33v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n296 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n296, 61), func(p297 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p297, 24)), "E", rt.Eq) })
		}))
		g.h33ok = true
	}
	return rt.SliceSeq(g.h33v)
}

func (g *globals) h34() iter.Seq[rt.Node] {
	if !g.h34ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h34v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p298 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p298), func(n299 rt.Node) iter.Seq[rt.Node] { return ix.Children(n299, 37) }), func(n300 rt.Node) iter.Seq[rt.Node] { return ix.Children(n300, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p298), func(n301 rt.Node) iter.Seq[rt.Node] { return ix.Children(n301, 37) }), func(n302 rt.Node) iter.Seq[rt.Node] { return ix.Children(n302, 38) })), "DETAIL", rt.Eq))
		}), func(n303 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n303, 61), func(p304 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p304, 24)), "E", rt.Eq) })
		}))
		g.h34ok = true
	}
	return rt.SliceSeq(g.h34v)
}

func (g *globals) h35() iter.Seq[rt.Node] {
	if !g.h35ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h35v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p305 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p305, 24)), "E", rt.Eq) }))
		g.h35ok = true
	}
	return rt.SliceSeq(g.h35v)
}

func (g *globals) h36() iter.Seq[rt.Node] {
	if !g.h36ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h36v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n306 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n306, 61), func(p307 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p307, 24)), "E", rt.Eq) })
		}))
		g.h36ok = true
	}
	return rt.SliceSeq(g.h36v)
}

func (g *globals) h37() iter.Seq[rt.Node] {
	if !g.h37ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h37v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p308 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p308), func(n309 rt.Node) iter.Seq[rt.Node] { return ix.Children(n309, 37) }), func(n310 rt.Node) iter.Seq[rt.Node] { return ix.Children(n310, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p308), func(n311 rt.Node) iter.Seq[rt.Node] { return ix.Children(n311, 37) }), func(n312 rt.Node) iter.Seq[rt.Node] { return ix.Children(n312, 38) })), "DETAIL", rt.Eq))
		}), func(n313 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n313, 61), func(p314 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p314, 24)), "E", rt.Eq) })
		}))
		g.h37ok = true
	}
	return rt.SliceSeq(g.h37v)
}

func (g *globals) h38() iter.Seq[rt.Node] {
	if !g.h38ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h38v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p315 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p315, 24)), "E", rt.Eq) }))
		g.h38ok = true
	}
	return rt.SliceSeq(g.h38v)
}

func (g *globals) h39() iter.Seq[rt.Node] {
	if !g.h39ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h39v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n316 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n316, 61), func(p317 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p317, 24)), "AE", rt.Eq) })
		}))
		g.h39ok = true
	}
	return rt.SliceSeq(g.h39v)
}

func (g *globals) h40() iter.Seq[rt.Node] {
	if !g.h40ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h40v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p318 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p318), func(n319 rt.Node) iter.Seq[rt.Node] { return ix.Children(n319, 37) }), func(n320 rt.Node) iter.Seq[rt.Node] { return ix.Children(n320, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p318), func(n321 rt.Node) iter.Seq[rt.Node] { return ix.Children(n321, 37) }), func(n322 rt.Node) iter.Seq[rt.Node] { return ix.Children(n322, 38) })), "DETAIL", rt.Eq))
		}), func(n323 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n323, 61), func(p324 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p324, 24)), "AE", rt.Eq) })
		}))
		g.h40ok = true
	}
	return rt.SliceSeq(g.h40v)
}

func (g *globals) h41() iter.Seq[rt.Node] {
	if !g.h41ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h41v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p325 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p325, 24)), "AE", rt.Eq) }))
		g.h41ok = true
	}
	return rt.SliceSeq(g.h41v)
}

func (g *globals) h42() iter.Seq[rt.Node] {
	if !g.h42ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h42v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n326 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n326, 61), func(p327 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p327, 24)), "AE", rt.Eq) })
		}))
		g.h42ok = true
	}
	return rt.SliceSeq(g.h42v)
}

func (g *globals) h43() iter.Seq[rt.Node] {
	if !g.h43ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h43v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p328 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p328), func(n329 rt.Node) iter.Seq[rt.Node] { return ix.Children(n329, 37) }), func(n330 rt.Node) iter.Seq[rt.Node] { return ix.Children(n330, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p328), func(n331 rt.Node) iter.Seq[rt.Node] { return ix.Children(n331, 37) }), func(n332 rt.Node) iter.Seq[rt.Node] { return ix.Children(n332, 38) })), "DETAIL", rt.Eq))
		}), func(n333 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n333, 61), func(p334 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p334, 24)), "AE", rt.Eq) })
		}))
		g.h43ok = true
	}
	return rt.SliceSeq(g.h43v)
}

func (g *globals) h44() iter.Seq[rt.Node] {
	if !g.h44ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h44v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p335 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p335, 24)), "AE", rt.Eq) }))
		g.h44ok = true
	}
	return rt.SliceSeq(g.h44v)
}

func (g *globals) h45() iter.Seq[rt.Node] {
	if !g.h45ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h45v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n336 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n336, 61), func(p337 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p337, 24)), "K", rt.Eq) })
		}))
		g.h45ok = true
	}
	return rt.SliceSeq(g.h45v)
}

func (g *globals) h46() iter.Seq[rt.Node] {
	if !g.h46ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h46v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p338 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p338), func(n339 rt.Node) iter.Seq[rt.Node] { return ix.Children(n339, 37) }), func(n340 rt.Node) iter.Seq[rt.Node] { return ix.Children(n340, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p338), func(n341 rt.Node) iter.Seq[rt.Node] { return ix.Children(n341, 37) }), func(n342 rt.Node) iter.Seq[rt.Node] { return ix.Children(n342, 38) })), "DETAIL", rt.Eq))
		}), func(n343 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n343, 61), func(p344 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p344, 24)), "K", rt.Eq) })
		}))
		g.h46ok = true
	}
	return rt.SliceSeq(g.h46v)
}

func (g *globals) h47() iter.Seq[rt.Node] {
	if !g.h47ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h47v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p345 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p345, 24)), "K", rt.Eq) }))
		g.h47ok = true
	}
	return rt.SliceSeq(g.h47v)
}

func (g *globals) h48() iter.Seq[rt.Node] {
	if !g.h48ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h48v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n346 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n346, 61), func(p347 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p347, 24)), "K", rt.Eq) })
		}))
		g.h48ok = true
	}
	return rt.SliceSeq(g.h48v)
}

func (g *globals) h49() iter.Seq[rt.Node] {
	if !g.h49ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h49v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p348 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p348), func(n349 rt.Node) iter.Seq[rt.Node] { return ix.Children(n349, 37) }), func(n350 rt.Node) iter.Seq[rt.Node] { return ix.Children(n350, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p348), func(n351 rt.Node) iter.Seq[rt.Node] { return ix.Children(n351, 37) }), func(n352 rt.Node) iter.Seq[rt.Node] { return ix.Children(n352, 38) })), "DETAIL", rt.Eq))
		}), func(n353 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n353, 61), func(p354 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p354, 24)), "K", rt.Eq) })
		}))
		g.h49ok = true
	}
	return rt.SliceSeq(g.h49v)
}

func (g *globals) h50() iter.Seq[rt.Node] {
	if !g.h50ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h50v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p355 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p355, 24)), "K", rt.Eq) }))
		g.h50ok = true
	}
	return rt.SliceSeq(g.h50v)
}

func (g *globals) h51() iter.Seq[rt.Node] {
	if !g.h51ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h51v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n356 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n356, 61), func(p357 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p357, 24)), "G", rt.Eq) })
		}))
		g.h51ok = true
	}
	return rt.SliceSeq(g.h51v)
}

func (g *globals) h52() iter.Seq[rt.Node] {
	if !g.h52ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h52v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p358 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p358), func(n359 rt.Node) iter.Seq[rt.Node] { return ix.Children(n359, 37) }), func(n360 rt.Node) iter.Seq[rt.Node] { return ix.Children(n360, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p358), func(n361 rt.Node) iter.Seq[rt.Node] { return ix.Children(n361, 37) }), func(n362 rt.Node) iter.Seq[rt.Node] { return ix.Children(n362, 38) })), "DETAIL", rt.Eq))
		}), func(n363 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n363, 61), func(p364 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p364, 24)), "G", rt.Eq) })
		}))
		g.h52ok = true
	}
	return rt.SliceSeq(g.h52v)
}

func (g *globals) h53() iter.Seq[rt.Node] {
	if !g.h53ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h53v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p365 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p365, 24)), "G", rt.Eq) }))
		g.h53ok = true
	}
	return rt.SliceSeq(g.h53v)
}

func (g *globals) h54() iter.Seq[rt.Node] {
	if !g.h54ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h54v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n366 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n366, 61), func(p367 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p367, 24)), "G", rt.Eq) })
		}))
		g.h54ok = true
	}
	return rt.SliceSeq(g.h54v)
}

func (g *globals) h55() iter.Seq[rt.Node] {
	if !g.h55ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h55v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p368 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p368), func(n369 rt.Node) iter.Seq[rt.Node] { return ix.Children(n369, 37) }), func(n370 rt.Node) iter.Seq[rt.Node] { return ix.Children(n370, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p368), func(n371 rt.Node) iter.Seq[rt.Node] { return ix.Children(n371, 37) }), func(n372 rt.Node) iter.Seq[rt.Node] { return ix.Children(n372, 38) })), "DETAIL", rt.Eq))
		}), func(n373 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n373, 61), func(p374 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p374, 24)), "G", rt.Eq) })
		}))
		g.h55ok = true
	}
	return rt.SliceSeq(g.h55v)
}

func (g *globals) h56() iter.Seq[rt.Node] {
	if !g.h56ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h56v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p375 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p375, 24)), "G", rt.Eq) }))
		g.h56ok = true
	}
	return rt.SliceSeq(g.h56v)
}

func (g *globals) h57() iter.Seq[rt.Node] {
	if !g.h57ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h57v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n376 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n376, 61), func(p377 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p377, 24)), "O", rt.Eq) })
		}))
		g.h57ok = true
	}
	return rt.SliceSeq(g.h57v)
}

func (g *globals) h58() iter.Seq[rt.Node] {
	if !g.h58ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h58v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p378 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p378), func(n379 rt.Node) iter.Seq[rt.Node] { return ix.Children(n379, 37) }), func(n380 rt.Node) iter.Seq[rt.Node] { return ix.Children(n380, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p378), func(n381 rt.Node) iter.Seq[rt.Node] { return ix.Children(n381, 37) }), func(n382 rt.Node) iter.Seq[rt.Node] { return ix.Children(n382, 38) })), "DETAIL", rt.Eq))
		}), func(n383 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n383, 61), func(p384 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p384, 24)), "O", rt.Eq) })
		}))
		g.h58ok = true
	}
	return rt.SliceSeq(g.h58v)
}

func (g *globals) h59() iter.Seq[rt.Node] {
	if !g.h59ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h59v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p385 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p385, 24)), "O", rt.Eq) }))
		g.h59ok = true
	}
	return rt.SliceSeq(g.h59v)
}

func (g *globals) h60() iter.Seq[rt.Node] {
	if !g.h60ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h60v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n386 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n386, 61), func(p387 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p387, 24)), "O", rt.Eq) })
		}))
		g.h60ok = true
	}
	return rt.SliceSeq(g.h60v)
}

func (g *globals) h61() iter.Seq[rt.Node] {
	if !g.h61ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h61v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p388 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p388), func(n389 rt.Node) iter.Seq[rt.Node] { return ix.Children(n389, 37) }), func(n390 rt.Node) iter.Seq[rt.Node] { return ix.Children(n390, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p388), func(n391 rt.Node) iter.Seq[rt.Node] { return ix.Children(n391, 37) }), func(n392 rt.Node) iter.Seq[rt.Node] { return ix.Children(n392, 38) })), "DETAIL", rt.Eq))
		}), func(n393 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n393, 61), func(p394 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p394, 24)), "O", rt.Eq) })
		}))
		g.h61ok = true
	}
	return rt.SliceSeq(g.h61v)
}

func (g *globals) h62() iter.Seq[rt.Node] {
	if !g.h62ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h62v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p395 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p395, 24)), "O", rt.Eq) }))
		g.h62ok = true
	}
	return rt.SliceSeq(g.h62v)
}

func (g *globals) h63() iter.Seq[rt.Node] {
	if !g.h63ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h63v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n396 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n396, 61), func(p397 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p397, 24)), "L", rt.Eq) })
		}))
		g.h63ok = true
	}
	return rt.SliceSeq(g.h63v)
}

func (g *globals) h64() iter.Seq[rt.Node] {
	if !g.h64ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h64v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p398 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p398), func(n399 rt.Node) iter.Seq[rt.Node] { return ix.Children(n399, 37) }), func(n400 rt.Node) iter.Seq[rt.Node] { return ix.Children(n400, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p398), func(n401 rt.Node) iter.Seq[rt.Node] { return ix.Children(n401, 37) }), func(n402 rt.Node) iter.Seq[rt.Node] { return ix.Children(n402, 38) })), "DETAIL", rt.Eq))
		}), func(n403 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n403, 61), func(p404 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p404, 24)), "L", rt.Eq) })
		}))
		g.h64ok = true
	}
	return rt.SliceSeq(g.h64v)
}

func (g *globals) h65() iter.Seq[rt.Node] {
	if !g.h65ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h65v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p405 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p405, 24)), "L", rt.Eq) }))
		g.h65ok = true
	}
	return rt.SliceSeq(g.h65v)
}

func (g *globals) h66() iter.Seq[rt.Node] {
	if !g.h66ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h66v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n406 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n406, 61), func(p407 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p407, 24)), "L", rt.Eq) })
		}))
		g.h66ok = true
	}
	return rt.SliceSeq(g.h66v)
}

func (g *globals) h67() iter.Seq[rt.Node] {
	if !g.h67ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h67v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p408 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p408), func(n409 rt.Node) iter.Seq[rt.Node] { return ix.Children(n409, 37) }), func(n410 rt.Node) iter.Seq[rt.Node] { return ix.Children(n410, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p408), func(n411 rt.Node) iter.Seq[rt.Node] { return ix.Children(n411, 37) }), func(n412 rt.Node) iter.Seq[rt.Node] { return ix.Children(n412, 38) })), "DETAIL", rt.Eq))
		}), func(n413 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n413, 61), func(p414 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p414, 24)), "L", rt.Eq) })
		}))
		g.h67ok = true
	}
	return rt.SliceSeq(g.h67v)
}

func (g *globals) h68() iter.Seq[rt.Node] {
	if !g.h68ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h68v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p415 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p415, 24)), "L", rt.Eq) }))
		g.h68ok = true
	}
	return rt.SliceSeq(g.h68v)
}

func (g *globals) h69() iter.Seq[rt.Node] {
	if !g.h69ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h69v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n416 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n416, 61), func(p417 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p417, 24)), "M", rt.Eq) })
		}))
		g.h69ok = true
	}
	return rt.SliceSeq(g.h69v)
}

func (g *globals) h70() iter.Seq[rt.Node] {
	if !g.h70ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h70v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p418 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p418), func(n419 rt.Node) iter.Seq[rt.Node] { return ix.Children(n419, 37) }), func(n420 rt.Node) iter.Seq[rt.Node] { return ix.Children(n420, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p418), func(n421 rt.Node) iter.Seq[rt.Node] { return ix.Children(n421, 37) }), func(n422 rt.Node) iter.Seq[rt.Node] { return ix.Children(n422, 38) })), "DETAIL", rt.Eq))
		}), func(n423 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n423, 61), func(p424 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p424, 24)), "M", rt.Eq) })
		}))
		g.h70ok = true
	}
	return rt.SliceSeq(g.h70v)
}

func (g *globals) h71() iter.Seq[rt.Node] {
	if !g.h71ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h71v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p425 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p425, 24)), "M", rt.Eq) }))
		g.h71ok = true
	}
	return rt.SliceSeq(g.h71v)
}

func (g *globals) h72() iter.Seq[rt.Node] {
	if !g.h72ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h72v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n426 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n426, 61), func(p427 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p427, 24)), "M", rt.Eq) })
		}))
		g.h72ok = true
	}
	return rt.SliceSeq(g.h72v)
}

func (g *globals) h73() iter.Seq[rt.Node] {
	if !g.h73ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h73v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 39), func(p428 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(p428), func(n429 rt.Node) iter.Seq[rt.Node] { return ix.Children(n429, 37) }), func(n430 rt.Node) iter.Seq[rt.Node] { return ix.Children(n430, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p428), func(n431 rt.Node) iter.Seq[rt.Node] { return ix.Children(n431, 37) }), func(n432 rt.Node) iter.Seq[rt.Node] { return ix.Children(n432, 38) })), "DETAIL", rt.Eq))
		}), func(n433 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n433, 61), func(p434 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p434, 24)), "M", rt.Eq) })
		}))
		g.h73ok = true
	}
	return rt.SliceSeq(g.h73v)
}

func (g *globals) h74() iter.Seq[rt.Node] {
	if !g.h74ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h74v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p435 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p435, 24)), "M", rt.Eq) }))
		g.h74ok = true
	}
	return rt.SliceSeq(g.h74v)
}

func (g *globals) h75() iter.Seq[rt.Node] {
	if !g.h75ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h75v = rt.Collect(ix.Descendants(rt.Node(0), 17))
		g.h75ok = true
	}
	return rt.SliceSeq(g.h75v)
}

func (g *globals) h76() iter.Seq[rt.Node] {
	if !g.h76ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h76v = rt.Collect(ix.Descendants(rt.Node(0), 24))
		g.h76ok = true
	}
	return rt.SliceSeq(g.h76v)
}

func (g *globals) h77() iter.Seq[rt.Node] {
	if !g.h77ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h77v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 13), func(n441 rt.Node) iter.Seq[rt.Node] { return ix.Children(n441, 21) }), func(n442 rt.Node) iter.Seq[rt.Node] { return ix.Children(n442, 61) }))
		g.h77ok = true
	}
	return rt.SliceSeq(g.h77v)
}

func (g *globals) h78() iter.Seq[rt.Node] {
	if !g.h78ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h78v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n512 rt.Node) iter.Seq[rt.Node] { return ix.Children(n512, 13) }), func(n513 rt.Node) iter.Seq[rt.Node] { return ix.Children(n513, 21) }), func(n514 rt.Node) iter.Seq[rt.Node] { return ix.Children(n514, 35) }))
		g.h78ok = true
	}
	return rt.SliceSeq(g.h78v)
}

func (g *globals) h79() iter.Seq[rt.Node] {
	if !g.h79ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h79v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n516 rt.Node) iter.Seq[rt.Node] { return ix.Children(n516, 13) }), func(n517 rt.Node) iter.Seq[rt.Node] { return ix.Children(n517, 21) }), func(n518 rt.Node) iter.Seq[rt.Node] { return ix.Children(n518, 61) }), func(n519 rt.Node) iter.Seq[rt.Node] { return ix.Children(n519, 81) }))
		g.h79ok = true
	}
	return rt.SliceSeq(g.h79v)
}

func (g *globals) h80() iter.Seq[rt.Node] {
	if !g.h80ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h80v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 53), func(n757 rt.Node) iter.Seq[rt.Node] { return ix.Children(n757, 79) }), func(n758 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n758, 6), func(p759 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p759, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h80ok = true
	}
	return rt.SliceSeq(g.h80v)
}

func (g *globals) h81() iter.Seq[rt.Node] {
	if !g.h81ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h81v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 80), func(n760 rt.Node) iter.Seq[rt.Node] { return ix.Children(n760, 79) }), func(n761 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n761, 6), func(p762 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p762, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h81ok = true
	}
	return rt.SliceSeq(g.h81v)
}

func (g *globals) h82() iter.Seq[rt.Node] {
	if !g.h82ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h82v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 55), func(n763 rt.Node) iter.Seq[rt.Node] { return ix.Children(n763, 79) }), func(n764 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n764, 6), func(p765 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p765, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h82ok = true
	}
	return rt.SliceSeq(g.h82v)
}

func (g *globals) h83() iter.Seq[rt.Node] {
	if !g.h83ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h83v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 55), func(n766 rt.Node) iter.Seq[rt.Node] { return ix.Children(n766, 77) }), func(n767 rt.Node) iter.Seq[rt.Node] { return ix.Children(n767, 6) }))
		g.h83ok = true
	}
	return rt.SliceSeq(g.h83v)
}

func (g *globals) h84() iter.Seq[rt.Node] {
	if !g.h84ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h84v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 53), func(n770 rt.Node) iter.Seq[rt.Node] { return ix.Children(n770, 79) }), func(n771 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n771, 6), func(p772 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p772, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h84ok = true
	}
	return rt.SliceSeq(g.h84v)
}

func (g *globals) h85() iter.Seq[rt.Node] {
	if !g.h85ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h85v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 80), func(n773 rt.Node) iter.Seq[rt.Node] { return ix.Children(n773, 79) }), func(n774 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n774, 6), func(p775 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p775, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h85ok = true
	}
	return rt.SliceSeq(g.h85v)
}

func (g *globals) h86() iter.Seq[rt.Node] {
	if !g.h86ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h86v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 55), func(n776 rt.Node) iter.Seq[rt.Node] { return ix.Children(n776, 79) }), func(n777 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n777, 6), func(p778 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p778, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h86ok = true
	}
	return rt.SliceSeq(g.h86v)
}

func (g *globals) h87() iter.Seq[rt.Node] {
	if !g.h87ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h87v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 55), func(n779 rt.Node) iter.Seq[rt.Node] { return ix.Children(n779, 77) }), func(n780 rt.Node) iter.Seq[rt.Node] { return ix.Children(n780, 6) }))
		g.h87ok = true
	}
	return rt.SliceSeq(g.h87v)
}

func (g *globals) h88() iter.Seq[rt.Node] {
	if !g.h88ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h88v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 53), func(n784 rt.Node) iter.Seq[rt.Node] { return ix.Children(n784, 79) }), func(n785 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n785, 6), func(p786 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p786, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h88ok = true
	}
	return rt.SliceSeq(g.h88v)
}

func (g *globals) h89() iter.Seq[rt.Node] {
	if !g.h89ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h89v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 80), func(n787 rt.Node) iter.Seq[rt.Node] { return ix.Children(n787, 79) }), func(n788 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n788, 6), func(p789 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p789, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h89ok = true
	}
	return rt.SliceSeq(g.h89v)
}

func (g *globals) h90() iter.Seq[rt.Node] {
	if !g.h90ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h90v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 55), func(n790 rt.Node) iter.Seq[rt.Node] { return ix.Children(n790, 79) }), func(n791 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n791, 6), func(p792 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p792, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h90ok = true
	}
	return rt.SliceSeq(g.h90v)
}

func (g *globals) h91() iter.Seq[rt.Node] {
	if !g.h91ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h91v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 55), func(n793 rt.Node) iter.Seq[rt.Node] { return ix.Children(n793, 77) }), func(n794 rt.Node) iter.Seq[rt.Node] { return ix.Children(n794, 6) }))
		g.h91ok = true
	}
	return rt.SliceSeq(g.h91v)
}

func (g *globals) h92() iter.Seq[rt.Node] {
	if !g.h92ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h92v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1027 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1027, 13) }), func(n1028 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1028, 52) }), func(n1029 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1029, 53) }), func(n1030 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1030, 79) }), func(n1031 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1031, 6), func(p1032 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1032, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h92ok = true
	}
	return rt.SliceSeq(g.h92v)
}

func (g *globals) h93() iter.Seq[rt.Node] {
	if !g.h93ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h93v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1033 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1033, 13) }), func(n1034 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1034, 52) }), func(n1035 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1035, 80) }), func(n1036 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1036, 79) }), func(n1037 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1037, 6), func(p1038 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1038, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h93ok = true
	}
	return rt.SliceSeq(g.h93v)
}

func (g *globals) h94() iter.Seq[rt.Node] {
	if !g.h94ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h94v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1041 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1041, 13) }), func(n1042 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1042, 52) }), func(n1043 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1043, 53) }), func(n1044 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1044, 79) }), func(n1045 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1045, 6), func(p1046 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1046, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h94ok = true
	}
	return rt.SliceSeq(g.h94v)
}

func (g *globals) h95() iter.Seq[rt.Node] {
	if !g.h95ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h95v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1047 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1047, 13) }), func(n1048 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1048, 52) }), func(n1049 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1049, 80) }), func(n1050 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1050, 79) }), func(n1051 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1051, 6), func(p1052 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1052, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h95ok = true
	}
	return rt.SliceSeq(g.h95v)
}

func (g *globals) h96() iter.Seq[rt.Node] {
	if !g.h96ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h96v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1055 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1055, 13) }), func(n1056 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1056, 52) }), func(n1057 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1057, 53) }), func(n1058 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1058, 79) }), func(n1059 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1059, 6), func(p1060 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1060, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h96ok = true
	}
	return rt.SliceSeq(g.h96v)
}

func (g *globals) h97() iter.Seq[rt.Node] {
	if !g.h97ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h97v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1061 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1061, 13) }), func(n1062 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1062, 52) }), func(n1063 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1063, 80) }), func(n1064 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1064, 79) }), func(n1065 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1065, 6), func(p1066 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1066, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h97ok = true
	}
	return rt.SliceSeq(g.h97v)
}

func (g *globals) h98() iter.Seq[rt.Node] {
	if !g.h98ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h98v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1299 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1299, 13) }), func(n1300 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1300, 52) }), func(n1301 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1301, 53) }), func(n1302 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1302, 79) }), func(n1303 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1303, 6), func(p1304 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1304, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h98ok = true
	}
	return rt.SliceSeq(g.h98v)
}

func (g *globals) h99() iter.Seq[rt.Node] {
	if !g.h99ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h99v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1305 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1305, 13) }), func(n1306 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1306, 52) }), func(n1307 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1307, 80) }), func(n1308 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1308, 79) }), func(n1309 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1309, 6), func(p1310 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1310, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h99ok = true
	}
	return rt.SliceSeq(g.h99v)
}

func (g *globals) h100() iter.Seq[rt.Node] {
	if !g.h100ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h100v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1313 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1313, 13) }), func(n1314 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1314, 52) }), func(n1315 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1315, 53) }), func(n1316 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1316, 79) }), func(n1317 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1317, 6), func(p1318 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1318, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h100ok = true
	}
	return rt.SliceSeq(g.h100v)
}

func (g *globals) h101() iter.Seq[rt.Node] {
	if !g.h101ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h101v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1319 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1319, 13) }), func(n1320 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1320, 52) }), func(n1321 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1321, 80) }), func(n1322 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1322, 79) }), func(n1323 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1323, 6), func(p1324 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1324, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h101ok = true
	}
	return rt.SliceSeq(g.h101v)
}

func (g *globals) h102() iter.Seq[rt.Node] {
	if !g.h102ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h102v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1327 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1327, 13) }), func(n1328 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1328, 52) }), func(n1329 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1329, 53) }), func(n1330 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1330, 79) }), func(n1331 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1331, 6), func(p1332 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1332, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h102ok = true
	}
	return rt.SliceSeq(g.h102v)
}

func (g *globals) h103() iter.Seq[rt.Node] {
	if !g.h103ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h103v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1333 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1333, 13) }), func(n1334 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1334, 52) }), func(n1335 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1335, 80) }), func(n1336 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1336, 79) }), func(n1337 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1337, 6), func(p1338 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1338, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h103ok = true
	}
	return rt.SliceSeq(g.h103v)
}

func (g *globals) h104() iter.Seq[rt.Node] {
	if !g.h104ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h104v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1575 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1575, 13) }), func(n1576 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1576, 52) }), func(n1577 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1577, 53) }), func(n1578 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1578, 79) }), func(n1579 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1579, 6), func(p1580 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1580, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h104ok = true
	}
	return rt.SliceSeq(g.h104v)
}

func (g *globals) h105() iter.Seq[rt.Node] {
	if !g.h105ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h105v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1581 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1581, 13) }), func(n1582 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1582, 52) }), func(n1583 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1583, 80) }), func(n1584 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1584, 79) }), func(n1585 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1585, 6), func(p1586 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1586, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h105ok = true
	}
	return rt.SliceSeq(g.h105v)
}

func (g *globals) h106() iter.Seq[rt.Node] {
	if !g.h106ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h106v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1589 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1589, 13) }), func(n1590 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1590, 52) }), func(n1591 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1591, 53) }), func(n1592 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1592, 79) }), func(n1593 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1593, 6), func(p1594 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1594, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h106ok = true
	}
	return rt.SliceSeq(g.h106v)
}

func (g *globals) h107() iter.Seq[rt.Node] {
	if !g.h107ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h107v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1595 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1595, 13) }), func(n1596 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1596, 52) }), func(n1597 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1597, 80) }), func(n1598 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1598, 79) }), func(n1599 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1599, 6), func(p1600 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1600, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h107ok = true
	}
	return rt.SliceSeq(g.h107v)
}

func (g *globals) h108() iter.Seq[rt.Node] {
	if !g.h108ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h108v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1604 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1604, 13) }), func(n1605 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1605, 52) }), func(n1606 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1606, 53) }), func(n1607 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1607, 79) }), func(n1608 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1608, 6), func(p1609 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1609, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h108ok = true
	}
	return rt.SliceSeq(g.h108v)
}

func (g *globals) h109() iter.Seq[rt.Node] {
	if !g.h109ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h109v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1610 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1610, 13) }), func(n1611 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1611, 52) }), func(n1612 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1612, 80) }), func(n1613 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1613, 79) }), func(n1614 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1614, 6), func(p1615 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1615, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h109ok = true
	}
	return rt.SliceSeq(g.h109v)
}

func (g *globals) h110() iter.Seq[rt.Node] {
	if !g.h110ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h110v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 53), func(n1852 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1852, 79) }), func(n1853 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1853, 6), func(p1854 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1854, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h110ok = true
	}
	return rt.SliceSeq(g.h110v)
}

func (g *globals) h111() iter.Seq[rt.Node] {
	if !g.h111ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h111v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 80), func(n1855 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1855, 79) }), func(n1856 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1856, 6), func(p1857 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1857, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h111ok = true
	}
	return rt.SliceSeq(g.h111v)
}

func (g *globals) h112() iter.Seq[rt.Node] {
	if !g.h112ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h112v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 53), func(n1860 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1860, 79) }), func(n1861 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1861, 6), func(p1862 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1862, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h112ok = true
	}
	return rt.SliceSeq(g.h112v)
}

func (g *globals) h113() iter.Seq[rt.Node] {
	if !g.h113ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h113v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 80), func(n1863 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1863, 79) }), func(n1864 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1864, 6), func(p1865 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1865, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h113ok = true
	}
	return rt.SliceSeq(g.h113v)
}

func (g *globals) h114() iter.Seq[rt.Node] {
	if !g.h114ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h114v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 53), func(n1869 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1869, 79) }), func(n1870 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1870, 6), func(p1871 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1871, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h114ok = true
	}
	return rt.SliceSeq(g.h114v)
}

func (g *globals) h115() iter.Seq[rt.Node] {
	if !g.h115ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h115v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 80), func(n1872 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1872, 79) }), func(n1873 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1873, 6), func(p1874 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1874, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h115ok = true
	}
	return rt.SliceSeq(g.h115v)
}

func (g *globals) h116() iter.Seq[rt.Node] {
	if !g.h116ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h116v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2109 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2109, 13) }), func(n2110 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2110, 12) }), func(n2111 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2111, 86) }), func(n2112 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2112, 87) }), func(n2113 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2113, 51) }))
		g.h116ok = true
	}
	return rt.SliceSeq(g.h116v)
}

func (g *globals) h117() iter.Seq[rt.Node] {
	if !g.h117ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h117v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2120 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2120, 13) }), func(n2121 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2121, 12) }), func(n2122 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2122, 15) }), func(n2123 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2123, 16) }), func(n2124 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2124, 17) }))
		g.h117ok = true
	}
	return rt.SliceSeq(g.h117v)
}

func (g *globals) h118() iter.Seq[rt.Node] {
	if !g.h118ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h118v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 53), func(n2127 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2127, 79) }), func(n2128 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2128, 6), func(p2129 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2129, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h118ok = true
	}
	return rt.SliceSeq(g.h118v)
}

func (g *globals) h119() iter.Seq[rt.Node] {
	if !g.h119ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h119v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 80), func(n2130 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2130, 79) }), func(n2131 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2131, 6), func(p2132 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2132, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h119ok = true
	}
	return rt.SliceSeq(g.h119v)
}

func (g *globals) h120() iter.Seq[rt.Node] {
	if !g.h120ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h120v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 55), func(n2133 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2133, 79) }), func(n2134 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2134, 6), func(p2135 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2135, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h120ok = true
	}
	return rt.SliceSeq(g.h120v)
}

func (g *globals) h121() iter.Seq[rt.Node] {
	if !g.h121ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h121v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 53), func(n2138 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2138, 79) }), func(n2139 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2139, 6), func(p2140 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2140, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h121ok = true
	}
	return rt.SliceSeq(g.h121v)
}

func (g *globals) h122() iter.Seq[rt.Node] {
	if !g.h122ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h122v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 80), func(n2141 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2141, 79) }), func(n2142 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2142, 6), func(p2143 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2143, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h122ok = true
	}
	return rt.SliceSeq(g.h122v)
}

func (g *globals) h123() iter.Seq[rt.Node] {
	if !g.h123ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h123v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 55), func(n2144 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2144, 79) }), func(n2145 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2145, 6), func(p2146 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2146, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h123ok = true
	}
	return rt.SliceSeq(g.h123v)
}

func (g *globals) h124() iter.Seq[rt.Node] {
	if !g.h124ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h124v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 53), func(n2150 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2150, 79) }), func(n2151 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2151, 6), func(p2152 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2152, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h124ok = true
	}
	return rt.SliceSeq(g.h124v)
}

func (g *globals) h125() iter.Seq[rt.Node] {
	if !g.h125ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h125v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 80), func(n2153 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2153, 79) }), func(n2154 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2154, 6), func(p2155 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2155, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h125ok = true
	}
	return rt.SliceSeq(g.h125v)
}

func (g *globals) h126() iter.Seq[rt.Node] {
	if !g.h126ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h126v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 55), func(n2156 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2156, 79) }), func(n2157 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2157, 6), func(p2158 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2158, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h126ok = true
	}
	return rt.SliceSeq(g.h126v)
}

func (g *globals) h127() iter.Seq[rt.Dec] {
	if !g.h127ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h127v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2181 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2181, 13) }), func(n2182 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2182, 36), func(p2183 rt.Node) bool {
				return (!rt.Exists(rt.FlatMap(ix.Children(p2183, 37), func(n2184 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2184, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2183, 37), func(n2185 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2185, 38) })), "DETAIL", rt.Eq))
			})
		}), func(n2186 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2186, 39), func(p2187 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2187, 61), func(n2188 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2188, 24) })), "O", rt.Eq)
			})
		}), func(n2189 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2189, 40) }), func(m2190 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2190, 29)) }))
		g.h127ok = true
	}
	return rt.SliceSeq(g.h127v)
}

func (g *globals) h128() iter.Seq[rt.Dec] {
	if !g.h128ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h128v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2207 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2207, 13) }), func(n2208 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2208, 21) }), func(n2209 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2209, 20), func(p2210 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2210, 18), func(n2211 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2211, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2210, 23), func(n2212 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2212, 24) })), "O", rt.Eq))
			})
		}), func(m2213 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2213, 22)) }))
		g.h128ok = true
	}
	return rt.SliceSeq(g.h128v)
}

func (g *globals) h129() iter.Seq[rt.Dec] {
	if !g.h129ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h129v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2230 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2230, 13) }), func(n2231 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2231, 21) }), func(n2232 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2232, 20), func(p2233 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2233, 18), func(n2234 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2234, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2233, 23), func(n2235 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2235, 24) })), "O", rt.Eq))
			})
		}), func(m2236 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2236, 22)) }))
		g.h129ok = true
	}
	return rt.SliceSeq(g.h129v)
}

func (g *globals) h130() iter.Seq[rt.Node] {
	if !g.h130ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h130v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2257 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2257, 13) }), func(n2258 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2258, 36), func(p2259 rt.Node) bool {
				return ((!rt.Exists(rt.FlatMap(ix.Children(p2259, 37), func(n2260 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2260, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2259, 37), func(n2261 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2261, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p2259, 39), func(n2262 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2262, 61) }), func(n2263 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2263, 24) })), "O", rt.Eq))
			})
		}))
		g.h130ok = true
	}
	return rt.SliceSeq(g.h130v)
}

func (g *globals) h131() iter.Seq[rt.Node] {
	if !g.h131ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h131v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2277 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2277, 13) }), func(n2278 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2278, 21) }), func(n2279 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2279, 20), func(p2280 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2280, 23), func(n2281 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2281, 24) })), "O", rt.Eq)
			})
		}))
		g.h131ok = true
	}
	return rt.SliceSeq(g.h131v)
}

func (g *globals) h132() iter.Seq[rt.Dec] {
	if !g.h132ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h132v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2296 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2296, 13) }), func(n2297 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2297, 21) }), func(n2298 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2298, 43), func(p2299 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2299, 85), func(n2300 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2300, 24) })), "O", rt.Eq)
			})
		}), func(m2301 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2301, 44)) }))
		g.h132ok = true
	}
	return rt.SliceSeq(g.h132v)
}

func (g *globals) h133() iter.Seq[rt.Node] {
	if !g.h133ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h133v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2315 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2315, 13) }), func(n2316 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2316, 21) }), func(n2317 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2317, 43), func(p2318 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2318, 85), func(n2319 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2319, 24) })), "O", rt.Eq)
			})
		}))
		g.h133ok = true
	}
	return rt.SliceSeq(g.h133v)
}

func (g *globals) h134() iter.Seq[rt.Node] {
	if !g.h134ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h134v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2557 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2557, 13) }), func(n2558 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2558, 52) }), func(n2559 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2559, 53) }), func(n2560 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2560, 79) }), func(n2561 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2561, 6), func(p2562 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p2562, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h134ok = true
	}
	return rt.SliceSeq(g.h134v)
}

func (g *globals) h135() iter.Seq[rt.Node] {
	if !g.h135ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h135v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2563 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2563, 13) }), func(n2564 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2564, 52) }), func(n2565 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2565, 80) }), func(n2566 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2566, 79) }), func(n2567 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2567, 6), func(p2568 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2568, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h135ok = true
	}
	return rt.SliceSeq(g.h135v)
}

func (g *globals) h136() iter.Seq[rt.Node] {
	if !g.h136ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h136v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2571 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2571, 13) }), func(n2572 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2572, 52) }), func(n2573 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2573, 53) }), func(n2574 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2574, 79) }), func(n2575 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2575, 6), func(p2576 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p2576, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h136ok = true
	}
	return rt.SliceSeq(g.h136v)
}

func (g *globals) h137() iter.Seq[rt.Node] {
	if !g.h137ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h137v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2577 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2577, 13) }), func(n2578 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2578, 52) }), func(n2579 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2579, 80) }), func(n2580 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2580, 79) }), func(n2581 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2581, 6), func(p2582 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2582, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h137ok = true
	}
	return rt.SliceSeq(g.h137v)
}

func (g *globals) h138() iter.Seq[rt.Node] {
	if !g.h138ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h138v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2585 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2585, 13) }), func(n2586 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2586, 52) }), func(n2587 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2587, 53) }), func(n2588 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2588, 79) }), func(n2589 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2589, 6), func(p2590 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p2590, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h138ok = true
	}
	return rt.SliceSeq(g.h138v)
}

func (g *globals) h139() iter.Seq[rt.Node] {
	if !g.h139ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h139v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2591 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2591, 13) }), func(n2592 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2592, 52) }), func(n2593 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2593, 80) }), func(n2594 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2594, 79) }), func(n2595 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2595, 6), func(p2596 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2596, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h139ok = true
	}
	return rt.SliceSeq(g.h139v)
}

func (g *globals) h140() iter.Seq[rt.Node] {
	if !g.h140ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h140v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2829 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2829, 13) }), func(n2830 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2830, 52) }), func(n2831 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2831, 53) }), func(n2832 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2832, 79) }), func(n2833 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2833, 6), func(p2834 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p2834, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h140ok = true
	}
	return rt.SliceSeq(g.h140v)
}

func (g *globals) h141() iter.Seq[rt.Node] {
	if !g.h141ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h141v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2835 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2835, 13) }), func(n2836 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2836, 52) }), func(n2837 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2837, 80) }), func(n2838 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2838, 79) }), func(n2839 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2839, 6), func(p2840 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2840, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h141ok = true
	}
	return rt.SliceSeq(g.h141v)
}

func (g *globals) h142() iter.Seq[rt.Node] {
	if !g.h142ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h142v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2843 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2843, 13) }), func(n2844 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2844, 52) }), func(n2845 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2845, 53) }), func(n2846 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2846, 79) }), func(n2847 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2847, 6), func(p2848 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p2848, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h142ok = true
	}
	return rt.SliceSeq(g.h142v)
}

func (g *globals) h143() iter.Seq[rt.Node] {
	if !g.h143ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h143v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2849 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2849, 13) }), func(n2850 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2850, 52) }), func(n2851 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2851, 80) }), func(n2852 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2852, 79) }), func(n2853 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2853, 6), func(p2854 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2854, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h143ok = true
	}
	return rt.SliceSeq(g.h143v)
}

func (g *globals) h144() iter.Seq[rt.Node] {
	if !g.h144ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h144v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2858 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2858, 13) }), func(n2859 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2859, 52) }), func(n2860 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2860, 53) }), func(n2861 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2861, 79) }), func(n2862 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2862, 6), func(p2863 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p2863, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h144ok = true
	}
	return rt.SliceSeq(g.h144v)
}

func (g *globals) h145() iter.Seq[rt.Node] {
	if !g.h145ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h145v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2864 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2864, 13) }), func(n2865 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2865, 52) }), func(n2866 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2866, 80) }), func(n2867 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2867, 79) }), func(n2868 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n2868, 6), func(p2869 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p2869, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h145ok = true
	}
	return rt.SliceSeq(g.h145v)
}

func (g *globals) h146() iter.Seq[rt.Node] {
	if !g.h146ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h146v = rt.Collect(ix.Descendants(rt.Node(0), 88))
		g.h146ok = true
	}
	return rt.SliceSeq(g.h146v)
}

func (g *globals) h147() iter.Seq[rt.Node] {
	if !g.h147ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h147v = rt.Collect(ix.Descendants(rt.Node(0), 89))
		g.h147ok = true
	}
	return rt.SliceSeq(g.h147v)
}

func (g *globals) h148() iter.Seq[rt.Node] {
	if !g.h148ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h148v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 61), func(n3294 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3294, 89) }))
		g.h148ok = true
	}
	return rt.SliceSeq(g.h148v)
}

func (g *globals) h149() iter.Seq[rt.Node] {
	if !g.h149ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h149v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 61), func(n3295 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3295, 89) }))
		g.h149ok = true
	}
	return rt.SliceSeq(g.h149v)
}

func (g *globals) h150() iter.Seq[rt.Node] {
	if !g.h150ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h150v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 8), func(n3301 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n3301, 9), func(p3302 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p3302)), rt.NormalizeSpace(d.FirstString(rt.Nth(rt.FlatMap(ix.Descendants(rt.Node(0), 8), func(n3303 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3303, 9) }), 0))), rt.Ne)
			})
		}))
		g.h150ok = true
	}
	return rt.SliceSeq(g.h150v)
}

func (g *globals) h151() iter.Seq[rt.Node] {
	if !g.h151ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h151v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 8), func(n3304 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n3304, 325), func(p3305 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p3305)), rt.NormalizeSpace(d.FirstString(rt.Nth(rt.FlatMap(ix.Descendants(rt.Node(0), 8), func(n3306 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3306, 325) }), 0))), rt.Ne)
			})
		}))
		g.h151ok = true
	}
	return rt.SliceSeq(g.h151v)
}

func (g *globals) h152() iter.Seq[rt.Node] {
	if !g.h152ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h152v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n3307 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3307, 215) }))
		g.h152ok = true
	}
	return rt.SliceSeq(g.h152v)
}

func (g *globals) h153() iter.Seq[string] {
	if !g.h153ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h153v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n3346 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3346, 13) }), func(n3347 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3347, 36) }), func(n3348 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3348, 65) }), func(n3349 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3349, 66) }), func(n3350 rt.Node) iter.Seq[string] { return d.AttrSeq(n3350, "", "unitCode") }))
		g.h153ok = true
	}
	return rt.SliceSeq(g.h153v)
}

// contexte : //ram:DesignatedProductClassification
func m1(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r1(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-65] normalize-space(ram:ClassCode/@listID) != '' or not (ram:ClassCode)
	if !(rt.CmpStr(rt.NormalizeSpace(rt.FirstStr(rt.FlatMap(ix.Children(c0, 2), func(n1 rt.Node) iter.Seq[string] { return d.AttrSeq(n1, "", "listID") }))), "", rt.Ne) || !rt.Exists(ix.Children(c0, 2))) {
		*out = append(*out, rt.ValidationError{ID: "BR-65", Flag: "fatal", Message: "[BR-65]-The Item classification identifier (BT-158) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
}

// contexte : //ram:AdditionalReferencedDocument
func m2(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 3)
}

func r2(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-52] normalize-space(ram:IssuerAssignedID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 4))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-52", Flag: "fatal", Message: "[BR-52]-Each Additional supporting document (BG-24) shall contain a Supporting document reference (BT-122).", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableTradeSettlementFinancialCard
func m3(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 5)
}

func r3(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-51] string-length(normalize-space(ram:ID)) <= 10
	if !(rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 6)))), rt.DecInt(10), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-51", Flag: "fatal", Message: "[BR-51]-In accordance with card payments security standards an invoice should never include a full card primary account number (BT-97). At the moment PCI Security Standards Council has defined that the first 6 digits and last 4 digits are the maximum number of digits to be shown.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementPaymentMeans[ram:TypeCode='30' or ram:TypeCode='58']/ram:PayeePartyCreditorFinancialAccount
func m4(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 7) && func() bool {
		p2, ok := d.Parent(node)
		return ok && ((ix.Code(p2) == 8) && (rt.AnyStr(d.Strings(ix.Children(p2, 9)), "30", rt.Eq) || rt.AnyStr(d.Strings(ix.Children(p2, 9)), "58", rt.Eq)))
	}())
}

func r4(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-50] normalize-space(ram:IBANID) != '' or normalize-space(ram:ProprietaryID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 10))), "", rt.Ne) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 11))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-50", Flag: "fatal", Message: "[BR-50]-A Payment account identifier (BT-84) shall be present if Credit transfer (BG-16) information is provided in the Invoice.", Location: d.Location(c0)})
	}
	// [BR-61] (ram:IBANID) or (ram:ProprietaryID)
	if !(rt.Exists(ix.Children(c0, 10)) || rt.Exists(ix.Children(c0, 11))) {
		*out = append(*out, rt.ValidationError{ID: "BR-61", Flag: "fatal", Message: "[BR-61]-If the Payment means type code (BT-81) means SEPA credit transfer, Local credit transfer or Non-SEPA international credit transfer, the Payment account identifier (BT-84) shall be present.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery
func m5(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool {
		p3, ok := d.Parent(node)
		return ok && ((ix.Code(p3) == 13) && func() bool {
			p4, ok := d.Parent(p3)
			return ok && ((ix.Code(p4) == 14) && func() bool { p5, ok := d.Parent(p4); return ok && (p5 == 0) }())
		}())
	}())
}

func r5(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-57] (ram:ShipToTradeParty/ram:PostalTradeAddress and normalize-space(ram:ShipToTradeParty/ram:PostalTradeAddress/ram:CountryID) != '') or not (ram:ShipToTradeParty/ram:PostalTradeAddress)
	if !((rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n6 rt.Node) iter.Seq[rt.Node] { return ix.Children(n6, 16) })) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n7 rt.Node) iter.Seq[rt.Node] { return ix.Children(n7, 16) }), func(n8 rt.Node) iter.Seq[rt.Node] { return ix.Children(n8, 17) }))), "", rt.Ne)) || !rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n9 rt.Node) iter.Seq[rt.Node] { return ix.Children(n9, 16) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-57", Flag: "fatal", Message: "[BR-57]-Each Deliver to address (BG-15) shall contain a Deliver to country code (BT-80).", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:ChargeIndicator[udt:Indicator='false']
func m6(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && rt.AnyStr(d.Strings(ix.Children(node, 19)), "false", rt.Eq) && func() bool {
		p10, ok := d.Parent(node)
		return ok && ((ix.Code(p10) == 20) && func() bool { p11, ok := d.Parent(p10); return ok && (ix.Code(p11) == 21) }())
	}())
}

func r6(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-31] (../ram:ActualAmount)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n12 rt.Node) iter.Seq[rt.Node] { return ix.Children(n12, 22) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-31", Flag: "fatal", Message: "[BR-31]-Each Document level allowance (BG-20) shall have a Document level allowance amount (BT-92).", Location: d.Location(c0)})
	}
	// [BR-32] (../ram:CategoryTradeTax[upper-case(ram:TypeCode) = 'VAT']/ram:CategoryCode)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n13 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n13, 23), func(p14 rt.Node) bool {
			return rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(p14, 9))), "VAT", rt.Eq)
		})
	}), func(n15 rt.Node) iter.Seq[rt.Node] { return ix.Children(n15, 24) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-32", Flag: "fatal", Message: "[BR-32]-Each Document level allowance (BG-20) shall have a Document level allowance VAT category code (BT-95).", Location: d.Location(c0)})
	}
	// [BR-33] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n16 rt.Node) iter.Seq[rt.Node] { return ix.Children(n16, 25) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n17 rt.Node) iter.Seq[rt.Node] { return ix.Children(n17, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-33", Flag: "fatal", Message: "[BR-33]-Each Document level allowance (BG-20) shall have a Document level allowance reason (BT-97) or a Document level allowance reason code (BT-98).", Location: d.Location(c0)})
	}
	// [BR-CO-05] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-05", Flag: "fatal", Message: "[BR-CO-05]-Document level allowance reason code (BT-98) and Document level allowance reason (BT-97) shall indicate the same type of allowance.", Location: d.Location(c0)})
	}
	// [BR-CO-21] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n18 rt.Node) iter.Seq[rt.Node] { return ix.Children(n18, 25) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n19 rt.Node) iter.Seq[rt.Node] { return ix.Children(n19, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-21", Flag: "fatal", Message: "[BR-CO-21]-Each Document level allowance (BG-20) shall contain a Document level allowance reason (BT-97) or a Document level allowance reason code (BT-98), or both.", Location: d.Location(c0)})
	}
	// [BR-DEC-01] string-length(substring-after(../ram:ActualAmount[1],'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n20 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n20, 22), 0) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-01", Flag: "fatal", Message: "[BR-DEC-01]-The allowed maximum number of decimals for the Document level allowance amount (BT-92) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-02] string-length(substring-after(../ram:BasisAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n21 rt.Node) iter.Seq[rt.Node] { return ix.Children(n21, 27) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-02", Flag: "fatal", Message: "[BR-DEC-02]-The allowed maximum number of decimals for the Document level allowance base amount (BT-93) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:ChargeIndicator[udt:Indicator='true']
func m7(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && rt.AnyStr(d.Strings(ix.Children(node, 19)), "true", rt.Eq) && func() bool {
		p22, ok := d.Parent(node)
		return ok && ((ix.Code(p22) == 20) && func() bool { p23, ok := d.Parent(p22); return ok && (ix.Code(p23) == 21) }())
	}())
}

func r7(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-36] (../ram:ActualAmount)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n24 rt.Node) iter.Seq[rt.Node] { return ix.Children(n24, 22) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-36", Flag: "fatal", Message: "[BR-36]-Each Document level charge (BG-21) shall have a Document level charge amount (BT-99).", Location: d.Location(c0)})
	}
	// [BR-37] (../ram:CategoryTradeTax[upper-case(ram:TypeCode) = 'VAT']/ram:CategoryCode)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n25 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n25, 23), func(p26 rt.Node) bool {
			return rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(p26, 9))), "VAT", rt.Eq)
		})
	}), func(n27 rt.Node) iter.Seq[rt.Node] { return ix.Children(n27, 24) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-37", Flag: "fatal", Message: "[BR-37]-Each Document level charge (BG-21) shall have a Document level charge VAT category code (BT-102).", Location: d.Location(c0)})
	}
	// [BR-FREXT-BR-38] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n28 rt.Node) iter.Seq[rt.Node] { return ix.Children(n28, 25) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n29 rt.Node) iter.Seq[rt.Node] { return ix.Children(n29, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-BR-38", Flag: "fatal", Message: "[BR-FREXT-BR-38/BR-FREXT-CO-22]-Each Document level charge (BG-21) shall have a Document level charge reason (BT-104) or a Document level charge reason code (BT-105) or a Document level non VAT Tax reason code (BT-177)..", Location: d.Location(c0)})
	}
	// [BR-CO-06] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-06", Flag: "fatal", Message: "[BR-CO-06]-Document level charge reason code (BT-105) and Document level charge reason (BT-104) shall indicate the same type of charge.", Location: d.Location(c0)})
	}
	// [BR-DEC-05] string-length(substring-after(../ram:ActualAmount[1],'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n30 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n30, 22), 0) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-05", Flag: "fatal", Message: "[BR-DEC-05]-The allowed maximum number of decimals for the Document level charge amount (BT-99) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-06] string-length(substring-after(../ram:BasisAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n31 rt.Node) iter.Seq[rt.Node] { return ix.Children(n31, 27) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-06", Flag: "fatal", Message: "[BR-DEC-06]-The allowed maximum number of decimals for the Document level charge base amount (BT-100) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementHeaderMonetarySummation
func m8(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 28)
}

func r8(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-12] (ram:LineTotalAmount)
	if !(rt.Exists(ix.Children(c0, 29))) {
		*out = append(*out, rt.ValidationError{ID: "BR-12", Flag: "fatal", Message: "[BR-12]-An Invoice shall have the Sum of Invoice line net amount (BT-106).", Location: d.Location(c0)})
	}
	// [BR-13] (ram:TaxBasisTotalAmount)
	if !(rt.Exists(ix.Children(c0, 30))) {
		*out = append(*out, rt.ValidationError{ID: "BR-13", Flag: "fatal", Message: "[BR-13]-An Invoice shall have the Invoice total amount without VAT (BT-109).", Location: d.Location(c0)})
	}
	// [BR-14] (ram:GrandTotalAmount)
	if !(rt.Exists(ix.Children(c0, 31))) {
		*out = append(*out, rt.ValidationError{ID: "BR-14", Flag: "fatal", Message: "[BR-14]-An Invoice shall have the Invoice total amount with VAT (BT-112).", Location: d.Location(c0)})
	}
	// [BR-15] (ram:DuePayableAmount)
	if !(rt.Exists(ix.Children(c0, 32))) {
		*out = append(*out, rt.ValidationError{ID: "BR-15", Flag: "fatal", Message: "[BR-15]-An Invoice shall have the Amount due for payment (BT-115).", Location: d.Location(c0)})
	}
	// [BR-53] not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode) or (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode and (ram:TaxTotalAmount/@currencyID = /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode) and not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode = /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode))
	if !(!rt.Exists(g.h0()) || ((rt.Exists(g.h1()) && rt.AnyStr2(rt.FlatMap(ix.Children(c0, 34), func(n38 rt.Node) iter.Seq[string] { return d.AttrSeq(n38, "", "currencyID") }), d.Strings(g.h2()), rt.Eq)) && !rt.AnyStr2(d.Strings(g.h3()), d.Strings(g.h4()), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-53", Flag: "fatal", Message: "[BR-53]-If the VAT accounting currency code (BT-6) is present, then the Invoice total VAT amount in accounting currency (BT-111) shall be provided.", Location: d.Location(c0)})
	}
	// [BR-FREXT-CO-10] for $calculatedAmount in xs:decimal(round(sum(../../ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode)  or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount/xs:decimal(.)) * xs:decimal(100)) div xs:decimal(100)),             $totalAmount in xs:decimal(ram:LineTotalAmount),             $nbLineItems in xs:decimal(count(../../ram:IncludedSupplyChainTradeLineItem)),             $tolerance in xs:decimal(0.01),             $maxTolerance in $nbLineItems * $tolerance,             $diff in xs:decimal($totalAmount - $calculatedAmount),             $abs in xs:decimal(abs($diff))         return         $abs le $maxTolerance
	if !(rt.Any(rt.NumSeq(rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n48 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n48) }), func(n49 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n49, 36), func(p50 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p50, 37), func(n51 rt.Node) iter.Seq[rt.Node] { return ix.Children(n51, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p50, 37), func(n52 rt.Node) iter.Seq[rt.Node] { return ix.Children(n52, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n53 rt.Node) iter.Seq[rt.Node] { return ix.Children(n53, 39) }), func(n54 rt.Node) iter.Seq[rt.Node] { return ix.Children(n54, 40) }), func(n55 rt.Node) iter.Seq[rt.Node] { return ix.Children(n55, 29) }), func(m56 rt.Node) rt.Dec { return d.NodeDec(m56) })), rt.DecInt(100))), rt.DecInt(100))), func(v57 rt.Dec) bool {
		return rt.Any(rt.NumSeq(d.FirstDec(ix.Children(c0, 29))), func(v58 rt.Dec) bool {
			return rt.Any(rt.NumSeq(rt.Count(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n59 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n59) }), func(n60 rt.Node) iter.Seq[rt.Node] { return ix.Children(n60, 36) }))), func(v61 rt.Dec) bool {
				return rt.Any(rt.NumSeq(rt.DecLit(1, 2)), func(v62 rt.Dec) bool {
					return rt.Any(rt.NumSeq(rt.Mul(v61, v62)), func(v63 rt.Dec) bool {
						return rt.Any(rt.NumSeq(rt.Sub(v58, v57)), func(v64 rt.Dec) bool {
							return rt.Any(rt.NumSeq(rt.Abs(v64)), func(v65 rt.Dec) bool { return rt.CmpNum(v65, v63, rt.Le) })
						})
					})
				})
			})
		})
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CO-10", Flag: "fatal", Message: "[BR-FREXT-CO-10]-Absolute Value of (Sum of Invoice line net amount (BT-106) - Σ Invoice line net amounts (BT-131))<= 0,01 * Number of line net amounts (BT-131), only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"Regular item (standard case)\" (DETAIL) or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FREXT-CO-11] (not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']) and not (ram:AllowanceTotalAmount)) or (for $calculatedAmount in xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']/ram:ActualAmount/xs:decimal(.))* 10 * 10 ) div 100),             $totalAmount in xs:decimal(ram:AllowanceTotalAmount),             $nbAllowanceItems in xs:decimal(count(../ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false'])),             $tolerance in xs:decimal(0.01),             $maxTolerance in $nbAllowanceItems * $tolerance,             $diff in xs:decimal($totalAmount - $calculatedAmount),             $abs in xs:decimal(abs($diff))         return         $abs le $maxTolerance)
	if !((!rt.Exists(g.h5()) && !rt.Exists(ix.Children(c0, 41))) || rt.Any(rt.NumSeq(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h6()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), func(v78 rt.Dec) bool {
		return rt.Any(rt.NumSeq(d.FirstDec(ix.Children(c0, 41))), func(v79 rt.Dec) bool {
			return rt.Any(rt.NumSeq(rt.Count(rt.FlatMap(d.ParentSeq(c0), func(n80 rt.Node) iter.Seq[rt.Node] {
				return rt.Filter(ix.Children(n80, 20), func(p81 rt.Node) bool {
					return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p81, 18), func(n82 rt.Node) iter.Seq[rt.Node] { return ix.Children(n82, 19) })), "false", rt.Eq)
				})
			}))), func(v83 rt.Dec) bool {
				return rt.Any(rt.NumSeq(rt.DecLit(1, 2)), func(v84 rt.Dec) bool {
					return rt.Any(rt.NumSeq(rt.Mul(v83, v84)), func(v85 rt.Dec) bool {
						return rt.Any(rt.NumSeq(rt.Sub(v79, v78)), func(v86 rt.Dec) bool {
							return rt.Any(rt.NumSeq(rt.Abs(v86)), func(v87 rt.Dec) bool { return rt.CmpNum(v87, v85, rt.Le) })
						})
					})
				})
			})
		})
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CO-11", Flag: "fatal", Message: "[BR-FREXT-CO-11]-Absolute Value of (Sum of allowances on document level (BT-107) - Σ Document level allowance amounts (BT-92))<= 0,01 * Number of Document level allowance amounts (BT-92).", Location: d.Location(c0)})
	}
	// [BR-FREXT-CO-12] (not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true'])and not (ram:ChargeTotalAmount))  or (for $calculatedAmount in xs:decimal(xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']/ram:ActualAmount/xs:decimal(.))* 100 ) div 100)+ xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge/ram:AppliedAmount/xs:decimal(.))* 10 * 10 ) div 100)),             $totalAmount in xs:decimal(ram:ChargeTotalAmount),                         $nbChargeItems in xs:decimal(count(../ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']) + count(../ram:SpecifiedLogisticsServiceCharge)),             $tolerance in xs:decimal(0.01),             $maxTolerance in $nbChargeItems * $tolerance,             $diff in xs:decimal($totalAmount - $calculatedAmount),             $abs in xs:decimal(abs($diff))         return         $abs le $maxTolerance)
	if !((!rt.Exists(g.h7()) && !rt.Exists(ix.Children(c0, 42))) || rt.Any(rt.NumSeq(rt.Add(rt.Div(rt.Round(rt.Mul(rt.SumDecs(g.h8()), rt.DecInt(100))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h9()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)))), func(v105 rt.Dec) bool {
		return rt.Any(rt.NumSeq(d.FirstDec(ix.Children(c0, 42))), func(v106 rt.Dec) bool {
			return rt.Any(rt.NumSeq(rt.Add(rt.Count(rt.FlatMap(d.ParentSeq(c0), func(n107 rt.Node) iter.Seq[rt.Node] {
				return rt.Filter(ix.Children(n107, 20), func(p108 rt.Node) bool {
					return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p108, 18), func(n109 rt.Node) iter.Seq[rt.Node] { return ix.Children(n109, 19) })), "true", rt.Eq)
				})
			})), rt.Count(rt.FlatMap(d.ParentSeq(c0), func(n110 rt.Node) iter.Seq[rt.Node] { return ix.Children(n110, 43) })))), func(v111 rt.Dec) bool {
				return rt.Any(rt.NumSeq(rt.DecLit(1, 2)), func(v112 rt.Dec) bool {
					return rt.Any(rt.NumSeq(rt.Mul(v111, v112)), func(v113 rt.Dec) bool {
						return rt.Any(rt.NumSeq(rt.Sub(v106, v105)), func(v114 rt.Dec) bool {
							return rt.Any(rt.NumSeq(rt.Abs(v114)), func(v115 rt.Dec) bool { return rt.CmpNum(v115, v113, rt.Le) })
						})
					})
				})
			})
		})
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CO-12", Flag: "fatal", Message: "[BR-FREXT-CO-12]-Absolute Value of (Sum of charges on document level (BT-108) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272))<= 0,01 * (Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)).", Location: d.Location(c0)})
	}
	// [BR-FREXT-CO-13] for $BT109 in xs:decimal(ram:TaxBasisTotalAmount),    $BT131Sum in xs:decimal(round(sum(../../ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode)  or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount/xs:decimal(.)) * xs:decimal(100)) div xs:decimal(100)),    $BT92Sum in xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']/ram:ActualAmount/xs:decimal(.))* 10 * 10 ) div 100),    $BT99Sum in xs:decimal(xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']/ram:ActualAmount/xs:decimal(.))* 100 ) div 100)+ xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge/ram:AppliedAmount/xs:decimal(.))* 10 * 10 ) div 100)),    $nbLineItems in xs:decimal(count(../../ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode)  or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL'])),    $nbAllowanceItems in xs:decimal(count(../ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false'])),    $nbChargeItems in xs:decimal(count(../ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']) + count(../ram:SpecifiedLogisticsServiceCharge)),             $tolerance in xs:decimal(0.01),             $maxTolerance in $tolerance * ($nbLineItems + $nbAllowanceItems + $nbChargeItems),             $diff in xs:decimal($BT109 - $BT131Sum + $BT92Sum - $BT99Sum),             $abs in xs:decimal(abs($diff))         return         $abs le $maxTolerance
	if !(rt.Any(rt.NumSeq(d.FirstDec(ix.Children(c0, 30))), func(v116 rt.Dec) bool {
		return rt.Any(rt.NumSeq(rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n117 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n117) }), func(n118 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n118, 36), func(p119 rt.Node) bool {
				return (!rt.Exists(rt.FlatMap(ix.Children(p119, 37), func(n120 rt.Node) iter.Seq[rt.Node] { return ix.Children(n120, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p119, 37), func(n121 rt.Node) iter.Seq[rt.Node] { return ix.Children(n121, 38) })), "DETAIL", rt.Eq))
			})
		}), func(n122 rt.Node) iter.Seq[rt.Node] { return ix.Children(n122, 39) }), func(n123 rt.Node) iter.Seq[rt.Node] { return ix.Children(n123, 40) }), func(n124 rt.Node) iter.Seq[rt.Node] { return ix.Children(n124, 29) }), func(m125 rt.Node) rt.Dec { return d.NodeDec(m125) })), rt.DecInt(100))), rt.DecInt(100))), func(v126 rt.Dec) bool {
			return rt.Any(rt.NumSeq(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h10()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), func(v134 rt.Dec) bool {
				return rt.Any(rt.NumSeq(rt.Add(rt.Div(rt.Round(rt.Mul(rt.SumDecs(g.h11()), rt.DecInt(100))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h12()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)))), func(v147 rt.Dec) bool {
					return rt.Any(rt.NumSeq(rt.Count(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n148 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n148) }), func(n149 rt.Node) iter.Seq[rt.Node] {
						return rt.Filter(ix.Children(n149, 36), func(p150 rt.Node) bool {
							return (!rt.Exists(rt.FlatMap(ix.Children(p150, 37), func(n151 rt.Node) iter.Seq[rt.Node] { return ix.Children(n151, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p150, 37), func(n152 rt.Node) iter.Seq[rt.Node] { return ix.Children(n152, 38) })), "DETAIL", rt.Eq))
						})
					}))), func(v153 rt.Dec) bool {
						return rt.Any(rt.NumSeq(rt.Count(rt.FlatMap(d.ParentSeq(c0), func(n154 rt.Node) iter.Seq[rt.Node] {
							return rt.Filter(ix.Children(n154, 20), func(p155 rt.Node) bool {
								return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p155, 18), func(n156 rt.Node) iter.Seq[rt.Node] { return ix.Children(n156, 19) })), "false", rt.Eq)
							})
						}))), func(v157 rt.Dec) bool {
							return rt.Any(rt.NumSeq(rt.Add(rt.Count(rt.FlatMap(d.ParentSeq(c0), func(n158 rt.Node) iter.Seq[rt.Node] {
								return rt.Filter(ix.Children(n158, 20), func(p159 rt.Node) bool {
									return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p159, 18), func(n160 rt.Node) iter.Seq[rt.Node] { return ix.Children(n160, 19) })), "true", rt.Eq)
								})
							})), rt.Count(rt.FlatMap(d.ParentSeq(c0), func(n161 rt.Node) iter.Seq[rt.Node] { return ix.Children(n161, 43) })))), func(v162 rt.Dec) bool {
								return rt.Any(rt.NumSeq(rt.DecLit(1, 2)), func(v163 rt.Dec) bool {
									return rt.Any(rt.NumSeq(rt.Mul(v163, rt.Add(rt.Add(v153, v157), v162))), func(v164 rt.Dec) bool {
										return rt.Any(rt.NumSeq(rt.Sub(rt.Add(rt.Sub(v116, v126), v134), v147)), func(v165 rt.Dec) bool {
											return rt.Any(rt.NumSeq(rt.Abs(v165)), func(v166 rt.Dec) bool { return rt.CmpNum(v166, v164, rt.Le) })
										})
									})
								})
							})
						})
					})
				})
			})
		})
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CO-13", Flag: "fatal", Message: "[BR-FREXT-CO-13]-Absolute Value of (Invoice total amount without VAT (BT-109) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99)) <= 0,01 * (Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Zero rated\" (Z), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"Regular item (standard case)\" (DETAIL) or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FREXT-CO-15] for $Currency in ../ram:InvoiceCurrencyCode,    $BT109 in xs:decimal(ram:TaxBasisTotalAmount[1]),    $BT110 in xs:decimal(ram:TaxTotalAmount[@currencyID=$Currency][1]),       $BT112 in xs:decimal(ram:GrandTotalAmount[1]),    $nbTaxTotalAmountInvoiceCurrency in count (ram:TaxTotalAmount[@currencyID=$Currency] ),    $nbLineItems in xs:decimal(count(../../ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode)  or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL'])),    $nbAllowanceItems in xs:decimal(count(../ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false'])),    $nbChargeItems in xs:decimal(count(../ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']) + count(../ram:SpecifiedLogisticsServiceCharge)),    $tolerance in xs:decimal(0.01),    $maxTolerance in $tolerance * ($nbLineItems + $nbAllowanceItems + $nbChargeItems),    $diff in xs:decimal($BT112 - $BT110 - $BT109),    $abs in xs:decimal(abs($diff)) return   ($abs le $maxTolerance and $nbTaxTotalAmountInvoiceCurrency eq 1) or   ($BT109 eq $BT112 and $nbTaxTotalAmountInvoiceCurrency ne 1)
	if !(rt.Any(rt.FlatMap(d.ParentSeq(c0), func(n167 rt.Node) iter.Seq[rt.Node] { return ix.Children(n167, 35) }), func(v168 rt.Node) bool {
		return rt.Any(rt.NumSeq(d.FirstDec(rt.Nth(ix.Children(c0, 30), 0))), func(v169 rt.Dec) bool {
			return rt.Any(rt.NumSeq(d.FirstDec(rt.Nth(rt.Filter(ix.Children(c0, 34), func(p170 rt.Node) bool {
				return rt.AnyStr(d.AttrSeq(p170, "", "currencyID"), d.StringValue(v168), rt.Eq)
			}), 0))), func(v171 rt.Dec) bool {
				return rt.Any(rt.NumSeq(d.FirstDec(rt.Nth(ix.Children(c0, 31), 0))), func(v172 rt.Dec) bool {
					return rt.Any(rt.NumSeq(rt.Count(rt.Filter(ix.Children(c0, 34), func(p173 rt.Node) bool {
						return rt.AnyStr(d.AttrSeq(p173, "", "currencyID"), d.StringValue(v168), rt.Eq)
					}))), func(v174 rt.Dec) bool {
						return rt.Any(rt.NumSeq(rt.Count(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n175 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n175) }), func(n176 rt.Node) iter.Seq[rt.Node] {
							return rt.Filter(ix.Children(n176, 36), func(p177 rt.Node) bool {
								return (!rt.Exists(rt.FlatMap(ix.Children(p177, 37), func(n178 rt.Node) iter.Seq[rt.Node] { return ix.Children(n178, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p177, 37), func(n179 rt.Node) iter.Seq[rt.Node] { return ix.Children(n179, 38) })), "DETAIL", rt.Eq))
							})
						}))), func(v180 rt.Dec) bool {
							return rt.Any(rt.NumSeq(rt.Count(rt.FlatMap(d.ParentSeq(c0), func(n181 rt.Node) iter.Seq[rt.Node] {
								return rt.Filter(ix.Children(n181, 20), func(p182 rt.Node) bool {
									return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p182, 18), func(n183 rt.Node) iter.Seq[rt.Node] { return ix.Children(n183, 19) })), "false", rt.Eq)
								})
							}))), func(v184 rt.Dec) bool {
								return rt.Any(rt.NumSeq(rt.Add(rt.Count(rt.FlatMap(d.ParentSeq(c0), func(n185 rt.Node) iter.Seq[rt.Node] {
									return rt.Filter(ix.Children(n185, 20), func(p186 rt.Node) bool {
										return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p186, 18), func(n187 rt.Node) iter.Seq[rt.Node] { return ix.Children(n187, 19) })), "true", rt.Eq)
									})
								})), rt.Count(rt.FlatMap(d.ParentSeq(c0), func(n188 rt.Node) iter.Seq[rt.Node] { return ix.Children(n188, 43) })))), func(v189 rt.Dec) bool {
									return rt.Any(rt.NumSeq(rt.DecLit(1, 2)), func(v190 rt.Dec) bool {
										return rt.Any(rt.NumSeq(rt.Mul(v190, rt.Add(rt.Add(v180, v184), v189))), func(v191 rt.Dec) bool {
											return rt.Any(rt.NumSeq(rt.Sub(rt.Sub(v172, v171), v169)), func(v192 rt.Dec) bool {
												return rt.Any(rt.NumSeq(rt.Abs(v192)), func(v193 rt.Dec) bool {
													return ((rt.CmpNum(v193, v191, rt.Le) && rt.CmpNum(v174, rt.DecInt(1), rt.Eq)) || (rt.CmpNum(v169, v172, rt.Eq) && rt.CmpNum(v174, rt.DecInt(1), rt.Ne)))
												})
											})
										})
									})
								})
							})
						})
					})
				})
			})
		})
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CO-15", Flag: "fatal", Message: "[BR-FREXT-CO-15]-If Invoice Total VAT amount (BT-110), where currency (BT-110-0) is equal to BT-5, is present, then the Absolute Value of (Invoice total amount with VAT (BT-112) - Invoice total amount without VAT (BT-109) - Invoice total VAT amount (BT-110)) <= 0,01 * (Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charges amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"Regular item (standard case)\" (DETAIL) or is not specified. Else, Invoice total amount with VAT (BT-112) is equal to Invoice total amount without VAT (BT-109), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Zero rated\" (Z).", Location: d.Location(c0)})
	}
	// [BR-CO-16] (xs:decimal(ram:DuePayableAmount[1]) = xs:decimal(ram:GrandTotalAmount[1]) - xs:decimal(ram:TotalPrepaidAmount[1]) + xs:decimal(ram:RoundingAmount[1]))     or ((xs:decimal(ram:DuePayableAmount[1]) = xs:decimal(ram:GrandTotalAmount[1]) + xs:decimal(ram:RoundingAmount[1])) and not(ram:TotalPrepaidAmount))     or ((xs:decimal(ram:DuePayableAmount[1]) = xs:decimal(ram:GrandTotalAmount[1]) - xs:decimal(ram:TotalPrepaidAmount[1])) and not(ram:RoundingAmount))     or ((xs:decimal(ram:DuePayableAmount[1]) = xs:decimal(ram:GrandTotalAmount[1])) and not(ram:TotalPrepaidAmount) and not(ram:RoundingAmount))
	if !(((rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 32), 0)), rt.Add(rt.Sub(d.FirstDec(rt.Nth(ix.Children(c0, 31), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 45), 0))), d.FirstDec(rt.Nth(ix.Children(c0, 46), 0))), rt.Eq) || (rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 32), 0)), rt.Add(d.FirstDec(rt.Nth(ix.Children(c0, 31), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 46), 0))), rt.Eq) && !rt.Exists(ix.Children(c0, 45)))) || (rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 32), 0)), rt.Sub(d.FirstDec(rt.Nth(ix.Children(c0, 31), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 45), 0))), rt.Eq) && !rt.Exists(ix.Children(c0, 46)))) || ((rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 32), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 31), 0)), rt.Eq) && !rt.Exists(ix.Children(c0, 45))) && !rt.Exists(ix.Children(c0, 46)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-16", Flag: "fatal", Message: "[BR-CO-16]-Amount due for payment (BT-115) = Invoice total amount with VAT (BT-112) -Paid amount (BT-113) +Rounding amount (BT-114).", Location: d.Location(c0)})
	}
	// [BR-DEC-09] string-length(substring-after(ram:LineTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 29)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-09", Flag: "fatal", Message: "[BR-DEC-09]-The allowed maximum number of decimals for the Sum of Invoice line net amount (BT-106) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-10] string-length(substring-after(ram:AllowanceTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 41)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-10", Flag: "fatal", Message: "[BR-DEC-10]-The allowed maximum number of decimals for the Sum of allowanced on document level (BT-107) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-11] string-length(substring-after(ram:ChargeTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 42)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-11", Flag: "fatal", Message: "[BR-DEC-11]-The allowed maximum number of decimals for the Sum of charges on document level (BT-108) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-12] string-length(substring-after(ram:TaxBasisTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 30)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-12", Flag: "fatal", Message: "[BR-DEC-12]-The allowed maximum number of decimals for the Invoice total amount without VAT (BT-109) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-14] string-length(substring-after(ram:GrandTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 31)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-14", Flag: "fatal", Message: "[BR-DEC-14]-The allowed maximum number of decimals for the Invoice total amount with VAT (BT-112) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-13] not(ram:TaxTotalAmount) or ram:TaxTotalAmount[(@currencyID =/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode and . = round(. * 100) div 100) or not (@currencyID =/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode)]
	if !(!rt.Exists(ix.Children(c0, 34)) || rt.Exists(rt.Filter(ix.Children(c0, 34), func(p194 rt.Node) bool {
		return ((rt.AnyStr2(d.AttrSeq(p194, "", "currencyID"), d.Strings(g.h13()), rt.Eq) && rt.CmpNum(d.NodeDec(p194), rt.Div(rt.Round(rt.Mul(d.NodeDec(p194), rt.DecInt(100))), rt.DecInt(100)), rt.Eq)) || !rt.AnyStr2(d.AttrSeq(p194, "", "currencyID"), d.Strings(g.h14()), rt.Eq))
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-13", Flag: "fatal", Message: "[BR-DEC-13]-The allowed maximum number of decimals for the Invoice total VAT amount (BT-110) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-15] not(ram:TaxTotalAmount) or ram:TaxTotalAmount[(@currencyID =/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode and . = round(. * 100) div 100) or not (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode)]
	if !(!rt.Exists(ix.Children(c0, 34)) || rt.Exists(rt.Filter(ix.Children(c0, 34), func(p201 rt.Node) bool {
		return ((rt.AnyStr2(d.AttrSeq(p201, "", "currencyID"), d.Strings(g.h15()), rt.Eq) && rt.CmpNum(d.NodeDec(p201), rt.Div(rt.Round(rt.Mul(d.NodeDec(p201), rt.DecInt(100))), rt.DecInt(100)), rt.Eq)) || !rt.Exists(g.h16()))
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-15", Flag: "fatal", Message: "[BR-DEC-15]-The allowed maximum number of decimals for the Invoice total VAT amount in accounting currency (BT-111) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-16] string-length(substring-after(ram:TotalPrepaidAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 45)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-16", Flag: "fatal", Message: "[BR-DEC-16]-The allowed maximum number of decimals for the Paid amount (BT-113) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-17] string-length(substring-after(ram:RoundingAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 46)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-17", Flag: "fatal", Message: "[BR-DEC-17]-The allowed maximum number of decimals for the Rounding amount (BT-114) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-18] string-length(substring-after(ram:DuePayableAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 32)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-18", Flag: "fatal", Message: "[BR-DEC-18]-The allowed maximum number of decimals for the Amount due for payment (BT-115) is 2.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice
func m9(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool { p208, ok := d.Parent(node); return ok && (p208 == 0) }())
}

func r9(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-01] normalize-space(rsm:ExchangedDocumentContext/ram:GuidelineSpecifiedDocumentContextParameter/ram:ID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 47), func(n209 rt.Node) iter.Seq[rt.Node] { return ix.Children(n209, 48) }), func(n210 rt.Node) iter.Seq[rt.Node] { return ix.Children(n210, 6) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-01", Flag: "fatal", Message: "[BR-01]-An Invoice shall have a Specification identifier (BT-24).", Location: d.Location(c0)})
	}
	// [BR-02] normalize-space(rsm:ExchangedDocument/ram:ID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 49), func(n211 rt.Node) iter.Seq[rt.Node] { return ix.Children(n211, 6) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-02", Flag: "fatal", Message: "[BR-02]-An Invoice shall have an Invoice number (BT-1).", Location: d.Location(c0)})
	}
	// [BR-03] normalize-space(rsm:ExchangedDocument/ram:IssueDateTime/udt:DateTimeString[@format='102']) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n212 rt.Node) iter.Seq[rt.Node] { return ix.Children(n212, 50) }), func(n213 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n213, 51), func(p214 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p214, "", "format"), "102", rt.Eq) })
	}))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-03", Flag: "fatal", Message: "[BR-03]-An Invoice shall have an Invoice issue date (BT-2).", Location: d.Location(c0)})
	}
	// [BR-04] normalize-space(rsm:ExchangedDocument/ram:TypeCode) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 49), func(n215 rt.Node) iter.Seq[rt.Node] { return ix.Children(n215, 9) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-04", Flag: "fatal", Message: "[BR-04]-An Invoice shall have an Invoice type code (BT-3).", Location: d.Location(c0)})
	}
	// [BR-05] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n216 rt.Node) iter.Seq[rt.Node] { return ix.Children(n216, 21) }), func(n217 rt.Node) iter.Seq[rt.Node] { return ix.Children(n217, 35) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-05", Flag: "fatal", Message: "[BR-05]-An Invoice shall have an Invoice currency code (BT-5).", Location: d.Location(c0)})
	}
	// [BR-06] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:Name) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n218 rt.Node) iter.Seq[rt.Node] { return ix.Children(n218, 52) }), func(n219 rt.Node) iter.Seq[rt.Node] { return ix.Children(n219, 53) }), func(n220 rt.Node) iter.Seq[rt.Node] { return ix.Children(n220, 54) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-06", Flag: "fatal", Message: "[BR-06]-An Invoice shall contain the Seller name (BT-27).", Location: d.Location(c0)})
	}
	// [BR-07] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:Name) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n221 rt.Node) iter.Seq[rt.Node] { return ix.Children(n221, 52) }), func(n222 rt.Node) iter.Seq[rt.Node] { return ix.Children(n222, 55) }), func(n223 rt.Node) iter.Seq[rt.Node] { return ix.Children(n223, 54) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-07", Flag: "fatal", Message: "[BR-07]-An Invoice shall contain the Buyer name (BT-44).", Location: d.Location(c0)})
	}
	// [BR-08] rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:PostalTradeAddress
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n224 rt.Node) iter.Seq[rt.Node] { return ix.Children(n224, 52) }), func(n225 rt.Node) iter.Seq[rt.Node] { return ix.Children(n225, 53) }), func(n226 rt.Node) iter.Seq[rt.Node] { return ix.Children(n226, 16) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-08", Flag: "fatal", Message: "[BR-08]-An Invoice shall contain the Seller postal address (BG-5).", Location: d.Location(c0)})
	}
	// [BR-09] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:PostalTradeAddress/ram:CountryID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n227 rt.Node) iter.Seq[rt.Node] { return ix.Children(n227, 52) }), func(n228 rt.Node) iter.Seq[rt.Node] { return ix.Children(n228, 53) }), func(n229 rt.Node) iter.Seq[rt.Node] { return ix.Children(n229, 16) }), func(n230 rt.Node) iter.Seq[rt.Node] { return ix.Children(n230, 17) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-09", Flag: "fatal", Message: "[BR-09]-The Seller postal address (BG-5) shall contain a Seller country code (BT-40).", Location: d.Location(c0)})
	}
	// [BR-10] rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:PostalTradeAddress
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n231 rt.Node) iter.Seq[rt.Node] { return ix.Children(n231, 52) }), func(n232 rt.Node) iter.Seq[rt.Node] { return ix.Children(n232, 55) }), func(n233 rt.Node) iter.Seq[rt.Node] { return ix.Children(n233, 16) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-10", Flag: "fatal", Message: "[BR-10]-An Invoice shall contain the Buyer postal address (BG-8).", Location: d.Location(c0)})
	}
	// [BR-11] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:PostalTradeAddress/ram:CountryID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n234 rt.Node) iter.Seq[rt.Node] { return ix.Children(n234, 52) }), func(n235 rt.Node) iter.Seq[rt.Node] { return ix.Children(n235, 55) }), func(n236 rt.Node) iter.Seq[rt.Node] { return ix.Children(n236, 16) }), func(n237 rt.Node) iter.Seq[rt.Node] { return ix.Children(n237, 17) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-11", Flag: "fatal", Message: "[BR-11]-The Buyer postal address shall contain a Buyer country code (BT-55).", Location: d.Location(c0)})
	}
	// [BR-16] //ram:IncludedSupplyChainTradeLineItem
	if !(rt.Exists(g.h17())) {
		*out = append(*out, rt.ValidationError{ID: "BR-16", Flag: "fatal", Message: "[BR-16]-An Invoice shall have at least one Invoice line (BG-25).", Location: d.Location(c0)})
	}
	// [BR-62] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication[1]/ram:URIID/@schemeID) != '' or not (rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication)
	if !(rt.CmpStr(rt.NormalizeSpace(rt.FirstStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n238 rt.Node) iter.Seq[rt.Node] { return ix.Children(n238, 52) }), func(n239 rt.Node) iter.Seq[rt.Node] { return ix.Children(n239, 53) }), func(n240 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n240, 56), 0) }), func(n241 rt.Node) iter.Seq[rt.Node] { return ix.Children(n241, 57) }), func(n242 rt.Node) iter.Seq[string] { return d.AttrSeq(n242, "", "schemeID") }))), "", rt.Ne) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n243 rt.Node) iter.Seq[rt.Node] { return ix.Children(n243, 52) }), func(n244 rt.Node) iter.Seq[rt.Node] { return ix.Children(n244, 53) }), func(n245 rt.Node) iter.Seq[rt.Node] { return ix.Children(n245, 56) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-62", Flag: "fatal", Message: "[BR-62]-The Seller electronic address (BT-34) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
	// [BR-63] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication[1]/ram:URIID/@schemeID) != '' or not (rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication)
	if !(rt.CmpStr(rt.NormalizeSpace(rt.FirstStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n246 rt.Node) iter.Seq[rt.Node] { return ix.Children(n246, 52) }), func(n247 rt.Node) iter.Seq[rt.Node] { return ix.Children(n247, 55) }), func(n248 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n248, 56), 0) }), func(n249 rt.Node) iter.Seq[rt.Node] { return ix.Children(n249, 57) }), func(n250 rt.Node) iter.Seq[string] { return d.AttrSeq(n250, "", "schemeID") }))), "", rt.Ne) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n251 rt.Node) iter.Seq[rt.Node] { return ix.Children(n251, 52) }), func(n252 rt.Node) iter.Seq[rt.Node] { return ix.Children(n252, 55) }), func(n253 rt.Node) iter.Seq[rt.Node] { return ix.Children(n253, 56) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-63", Flag: "fatal", Message: "[BR-63]-The Buyer electronic address (BT-49) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
	// [BR-CO-25] (xs:decimal(//ram:DuePayableAmount) > 0 and ((//ram:SpecifiedTradePaymentTerms/ram:DueDateDateTime) or (//ram:SpecifiedTradePaymentTerms/ram:Description))) or not(xs:decimal(//ram:DuePayableAmount)>0)
	if !((rt.CmpNum(d.FirstDec(g.h18()), rt.DecInt(0), rt.Gt) && (rt.Exists(g.h19()) || rt.Exists(g.h20()))) || !rt.CmpNum(d.FirstDec(g.h18()), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-25", Flag: "fatal", Message: "[BR-CO-25]-In case the Amount due for payment (BT-115) is positive, either the Payment due date (BT-9) or the Payment terms (BT-20) shall be present.", Location: d.Location(c0)})
	}
	// [BR-FREXT-S-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='S'])=0 and count(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='S'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='S'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='S'])>=1 and (exists(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='S']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='S'])))
	if !(((rt.CmpNum(rt.Count(g.h21()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h22()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h23()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h24()), rt.DecInt(1), rt.Ge) && (rt.Exists(g.h25()) || rt.Exists(g.h26())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-S-01", Flag: "fatal", Message: "[BR-FREXT-S-01]-An Invoice that contains an Invoice line (BG-25) where the \"Subtype of invoice line item\" (EXT-FR-FE-163 / BT-X-8) has the value \"DETAIL\" or is not specified, a Document level allowance (BG-20) or a Document level charge or tax (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is “S” (\"Standard rated\") shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with “S” (\"Standard rated\").", Location: d.Location(c0)})
	}
	// [BR-FREXT-Z-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='Z'])=0 and count(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='Z'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='Z'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='Z'])>=1 and (exists(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='Z']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='Z'])))
	if !(((rt.CmpNum(rt.Count(g.h27()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h28()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h29()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h30()), rt.DecInt(1), rt.Ge) && (rt.Exists(g.h31()) || rt.Exists(g.h32())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-Z-01", Flag: "fatal", Message: "[BR-FREXT-Z-01]-An Invoice that contains an Invoice line (BG-25) where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified, a Document level allowance (BG-20) or a Document level charge or tax (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is “Z” (\"Zero Rated\") shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with “Z” (\"Zero Rated\").", Location: d.Location(c0)})
	}
	// [BR-FREXT-E-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='E'])=0 and count(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='E'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='E'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='E'])>=1 and (exists(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='E']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='E'])))
	if !(((rt.CmpNum(rt.Count(g.h33()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h34()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h35()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h36()), rt.DecInt(1), rt.Ge) && (rt.Exists(g.h37()) || rt.Exists(g.h38())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-E-01", Flag: "fatal", Message: "[BR-FREXT-E-01]-An Invoice that contains an Invoice line (BG-25) where the \"Subtype of invoice line item\" (EXT-FR-FE-163 / BT-X-8) has the value \"DETAIL\" or is not specified, a Document level allowance (BG-20) or a Document level charge or tax (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"E\" (\"Exempt from VAT\") shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with \"E\" (\"Exempt from VAT\").", Location: d.Location(c0)})
	}
	// [BR-FREXT-AE-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='AE'])=0 and count(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='AE'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='AE'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='AE'])>=1 and (exists(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='AE']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='AE'])))
	if !(((rt.CmpNum(rt.Count(g.h39()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h40()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h41()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h42()), rt.DecInt(1), rt.Ge) && (rt.Exists(g.h43()) || rt.Exists(g.h44())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-AE-01", Flag: "fatal", Message: "[BR-FREXT-AE-01]-An Invoice that contains an Invoice line (BG-25) where the \"Subtype of invoice line item\" (EXT-FR-FE-163 / BT-X-8) has the value \"DETAIL\" or is not specified, a Document level allowance (BG-20) or a Document level charge or tax (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is “AE” (\"Reverse Charge\") shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with “AE” (\"Reverse Charge\").", Location: d.Location(c0)})
	}
	// [BR-FREXT-IC-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='K'])=0 and count(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='K'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='K'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='K'])>=1 and (exists(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='K']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='K'])))
	if !(((rt.CmpNum(rt.Count(g.h45()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h46()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h47()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h48()), rt.DecInt(1), rt.Ge) && (rt.Exists(g.h49()) || rt.Exists(g.h50())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-IC-01", Flag: "fatal", Message: "[BR-FREXT-IC-01]-An Invoice that contains an Invoice line (BG-25) where the \"Subtype of invoice line item\" (BT-X-8) has the value \"DETAIL\" or is not specified, a Document level allowance (BG-20) or a Document level charge or tax (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is “K” (\"Intra-community supply\") shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with “K” (\"Intra-community supply\").", Location: d.Location(c0)})
	}
	// [BR-FREXT-G-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='G'])=0 and count(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='G'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='G'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='G'])>=1 and (exists(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='G']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='G'])))
	if !(((rt.CmpNum(rt.Count(g.h51()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h52()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h53()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h54()), rt.DecInt(1), rt.Ge) && (rt.Exists(g.h55()) || rt.Exists(g.h56())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-G-01", Flag: "fatal", Message: "[BR-FREXT-G-01]-An Invoice that contains an Invoice line (BG-25) where the \"Subtype of invoice line item\" ( BT-X-8) has the value \"DETAIL\" or is not specified, a Document level allowance (BG-20) or a Document level charge or tax (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is “G” (\"Export outside the EU\") shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with “G” (\"Export outside the EU\").", Location: d.Location(c0)})
	}
	// [BR-FREXT-O-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='O'])=0 and count(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='O'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='O'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='O'])>=1 and (exists(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='O']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='O'])))
	if !(((rt.CmpNum(rt.Count(g.h57()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h58()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h59()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h60()), rt.DecInt(1), rt.Ge) && (rt.Exists(g.h61()) || rt.Exists(g.h62())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-O-01", Flag: "fatal", Message: "[BR-FREXT-O-01]-An Invoice that contains an Invoice line (BG-25) where the \"Subtype of invoice line item\" (BT-X-8) has the value \"DETAIL\" or is not specified, a Document level allowance (BG-20) or a Document level charge or tax (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is “O” (\"Not subject to VAT\") shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with “O” (\"Not subject to VAT\").", Location: d.Location(c0)})
	}
	// [BR-FREXT-AF-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='L'])=0 and count(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='L'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='L'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='L'])>=1 and (exists(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='L']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='L'])))
	if !(((rt.CmpNum(rt.Count(g.h63()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h64()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h65()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h66()), rt.DecInt(1), rt.Ge) && (rt.Exists(g.h67()) || rt.Exists(g.h68())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-AF-01", Flag: "fatal", Message: "[BR-FREXT-AF-01]-An Invoice that contains an Invoice line (BG-25) where the \"Subtype of invoice line item\" (BT-X-8) has the value \"DETAIL\" or is not specified, a Document level allowance (BG-20) or a Document level charge or tax (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is “L” (\"Canary Islands tax\") shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with “L” (\"Canary Islands tax\").", Location: d.Location(c0)})
	}
	// [BR-FREXT-AG-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='M'])=0 and count(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='M'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='M'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='M'])>=1 and (exists(//ram:SpecifiedLineTradeSettlement[not(../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ../ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:ApplicableTradeTax[ram:CategoryCode='M']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='M'])))
	if !(((rt.CmpNum(rt.Count(g.h69()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h70()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h71()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h72()), rt.DecInt(1), rt.Ge) && (rt.Exists(g.h73()) || rt.Exists(g.h74())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-AG-01", Flag: "fatal", Message: "[BR-FREXT-AG-01]-An Invoice that contains an Invoice line (BG-25) where the \"Subtype of invoice line item\" (BT-X-8) has the value \"DETAIL\" or is not specified, a Document level allowance (BG-20) or a Document level charge or tax (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is “M” (\"Ceuta and Mellita tax\") shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with “M” (\"Ceuta and Mellita tax\").", Location: d.Location(c0)})
	}
	// [BR-B-01] (not(//ram:CountryID != 'IT') and //ram:CategoryCode ='B') or (not(//ram:CategoryCode ='B'))
	if !((!rt.AnyStr(d.Strings(g.h75()), "IT", rt.Ne) && rt.AnyStr(d.Strings(g.h76()), "B", rt.Eq)) || !rt.AnyStr(d.Strings(g.h76()), "B", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-B-01", Flag: "fatal", Message: "[BR-B-01]-An Invoice where the VAT category code (BT-151, BT-95 or BT-102) is “Split payment” shall be a domestic Italian invoice.", Location: d.Location(c0)})
	}
	// [BR-B-02] (//ram:CategoryCode ='B' and (not(//ram:CategoryCode ='S'))) or (not(//ram:CategoryCode ='B'))
	if !((rt.AnyStr(d.Strings(g.h76()), "B", rt.Eq) && !rt.AnyStr(d.Strings(g.h76()), "S", rt.Eq)) || !rt.AnyStr(d.Strings(g.h76()), "B", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-B-02", Flag: "fatal", Message: "[BR-B-02]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is “Split payment\" shall not contain an invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is “Standard rated”.", Location: d.Location(c0)})
	}
}

// contexte : //ram:IncludedSupplyChainTradeLineItem
func m10(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 36)
}

func r10(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-21] normalize-space(ram:AssociatedDocumentLineDocument/ram:LineID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 37), func(n436 rt.Node) iter.Seq[rt.Node] { return ix.Children(n436, 62) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-21", Flag: "fatal", Message: "[BR-21]-Each Invoice line (BG-25) shall have an Invoice line identifier (BT-126).", Location: d.Location(c0)})
	}
	// [BR-25] normalize-space(ram:SpecifiedTradeProduct/ram:Name) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 63), func(n437 rt.Node) iter.Seq[rt.Node] { return ix.Children(n437, 54) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-25", Flag: "fatal", Message: "[BR-25]-Each Invoice line (BG-25) shall contain the Item name (BT-153).", Location: d.Location(c0)})
	}
	// [BR-64] normalize-space(ram:SpecifiedTradeProduct/ram:GlobalID/@schemeID) != '' or not (ram:SpecifiedTradeProduct/ram:GlobalID)
	if !(rt.CmpStr(rt.NormalizeSpace(rt.FirstStr(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n438 rt.Node) iter.Seq[rt.Node] { return ix.Children(n438, 64) }), func(n439 rt.Node) iter.Seq[string] { return d.AttrSeq(n439, "", "schemeID") }))), "", rt.Ne) || !rt.Exists(rt.FlatMap(ix.Children(c0, 63), func(n440 rt.Node) iter.Seq[rt.Node] { return ix.Children(n440, 64) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-64", Flag: "fatal", Message: "[BR-64]-The Item standard identifier (BT-157) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
	// [BR-CO-18] //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax
	if !(rt.Exists(g.h77())) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-18", Flag: "fatal", Message: "[BR-CO-18]-An Invoice shall at least have one VAT breakdown group (BG-23).", Location: d.Location(c0)})
	}
	// [BR-DEC-23] string-length(substring-after(ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 39), func(n443 rt.Node) iter.Seq[rt.Node] { return ix.Children(n443, 40) }), func(n444 rt.Node) iter.Seq[rt.Node] { return ix.Children(n444, 29) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-23", Flag: "fatal", Message: "[BR-DEC-23]-The allowed maximum number of decimals for the Invoice line net amount (BT-131) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:IncludedSupplyChainTradeLineItem/ram:AssociatedDocumentLineDocument[not(ram:LineStatusReasonCode) or ram:LineStatusReasonCode = 'DETAIL']
func m11(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 37) && (!rt.Exists(ix.Children(node, 38)) || rt.AnyStr(d.Strings(ix.Children(node, 38)), "DETAIL", rt.Eq)) && func() bool { p445, ok := d.Parent(node); return ok && (ix.Code(p445) == 36) }())
}

func r11(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FREXT-BR-22] (../ram:SpecifiedLineTradeDelivery/ram:BilledQuantity)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n446 rt.Node) iter.Seq[rt.Node] { return ix.Children(n446, 65) }), func(n447 rt.Node) iter.Seq[rt.Node] { return ix.Children(n447, 66) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-BR-22", Flag: "fatal", Message: "[BR-FREXT-BR-22]-Each invoice item \"INVOICE LINE\" (BG-25) must contain the quantity of goods or services invoiced in the relevant item as a line item \"Invoiced quantity\" (BT-129) if the \"Subtype of invoice line item\" (EXT-FR-FE-163 / BT-X-8) has the value \"DETAIL\" or is not specified..", Location: d.Location(c0)})
	}
	// [BR-FREXT-BR-23] (../ram:SpecifiedLineTradeDelivery/ram:BilledQuantity/@unitCode)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n448 rt.Node) iter.Seq[rt.Node] { return ix.Children(n448, 65) }), func(n449 rt.Node) iter.Seq[rt.Node] { return ix.Children(n449, 66) }), func(n450 rt.Node) iter.Seq[string] { return d.AttrSeq(n450, "", "unitCode") }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-BR-23", Flag: "fatal", Message: "[BR-FREXT-BR-23]-An Invoice line (BG-25) shall have an Invoiced quantity unit of measure code (BT-130) if the \"Subtype of invoice line item\" (EXT-FR-FE-163 / BT-X-8) has the value \"DETAIL\" or is not specified..", Location: d.Location(c0)})
	}
	// [BR-FREXT-BR-24] (../ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n451 rt.Node) iter.Seq[rt.Node] { return ix.Children(n451, 39) }), func(n452 rt.Node) iter.Seq[rt.Node] { return ix.Children(n452, 40) }), func(n453 rt.Node) iter.Seq[rt.Node] { return ix.Children(n453, 29) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-BR-24", Flag: "fatal", Message: "[BR-FREXT-BR-24]-Each Invoice line (BG-25) shall have an Invoice line net amount (BT-131) if the \"Subtype of invoice line item\" (EXT-FR-FE-163 / BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FREXT-BR-26] (../ram:SpecifiedLineTradeAgreement/ram:NetPriceProductTradePrice/ram:ChargeAmount)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n454 rt.Node) iter.Seq[rt.Node] { return ix.Children(n454, 67) }), func(n455 rt.Node) iter.Seq[rt.Node] { return ix.Children(n455, 68) }), func(n456 rt.Node) iter.Seq[rt.Node] { return ix.Children(n456, 69) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-BR-26", Flag: "fatal", Message: "[BR-FREXT-BR-26]-Each Invoice line (BG-25) shall contain the Item net price (BT-146) if the \"Subtype of invoice line item\" (EXT-FR-FE-163 / BT-X-8) has the value \"DETAIL\" or is not specified..", Location: d.Location(c0)})
	}
	// [BR-FREXT-CO-04] (../ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[upper-case(ram:TypeCode) = 'VAT']/ram:CategoryCode)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n457 rt.Node) iter.Seq[rt.Node] { return ix.Children(n457, 39) }), func(n458 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n458, 61), func(p459 rt.Node) bool {
			return rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(p459, 9))), "VAT", rt.Eq)
		})
	}), func(n460 rt.Node) iter.Seq[rt.Node] { return ix.Children(n460, 24) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CO-04", Flag: "fatal", Message: "[BR-FREXT-CO-04]-Each Invoice line (BG-25) shall be categorized with an Invoiced item VAT category code (BT-151) if the \"Subtype of invoice line item\" (EXT-FR-FE-163 / BT-X-8) has the value \"Normal line item (standard case)\" (DETAIL) or is not specified.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:ChargeIndicator[udt:Indicator = 'false']
func m12(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && rt.AnyStr(d.Strings(ix.Children(node, 19)), "false", rt.Eq) && func() bool {
		p461, ok := d.Parent(node)
		return ok && ((ix.Code(p461) == 20) && func() bool { p462, ok := d.Parent(p461); return ok && (ix.Code(p462) == 39) }())
	}())
}

func r12(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-41] (../ram:ActualAmount)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n463 rt.Node) iter.Seq[rt.Node] { return ix.Children(n463, 22) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-41", Flag: "fatal", Message: "[BR-41]-Each Invoice line allowance (BG-27) shall have an Invoice line allowance amount (BT-136).", Location: d.Location(c0)})
	}
	// [BR-42] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n464 rt.Node) iter.Seq[rt.Node] { return ix.Children(n464, 25) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n465 rt.Node) iter.Seq[rt.Node] { return ix.Children(n465, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-42", Flag: "fatal", Message: "[BR-42]-Each Invoice line allowance (BG-27) shall have an Invoice line allowance reason (BT-139) or an Invoice line allowance reason code (BT-140).", Location: d.Location(c0)})
	}
	// [BR-CO-07] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-07", Flag: "fatal", Message: "[BR-CO-07]-Invoice line allowance reason code (BT-140) and Invoice line allowance reason (BT-139) shall indicate the same type of allowance reason.", Location: d.Location(c0)})
	}
	// [BR-CO-23] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n466 rt.Node) iter.Seq[rt.Node] { return ix.Children(n466, 25) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n467 rt.Node) iter.Seq[rt.Node] { return ix.Children(n467, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-23", Flag: "fatal", Message: "[BR-CO-23]-Each Invoice line allowance (BG-27) shall contain an Invoice line allowance reason (BT-139) or an Invoice line allowance reason code (BT-140), or both.", Location: d.Location(c0)})
	}
	// [BR-DEC-24] string-length(substring-after(../ram:ActualAmount[1],'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n468 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n468, 22), 0) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-24", Flag: "fatal", Message: "[BR-DEC-24]-The allowed maximum number of decimals for the Invoice line allowance amount (BT-136) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-25] string-length(substring-after(../ram:BasisAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n469 rt.Node) iter.Seq[rt.Node] { return ix.Children(n469, 27) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-25", Flag: "fatal", Message: "[BR-DEC-25]-The allowed maximum number of decimals for the Invoice line allowance base amount (BT-137) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:ChargeIndicator[udt:Indicator = 'true']
func m13(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && rt.AnyStr(d.Strings(ix.Children(node, 19)), "true", rt.Eq) && func() bool {
		p470, ok := d.Parent(node)
		return ok && ((ix.Code(p470) == 20) && func() bool { p471, ok := d.Parent(p470); return ok && (ix.Code(p471) == 39) }())
	}())
}

func r13(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-43] (../ram:ActualAmount)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n472 rt.Node) iter.Seq[rt.Node] { return ix.Children(n472, 22) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-43", Flag: "fatal", Message: "[BR-43]-Each Invoice line charge (BG-28) shall have an Invoice line charge amount (BT-141).", Location: d.Location(c0)})
	}
	// [BR-FREXT-BR-44] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n473 rt.Node) iter.Seq[rt.Node] { return ix.Children(n473, 25) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n474 rt.Node) iter.Seq[rt.Node] { return ix.Children(n474, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-BR-44", Flag: "fatal", Message: "[BR-FREXT-BR-44/BR-FREXT-CO-24]-Each Invoice line charge (BG-28) shall have an Invoice line charge reason (BT-144) or an Invoice line charge reason code (BT-145) or an Invoice line non VAT tax reason code (BT-193).", Location: d.Location(c0)})
	}
	// [BR-CO-08] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-08", Flag: "fatal", Message: "[BR-CO-08]-Invoice line charge reason code (BT-145) and Invoice line charge reason (BT-144) shall indicate the same type of charge reason.", Location: d.Location(c0)})
	}
	// [BR-DEC-27] string-length(substring-after(../ram:ActualAmount[1],'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n475 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n475, 22), 0) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-27", Flag: "fatal", Message: "[BR-DEC-27]-The allowed maximum number of decimals for the Invoice line charge amount (BT-141) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-28] string-length(substring-after(../ram:BasisAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n476 rt.Node) iter.Seq[rt.Node] { return ix.Children(n476, 27) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-28", Flag: "fatal", Message: "[BR-DEC-28]-The allowed maximum number of decimals for the Invoice line charge base amount (BT-142) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedLineTradeSettlement/ram:BillingSpecifiedPeriod
func m14(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 70) && func() bool { p477, ok := d.Parent(node); return ok && (ix.Code(p477) == 39) }())
}

func r14(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-30] (ram:EndDateTime/udt:DateTimeString[@format = '102']) >= (ram:StartDateTime/udt:DateTimeString[@format = '102']) or not (ram:EndDateTime) or not (ram:StartDateTime)
	if !((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 71), func(n478 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n478, 51), func(p479 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p479, "", "format"), "102", rt.Eq) })
	})), d.Strings(rt.FlatMap(ix.Children(c0, 72), func(n480 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n480, 51), func(p481 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p481, "", "format"), "102", rt.Eq) })
	})), rt.Ge) || !rt.Exists(ix.Children(c0, 71))) || !rt.Exists(ix.Children(c0, 72))) {
		*out = append(*out, rt.ValidationError{ID: "BR-30", Flag: "fatal", Message: "[BR-30]-If both Invoice line period start date (BT-134) and Invoice line period end date (BT-135) are given then the Invoice line period end date (BT-135) shall be later or equal to the Invoice line period start date (BT-134).", Location: d.Location(c0)})
	}
	// [BR-CO-20] (ram:StartDateTime) or (ram:EndDateTime)
	if !(rt.Exists(ix.Children(c0, 72)) || rt.Exists(ix.Children(c0, 71))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-20", Flag: "fatal", Message: "[BR-CO-20]-If Invoice line period (BG-26) is used, the Invoice line period start date (BT-134) or the Invoice line period end date (BT-135) shall be filled, or both.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:BillingSpecifiedPeriod
func m15(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 70) && func() bool { p482, ok := d.Parent(node); return ok && (ix.Code(p482) == 21) }())
}

func r15(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-29] (ram:EndDateTime/udt:DateTimeString[@format = '102']) >= (ram:StartDateTime/udt:DateTimeString[@format = '102']) or not (ram:EndDateTime) or not (ram:StartDateTime)
	if !((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 71), func(n483 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n483, 51), func(p484 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p484, "", "format"), "102", rt.Eq) })
	})), d.Strings(rt.FlatMap(ix.Children(c0, 72), func(n485 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n485, 51), func(p486 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p486, "", "format"), "102", rt.Eq) })
	})), rt.Ge) || !rt.Exists(ix.Children(c0, 71))) || !rt.Exists(ix.Children(c0, 72))) {
		*out = append(*out, rt.ValidationError{ID: "BR-29", Flag: "fatal", Message: "[BR-29]-If both Invoicing period start date (BT-73) and Invoicing period end date (BT-74) are given then the Invoicing period end date (BT-74) shall be later or equal to the Invoicing period start date (BT-73).", Location: d.Location(c0)})
	}
	// [BR-CO-19] (ram:StartDateTime) or (ram:EndDateTime)
	if !(rt.Exists(ix.Children(c0, 72)) || rt.Exists(ix.Children(c0, 71))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-19", Flag: "fatal", Message: "[BR-CO-19]-If Invoicing period (BG-14) is used, the Invoicing period start date (BT-73) or the Invoicing period end date (BT-74) shall be filled, or both.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableProductCharacteristic
func m16(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 73)
}

func r16(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FREXT-54-1] exists(ram:Description) or exists(ram:TypeCode)
	if !(rt.Exists(ix.Children(c0, 60)) || rt.Exists(ix.Children(c0, 9))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-54-1", Flag: "fatal", Message: "[BR-54-1]-Each Item attribute (BG-32) shall contain an Item attribute name (BT-160) or an Item attribute Code (EXT-FR-FE-159).", Location: d.Location(c0)})
	}
	// [BR-FREXT-54-2] (exists(ram:Value) and not(exists(ram:ValueMeasure))) or (not(exists(ram:Value)) and (exists(ram:ValueMeasure[@unitCode!=''])))
	if !((rt.Exists(ix.Children(c0, 74)) && !rt.Exists(ix.Children(c0, 75))) || (!rt.Exists(ix.Children(c0, 74)) && rt.Exists(rt.Filter(ix.Children(c0, 75), func(p487 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p487, "", "unitCode"), "", rt.Ne) })))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-54-2", Flag: "fatal", Message: "[BR-54-2]-Each Item attribute (BG-32) shall contain an Item attribute Value (BT-161) or an Item ValueQuantity (EXT-FR-FE-160) with @unitCode (EXT-FR-FE-161) and not both.", Location: d.Location(c0)})
	}
}

// contexte : //ram:PayeeTradeParty
func m17(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 76)
}

func r17(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-17] (ram:Name) and (not(ram:Name = ../../ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:Name) and not(ram:ID = ../../ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:ID) and not(ram:SpecifiedLegalOrganization/ram:ID = ../../ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID))
	if !(rt.Exists(ix.Children(c0, 54)) && ((!rt.AnyStr2(d.Strings(ix.Children(c0, 54)), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n488 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n488) }), func(n489 rt.Node) iter.Seq[rt.Node] { return ix.Children(n489, 52) }), func(n490 rt.Node) iter.Seq[rt.Node] { return ix.Children(n490, 53) }), func(n491 rt.Node) iter.Seq[rt.Node] { return ix.Children(n491, 54) })), rt.Eq) && !rt.AnyStr2(d.Strings(ix.Children(c0, 6)), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n492 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n492) }), func(n493 rt.Node) iter.Seq[rt.Node] { return ix.Children(n493, 52) }), func(n494 rt.Node) iter.Seq[rt.Node] { return ix.Children(n494, 53) }), func(n495 rt.Node) iter.Seq[rt.Node] { return ix.Children(n495, 6) })), rt.Eq)) && !rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 77), func(n496 rt.Node) iter.Seq[rt.Node] { return ix.Children(n496, 6) })), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n497 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n497) }), func(n498 rt.Node) iter.Seq[rt.Node] { return ix.Children(n498, 52) }), func(n499 rt.Node) iter.Seq[rt.Node] { return ix.Children(n499, 53) }), func(n500 rt.Node) iter.Seq[rt.Node] { return ix.Children(n500, 77) }), func(n501 rt.Node) iter.Seq[rt.Node] { return ix.Children(n501, 6) })), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-17", Flag: "fatal", Message: "[BR-17]-The Payee name (BT-59) shall be provided in the Invoice, if the Payee (BG-10) is different from the Seller (BG-4).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementPaymentMeans
func m18(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 8)
}

func r18(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-49] (ram:TypeCode)
	if !(rt.Exists(ix.Children(c0, 9))) {
		*out = append(*out, rt.ValidationError{ID: "BR-49", Flag: "fatal", Message: "[BR-49]-A Payment instruction (BG-16) shall specify the Payment means type code (BT-81).", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceReferencedDocument
func m19(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 78) && func() bool {
		p502, ok := d.Parent(node)
		return ok && ((ix.Code(p502) == 21) && func() bool {
			p503, ok := d.Parent(p502)
			return ok && ((ix.Code(p503) == 13) && func() bool {
				p504, ok := d.Parent(p503)
				return ok && ((ix.Code(p504) == 14) && func() bool { p505, ok := d.Parent(p504); return ok && (p505 == 0) }())
			}())
		}())
	}())
}

func r19(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-55] normalize-space(ram:IssuerAssignedID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 4))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-55", Flag: "fatal", Message: "[BR-55]-Each Preceding Invoice reference (BG-3) shall contain a Preceding Invoice reference (BT-25).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SellerTradeParty
func m20(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 53)
}

func r20(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-26] (ram:ID) or (ram:GlobalID) or (ram:SpecifiedLegalOrganization/ram:ID) or (ram:SpecifiedTaxRegistration/ram:ID[@schemeID='VA'])
	if !(((rt.Exists(ix.Children(c0, 6)) || rt.Exists(ix.Children(c0, 64))) || rt.Exists(rt.FlatMap(ix.Children(c0, 77), func(n506 rt.Node) iter.Seq[rt.Node] { return ix.Children(n506, 6) }))) || rt.Exists(rt.FlatMap(ix.Children(c0, 79), func(n507 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n507, 6), func(p508 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p508, "", "schemeID"), "VA", rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-26", Flag: "fatal", Message: "[BR-CO-26]-In order for the buyer to automatically identify a supplier, the Seller identifier (BT-29), the Seller legal registration identifier (BT-30) and/or the Seller VAT identifier (BT-31) shall be present.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SellerTaxRepresentativeTradeParty
func m21(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 80)
}

func r21(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-18] normalize-space(ram:Name) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 54))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-18", Flag: "fatal", Message: "[BR-18]-The Seller tax representative name (BT-62) shall be provided in the Invoice, if the Seller (BG-4) has a Seller tax representative party (BG-11).", Location: d.Location(c0)})
	}
	// [BR-19] (ram:PostalTradeAddress)
	if !(rt.Exists(ix.Children(c0, 16))) {
		*out = append(*out, rt.ValidationError{ID: "BR-19", Flag: "fatal", Message: "[BR-19]-The Seller tax representative postal address (BG-12) shall be provided in the Invoice, if the Seller (BG-4) has a Seller tax representative party (BG-11).", Location: d.Location(c0)})
	}
	// [BR-20] normalize-space(ram:PostalTradeAddress/ram:CountryID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 16), func(n509 rt.Node) iter.Seq[rt.Node] { return ix.Children(n509, 17) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-20", Flag: "fatal", Message: "[BR-20]-The Seller tax representative postal address (BG-12) shall contain a Tax representative country code (BT-69), if the Seller (BG-4) has a Seller tax representative party (BG-11).", Location: d.Location(c0)})
	}
	// [BR-56] normalize-space(ram:SpecifiedTaxRegistration/ram:ID[@schemeID='VA']) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 79), func(n510 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n510, 6), func(p511 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p511, "", "schemeID"), "VA", rt.Eq) })
	}))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-56", Flag: "fatal", Message: "[BR-56]-Each Seller tax representative party (BG-11) shall have a Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount[@currencyID=/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode]
func m22(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 34) && rt.AnyStr2(d.AttrSeq(node, "", "currencyID"), d.Strings(g.h78()), rt.Eq) && func() bool { p515, ok := d.Parent(node); return ok && (ix.Code(p515) == 28) }())
}

func r22(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-14] . = (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CalculatedAmount)*10*10)div 100)
	if !(rt.CmpNum(d.NodeDec(c0), rt.Div(rt.Round(rt.Mul(rt.Mul(d.SumNodes(g.h79()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-14", Flag: "fatal", Message: "[BR-CO-14]-Invoice total VAT amount (BT-110) = Σ VAT category tax amount (BT-117).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTaxRegistration/ram:ID[@schemeID='VA']
func m23(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "VA", rt.Eq) && func() bool { p520, ok := d.Parent(node); return ok && (ix.Code(p520) == 79) }())
}

func r23(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-09] contains(' 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH EL ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ', concat(' ', substring(.,1,2), ' '))
	if !(strings.Contains(" 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH EL ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ", (" " + rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(2)) + " "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-09", Flag: "fatal", Message: "[BR-CO-09]-The Seller VAT identifier (BT-31), the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) shall have a prefix in accordance with ISO code ISO 3166-1 alpha-2 by which the country of issue may be identified. Nevertheless, Greece may use the prefix ‘EL’.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='AE'][upper-case(ram:TypeCode) = 'VAT']
func m24(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "AE", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool { p521, ok := d.Parent(node); return ok && (ix.Code(p521) == 21) }())
}

func r24(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := xs:decimal(ram:RateApplicablePercent)
	v_rate := d.FirstDec(ix.Children(c0, 82))
	_ = v_rate
	// $exempReasonText := normalize-space(ram:ExemptionReason)
	v_exempReasonText := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 83)))
	_ = v_exempReasonText
	// $exempReasonCode := normalize-space(ram:ExemptionReasonCode)
	v_exempReasonCode := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 84)))
	_ = v_exempReasonCode
	// $basisAmount := xs:decimal(ram:BasisAmount)
	v_basisAmount := d.FirstDec(ix.Children(c0, 27))
	_ = v_basisAmount
	// $calculatedAmountBT131 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'AE' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n531 rt.Node) iter.Seq[rt.Node] { return ix.Children(n531, 13) }), func(n532 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n532, 36), func(p533 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p533, 37), func(n534 rt.Node) iter.Seq[rt.Node] { return ix.Children(n534, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p533, 37), func(n535 rt.Node) iter.Seq[rt.Node] { return ix.Children(n535, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n536 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n536, 39), func(p537 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p537, 61), func(n538 rt.Node) iter.Seq[rt.Node] { return ix.Children(n538, 24) })), "AE", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p537, 61), func(m539 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m539, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p537, 61), func(n540 rt.Node) iter.Seq[rt.Node] { return ix.Children(n540, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p537, 61), func(n541 rt.Node) iter.Seq[rt.Node] { return ix.Children(n541, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(n542 rt.Node) iter.Seq[rt.Node] { return ix.Children(n542, 40) }), func(m543 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m543, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131
	// $calculatedAmountBT131ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'AE' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate ]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n553 rt.Node) iter.Seq[rt.Node] { return ix.Children(n553, 13) }), func(n554 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n554, 36), func(p555 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p555, 37), func(n556 rt.Node) iter.Seq[rt.Node] { return ix.Children(n556, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p555, 37), func(n557 rt.Node) iter.Seq[rt.Node] { return ix.Children(n557, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n558 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n558, 39), func(p559 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p559, 61), func(n560 rt.Node) iter.Seq[rt.Node] { return ix.Children(n560, 24) })), "AE", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p559, 61), func(m561 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m561, 82)) }), v_rate, rt.Eq))
		})
	}), func(n562 rt.Node) iter.Seq[rt.Node] { return ix.Children(n562, 40) }), func(m563 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m563, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131ini
	// $allowancesAmountBT92 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='AE' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n571 rt.Node) iter.Seq[rt.Node] { return ix.Children(n571, 13) }), func(n572 rt.Node) iter.Seq[rt.Node] { return ix.Children(n572, 21) }), func(n573 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n573, 20), func(p574 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p574, 18), func(n575 rt.Node) iter.Seq[rt.Node] { return ix.Children(n575, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p574, 23), func(n576 rt.Node) iter.Seq[rt.Node] { return ix.Children(n576, 24) })), "AE", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p574, 23), func(m577 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m577, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p574, 23), func(n578 rt.Node) iter.Seq[rt.Node] { return ix.Children(n578, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p574, 23), func(n579 rt.Node) iter.Seq[rt.Node] { return ix.Children(n579, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m580 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m580, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92
	// $allowancesAmountBT92ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='AE' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n588 rt.Node) iter.Seq[rt.Node] { return ix.Children(n588, 13) }), func(n589 rt.Node) iter.Seq[rt.Node] { return ix.Children(n589, 21) }), func(n590 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n590, 20), func(p591 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p591, 18), func(n592 rt.Node) iter.Seq[rt.Node] { return ix.Children(n592, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p591, 23), func(n593 rt.Node) iter.Seq[rt.Node] { return ix.Children(n593, 24) })), "AE", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p591, 23), func(m594 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m594, 82)) }), v_rate, rt.Eq))
		})
	}), func(m595 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m595, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92ini
	// $chargesAmountBT99 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='AE' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n603 rt.Node) iter.Seq[rt.Node] { return ix.Children(n603, 13) }), func(n604 rt.Node) iter.Seq[rt.Node] { return ix.Children(n604, 21) }), func(n605 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n605, 20), func(p606 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p606, 18), func(n607 rt.Node) iter.Seq[rt.Node] { return ix.Children(n607, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p606, 23), func(n608 rt.Node) iter.Seq[rt.Node] { return ix.Children(n608, 24) })), "AE", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p606, 23), func(m609 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m609, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p606, 23), func(n610 rt.Node) iter.Seq[rt.Node] { return ix.Children(n610, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p606, 23), func(n611 rt.Node) iter.Seq[rt.Node] { return ix.Children(n611, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m612 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m612, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99
	// $chargesAmountBT99ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='AE' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n620 rt.Node) iter.Seq[rt.Node] { return ix.Children(n620, 13) }), func(n621 rt.Node) iter.Seq[rt.Node] { return ix.Children(n621, 21) }), func(n622 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n622, 20), func(p623 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p623, 18), func(n624 rt.Node) iter.Seq[rt.Node] { return ix.Children(n624, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p623, 23), func(n625 rt.Node) iter.Seq[rt.Node] { return ix.Children(n625, 24) })), "AE", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p623, 23), func(m626 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m626, 82)) }), v_rate, rt.Eq))
		})
	}), func(m627 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m627, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99ini
	// $nbLineItems := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'AE' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbLineItems := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n637 rt.Node) iter.Seq[rt.Node] { return ix.Children(n637, 13) }), func(n638 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n638, 36), func(p639 rt.Node) bool {
			return (((((!rt.Exists(rt.FlatMap(ix.Children(p639, 37), func(n640 rt.Node) iter.Seq[rt.Node] { return ix.Children(n640, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p639, 37), func(n641 rt.Node) iter.Seq[rt.Node] { return ix.Children(n641, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p639, 39), func(n642 rt.Node) iter.Seq[rt.Node] { return ix.Children(n642, 61) }), func(n643 rt.Node) iter.Seq[rt.Node] { return ix.Children(n643, 24) })), "AE", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p639, 39), func(n644 rt.Node) iter.Seq[rt.Node] { return ix.Children(n644, 61) }), func(m645 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m645, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p639, 39), func(n646 rt.Node) iter.Seq[rt.Node] { return ix.Children(n646, 61) }), func(n647 rt.Node) iter.Seq[rt.Node] { return ix.Children(n647, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p639, 39), func(n648 rt.Node) iter.Seq[rt.Node] { return ix.Children(n648, 61) }), func(n649 rt.Node) iter.Seq[rt.Node] { return ix.Children(n649, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbLineItems
	// $nbLineItemsini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'AE' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate]))
	v_nbLineItemsini := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n659 rt.Node) iter.Seq[rt.Node] { return ix.Children(n659, 13) }), func(n660 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n660, 36), func(p661 rt.Node) bool {
			return (((!rt.Exists(rt.FlatMap(ix.Children(p661, 37), func(n662 rt.Node) iter.Seq[rt.Node] { return ix.Children(n662, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p661, 37), func(n663 rt.Node) iter.Seq[rt.Node] { return ix.Children(n663, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p661, 39), func(n664 rt.Node) iter.Seq[rt.Node] { return ix.Children(n664, 61) }), func(n665 rt.Node) iter.Seq[rt.Node] { return ix.Children(n665, 24) })), "AE", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p661, 39), func(n666 rt.Node) iter.Seq[rt.Node] { return ix.Children(n666, 61) }), func(m667 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m667, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbLineItemsini
	// $nbAllowancesOrCharges := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='AE' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate  and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbAllowancesOrCharges := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n674 rt.Node) iter.Seq[rt.Node] { return ix.Children(n674, 13) }), func(n675 rt.Node) iter.Seq[rt.Node] { return ix.Children(n675, 21) }), func(n676 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n676, 20), func(p677 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p677, 23), func(n678 rt.Node) iter.Seq[rt.Node] { return ix.Children(n678, 24) })), "AE", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p677, 23), func(m679 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m679, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p677, 23), func(n680 rt.Node) iter.Seq[rt.Node] { return ix.Children(n680, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p677, 23), func(n681 rt.Node) iter.Seq[rt.Node] { return ix.Children(n681, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrCharges
	// $nbAllowancesOrChargesini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='AE' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nbAllowancesOrChargesini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n688 rt.Node) iter.Seq[rt.Node] { return ix.Children(n688, 13) }), func(n689 rt.Node) iter.Seq[rt.Node] { return ix.Children(n689, 21) }), func(n690 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n690, 20), func(p691 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p691, 23), func(n692 rt.Node) iter.Seq[rt.Node] { return ix.Children(n692, 24) })), "AE", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p691, 23), func(m693 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m693, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrChargesini
	// $logisticChargeAmount := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='AE' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmount := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n700 rt.Node) iter.Seq[rt.Node] { return ix.Children(n700, 13) }), func(n701 rt.Node) iter.Seq[rt.Node] { return ix.Children(n701, 21) }), func(n702 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n702, 43), func(p703 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p703, 85), func(n704 rt.Node) iter.Seq[rt.Node] { return ix.Children(n704, 24) })), "AE", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p703, 85), func(m705 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m705, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p703, 85), func(n706 rt.Node) iter.Seq[rt.Node] { return ix.Children(n706, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p703, 85), func(n707 rt.Node) iter.Seq[rt.Node] { return ix.Children(n707, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m708 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m708, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmount
	// $logisticChargeAmountini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='AE' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmountini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n715 rt.Node) iter.Seq[rt.Node] { return ix.Children(n715, 13) }), func(n716 rt.Node) iter.Seq[rt.Node] { return ix.Children(n716, 21) }), func(n717 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n717, 43), func(p718 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p718, 85), func(n719 rt.Node) iter.Seq[rt.Node] { return ix.Children(n719, 24) })), "AE", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p718, 85), func(m720 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m720, 82)) }), v_rate, rt.Eq))
		})
	}), func(m721 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m721, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmountini
	// $nblogisticCharge := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='AE' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nblogisticCharge := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n728 rt.Node) iter.Seq[rt.Node] { return ix.Children(n728, 13) }), func(n729 rt.Node) iter.Seq[rt.Node] { return ix.Children(n729, 21) }), func(n730 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n730, 43), func(p731 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p731, 85), func(n732 rt.Node) iter.Seq[rt.Node] { return ix.Children(n732, 24) })), "AE", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p731, 85), func(m733 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m733, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p731, 85), func(n734 rt.Node) iter.Seq[rt.Node] { return ix.Children(n734, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p731, 85), func(n735 rt.Node) iter.Seq[rt.Node] { return ix.Children(n735, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nblogisticCharge
	// $nblogisticChargeini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='AE' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nblogisticChargeini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n742 rt.Node) iter.Seq[rt.Node] { return ix.Children(n742, 13) }), func(n743 rt.Node) iter.Seq[rt.Node] { return ix.Children(n743, 21) }), func(n744 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n744, 43), func(p745 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p745, 85), func(n746 rt.Node) iter.Seq[rt.Node] { return ix.Children(n746, 24) })), "AE", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p745, 85), func(m747 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m747, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nblogisticChargeini
	// [BR-FXEXT-AE-08] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge)) or (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le) || rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-AE-08", Flag: "fatal", Message: "[BR-FXEXT-AE-08] - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “AE” (\"Reverse charge\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Reverse charge\" (AE), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified. or the same rule but also taking into account the exemption reasons in Text (BT-120) and Code (BT-121) in BG-23 and the exemption reasons on each line (BT-X-96 / BT-X-97), on Document level Allowances (BT-173 / BT-174) and on Document Level Charges (BT-175 / BT-176) and on Service logistic charges (BT-X-591 / BT-X-592). One of the two rules must be followed, bearing in mind that ultimately only the second one will have to be followed.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-AE-08ini] (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-AE-08ini", Flag: "warning", Message: "[BR-FXEXT-AE-08] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-AE-08ini] - Without Exemption reason EN16931_2017 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “AE” (\"Reverse charge\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Reverse charge\" (AE), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"\"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-AE-08rev] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-AE-08rev", Flag: "warning", Message: "[BR-FXEXT-AE-08rev] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, [BR-FXEXT-AE-08rev] - With Exemption reason EN16931_2026 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “AE” (\"Reverse charge\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Reverse charge\" (AE), and where applicable the VAT exemption reason and specification code (BT-195, BT-174 and BT-176 and BT-X-592) and the Exemption reason text (BT-194, BT-173 and BT-175 and BT-X-591) are identical with the VAT category VAT exemption reason and specification code (BT-121) and VAT exemption reason text (BT-120), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[. = 'AE'][upper-case(../ram:TypeCode) = 'VAT']
func m25(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && rt.CmpStr(d.StringValue(node), "AE", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(rt.FlatMap(d.ParentSeq(node), func(n748 rt.Node) iter.Seq[rt.Node] { return ix.Children(n748, 9) }))), "VAT", rt.Eq) && func() bool {
		p749, ok := d.Parent(node)
		return ok && ((ix.Code(p749) == 61) && func() bool {
			p750, ok := d.Parent(p749)
			return ok && ((ix.Code(p750) == 21) && func() bool { p751, ok := d.Parent(p750); return ok && (ix.Code(p751) == 13) }())
		}())
	}())
}

func r25(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n752 rt.Node) iter.Seq[rt.Node] { return ix.Children(n752, 81) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-09", Flag: "fatal", Message: "[BR-AE-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Reverse charge\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-AE-10] (../ram:ExemptionReason) or (../ram:ExemptionReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n753 rt.Node) iter.Seq[rt.Node] { return ix.Children(n753, 83) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n754 rt.Node) iter.Seq[rt.Node] { return ix.Children(n754, 84) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-10", Flag: "fatal", Message: "[BR-AE-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"Reverse charge\" shall have a VAT exemption reason code (BT-121), meaning \"Reverse charge\" or the VAT exemption reason text (BT-120) \"Reverse charge\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'AE'][upper-case(ram:TypeCode) = 'VAT']
func m26(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "AE", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p755, ok := d.Parent(node)
		return ok && ((ix.Code(p755) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p755, 18), func(n756 rt.Node) iter.Seq[rt.Node] { return ix.Children(n756, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r26(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-03] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:ID)
	if !((rt.Exists(g.h80()) || rt.Exists(g.h81())) && (rt.Exists(g.h82()) || rt.Exists(g.h83()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-03", Flag: "fatal", Message: "[BR-AE-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Reverse charge\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) and/or the Buyer legal registration identifier (BT-47).", Location: d.Location(c0)})
	}
	// [BR-AE-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-06", Flag: "fatal", Message: "[BR-AE-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Reverse charge\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'AE'][upper-case(ram:TypeCode) = 'VAT']
func m27(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "AE", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p768, ok := d.Parent(node)
		return ok && ((ix.Code(p768) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p768, 18), func(n769 rt.Node) iter.Seq[rt.Node] { return ix.Children(n769, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r27(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-04] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:ID)
	if !((rt.Exists(g.h84()) || rt.Exists(g.h85())) && (rt.Exists(g.h86()) || rt.Exists(g.h87()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-04", Flag: "fatal", Message: "[BR-AE-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Reverse charge\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) and/or the Buyer legal registration identifier (BT-47).", Location: d.Location(c0)})
	}
	// [BR-AE-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-07", Flag: "fatal", Message: "[BR-AE-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Reverse charge\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'AE'][upper-case(ram:TypeCode) = 'VAT']
func m28(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "AE", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p781, ok := d.Parent(node)
		return ok && ((ix.Code(p781) == 39) && func() bool {
			p782, ok := d.Parent(p781)
			return ok && ((ix.Code(p782) == 36) && func() bool { p783, ok := d.Parent(p782); return ok && (ix.Code(p783) == 13) }())
		}())
	}())
}

func r28(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-02] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:ID)
	if !((rt.Exists(g.h88()) || rt.Exists(g.h89())) && (rt.Exists(g.h90()) || rt.Exists(g.h91()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-02", Flag: "fatal", Message: "[BR-AE-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Reverse charge\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) and/or the Buyer legal registration identifier (BT-47).", Location: d.Location(c0)})
	}
	// [BR-AE-05] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-05", Flag: "fatal", Message: "[BR-AE-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Reverse charge\" the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='L'][upper-case(ram:TypeCode) = 'VAT']
func m29(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "L", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool { p795, ok := d.Parent(node); return ok && (ix.Code(p795) == 21) }())
}

func r29(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := xs:decimal(ram:RateApplicablePercent)
	v_rate := d.FirstDec(ix.Children(c0, 82))
	_ = v_rate
	// $exempReasonText := normalize-space(ram:ExemptionReason)
	v_exempReasonText := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 83)))
	_ = v_exempReasonText
	// $exempReasonCode := normalize-space(ram:ExemptionReasonCode)
	v_exempReasonCode := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 84)))
	_ = v_exempReasonCode
	// $basisAmount := xs:decimal(ram:BasisAmount)
	v_basisAmount := d.FirstDec(ix.Children(c0, 27))
	_ = v_basisAmount
	// $calculatedAmountBT131 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'L' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n805 rt.Node) iter.Seq[rt.Node] { return ix.Children(n805, 13) }), func(n806 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n806, 36), func(p807 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p807, 37), func(n808 rt.Node) iter.Seq[rt.Node] { return ix.Children(n808, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p807, 37), func(n809 rt.Node) iter.Seq[rt.Node] { return ix.Children(n809, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n810 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n810, 39), func(p811 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p811, 61), func(n812 rt.Node) iter.Seq[rt.Node] { return ix.Children(n812, 24) })), "L", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p811, 61), func(m813 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m813, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p811, 61), func(n814 rt.Node) iter.Seq[rt.Node] { return ix.Children(n814, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p811, 61), func(n815 rt.Node) iter.Seq[rt.Node] { return ix.Children(n815, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(n816 rt.Node) iter.Seq[rt.Node] { return ix.Children(n816, 40) }), func(m817 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m817, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131
	// $calculatedAmountBT131ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'L' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate ]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n827 rt.Node) iter.Seq[rt.Node] { return ix.Children(n827, 13) }), func(n828 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n828, 36), func(p829 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p829, 37), func(n830 rt.Node) iter.Seq[rt.Node] { return ix.Children(n830, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p829, 37), func(n831 rt.Node) iter.Seq[rt.Node] { return ix.Children(n831, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n832 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n832, 39), func(p833 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p833, 61), func(n834 rt.Node) iter.Seq[rt.Node] { return ix.Children(n834, 24) })), "L", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p833, 61), func(m835 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m835, 82)) }), v_rate, rt.Eq))
		})
	}), func(n836 rt.Node) iter.Seq[rt.Node] { return ix.Children(n836, 40) }), func(m837 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m837, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131ini
	// $allowancesAmountBT92 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='L' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n845 rt.Node) iter.Seq[rt.Node] { return ix.Children(n845, 13) }), func(n846 rt.Node) iter.Seq[rt.Node] { return ix.Children(n846, 21) }), func(n847 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n847, 20), func(p848 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p848, 18), func(n849 rt.Node) iter.Seq[rt.Node] { return ix.Children(n849, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p848, 23), func(n850 rt.Node) iter.Seq[rt.Node] { return ix.Children(n850, 24) })), "L", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p848, 23), func(m851 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m851, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p848, 23), func(n852 rt.Node) iter.Seq[rt.Node] { return ix.Children(n852, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p848, 23), func(n853 rt.Node) iter.Seq[rt.Node] { return ix.Children(n853, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m854 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m854, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92
	// $allowancesAmountBT92ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='L' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n862 rt.Node) iter.Seq[rt.Node] { return ix.Children(n862, 13) }), func(n863 rt.Node) iter.Seq[rt.Node] { return ix.Children(n863, 21) }), func(n864 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n864, 20), func(p865 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p865, 18), func(n866 rt.Node) iter.Seq[rt.Node] { return ix.Children(n866, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p865, 23), func(n867 rt.Node) iter.Seq[rt.Node] { return ix.Children(n867, 24) })), "L", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p865, 23), func(m868 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m868, 82)) }), v_rate, rt.Eq))
		})
	}), func(m869 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m869, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92ini
	// $chargesAmountBT99 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='L' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n877 rt.Node) iter.Seq[rt.Node] { return ix.Children(n877, 13) }), func(n878 rt.Node) iter.Seq[rt.Node] { return ix.Children(n878, 21) }), func(n879 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n879, 20), func(p880 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p880, 18), func(n881 rt.Node) iter.Seq[rt.Node] { return ix.Children(n881, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p880, 23), func(n882 rt.Node) iter.Seq[rt.Node] { return ix.Children(n882, 24) })), "L", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p880, 23), func(m883 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m883, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p880, 23), func(n884 rt.Node) iter.Seq[rt.Node] { return ix.Children(n884, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p880, 23), func(n885 rt.Node) iter.Seq[rt.Node] { return ix.Children(n885, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m886 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m886, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99
	// $chargesAmountBT99ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='L' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n894 rt.Node) iter.Seq[rt.Node] { return ix.Children(n894, 13) }), func(n895 rt.Node) iter.Seq[rt.Node] { return ix.Children(n895, 21) }), func(n896 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n896, 20), func(p897 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p897, 18), func(n898 rt.Node) iter.Seq[rt.Node] { return ix.Children(n898, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p897, 23), func(n899 rt.Node) iter.Seq[rt.Node] { return ix.Children(n899, 24) })), "L", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p897, 23), func(m900 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m900, 82)) }), v_rate, rt.Eq))
		})
	}), func(m901 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m901, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99ini
	// $nbLineItems := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'L' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbLineItems := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n911 rt.Node) iter.Seq[rt.Node] { return ix.Children(n911, 13) }), func(n912 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n912, 36), func(p913 rt.Node) bool {
			return (((((!rt.Exists(rt.FlatMap(ix.Children(p913, 37), func(n914 rt.Node) iter.Seq[rt.Node] { return ix.Children(n914, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p913, 37), func(n915 rt.Node) iter.Seq[rt.Node] { return ix.Children(n915, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p913, 39), func(n916 rt.Node) iter.Seq[rt.Node] { return ix.Children(n916, 61) }), func(n917 rt.Node) iter.Seq[rt.Node] { return ix.Children(n917, 24) })), "L", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p913, 39), func(n918 rt.Node) iter.Seq[rt.Node] { return ix.Children(n918, 61) }), func(m919 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m919, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p913, 39), func(n920 rt.Node) iter.Seq[rt.Node] { return ix.Children(n920, 61) }), func(n921 rt.Node) iter.Seq[rt.Node] { return ix.Children(n921, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p913, 39), func(n922 rt.Node) iter.Seq[rt.Node] { return ix.Children(n922, 61) }), func(n923 rt.Node) iter.Seq[rt.Node] { return ix.Children(n923, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbLineItems
	// $nbLineItemsini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'L' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate]))
	v_nbLineItemsini := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n933 rt.Node) iter.Seq[rt.Node] { return ix.Children(n933, 13) }), func(n934 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n934, 36), func(p935 rt.Node) bool {
			return (((!rt.Exists(rt.FlatMap(ix.Children(p935, 37), func(n936 rt.Node) iter.Seq[rt.Node] { return ix.Children(n936, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p935, 37), func(n937 rt.Node) iter.Seq[rt.Node] { return ix.Children(n937, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p935, 39), func(n938 rt.Node) iter.Seq[rt.Node] { return ix.Children(n938, 61) }), func(n939 rt.Node) iter.Seq[rt.Node] { return ix.Children(n939, 24) })), "L", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p935, 39), func(n940 rt.Node) iter.Seq[rt.Node] { return ix.Children(n940, 61) }), func(m941 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m941, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbLineItemsini
	// $nbAllowancesOrCharges := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='L' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate  and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbAllowancesOrCharges := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n948 rt.Node) iter.Seq[rt.Node] { return ix.Children(n948, 13) }), func(n949 rt.Node) iter.Seq[rt.Node] { return ix.Children(n949, 21) }), func(n950 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n950, 20), func(p951 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p951, 23), func(n952 rt.Node) iter.Seq[rt.Node] { return ix.Children(n952, 24) })), "L", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p951, 23), func(m953 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m953, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p951, 23), func(n954 rt.Node) iter.Seq[rt.Node] { return ix.Children(n954, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p951, 23), func(n955 rt.Node) iter.Seq[rt.Node] { return ix.Children(n955, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrCharges
	// $nbAllowancesOrChargesini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='L' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nbAllowancesOrChargesini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n962 rt.Node) iter.Seq[rt.Node] { return ix.Children(n962, 13) }), func(n963 rt.Node) iter.Seq[rt.Node] { return ix.Children(n963, 21) }), func(n964 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n964, 20), func(p965 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p965, 23), func(n966 rt.Node) iter.Seq[rt.Node] { return ix.Children(n966, 24) })), "L", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p965, 23), func(m967 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m967, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrChargesini
	// $logisticChargeAmount := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='L' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmount := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n974 rt.Node) iter.Seq[rt.Node] { return ix.Children(n974, 13) }), func(n975 rt.Node) iter.Seq[rt.Node] { return ix.Children(n975, 21) }), func(n976 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n976, 43), func(p977 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p977, 85), func(n978 rt.Node) iter.Seq[rt.Node] { return ix.Children(n978, 24) })), "L", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p977, 85), func(m979 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m979, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p977, 85), func(n980 rt.Node) iter.Seq[rt.Node] { return ix.Children(n980, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p977, 85), func(n981 rt.Node) iter.Seq[rt.Node] { return ix.Children(n981, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m982 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m982, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmount
	// $logisticChargeAmountini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='L' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmountini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n989 rt.Node) iter.Seq[rt.Node] { return ix.Children(n989, 13) }), func(n990 rt.Node) iter.Seq[rt.Node] { return ix.Children(n990, 21) }), func(n991 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n991, 43), func(p992 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p992, 85), func(n993 rt.Node) iter.Seq[rt.Node] { return ix.Children(n993, 24) })), "L", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p992, 85), func(m994 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m994, 82)) }), v_rate, rt.Eq))
		})
	}), func(m995 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m995, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmountini
	// $nblogisticCharge := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='L' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nblogisticCharge := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1002 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1002, 13) }), func(n1003 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1003, 21) }), func(n1004 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1004, 43), func(p1005 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1005, 85), func(n1006 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1006, 24) })), "L", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1005, 85), func(m1007 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1007, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1005, 85), func(n1008 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1008, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1005, 85), func(n1009 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1009, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nblogisticCharge
	// $nblogisticChargeini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='L' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nblogisticChargeini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1016 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1016, 13) }), func(n1017 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1017, 21) }), func(n1018 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1018, 43), func(p1019 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1019, 85), func(n1020 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1020, 24) })), "L", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1019, 85), func(m1021 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1021, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nblogisticChargeini
	// $vATAmountBT117 := xs:decimal(ram:CalculatedAmount)
	v_vATAmountBT117 := d.FirstDec(ix.Children(c0, 81))
	_ = v_vATAmountBT117
	// $calculatedBT117 := xs:decimal(round($basisAmount * $rate div 100 * 100) div 100)
	v_calculatedBT117 := rt.Div(rt.Round(rt.Mul(rt.Div(rt.Mul(v_basisAmount, v_rate), rt.DecInt(100)), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedBT117
	// [BR-FXEXT-AF-08] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge)) or (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le) || rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-AF-08", Flag: "fatal", Message: "[BR-FXEXT-AF-08] - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-AF-08] - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “L” (\"Canary Islands tax\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Canary Islands tax\" (L), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified. or the same rule but also taking into account the exemption reasons in Text (BT-120) and Code (BT-121) in BG-23 and the exemption reasons on each line (BT-X-96 / BT-X-97), on Document level Allowances (BT-173 / BT-174) and on Document Level Charges (BT-175 / BT-176) and on Service logistic charges (BT-X-591 / BT-X-592). One of the two rules must be followed, bearing in mind that ultimately only the second one will have to be followed.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-AF-08ini] (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-AF-08ini", Flag: "warning", Message: "[BR-FXEXT-AF-08ini] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-AF-08ini] - Without Exemption reason EN16931_2017 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “L” (\"Canary Islands tax\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Canary Islands tax\" (L), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-AF-08rev] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-AF-08rev", Flag: "warning", Message: "[BR-FXEXT-AF-08rev] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, [BR-FXEXT-AF-08rev] - With Exemption reason EN16931_2026 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “L” (\"Canary Islands tax\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Canary Islands tax\" (L), and where applicable the VAT exemption reason and specification code (BT-195, BT-174 and BT-176 and BT-X-592) and the Exemption reason text (BT-194, BT-173 and BT-175 and BT-X-591) are identical with the VAT category VAT exemption reason and specification code (BT-121) and VAT exemption reason text (BT-120), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'L'][upper-case(ram:TypeCode) = 'VAT']
func m30(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "L", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1022, ok := d.Parent(node)
		return ok && ((ix.Code(p1022) == 21) && func() bool { p1023, ok := d.Parent(p1022); return ok && (ix.Code(p1023) == 13) }())
	}())
}

func r30(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AF-09] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-09", Flag: "fatal", Message: "[BR-AF-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"IGIC\" shall equal the VAT category taxable amount (BT-116) multiplied by the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'L'][upper-case(ram:TypeCode) = 'VAT']
func m31(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "L", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1024, ok := d.Parent(node)
		return ok && ((ix.Code(p1024) == 39) && func() bool {
			p1025, ok := d.Parent(p1024)
			return ok && ((ix.Code(p1025) == 36) && func() bool { p1026, ok := d.Parent(p1025); return ok && (ix.Code(p1026) == 13) }())
		}())
	}())
}

func r31(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AF-02] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h92()) || rt.Exists(g.h93())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-02", Flag: "fatal", Message: "[BR-AF-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"IGIC\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AF-05] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-05", Flag: "fatal", Message: "[BR-AF-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"IGIC\" the invoiced item VAT rate (BT-152) shall be greater than 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'L'][upper-case(ram:TypeCode) = 'VAT']
func m32(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "L", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1039, ok := d.Parent(node)
		return ok && ((ix.Code(p1039) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1039, 18), func(n1040 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1040, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r32(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AF-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h94()) || rt.Exists(g.h95())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-03", Flag: "fatal", Message: "[BR-AF-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IGIC\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AF-06] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-06", Flag: "fatal", Message: "[BR-AF-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IGIC\" the Document level allowance VAT rate (BT-96) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'L'][upper-case(ram:TypeCode) = 'VAT']
func m33(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "L", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1053, ok := d.Parent(node)
		return ok && ((ix.Code(p1053) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1053, 18), func(n1054 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1054, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r33(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AF-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h96()) || rt.Exists(g.h97())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-04", Flag: "fatal", Message: "[BR-AF-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IGIC\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AF-07] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-07", Flag: "fatal", Message: "[BR-AF-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IGIC\" the Document level charge VAT rate (BT-103) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='M'][upper-case(ram:TypeCode) = 'VAT']
func m34(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "M", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool { p1067, ok := d.Parent(node); return ok && (ix.Code(p1067) == 21) }())
}

func r34(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := xs:decimal(ram:RateApplicablePercent)
	v_rate := d.FirstDec(ix.Children(c0, 82))
	_ = v_rate
	// $exempReasonText := normalize-space(ram:ExemptionReason)
	v_exempReasonText := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 83)))
	_ = v_exempReasonText
	// $exempReasonCode := normalize-space(ram:ExemptionReasonCode)
	v_exempReasonCode := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 84)))
	_ = v_exempReasonCode
	// $basisAmount := xs:decimal(ram:BasisAmount)
	v_basisAmount := d.FirstDec(ix.Children(c0, 27))
	_ = v_basisAmount
	// $calculatedAmountBT131 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'M' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1077 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1077, 13) }), func(n1078 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1078, 36), func(p1079 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p1079, 37), func(n1080 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1080, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1079, 37), func(n1081 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1081, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n1082 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1082, 39), func(p1083 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1083, 61), func(n1084 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1084, 24) })), "M", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1083, 61), func(m1085 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1085, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1083, 61), func(n1086 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1086, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1083, 61), func(n1087 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1087, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(n1088 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1088, 40) }), func(m1089 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1089, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131
	// $calculatedAmountBT131ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'M' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate ]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1099 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1099, 13) }), func(n1100 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1100, 36), func(p1101 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p1101, 37), func(n1102 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1102, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1101, 37), func(n1103 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1103, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n1104 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1104, 39), func(p1105 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1105, 61), func(n1106 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1106, 24) })), "M", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1105, 61), func(m1107 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1107, 82)) }), v_rate, rt.Eq))
		})
	}), func(n1108 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1108, 40) }), func(m1109 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1109, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131ini
	// $allowancesAmountBT92 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='M' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1117 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1117, 13) }), func(n1118 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1118, 21) }), func(n1119 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1119, 20), func(p1120 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1120, 18), func(n1121 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1121, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1120, 23), func(n1122 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1122, 24) })), "M", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1120, 23), func(m1123 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1123, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1120, 23), func(n1124 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1124, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1120, 23), func(n1125 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1125, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m1126 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1126, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92
	// $allowancesAmountBT92ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='M' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1134 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1134, 13) }), func(n1135 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1135, 21) }), func(n1136 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1136, 20), func(p1137 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1137, 18), func(n1138 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1138, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1137, 23), func(n1139 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1139, 24) })), "M", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1137, 23), func(m1140 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1140, 82)) }), v_rate, rt.Eq))
		})
	}), func(m1141 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1141, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92ini
	// $chargesAmountBT99 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='M' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1149 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1149, 13) }), func(n1150 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1150, 21) }), func(n1151 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1151, 20), func(p1152 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1152, 18), func(n1153 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1153, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1152, 23), func(n1154 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1154, 24) })), "M", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1152, 23), func(m1155 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1155, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1152, 23), func(n1156 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1156, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1152, 23), func(n1157 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1157, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m1158 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1158, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99
	// $chargesAmountBT99ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='M' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1166 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1166, 13) }), func(n1167 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1167, 21) }), func(n1168 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1168, 20), func(p1169 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1169, 18), func(n1170 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1170, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1169, 23), func(n1171 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1171, 24) })), "M", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1169, 23), func(m1172 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1172, 82)) }), v_rate, rt.Eq))
		})
	}), func(m1173 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1173, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99ini
	// $nbLineItems := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'M' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbLineItems := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1183 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1183, 13) }), func(n1184 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1184, 36), func(p1185 rt.Node) bool {
			return (((((!rt.Exists(rt.FlatMap(ix.Children(p1185, 37), func(n1186 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1186, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1185, 37), func(n1187 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1187, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p1185, 39), func(n1188 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1188, 61) }), func(n1189 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1189, 24) })), "M", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1185, 39), func(n1190 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1190, 61) }), func(m1191 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1191, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p1185, 39), func(n1192 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1192, 61) }), func(n1193 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1193, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p1185, 39), func(n1194 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1194, 61) }), func(n1195 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1195, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbLineItems
	// $nbLineItemsini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'M' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate]))
	v_nbLineItemsini := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1205 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1205, 13) }), func(n1206 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1206, 36), func(p1207 rt.Node) bool {
			return (((!rt.Exists(rt.FlatMap(ix.Children(p1207, 37), func(n1208 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1208, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1207, 37), func(n1209 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1209, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p1207, 39), func(n1210 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1210, 61) }), func(n1211 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1211, 24) })), "M", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1207, 39), func(n1212 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1212, 61) }), func(m1213 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1213, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbLineItemsini
	// $nbAllowancesOrCharges := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='M' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate  and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbAllowancesOrCharges := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1220 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1220, 13) }), func(n1221 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1221, 21) }), func(n1222 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1222, 20), func(p1223 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1223, 23), func(n1224 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1224, 24) })), "M", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1223, 23), func(m1225 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1225, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1223, 23), func(n1226 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1226, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1223, 23), func(n1227 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1227, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrCharges
	// $nbAllowancesOrChargesini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='M' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nbAllowancesOrChargesini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1234 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1234, 13) }), func(n1235 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1235, 21) }), func(n1236 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1236, 20), func(p1237 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1237, 23), func(n1238 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1238, 24) })), "M", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1237, 23), func(m1239 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1239, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrChargesini
	// $logisticChargeAmount := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='M' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmount := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1246 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1246, 13) }), func(n1247 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1247, 21) }), func(n1248 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1248, 43), func(p1249 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1249, 85), func(n1250 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1250, 24) })), "M", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1249, 85), func(m1251 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1251, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1249, 85), func(n1252 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1252, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1249, 85), func(n1253 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1253, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m1254 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1254, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmount
	// $logisticChargeAmountini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='M' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmountini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1261 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1261, 13) }), func(n1262 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1262, 21) }), func(n1263 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1263, 43), func(p1264 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1264, 85), func(n1265 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1265, 24) })), "M", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1264, 85), func(m1266 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1266, 82)) }), v_rate, rt.Eq))
		})
	}), func(m1267 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1267, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmountini
	// $nblogisticCharge := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='M' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nblogisticCharge := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1274 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1274, 13) }), func(n1275 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1275, 21) }), func(n1276 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1276, 43), func(p1277 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1277, 85), func(n1278 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1278, 24) })), "M", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1277, 85), func(m1279 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1279, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1277, 85), func(n1280 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1280, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1277, 85), func(n1281 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1281, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nblogisticCharge
	// $nblogisticChargeini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='M' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nblogisticChargeini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1288 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1288, 13) }), func(n1289 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1289, 21) }), func(n1290 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1290, 43), func(p1291 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1291, 85), func(n1292 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1292, 24) })), "M", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1291, 85), func(m1293 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1293, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nblogisticChargeini
	// $vATAmountBT117 := xs:decimal(ram:CalculatedAmount)
	v_vATAmountBT117 := d.FirstDec(ix.Children(c0, 81))
	_ = v_vATAmountBT117
	// $calculatedBT117 := xs:decimal(round($basisAmount * $rate div 100 * 100) div 100)
	v_calculatedBT117 := rt.Div(rt.Round(rt.Mul(rt.Div(rt.Mul(v_basisAmount, v_rate), rt.DecInt(100)), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedBT117
	// [BR-FXEXT-AG-08] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge)) or (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le) || rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-AG-08", Flag: "fatal", Message: "[BR-FXEXT-AG-08] - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-AG-08] - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “M” (\"Ceuta and Mellita tax\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Ceuta and Mellita tax\" (M), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified. or the same rule but also taking into account the exemption reasons in Text (BT-120) and Code (BT-121) in BG-23 and the exemption reasons on each line (BT-X-96 / BT-X-97), on Document level Allowances (BT-173 / BT-174) and on Document Level Charges (BT-175 / BT-176) and on Service logistic charges (BT-X-591 / BT-X-592). One of the two rules must be followed, bearing in mind that ultimately only the second one will have to be followed.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-AG-08ini] (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-AG-08ini", Flag: "warning", Message: "[BR-FXEXT-AG-08ini] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-AG-08ini] - Without Exemption reason EN16931_2017 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “L” (\"Canary Islands tax\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Ceuta and Mellita tax\" (M), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-AG-08rev] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-AG-08rev", Flag: "warning", Message: "[BR-FXEXT-AG-08rev] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, [BR-FXEXT-AG-08rev] - With Exemption reason EN16931_2026 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “M” (\"Canary Islands tax\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Canary Islands tax\" (M), and where applicable the VAT exemption reason and specification code (BT-195, BT-174 and BT-176 and BT-X-592) and the Exemption reason text (BT-194, BT-173 and BT-175 and BT-X-591) are identical with the VAT category VAT exemption reason and specification code (BT-121) and VAT exemption reason text (BT-120), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'M'][upper-case(ram:TypeCode) = 'VAT']
func m35(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "M", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1294, ok := d.Parent(node)
		return ok && ((ix.Code(p1294) == 21) && func() bool { p1295, ok := d.Parent(p1294); return ok && (ix.Code(p1295) == 13) }())
	}())
}

func r35(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AG-09] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-09", Flag: "fatal", Message: "[BR-AG-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"IPSI\" shall equal the VAT category taxable amount (BT-116) multiplied by the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'M'][upper-case(ram:TypeCode) = 'VAT']
func m36(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "M", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1296, ok := d.Parent(node)
		return ok && ((ix.Code(p1296) == 39) && func() bool {
			p1297, ok := d.Parent(p1296)
			return ok && ((ix.Code(p1297) == 36) && func() bool { p1298, ok := d.Parent(p1297); return ok && (ix.Code(p1298) == 13) }())
		}())
	}())
}

func r36(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AG-02] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h98()) || rt.Exists(g.h99())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-02", Flag: "fatal", Message: "[BR-AG-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"IPSI\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AG-05] ram:RateApplicablePercent >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-05", Flag: "fatal", Message: "[BR-AG-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"IPSI\" the Invoiced item VAT rate (BT-152) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'M'][upper-case(ram:TypeCode) = 'VAT']
func m37(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "M", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1311, ok := d.Parent(node)
		return ok && ((ix.Code(p1311) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1311, 18), func(n1312 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1312, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r37(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AG-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h100()) || rt.Exists(g.h101())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-03", Flag: "fatal", Message: "[BR-AG-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IPSI\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AG-06] ram:RateApplicablePercent >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-06", Flag: "fatal", Message: "[BR-AG-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IPSI\" the Document level allowance VAT rate (BT-96) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'M'][upper-case(ram:TypeCode) = 'VAT']
func m38(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "M", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1325, ok := d.Parent(node)
		return ok && ((ix.Code(p1325) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1325, 18), func(n1326 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1326, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r38(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AG-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h102()) || rt.Exists(g.h103())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-04", Flag: "fatal", Message: "[BR-AG-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IPSI\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AG-07] ram:RateApplicablePercent >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-07", Flag: "fatal", Message: "[BR-AG-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IPSI\" the Document level charge VAT rate (BT-103) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='E'][upper-case(ram:TypeCode) = 'VAT']
func m39(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "E", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool { p1339, ok := d.Parent(node); return ok && (ix.Code(p1339) == 21) }())
}

func r39(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := xs:decimal(ram:RateApplicablePercent)
	v_rate := d.FirstDec(ix.Children(c0, 82))
	_ = v_rate
	// $exempReasonText := normalize-space(ram:ExemptionReason)
	v_exempReasonText := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 83)))
	_ = v_exempReasonText
	// $exempReasonCode := normalize-space(ram:ExemptionReasonCode)
	v_exempReasonCode := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 84)))
	_ = v_exempReasonCode
	// $basisAmount := xs:decimal(ram:BasisAmount)
	v_basisAmount := d.FirstDec(ix.Children(c0, 27))
	_ = v_basisAmount
	// $calculatedAmountBT131 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'E' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1349 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1349, 13) }), func(n1350 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1350, 36), func(p1351 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p1351, 37), func(n1352 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1352, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1351, 37), func(n1353 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1353, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n1354 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1354, 39), func(p1355 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1355, 61), func(n1356 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1356, 24) })), "E", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1355, 61), func(m1357 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1357, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1355, 61), func(n1358 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1358, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1355, 61), func(n1359 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1359, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(n1360 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1360, 40) }), func(m1361 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1361, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131
	// $calculatedAmountBT131ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'E' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate ]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1371 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1371, 13) }), func(n1372 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1372, 36), func(p1373 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p1373, 37), func(n1374 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1374, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1373, 37), func(n1375 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1375, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n1376 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1376, 39), func(p1377 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1377, 61), func(n1378 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1378, 24) })), "E", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1377, 61), func(m1379 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1379, 82)) }), v_rate, rt.Eq))
		})
	}), func(n1380 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1380, 40) }), func(m1381 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1381, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131ini
	// $allowancesAmountBT92 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='E' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1389 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1389, 13) }), func(n1390 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1390, 21) }), func(n1391 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1391, 20), func(p1392 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1392, 18), func(n1393 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1393, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1392, 23), func(n1394 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1394, 24) })), "E", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1392, 23), func(m1395 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1395, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1392, 23), func(n1396 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1396, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1392, 23), func(n1397 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1397, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m1398 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1398, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92
	// $allowancesAmountBT92ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='E' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1406 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1406, 13) }), func(n1407 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1407, 21) }), func(n1408 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1408, 20), func(p1409 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1409, 18), func(n1410 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1410, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1409, 23), func(n1411 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1411, 24) })), "E", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1409, 23), func(m1412 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1412, 82)) }), v_rate, rt.Eq))
		})
	}), func(m1413 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1413, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92ini
	// $chargesAmountBT99 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='E' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1421 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1421, 13) }), func(n1422 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1422, 21) }), func(n1423 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1423, 20), func(p1424 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1424, 18), func(n1425 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1425, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1424, 23), func(n1426 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1426, 24) })), "E", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1424, 23), func(m1427 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1427, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1424, 23), func(n1428 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1428, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1424, 23), func(n1429 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1429, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m1430 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1430, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99
	// $chargesAmountBT99ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='E' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1438 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1438, 13) }), func(n1439 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1439, 21) }), func(n1440 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1440, 20), func(p1441 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1441, 18), func(n1442 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1442, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1441, 23), func(n1443 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1443, 24) })), "E", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1441, 23), func(m1444 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1444, 82)) }), v_rate, rt.Eq))
		})
	}), func(m1445 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1445, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99ini
	// $nbLineItems := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'E' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbLineItems := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1455 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1455, 13) }), func(n1456 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1456, 36), func(p1457 rt.Node) bool {
			return (((((!rt.Exists(rt.FlatMap(ix.Children(p1457, 37), func(n1458 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1458, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1457, 37), func(n1459 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1459, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p1457, 39), func(n1460 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1460, 61) }), func(n1461 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1461, 24) })), "E", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1457, 39), func(n1462 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1462, 61) }), func(m1463 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1463, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p1457, 39), func(n1464 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1464, 61) }), func(n1465 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1465, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p1457, 39), func(n1466 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1466, 61) }), func(n1467 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1467, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbLineItems
	// $nbLineItemsini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'E' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate]))
	v_nbLineItemsini := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1477 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1477, 13) }), func(n1478 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1478, 36), func(p1479 rt.Node) bool {
			return (((!rt.Exists(rt.FlatMap(ix.Children(p1479, 37), func(n1480 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1480, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1479, 37), func(n1481 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1481, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p1479, 39), func(n1482 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1482, 61) }), func(n1483 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1483, 24) })), "E", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1479, 39), func(n1484 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1484, 61) }), func(m1485 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1485, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbLineItemsini
	// $nbAllowancesOrCharges := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='E' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate  and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbAllowancesOrCharges := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1492 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1492, 13) }), func(n1493 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1493, 21) }), func(n1494 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1494, 20), func(p1495 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1495, 23), func(n1496 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1496, 24) })), "E", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1495, 23), func(m1497 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1497, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1495, 23), func(n1498 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1498, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1495, 23), func(n1499 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1499, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrCharges
	// $nbAllowancesOrChargesini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='E' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nbAllowancesOrChargesini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1506 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1506, 13) }), func(n1507 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1507, 21) }), func(n1508 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1508, 20), func(p1509 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1509, 23), func(n1510 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1510, 24) })), "E", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1509, 23), func(m1511 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1511, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrChargesini
	// $logisticChargeAmount := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='E' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmount := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1518 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1518, 13) }), func(n1519 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1519, 21) }), func(n1520 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1520, 43), func(p1521 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1521, 85), func(n1522 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1522, 24) })), "E", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1521, 85), func(m1523 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1523, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1521, 85), func(n1524 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1524, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1521, 85), func(n1525 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1525, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m1526 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1526, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmount
	// $logisticChargeAmountini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='E' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmountini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1533 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1533, 13) }), func(n1534 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1534, 21) }), func(n1535 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1535, 43), func(p1536 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1536, 85), func(n1537 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1537, 24) })), "E", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1536, 85), func(m1538 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1538, 82)) }), v_rate, rt.Eq))
		})
	}), func(m1539 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1539, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmountini
	// $nblogisticCharge := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='E' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nblogisticCharge := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1546 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1546, 13) }), func(n1547 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1547, 21) }), func(n1548 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1548, 43), func(p1549 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1549, 85), func(n1550 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1550, 24) })), "E", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1549, 85), func(m1551 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1551, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1549, 85), func(n1552 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1552, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1549, 85), func(n1553 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1553, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nblogisticCharge
	// $nblogisticChargeini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='E' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nblogisticChargeini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1560 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1560, 13) }), func(n1561 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1561, 21) }), func(n1562 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1562, 43), func(p1563 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1563, 85), func(n1564 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1564, 24) })), "E", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1563, 85), func(m1565 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1565, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nblogisticChargeini
	// [BR-FXEXT-E-08] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge)) or (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le) || rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-E-08", Flag: "fatal", Message: "[BR-FXEXT-E-08] - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-E-08] - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “E” (\"Exempt from VAT\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Exempt from VAT\" (E), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"\"DETAIL\" or is not specified. or the same rule but also taking into account the exemption reasons in Text (BT-120) and Code (BT-121) in BG-23 and the exemption reasons on each line (BT-X-96 / BT-X-97), on Document level Allowances (BT-173 / BT-174) and on Document Level Charges (BT-175 / BT-176) and on Service logistic charges (BT-X-591 / BT-X-592). One of the two rules must be followed, bearing in mind that ultimately only the second one will have to be followed.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-E-08ini] (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-E-08ini", Flag: "warning", Message: "[BR-FXEXT-E-08ini] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-E-08ini] - Without Exemption reason EN16931_2017 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “E” (\"Exempt from VAT\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Exempt from VAT\" (E), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-E-08rev] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-E-08rev", Flag: "warning", Message: "[BR-FXEXT-E-08rev] - warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, [BR-FXEXT-E-08rev] - With Exemption reason EN16931_2026 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “E” (\"Exempt from VAT\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Exempt from VAT\" (E), and where applicable the VAT exemption reason and specification code (BT-195, BT-174 and BT-176 and BT-X-592) and the Exemption reason text (BT-194, BT-173 and BT-175 and BT-X-591) are identical with the VAT category VAT exemption reason and specification code (BT-121) and VAT exemption reason text (BT-120), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[. = 'E'][upper-case(../ram:TypeCode) = 'VAT']
func m40(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && rt.CmpStr(d.StringValue(node), "E", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(rt.FlatMap(d.ParentSeq(node), func(n1566 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1566, 9) }))), "VAT", rt.Eq) && func() bool {
		p1567, ok := d.Parent(node)
		return ok && ((ix.Code(p1567) == 61) && func() bool {
			p1568, ok := d.Parent(p1567)
			return ok && ((ix.Code(p1568) == 21) && func() bool { p1569, ok := d.Parent(p1568); return ok && (ix.Code(p1569) == 13) }())
		}())
	}())
}

func r40(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n1570 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1570, 81) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-09", Flag: "fatal", Message: "[BR-E-09]-The VAT category tax amount (BT-117) In a VAT breakdown (BG-23) where the VAT category code (BT-118) equals \"Exempt from VAT\" shall equal 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-E-10] (../ram:ExemptionReason) or (../ram:ExemptionReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n1571 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1571, 83) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n1572 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1572, 84) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-10", Flag: "fatal", Message: "[BR-E-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"Exempt from VAT\" shall have a VAT exemption reason code (BT-121) or a VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'E'][upper-case(ram:TypeCode) = 'VAT']
func m41(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "E", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1573, ok := d.Parent(node)
		return ok && ((ix.Code(p1573) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1573, 18), func(n1574 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1574, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r41(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h104()) || rt.Exists(g.h105())) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-03", Flag: "fatal", Message: "[BR-E-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Exempt from VAT\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-E-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-06", Flag: "fatal", Message: "[BR-E-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Exempt from VAT\", the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'E'][upper-case(ram:TypeCode) = 'VAT']
func m42(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "E", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1587, ok := d.Parent(node)
		return ok && ((ix.Code(p1587) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1587, 18), func(n1588 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1588, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r42(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h106()) || rt.Exists(g.h107())) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-04", Flag: "fatal", Message: "[BR-E-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Exempt from VAT\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-E-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-07", Flag: "fatal", Message: "[BR-E-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Exempt from VAT\", the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'E'][upper-case(ram:TypeCode) = 'VAT']
func m43(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "E", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1601, ok := d.Parent(node)
		return ok && ((ix.Code(p1601) == 39) && func() bool {
			p1602, ok := d.Parent(p1601)
			return ok && ((ix.Code(p1602) == 36) && func() bool { p1603, ok := d.Parent(p1602); return ok && (ix.Code(p1603) == 13) }())
		}())
	}())
}

func r43(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-02] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h108()) || rt.Exists(g.h109())) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-02", Flag: "fatal", Message: "[BR-E-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Exempt from VAT\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-E-05] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-05", Flag: "fatal", Message: "[BR-E-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Exempt from VAT\", the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='G'][upper-case(ram:TypeCode) = 'VAT']
func m44(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "G", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool { p1616, ok := d.Parent(node); return ok && (ix.Code(p1616) == 21) }())
}

func r44(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := xs:decimal(ram:RateApplicablePercent)
	v_rate := d.FirstDec(ix.Children(c0, 82))
	_ = v_rate
	// $exempReasonText := normalize-space(ram:ExemptionReason)
	v_exempReasonText := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 83)))
	_ = v_exempReasonText
	// $exempReasonCode := normalize-space(ram:ExemptionReasonCode)
	v_exempReasonCode := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 84)))
	_ = v_exempReasonCode
	// $basisAmount := xs:decimal(ram:BasisAmount)
	v_basisAmount := d.FirstDec(ix.Children(c0, 27))
	_ = v_basisAmount
	// $calculatedAmountBT131 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'G' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1626 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1626, 13) }), func(n1627 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1627, 36), func(p1628 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p1628, 37), func(n1629 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1629, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1628, 37), func(n1630 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1630, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n1631 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1631, 39), func(p1632 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1632, 61), func(n1633 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1633, 24) })), "G", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1632, 61), func(m1634 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1634, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1632, 61), func(n1635 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1635, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1632, 61), func(n1636 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1636, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(n1637 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1637, 40) }), func(m1638 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1638, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131
	// $calculatedAmountBT131ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'G' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate ]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1648 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1648, 13) }), func(n1649 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1649, 36), func(p1650 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p1650, 37), func(n1651 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1651, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1650, 37), func(n1652 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1652, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n1653 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1653, 39), func(p1654 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1654, 61), func(n1655 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1655, 24) })), "G", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1654, 61), func(m1656 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1656, 82)) }), v_rate, rt.Eq))
		})
	}), func(n1657 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1657, 40) }), func(m1658 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1658, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131ini
	// $allowancesAmountBT92 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='G' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1666 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1666, 13) }), func(n1667 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1667, 21) }), func(n1668 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1668, 20), func(p1669 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1669, 18), func(n1670 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1670, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1669, 23), func(n1671 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1671, 24) })), "G", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1669, 23), func(m1672 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1672, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1669, 23), func(n1673 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1673, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1669, 23), func(n1674 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1674, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m1675 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1675, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92
	// $allowancesAmountBT92ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='G' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1683 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1683, 13) }), func(n1684 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1684, 21) }), func(n1685 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1685, 20), func(p1686 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1686, 18), func(n1687 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1687, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1686, 23), func(n1688 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1688, 24) })), "G", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1686, 23), func(m1689 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1689, 82)) }), v_rate, rt.Eq))
		})
	}), func(m1690 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1690, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92ini
	// $chargesAmountBT99 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='G' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1698 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1698, 13) }), func(n1699 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1699, 21) }), func(n1700 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1700, 20), func(p1701 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1701, 18), func(n1702 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1702, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1701, 23), func(n1703 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1703, 24) })), "G", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1701, 23), func(m1704 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1704, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1701, 23), func(n1705 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1705, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1701, 23), func(n1706 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1706, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m1707 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1707, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99
	// $chargesAmountBT99ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='G' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1715 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1715, 13) }), func(n1716 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1716, 21) }), func(n1717 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1717, 20), func(p1718 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1718, 18), func(n1719 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1719, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1718, 23), func(n1720 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1720, 24) })), "G", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1718, 23), func(m1721 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1721, 82)) }), v_rate, rt.Eq))
		})
	}), func(m1722 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1722, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99ini
	// $nbLineItems := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'G' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbLineItems := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1732 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1732, 13) }), func(n1733 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1733, 36), func(p1734 rt.Node) bool {
			return (((((!rt.Exists(rt.FlatMap(ix.Children(p1734, 37), func(n1735 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1735, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1734, 37), func(n1736 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1736, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p1734, 39), func(n1737 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1737, 61) }), func(n1738 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1738, 24) })), "G", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1734, 39), func(n1739 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1739, 61) }), func(m1740 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1740, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p1734, 39), func(n1741 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1741, 61) }), func(n1742 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1742, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p1734, 39), func(n1743 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1743, 61) }), func(n1744 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1744, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbLineItems
	// $nbLineItemsini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'G' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate]))
	v_nbLineItemsini := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1754 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1754, 13) }), func(n1755 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1755, 36), func(p1756 rt.Node) bool {
			return (((!rt.Exists(rt.FlatMap(ix.Children(p1756, 37), func(n1757 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1757, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1756, 37), func(n1758 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1758, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p1756, 39), func(n1759 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1759, 61) }), func(n1760 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1760, 24) })), "G", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1756, 39), func(n1761 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1761, 61) }), func(m1762 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1762, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbLineItemsini
	// $nbAllowancesOrCharges := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='G' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate  and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbAllowancesOrCharges := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1769 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1769, 13) }), func(n1770 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1770, 21) }), func(n1771 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1771, 20), func(p1772 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1772, 23), func(n1773 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1773, 24) })), "G", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1772, 23), func(m1774 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1774, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1772, 23), func(n1775 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1775, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1772, 23), func(n1776 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1776, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrCharges
	// $nbAllowancesOrChargesini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='G' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nbAllowancesOrChargesini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1783 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1783, 13) }), func(n1784 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1784, 21) }), func(n1785 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1785, 20), func(p1786 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1786, 23), func(n1787 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1787, 24) })), "G", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1786, 23), func(m1788 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1788, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrChargesini
	// $logisticChargeAmount := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='G' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmount := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1795 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1795, 13) }), func(n1796 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1796, 21) }), func(n1797 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1797, 43), func(p1798 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1798, 85), func(n1799 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1799, 24) })), "G", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1798, 85), func(m1800 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1800, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1798, 85), func(n1801 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1801, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1798, 85), func(n1802 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1802, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m1803 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1803, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmount
	// $logisticChargeAmountini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='G' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmountini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1810 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1810, 13) }), func(n1811 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1811, 21) }), func(n1812 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1812, 43), func(p1813 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1813, 85), func(n1814 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1814, 24) })), "G", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1813, 85), func(m1815 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1815, 82)) }), v_rate, rt.Eq))
		})
	}), func(m1816 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1816, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmountini
	// $nblogisticCharge := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='G' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nblogisticCharge := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1823 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1823, 13) }), func(n1824 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1824, 21) }), func(n1825 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1825, 43), func(p1826 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1826, 85), func(n1827 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1827, 24) })), "G", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1826, 85), func(m1828 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1828, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1826, 85), func(n1829 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1829, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1826, 85), func(n1830 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1830, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nblogisticCharge
	// $nblogisticChargeini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='G' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nblogisticChargeini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1837 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1837, 13) }), func(n1838 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1838, 21) }), func(n1839 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1839, 43), func(p1840 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1840, 85), func(n1841 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1841, 24) })), "G", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1840, 85), func(m1842 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1842, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nblogisticChargeini
	// [BR-FXEXT-G-08] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge)) or (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le) || rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-G-08", Flag: "fatal", Message: "[BR-FXEXT-G-08] - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-G-08] - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “G” (\"Export outside the EU\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Export outside the EU\" (G), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified. or the same rule but also taking into account the exemption reasons in Text (BT-120) and Code (BT-121) in BG-23 and the exemption reasons on each line (BT-X-96 / BT-X-97), on Document level Allowances (BT-173 / BT-174) and on Document Level Charges (BT-175 / BT-176) and on Service logistic charges (BT-X-591 / BT-X-592). One of the two rules must be followed, bearing in mind that ultimately only the second one will have to be followed.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-G-08ini] (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-G-08ini", Flag: "warning", Message: "[BR-FXEXT-G-08ini] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-G-08ini] - Without Exemption reason EN16931_2017 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “G” (\"Export outside the EU\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Export outside the EU\" (G), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-G-08rev] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-G-08rev", Flag: "warning", Message: "[BR-FXEXT-G-08rev] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, [BR-FXEXT-G-08rev] - With Exemption reason EN16931_2026 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “G” (\"Export outside the EU\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Export outside the EU\" (G), and where applicable the VAT exemption reason and specification code (BT-195, BT-174 and BT-176 and BT-X-592) and the Exemption reason text (BT-194, BT-173 and BT-175 and BT-X-591) are identical with the VAT category VAT exemption reason and specification code (BT-121) and VAT exemption reason text (BT-120), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[. = 'G'][upper-case(../ram:TypeCode) = 'VAT']
func m45(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && rt.CmpStr(d.StringValue(node), "G", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(rt.FlatMap(d.ParentSeq(node), func(n1843 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1843, 9) }))), "VAT", rt.Eq) && func() bool {
		p1844, ok := d.Parent(node)
		return ok && ((ix.Code(p1844) == 61) && func() bool {
			p1845, ok := d.Parent(p1844)
			return ok && ((ix.Code(p1845) == 21) && func() bool { p1846, ok := d.Parent(p1845); return ok && (ix.Code(p1846) == 13) }())
		}())
	}())
}

func r45(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n1847 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1847, 81) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-09", Flag: "fatal", Message: "[BR-G-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Export outside the EU\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-G-10] (../ram:ExemptionReason) or (../ram:ExemptionReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n1848 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1848, 83) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n1849 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1849, 84) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-10", Flag: "fatal", Message: "[BR-G-10]-A VAT Breakdown (BG-23) with the VAT Category code (BT-118) \"Export outside the EU\" shall have a VAT exemption reason code (BT-121), meaning \"Export outside the EU\" or the VAT exemption reason text (BT-120) \"Export outside the EU\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'G'][upper-case(ram:TypeCode) = 'VAT']
func m46(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "G", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1850, ok := d.Parent(node)
		return ok && ((ix.Code(p1850) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1850, 18), func(n1851 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1851, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r46(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-03] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !(rt.Exists(g.h110()) || rt.Exists(g.h111())) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-03", Flag: "fatal", Message: "[BR-G-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Export outside the EU\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-G-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-06", Flag: "fatal", Message: "[BR-G-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Export outside the EU\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'G'][upper-case(ram:TypeCode) = 'VAT']
func m47(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "G", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1858, ok := d.Parent(node)
		return ok && ((ix.Code(p1858) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1858, 18), func(n1859 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1859, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r47(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-04] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !(rt.Exists(g.h112()) || rt.Exists(g.h113())) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-04", Flag: "fatal", Message: "[BR-G-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Export outside the EU\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-G-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-07", Flag: "fatal", Message: "[BR-G-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Export outside the EU\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'G'][upper-case(ram:TypeCode) = 'VAT']
func m48(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "G", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1866, ok := d.Parent(node)
		return ok && ((ix.Code(p1866) == 39) && func() bool {
			p1867, ok := d.Parent(p1866)
			return ok && ((ix.Code(p1867) == 36) && func() bool { p1868, ok := d.Parent(p1867); return ok && (ix.Code(p1868) == 13) }())
		}())
	}())
}

func r48(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-02] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !(rt.Exists(g.h114()) || rt.Exists(g.h115())) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-02", Flag: "fatal", Message: "[BR-G-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Export outside the EU\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-G-05] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-05", Flag: "fatal", Message: "[BR-G-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Export outside the EU\" the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='K'][upper-case(ram:TypeCode) = 'VAT']
func m49(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "K", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool { p1875, ok := d.Parent(node); return ok && (ix.Code(p1875) == 21) }())
}

func r49(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := xs:decimal(ram:RateApplicablePercent)
	v_rate := d.FirstDec(ix.Children(c0, 82))
	_ = v_rate
	// $exempReasonText := normalize-space(ram:ExemptionReason)
	v_exempReasonText := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 83)))
	_ = v_exempReasonText
	// $exempReasonCode := normalize-space(ram:ExemptionReasonCode)
	v_exempReasonCode := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 84)))
	_ = v_exempReasonCode
	// $basisAmount := xs:decimal(ram:BasisAmount)
	v_basisAmount := d.FirstDec(ix.Children(c0, 27))
	_ = v_basisAmount
	// $calculatedAmountBT131 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'K' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1885 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1885, 13) }), func(n1886 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1886, 36), func(p1887 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p1887, 37), func(n1888 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1888, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1887, 37), func(n1889 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1889, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n1890 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1890, 39), func(p1891 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1891, 61), func(n1892 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1892, 24) })), "K", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1891, 61), func(m1893 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1893, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1891, 61), func(n1894 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1894, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1891, 61), func(n1895 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1895, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(n1896 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1896, 40) }), func(m1897 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1897, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131
	// $calculatedAmountBT131ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'K' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate ]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1907 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1907, 13) }), func(n1908 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1908, 36), func(p1909 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p1909, 37), func(n1910 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1910, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1909, 37), func(n1911 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1911, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n1912 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1912, 39), func(p1913 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1913, 61), func(n1914 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1914, 24) })), "K", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p1913, 61), func(m1915 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1915, 82)) }), v_rate, rt.Eq))
		})
	}), func(n1916 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1916, 40) }), func(m1917 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1917, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131ini
	// $allowancesAmountBT92 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='K' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1925 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1925, 13) }), func(n1926 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1926, 21) }), func(n1927 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1927, 20), func(p1928 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1928, 18), func(n1929 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1929, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1928, 23), func(n1930 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1930, 24) })), "K", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1928, 23), func(m1931 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1931, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1928, 23), func(n1932 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1932, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1928, 23), func(n1933 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1933, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m1934 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1934, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92
	// $allowancesAmountBT92ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='K' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1942 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1942, 13) }), func(n1943 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1943, 21) }), func(n1944 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1944, 20), func(p1945 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1945, 18), func(n1946 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1946, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1945, 23), func(n1947 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1947, 24) })), "K", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1945, 23), func(m1948 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1948, 82)) }), v_rate, rt.Eq))
		})
	}), func(m1949 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1949, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92ini
	// $chargesAmountBT99 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='K' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1957 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1957, 13) }), func(n1958 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1958, 21) }), func(n1959 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1959, 20), func(p1960 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1960, 18), func(n1961 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1961, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1960, 23), func(n1962 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1962, 24) })), "K", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1960, 23), func(m1963 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1963, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1960, 23), func(n1964 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1964, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p1960, 23), func(n1965 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1965, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m1966 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1966, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99
	// $chargesAmountBT99ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='K' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1974 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1974, 13) }), func(n1975 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1975, 21) }), func(n1976 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1976, 20), func(p1977 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1977, 18), func(n1978 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1978, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1977, 23), func(n1979 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1979, 24) })), "K", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1977, 23), func(m1980 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1980, 82)) }), v_rate, rt.Eq))
		})
	}), func(m1981 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1981, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99ini
	// $nbLineItems := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'K' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbLineItems := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1991 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1991, 13) }), func(n1992 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1992, 36), func(p1993 rt.Node) bool {
			return (((((!rt.Exists(rt.FlatMap(ix.Children(p1993, 37), func(n1994 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1994, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1993, 37), func(n1995 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1995, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p1993, 39), func(n1996 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1996, 61) }), func(n1997 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1997, 24) })), "K", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1993, 39), func(n1998 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1998, 61) }), func(m1999 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1999, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p1993, 39), func(n2000 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2000, 61) }), func(n2001 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2001, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p1993, 39), func(n2002 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2002, 61) }), func(n2003 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2003, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbLineItems
	// $nbLineItemsini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'K' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate]))
	v_nbLineItemsini := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2013 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2013, 13) }), func(n2014 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2014, 36), func(p2015 rt.Node) bool {
			return (((!rt.Exists(rt.FlatMap(ix.Children(p2015, 37), func(n2016 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2016, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2015, 37), func(n2017 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2017, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p2015, 39), func(n2018 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2018, 61) }), func(n2019 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2019, 24) })), "K", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p2015, 39), func(n2020 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2020, 61) }), func(m2021 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2021, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbLineItemsini
	// $nbAllowancesOrCharges := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='K' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate  and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbAllowancesOrCharges := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2028 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2028, 13) }), func(n2029 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2029, 21) }), func(n2030 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2030, 20), func(p2031 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2031, 23), func(n2032 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2032, 24) })), "K", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2031, 23), func(m2033 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2033, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2031, 23), func(n2034 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2034, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2031, 23), func(n2035 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2035, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrCharges
	// $nbAllowancesOrChargesini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='K' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nbAllowancesOrChargesini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2042 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2042, 13) }), func(n2043 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2043, 21) }), func(n2044 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2044, 20), func(p2045 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2045, 23), func(n2046 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2046, 24) })), "K", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2045, 23), func(m2047 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2047, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrChargesini
	// $logisticChargeAmount := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='K' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmount := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2054 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2054, 13) }), func(n2055 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2055, 21) }), func(n2056 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2056, 43), func(p2057 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2057, 85), func(n2058 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2058, 24) })), "K", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2057, 85), func(m2059 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2059, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2057, 85), func(n2060 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2060, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2057, 85), func(n2061 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2061, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m2062 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2062, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmount
	// $logisticChargeAmountini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='K' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmountini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2069 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2069, 13) }), func(n2070 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2070, 21) }), func(n2071 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2071, 43), func(p2072 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2072, 85), func(n2073 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2073, 24) })), "K", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2072, 85), func(m2074 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2074, 82)) }), v_rate, rt.Eq))
		})
	}), func(m2075 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2075, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmountini
	// $nblogisticCharge := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='K' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nblogisticCharge := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2082 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2082, 13) }), func(n2083 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2083, 21) }), func(n2084 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2084, 43), func(p2085 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2085, 85), func(n2086 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2086, 24) })), "K", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2085, 85), func(m2087 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2087, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2085, 85), func(n2088 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2088, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2085, 85), func(n2089 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2089, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nblogisticCharge
	// $nblogisticChargeini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='K' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nblogisticChargeini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2096 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2096, 13) }), func(n2097 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2097, 21) }), func(n2098 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2098, 43), func(p2099 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2099, 85), func(n2100 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2100, 24) })), "K", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2099, 85), func(m2101 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2101, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nblogisticChargeini
	// [BR-FXEXT-IC-08] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge)) or (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le) || rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-IC-08", Flag: "fatal", Message: "[BR-FXEXT-IC-08] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-IC-08] - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “K” (\"Intra-community supply\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Intra-community supply\" (K), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified. or the same rule but also taking into account the exemption reasons in Text (BT-120) and Code (BT-121) in BG-23 and the exemption reasons on each line (BT-X-96 / BT-X-97), on Document level Allowances (BT-173 / BT-174) and on Document Level Charges (BT-175 / BT-176) and on Service logistic charges (BT-X-591 / BT-X-592). One of the two rules must be followed, bearing in mind that ultimately only the second one will have to be followed.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-IC-08ini] (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-IC-08ini", Flag: "warning", Message: "[BR-FXEXT-IC-08ini] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-IC-08ini] - Without Exemption reason EN16931_2017 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “K” (\"Intra-community supply\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Intra-community supply\" (K), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-IC-08rev] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-IC-08rev", Flag: "warning", Message: "[BR-FXEXT-IC-08rev] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, [BR-FXEXT-IC-08rev] - With Exemption reason EN16931_2026 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “K” (\"Intra-community supply\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Intra-community supply\" (K), and where applicable the VAT exemption reason and specification code (BT-195, BT-174 and BT-176 and BT-X-592) and the Exemption reason text (BT-194, BT-173 and BT-175 and BT-X-591) are identical with the VAT category VAT exemption reason and specification code (BT-121) and VAT exemption reason text (BT-120), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[.= 'K'][upper-case(../ram:TypeCode) = 'VAT']
func m50(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && rt.CmpStr(d.StringValue(node), "K", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(rt.FlatMap(d.ParentSeq(node), func(n2102 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2102, 9) }))), "VAT", rt.Eq) && func() bool {
		p2103, ok := d.Parent(node)
		return ok && ((ix.Code(p2103) == 61) && func() bool {
			p2104, ok := d.Parent(p2103)
			return ok && ((ix.Code(p2104) == 21) && func() bool { p2105, ok := d.Parent(p2104); return ok && (ix.Code(p2105) == 13) }())
		}())
	}())
}

func r50(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n2106 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2106, 81) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-09", Flag: "fatal", Message: "[BR-IC-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-IC-10] (../ram:ExemptionReason) or (../ram:ExemptionReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n2107 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2107, 83) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n2108 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2108, 84) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-10", Flag: "fatal", Message: "[BR-IC-10]-A VAT Breakdown (BG-23) with the VAT Category code (BT-118) \"Intra-community supply\" shall have a VAT exemption reason code (BT-121), meaning \"Intra-community supply\" or the VAT exemption reason text (BT-120) \"Intra-community supply\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
	// [BR-IC-11] (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ActualDeliverySupplyChainEvent/ram:OccurrenceDateTime/udt:DateTimeString) or (../../ram:BillingSpecifiedPeriod/ram:StartDateTime) or (../../ram:BillingSpecifiedPeriod/ram:EndDateTime)
	if !((rt.Exists(g.h116()) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n2114 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n2114) }), func(n2115 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2115, 70) }), func(n2116 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2116, 72) }))) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n2117 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n2117) }), func(n2118 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2118, 70) }), func(n2119 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2119, 71) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-11", Flag: "fatal", Message: "[BR-IC-11]-In an Invoice with a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" the Actual delivery date (BT-72) or the Invoicing period (BG-14) shall not be blank.", Location: d.Location(c0)})
	}
	// [BR-IC-12] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty/ram:PostalTradeAddress/ram:CountryID
	if !(rt.Exists(g.h117())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-12", Flag: "fatal", Message: "[BR-IC-12]-In an Invoice with a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" the Deliver to country code (BT-80) shall not be blank.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'K'][upper-case(ram:TypeCode) = 'VAT']
func m51(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "K", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p2125, ok := d.Parent(node)
		return ok && ((ix.Code(p2125) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2125, 18), func(n2126 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2126, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r51(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-03] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and //ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !((rt.Exists(g.h118()) || rt.Exists(g.h119())) && rt.Exists(g.h120())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-03", Flag: "fatal", Message: "[BR-IC-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Intra-community supply\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-IC-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-06", Flag: "fatal", Message: "[BR-IC-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Intra-community supply\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'K'][upper-case(ram:TypeCode) = 'VAT']
func m52(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "K", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p2136, ok := d.Parent(node)
		return ok && ((ix.Code(p2136) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2136, 18), func(n2137 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2137, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r52(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-04] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and //ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !((rt.Exists(g.h121()) || rt.Exists(g.h122())) && rt.Exists(g.h123())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-04", Flag: "fatal", Message: "[BR-IC-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Intra-community supply\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-IC-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-07", Flag: "fatal", Message: "[BR-IC-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Intra-community supply\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'K'][upper-case(ram:TypeCode) = 'VAT']
func m53(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "K", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p2147, ok := d.Parent(node)
		return ok && ((ix.Code(p2147) == 39) && func() bool {
			p2148, ok := d.Parent(p2147)
			return ok && ((ix.Code(p2148) == 36) && func() bool { p2149, ok := d.Parent(p2148); return ok && (ix.Code(p2149) == 13) }())
		}())
	}())
}

func r53(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-02] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and //ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !((rt.Exists(g.h124()) || rt.Exists(g.h125())) && rt.Exists(g.h126())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-02", Flag: "fatal", Message: "[BR-IC-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Intra-community supply\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-IC-05] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-05", Flag: "fatal", Message: "[BR-IC-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Intracommunity supply\" the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='O'][upper-case(ram:TypeCode) = 'VAT']
func m54(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "O", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool { p2159, ok := d.Parent(node); return ok && (ix.Code(p2159) == 21) }())
}

func r54(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $exempReasonText := normalize-space(ram:ExemptionReason)
	v_exempReasonText := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 83)))
	_ = v_exempReasonText
	// $exempReasonCode := normalize-space(ram:ExemptionReasonCode)
	v_exempReasonCode := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 84)))
	_ = v_exempReasonCode
	// $basisAmount := xs:decimal(ram:BasisAmount)
	v_basisAmount := d.FirstDec(ix.Children(c0, 27))
	_ = v_basisAmount
	// $calculatedAmountBT131 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'O' and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2169 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2169, 13) }), func(n2170 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2170, 36), func(p2171 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p2171, 37), func(n2172 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2172, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2171, 37), func(n2173 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2173, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n2174 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2174, 39), func(p2175 rt.Node) bool {
			return ((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2175, 61), func(n2176 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2176, 24) })), "O", rt.Eq) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2175, 61), func(n2177 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2177, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2175, 61), func(n2178 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2178, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(n2179 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2179, 40) }), func(m2180 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2180, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131
	// $calculatedAmountBT131ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'O']/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(g.h127()), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131ini
	// $allowancesAmountBT92 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='O' and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2198 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2198, 13) }), func(n2199 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2199, 21) }), func(n2200 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2200, 20), func(p2201 rt.Node) bool {
			return (((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2201, 18), func(n2202 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2202, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2201, 23), func(n2203 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2203, 24) })), "O", rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2201, 23), func(n2204 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2204, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2201, 23), func(n2205 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2205, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m2206 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2206, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92
	// $allowancesAmountBT92ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='O']/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(g.h128()), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92ini
	// $chargesAmountBT99 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='O' and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2221 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2221, 13) }), func(n2222 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2222, 21) }), func(n2223 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2223, 20), func(p2224 rt.Node) bool {
			return (((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2224, 18), func(n2225 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2225, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2224, 23), func(n2226 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2226, 24) })), "O", rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2224, 23), func(n2227 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2227, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2224, 23), func(n2228 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2228, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m2229 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2229, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99
	// $chargesAmountBT99ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='O']/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(g.h129()), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99ini
	// $nbLineItems := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'O' and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbLineItems := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2246 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2246, 13) }), func(n2247 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2247, 36), func(p2248 rt.Node) bool {
			return ((((!rt.Exists(rt.FlatMap(ix.Children(p2248, 37), func(n2249 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2249, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2248, 37), func(n2250 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2250, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p2248, 39), func(n2251 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2251, 61) }), func(n2252 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2252, 24) })), "O", rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p2248, 39), func(n2253 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2253, 61) }), func(n2254 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2254, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p2248, 39), func(n2255 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2255, 61) }), func(n2256 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2256, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbLineItems
	// $nbLineItemsini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'O']))
	v_nbLineItemsini := rt.Count(g.h130())
	_ = v_nbLineItemsini
	// $nbAllowancesOrCharges := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='O' and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbAllowancesOrCharges := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2270 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2270, 13) }), func(n2271 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2271, 21) }), func(n2272 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2272, 20), func(p2273 rt.Node) bool {
			return ((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2273, 23), func(n2274 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2274, 24) })), "O", rt.Eq) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2273, 23), func(n2275 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2275, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2273, 23), func(n2276 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2276, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrCharges
	// $nbAllowancesOrChargesini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='O']))
	v_nbAllowancesOrChargesini := rt.Count(g.h131())
	_ = v_nbAllowancesOrChargesini
	// $logisticChargeAmount := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='O' and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmount := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2288 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2288, 13) }), func(n2289 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2289, 21) }), func(n2290 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2290, 43), func(p2291 rt.Node) bool {
			return ((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2291, 85), func(n2292 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2292, 24) })), "O", rt.Eq) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2291, 85), func(n2293 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2293, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2291, 85), func(n2294 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2294, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m2295 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2295, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmount
	// $logisticChargeAmountini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='O']/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmountini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(g.h132()), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmountini
	// $nblogisticCharge := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='O' and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nblogisticCharge := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2308 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2308, 13) }), func(n2309 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2309, 21) }), func(n2310 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2310, 43), func(p2311 rt.Node) bool {
			return ((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2311, 85), func(n2312 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2312, 24) })), "O", rt.Eq) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2311, 85), func(n2313 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2313, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2311, 85), func(n2314 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2314, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nblogisticCharge
	// $nblogisticChargeini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='O']))
	v_nblogisticChargeini := rt.Count(g.h133())
	_ = v_nblogisticChargeini
	// [BR-FXEXT-O-08] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge)) or (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le) || rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-O-08", Flag: "fatal", Message: "[BR-FXEXT-O-08] - Code : {ram:CategoryCode}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-O-08] - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “O” (\"Not subject to VAT\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Not subject to VAT\" (O), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified. or the same rule but also taking into account the exemption reasons in Text (BT-120) and Code (BT-121) in BG-23 and the exemption reasons on each line (BT-X-96 / BT-X-97), on Document level Allowances (BT-173 / BT-174) and on Document Level Charges (BT-175 / BT-176) and on Service logistic charges (BT-X-591 / BT-X-592). One of the two rules must be followed, bearing in mind that ultimately only the second one will have to be followed.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-O-08ini] (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-O-08ini", Flag: "warning", Message: "[BR-FXEXT-O-08ini] warning - Code : {ram:CategoryCode}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-O-08ini] - Without Exemption reason EN16931_2017 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “O” (\"Not subject to VAT\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Not subject to VAT\" (O), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-O-08rev] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-O-08rev", Flag: "warning", Message: "[BR-FXEXT-O-08rev] warning - Code : {ram:CategoryCode}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, [BR-FXEXT-O-08rev] - With Exemption reason EN16931_2026 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “O” (\"Not subject to VAT\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Not subject to VAT\" (O), and where applicable the VAT exemption reason and specification code (BT-195, BT-174 and BT-176 and BT-X-592) and the Exemption reason text (BT-194, BT-173 and BT-175 and BT-X-591) are identical with the VAT category VAT exemption reason and specification code (BT-121) and VAT exemption reason text (BT-120), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'O'][upper-case(ram:TypeCode) = 'VAT']
func m55(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "O", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p2320, ok := d.Parent(node)
		return ok && ((ix.Code(p2320) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2320, 18), func(n2321 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2321, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r55(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-06] not(ram:RateApplicablePercent)
	if !(!rt.Exists(ix.Children(c0, 82))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-06", Flag: "fatal", Message: "[BR-O-06]-A Document level allowance (BG-20) where VAT category code (BT-95) is \"Not subject to VAT\" shall not contain a Document level allowance VAT rate (BT-96).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'O'][upper-case(ram:TypeCode) = 'VAT']
func m56(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "O", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p2322, ok := d.Parent(node)
		return ok && ((ix.Code(p2322) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2322, 18), func(n2323 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2323, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r56(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-07] not(ram:RateApplicablePercent)
	if !(!rt.Exists(ix.Children(c0, 82))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-07", Flag: "fatal", Message: "[BR-O-07]-A Document level charge (BG-21) where the VAT category code (BT-102) is \"Not subject to VAT\" shall not contain a Document level charge VAT rate (BT-103).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'O'][upper-case(ram:TypeCode) = 'VAT']
func m57(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "O", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p2324, ok := d.Parent(node)
		return ok && ((ix.Code(p2324) == 39) && func() bool {
			p2325, ok := d.Parent(p2324)
			return ok && ((ix.Code(p2325) == 36) && func() bool { p2326, ok := d.Parent(p2325); return ok && (ix.Code(p2326) == 13) }())
		}())
	}())
}

func r57(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-05] not(ram:RateApplicablePercent)
	if !(!rt.Exists(ix.Children(c0, 82))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-05", Flag: "fatal", Message: "[BR-O-05]-An Invoice line (BG-25) where the VAT category code (BT-151) is \"Not subject to VAT\" shall not contain an Invoiced item VAT rate (BT-152).", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='S'][upper-case(ram:TypeCode) = 'VAT']
func m58(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "S", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool { p2327, ok := d.Parent(node); return ok && (ix.Code(p2327) == 21) }())
}

func r58(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := xs:decimal(ram:RateApplicablePercent)
	v_rate := d.FirstDec(ix.Children(c0, 82))
	_ = v_rate
	// $exempReasonText := normalize-space(ram:ExemptionReason)
	v_exempReasonText := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 83)))
	_ = v_exempReasonText
	// $exempReasonCode := normalize-space(ram:ExemptionReasonCode)
	v_exempReasonCode := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 84)))
	_ = v_exempReasonCode
	// $basisAmount := xs:decimal(ram:BasisAmount)
	v_basisAmount := d.FirstDec(ix.Children(c0, 27))
	_ = v_basisAmount
	// $calculatedAmountBT131 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'S' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2337 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2337, 13) }), func(n2338 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2338, 36), func(p2339 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p2339, 37), func(n2340 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2340, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2339, 37), func(n2341 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2341, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n2342 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2342, 39), func(p2343 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2343, 61), func(n2344 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2344, 24) })), "S", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2343, 61), func(m2345 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2345, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2343, 61), func(n2346 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2346, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2343, 61), func(n2347 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2347, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(n2348 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2348, 40) }), func(m2349 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2349, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131
	// $calculatedAmountBT131ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'S' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate ]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2359 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2359, 13) }), func(n2360 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2360, 36), func(p2361 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p2361, 37), func(n2362 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2362, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2361, 37), func(n2363 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2363, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n2364 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2364, 39), func(p2365 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2365, 61), func(n2366 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2366, 24) })), "S", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2365, 61), func(m2367 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2367, 82)) }), v_rate, rt.Eq))
		})
	}), func(n2368 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2368, 40) }), func(m2369 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2369, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131ini
	// $allowancesAmountBT92 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='S' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2377 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2377, 13) }), func(n2378 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2378, 21) }), func(n2379 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2379, 20), func(p2380 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2380, 18), func(n2381 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2381, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2380, 23), func(n2382 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2382, 24) })), "S", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p2380, 23), func(m2383 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2383, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2380, 23), func(n2384 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2384, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2380, 23), func(n2385 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2385, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m2386 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2386, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92
	// $allowancesAmountBT92ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='S' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2394 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2394, 13) }), func(n2395 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2395, 21) }), func(n2396 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2396, 20), func(p2397 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2397, 18), func(n2398 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2398, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2397, 23), func(n2399 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2399, 24) })), "S", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p2397, 23), func(m2400 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2400, 82)) }), v_rate, rt.Eq))
		})
	}), func(m2401 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2401, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92ini
	// $chargesAmountBT99 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='S' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2409 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2409, 13) }), func(n2410 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2410, 21) }), func(n2411 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2411, 20), func(p2412 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2412, 18), func(n2413 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2413, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2412, 23), func(n2414 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2414, 24) })), "S", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p2412, 23), func(m2415 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2415, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2412, 23), func(n2416 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2416, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2412, 23), func(n2417 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2417, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m2418 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2418, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99
	// $chargesAmountBT99ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='S' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2426 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2426, 13) }), func(n2427 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2427, 21) }), func(n2428 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2428, 20), func(p2429 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2429, 18), func(n2430 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2430, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2429, 23), func(n2431 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2431, 24) })), "S", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p2429, 23), func(m2432 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2432, 82)) }), v_rate, rt.Eq))
		})
	}), func(m2433 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2433, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99ini
	// $nbLineItems := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'S' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbLineItems := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2443 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2443, 13) }), func(n2444 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2444, 36), func(p2445 rt.Node) bool {
			return (((((!rt.Exists(rt.FlatMap(ix.Children(p2445, 37), func(n2446 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2446, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2445, 37), func(n2447 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2447, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p2445, 39), func(n2448 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2448, 61) }), func(n2449 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2449, 24) })), "S", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p2445, 39), func(n2450 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2450, 61) }), func(m2451 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2451, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p2445, 39), func(n2452 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2452, 61) }), func(n2453 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2453, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p2445, 39), func(n2454 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2454, 61) }), func(n2455 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2455, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbLineItems
	// $nbLineItemsini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'S' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate]))
	v_nbLineItemsini := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2465 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2465, 13) }), func(n2466 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2466, 36), func(p2467 rt.Node) bool {
			return (((!rt.Exists(rt.FlatMap(ix.Children(p2467, 37), func(n2468 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2468, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2467, 37), func(n2469 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2469, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p2467, 39), func(n2470 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2470, 61) }), func(n2471 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2471, 24) })), "S", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p2467, 39), func(n2472 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2472, 61) }), func(m2473 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2473, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbLineItemsini
	// $nbAllowancesOrCharges := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='S' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate  and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbAllowancesOrCharges := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2480 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2480, 13) }), func(n2481 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2481, 21) }), func(n2482 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2482, 20), func(p2483 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2483, 23), func(n2484 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2484, 24) })), "S", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2483, 23), func(m2485 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2485, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2483, 23), func(n2486 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2486, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2483, 23), func(n2487 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2487, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrCharges
	// $nbAllowancesOrChargesini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='S' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nbAllowancesOrChargesini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2494 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2494, 13) }), func(n2495 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2495, 21) }), func(n2496 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2496, 20), func(p2497 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2497, 23), func(n2498 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2498, 24) })), "S", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2497, 23), func(m2499 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2499, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrChargesini
	// $logisticChargeAmount := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='S' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmount := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2506 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2506, 13) }), func(n2507 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2507, 21) }), func(n2508 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2508, 43), func(p2509 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2509, 85), func(n2510 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2510, 24) })), "S", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2509, 85), func(m2511 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2511, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2509, 85), func(n2512 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2512, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2509, 85), func(n2513 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2513, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m2514 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2514, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmount
	// $logisticChargeAmountini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='S' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmountini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2521 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2521, 13) }), func(n2522 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2522, 21) }), func(n2523 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2523, 43), func(p2524 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2524, 85), func(n2525 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2525, 24) })), "S", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2524, 85), func(m2526 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2526, 82)) }), v_rate, rt.Eq))
		})
	}), func(m2527 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2527, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmountini
	// $nblogisticCharge := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='S' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nblogisticCharge := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2534 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2534, 13) }), func(n2535 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2535, 21) }), func(n2536 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2536, 43), func(p2537 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2537, 85), func(n2538 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2538, 24) })), "S", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2537, 85), func(m2539 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2539, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2537, 85), func(n2540 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2540, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2537, 85), func(n2541 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2541, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nblogisticCharge
	// $nblogisticChargeini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='S' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nblogisticChargeini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2548 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2548, 13) }), func(n2549 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2549, 21) }), func(n2550 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2550, 43), func(p2551 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2551, 85), func(n2552 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2552, 24) })), "S", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2551, 85), func(m2553 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2553, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nblogisticChargeini
	// $vATAmountBT117 := xs:decimal(ram:CalculatedAmount)
	v_vATAmountBT117 := d.FirstDec(ix.Children(c0, 81))
	_ = v_vATAmountBT117
	// $calculatedBT117 := xs:decimal(round($basisAmount * $rate div 100 * 100) div 100)
	v_calculatedBT117 := rt.Div(rt.Round(rt.Mul(rt.Div(rt.Mul(v_basisAmount, v_rate), rt.DecInt(100)), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedBT117
	// [BR-FXEXT-S-08] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge)) or (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le) || rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-S-08", Flag: "fatal", Message: "[BR-FXEXT-S-08] - In a VAT breakdown (BG-23), for each different value of VAT rate (BT-119), where VAT category code (BT-118) is equal to “S” (\"Standard Rated\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-X-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Standard Rated\" (S), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified. or the same rule but also taking into account the exemption reasons in Text (BT-120) and Code (BT-121) in BG-23 and the exemption reasons on each line (BT-X-96 / BT-X-97), on Document level Allowances (BT-173 / BT-174) and on Document Level Charges (BT-175 / BT-176) and on Service logistic charges (BT-X-591 / BT-X-592). One of the two rules must be followed, bearing in mind that ultimately only the second one will have to be followed.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-S-08ini] (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-S-08ini", Flag: "warning", Message: "[BR-FXEXT-S-08ini] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-S-08ini] - In a VAT breakdown (BG-23), for each different value of VAT rate (BT-119), where VAT category code (BT-118) is equal to “S” (\"Standard Rated\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Standard Rated\" (S), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-S-08rev] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-S-08rev", Flag: "warning", Message: "[BR-FXEXT-S-08rev] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, [BR-FXEXT-S-08rev] - In a VAT breakdown (BG-23), for each different value of VAT rate (BT-119), where VAT category code (BT-118) is equal to “S” (\"Standard Rated\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-X-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Standard Rated\" (S), and where applicable the VAT exemption reason and specification code (BT-195, BT-174 and BT-176 and BT-X-592) and the Exemption reason text (BT-194, BT-173 and BT-175 and BT-X-591) are identical with the VAT category VAT exemption reason and specification code (BT-121) and VAT exemption reason text (BT-120), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-S-09] (abs($vATAmountBT117 - $calculatedBT117) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge)) or (abs($vATAmountBT117 - $calculatedBT117) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(v_vATAmountBT117, v_calculatedBT117)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le) || rt.CmpNum(rt.Abs(rt.Sub(v_vATAmountBT117, v_calculatedBT117)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-S-09", Flag: "fatal", Message: "[BR-FXEXT-S-09] - For each different value of VAT rate (BT-119) where the VAT category code (BT-118) is equal to “S” (\"Standard rated\"), Absolute Value of (VAT category tax amount (BT-117) - VAT category taxable amount (BT-116) multiplied by the VAT category rate (BT-119)/100) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level allowance amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \" Standard rated \" (S), and the VAT rate (BT-152, BT-96, BT-103, BT-X-274) equals the VAT category rate (BT-119), and only for lines where the \"Subtype of invoice line item\" (EXT-FR-FE-163 / BT-X-8) has the value \"DETAIL\" or is not specified or the same rule but also taking into account the exemption reasons in Text (BT-120) and Code (BT-121) in BG-23 and the exemption reasons on each line (BT-X-96 / BT-X-97), on Document level Allowances (BT-173 / BT-174) and on Document Level Charges (BT-175 / BT-176) and on Service logistic charges (BT-X-591 / BT-X-592). One of the two rules must be followed, bearing in mind that ultimately only the second one will have to be followed.", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'S'][upper-case(ram:TypeCode) = 'VAT']
func m59(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "S", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p2554, ok := d.Parent(node)
		return ok && ((ix.Code(p2554) == 39) && func() bool {
			p2555, ok := d.Parent(p2554)
			return ok && ((ix.Code(p2555) == 36) && func() bool { p2556, ok := d.Parent(p2555); return ok && (ix.Code(p2556) == 13) }())
		}())
	}())
}

func r59(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-02] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h134()) || rt.Exists(g.h135())) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-02", Flag: "fatal", Message: "[BR-S-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Standard rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-S-05] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-05", Flag: "fatal", Message: "[BR-S-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Standard rated\" the Invoiced item VAT rate (BT-152) shall be greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'S'][upper-case(ram:TypeCode) = 'VAT']
func m60(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "S", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p2569, ok := d.Parent(node)
		return ok && ((ix.Code(p2569) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2569, 18), func(n2570 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2570, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r60(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h136()) || rt.Exists(g.h137())) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-03", Flag: "fatal", Message: "[BR-S-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Standard rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-S-06] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-06", Flag: "fatal", Message: "[BR-S-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Standard rated\" the Document level allowance VAT rate (BT-96) shall be greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'S'][upper-case(ram:TypeCode) = 'VAT']
func m61(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "S", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p2583, ok := d.Parent(node)
		return ok && ((ix.Code(p2583) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2583, 18), func(n2584 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2584, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r61(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h138()) || rt.Exists(g.h139())) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-04", Flag: "fatal", Message: "[BR-S-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Standard rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-S-07] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-07", Flag: "fatal", Message: "[BR-S-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Standard rated\" the Document level charge VAT rate (BT-103) shall be greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='Z'][upper-case(ram:TypeCode) = 'VAT']
func m62(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "Z", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool { p2597, ok := d.Parent(node); return ok && (ix.Code(p2597) == 21) }())
}

func r62(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $rate := xs:decimal(ram:RateApplicablePercent)
	v_rate := d.FirstDec(ix.Children(c0, 82))
	_ = v_rate
	// $exempReasonText := normalize-space(ram:ExemptionReason)
	v_exempReasonText := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 83)))
	_ = v_exempReasonText
	// $exempReasonCode := normalize-space(ram:ExemptionReasonCode)
	v_exempReasonCode := rt.NormalizeSpace(d.FirstString(ix.Children(c0, 84)))
	_ = v_exempReasonCode
	// $basisAmount := xs:decimal(ram:BasisAmount)
	v_basisAmount := d.FirstDec(ix.Children(c0, 27))
	_ = v_basisAmount
	// $calculatedAmountBT131 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'Z' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2607 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2607, 13) }), func(n2608 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2608, 36), func(p2609 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p2609, 37), func(n2610 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2610, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2609, 37), func(n2611 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2611, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n2612 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2612, 39), func(p2613 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2613, 61), func(n2614 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2614, 24) })), "Z", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2613, 61), func(m2615 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2615, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2613, 61), func(n2616 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2616, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2613, 61), func(n2617 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2617, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(n2618 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2618, 40) }), func(m2619 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2619, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131
	// $calculatedAmountBT131ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL']/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'Z' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate ]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 100) div 100)
	v_calculatedAmountBT131ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2629 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2629, 13) }), func(n2630 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2630, 36), func(p2631 rt.Node) bool {
			return (!rt.Exists(rt.FlatMap(ix.Children(p2631, 37), func(n2632 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2632, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2631, 37), func(n2633 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2633, 38) })), "DETAIL", rt.Eq))
		})
	}), func(n2634 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2634, 39), func(p2635 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2635, 61), func(n2636 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2636, 24) })), "Z", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2635, 61), func(m2637 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2637, 82)) }), v_rate, rt.Eq))
		})
	}), func(n2638 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2638, 40) }), func(m2639 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2639, 29)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131ini
	// $allowancesAmountBT92 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='Z' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2647 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2647, 13) }), func(n2648 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2648, 21) }), func(n2649 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2649, 20), func(p2650 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2650, 18), func(n2651 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2651, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2650, 23), func(n2652 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2652, 24) })), "Z", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p2650, 23), func(m2653 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2653, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2650, 23), func(n2654 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2654, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2650, 23), func(n2655 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2655, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m2656 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2656, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92
	// $allowancesAmountBT92ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='Z' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_allowancesAmountBT92ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2664 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2664, 13) }), func(n2665 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2665, 21) }), func(n2666 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2666, 20), func(p2667 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2667, 18), func(n2668 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2668, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2667, 23), func(n2669 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2669, 24) })), "Z", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p2667, 23), func(m2670 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2670, 82)) }), v_rate, rt.Eq))
		})
	}), func(m2671 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2671, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_allowancesAmountBT92ini
	// $chargesAmountBT99 := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='Z' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99 := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2679 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2679, 13) }), func(n2680 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2680, 21) }), func(n2681 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2681, 20), func(p2682 rt.Node) bool {
			return ((((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2682, 18), func(n2683 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2683, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2682, 23), func(n2684 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2684, 24) })), "Z", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p2682, 23), func(m2685 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2685, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2682, 23), func(n2686 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2686, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2682, 23), func(n2687 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2687, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m2688 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2688, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99
	// $chargesAmountBT99ini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='Z' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount)) * 100) div 100)
	v_chargesAmountBT99ini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2696 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2696, 13) }), func(n2697 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2697, 21) }), func(n2698 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2698, 20), func(p2699 rt.Node) bool {
			return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2699, 18), func(n2700 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2700, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2699, 23), func(n2701 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2701, 24) })), "Z", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p2699, 23), func(m2702 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2702, 82)) }), v_rate, rt.Eq))
		})
	}), func(m2703 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2703, 22)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_chargesAmountBT99ini
	// $nbLineItems := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'Z' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbLineItems := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2713 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2713, 13) }), func(n2714 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2714, 36), func(p2715 rt.Node) bool {
			return (((((!rt.Exists(rt.FlatMap(ix.Children(p2715, 37), func(n2716 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2716, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2715, 37), func(n2717 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2717, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p2715, 39), func(n2718 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2718, 61) }), func(n2719 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2719, 24) })), "Z", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p2715, 39), func(n2720 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2720, 61) }), func(m2721 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2721, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p2715, 39), func(n2722 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2722, 61) }), func(n2723 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2723, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(p2715, 39), func(n2724 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2724, 61) }), func(n2725 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2725, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbLineItems
	// $nbLineItemsini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[(not(ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode) or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL') and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode = 'Z' and ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate]))
	v_nbLineItemsini := rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2735 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2735, 13) }), func(n2736 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2736, 36), func(p2737 rt.Node) bool {
			return (((!rt.Exists(rt.FlatMap(ix.Children(p2737, 37), func(n2738 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2738, 38) })) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2737, 37), func(n2739 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2739, 38) })), "DETAIL", rt.Eq)) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(p2737, 39), func(n2740 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2740, 61) }), func(n2741 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2741, 24) })), "Z", rt.Eq)) && rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p2737, 39), func(n2742 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2742, 61) }), func(m2743 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2743, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbLineItemsini
	// $nbAllowancesOrCharges := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='Z' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate  and normalize-space(ram:CategoryTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:CategoryTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nbAllowancesOrCharges := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2750 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2750, 13) }), func(n2751 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2751, 21) }), func(n2752 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2752, 20), func(p2753 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2753, 23), func(n2754 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2754, 24) })), "Z", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2753, 23), func(m2755 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2755, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2753, 23), func(n2756 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2756, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2753, 23), func(n2757 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2757, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrCharges
	// $nbAllowancesOrChargesini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:CategoryTradeTax/ram:CategoryCode='Z' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nbAllowancesOrChargesini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2764 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2764, 13) }), func(n2765 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2765, 21) }), func(n2766 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2766, 20), func(p2767 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2767, 23), func(n2768 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2768, 24) })), "Z", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2767, 23), func(m2769 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2769, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nbAllowancesOrChargesini
	// $logisticChargeAmount := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='Z' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmount := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2776 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2776, 13) }), func(n2777 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2777, 21) }), func(n2778 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2778, 43), func(p2779 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2779, 85), func(n2780 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2780, 24) })), "Z", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2779, 85), func(m2781 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2781, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2779, 85), func(n2782 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2782, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2779, 85), func(n2783 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2783, 83) }))), v_exempReasonText, rt.Eq))
		})
	}), func(m2784 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2784, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmount
	// $logisticChargeAmountini := xs:decimal(round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='Z' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:AppliedAmount)) * 100) div 100)
	v_logisticChargeAmountini := rt.Div(rt.Round(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2791 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2791, 13) }), func(n2792 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2792, 21) }), func(n2793 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2793, 43), func(p2794 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2794, 85), func(n2795 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2795, 24) })), "Z", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2794, 85), func(m2796 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2796, 82)) }), v_rate, rt.Eq))
		})
	}), func(m2797 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2797, 44)) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_logisticChargeAmountini
	// $nblogisticCharge := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='Z' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate and normalize-space(ram:AppliedTradeTax/ram:ExemptionReasonCode) = $exempReasonCode and normalize-space(ram:AppliedTradeTax/ram:ExemptionReason) = $exempReasonText]))
	v_nblogisticCharge := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2804 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2804, 13) }), func(n2805 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2805, 21) }), func(n2806 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2806, 43), func(p2807 rt.Node) bool {
			return (((rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2807, 85), func(n2808 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2808, 24) })), "Z", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2807, 85), func(m2809 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2809, 82)) }), v_rate, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2807, 85), func(n2810 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2810, 84) }))), v_exempReasonCode, rt.Eq)) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(p2807, 85), func(n2811 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2811, 83) }))), v_exempReasonText, rt.Eq))
		})
	}))
	_ = v_nblogisticCharge
	// $nblogisticChargeini := xs:decimal(count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge[ram:AppliedTradeTax/ram:CategoryCode='Z' and ram:AppliedTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]))
	v_nblogisticChargeini := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n2818 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2818, 13) }), func(n2819 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2819, 21) }), func(n2820 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2820, 43), func(p2821 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p2821, 85), func(n2822 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2822, 24) })), "Z", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p2821, 85), func(m2823 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m2823, 82)) }), v_rate, rt.Eq))
		})
	}))
	_ = v_nblogisticChargeini
	// [BR-FXEXT-Z-08] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge)) or (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le) || rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-Z-08", Flag: "fatal", Message: "[BR-FXEXT-Z-08] - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “Z” (\"Zero Rated\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Zero Rated\" (Z), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified. or the same rule but also taking into account the exemption reasons in Text (BT-120) and Code (BT-121) in BG-23 and the exemption reasons on each line (BT-X-96 / BT-X-97), on Document level Allowances (BT-173 / BT-174) and on Document Level Charges (BT-175 / BT-176) and on Service logistic charges (BT-X-591 / BT-X-592). One of the two rules must be followed, bearing in mind that ultimately only the second one will have to be followed.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-Z-08ini] (abs($basisAmount - $calculatedAmountBT131ini + $allowancesAmountBT92ini - $chargesAmountBT99ini - $logisticChargeAmountini) le 0.01 * ($nbLineItemsini + $nbAllowancesOrChargesini + $nblogisticChargeini))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131ini), v_allowancesAmountBT92ini), v_chargesAmountBT99ini), v_logisticChargeAmountini)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItemsini, v_nbAllowancesOrChargesini), v_nblogisticChargeini)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-Z-08ini", Flag: "warning", Message: "[BR-FXEXT-Z-08ini] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131ini : {$calculatedAmountBT131ini}, NBlinesini : {$nbLineItemsini}, sumAllowBT-92ini : {$allowancesAmountBT92ini}, sumChargesBT-99ini : {$chargesAmountBT99ini}, NBAllowChargesini : {$nbAllowancesOrChargesini}, [BR-FXEXT-Z-08ini] - Without Exemption reason EN16931_2017 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “Z” (\"Zero Rated\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Zero Rated\" (Z), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified.", Location: d.Location(c0)})
	}
	// [BR-FXEXT-Z-08rev] (abs($basisAmount - $calculatedAmountBT131 + $allowancesAmountBT92 - $chargesAmountBT99 - $logisticChargeAmount) le 0.01 * ($nbLineItems + $nbAllowancesOrCharges + $nblogisticCharge))
	if !(rt.CmpNum(rt.Abs(rt.Sub(rt.Sub(rt.Add(rt.Sub(v_basisAmount, v_calculatedAmountBT131), v_allowancesAmountBT92), v_chargesAmountBT99), v_logisticChargeAmount)), rt.Mul(rt.DecLit(1, 2), rt.Add(rt.Add(v_nbLineItems, v_nbAllowancesOrCharges), v_nblogisticCharge)), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FXEXT-Z-08rev", Flag: "warning", Message: "[BR-FXEXT-Z-08rev] warning - Code : {ram:CategoryCode}, rate : {$rate}, ExemptText : {$exempReasonText}, Exemptcode : {$exempReasonCode}, basisAmount : {$basisAmount}, SumBT131 : {$calculatedAmountBT131}, NBlines : {$nbLineItems}, sumAllowBT-92 : {$allowancesAmountBT92}, sumChargesBT-99 : {$chargesAmountBT99}, NBAllowCharges : {$nbAllowancesOrCharges}, [BR-FXEXT-Z-08rev] - With Exemption reason EN16931_2026 - In a VAT breakdown (BG-23) where VAT category code (BT-118) is equal to “Z” (\"Zero Rated\"), Absolute Value of (VAT category taxable amount (BT-116) - ∑ Invoice line net amounts (BT-131) + Σ Document level allowance amounts (BT-92) - Σ Document level charge amounts (BT-99) - Σ Logistics Service fee amounts (BT-x-272)) <= 0,01 * ((Number of line net amounts (BT-131) + Number of Document level allowance amounts (BT-92) + Number of Document level charge amounts (BT-99) + Number of Logistics Service fee amounts (BT-X-272)), where the VAT category code (BT-151, BT-95, BT-102, BT-X-273) is \"Zero Rated\" (Z), and where applicable the VAT exemption reason and specification code (BT-195, BT-174 and BT-176 and BT-X-592) and the Exemption reason text (BT-194, BT-173 and BT-175 and BT-X-591) are identical with the VAT category VAT exemption reason and specification code (BT-121) and VAT exemption reason text (BT-120), but only for lines where the \"Subtype of invoice item\" (BT-X-8) has the value \"DETAIL\" or is not specified", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[. = 'Z']
func m63(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && rt.CmpStr(d.StringValue(node), "Z", rt.Eq) && func() bool {
		p2824, ok := d.Parent(node)
		return ok && ((ix.Code(p2824) == 61) && func() bool { p2825, ok := d.Parent(p2824); return ok && (ix.Code(p2825) == 21) }())
	}())
}

func r63(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n2826 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2826, 81) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-09", Flag: "fatal", Message: "[BR-Z-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"Zero rated\" shall equal 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'Z'][upper-case(ram:TypeCode) = 'VAT']
func m64(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "Z", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p2827, ok := d.Parent(node)
		return ok && ((ix.Code(p2827) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2827, 18), func(n2828 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2828, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r64(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h140()) || rt.Exists(g.h141())) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-03", Flag: "fatal", Message: "[BR-Z-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Zero rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-Z-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-06", Flag: "fatal", Message: "[BR-Z-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Zero rated\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'Z'][upper-case(ram:TypeCode) = 'VAT']
func m65(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "Z", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p2841, ok := d.Parent(node)
		return ok && ((ix.Code(p2841) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p2841, 18), func(n2842 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2842, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r65(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h142()) || rt.Exists(g.h143())) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-04", Flag: "fatal", Message: "[BR-Z-04]-An Invoice that contains a Document level charge where the Document level charge VAT category code (BT-102) is \"Zero rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-Z-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-07", Flag: "fatal", Message: "[BR-Z-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Zero rated\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'Z'][upper-case(ram:TypeCode) = 'VAT']
func m66(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "Z", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p2855, ok := d.Parent(node)
		return ok && ((ix.Code(p2855) == 39) && func() bool {
			p2856, ok := d.Parent(p2855)
			return ok && ((ix.Code(p2856) == 36) && func() bool { p2857, ok := d.Parent(p2856); return ok && (ix.Code(p2857) == 13) }())
		}())
	}())
}

func r66(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-02] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h144()) || rt.Exists(g.h145())) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-02", Flag: "fatal", Message: "[BR-Z-02]-An Invoice that contains an Invoice line where the Invoiced item VAT category code (BT-151) is \"Zero rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-Z-05] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 82)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-05", Flag: "fatal", Message: "[BR-Z-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Zero rated\" the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax
func m67(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && func() bool { p2870, ok := d.Parent(node); return ok && (ix.Code(p2870) == 21) }())
}

func r67(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-45] (ram:BasisAmount)
	if !(rt.Exists(ix.Children(c0, 27))) {
		*out = append(*out, rt.ValidationError{ID: "BR-45", Flag: "fatal", Message: "[BR-45]-Each VAT breakdown (BG-23) shall have a VAT category taxable amount (BT-116).", Location: d.Location(c0)})
	}
	// [BR-46] (ram:CalculatedAmount)
	if !(rt.Exists(ix.Children(c0, 81))) {
		*out = append(*out, rt.ValidationError{ID: "BR-46", Flag: "fatal", Message: "[BR-46]-Each VAT breakdown (BG-23) shall have a VAT category tax amount (BT-117).", Location: d.Location(c0)})
	}
	// [BR-47] (.[upper-case(ram:TypeCode) = 'VAT']/ram:CategoryCode)
	if !(rt.Exists(rt.FlatMap(rt.Filter(rt.Once(c0), func(p2871 rt.Node) bool {
		return rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(p2871, 9))), "VAT", rt.Eq)
	}), func(n2872 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2872, 24) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-47", Flag: "fatal", Message: "[BR-47]-Each VAT breakdown (BG-23) shall be defined through a VAT category code (BT-118).", Location: d.Location(c0)})
	}
	// [BR-48] (.[upper-case(ram:TypeCode) = 'VAT']/ram:RateApplicablePercent) or (.[upper-case(ram:TypeCode) = 'VAT']/ram:CategoryCode = 'O')
	if !(rt.Exists(rt.FlatMap(rt.Filter(rt.Once(c0), func(p2873 rt.Node) bool {
		return rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(p2873, 9))), "VAT", rt.Eq)
	}), func(n2874 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2874, 82) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.Filter(rt.Once(c0), func(p2875 rt.Node) bool {
		return rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(p2875, 9))), "VAT", rt.Eq)
	}), func(n2876 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2876, 24) })), "O", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-48", Flag: "fatal", Message: "[BR-48]-Each VAT breakdown (BG-23) shall have a VAT category rate (BT-119), except if the Invoice is not subject to VAT.", Location: d.Location(c0)})
	}
	// [BR-CO-03] ((//ram:TaxPointDate) and not(//ram:DueDateTypeCode)) or (not (//ram:TaxPointDate) and (//ram:DueDateTypeCode)) or (not (//ram:TaxPointDate) and not (//ram:DueDateTypeCode))
	if !(((rt.Exists(g.h146()) && !rt.Exists(g.h147())) || (!rt.Exists(g.h146()) && rt.Exists(g.h147()))) || (!rt.Exists(g.h146()) && !rt.Exists(g.h147()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-03", Flag: "fatal", Message: "[BR-CO-03]-Value added tax point date (BT-7) and Value added tax point date code (BT-8) are mutually exclusive.", Location: d.Location(c0)})
	}
	// [BR-DEC-19] string-length(substring-after(ram:BasisAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 27)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-19", Flag: "fatal", Message: "[BR-DEC-19]-The allowed maximum number of decimals for the VAT category taxable amount (BT-116) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-20] string-length(substring-after(ram:CalculatedAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 81)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-20", Flag: "fatal", Message: "[BR-DEC-20]-The allowed maximum number of decimals for the VAT category tax amount (BT-117) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementPaymentMeans
func m68(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 8)
}

func r68(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-464] not(ram:PayerSpecifiedDebtorFinancialInstitution)
	if !(!rt.Exists(ix.Children(c0, 90))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-464", Flag: "warning", Message: "[CII-SR-464] - PayerSpecifiedDebtorFincancialInstitution shall not be used.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocumentContext
func m69(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && func() bool {
		p2877, ok := d.Parent(node)
		return ok && ((ix.Code(p2877) == 14) && func() bool { p2878, ok := d.Parent(p2877); return ok && (p2878 == 0) }())
	}())
}

func r69(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-001] not(ram:SpecifiedTransactionID)
	if !(!rt.Exists(ix.Children(c0, 91))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-001", Flag: "warning", Message: "[CII-SR-001] - SpecifiedTransactionID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-002] not(ram:TestIndicator)
	if !(!rt.Exists(ix.Children(c0, 92))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-002", Flag: "warning", Message: "[CII-SR-002] - TestIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-003] (count(ram:BusinessProcessSpecifiedDocumentContextParameter) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 93)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-003", Flag: "warning", Message: "[CII-SR-003] - BusinessProcessSpecifiedDocumentContextParameter should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-006] not(ram:BIMSpecifiedDocumentContextParameter)
	if !(!rt.Exists(ix.Children(c0, 94))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-006", Flag: "warning", Message: "[CII-SR-006] - BIMSpecifiedDocumentContextParameter should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-007] not(ram:ScenarioSpecifiedDocumentContextParameter)
	if !(!rt.Exists(ix.Children(c0, 95))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-007", Flag: "warning", Message: "[CII-SR-007] - ScenarioSpecifiedDocumentContextParameter should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-008] not(ram:ApplicationSpecifiedDocumentContextParameter)
	if !(!rt.Exists(ix.Children(c0, 96))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-008", Flag: "warning", Message: "[CII-SR-008] - ApplicationSpecifiedDocumentContextParameter should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-009] count(ram:GuidelineSpecifiedDocumentContextParameter) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 48)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-009", Flag: "fatal", Message: "[CII-SR-009] - GuidelineSpecifiedDocumentContextParameter must exist exactly once", Location: d.Location(c0)})
	}
	// [CII-SR-010] count(ram:GuidelineSpecifiedDocumentContextParameter/ram:ID) = 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 48), func(n2879 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2879, 6) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-010", Flag: "fatal", Message: "[CII-SR-010] - ID must exist exactly once", Location: d.Location(c0)})
	}
	// [CII-SR-011] not(ram:SubsetSpecifiedDocumentContextParameter)
	if !(!rt.Exists(ix.Children(c0, 97))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-011", Flag: "warning", Message: "[CII-SR-011] - SubsetSpecifiedDocumentContextParameter should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-012] not(ram:MessageStandardSpecifiedDocumentContextParameter)
	if !(!rt.Exists(ix.Children(c0, 98))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-012", Flag: "warning", Message: "[CII-SR-012] - MessageStandardSpecifiedDocumentContextParameter should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocument
func m70(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 49) && func() bool {
		p2880, ok := d.Parent(node)
		return ok && ((ix.Code(p2880) == 14) && func() bool { p2881, ok := d.Parent(p2880); return ok && (p2881 == 0) }())
	}())
}

func r70(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-013] not(ram:Name)
	if !(!rt.Exists(ix.Children(c0, 54))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-013", Flag: "warning", Message: "[CII-SR-013] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-014] count(ram:TypeCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-014", Flag: "fatal", Message: "[CII-SR-014] - TypeCode must exist exactly once", Location: d.Location(c0)})
	}
	// [CII-SR-015] not(ram:IssueDateTime/udt:DateTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 50), func(n2882 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2882, 99) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-015", Flag: "warning", Message: "[CII-SR-015] - DateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-016] not(ram:CopyIndicator)
	if !(!rt.Exists(ix.Children(c0, 100))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-016", Flag: "warning", Message: "[CII-SR-016] - CopyIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-017] not(ram:Purpose)
	if !(!rt.Exists(ix.Children(c0, 101))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-017", Flag: "warning", Message: "[CII-SR-017] - Purpose should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-018] not(ram:ControlRequirementIndicator)
	if !(!rt.Exists(ix.Children(c0, 102))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-018", Flag: "warning", Message: "[CII-SR-018] - ControlRequirementIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-019] not(ram:LanguageID)
	if !(!rt.Exists(ix.Children(c0, 103))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-019", Flag: "warning", Message: "[CII-SR-019] - LanguageID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-020] not(ram:PurposeCode)
	if !(!rt.Exists(ix.Children(c0, 104))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-020", Flag: "warning", Message: "[CII-SR-020] - PurposeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-021] not(ram:RevisionDateTime)
	if !(!rt.Exists(ix.Children(c0, 105))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-021", Flag: "warning", Message: "[CII-SR-021] - RevisionDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-022] not(ram:VersionID)
	if !(!rt.Exists(ix.Children(c0, 106))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-022", Flag: "warning", Message: "[CII-SR-022] - VersionID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-023] not(ram:GlobalID)
	if !(!rt.Exists(ix.Children(c0, 64))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-023", Flag: "warning", Message: "[CII-SR-023] - GlobalID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-024] not(ram:RevisionID)
	if !(!rt.Exists(ix.Children(c0, 107))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-024", Flag: "warning", Message: "[CII-SR-024] - RevisionID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-025] not(ram:PreviousRevisionID)
	if !(!rt.Exists(ix.Children(c0, 108))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-025", Flag: "warning", Message: "[CII-SR-025] - PreviousRevisionID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-026] not(ram:CategoryCode)
	if !(!rt.Exists(ix.Children(c0, 24))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-026", Flag: "warning", Message: "[CII-SR-026] - CategoryCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-027] not(ram:IncludedNote/ram:Subject)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 109), func(n2883 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2883, 110) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-027", Flag: "warning", Message: "[CII-SR-027] - Subject should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-028] not(ram:IncludedNote/ram:ContentCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 109), func(n2884 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2884, 111) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-028", Flag: "warning", Message: "[CII-SR-028] - ContentCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-032] not(ram:IncludedNote/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 109), func(n2885 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2885, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-032", Flag: "warning", Message: "[CII-SR-032] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-033] not(ram:EffectiveSpecifiedPeriod)
	if !(!rt.Exists(ix.Children(c0, 112))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-033", Flag: "warning", Message: "[CII-SR-033] - EffectiveSpecifiedPeriod should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-034] not(ram:IssuerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 113))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-034", Flag: "warning", Message: "[CII-SR-034] - IssuerTradeParty should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:IncludedNote
func m71(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 109) && func() bool {
		p2886, ok := d.Parent(node)
		return ok && ((ix.Code(p2886) == 49) && func() bool {
			p2887, ok := d.Parent(p2886)
			return ok && ((ix.Code(p2887) == 14) && func() bool { p2888, ok := d.Parent(p2887); return ok && (p2888 == 0) }())
		}())
	}())
}

func r71(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-030] count(ram:Content) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 114)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-030", Flag: "warning", Message: "[CII-SR-030] - Content should exist maximum once", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem
func m72(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 36) && func() bool {
		p2889, ok := d.Parent(node)
		return ok && ((ix.Code(p2889) == 13) && func() bool {
			p2890, ok := d.Parent(p2889)
			return ok && ((ix.Code(p2890) == 14) && func() bool { p2891, ok := d.Parent(p2890); return ok && (p2891 == 0) }())
		}())
	}())
}

func r72(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-035] not(ram:DescriptionCode)
	if !(!rt.Exists(ix.Children(c0, 115))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-035", Flag: "warning", Message: "[CII-SR-035] - DescriptionCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-036] not(ram:ParentLineID)
	if !(!rt.Exists(ix.Children(c0, 116))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-036", Flag: "warning", Message: "[CII-SR-036] - ParentLineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-037] not(ram:LineStatusCode)
	if !(!rt.Exists(ix.Children(c0, 117))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-037", Flag: "warning", Message: "[CII-SR-037] - LineStatusCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-038] not(ram:LineStatusReasonCode)
	if !(!rt.Exists(ix.Children(c0, 38))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-038", Flag: "warning", Message: "[CII-SR-038] - LineStatusReasonCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-221] not(ram:IncludedSubordinateTradeLineItem)
	if !(!rt.Exists(ix.Children(c0, 118))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-221", Flag: "warning", Message: "[CII-SR-221] - IncludedSubordinateTradeLineItem should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:AssociatedDocumentLineDocument
func m73(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 37) && func() bool {
		p2892, ok := d.Parent(node)
		return ok && ((ix.Code(p2892) == 36) && func() bool {
			p2893, ok := d.Parent(p2892)
			return ok && ((ix.Code(p2893) == 13) && func() bool {
				p2894, ok := d.Parent(p2893)
				return ok && ((ix.Code(p2894) == 14) && func() bool { p2895, ok := d.Parent(p2894); return ok && (p2895 == 0) }())
			}())
		}())
	}())
}

func r73(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-042] not(ram:IncludedNote/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 109), func(n2896 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2896, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-042", Flag: "warning", Message: "[CII-SR-042] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-043] not(ram:IncludedNote/ram:Subject)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 109), func(n2897 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2897, 110) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-043", Flag: "warning", Message: "[CII-SR-043] - CategoryCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-044] not(ram:IncludedNote/ram:ContentCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 109), func(n2898 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2898, 111) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-044", Flag: "warning", Message: "[CII-SR-044] - Subject should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedTradeProduct
func m74(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 63) && func() bool {
		p2899, ok := d.Parent(node)
		return ok && ((ix.Code(p2899) == 36) && func() bool {
			p2900, ok := d.Parent(p2899)
			return ok && ((ix.Code(p2900) == 13) && func() bool {
				p2901, ok := d.Parent(p2900)
				return ok && ((ix.Code(p2901) == 14) && func() bool { p2902, ok := d.Parent(p2901); return ok && (p2902 == 0) }())
			}())
		}())
	}())
}

func r74(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-045] not(ram:ID)
	if !(!rt.Exists(ix.Children(c0, 6))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-045", Flag: "warning", Message: "[CII-SR-045] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-046] not(ram:GlobalID) or (ram:GlobalID/@schemeID)
	if !(!rt.Exists(ix.Children(c0, 64)) || rt.Exists(rt.FlatMap(ix.Children(c0, 64), func(n2903 rt.Node) iter.Seq[string] { return d.AttrSeq(n2903, "", "schemeID") }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-046", Flag: "fatal", Message: "[CII-SR-046] - schemeID must be present if GlobalID is present", Location: d.Location(c0)})
	}
	// [CII-SR-048] not(ram:ManufacturerAssignedID)
	if !(!rt.Exists(ix.Children(c0, 119))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-048", Flag: "warning", Message: "[CII-SR-048] - ManufacturerAssignedID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-049] not(ram:TradeName)
	if !(!rt.Exists(ix.Children(c0, 120))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-049", Flag: "warning", Message: "[CII-SR-049] - TradeName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-050] not(ram:TypeCode)
	if !(!rt.Exists(ix.Children(c0, 9))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-050", Flag: "warning", Message: "[CII-SR-050] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-051] not(ram:NetWeightMeasure)
	if !(!rt.Exists(ix.Children(c0, 121))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-051", Flag: "warning", Message: "[CII-SR-051] - NetWeightMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-052] not(ram:GrossWeightMeasure)
	if !(!rt.Exists(ix.Children(c0, 122))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-052", Flag: "warning", Message: "[CII-SR-052] - GrossWeightMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-053] not(ram:ProductGroupID)
	if !(!rt.Exists(ix.Children(c0, 123))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-053", Flag: "warning", Message: "[CII-SR-053] - ProductGroupID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-054] not(ram:EndItemTypeCode)
	if !(!rt.Exists(ix.Children(c0, 124))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-054", Flag: "warning", Message: "[CII-SR-054] - EndItemTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-055] not(ram:EndItemName)
	if !(!rt.Exists(ix.Children(c0, 125))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-055", Flag: "warning", Message: "[CII-SR-055] - EndItemName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-056] not(ram:AreaDensityMeasure)
	if !(!rt.Exists(ix.Children(c0, 126))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-056", Flag: "warning", Message: "[CII-SR-056] - AreaDensityMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-057] not(ram:UseDescription)
	if !(!rt.Exists(ix.Children(c0, 127))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-057", Flag: "warning", Message: "[CII-SR-057] - UseDescription should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-058] not(ram:BrandName)
	if !(!rt.Exists(ix.Children(c0, 128))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-058", Flag: "warning", Message: "[CII-SR-058] - BrandName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-059] not(ram:SubBrandName)
	if !(!rt.Exists(ix.Children(c0, 129))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-059", Flag: "warning", Message: "[CII-SR-059] - SubBrandName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-060] not(ram:DrainedNetWeightMeasure)
	if !(!rt.Exists(ix.Children(c0, 130))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-060", Flag: "warning", Message: "[CII-SR-060] - DrainedNetWeightMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-061] not(ram:VariableMeasureIndicator)
	if !(!rt.Exists(ix.Children(c0, 131))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-061", Flag: "warning", Message: "[CII-SR-061] - VariableMeasureIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-062] not(ram:ColourCode)
	if !(!rt.Exists(ix.Children(c0, 132))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-062", Flag: "warning", Message: "[CII-SR-062] - ColourCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-063] not(ram:ColourDescription)
	if !(!rt.Exists(ix.Children(c0, 133))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-063", Flag: "warning", Message: "[CII-SR-063] - ColourDescription should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-064] not(ram:Designation)
	if !(!rt.Exists(ix.Children(c0, 134))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-064", Flag: "warning", Message: "[CII-SR-064] - Designation should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-065] not(ram:FormattedCancellationAnnouncedLaunchDateTime)
	if !(!rt.Exists(ix.Children(c0, 135))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-065", Flag: "warning", Message: "[CII-SR-065] - FormattedCancellationAnnouncedLaunchDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-066] not(ram:FormattedLatestProductDataChangeDateTime)
	if !(!rt.Exists(ix.Children(c0, 136))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-066", Flag: "warning", Message: "[CII-SR-066] - FormattedLatestProductDataChangeDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-067] not(ram:ApplicableProductCharacteristic/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 73), func(n2904 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2904, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-067", Flag: "warning", Message: "[CII-SR-067] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-071] not(ram:ApplicableProductCharacteristic/ram:MeasurementMethodCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 73), func(n2905 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2905, 137) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-071", Flag: "warning", Message: "[CII-SR-071] - MeasurementMethodCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-073] not(ram:ApplicableProductCharacteristic/ram:ValueCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 73), func(n2906 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2906, 138) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-073", Flag: "warning", Message: "[CII-SR-073] - ValueCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-074] not(ram:ApplicableProductCharacteristic/ram:ValueDateTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 73), func(n2907 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2907, 139) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-074", Flag: "warning", Message: "[CII-SR-074] - ValueDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-075] not(ram:ApplicableProductCharacteristic/ram:ValueIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 73), func(n2908 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2908, 140) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-075", Flag: "warning", Message: "[CII-SR-075] - ValueIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-076] not(ram:ApplicableProductCharacteristic/ram:ContentTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 73), func(n2909 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2909, 141) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-076", Flag: "warning", Message: "[CII-SR-076] - ContentTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-077] not(ram:ApplicableProductCharacteristic/ram:ValueSpecifiedBinaryFile)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 73), func(n2910 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2910, 142) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-077", Flag: "warning", Message: "[CII-SR-077] - ValueSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-078] not(ram:ApplicableProductCharacteristic/ram:ApplicableProductCharacteristicCondition)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 73), func(n2911 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2911, 143) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-078", Flag: "warning", Message: "[CII-SR-078] - ApplicableProductCharacteristicCondition should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-079] not(ram:ApplicableProductCharacteristic/ram:ApplicableReferencedStandard)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 73), func(n2912 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2912, 144) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-079", Flag: "warning", Message: "[CII-SR-079] - ApplicableReferencedStandard should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-080] not(ram:ApplicableMaterialGoodsCharacteristic)
	if !(!rt.Exists(ix.Children(c0, 145))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-080", Flag: "warning", Message: "[CII-SR-080] - ApplicableMaterialGoodsCharacteristic should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-081] not(ram:DesignatedProductClassification/ram:SystemID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n2913 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2913, 146) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-081", Flag: "warning", Message: "[CII-SR-081] - SystemID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-082] not(ram:DesignatedProductClassification/ram:SystemName)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n2914 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2914, 147) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-082", Flag: "warning", Message: "[CII-SR-082] - SystemName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-083] not(ram:DesignatedProductClassification/ram:ClassName)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n2915 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2915, 148) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-083", Flag: "warning", Message: "[CII-SR-083] - ClassName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-084] not(ram:DesignatedProductClassification/ram:SubClassCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n2916 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2916, 149) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-084", Flag: "warning", Message: "[CII-SR-084] - SubClassCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-085] not(ram:DesignatedProductClassification/ram:ClassProductCharacteristic)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n2917 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2917, 150) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-085", Flag: "warning", Message: "[CII-SR-085] - ClassProductCharacteristic should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-086] not(ram:DesignatedProductClassification/ram:ApplicableReferencedStandard)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n2918 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2918, 144) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-086", Flag: "warning", Message: "[CII-SR-086] - ApplicableReferencedStandard should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-087] not(ram:IndividualTradeProductInstance)
	if !(!rt.Exists(ix.Children(c0, 151))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-087", Flag: "warning", Message: "[CII-SR-087] - IndividualTradeProductInstance should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-088] not(ram:CertificationEvidenceReferenceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 152))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-088", Flag: "warning", Message: "[CII-SR-088] - CertificationEvidenceReferenceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-089] not(ram:InspectionReferenceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 153))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-089", Flag: "warning", Message: "[CII-SR-089] - InspectionReferenceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-090] not (ram:OriginTradeCountry) or (count(ram:OriginTradeCountry/ram:ID) =1)
	if !(!rt.Exists(ix.Children(c0, 154)) || rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 154), func(n2919 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2919, 6) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-090", Flag: "fatal", Message: "[CII-SR-090] - ID should exist maximum once.", Location: d.Location(c0)})
	}
	// [CII-SR-091] not(ram:OriginTradeCountry/ram:Name)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 154), func(n2920 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2920, 54) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-091", Flag: "warning", Message: "[CII-SR-091] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-092] not(ram:OriginTradeCountry/ram:SubordinateTradeCountrySubDivision)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 154), func(n2921 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2921, 155) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-092", Flag: "warning", Message: "[CII-SR-092] - SubordinateTradeCountrySubDivision should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-093] not(ram:LinearSpatialDimension)
	if !(!rt.Exists(ix.Children(c0, 156))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-093", Flag: "warning", Message: "[CII-SR-093] - LinearSpatialDimension should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-094] not(ram:MinimumLinearSpatialDimension)
	if !(!rt.Exists(ix.Children(c0, 157))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-094", Flag: "warning", Message: "[CII-SR-094] - MinimumLinearSpatialDimension should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-095] not(ram:MaximumLinearSpatialDimension)
	if !(!rt.Exists(ix.Children(c0, 158))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-095", Flag: "warning", Message: "[CII-SR-095] - MaximumLinearSpatialDimension should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-096] not(ram:ManufacturerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 159))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-096", Flag: "warning", Message: "[CII-SR-096] - ManufacturerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-097] not(ram:PresentationSpecifiedBinaryFile)
	if !(!rt.Exists(ix.Children(c0, 160))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-097", Flag: "warning", Message: "[CII-SR-097] - PresentationSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-098] not(ram:MSDSReferenceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 161))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-098", Flag: "warning", Message: "[CII-SR-098] - MSDSReferenceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-099] not(ram:AdditionalReferenceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 162))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-099", Flag: "warning", Message: "[CII-SR-099] - AdditionalReferenceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-100] not(ram:LegalRightsOwnerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 163))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-100", Flag: "warning", Message: "[CII-SR-100] - LegalRightsOwnerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-101] not(ram:BrandOwnerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 164))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-101", Flag: "warning", Message: "[CII-SR-101] -BrandOwnerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-102] not(ram:IncludedReferencedProduct)
	if !(!rt.Exists(ix.Children(c0, 165))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-102", Flag: "warning", Message: "[CII-SR-102] -IncludedReferencedProduct should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-103] not(ram:InformationNote)
	if !(!rt.Exists(ix.Children(c0, 166))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-103", Flag: "warning", Message: "[CII-SR-103] - InformationNoteshould not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedTradeProduct/ram:ApplicableProductCharacteristic
func m75(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 73) && func() bool {
		p2922, ok := d.Parent(node)
		return ok && ((ix.Code(p2922) == 63) && func() bool {
			p2923, ok := d.Parent(p2922)
			return ok && ((ix.Code(p2923) == 36) && func() bool {
				p2924, ok := d.Parent(p2923)
				return ok && ((ix.Code(p2924) == 13) && func() bool {
					p2925, ok := d.Parent(p2924)
					return ok && ((ix.Code(p2925) == 14) && func() bool { p2926, ok := d.Parent(p2925); return ok && (p2926 == 0) }())
				}())
			}())
		}())
	}())
}

func r75(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-FREXT-SR-069] (count(ram:Description) <=1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 60)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-FREXT-SR-069", Flag: "fatal", Message: "[CII-SR-069] - Description should exist maximum once.", Location: d.Location(c0)})
	}
	// [CII-FREXT-SR-072] (count(ram:Value) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 74)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-FREXT-SR-072", Flag: "fatal", Message: "[CII-SR-072] - Value should exist maximum once.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeAgreement
func m76(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 67) && func() bool {
		p2927, ok := d.Parent(node)
		return ok && ((ix.Code(p2927) == 36) && func() bool {
			p2928, ok := d.Parent(p2927)
			return ok && ((ix.Code(p2928) == 13) && func() bool {
				p2929, ok := d.Parent(p2928)
				return ok && ((ix.Code(p2929) == 14) && func() bool { p2930, ok := d.Parent(p2929); return ok && (p2930 == 0) }())
			}())
		}())
	}())
}

func r76(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-104] not(ram:BuyerReference)
	if !(!rt.Exists(ix.Children(c0, 167))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-104", Flag: "warning", Message: "[CII-SR-104] - BuyerReference should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-105] not(ram:BuyerRequisitionerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 168))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-105", Flag: "warning", Message: "[CII-SR-105] - BuyerRequisitionerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-FREXT-SR-106] not(ram:ApplicableTradeDeliveryTerms) or (not(ram:ApplicableTradeDeliveryTerms/*[not(self::ram:DeliveryTypeCode or self::ram:RelevantTradeLocation)]) and not(ram:ApplicableTradeDeliveryTerms/ram:RelevantTradeLocation/*[not(self::ram:Name)]))
	if !(!rt.Exists(ix.Children(c0, 169)) || (!rt.Exists(rt.FlatMap(ix.Children(c0, 169), func(n2931 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(d.Children(n2931), func(x2932 rt.Node) bool { return d.IsElem(x2932) }), func(p2933 rt.Node) bool {
			return !(rt.Exists(rt.Filter(rt.Once(p2933), func(x2934 rt.Node) bool { return (ix.Code(x2934) == 170) })) || rt.Exists(rt.Filter(rt.Once(p2933), func(x2935 rt.Node) bool { return (ix.Code(x2935) == 171) })))
		})
	})) && !rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 169), func(n2936 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2936, 171) }), func(n2937 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(d.Children(n2937), func(x2938 rt.Node) bool { return d.IsElem(x2938) }), func(p2939 rt.Node) bool {
			return !rt.Exists(rt.Filter(rt.Once(p2939), func(x2940 rt.Node) bool { return (ix.Code(x2940) == 54) }))
		})
	})))) {
		*out = append(*out, rt.ValidationError{ID: "CII-FREXT-SR-106", Flag: "warning", Message: "[CII-SR-106] - ApplicableTradeDeliveryTerms should not be present except for ram:DeliveryTypeCode for INCOTERMS line level and location on ram:ApplicableTradeDeliveryTerms/ram:RelevantTradeLocation/cbc:Name", Location: d.Location(c0)})
	}
	// [CII-SR-109] not(ram:QuotationReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 172))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-109", Flag: "warning", Message: "[CII-SR-109] - QuotationReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-110] not(ram:ContractReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 173))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-110", Flag: "warning", Message: "[CII-SR-110] - ContractReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-111] not(ram:DemandForecastReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 174))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-111", Flag: "warning", Message: "[CII-SR-111] - DemandForecastReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-112] not(ram:PromotionalDealReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 175))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-112", Flag: "warning", Message: "[CII-SR-112] - PromotionalDealReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-113] not(ram:AdditionalReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 3))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-113", Flag: "warning", Message: "[CII-SR-113] - AdditionalReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-114] not(ram:GrossPriceProductTradePrice/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 176), func(n2941 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2941, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-114", Flag: "warning", Message: "[CII-SR-114] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-115] not(ram:GrossPriceProductTradePrice/ram:MinimumQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 176), func(n2942 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2942, 177) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-115", Flag: "warning", Message: "[CII-SR-115] - MinimumQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-116] not(ram:GrossPriceProductTradePrice/ram:MaximumQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 176), func(n2943 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2943, 178) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-116", Flag: "warning", Message: "[CII-SR-116] - MaximumQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-117] not(ram:GrossPriceProductTradePrice/ram:ChangeReason)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 176), func(n2944 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2944, 179) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-117", Flag: "warning", Message: "[CII-SR-117] - ChangeReason should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-118] not(ram:GrossPriceProductTradePrice/ram:OrderUnitConversionFactorNumeric)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 176), func(n2945 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2945, 180) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-118", Flag: "warning", Message: "[CII-SR-118] - OrderUnitConversionFactorNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-FREXT-SR-439] count(ram:NetPriceProductTradePrice/ram:ChargeAmount) le 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 68), func(n2946 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2946, 69) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-FREXT-SR-439", Flag: "fatal", Message: "[CII-SR-439] - ChargeAmount should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-119] (ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ChargeIndicator[udt:Indicator=false()] and ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ActualAmount) or (not (ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ChargeIndicator) and not (ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ActualAmount))
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2947 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2947, 181) }), func(n2948 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n2948, 18), func(p2949 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p2949, 19)), rt.BoolOpt(false), rt.Eq) })
	})) && rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2950 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2950, 181) }), func(n2951 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2951, 22) }))) || (!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2952 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2952, 181) }), func(n2953 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2953, 18) })) && !rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2954 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2954, 181) }), func(n2955 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2955, 22) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-119", Flag: "warning", Message: "[CII-SR-119] - Only allowances on price a price should be present", Location: d.Location(c0)})
	}
	// [CII-SR-120] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2956 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2956, 181) }), func(n2957 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2957, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-120", Flag: "warning", Message: "[CII-SR-120] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-121] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:SequenceNumeric)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2958 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2958, 181) }), func(n2959 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2959, 182) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-121", Flag: "warning", Message: "[CII-SR-121] - SequenceNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-122] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:CalculationPercent)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2960 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2960, 181) }), func(n2961 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2961, 183) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-122", Flag: "warning", Message: "[CII-SR-122] - CalculationPercent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-123] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:BasisAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2962 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2962, 181) }), func(n2963 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2963, 27) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-123", Flag: "warning", Message: "[CII-SR-123] - BasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-124] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:BasisQuantity)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2964 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2964, 181) }), func(n2965 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2965, 184) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-124", Flag: "warning", Message: "[CII-SR-124] - BasisQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-125] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:PrepaidIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2966 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2966, 181) }), func(n2967 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2967, 185) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-125", Flag: "warning", Message: "[CII-SR-125] - PrepaidIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-126] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:UnitBasisAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2968 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2968, 181) }), func(n2969 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2969, 186) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-126", Flag: "warning", Message: "[CII-SR-126] - UnitBasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-129] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2970 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2970, 181) }), func(n2971 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2971, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-129", Flag: "warning", Message: "[CII-SR-129] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-130] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:CategoryTradeTax)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2972 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2972, 181) }), func(n2973 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2973, 23) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-130", Flag: "warning", Message: "[CII-SR-130] - CategoryTradeTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-131] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ActualTradeCurrencyExchange)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 176), func(n2974 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2974, 181) }), func(n2975 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2975, 187) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-131", Flag: "warning", Message: "[CII-SR-131] - ActualTradeCurrencyExchange should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-445] not(ram:GrossPriceProductTradePrice/ram:IncludedTradeTax)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 176), func(n2976 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2976, 188) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-445", Flag: "warning", Message: "[CII-SR-445] - IncludedTradeTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-132] not(ram:GrossPriceProductTradePrice/ram:ValiditySpecifiedPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 176), func(n2977 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2977, 189) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-132", Flag: "warning", Message: "[CII-SR-132] - ValiditySpecifiedPeriod should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-133] not(ram:GrossPriceProductTradePrice/ram:DeliveryTradeLocation)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 176), func(n2978 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2978, 190) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-133", Flag: "warning", Message: "[CII-SR-133] - DeliveryTradeLocation should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-134] not(ram:GrossPriceProductTradePrice/ram:TradeComparisonReferencePrice)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 176), func(n2979 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2979, 191) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-134", Flag: "warning", Message: "[CII-SR-134] - TradeComparisonReferencePrice should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-135] not(ram:GrossPriceProductTradePrice/ram:AssociatedReferencedDocument)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 176), func(n2980 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2980, 192) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-135", Flag: "warning", Message: "[CII-SR-135] - AssociatedReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-136] not(ram:NetPriceProductTradePrice/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n2981 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2981, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-136", Flag: "warning", Message: "[CII-SR-136] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-138] not(ram:NetPriceProductTradePrice/ram:MinimumQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n2982 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2982, 177) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-138", Flag: "warning", Message: "[CII-SR-138] - MinimumQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-139] not(ram:NetPriceProductTradePrice/ram:MaximumQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n2983 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2983, 178) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-139", Flag: "warning", Message: "[CII-SR-139] - MaximumQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-140] not(ram:NetPriceProductTradePrice/ram:ChangeReason)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n2984 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2984, 179) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-140", Flag: "warning", Message: "[CII-SR-140] - ChangeReason should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-141] not(ram:NetPriceProductTradePrice/ram:OrderUnitConversionFactorNumeric)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n2985 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2985, 180) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-141", Flag: "warning", Message: "[CII-SR-141] - OrderUnitConversionFactorNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-142] not(ram:NetPriceProductTradePrice/ram:AppliedTradeAllowanceCharge)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n2986 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2986, 181) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-142", Flag: "warning", Message: "[CII-SR-142] - AppliedTradeAllowanceCharge should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-446] not(ram:NetPriceProductTradePrice/ram:IncludedTradeTax)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n2987 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2987, 188) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-446", Flag: "warning", Message: "[CII-SR-446] - IncludedTradeTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-143] not(ram:NetPriceProductTradePrice/ram:ValiditySpecifiedPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n2988 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2988, 189) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-143", Flag: "warning", Message: "[CII-SR-143] - ValiditySpecifiedPeriod should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-144] not(ram:NetPriceProductTradePrice/ram:DeliveryTradeLocation)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n2989 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2989, 190) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-144", Flag: "warning", Message: "[CII-SR-144] - DeliveryTradeLocation should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-145] not(ram:NetPriceProductTradePrice/ram:TradeComparisonReferencePrice)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n2990 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2990, 191) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-145", Flag: "warning", Message: "[CII-SR-145] - TradeComparisonReferencePrice should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-146] not(ram:NetPriceProductTradePrice/ram:AssociatedReferencedDocument)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n2991 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2991, 192) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-146", Flag: "warning", Message: "[CII-SR-146] - AssociatedReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-441] count(ram:NetPriceProductTradePrice/ram:ChargeAmount) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 68), func(n2992 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2992, 69) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-441", Flag: "fatal", Message: "[CII-SR-441] - ChargeAmount should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-147] not(ram:RequisitionerReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 193))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-147", Flag: "warning", Message: "[CII-SR-147] - RequisitionerReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-149] not(ram:ItemBuyerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 194))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-149", Flag: "warning", Message: "[CII-SR-149] - ItemBuyerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-150] not(ram:IncludedSpecifiedMarketplace)
	if !(!rt.Exists(ix.Children(c0, 195))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-150", Flag: "warning", Message: "[CII-SR-150] - IncludedSpecifiedMarketplace should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-447] not(ram:UltimateCustomerOrderReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 196))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-447", Flag: "warning", Message: "[CII-SR-447] - UltimateCustomerOrderReferencedDocument should not be present", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge
func m77(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 20)
}

func r77(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-463] (ram:ChargeIndicator)
	if !(rt.Exists(ix.Children(c0, 18))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-463", Flag: "fatal", Message: "[CII-SR-463]-Each Specified Trade Allowance Charge (BG-20)(BG-21) shall contain a Charge Indicator.", Location: d.Location(c0)})
	}
	// [CII-SR-471] count(ram:RateApplicablePercent) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 82)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-471", Flag: "fatal", Message: "[CII-SR-471]-Each Specified Trade Allowance Charge (BG-20)(BG-21) shall contain a VAT category code (BT-95).", Location: d.Location(c0)})
	}
	// [CII-SR-472] count(ram:CategoryTradeTax) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 23)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-472", Flag: "fatal", Message: "[CII-SR-472]-Each Specified Trade Allowance Charge (BG-20)(BG-21) should contain a VAT rate (BT-96).", Location: d.Location(c0)})
	}
	// [CII-SR-473] count(ram:ActualAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 22)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-473", Flag: "fatal", Message: "[CII-SR-473] - ActualAmount should exist maximum once", Location: d.Location(c0)})
	}
}

// contexte : //ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge
func m78(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 181) && func() bool { p2993, ok := d.Parent(node); return ok && (ix.Code(p2993) == 176) }())
}

func r78(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-440] count(ram:ActualAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 22)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-440", Flag: "fatal", Message: "[CII-SR-440] - ActualAmount should exist maximum once", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeDelivery
func m79(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 65) && func() bool {
		p2994, ok := d.Parent(node)
		return ok && ((ix.Code(p2994) == 36) && func() bool {
			p2995, ok := d.Parent(p2994)
			return ok && ((ix.Code(p2995) == 13) && func() bool {
				p2996, ok := d.Parent(p2995)
				return ok && ((ix.Code(p2996) == 14) && func() bool { p2997, ok := d.Parent(p2996); return ok && (p2997 == 0) }())
			}())
		}())
	}())
}

func r79(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-151] not(ram:RequestedQuantity)
	if !(!rt.Exists(ix.Children(c0, 197))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-151", Flag: "warning", Message: "[CII-SR-151] - RequestedQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-152] not(ram:ReceivedQuantity)
	if !(!rt.Exists(ix.Children(c0, 198))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-152", Flag: "warning", Message: "[CII-SR-152] - ReceivedQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-153] not(ram:ChargeFreeQuantity)
	if !(!rt.Exists(ix.Children(c0, 199))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-153", Flag: "warning", Message: "[CII-SR-153] - ChargeFreeQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-154] not(ram:PackageQuantity)
	if !(!rt.Exists(ix.Children(c0, 200))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-154", Flag: "warning", Message: "[CII-SR-154] - PackageQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-155] not(ram:ProductUnitQuantity)
	if !(!rt.Exists(ix.Children(c0, 201))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-155", Flag: "warning", Message: "[CII-SR-155] - ProductUnitQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-157] not(ram:NetWeightMeasure)
	if !(!rt.Exists(ix.Children(c0, 121))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-157", Flag: "warning", Message: "[CII-SR-157] - NetWeightMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-158] not(ram:GrossWeightMeasure)
	if !(!rt.Exists(ix.Children(c0, 122))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-158", Flag: "warning", Message: "[CII-SR-158] - GrossWeightMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-159] not(ram:TheoreticalWeightMeasure)
	if !(!rt.Exists(ix.Children(c0, 202))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-159", Flag: "warning", Message: "[CII-SR-159] - TheoreticalWeightMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-160] not(ram:DespatchedQuantity)
	if !(!rt.Exists(ix.Children(c0, 203))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-160", Flag: "warning", Message: "[CII-SR-160] - DespatchedQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-161] not(ram:SpecifiedDeliveryAdjustment)
	if !(!rt.Exists(ix.Children(c0, 204))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-161", Flag: "warning", Message: "[CII-SR-161] - SpecifiedDeliveryAdjustment should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-162] not(ram:IncludedSupplyChainPackaging)
	if !(!rt.Exists(ix.Children(c0, 205))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-162", Flag: "warning", Message: "[CII-SR-162] - IncludedSupplyChainPackaging should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-163] not(ram:RelatedSupplyChainConsignment)
	if !(!rt.Exists(ix.Children(c0, 206))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-163", Flag: "warning", Message: "[CII-SR-163] - RelatedSupplyChainConsignment should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-165] not(ram:UltimateShipToTradeParty)
	if !(!rt.Exists(ix.Children(c0, 207))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-165", Flag: "warning", Message: "[CII-SR-165] - UltimateShipToTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-166] not(ram:ShipFromTradeParty)
	if !(!rt.Exists(ix.Children(c0, 208))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-166", Flag: "warning", Message: "[CII-SR-166] - ShipFromTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-167] not(ram:ActualDespatchSupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 209))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-167", Flag: "warning", Message: "[CII-SR-167] - ActualDespatchSupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-168] not(ram:ActualPickUpSupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 210))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-168", Flag: "warning", Message: "[CII-SR-168] - ActualPickUpSupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-169] not(ram:RequestedDeliverySupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 211))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-169", Flag: "warning", Message: "[CII-SR-169] - RequestedDeliverySupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-171] not(ram:ActualReceiptSupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 212))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-171", Flag: "warning", Message: "[CII-SR-171] - ActualReceiptSupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-172] not(ram:AdditionalReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 3))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-172", Flag: "warning", Message: "[CII-SR-172] - AdditionalReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-176] not(ram:ConsumptionReportReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 213))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-176", Flag: "warning", Message: "[CII-SR-176] - ConsumptionReportReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-177] not(ram:PackingListReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 214))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-177", Flag: "warning", Message: "[CII-SR-177] - RequestedQuantity should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement
func m80(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 39) && func() bool {
		p2998, ok := d.Parent(node)
		return ok && ((ix.Code(p2998) == 36) && func() bool {
			p2999, ok := d.Parent(p2998)
			return ok && ((ix.Code(p2999) == 13) && func() bool {
				p3000, ok := d.Parent(p2999)
				return ok && ((ix.Code(p3000) == 14) && func() bool { p3001, ok := d.Parent(p3000); return ok && (p3001 == 0) }())
			}())
		}())
	}())
}

func r80(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-178] not(ram:PaymentReference)
	if !(!rt.Exists(ix.Children(c0, 215))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-178", Flag: "warning", Message: "[CII-SR-178] - PaymentReference should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-179] not(ram:InvoiceIssuerReference)
	if !(!rt.Exists(ix.Children(c0, 216))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-179", Flag: "warning", Message: "[CII-SR-179] - InvoiceIssuerReference should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-180] not(ram:TotalAdjustmentAmount)
	if !(!rt.Exists(ix.Children(c0, 217))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-180", Flag: "warning", Message: "[CII-SR-180] - TotalAdjustmentAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-181] not(ram:DiscountIndicator)
	if !(!rt.Exists(ix.Children(c0, 218))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-181", Flag: "warning", Message: "[CII-SR-181] - DiscountIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-182] not(ram:ApplicableTradeTax/ram:CalculatedAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 61), func(n3002 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3002, 81) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-182", Flag: "warning", Message: "[CII-SR-182] - CalculatedAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-183] not(ram:SpecifiedTradeAllowanceCharge/ram:ChargeIndicator/udt:IndicatorString)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 20), func(n3003 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3003, 18) }), func(n3004 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3004, 219) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-183", Flag: "warning", Message: "[CII-SR-183] - IndicatorString should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-184] not(ram:SpecifiedTradeAllowanceCharge/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3005 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3005, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-184", Flag: "warning", Message: "[CII-SR-184] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-185] not(ram:SpecifiedTradeAllowanceCharge/ram:SequenceNumeric)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3006 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3006, 182) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-185", Flag: "warning", Message: "[CII-SR-185] - SequenceNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-186] not(ram:SpecifiedTradeAllowanceCharge/ram:CalculationPercent/@format)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 20), func(n3007 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3007, 183) }), func(n3008 rt.Node) iter.Seq[string] { return d.AttrSeq(n3008, "", "format") }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-186", Flag: "warning", Message: "[CII-SR-186] - @format should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-187] not(ram:SpecifiedTradeAllowanceCharge/ram:BasisQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3009 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3009, 184) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-187", Flag: "warning", Message: "[CII-SR-187] - BasisQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-188] not(ram:SpecifiedTradeAllowanceCharge/ram:PrepaidIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3010 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3010, 185) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-188", Flag: "warning", Message: "[CII-SR-188] - PrepaidIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-189] not(ram:SpecifiedTradeAllowanceCharge/ram:UnitBasisAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3011 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3011, 186) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-189", Flag: "warning", Message: "[CII-SR-189] - UnitBasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-190] not(ram:SpecifiedTradeAllowanceCharge/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3012 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3012, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-190", Flag: "warning", Message: "[CII-SR-190] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-191] not(ram:SpecifiedTradeAllowanceCharge/ram:CategoryTradeTax)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3013 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3013, 23) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-191", Flag: "warning", Message: "[CII-SR-191] - CategoryTradeTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-192] not(ram:SpecifiedTradeAllowanceCharge/ram:ActualTradeCurrencyExchange)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3014 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3014, 187) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-192", Flag: "warning", Message: "[CII-SR-192] - ActualTradeCurrencyExchange should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-193] not(ram:SpecifiedTradeAllowanceCharge/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3015 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3015, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-193", Flag: "warning", Message: "[CII-SR-193] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-194] not(ram:SubtotalCalculatedTradeTax)
	if !(!rt.Exists(ix.Children(c0, 220))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-194", Flag: "warning", Message: "[CII-SR-194] - SubtotalCalculatedTradeTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-195] not(ram:SpecifiedLogisticsServiceCharge)
	if !(!rt.Exists(ix.Children(c0, 43))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-195", Flag: "warning", Message: "[CII-SR-195] - SpecifiedLogisticsServiceCharge should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-196] not(ram:SpecifiedTradePaymentTerms)
	if !(!rt.Exists(ix.Children(c0, 58))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-196", Flag: "warning", Message: "[CII-SR-196] - SpecifiedTradePaymentTerms should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-197] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:ChargeTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 40), func(n3016 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3016, 42) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-197", Flag: "warning", Message: "[CII-SR-197] - ChargeTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-198] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:AllowanceTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 40), func(n3017 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3017, 41) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-198", Flag: "warning", Message: "[CII-SR-198] - AllowanceTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-199] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TaxBasisTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 40), func(n3018 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3018, 30) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-199", Flag: "warning", Message: "[CII-SR-199] - TaxBasisTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-202] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:InformationAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 40), func(n3019 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3019, 221) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-202", Flag: "warning", Message: "[CII-SR-202] - InformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-203] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TotalAllowanceChargeAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 40), func(n3020 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3020, 222) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-203", Flag: "warning", Message: "[CII-SR-203] - TotalAllowanceChargeAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-204] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TotalRetailValueInformationAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 40), func(n3021 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3021, 223) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-204", Flag: "warning", Message: "[CII-SR-204] - TotalRetailValueInformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-205] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:GrossLineTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 40), func(n3022 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3022, 224) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-205", Flag: "warning", Message: "[CII-SR-205] - GrossLineTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-206] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:NetLineTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 40), func(n3023 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3023, 225) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-206", Flag: "warning", Message: "[CII-SR-206] - NetLineTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-207] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:NetIncludingTaxesLineTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 40), func(n3024 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3024, 226) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-207", Flag: "warning", Message: "[CII-SR-207] - NetIncludingTaxesLineTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-208] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:ProductWeightLossInformationAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 40), func(n3025 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3025, 227) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-208", Flag: "warning", Message: "[CII-SR-208] - ProductWeightLossInformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-209] not(ram:SpecifiedFinancialAdjustment)
	if !(!rt.Exists(ix.Children(c0, 228))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-209", Flag: "warning", Message: "[CII-SR-209] - SpecifiedFinancialAdjustment should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-212] not(ram:PayableSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 229))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-212", Flag: "warning", Message: "[CII-SR-212] - PayableSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-213] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:SetTriggerCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 230), func(n3026 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3026, 231) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-213", Flag: "warning", Message: "[CII-SR-213] - SetTriggerCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-214] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 230), func(n3027 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3027, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-214", Flag: "warning", Message: "[CII-SR-214] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-215] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:AmountTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 230), func(n3028 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3028, 232) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-215", Flag: "warning", Message: "[CII-SR-215] - AmountTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-216] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:Name)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 230), func(n3029 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3029, 54) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-216", Flag: "warning", Message: "[CII-SR-216] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-217] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:CostReferenceDimensionPattern)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 230), func(n3030 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3030, 233) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-217", Flag: "warning", Message: "[CII-SR-217] - CostReferenceDimensionPattern should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-218] not(ram:PurchaseSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 234))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-218", Flag: "warning", Message: "[CII-SR-218] - PurchaseSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-219] not(ram:SalesSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 235))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-219", Flag: "warning", Message: "[CII-SR-219] - SalesSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-220] not(ram:SpecifiedTradeSettlementFinancialCard)
	if !(!rt.Exists(ix.Children(c0, 236))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-220", Flag: "warning", Message: "[CII-SR-220] - SpecifiedTradeSettlementFinancialCard should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-454] count(ram:ApplicableTradeTax) le 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 61)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-454", Flag: "warning", Message: "[CII-SR-454] - Only one ApplicableTradeTax should be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement
func m81(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 52) && func() bool {
		p3031, ok := d.Parent(node)
		return ok && ((ix.Code(p3031) == 13) && func() bool {
			p3032, ok := d.Parent(p3031)
			return ok && ((ix.Code(p3032) == 14) && func() bool { p3033, ok := d.Parent(p3032); return ok && (p3033 == 0) }())
		}())
	}())
}

func r81(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-442] not(ram:Reference)
	if !(!rt.Exists(ix.Children(c0, 237))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-442", Flag: "warning", Message: "[CII-SR-442] - Reference should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-222] not(ram:SellerTradeParty/ram:RoleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n3034 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3034, 238) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-222", Flag: "warning", Message: "[CII-SR-222] - RoleCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-223] not(ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:LegalClassificationCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3035 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3035, 77) }), func(n3036 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3036, 239) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-223", Flag: "warning", Message: "[CII-SR-223] - LegalClassificationCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-224] not(ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3037 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3037, 77) }), func(n3038 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3038, 54) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-224", Flag: "warning", Message: "[CII-SR-224] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-225] not(ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:PostalTradeAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3039 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3039, 77) }), func(n3040 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3040, 16) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-225", Flag: "warning", Message: "[CII-SR-225] - PostalTradeAddress should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-226] not(ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:AuthorizedLegalRegistration)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3041 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3041, 77) }), func(n3042 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3042, 240) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-226", Flag: "warning", Message: "[CII-SR-226] - RoleCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-227] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3043 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3043, 241) }), func(n3044 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3044, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-227", Flag: "warning", Message: "[CII-SR-227] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-228] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3045 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3045, 241) }), func(n3046 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3046, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-228", Flag: "warning", Message: "[CII-SR-228] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-229] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:JobTitle)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3047 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3047, 241) }), func(n3048 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3048, 242) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-229", Flag: "warning", Message: "[CII-SR-229] - JobTitle should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-230] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:Responsibility)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3049 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3049, 241) }), func(n3050 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3050, 243) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-230", Flag: "warning", Message: "[CII-SR-230] - Responsibility should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-231] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:PersonID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3051 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3051, 241) }), func(n3052 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3052, 244) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-231", Flag: "warning", Message: "[CII-SR-231] - PersonID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-232] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:TelephoneUniversalCommunication/ram:URIID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3053 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3053, 241) }), func(n3054 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3054, 245) }), func(n3055 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3055, 57) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-232", Flag: "warning", Message: "[CII-SR-232] - URIID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-233] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:TelephoneUniversalCommunication/ram:ChannelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3056 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3056, 241) }), func(n3057 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3057, 245) }), func(n3058 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3058, 246) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-233", Flag: "warning", Message: "[CII-SR-233] - ChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-234] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:DirectTelephoneUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3059 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3059, 241) }), func(n3060 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3060, 247) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-234", Flag: "warning", Message: "[CII-SR-234] - DirectTelephoneUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-235] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:MobileTelephoneUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3061 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3061, 241) }), func(n3062 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3062, 248) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-235", Flag: "warning", Message: "[CII-SR-235] - MobileTelephoneUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-236] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:FaxUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3063 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3063, 241) }), func(n3064 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3064, 249) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-236", Flag: "warning", Message: "[CII-SR-236] - FaxUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-237] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:EmailURIUniversalCommunication/ram:ChannelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3065 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3065, 241) }), func(n3066 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3066, 250) }), func(n3067 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3067, 246) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-237", Flag: "warning", Message: "[CII-SR-237] - ChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-238] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:EmailURIUniversalCommunication/ram:CompleteNumber)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3068 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3068, 241) }), func(n3069 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3069, 250) }), func(n3070 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3070, 251) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-238", Flag: "warning", Message: "[CII-SR-238] - CompleteNumber should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-239] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:TelexUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3071 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3071, 241) }), func(n3072 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3072, 252) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-239", Flag: "warning", Message: "[CII-SR-239] - TelexUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-240] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:VOIPUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3073 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3073, 241) }), func(n3074 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3074, 253) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-240", Flag: "warning", Message: "[CII-SR-240] - VOIPUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-241] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:InstantMessagingUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3075 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3075, 241) }), func(n3076 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3076, 254) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-241", Flag: "warning", Message: "[CII-SR-241] - InstantMessagingUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-242] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:SpecifiedNote)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3077 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3077, 241) }), func(n3078 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3078, 255) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-242", Flag: "warning", Message: "[CII-SR-242] - SpecifiedNote should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-243] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:SpecifiedContactPerson)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3079 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3079, 241) }), func(n3080 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3080, 256) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-243", Flag: "warning", Message: "[CII-SR-243] - SpecifiedContactPerson should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-244] not(ram:SellerTradeParty/ram:URIUniversalCommunication/ram:ChannelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3081 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3081, 56) }), func(n3082 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3082, 246) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-244", Flag: "warning", Message: "[CII-SR-244] - ChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-245] not(ram:SellerTradeParty/ram:URIUniversalCommunication/ram:CompleteNumber)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3083 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3083, 56) }), func(n3084 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3084, 251) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-245", Flag: "warning", Message: "[CII-SR-245] - CompleteNumber should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-246] not(ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:AssociatedRegisteredTax)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3085 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3085, 79) }), func(n3086 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3086, 257) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-246", Flag: "warning", Message: "[CII-SR-246] - AssociatedRegisteredTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-247] not(ram:SellerTradeParty/ram:EndPointURIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n3087 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3087, 258) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-247", Flag: "warning", Message: "[CII-SR-247] - EndPointURIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-248] not(ram:SellerTradeParty/ram:LogoAssociatedSpecifiedBinaryFile)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n3088 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3088, 259) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-248", Flag: "warning", Message: "[CII-SR-248] - LogoAssociatedSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-249] not(ram:BuyerTradeParty/ram:RoleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 55), func(n3089 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3089, 238) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-249", Flag: "warning", Message: "[CII-SR-249] - RoleCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-250] not(ram:BuyerTradeParty/ram:Description)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 55), func(n3090 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3090, 60) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-250", Flag: "warning", Message: "[CII-SR-250] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-251] not(ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:LegalClassificationCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3091 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3091, 77) }), func(n3092 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3092, 239) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-251", Flag: "warning", Message: "[CII-SR-251] - LegalClassificationCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-252] not(ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3093 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3093, 77) }), func(n3094 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3094, 54) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-252", Flag: "warning", Message: "[CII-SR-252] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-254] not(ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:PostalTradeAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3095 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3095, 77) }), func(n3096 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3096, 16) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-254", Flag: "warning", Message: "[CII-SR-254] - PostalTradeAddress should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-255] not(ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:AuthorizedLegalRegistration)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3097 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3097, 77) }), func(n3098 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3098, 240) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-255", Flag: "warning", Message: "[CII-SR-255] - AuthorizedLegalRegistration should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-256] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3099 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3099, 241) }), func(n3100 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3100, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-256", Flag: "warning", Message: "[CII-SR-256] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-257] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3101 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3101, 241) }), func(n3102 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3102, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-257", Flag: "warning", Message: "[CII-SR-257] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-258] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:JobTitle)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3103 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3103, 241) }), func(n3104 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3104, 242) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-258", Flag: "warning", Message: "[CII-SR-258] - JobTitle should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-259] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:Responsibility)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3105 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3105, 241) }), func(n3106 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3106, 243) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-259", Flag: "warning", Message: "[CII-SR-259] - Responsibility should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-260] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:PersonID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3107 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3107, 241) }), func(n3108 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3108, 244) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-260", Flag: "warning", Message: "[CII-SR-260] - PersonID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-261] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:TelephoneUniversalCommunication/ram:URIID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3109 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3109, 241) }), func(n3110 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3110, 245) }), func(n3111 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3111, 57) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-261", Flag: "warning", Message: "[CII-SR-261] - URIID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-262] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:TelephoneUniversalCommunication/ram:ChannelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3112 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3112, 241) }), func(n3113 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3113, 245) }), func(n3114 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3114, 246) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-262", Flag: "warning", Message: "[CII-SR-262] - ChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-263] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:DirectTelephoneUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3115 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3115, 241) }), func(n3116 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3116, 247) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-263", Flag: "warning", Message: "[CII-SR-263] - DirectTelephoneUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-264] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:MobileTelephoneUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3117 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3117, 241) }), func(n3118 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3118, 248) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-264", Flag: "warning", Message: "[CII-SR-264] - MobileTelephoneUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-265] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:FaxUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3119 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3119, 241) }), func(n3120 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3120, 249) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-265", Flag: "warning", Message: "[CII-SR-265] - FaxUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-266] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:EmailURIUniversalCommunication/ram:ChannelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3121 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3121, 241) }), func(n3122 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3122, 250) }), func(n3123 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3123, 246) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-266", Flag: "warning", Message: "[CII-SR-266] - ChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-267] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:EmailURIUniversalCommunication/ram:CompleteNumber)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3124 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3124, 241) }), func(n3125 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3125, 250) }), func(n3126 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3126, 251) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-267", Flag: "warning", Message: "[CII-SR-267] - CompleteNumber should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-268] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:TelexUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3127 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3127, 241) }), func(n3128 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3128, 252) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-268", Flag: "warning", Message: "[CII-SR-268] - TelexUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-269] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:VOIPUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3129 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3129, 241) }), func(n3130 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3130, 253) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-269", Flag: "warning", Message: "[CII-SR-269] - VOIPUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-270] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:InstantMessagingUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3131 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3131, 241) }), func(n3132 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3132, 254) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-270", Flag: "warning", Message: "[CII-SR-270] - InstantMessagingUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-271] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:SpecifiedNote)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3133 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3133, 241) }), func(n3134 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3134, 255) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-271", Flag: "warning", Message: "[CII-SR-271] - SpecifiedNote should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-272] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:SpecifiedContactPerson)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3135 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3135, 241) }), func(n3136 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3136, 256) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-272", Flag: "warning", Message: "[CII-SR-272] - SpecifiedContactPerson should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-273] not(ram:BuyerTradeParty/ram:URIUniversalCommunication/ram:ChannelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3137 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3137, 56) }), func(n3138 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3138, 246) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-273", Flag: "warning", Message: "[CII-SR-273] - ChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-274] not(ram:BuyerTradeParty/ram:URIUniversalCommunication/ram:CompleteNumber)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3139 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3139, 56) }), func(n3140 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3140, 251) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-274", Flag: "warning", Message: "[CII-SR-274] - CompleteNumber should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-275] not(ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:AssociatedRegisteredTax)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3141 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3141, 79) }), func(n3142 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3142, 257) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-275", Flag: "warning", Message: "[CII-SR-275] - AssociatedRegisteredTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-276] not(ram:BuyerTradeParty/ram:EndPointURIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 55), func(n3143 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3143, 258) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-276", Flag: "warning", Message: "[CII-SR-276] - EndPointURIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-277] not(ram:BuyerTradeParty/ram:LogoAssociatedSpecifiedBinaryFile)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 55), func(n3144 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3144, 259) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-277", Flag: "warning", Message: "[CII-SR-277] - LogoAssociatedSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-279] not(ram:BuyerRequisitionerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 168))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-279", Flag: "warning", Message: "[CII-SR-279] - BuyerRequisitionerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-280] not(ram:BuyerAssignedAccountantTradeParty)
	if !(!rt.Exists(ix.Children(c0, 260))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-280", Flag: "warning", Message: "[CII-SR-280] - BuyerAssignedAccountantTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-281] not(ram:SellerAssignedAccountantTradeParty)
	if !(!rt.Exists(ix.Children(c0, 261))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-281", Flag: "warning", Message: "[CII-SR-281] - SellerAssignedAccountantTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-282] not(ram:SellerTaxRepresentativeTradeParty/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n3145 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3145, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-282", Flag: "warning", Message: "[CII-SR-282] - BuyerTaxRepresentativeTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-283] not(ram:SellerTaxRepresentativeTradeParty/ram:GlobalID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n3146 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3146, 64) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-283", Flag: "warning", Message: "[CII-SR-283] - GlobalID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-284] not(ram:SellerTaxRepresentativeTradeParty/ram:RoleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n3147 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3147, 238) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-284", Flag: "warning", Message: "[CII-SR-284] - RoleCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-285] not(ram:SellerTaxRepresentativeTradeParty/ram:Description)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n3148 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3148, 60) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-285", Flag: "warning", Message: "[CII-SR-285] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-286] not(ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedLegalOrganization)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n3149 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3149, 77) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-286", Flag: "warning", Message: "[CII-SR-286] - SpecifiedLegalOrganization should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-287] not(ram:SellerTaxRepresentativeTradeParty/ram:DefinedTradeContact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n3150 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3150, 241) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-287", Flag: "warning", Message: "[CII-SR-287] - DefinedTradeContact should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-288] not(ram:SellerTaxRepresentativeTradeParty/ram:URIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n3151 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3151, 56) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-288", Flag: "warning", Message: "[CII-SR-288] - URIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-289] not(ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:AssociatedRegisteredTax)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 80), func(n3152 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3152, 79) }), func(n3153 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3153, 257) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-289", Flag: "warning", Message: "[CII-SR-289] - AssociatedRegisteredTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-290] not(ram:SellerTaxRepresentativeTradeParty/ram:EndPointURIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n3154 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3154, 258) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-290", Flag: "warning", Message: "[CII-SR-290] - EndPointURIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-291] not(ram:SellerTaxRepresentativeTradeParty/ram:LogoAssociatedSpecifiedBinaryFile)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n3155 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3155, 259) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-291", Flag: "warning", Message: "[CII-SR-291] - LogoAssociatedSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-292] not(ram:ProductEndUserTradeParty)
	if !(!rt.Exists(ix.Children(c0, 262))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-292", Flag: "warning", Message: "[CII-SR-292] - ProductEndUserTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-FREXT-SR-293] not(ram:ApplicableTradeDeliveryTerms) or (not(ram:ApplicableTradeDeliveryTerms/*[not(self::ram:DeliveryTypeCode or self::ram:RelevantTradeLocation)]) and not(ram:ApplicableTradeDeliveryTerms/ram:RelevantTradeLocation/*[not(self::ram:Name)]))
	if !(!rt.Exists(ix.Children(c0, 169)) || (!rt.Exists(rt.FlatMap(ix.Children(c0, 169), func(n3156 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(d.Children(n3156), func(x3157 rt.Node) bool { return d.IsElem(x3157) }), func(p3158 rt.Node) bool {
			return !(rt.Exists(rt.Filter(rt.Once(p3158), func(x3159 rt.Node) bool { return (ix.Code(x3159) == 170) })) || rt.Exists(rt.Filter(rt.Once(p3158), func(x3160 rt.Node) bool { return (ix.Code(x3160) == 171) })))
		})
	})) && !rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 169), func(n3161 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3161, 171) }), func(n3162 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(d.Children(n3162), func(x3163 rt.Node) bool { return d.IsElem(x3163) }), func(p3164 rt.Node) bool {
			return !rt.Exists(rt.Filter(rt.Once(p3164), func(x3165 rt.Node) bool { return (ix.Code(x3165) == 54) }))
		})
	})))) {
		*out = append(*out, rt.ValidationError{ID: "CII-FREXT-SR-293", Flag: "warning", Message: "[CII-SR-293] - ApplicableTradeDeliveryTerms should not be present except for ram:DeliveryTypeCode for INCOTERMS Document level and location on ram:ApplicableTradeDeliveryTerms/ram:RelevantTradeLocation/cbc:Name", Location: d.Location(c0)})
	}
	// [CII-SR-294] not(ram:SellerOrderReferencedDocument/ram:LineID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 263), func(n3166 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3166, 62) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-294", Flag: "warning", Message: "[CII-SR-294] - LineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-295] not(ram:BuyerOrderReferencedDocument/ram:LineID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 264), func(n3167 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3167, 62) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-295", Flag: "warning", Message: "[CII-SR-295] - LineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-296] not(ram:QuotationReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 172))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-296", Flag: "warning", Message: "[CII-SR-296] - QuotationReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-297] not(ram:OrderResponseReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 265))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-297", Flag: "warning", Message: "[CII-SR-297] - OrderResponseReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-298] not(ram:ContractReferencedDocument/ram:LineID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 173), func(n3168 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3168, 62) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-298", Flag: "warning", Message: "[CII-SR-298] - LineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-299] not(ram:DemandForecastReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 174))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-299", Flag: "warning", Message: "[CII-SR-299] - DemandForecastReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-300] not(ram:SupplyInstructionReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 266))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-300", Flag: "warning", Message: "[CII-SR-300] - SupplyInstructionReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-301] not(ram:PromotionalDealReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 175))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-301", Flag: "warning", Message: "[CII-SR-301] - PromotionalDealReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-302] not(ram:PriceListReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 267))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-302", Flag: "warning", Message: "[CII-SR-302] - PriceListReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-303] not(ram:AdditionalReferencedDocument/ram:LineID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 3), func(n3169 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3169, 62) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-303", Flag: "warning", Message: "[CII-SR-303] - LineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-304] not(ram:RequisitionerReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 193))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-304", Flag: "warning", Message: "[CII-SR-304] - RequisitionerReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-306] not(ram:PurchaseConditionsReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 268))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-306", Flag: "warning", Message: "[CII-SR-306] - PurchaseConditionsReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-307] not(ram:SpecifiedProcuringProject/ram:Description)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 269), func(n3170 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3170, 60) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-307", Flag: "warning", Message: "[CII-SR-307] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-448] not(ram:UltimateCustomerOrderReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 196))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-448", Flag: "warning", Message: "[CII-SR-448] - UltimateCustomerOrderReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-450] (not(ram:BuyerTradeParty/ram:ID) and ram:BuyerTradeParty/ram:GlobalID) or (ram:BuyerTradeParty/ram:ID and not(ram:BuyerTradeParty/ram:GlobalID)) or (not(ram:BuyerTradeParty/ram:ID) and not(ram:BuyerTradeParty/ram:GlobalID))
	if !(((!rt.Exists(rt.FlatMap(ix.Children(c0, 55), func(n3171 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3171, 6) })) && rt.Exists(rt.FlatMap(ix.Children(c0, 55), func(n3172 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3172, 64) }))) || (rt.Exists(rt.FlatMap(ix.Children(c0, 55), func(n3173 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3173, 6) })) && !rt.Exists(rt.FlatMap(ix.Children(c0, 55), func(n3174 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3174, 64) })))) || (!rt.Exists(rt.FlatMap(ix.Children(c0, 55), func(n3175 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3175, 6) })) && !rt.Exists(rt.FlatMap(ix.Children(c0, 55), func(n3176 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3176, 64) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-450", Flag: "warning", Message: "[CII-SR-450] - Only one buyer identifier should be present (either the ID or the Global ID)", Location: d.Location(c0)})
	}
	// [CII-SR-455] ( count(ram:SellerTradeParty/ram:DefinedTradeContact)  <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 53), func(n3177 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3177, 241) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-455", Flag: "fatal", Message: "[CII-SR-455] - DefinedTradeContact of SellerTradeParty shall exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-456] ( count(ram:BuyerTradeParty/ram:DefinedTradeContact)  <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 55), func(n3178 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3178, 241) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-456", Flag: "fatal", Message: "[CII-SR-456] - DefinedTradeContact of BuyerTradeParty shall exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-457] ( count(ram:AdditionalReferencedDocument[ram:TypeCode='50'])  <= 1)
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 3), func(p3179 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p3179, 9)), "50", rt.Eq) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-457", Flag: "warning", Message: "[CII-SR-457] - IssuerAssignedID with TypeCode 50 should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-459] count(ram:SellerTradeParty/ram:URIUniversalCommunication) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 53), func(n3180 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3180, 56) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-459", Flag: "fatal", Message: "[CII-SR-459] - SellerTradeParty URIUniversalCommunication should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-460] count(ram:BuyerTradeParty/ram:URIUniversalCommunication) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 55), func(n3181 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3181, 56) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-460", Flag: "fatal", Message: "[CII-SR-460] - BuyerTradeParty URIUniversalCommunication should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-465] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:PersonName and ram:SellerTradeParty/ram:DefinedTradeContact/ram:DepartmentName)
	if !(!(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3182 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3182, 241) }), func(n3183 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3183, 270) })) && rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 53), func(n3184 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3184, 241) }), func(n3185 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3185, 271) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-465", Flag: "warning", Message: "[CII-SR-465] - Only one BT-41 element is allowed on an invoice.", Location: d.Location(c0)})
	}
	// [CII-SR-466] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:PersonName and ram:BuyerTradeParty/ram:DefinedTradeContact/ram:DepartmentName)
	if !(!(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3186 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3186, 241) }), func(n3187 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3187, 270) })) && rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 55), func(n3188 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3188, 241) }), func(n3189 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3189, 271) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-466", Flag: "warning", Message: "[CII-SR-466] - Only one BT-56 element is allowed on an invoice.", Location: d.Location(c0)})
	}
	// [CII-SR-475] count(ram:AdditionalReferencedDocument[normalize-space(ram:TypeCode) = '916']/ram:Name) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.Filter(ix.Children(c0, 3), func(p3190 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p3190, 9))), "916", rt.Eq)
	}), func(n3191 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3191, 54) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-475", Flag: "warning", Message: "[CII-SR-475] - Only one AdditionalReferencedDocument Name BT-123 is allowed with TypeCode 916.", Location: d.Location(c0)})
	}
	// [CII-SR-476] count(ram:AdditionalReferencedDocument[normalize-space(ram:TypeCode) = '916']/ram:AttachmentBinaryObject) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.Filter(ix.Children(c0, 3), func(p3192 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p3192, 9))), "916", rt.Eq)
	}), func(n3193 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3193, 272) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-476", Flag: "warning", Message: "[CII-SR-476] - Only one AdditionalReferencedDocument AttachmentBinaryObject BT-125 is allowed with TypeCode 916.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery
func m82(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool {
		p3194, ok := d.Parent(node)
		return ok && ((ix.Code(p3194) == 13) && func() bool {
			p3195, ok := d.Parent(p3194)
			return ok && ((ix.Code(p3195) == 14) && func() bool { p3196, ok := d.Parent(p3195); return ok && (p3196 == 0) }())
		}())
	}())
}

func r82(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-308] not(ram:RelatedSupplyChainConsignment)
	if !(!rt.Exists(ix.Children(c0, 206))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-308", Flag: "warning", Message: "[CII-SR-308] - RelatedSupplyChainConsignment should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-309] not(ram:ShipToTradeParty/ram:RoleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3197 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3197, 238) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-309", Flag: "warning", Message: "[CII-SR-309] - RoleCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-310] not(ram:ShipToTradeParty/ram:Description)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3198 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3198, 60) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-310", Flag: "warning", Message: "[CII-SR-310] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-311] not(ram:ShipToTradeParty/ram:SpecifiedLegalOrganization)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3199 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3199, 77) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-311", Flag: "warning", Message: "[CII-SR-311] - SpecifiedLegalOrganization should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-312] not(ram:ShipToTradeParty/ram:DefinedTradeContact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3200 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3200, 241) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-312", Flag: "warning", Message: "[CII-SR-312] - DefinedTradeContact should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-313] not(ram:ShipToTradeParty/ram:URIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3201 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3201, 56) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-313", Flag: "warning", Message: "[CII-SR-313] - URIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-314] not(ram:ShipToTradeParty/ram:SpecifiedTaxRegistration)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3202 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3202, 79) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-314", Flag: "warning", Message: "[CII-SR-314] - SpecifiedTaxRegistration should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-315] not(ram:ShipToTradeParty/ram:EndPointURIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3203 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3203, 258) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-315", Flag: "warning", Message: "[CII-SR-315] - EndPointURIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-316] not(ram:ShipToTradeParty/ram:LogoAssociatedSpecifiedBinaryFile)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3204 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3204, 259) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-316", Flag: "warning", Message: "[CII-SR-316] - LogoAssociatedSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-317] not(ram:UltimateShipToTradeParty)
	if !(!rt.Exists(ix.Children(c0, 207))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-317", Flag: "warning", Message: "[CII-SR-317] - UltimateShipToTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-318] not(ram:ShipFromTradeParty)
	if !(!rt.Exists(ix.Children(c0, 208))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-318", Flag: "warning", Message: "[CII-SR-318] - ShipFromTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-319] not(ram:ActualDespatchSupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 209))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-319", Flag: "warning", Message: "[CII-SR-319] - ActualDespatchSupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-320] not(ram:ActualPickUpSupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 210))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-320", Flag: "warning", Message: "[CII-SR-320] - ActualPickUpSupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-321] not(ram:ActualDeliverySupplyChainEvent/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 86), func(n3205 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3205, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-321", Flag: "warning", Message: "[CII-SR-321] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-322] not(ram:ActualDeliverySupplyChainEvent/ram:OccurrenceDateTime/udt:DateTime)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 86), func(n3206 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3206, 87) }), func(n3207 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3207, 99) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-322", Flag: "warning", Message: "[CII-SR-322] - DateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-323] not(ram:ActualDeliverySupplyChainEvent/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 86), func(n3208 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3208, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-323", Flag: "warning", Message: "[CII-SR-323] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-324] not(ram:ActualDeliverySupplyChainEvent/ram:Description)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 86), func(n3209 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3209, 60) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-324", Flag: "warning", Message: "[CII-SR-324] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-325] not(ram:ActualDeliverySupplyChainEvent/ram:DescriptionBinaryObject)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 86), func(n3210 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3210, 273) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-325", Flag: "warning", Message: "[CII-SR-325] - DescriptionBinaryObject should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-326] not(ram:ActualDeliverySupplyChainEvent/ram:UnitQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 86), func(n3211 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3211, 274) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-326", Flag: "warning", Message: "[CII-SR-326] - UnitQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-327] not(ram:ActualDeliverySupplyChainEvent/ram:LatestOccurrenceDateTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 86), func(n3212 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3212, 275) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-327", Flag: "warning", Message: "[CII-SR-327] - LatestOccurrenceDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-328] not(ram:ActualDeliverySupplyChainEvent/ram:EarliestOccurrenceDateTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 86), func(n3213 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3213, 276) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-328", Flag: "warning", Message: "[CII-SR-328] - EarliestOccurrenceDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-329] not(ram:ActualDeliverySupplyChainEvent/ram:OccurrenceSpecifiedPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 86), func(n3214 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3214, 277) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-329", Flag: "warning", Message: "[CII-SR-329] - OccurrenceSpecifiedPeriod should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-330] not(ram:ActualDeliverySupplyChainEvent/ram:OccurrenceLogisticsLocation)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 86), func(n3215 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3215, 278) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-330", Flag: "warning", Message: "[CII-SR-330] - OccurrenceLogisticsLocation should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-331] not(ram:ActualReceiptSupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 212))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-331", Flag: "warning", Message: "[CII-SR-331] - ActualReceiptSupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-332] not(ram:AdditionalReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 3))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-332", Flag: "warning", Message: "[CII-SR-332] - AdditionalReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-335] not(ram:DeliveryNoteReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 279))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-335", Flag: "warning", Message: "[CII-SR-335] - DeliveryNoteReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-336] not(ram:ConsumptionReportReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 213))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-336", Flag: "warning", Message: "[CII-SR-336] - ConsumptionReportReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-337] not(ram:PreviousDeliverySupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 280))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-337", Flag: "warning", Message: "[CII-SR-337] - PreviousDeliverySupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-338] not(ram:PackingListReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 214))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-338", Flag: "warning", Message: "[CII-SR-338] - PackingListReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-449] (not(ram:ShipToTradeParty/ram:ID) and ram:ShipToTradeParty/ram:GlobalID) or (ram:ShipToTradeParty/ram:ID and not(ram:ShipToTradeParty/ram:GlobalID)) or (not(ram:ShipToTradeParty/ram:ID) and not(ram:ShipToTradeParty/ram:GlobalID))
	if !(((!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3216 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3216, 6) })) && rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3217 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3217, 64) }))) || (rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3218 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3218, 6) })) && !rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3219 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3219, 64) })))) || (!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3220 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3220, 6) })) && !rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n3221 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3221, 64) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-449", Flag: "warning", Message: "[CII-SR-449] - Only one delivery to location identifier should be present (either the ID or the Global ID)", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement
func m83(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 21) && func() bool {
		p3222, ok := d.Parent(node)
		return ok && ((ix.Code(p3222) == 13) && func() bool {
			p3223, ok := d.Parent(p3222)
			return ok && ((ix.Code(p3223) == 14) && func() bool { p3224, ok := d.Parent(p3223); return ok && (p3224 == 0) }())
		}())
	}())
}

func r83(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-339] not(ram:DuePayableAmount)
	if !(!rt.Exists(ix.Children(c0, 32))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-339", Flag: "warning", Message: "[CII-SR-339] - DuePayableAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-340] not(ram:CreditorReferenceTypeCode)
	if !(!rt.Exists(ix.Children(c0, 281))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-340", Flag: "warning", Message: "[CII-SR-340] - CreditorReferenceTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-341] not(ram:CreditorReferenceType)
	if !(!rt.Exists(ix.Children(c0, 282))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-341", Flag: "warning", Message: "[CII-SR-341] - CreditorReferenceType should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-342] not(ram:CreditorReferenceIssuerID)
	if !(!rt.Exists(ix.Children(c0, 283))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-342", Flag: "warning", Message: "[CII-SR-342] - CreditorReferenceIssuerID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-344] not(ram:PaymentCurrencyCode)
	if !(!rt.Exists(ix.Children(c0, 284))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-344", Flag: "warning", Message: "[CII-SR-344] - PaymentCurrencyCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-345] not(ram:InvoiceIssuerReference)
	if !(!rt.Exists(ix.Children(c0, 216))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-345", Flag: "warning", Message: "[CII-SR-345] - InvoiceIssuerReference should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-346] not(ram:InvoiceDateTime)
	if !(!rt.Exists(ix.Children(c0, 285))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-346", Flag: "warning", Message: "[CII-SR-346] - InvoiceDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-347] not(ram:NextInvoiceDateTime)
	if !(!rt.Exists(ix.Children(c0, 286))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-347", Flag: "warning", Message: "[CII-SR-347] - NextInvoiceDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-348] not(ram:CreditReasonCode)
	if !(!rt.Exists(ix.Children(c0, 287))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-348", Flag: "warning", Message: "[CII-SR-348] - CreditReasonCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-349] not(ram:CreditReason)
	if !(!rt.Exists(ix.Children(c0, 288))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-349", Flag: "warning", Message: "[CII-SR-349] - CreditReason should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-364] not(ram:PayeeTradeParty/ram:LogoAssociatedSpecifiedBinaryFile)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 76), func(n3225 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3225, 259) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-364", Flag: "warning", Message: "[CII-SR-364] - LogoAssociatedSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-451] (not(ram:PayeeTradeParty/ram:ID) and ram:PayeeTradeParty/ram:GlobalID) or (ram:PayeeTradeParty/ram:ID and not(ram:PayeeTradeParty/ram:GlobalID)) or (not(ram:PayeeTradeParty/ram:ID) and not(ram:PayeeTradeParty/ram:GlobalID))
	if !(((!rt.Exists(rt.FlatMap(ix.Children(c0, 76), func(n3226 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3226, 6) })) && rt.Exists(rt.FlatMap(ix.Children(c0, 76), func(n3227 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3227, 64) }))) || (rt.Exists(rt.FlatMap(ix.Children(c0, 76), func(n3228 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3228, 6) })) && !rt.Exists(rt.FlatMap(ix.Children(c0, 76), func(n3229 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3229, 64) })))) || (!rt.Exists(rt.FlatMap(ix.Children(c0, 76), func(n3230 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3230, 6) })) && !rt.Exists(rt.FlatMap(ix.Children(c0, 76), func(n3231 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3231, 64) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-451", Flag: "warning", Message: "[CII-SR-451] - Only one payee identifier should be present (either the ID or the Global ID)", Location: d.Location(c0)})
	}
	// [CII-FREXT-SR-366] not(ram:TaxApplicableTradeCurrencyExchange)         or (every $n in ram:TaxApplicableTradeCurrencyExchange/* satisfies (local-name($n) = ('SourceCurrencyCode', 'TargetCurrencyCode', 'ConversionRate', 'ConversionRateDateTime')))
	if !(!rt.Exists(ix.Children(c0, 289)) || rt.All(rt.FlatMap(ix.Children(c0, 289), func(n3232 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n3232), func(x3233 rt.Node) bool { return d.IsElem(x3233) })
	}), func(v3234 rt.Node) bool {
		return rt.AnyStr(rt.Of("SourceCurrencyCode", "TargetCurrencyCode", "ConversionRate", "ConversionRateDateTime"), func() string {
			if n, ok := rt.First(rt.Once(v3234)); ok {
				return d.LocalName(n)
			}
			return ""
		}(), rt.Flip(rt.Eq))
	})) {
		*out = append(*out, rt.ValidationError{ID: "CII-FREXT-SR-366", Flag: "warning", Message: "[CII-FREXT-SR-366] - This value in TaxApplicableTradeCurrencyExchange should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-367] not(ram:InvoiceApplicableTradeCurrencyExchange)
	if !(!rt.Exists(ix.Children(c0, 290))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-367", Flag: "warning", Message: "[CII-SR-367] - InvoiceApplicableTradeCurrencyExchange should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-368] not(ram:PaymentApplicableTradeCurrencyExchange)
	if !(!rt.Exists(ix.Children(c0, 291))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-368", Flag: "warning", Message: "[CII-SR-368] - PaymentApplicableTradeCurrencyExchange should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-369] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PaymentChannelCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 8), func(n3235 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3235, 292) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-369", Flag: "warning", Message: "[CII-SR-369] - PaymentChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-370] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:GuaranteeMethodCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 8), func(n3236 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3236, 293) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-370", Flag: "warning", Message: "[CII-SR-370] - GuaranteeMethodCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-371] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PaymentMethodCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 8), func(n3237 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3237, 294) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-371", Flag: "warning", Message: "[CII-SR-371] - PaymentMethodCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-443] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 8), func(n3238 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3238, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-443", Flag: "warning", Message: "[CII-SR-443] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-372] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:MicrochipIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3239 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3239, 5) }), func(n3240 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3240, 295) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-372", Flag: "warning", Message: "[CII-SR-372] - MicrochipIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-373] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3241 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3241, 5) }), func(n3242 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3242, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-373", Flag: "warning", Message: "[CII-SR-373] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-375] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:ExpiryDate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3243 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3243, 5) }), func(n3244 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3244, 296) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-375", Flag: "warning", Message: "[CII-SR-375] - ExpiryDate should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-376] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:VerificationNumeric)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3245 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3245, 5) }), func(n3246 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3246, 297) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-376", Flag: "warning", Message: "[CII-SR-376] - VerificationNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-377] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:ValidFromDateTime)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3247 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3247, 5) }), func(n3248 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3248, 298) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-377", Flag: "warning", Message: "[CII-SR-377] - ValidFromDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-378] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:CreditLimitAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3249 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3249, 5) }), func(n3250 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3250, 299) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-378", Flag: "warning", Message: "[CII-SR-378] - CreditLimitAmountshould not be present", Location: d.Location(c0)})
	}
	// [CII-SR-379] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:CreditAvailableAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3251 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3251, 5) }), func(n3252 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3252, 300) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-379", Flag: "warning", Message: "[CII-SR-379] - CreditAvailableAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-380] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:InterestRatePercent)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3253 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3253, 5) }), func(n3254 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3254, 301) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-380", Flag: "warning", Message: "[CII-SR-380] - InterestRatePercent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-381] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:Description)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3255 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3255, 5) }), func(n3256 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3256, 60) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-381", Flag: "warning", Message: "[CII-SR-381] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-382] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PayerPartyDebtorFinancialAccount/ram:AccountName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3257 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3257, 302) }), func(n3258 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3258, 303) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-382", Flag: "warning", Message: "[CII-SR-382] - AccountName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-444] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PayerPartyDebtorFinancialAccount/ram:ProprietaryID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3259 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3259, 302) }), func(n3260 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3260, 11) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-444", Flag: "warning", Message: "[CII-SR-444] - ProprietaryID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-384] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PayerSpecifiedDebtorFinancialInstitution/ram:ClearingSystemName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3261 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3261, 90) }), func(n3262 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3262, 304) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-384", Flag: "warning", Message: "[CII-SR-384] - ClearingSystemName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-385] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PayerSpecifiedDebtorFinancialInstitution/ram:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3263 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3263, 90) }), func(n3264 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3264, 54) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-385", Flag: "warning", Message: "[CII-SR-385] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-386] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PayerSpecifiedDebtorFinancialInstitution/ram:LocationFinancialInstitutionAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n3265 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3265, 90) }), func(n3266 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3266, 305) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-386", Flag: "warning", Message: "[CII-SR-386] - LocationFinancialInstitutionAddress should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-388] not(ram:SpecifiedTradeAllowanceCharge/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3267 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3267, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-388", Flag: "warning", Message: "[CII-SR-388] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-389] not(ram:SpecifiedTradeAllowanceCharge/ram:SequenceNumeric)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3268 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3268, 182) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-389", Flag: "warning", Message: "[CII-SR-389] - SequenceNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-390] not(ram:SpecifiedTradeAllowanceCharge/ram:BasisQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3269 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3269, 184) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-390", Flag: "warning", Message: "[CII-SR-390] - BasisQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-391] not(ram:SpecifiedTradeAllowanceCharge/ram:PrepaidIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3270 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3270, 185) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-391", Flag: "warning", Message: "[CII-SR-391] - PrepaidIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-392] not(ram:SpecifiedTradeAllowanceCharge/ram:UnitBasisAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3271 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3271, 186) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-392", Flag: "warning", Message: "[CII-SR-392] - UnitBasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-393] not(ram:SpecifiedTradeAllowanceCharge/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3272 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3272, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-393", Flag: "warning", Message: "[CII-SR-393] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-394] not(ram:SpecifiedTradeAllowanceCharge/ram:ActualTradeCurrencyExchange)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n3273 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3273, 187) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-394", Flag: "warning", Message: "[CII-SR-394] - ActualTradeCurrencyExchange should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-395] not(ram:SubtotalCalculatedTradeTax)
	if !(!rt.Exists(ix.Children(c0, 220))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-395", Flag: "warning", Message: "[CII-SR-395] - SubtotalCalculatedTradeTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-396] not(ram:SpecifiedLogisticsServiceCharge)
	if !(!rt.Exists(ix.Children(c0, 43))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-396", Flag: "warning", Message: "[CII-SR-396] - SpecifiedLogisticsServiceCharge should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-397] not(ram:SpecifiedTradePaymentTerms/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 58), func(n3274 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3274, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-397", Flag: "warning", Message: "[CII-SR-397] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-398] not(ram:SpecifiedTradePaymentTerms/ram:FromEventCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 58), func(n3275 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3275, 306) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-398", Flag: "warning", Message: "[CII-SR-398] - FromEventCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-399] not(ram:SpecifiedTradePaymentTerms/ram:SettlementPeriodMeasure)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 58), func(n3276 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3276, 307) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-399", Flag: "warning", Message: "[CII-SR-399] - SettlementPeriodMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-400] not(ram:SpecifiedTradePaymentTerms/ram:DueDateDateTime/udt:DateTime)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 58), func(n3277 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3277, 59) }), func(n3278 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3278, 99) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-400", Flag: "warning", Message: "[CII-SR-400] - DateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-401] not(ram:SpecifiedTradePaymentTerms/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 58), func(n3279 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3279, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-401", Flag: "warning", Message: "[CII-SR-401] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-402] not(ram:SpecifiedTradePaymentTerms/ram:InstructionTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 58), func(n3280 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3280, 308) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-402", Flag: "warning", Message: "[CII-SR-402] - InstructionTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-404] not(ram:SpecifiedTradePaymentTerms/ram:PartialPaymentPercent)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 58), func(n3281 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3281, 309) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-404", Flag: "warning", Message: "[CII-SR-404] - PartialPaymentPercent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-405] not(ram:SpecifiedTradePaymentTerms/ram:PaymentMeansID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 58), func(n3282 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3282, 310) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-405", Flag: "warning", Message: "[CII-SR-405] - PaymentMeansID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-406] not(ram:SpecifiedTradePaymentTerms/ram:PartialPaymentAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 58), func(n3283 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3283, 311) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-406", Flag: "warning", Message: "[CII-SR-406] - PartialPaymentAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-407] not(ram:SpecifiedTradePaymentTerms/ram:ApplicableTradePaymentPenaltyTerms)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 58), func(n3284 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3284, 312) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-407", Flag: "warning", Message: "[CII-SR-407] - ApplicableTradePaymentPenaltyTerms should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-408] not(ram:SpecifiedTradePaymentTerms/ram:ApplicableTradePaymentDiscountTerms)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 58), func(n3285 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3285, 313) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-408", Flag: "warning", Message: "[CII-SR-408] - ApplicableTradePaymentDiscountTerms should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-409] not(ram:SpecifiedTradePaymentTerms/ram:PayeeTradeParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 58), func(n3286 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3286, 76) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-409", Flag: "warning", Message: "[CII-SR-409] - PayeeTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-421] not(ram:SpecifiedFinancialAdjustment)
	if !(!rt.Exists(ix.Children(c0, 228))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-421", Flag: "warning", Message: "[CII-SR-421] - SpecifiedFinancialAdjustment should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-423] not(ram:ProFormaInvoiceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 314))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-423", Flag: "warning", Message: "[CII-SR-423] - ProFormaInvoiceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-424] not(ram:LetterOfCreditReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 315))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-424", Flag: "warning", Message: "[CII-SR-424] - LetterOfCreditReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-425] not(ram:FactoringAgreementReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 316))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-425", Flag: "warning", Message: "[CII-SR-425] - FactoringAgreementReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-426] not(ram:FactoringListReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 317))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-426", Flag: "warning", Message: "[CII-SR-426] - FactoringListReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-427] not(ram:PayableSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 229))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-427", Flag: "warning", Message: "[CII-SR-427] - PayableSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-428] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:SetTriggerCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 230), func(n3287 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3287, 231) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-428", Flag: "warning", Message: "[CII-SR-428] - SetTriggerCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-429] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 230), func(n3288 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3288, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-429", Flag: "warning", Message: "[CII-SR-429] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-430] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:AmountTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 230), func(n3289 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3289, 232) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-430", Flag: "warning", Message: "[CII-SR-430] - AmountTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-431] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:Name)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 230), func(n3290 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3290, 54) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-431", Flag: "warning", Message: "[CII-SR-431] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-432] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:CostReferenceDimensionPattern)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 230), func(n3291 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3291, 233) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-432", Flag: "warning", Message: "[CII-SR-432] - CostReferenceDimensionPattern should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-433] not(ram:PurchaseSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 234))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-433", Flag: "warning", Message: "[CII-SR-433] - PurchaseSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-434] not(ram:SalesSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 235))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-434", Flag: "warning", Message: "[CII-SR-434] - SalesSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-435] not(ram:SpecifiedTradeSettlementFinancialCard)
	if !(!rt.Exists(ix.Children(c0, 236))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-435", Flag: "warning", Message: "[CII-SR-435] - SpecifiedTradeSettlementFinancialCard should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-436] not(ram:SpecifiedAdvancePayment)
	if !(!rt.Exists(ix.Children(c0, 318))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-436", Flag: "warning", Message: "[CII-SR-436] - SpecifiedAdvancePayment should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-437] not(ram:UltimatePayeeTradeParty)
	if !(!rt.Exists(ix.Children(c0, 319))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-437", Flag: "warning", Message: "[CII-SR-437] - UltimatePayeeTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-452] count(ram:SpecifiedTradePaymentTerms) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 58)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-452", Flag: "warning", Message: "[CII-SR-452] - Only one SpecifiedTradePaymentTerms should be present", Location: d.Location(c0)})
	}
	// [CII-SR-453] count(ram:SpecifiedTradePaymentTerms/ram:Description) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 58), func(n3292 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3292, 60) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-453", Flag: "warning", Message: "[CII-SR-453] - Only one SpecifiedTradePaymentTerms Description should be present", Location: d.Location(c0)})
	}
	// [CII-SR-461] count(ram:ApplicableTradeTax/ram:TaxPointDate) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 61), func(n3293 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3293, 88) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-461", Flag: "fatal", Message: "[CII-SR-461] - Only one TaxPointDate shall be present", Location: d.Location(c0)})
	}
	// [CII-SR-462] count(//ram:ApplicableTradeTax/ram:DueDateTypeCode) = 0 or count(distinct-values(//ram:ApplicableTradeTax/ram:DueDateTypeCode)) = 1
	if !(rt.CmpNum(rt.Count(g.h148()), rt.DecInt(0), rt.Eq) || rt.CmpNum(rt.Count(rt.Distinct(d.Strings(g.h149()))), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-462", Flag: "fatal", Message: "[CII-SR-462] - Only one DueDateTypeCode shall be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation
func m84(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && func() bool {
		p3296, ok := d.Parent(node)
		return ok && ((ix.Code(p3296) == 21) && func() bool {
			p3297, ok := d.Parent(p3296)
			return ok && ((ix.Code(p3297) == 13) && func() bool {
				p3298, ok := d.Parent(p3297)
				return ok && ((ix.Code(p3298) == 14) && func() bool { p3299, ok := d.Parent(p3298); return ok && (p3299 == 0) }())
			}())
		}())
	}())
}

func r84(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-411] not(ram:InformationAmount)
	if !(!rt.Exists(ix.Children(c0, 221))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-411", Flag: "warning", Message: "[CII-SR-411] - InformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-412] not(ram:TotalDiscountAmount)
	if !(!rt.Exists(ix.Children(c0, 320))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-412", Flag: "warning", Message: "[CII-SR-412] - TotalDiscountAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-413] not(ram:TotalAllowanceChargeAmount)
	if !(!rt.Exists(ix.Children(c0, 222))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-413", Flag: "warning", Message: "[CII-SR-413] - TotalAllowanceChargeAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-414] not(ram:RetailValueExcludingTaxInformationAmount)
	if !(!rt.Exists(ix.Children(c0, 321))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-414", Flag: "warning", Message: "[CII-SR-414] - RetailValueExcludingTaxInformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-415] not(ram:TotalDepositFeeInformationAmount)
	if !(!rt.Exists(ix.Children(c0, 322))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-415", Flag: "warning", Message: "[CII-SR-415] - TotalDepositFeeInformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-416] not(ram:ProductValueExcludingTobaccoTaxInformationAmount)
	if !(!rt.Exists(ix.Children(c0, 323))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-416", Flag: "warning", Message: "[CII-SR-416] - ProductValueExcludingTobaccoTaxInformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-417] not(ram:TotalRetailValueInformationAmount)
	if !(!rt.Exists(ix.Children(c0, 223))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-417", Flag: "warning", Message: "[CII-SR-417] - TotalRetailValueInformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-418] not(ram:GrossLineTotalAmount)
	if !(!rt.Exists(ix.Children(c0, 224))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-418", Flag: "warning", Message: "[CII-SR-418] - GrossLineTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-419] not(ram:NetLineTotalAmount)
	if !(!rt.Exists(ix.Children(c0, 225))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-419", Flag: "warning", Message: "[CII-SR-419] - NetLineTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-420] not(ram:NetIncludingTaxesLineTotalAmount)
	if !(!rt.Exists(ix.Children(c0, 226))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-420", Flag: "warning", Message: "[CII-SR-420] - NetIncludingTaxesLineTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-477] count(ram:LineTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 29)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-477", Flag: "fatal", Message: "[CII-SR-477] - LineTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-478] count(ram:ChargeTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 42)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-478", Flag: "fatal", Message: "[CII-SR-478] - ChargeTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-479] count(ram:AllowanceTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 41)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-479", Flag: "fatal", Message: "[CII-SR-479] - AllowanceTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-480] count(ram:TaxBasisTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 30)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-480", Flag: "fatal", Message: "[CII-SR-480] - TaxBasisTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-481] count(ram:RoundingAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 46)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-481", Flag: "fatal", Message: "[CII-SR-481] - RoundingAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-482] count(ram:GrandTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 31)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-482", Flag: "fatal", Message: "[CII-SR-482] - GrandTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-483] count(ram:InformationAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 221)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-483", Flag: "fatal", Message: "[CII-SR-483] - InformationAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-484] count(ram:TotalPrepaidAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 45)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-484", Flag: "fatal", Message: "[CII-SR-484] - TotalPrepaidAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-485] count(ram:TotalDiscountAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 320)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-485", Flag: "fatal", Message: "[CII-SR-485] - TotalDiscountAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-486] count(ram:TotalAllowanceChargeAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 222)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-486", Flag: "fatal", Message: "[CII-SR-486] - TotalAllowanceChargeAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-487] count(ram:DuePayableAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 32)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-487", Flag: "fatal", Message: "[CII-SR-487] - DuePayableAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-488] count(ram:RetailValueExcludingTaxInformationAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 321)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-488", Flag: "fatal", Message: "[CII-SR-488] - RetailValueExcludingTaxInformationAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-489] count(ram:TotalDepositFeeInformationAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 322)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-489", Flag: "fatal", Message: "[CII-SR-489] - TotalDepositFeeInformationAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-490] count(ram:ProductValueExcludingTobaccoTaxInformationAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 323)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-490", Flag: "fatal", Message: "[CII-SR-490] - ProductValueExcludingTobaccoTaxInformationAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-491] count(ram:TotalRetailValueInformationAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 223)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-491", Flag: "fatal", Message: "[CII-SR-491] - TotalRetailValueInformationAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-492] count(ram:GrossLineTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 224)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-492", Flag: "fatal", Message: "[CII-SR-492] - GrossLineTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-493] count(ram:NetLineTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 225)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-493", Flag: "fatal", Message: "[CII-SR-493] - NetLineTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-494] count(ram:NetIncludingTaxesLineTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 226)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-494", Flag: "fatal", Message: "[CII-SR-494] - NetIncludingTaxesLineTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice
func m85(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool { p3300, ok := d.Parent(node); return ok && (p3300 == 0) }())
}

func r85(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-013] not(@languageID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "languageID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-013", Flag: "fatal", Message: "[CII-DT-013] - languageID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-014] not(@languageLocaleID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "languageLocaleID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-014", Flag: "fatal", Message: "[CII-DT-014] - languageLocaleID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-438] not(ram:ValuationBreakdownStatement)
	if !(!rt.Exists(ix.Children(c0, 324))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-438", Flag: "warning", Message: "[CII-SR-438] - ValuationBreakdownStatement should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-467] count(//ram:SpecifiedTradeSettlementPaymentMeans/ram:TypeCode[normalize-space(.) != normalize-space((//ram:SpecifiedTradeSettlementPaymentMeans/ram:TypeCode)[1])]) = 0
	if !(rt.CmpNum(rt.Count(g.h150()), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-467", Flag: "fatal", Message: "[CII-SR-467] - All Payment means type codes (BT-81) shall have the same value across all SpecifiedTradeSettlementPaymentMeans.", Location: d.Location(c0)})
	}
	// [CII-SR-468] count(//ram:SpecifiedTradeSettlementPaymentMeans/ram:Information[normalize-space(.) != normalize-space((//ram:SpecifiedTradeSettlementPaymentMeans/ram:Information)[1])]) = 0
	if !(rt.CmpNum(rt.Count(g.h151()), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-468", Flag: "fatal", Message: "[CII-SR-468] - All Payment means texts (BT-82) shall have the same value across all SpecifiedTradeSettlementPaymentMeans.", Location: d.Location(c0)})
	}
	// [CII-SR-469] count(//ram:ApplicableHeaderTradeSettlement/ram:PaymentReference) <= 1
	if !(rt.CmpNum(rt.Count(g.h152()), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-469", Flag: "fatal", Message: "[CII-SR-469] - Payment reference (BT-83) shall occur at most once in the document.", Location: d.Location(c0)})
	}
}

// contexte : //*[ends-with(name(), 'DocumentContextParameter')]
func m86(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (d.IsElem(node) && strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "DocumentContextParameter"))
}

func r86(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-04] not(ram:Value)
	if !(!rt.Exists(ix.Children(c0, 74))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-04", Flag: "warning", Message: "[CII-SR-004] - Value should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-05] not(ram:SpecifiedDocumentVersion)
	if !(!rt.Exists(ix.Children(c0, 326))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-05", Flag: "warning", Message: "[CII-SR-005] - SpecifiedDocumentVersion should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocumentContext/ram:GuidelineSpecifiedDocumentContextParameter/ram:ID |            /rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:ID |            /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:AssociatedDocumentLineDocument/ram:LineID |            /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedTradeProduct/ram:SellerAssignedID
func m87(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool {
		p3308, ok := d.Parent(node)
		return ok && ((ix.Code(p3308) == 48) && func() bool {
			p3309, ok := d.Parent(p3308)
			return ok && ((ix.Code(p3309) == 47) && func() bool {
				p3310, ok := d.Parent(p3309)
				return ok && ((ix.Code(p3310) == 14) && func() bool { p3311, ok := d.Parent(p3310); return ok && (p3311 == 0) }())
			}())
		}())
	}()) || ((ix.Code(node) == 6) && func() bool {
		p3312, ok := d.Parent(node)
		return ok && ((ix.Code(p3312) == 49) && func() bool {
			p3313, ok := d.Parent(p3312)
			return ok && ((ix.Code(p3313) == 14) && func() bool { p3314, ok := d.Parent(p3313); return ok && (p3314 == 0) }())
		}())
	}()) || ((ix.Code(node) == 62) && func() bool {
		p3315, ok := d.Parent(node)
		return ok && ((ix.Code(p3315) == 37) && func() bool {
			p3316, ok := d.Parent(p3315)
			return ok && ((ix.Code(p3316) == 36) && func() bool {
				p3317, ok := d.Parent(p3316)
				return ok && ((ix.Code(p3317) == 13) && func() bool {
					p3318, ok := d.Parent(p3317)
					return ok && ((ix.Code(p3318) == 14) && func() bool { p3319, ok := d.Parent(p3318); return ok && (p3319 == 0) }())
				}())
			}())
		}())
	}()) || ((ix.Code(node) == 327) && func() bool {
		p3320, ok := d.Parent(node)
		return ok && ((ix.Code(p3320) == 63) && func() bool {
			p3321, ok := d.Parent(p3320)
			return ok && ((ix.Code(p3321) == 36) && func() bool {
				p3322, ok := d.Parent(p3321)
				return ok && ((ix.Code(p3322) == 13) && func() bool {
					p3323, ok := d.Parent(p3322)
					return ok && ((ix.Code(p3323) == 14) && func() bool { p3324, ok := d.Parent(p3323); return ok && (p3324 == 0) }())
				}())
			}())
		}())
	}())
}

func r87(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-001] not(@schemeName)
	if !(!rt.Exists(d.AttrSeq(c0, "", "schemeName"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-001", Flag: "fatal", Message: "[CII-DT-001] - schemeName should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-002] not(@schemeAgencyName)
	if !(!rt.Exists(d.AttrSeq(c0, "", "schemeAgencyName"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-002", Flag: "fatal", Message: "[CII-DT-002] - schemeAgencyName should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-003] not(@schemeDataURI)
	if !(!rt.Exists(d.AttrSeq(c0, "", "schemeDataURI"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-003", Flag: "fatal", Message: "[CII-DT-003] - schemeDataURI should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-004] not(@schemeURI)
	if !(!rt.Exists(d.AttrSeq(c0, "", "schemeURI"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-004", Flag: "fatal", Message: "[CII-DT-004] - schemeURI should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-005] not(@schemeID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-005", Flag: "fatal", Message: "[CII-DT-005] - schemeID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-006] not(@schemeAgencyID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "schemeAgencyID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-006", Flag: "fatal", Message: "[CII-DT-006] - schemeAgencyID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-007] not(@schemeVersionID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "schemeVersionID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-007", Flag: "fatal", Message: "[CII-DT-007] - schemeVersionID should not be present", Location: d.Location(c0)})
	}
}

// contexte : //ram:*[ends-with(name(), 'ID')]
func m88(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((d.IsElem(node) && d.NS(node) == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100") && strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "ID"))
}

func r88(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-101] not(@schemeName)
	if !(!rt.Exists(d.AttrSeq(c0, "", "schemeName"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-101", Flag: "fatal", Message: "[CII-DT-101] - schemeName should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-102] not(@schemeAgencyName)
	if !(!rt.Exists(d.AttrSeq(c0, "", "schemeAgencyName"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-102", Flag: "fatal", Message: "[CII-DT-102] - schemeAgencyName should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-103] not(@schemeDataURI)
	if !(!rt.Exists(d.AttrSeq(c0, "", "schemeDataURI"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-103", Flag: "fatal", Message: "[CII-DT-103] - schemeDataURI should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-104] not(@schemeURI)
	if !(!rt.Exists(d.AttrSeq(c0, "", "schemeURI"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-104", Flag: "fatal", Message: "[CII-DT-104] - schemeURI should not be present", Location: d.Location(c0)})
	}
}

// contexte : //ram:TypeCode
func m89(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 9)
}

func r89(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-008] not(@name)
	if !(!rt.Exists(d.AttrSeq(c0, "", "name"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-008", Flag: "fatal", Message: "[CII-DT-008] - name should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-009] not(@listURI)
	if !(!rt.Exists(d.AttrSeq(c0, "", "listURI"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-009", Flag: "fatal", Message: "[CII-DT-009] - listURI should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:TypeCode
func m90(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p3325, ok := d.Parent(node)
		return ok && ((ix.Code(p3325) == 49) && func() bool {
			p3326, ok := d.Parent(p3325)
			return ok && ((ix.Code(p3326) == 14) && func() bool { p3327, ok := d.Parent(p3326); return ok && (p3327 == 0) }())
		}())
	}())
}

func r90(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-010] not(@listID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "listID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-010", Flag: "fatal", Message: "[CII-DT-010] - listID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-011] not(@listAgencyID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "listAgencyID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-011", Flag: "fatal", Message: "[CII-DT-011] - listAgencyID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-012] not(@listVersionID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "listVersionID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-012", Flag: "fatal", Message: "[CII-DT-012] - listVersionID should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode
func m91(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && func() bool {
		p3328, ok := d.Parent(node)
		return ok && ((ix.Code(p3328) == 61) && func() bool {
			p3329, ok := d.Parent(p3328)
			return ok && ((ix.Code(p3329) == 39) && func() bool {
				p3330, ok := d.Parent(p3329)
				return ok && ((ix.Code(p3330) == 36) && func() bool {
					p3331, ok := d.Parent(p3330)
					return ok && ((ix.Code(p3331) == 13) && func() bool {
						p3332, ok := d.Parent(p3331)
						return ok && ((ix.Code(p3332) == 14) && func() bool { p3333, ok := d.Parent(p3332); return ok && (p3333 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r91(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-045] not(@listID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "listID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-045", Flag: "warning", Message: "[CII-DT-045] - @listID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-046] not(@listAgencyID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "listAgencyID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-046", Flag: "warning", Message: "[CII-DT-046] - @listAgencyID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-047] not(@listVersionID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "listVersionID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-047", Flag: "warning", Message: "[CII-DT-047] - @listVersionID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-048] not(@listURI)
	if !(!rt.Exists(d.AttrSeq(c0, "", "listURI"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-048", Flag: "warning", Message: "[CII-DT-048] - @listURI should not be present", Location: d.Location(c0)})
	}
}

// contexte : //ram:*[ends-with(name(), 'ReferencedDocument')]
func m92(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((d.IsElem(node) && d.NS(node) == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100") && strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "ReferencedDocument"))
}

func r92(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-015] not(ram:URIID) or (self::ram:AdditionalReferencedDocument and ram:TypeCode='916')
	if !(!rt.Exists(ix.Children(c0, 57)) || (rt.Exists(rt.Filter(rt.Once(c0), func(x3334 rt.Node) bool { return (ix.Code(x3334) == 3) })) && rt.AnyStr(d.Strings(ix.Children(c0, 9)), "916", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-015", Flag: "fatal", Message: "[CII-DT-015] - URIID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-016] not(ram:StatusCode)
	if !(!rt.Exists(ix.Children(c0, 328))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-016", Flag: "fatal", Message: "[CII-DT-016] - StatusCode should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-017] not(ram:CopyIndicator)
	if !(!rt.Exists(ix.Children(c0, 100))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-017", Flag: "fatal", Message: "[CII-DT-017] - CopyIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-EXT-DT-018] not(ram:TypeCode) or (self::ram:AdditionalReferencedDocument) and (ram:TypeCode='50' or ram:TypeCode='130' or ram:TypeCode='916') or self::ram:InvoiceReferencedDocument
	if !((!rt.Exists(ix.Children(c0, 9)) || (rt.Exists(rt.Filter(rt.Once(c0), func(x3335 rt.Node) bool { return (ix.Code(x3335) == 3) })) && ((rt.AnyStr(d.Strings(ix.Children(c0, 9)), "50", rt.Eq) || rt.AnyStr(d.Strings(ix.Children(c0, 9)), "130", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 9)), "916", rt.Eq)))) || rt.Exists(rt.Filter(rt.Once(c0), func(x3336 rt.Node) bool { return (ix.Code(x3336) == 78) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-EXT-DT-018", Flag: "fatal", Message: "[CII-EXT-DT-018] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-019] not(ram:GlobalID)
	if !(!rt.Exists(ix.Children(c0, 64))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-019", Flag: "fatal", Message: "[CII-DT-019] - GlobalID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-020] not(ram:RevisionID)
	if !(!rt.Exists(ix.Children(c0, 107))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-020", Flag: "fatal", Message: "[CII-DT-020] - RevisionID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-021] not(ram:Name) or (self::ram:AdditionalReferencedDocument and ram:TypeCode='916')
	if !(!rt.Exists(ix.Children(c0, 54)) || (rt.Exists(rt.Filter(rt.Once(c0), func(x3337 rt.Node) bool { return (ix.Code(x3337) == 3) })) && rt.AnyStr(d.Strings(ix.Children(c0, 9)), "916", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-021", Flag: "fatal", Message: "[CII-DT-021] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-022] not(ram:AttachmentBinaryObject) or (self::ram:AdditionalReferencedDocument and ram:TypeCode='916')
	if !(!rt.Exists(ix.Children(c0, 272)) || (rt.Exists(rt.Filter(rt.Once(c0), func(x3338 rt.Node) bool { return (ix.Code(x3338) == 3) })) && rt.AnyStr(d.Strings(ix.Children(c0, 9)), "916", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-022", Flag: "fatal", Message: "[CII-DT-022] - AttachmentBinaryObject should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-023] not(ram:Information)
	if !(!rt.Exists(ix.Children(c0, 325))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-023", Flag: "fatal", Message: "[CII-DT-023] - Information should not be present", Location: d.Location(c0)})
	}
	// [CII-FREXT-DT-024] not(ram:ReferenceTypeCode) or (self::ram:AdditionalReferencedDocument and ram:TypeCode='130') or (self::ram:ContractReferencedDocument)
	if !((!rt.Exists(ix.Children(c0, 329)) || (rt.Exists(rt.Filter(rt.Once(c0), func(x3339 rt.Node) bool { return (ix.Code(x3339) == 3) })) && rt.AnyStr(d.Strings(ix.Children(c0, 9)), "130", rt.Eq))) || rt.Exists(rt.Filter(rt.Once(c0), func(x3340 rt.Node) bool { return (ix.Code(x3340) == 173) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-FREXT-DT-024", Flag: "fatal", Message: "[CII-FREXT-DT-024] - ReferenceTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-025] not(ram:SectionName)
	if !(!rt.Exists(ix.Children(c0, 330))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-025", Flag: "fatal", Message: "[CII-DT-025] - SectionName should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-026] not(ram:PreviousRevisionID)
	if !(!rt.Exists(ix.Children(c0, 108))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-026", Flag: "fatal", Message: "[CII-DT-026] - PreviousRevisionID should not be present", Location: d.Location(c0)})
	}
	// [CII-FREXTDT-027] not(ram:FormattedIssueDateTime) or self::ram:InvoiceReferencedDocument or self::ram:ContractReferencedDocument or  self::ram:BuyerOrderReferencedDocument or  self::ram:DespatchAdviceReferencedDocument
	if !((((!rt.Exists(ix.Children(c0, 331)) || rt.Exists(rt.Filter(rt.Once(c0), func(x3341 rt.Node) bool { return (ix.Code(x3341) == 78) }))) || rt.Exists(rt.Filter(rt.Once(c0), func(x3342 rt.Node) bool { return (ix.Code(x3342) == 173) }))) || rt.Exists(rt.Filter(rt.Once(c0), func(x3343 rt.Node) bool { return (ix.Code(x3343) == 264) }))) || rt.Exists(rt.Filter(rt.Once(c0), func(x3344 rt.Node) bool { return (ix.Code(x3344) == 332) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-FREXTDT-027", Flag: "fatal", Message: "[CII-FREXT-DT-027] - FormattedIssueDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-028] not(ram:EffectiveSpecifiedPeriod)
	if !(!rt.Exists(ix.Children(c0, 112))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-028", Flag: "fatal", Message: "[CII-DT-028] - EffectiveSpecifiedPeriod should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-029] not(ram:IssuerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 113))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-029", Flag: "fatal", Message: "[CII-DT-029] - IssuerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-030] not(ram:AttachedSpecifiedBinaryFile)
	if !(!rt.Exists(ix.Children(c0, 333))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-030", Flag: "fatal", Message: "[CII-DT-030] - AttachedSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
}

// contexte : //ram:*[ends-with(name(), 'Amount') and not (self::ram:TaxTotalAmount)]
func m93(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((d.IsElem(node) && d.NS(node) == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100") && (strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "Amount") && !rt.Exists(rt.Filter(rt.Once(node), func(x3345 rt.Node) bool { return (ix.Code(x3345) == 34) }))))
}

func r93(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-031] not(@currencyID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "currencyID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-031", Flag: "fatal", Message: "[CII-DT-031] - currencyID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-032] not(@currencyCodeListVersionID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "currencyCodeListVersionID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-032", Flag: "fatal", Message: "[CII-DT-032] - currencyCodeListVersionID should not be present", Location: d.Location(c0)})
	}
}

// contexte : //ram:*[ends-with(name(), 'Quantity')]
func m94(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((d.IsElem(node) && d.NS(node) == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100") && strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "Quantity"))
}

func r94(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-033] not(@unitCode) or (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeDelivery/ram:BilledQuantity/@unitCode)
	if !(!rt.Exists(d.AttrSeq(c0, "", "unitCode")) || rt.Exists(g.h153())) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-033", Flag: "fatal", Message: "[CII-DT-033] - unitCode should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-034] not(@unitCodeListID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "unitCodeListID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-034", Flag: "fatal", Message: "[CII-DT-034] - unitCodeListID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-035] not(@unitCodeListAgencyID)
	if !(!rt.Exists(d.AttrSeq(c0, "", "unitCodeListAgencyID"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-035", Flag: "fatal", Message: "[CII-DT-035] - unitCodeListAgencyID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-036] not(@unitCodeListAgencyName)
	if !(!rt.Exists(d.AttrSeq(c0, "", "unitCodeListAgencyName"))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-036", Flag: "fatal", Message: "[CII-DT-036] - unitCodeListAgencyName should not be present", Location: d.Location(c0)})
	}
}

// contexte : //ram:*[ends-with(name(), 'TradeTax')]
func m95(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((d.IsElem(node) && d.NS(node) == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100") && strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "TradeTax"))
}

func r95(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-037] not(ram:TypeCode) or (ram:TypeCode = 'VAT')
	if !(!rt.Exists(ix.Children(c0, 9)) || rt.AnyStr(d.Strings(ix.Children(c0, 9)), "VAT", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-037", Flag: "fatal", Message: "[CII-DT-037] - TypeCode shall be 'VAT'", Location: d.Location(c0)})
	}
	// [CII-DT-038] not(ram:CalculatedRate)
	if !(!rt.Exists(ix.Children(c0, 334))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-038", Flag: "warning", Message: "[CII-DT-038] - CalculatedRate should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-039] not(ram:CalculationSequenceNumeric)
	if !(!rt.Exists(ix.Children(c0, 335))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-039", Flag: "warning", Message: "[CII-DT-039] - CalculationSequenceNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-040] not(ram:BasisQuantity)
	if !(!rt.Exists(ix.Children(c0, 184))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-040", Flag: "warning", Message: "[CII-DT-040] - BasisQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-041] not(ram:BasisAmount) or (ancestor::ram:ApplicableHeaderTradeSettlement)
	if !(!rt.Exists(ix.Children(c0, 27)) || rt.Exists(rt.Filter(d.Ancestors(c0, false), func(x3351 rt.Node) bool { return (ix.Code(x3351) == 21) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-041", Flag: "warning", Message: "[CII-DT-041] - BasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-042] not(ram:UnitBasisAmount)
	if !(!rt.Exists(ix.Children(c0, 186))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-042", Flag: "warning", Message: "[CII-DT-042] - UnitBasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-043] not(ram:LineTotalBasisAmount)
	if !(!rt.Exists(ix.Children(c0, 336))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-043", Flag: "warning", Message: "[CII-DT-043] - LineTotalBasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-044] not(ram:AllowanceChargeBasisAmount)
	if !(!rt.Exists(ix.Children(c0, 337))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-044", Flag: "warning", Message: "[CII-DT-044] - AllowanceChargeBasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-049] not(ram:CurrencyCode)
	if !(!rt.Exists(ix.Children(c0, 338))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-049", Flag: "warning", Message: "[CII-DT-049] - CurrencyCode should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-050] not(ram:Jurisdiction)
	if !(!rt.Exists(ix.Children(c0, 339))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-050", Flag: "warning", Message: "[CII-DT-050] - Jurisdiction should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-051] not(ram:CustomsDutyIndicator)
	if !(!rt.Exists(ix.Children(c0, 340))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-051", Flag: "warning", Message: "[CII-DT-051] - CustomsDutyIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-053] not(ram:TaxBasisAllowanceRate)
	if !(!rt.Exists(ix.Children(c0, 341))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-053", Flag: "warning", Message: "[CII-DT-053] - TaxBasisAllowanceRate should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-054] not(ram:TaxPointDate)  or (ancestor::ram:ApplicableHeaderTradeSettlement)
	if !(!rt.Exists(ix.Children(c0, 88)) || rt.Exists(rt.Filter(d.Ancestors(c0, false), func(x3352 rt.Node) bool { return (ix.Code(x3352) == 21) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-054", Flag: "warning", Message: "[CII-DT-054] - TaxPointDate should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-055] not(ram:Type)
	if !(!rt.Exists(ix.Children(c0, 342))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-055", Flag: "warning", Message: "[CII-DT-055] - Type should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-056] not(ram:InformationAmount)
	if !(!rt.Exists(ix.Children(c0, 221))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-056", Flag: "warning", Message: "[CII-DT-056] - InformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-057] not(ram:CategoryName)
	if !(!rt.Exists(ix.Children(c0, 343))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-057", Flag: "warning", Message: "[CII-DT-057] - CategoryName should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-059] not(ram:RateApplicablePercent/@format)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 82), func(n3353 rt.Node) iter.Seq[string] { return d.AttrSeq(n3353, "", "format") }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-059", Flag: "warning", Message: "[CII-DT-059] - @format should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-060] not(ram:SpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 344))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-060", Flag: "warning", Message: "[CII-DT-060] - SpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-061] not(ram:ServiceSupplyTradeCountry)
	if !(!rt.Exists(ix.Children(c0, 345))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-061", Flag: "warning", Message: "[CII-DT-061] - ServiceSupplyTradeCountry should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-062] not(ram:BuyerRepayableTaxSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 346))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-062", Flag: "warning", Message: "[CII-DT-062] - BuyerRepayableTaxSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-063] not(ram:SellerPayableTaxSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 347))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-063", Flag: "warning", Message: "[CII-DT-063] - SellerPayableTaxSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-064] not(ram:SellerRefundableTaxSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 348))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-064", Flag: "warning", Message: "[CII-DT-064] - SellerRefundableTaxSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-065] not(ram:BuyerDeductibleTaxSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 349))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-065", Flag: "warning", Message: "[CII-DT-065] - BuyerDeductibleTaxSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-066] not(ram:BuyerNonDeductibleTaxSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 350))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-066", Flag: "warning", Message: "[CII-DT-066] - BuyerNonDeductibleTaxSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-067] not(ram:PlaceApplicableTradeLocation)
	if !(!rt.Exists(ix.Children(c0, 351))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-067", Flag: "warning", Message: "[CII-DT-067] - PlaceApplicableTradeLocation should not be present", Location: d.Location(c0)})
	}
}

// contexte : //ram:BillingSpecifiedPeriod
func m96(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 70)
}

func r96(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-068] not(ram:StartDateTime/udt:DateTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 72), func(n3354 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3354, 99) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-068", Flag: "fatal", Message: "[CII-DT-068] - DateTime shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-069] not(ram:DurationMeasure)
	if !(!rt.Exists(ix.Children(c0, 352))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-069", Flag: "fatal", Message: "[CII-DT-069] - DurationMeasure shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-070] not(ram:InclusiveIndicator)
	if !(!rt.Exists(ix.Children(c0, 353))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-070", Flag: "fatal", Message: "[CII-DT-070] - InclusiveIndicator shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-071] not(ram:Description)
	if !(!rt.Exists(ix.Children(c0, 60))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-071", Flag: "fatal", Message: "[CII-DT-071] - Description shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-072] not(ram:EndDateTime/udt:DateTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n3355 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3355, 99) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-072", Flag: "fatal", Message: "[CII-DT-072] - DateTime shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-073] not(ram:CompleteDateTime)
	if !(!rt.Exists(ix.Children(c0, 354))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-073", Flag: "fatal", Message: "[CII-DT-073] - CompleteDateTime shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-074] not(ram:OpenIndicator)
	if !(!rt.Exists(ix.Children(c0, 355))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-074", Flag: "fatal", Message: "[CII-DT-074] - OpenIndicator shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-075] not(ram:SeasonCode)
	if !(!rt.Exists(ix.Children(c0, 356))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-075", Flag: "fatal", Message: "[CII-DT-075] - SeasonCode shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-076] not(ram:ID)
	if !(!rt.Exists(ix.Children(c0, 6))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-076", Flag: "fatal", Message: "[CII-DT-076] - ID shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-077] not(ram:Name)
	if !(!rt.Exists(ix.Children(c0, 54))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-077", Flag: "fatal", Message: "[CII-DT-077] - Name shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-078] not(ram:SequenceNumeric)
	if !(!rt.Exists(ix.Children(c0, 182))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-078", Flag: "fatal", Message: "[CII-DT-078] - SequenceNumeric shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-079] not(ram:StartDateFlexibilityCode)
	if !(!rt.Exists(ix.Children(c0, 357))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-079", Flag: "fatal", Message: "[CII-DT-079] - StartDateFlexibilityCode shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-080] not(ram:ContinuousIndicator)
	if !(!rt.Exists(ix.Children(c0, 358))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-080", Flag: "fatal", Message: "[CII-DT-080] - ContinuousIndicator shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-081] not(ram:PurposeCode)
	if !(!rt.Exists(ix.Children(c0, 104))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-081", Flag: "fatal", Message: "[CII-DT-081] - PurposeCode shall not be used.", Location: d.Location(c0)})
	}
}

// contexte : //ram:PostalTradeAddress
func m97(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 16)
}

func r97(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-082] not(ram:ID)
	if !(!rt.Exists(ix.Children(c0, 6))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-082", Flag: "fatal", Message: "[CII-DT-082] - ID shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-083] not(ram:PostOfficeBox)
	if !(!rt.Exists(ix.Children(c0, 359))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-083", Flag: "fatal", Message: "[CII-DT-083] - PostOfficeBox shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-084] not(ram:BuildingName)
	if !(!rt.Exists(ix.Children(c0, 360))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-084", Flag: "fatal", Message: "[CII-DT-084] - BuildingName shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-086] not(ram:LineFour)
	if !(!rt.Exists(ix.Children(c0, 361))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-086", Flag: "fatal", Message: "[CII-DT-086] - LineFour shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-087] not(ram:LineFive)
	if !(!rt.Exists(ix.Children(c0, 362))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-087", Flag: "fatal", Message: "[CII-DT-087] - LineFive shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-088] not(ram:StreetName)
	if !(!rt.Exists(ix.Children(c0, 363))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-088", Flag: "fatal", Message: "[CII-DT-088] - StreetName shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-089] not(ram:CitySubDivisionName)
	if !(!rt.Exists(ix.Children(c0, 364))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-089", Flag: "fatal", Message: "[CII-DT-089] - CitySubDivisionName shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-090] not(ram:CountryName)
	if !(!rt.Exists(ix.Children(c0, 365))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-090", Flag: "fatal", Message: "[CII-DT-090] - CountryName shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-091] not(ram:CountrySubDivisionID)
	if !(!rt.Exists(ix.Children(c0, 366))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-091", Flag: "fatal", Message: "[CII-DT-091] - CountrySubDivisionID shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-092] not(ram:AttentionOf)
	if !(!rt.Exists(ix.Children(c0, 367))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-092", Flag: "fatal", Message: "[CII-DT-092] - AttentionOf shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-093] not(ram:CareOf)
	if !(!rt.Exists(ix.Children(c0, 368))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-093", Flag: "fatal", Message: "[CII-DT-093] - CareOf shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-094] not(ram:BuildingNumber)
	if !(!rt.Exists(ix.Children(c0, 369))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-094", Flag: "fatal", Message: "[CII-DT-094] - BuildingNumber shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-095] not(ram:DepartmentName)
	if !(!rt.Exists(ix.Children(c0, 271))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-095", Flag: "fatal", Message: "[CII-DT-095] - DepartmentName shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-096] not(ram:AdditionalStreetName)
	if !(!rt.Exists(ix.Children(c0, 370))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-096", Flag: "fatal", Message: "[CII-DT-096] - AdditionalStreetName shall not be used.", Location: d.Location(c0)})
	}
}

// contexte : //udt:DateTimeString[@format = '102']
func m98(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 51) && rt.AnyStr(d.AttrSeq(node, "", "format"), "102", rt.Eq))
}

func r98(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-097] matches(.,'^\s*(\d{4})(1[0-2]|0[1-9]){1}(3[01]|[12][0-9]|0[1-9]){1}\s*$')
	if !(re0.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-097", Flag: "fatal", Message: "[CII-DT-097] - Date time string with format attribute 102 shall be YYYYMMDD.", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocument/ram:TypeCode
func m99(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool { p3356, ok := d.Parent(node); return ok && (ix.Code(p3356) == 49) }())
}

func r99(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-01] ((not(contains(normalize-space(.), ' ')) and contains(' 71 80 81 82 83 84 102 130 202 203 204 211 218 219 261 262 295 296 308 325 326 331 380 381 382 383 384 385 386 387 388 389 390 393 394 395 396 420 456 457 458 471 472 473 500 501 502 503 527 532 553 575 623 633 751 780 817 870 875 876 877 935 ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 71 80 81 82 83 84 102 130 202 203 204 211 218 219 261 262 295 296 308 325 326 331 380 381 382 383 384 385 386 387 388 389 390 393 394 395 396 420 456 457 458 471 472 473 500 501 502 503 527 532 553 575 623 633 751 780 817 870 875 876 877 935 ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-01", Flag: "fatal", Message: "[BR-CL-01]-The document type code MUST be coded by the invoice and credit note related code lists of UNTDID 1001.", Location: d.Location(c0)})
	}
}

// contexte : ram:TaxTotalAmount[@currencyID]
func m100(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 34) && rt.Exists(d.AttrSeq(node, "", "currencyID")))
}

func r100(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-03] ((not(contains(normalize-space(@currencyID), ' ')) and contains(' AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STD SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ', concat(' ', normalize-space(@currencyID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "currencyID"))), " ") && strings.Contains(" AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STD SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "currencyID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-03", Flag: "fatal", Message: "[BR-CL-03]-currencyID MUST be coded using ISO code list 4217 alpha-3", Location: d.Location(c0)})
	}
}

// contexte : ram:InvoiceCurrencyCode
func m101(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 35)
}

func r101(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-04] ((not(contains(normalize-space(.), ' ')) and contains(' AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STD SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STD SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-04", Flag: "fatal", Message: "[BR-CL-04]-Invoice currency code MUST be coded using ISO code list 4217 alpha-3", Location: d.Location(c0)})
	}
}

// contexte : ram:TaxCurrencyCode
func m102(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 33)
}

func r102(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-05] ((not(contains(normalize-space(.), ' ')) and contains(' AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STD SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STD SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-05", Flag: "fatal", Message: "[BR-CL-05]-Tax currency code MUST be coded using ISO code list 4217 alpha-3", Location: d.Location(c0)})
	}
}

// contexte : ram:DueDateTypeCode
func m103(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 89)
}

func r103(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-06] ((not(contains(normalize-space(.), ' ')) and contains(' 5 29 72 ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 5 29 72 ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-06", Flag: "fatal", Message: "[BR-CL-06]-Value added tax point date code MUST be coded using a restriction of UNTDID 2475.", Location: d.Location(c0)})
	}
}

// contexte : ram:ReferenceTypeCode
func m104(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 329)
}

func r104(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-EXT-CL-07] not(self::ram:ContractReferencedDocument) or ((not(contains(normalize-space(.), ' ')) and contains(' AAA AAB AAC AAD AAE AAF AAG AAH AAI AAJ AAK AAL AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABQ ABR ABS ABT ABU ABV ABW ABX ABY ABZ AC ACA ACB ACC ACD ACE ACF ACG ACH ACI ACJ ACK ACL ACN ACO ACP ACQ ACR ACT ACU ACV ACW ACX ACY ACZ ADA ADB ADC ADD ADE ADF ADG ADI ADJ ADK ADL ADM ADN ADO ADP ADQ ADT ADU ADV ADW ADX ADY ADZ AE AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AF AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX AFY AFZ AGA AGB AGC AGD AGE AGF AGG AGH AGI AGJ AGK AGL AGM AGN AGO AGP AGQ AGR AGS AGT AGU AGV AGW AGX AGY AGZ AHA AHB AHC AHD AHE AHF AHG AHH AHI AHJ AHK AHL AHM AHN AHO AHP AHQ AHR AHS AHT AHU AHV AHX AHY AHZ AIA AIB AIC AID AIE AIF AIG AIH AII AIJ AIK AIL AIM AIN AIO AIP AIQ AIR AIS AIT AIU AIV AIW AIX AIY AIZ AJA AJB AJC AJD AJE AJF AJG AJH AJI AJJ AJK AJL AJM AJN AJO AJP AJQ AJR AJS AJT AJU AJV AJW AJX AJY AJZ AKA AKB AKC AKD AKE AKF AKG AKH AKI AKJ AKK AKL AKM AKN AKO AKP AKQ AKR AKS AKT AKU AKV AKW AKX AKY AKZ ALA ALB ALC ALD ALE ALF ALG ALH ALI ALJ ALK ALL ALM ALN ALO ALP ALQ ALR ALS ALT ALU ALV ALW ALX ALY ALZ AMA AMB AMC AMD AME AMF AMG AMH AMI AMJ AMK AML AMM AMN AMO AMP AMQ AMR AMS AMT AMU AMV AMW AMX AMY AMZ ANA ANB ANC AND ANE ANF ANG ANH ANI ANJ ANK ANL ANM ANN ANO ANP ANQ ANR ANS ANT ANU ANV ANW ANX ANY AOA AOD AOE AOF AOG AOH AOI AOJ AOK AOL AOM AON AOO AOP AOQ AOR AOS AOT AOU AOV AOW AOX AOY AOZ AP APA APB APC APD APE APF APG APH API APJ APK APL APM APN APO APP APQ APR APS APT APU APV APW APX APY APZ AQA AQB AQC AQD AQE AQF AQG AQH AQI AQJ AQK AQL AQM AQN AQO AQP AQQ AQR AQS AQT AQU AQV AQW AQX AQY AQZ ARA ARB ARC ARD ARE ARF ARG ARH ARI ARJ ARK ARL ARM ARN ARO ARP ARQ ARR ARS ART ARU ARV ARW ARX ARY ARZ ASA ASB ASC ASD ASE ASF ASG ASH ASI ASJ ASK ASL ASM ASN ASO ASP ASQ ASR ASS AST ASU ASV ASW ASX ASY ASZ ATA ATB ATC ATD ATE ATF ATG ATH ATI ATJ ATK ATL ATM ATN ATO ATP ATQ ATR ATS ATT ATU ATV ATW ATX ATY ATZ AU AUA AUB AUC AUD AUE AUF AUG AUH AUI AUJ AUK AUL AUM AUN AUO AUP AUQ AUR AUS AUT AUU AUV AUW AUX AUY AUZ AV AVA AVB AVC AVD AVE AVF AVG AVH AVI AVJ AVK AVL AVM AVN AVO AVP AVQ AVR AVS AVT AVU AVV AVW AVX AVY AVZ AWA AWB AWC AWD AWE AWF AWG AWH AWI AWJ AWK AWL AWM AWN AWO AWP AWQ AWR AWS AWT AWU AWV AWW AWX AWY AWZ AXA AXB AXC AXD AXE AXF AXG AXH AXI AXJ AXK AXL AXM AXN AXO AXP AXQ AXR AXS AXU BA BC BD BE BH BM BN BO BR BT BTP BW CAS CAT CAU CAV CAW CAX CAY CAZ CBA CBB CD CEC CED CFE CFF CFO CG CH CK CKN CM CMR CN CNO COF CP CR CRN CS CST CT CU CV CW CZ DA DAN DB DI DL DM DQ DR EA EB ED EE EEP EI EN EQ ER ERN ET EX FC FF FI FLW FN FO FS FT FV FX GA GC GD GDN GN HS HWB IA IB ICA ICE ICO II IL INB INN INO IP IS IT IV JB JE LA LAN LAR LB LC LI LO LRC LS MA MB MF MG MH MR MRN MS MSS MWB NA NF OH OI ON OP OR PB PC PD PE PF PI PK PL POR PP PQ PR PS PW PY RA RC RCN RE REN RF RR RT SA SB SD SE SEA SF SH SI SM SN SP SQ SRN SS STA SW SZ TB TCR TE TF TI TIN TL TN TP UAR UC UCN UN UO URI VA VC VGR VM VN VON VOR VP VR VS VT VV WE WM WN WR WS WY XA XC XP ZZZ ', concat(' ', normalize-space(.), ' '))))
	if !(!rt.Exists(rt.Filter(rt.Once(c0), func(x3357 rt.Node) bool { return (ix.Code(x3357) == 173) })) || (!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AAA AAB AAC AAD AAE AAF AAG AAH AAI AAJ AAK AAL AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABQ ABR ABS ABT ABU ABV ABW ABX ABY ABZ AC ACA ACB ACC ACD ACE ACF ACG ACH ACI ACJ ACK ACL ACN ACO ACP ACQ ACR ACT ACU ACV ACW ACX ACY ACZ ADA ADB ADC ADD ADE ADF ADG ADI ADJ ADK ADL ADM ADN ADO ADP ADQ ADT ADU ADV ADW ADX ADY ADZ AE AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AF AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX AFY AFZ AGA AGB AGC AGD AGE AGF AGG AGH AGI AGJ AGK AGL AGM AGN AGO AGP AGQ AGR AGS AGT AGU AGV AGW AGX AGY AGZ AHA AHB AHC AHD AHE AHF AHG AHH AHI AHJ AHK AHL AHM AHN AHO AHP AHQ AHR AHS AHT AHU AHV AHX AHY AHZ AIA AIB AIC AID AIE AIF AIG AIH AII AIJ AIK AIL AIM AIN AIO AIP AIQ AIR AIS AIT AIU AIV AIW AIX AIY AIZ AJA AJB AJC AJD AJE AJF AJG AJH AJI AJJ AJK AJL AJM AJN AJO AJP AJQ AJR AJS AJT AJU AJV AJW AJX AJY AJZ AKA AKB AKC AKD AKE AKF AKG AKH AKI AKJ AKK AKL AKM AKN AKO AKP AKQ AKR AKS AKT AKU AKV AKW AKX AKY AKZ ALA ALB ALC ALD ALE ALF ALG ALH ALI ALJ ALK ALL ALM ALN ALO ALP ALQ ALR ALS ALT ALU ALV ALW ALX ALY ALZ AMA AMB AMC AMD AME AMF AMG AMH AMI AMJ AMK AML AMM AMN AMO AMP AMQ AMR AMS AMT AMU AMV AMW AMX AMY AMZ ANA ANB ANC AND ANE ANF ANG ANH ANI ANJ ANK ANL ANM ANN ANO ANP ANQ ANR ANS ANT ANU ANV ANW ANX ANY AOA AOD AOE AOF AOG AOH AOI AOJ AOK AOL AOM AON AOO AOP AOQ AOR AOS AOT AOU AOV AOW AOX AOY AOZ AP APA APB APC APD APE APF APG APH API APJ APK APL APM APN APO APP APQ APR APS APT APU APV APW APX APY APZ AQA AQB AQC AQD AQE AQF AQG AQH AQI AQJ AQK AQL AQM AQN AQO AQP AQQ AQR AQS AQT AQU AQV AQW AQX AQY AQZ ARA ARB ARC ARD ARE ARF ARG ARH ARI ARJ ARK ARL ARM ARN ARO ARP ARQ ARR ARS ART ARU ARV ARW ARX ARY ARZ ASA ASB ASC ASD ASE ASF ASG ASH ASI ASJ ASK ASL ASM ASN ASO ASP ASQ ASR ASS AST ASU ASV ASW ASX ASY ASZ ATA ATB ATC ATD ATE ATF ATG ATH ATI ATJ ATK ATL ATM ATN ATO ATP ATQ ATR ATS ATT ATU ATV ATW ATX ATY ATZ AU AUA AUB AUC AUD AUE AUF AUG AUH AUI AUJ AUK AUL AUM AUN AUO AUP AUQ AUR AUS AUT AUU AUV AUW AUX AUY AUZ AV AVA AVB AVC AVD AVE AVF AVG AVH AVI AVJ AVK AVL AVM AVN AVO AVP AVQ AVR AVS AVT AVU AVV AVW AVX AVY AVZ AWA AWB AWC AWD AWE AWF AWG AWH AWI AWJ AWK AWL AWM AWN AWO AWP AWQ AWR AWS AWT AWU AWV AWW AWX AWY AWZ AXA AXB AXC AXD AXE AXF AXG AXH AXI AXJ AXK AXL AXM AXN AXO AXP AXQ AXR AXS AXU BA BC BD BE BH BM BN BO BR BT BTP BW CAS CAT CAU CAV CAW CAX CAY CAZ CBA CBB CD CEC CED CFE CFF CFO CG CH CK CKN CM CMR CN CNO COF CP CR CRN CS CST CT CU CV CW CZ DA DAN DB DI DL DM DQ DR EA EB ED EE EEP EI EN EQ ER ERN ET EX FC FF FI FLW FN FO FS FT FV FX GA GC GD GDN GN HS HWB IA IB ICA ICE ICO II IL INB INN INO IP IS IT IV JB JE LA LAN LAR LB LC LI LO LRC LS MA MB MF MG MH MR MRN MS MSS MWB NA NF OH OI ON OP OR PB PC PD PE PF PI PK PL POR PP PQ PR PS PW PY RA RC RCN RE REN RF RR RT SA SB SD SE SEA SF SH SI SM SN SP SQ SRN SS STA SW SZ TB TCR TE TF TI TIN TL TN TP UAR UC UCN UN UO URI VA VC VGR VM VN VON VOR VP VR VS VT VV WE WM WN WR WS WY XA XC XP ZZZ ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" ")))) {
		*out = append(*out, rt.ValidationError{ID: "BR-EXT-CL-07", Flag: "fatal", Message: "[BR-EXT-CL-07]-Object identifier identification scheme identifier MUST be coded using a restriction of UNTDID 1153.", Location: d.Location(c0)})
	}
}

// contexte : ram:SubjectCode
func m105(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 371)
}

func r105(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-08] ((not(contains(normalize-space(.), ' ')) and contains(' AAA AAB AAC AAD AAE AAF AAG AAI AAJ AAK AAL AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABQ ABR ABS ABT ABU ABV ABW ABX ABZ ACA ACB ACC ACD ACE ACF ACG ACH ACI ACJ ACK ACL ACM ACN ACO ACP ACQ ACR ACS ACT ACU ACV ACW ACX ACY ACZ ADA ADB ADC ADD ADE ADF ADG ADH ADI ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADS ADT ADU ADV ADW ADX ADY ADZ AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX AFY AFZ AGA AGB AGC AGD AGE AGF AGG AGH AGI AGJ AGK AGL AGM AGN AGO AGP AGQ AGR AGS AGT AGU AGV AGW AGX AGY AGZ AHA AHB AHC AHD AHE AHF AHG AHH AHI AHJ AHK AHL AHM AHN AHO AHP AHQ AHR AHS AHT AHU AHV AHW AHX AHY AHZ AIA AIB AIC AID AIE AIF AIG AIH AII AIJ AIK AIL AIM AIN AIO AIP AIQ AIR AIS AIT AIU AIV AIW AIX AIY AIZ AJA AJB ALC ALD ALE ALF ALG ALH ALI ALJ ALK ALL ALM ALN ALO ALP ALQ ARR ARS AUT AUU AUV AUW AUX AUY AUZ AVA AVB AVC AVD AVE AVF BAG BAH BAI BAJ BAK BAL BAM BAN BAO BAP BAQ BAR BAS BAT BAU BAV BAW BAX BAY BAZ BBA BBB BLC BLD BLE BLF BLG BLH BLI BLJ BLK BLL BLM BLN BLO BLP BLQ BLR BLS BLT BLU BLV BLW BLX BLY BLZ BMA BMB BMC BMD BME BMF BMG BMH CCI CCJ CCK CCL CCM CCN CCO CEX CHG CIP CLP CLR COI CUR CUS DAR DCL DEL DIN DOC DUT EUR FBC GBL GEN GS7 HAN HAZ ICN IIN IMI IND INS INV IRP ITR ITS LAN LIN LOI MCO MDH MKS ORI OSI PAC PAI PAY PKG PKT PMD PMT PRD PRF PRI PUR QIN QQD QUT RAH REG RET REV RQR SAF SIC SIN SLR SPA SPG SPH SPP SPT SRN SSR SUR TCA TDT TRA TRR TXD WHI ZZZ ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AAA AAB AAC AAD AAE AAF AAG AAI AAJ AAK AAL AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABQ ABR ABS ABT ABU ABV ABW ABX ABZ ACA ACB ACC ACD ACE ACF ACG ACH ACI ACJ ACK ACL ACM ACN ACO ACP ACQ ACR ACS ACT ACU ACV ACW ACX ACY ACZ ADA ADB ADC ADD ADE ADF ADG ADH ADI ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADS ADT ADU ADV ADW ADX ADY ADZ AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX AFY AFZ AGA AGB AGC AGD AGE AGF AGG AGH AGI AGJ AGK AGL AGM AGN AGO AGP AGQ AGR AGS AGT AGU AGV AGW AGX AGY AGZ AHA AHB AHC AHD AHE AHF AHG AHH AHI AHJ AHK AHL AHM AHN AHO AHP AHQ AHR AHS AHT AHU AHV AHW AHX AHY AHZ AIA AIB AIC AID AIE AIF AIG AIH AII AIJ AIK AIL AIM AIN AIO AIP AIQ AIR AIS AIT AIU AIV AIW AIX AIY AIZ AJA AJB ALC ALD ALE ALF ALG ALH ALI ALJ ALK ALL ALM ALN ALO ALP ALQ ARR ARS AUT AUU AUV AUW AUX AUY AUZ AVA AVB AVC AVD AVE AVF BAG BAH BAI BAJ BAK BAL BAM BAN BAO BAP BAQ BAR BAS BAT BAU BAV BAW BAX BAY BAZ BBA BBB BLC BLD BLE BLF BLG BLH BLI BLJ BLK BLL BLM BLN BLO BLP BLQ BLR BLS BLT BLU BLV BLW BLX BLY BLZ BMA BMB BMC BMD BME BMF BMG BMH CCI CCJ CCK CCL CCM CCN CCO CEX CHG CIP CLP CLR COI CUR CUS DAR DCL DEL DIN DOC DUT EUR FBC GBL GEN GS7 HAN HAZ ICN IIN IMI IND INS INV IRP ITR ITS LAN LIN LOI MCO MDH MKS ORI OSI PAC PAI PAY PKG PKT PMD PMT PRD PRF PRI PUR QIN QQD QUT RAH REG RET REV RQR SAF SIC SIN SLR SPA SPG SPH SPP SPT SRN SSR SUR TCA TDT TRA TRR TXD WHI ZZZ ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-08", Flag: "fatal", Message: "[BR-CL-08]-Subject Code MUST be coded using a restriction of UNTDID 4451.", Location: d.Location(c0)})
	}
}

// contexte : //ram:GlobalID[@schemeID][not(ancestor::ram:SpecifiedTradeProduct) and not(ancestor::ram:ShipToTradeParty)]
func m106(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 64) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && (!rt.Exists(rt.Filter(d.Ancestors(node, false), func(x3358 rt.Node) bool { return (ix.Code(x3358) == 63) })) && !rt.Exists(rt.Filter(d.Ancestors(node, false), func(x3359 rt.Node) bool { return (ix.Code(x3359) == 15) }))))
}

func r106(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FREXT-CL-10] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' BY SE 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" BY SE 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CL-10", Flag: "fatal", Message: "[BR-FREXT-CL-10]-Any identifier identification scheme identifier MUST be coded using one of the ISO 6523 ICD list + BY and SE.", Location: d.Location(c0)})
	}
}

// contexte : ram:ID[@schemeID][not(ancestor::ram:SpecifiedTaxRegistration)]
func m107(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && !rt.Exists(rt.Filter(d.Ancestors(node, false), func(x3360 rt.Node) bool { return (ix.Code(x3360) == 79) })))
}

func r107(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-11] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-11", Flag: "fatal", Message: "[BR-CL-11]-Any registration identifier identification scheme identifier MUST be coded using one of the ISO 6523 ICD list.", Location: d.Location(c0)})
	}
}

// contexte : ram:ClassCode[@listID]
func m108(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && rt.Exists(d.AttrSeq(node, "", "listID")))
}

func r108(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-13] ((not(contains(normalize-space(@listID), ' ')) and contains(' AA AB AC AD AE AF AG AH AI AJ AK AL AM AN AO AP AQ AR AS AT AU AV AW AX AY AZ BA BB BC BD BE BF BG BH BI BJ BK BL BM BN BO BP BQ BR BS BT BU BV BW BX BY BZ CC CG CL CR CV DR DW EC EF EMD EN FS GB GN GMN GS HS IB IN IS IT IZ MA MF MN MP NB ON PD PL PO PPI PV QS RC RN RU RY SA SG SK SN SRS SRT SRU SRV SRW SRX SRY SRZ SS SSA SSB SSC SSD SSE SSF SSG SSH SSI SSJ SSK SSL SSM SSN SSO SSP SSQ SSR SSS SST SSU SSV SSW SSX SSY SSZ ST STA STB STC STD STE STF STG STH STI STJ STK STL STM STN STO STP STQ STR STS STT STU STV STW STX STY STZ SUA SUB SUC SUD SUE SUF SUG SUH SUI SUJ SUK SUL SUM TG TSN TSO TSP TSQ TSR TSS TST TSU UA UP VN VP VS VX ZZZ ', concat(' ', normalize-space(@listID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "listID"))), " ") && strings.Contains(" AA AB AC AD AE AF AG AH AI AJ AK AL AM AN AO AP AQ AR AS AT AU AV AW AX AY AZ BA BB BC BD BE BF BG BH BI BJ BK BL BM BN BO BP BQ BR BS BT BU BV BW BX BY BZ CC CG CL CR CV DR DW EC EF EMD EN FS GB GN GMN GS HS IB IN IS IT IZ MA MF MN MP NB ON PD PL PO PPI PV QS RC RN RU RY SA SG SK SN SRS SRT SRU SRV SRW SRX SRY SRZ SS SSA SSB SSC SSD SSE SSF SSG SSH SSI SSJ SSK SSL SSM SSN SSO SSP SSQ SSR SSS SST SSU SSV SSW SSX SSY SSZ ST STA STB STC STD STE STF STG STH STI STJ STK STL STM STN STO STP STQ STR STS STT STU STV STW STX STY STZ SUA SUB SUC SUD SUE SUF SUG SUH SUI SUJ SUK SUL SUM TG TSN TSO TSP TSQ TSR TSS TST TSU UA UP VN VP VS VX ZZZ ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "listID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-13", Flag: "fatal", Message: "[BR-CL-13]-Item classification identifier identification scheme identifier MUST be coded using one of the UNTDID 7143 list.", Location: d.Location(c0)})
	}
}

// contexte : ram:CountryID
func m109(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 17)
}

func r109(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-14] ((not(contains(normalize-space(.), ' ')) and contains(' 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-14", Flag: "fatal", Message: "[BR-CL-14]-Country codes in an invoice MUST be coded using ISO code list 3166-1", Location: d.Location(c0)})
	}
}

// contexte : ram:OriginTradeCountry/ram:ID
func m110(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool { p3361, ok := d.Parent(node); return ok && (ix.Code(p3361) == 154) }())
}

func r110(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-15] ((not(contains(normalize-space(.), ' ')) and contains(' 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-15", Flag: "fatal", Message: "[BR-CL-15]-Country codes in an invoice MUST be coded using ISO code list 3166-1", Location: d.Location(c0)})
	}
}

// contexte : ram:SpecifiedTradeSettlementPaymentMeans/ram:TypeCode
func m111(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool { p3362, ok := d.Parent(node); return ok && (ix.Code(p3362) == 8) }())
}

func r111(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-16] ((not(contains(normalize-space(.), ' ')) and contains(' 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30 31 32 33 34 35 36 37 38 39 40 41 42 43 44 45 46 47 48 49 50 51 52 53 54 55 56 57 58 59 60 61 62 63 64 65 66 67 68 69 70 74 75 76 77 78 91 92 93 94 95 96 97 98 ZZZ ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30 31 32 33 34 35 36 37 38 39 40 41 42 43 44 45 46 47 48 49 50 51 52 53 54 55 56 57 58 59 60 61 62 63 64 65 66 67 68 69 70 74 75 76 77 78 91 92 93 94 95 96 97 98 ZZZ ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-16", Flag: "fatal", Message: "[BR-CL-16]-Payment means in an invoice MUST be coded using UNTDID 4461 code list", Location: d.Location(c0)})
	}
}

// contexte : ram:CategoryTradeTax/ram:CategoryCode
func m112(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && func() bool { p3363, ok := d.Parent(node); return ok && (ix.Code(p3363) == 23) }())
}

func r112(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-17] ((not(contains(normalize-space(.), ' ')) and contains(' AE L M E S Z G O K B ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AE L M E S Z G O K B ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-17", Flag: "fatal", Message: "[BR-CL-17]-Invoice tax categories MUST be coded using UNCL 5305 code list", Location: d.Location(c0)})
	}
}

// contexte : ram:ApplicableTradeTax/ram:CategoryCode
func m113(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && func() bool { p3364, ok := d.Parent(node); return ok && (ix.Code(p3364) == 61) }())
}

func r113(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-18] ((not(contains(normalize-space(.), ' ')) and contains(' AE L M E S Z G O K B ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AE L M E S Z G O K B ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-18", Flag: "fatal", Message: "[BR-CL-18]-Invoice tax categories MUST be coded using UNCL 5305 code list", Location: d.Location(c0)})
	}
}

// contexte : ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator = false()]/ram:ReasonCode
func m114(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p3365, ok := d.Parent(node)
		return ok && ((ix.Code(p3365) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p3365, 18), func(n3366 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3366, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r114(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-19] ((not(contains(normalize-space(.), ' ')) and contains(' 41 42 60 62 63 64 65 66 67 68 70 71 88 95 100 102 103 104 105 ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 41 42 60 62 63 64 65 66 67 68 70 71 88 95 100 102 103 104 105 ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-19", Flag: "fatal", Message: "[BR-CL-19]-Coded allowance reasons MUST belong to the UNCL 5189 code list", Location: d.Location(c0)})
	}
}

// contexte : ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator = false()]/ram:ReasonCode
func m115(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p3367, ok := d.Parent(node)
		return ok && ((ix.Code(p3367) == 181) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p3367, 18), func(n3368 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3368, 19) })), rt.BoolOpt(false), rt.Eq) && func() bool { p3369, ok := d.Parent(p3367); return ok && (ix.Code(p3369) == 176) }())
	}())
}

func r115(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FREXT-CL-19-GP] ((not(contains(normalize-space(.), ' ')) and contains(' 41 42 60 62 63 64 65 66 67 68 70 71 88 95 100 102 103 104 105 ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 41 42 60 62 63 64 65 66 67 68 70 71 88 95 100 102 103 104 105 ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CL-19-GP", Flag: "fatal", Message: "[BR-FREXT-CL-19-GP]-Coded allowance reasons on Gross Price MUST belong to the UNCL 5189 code list", Location: d.Location(c0)})
	}
}

// contexte : ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator = true()]/ram:ReasonCode[@listID='7161' or not(@listID) ]
func m116(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && (rt.AnyStr(d.AttrSeq(node, "", "listID"), "7161", rt.Eq) || !rt.Exists(d.AttrSeq(node, "", "listID"))) && func() bool {
		p3370, ok := d.Parent(node)
		return ok && ((ix.Code(p3370) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p3370, 18), func(n3371 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3371, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r116(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FREXT-CL-20] ((not(contains(normalize-space(.), ' '))           and contains(' AA AAA AAC AAD AAE AAF AAH AAI AAS AAT AAV AAY AAZ ABA ABB ABC ABD ABF ABK ABL ABN ABR ABS ABT ABU ACF ACG ACH ACI ACJ ACK ACL ACM ACS ADC ADE ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADT ADW ADY ADZ AEA AEB AEC AED AEF AEH AEI AEJ AEK AEL AEM AEN AEO AEP AES AET AEU AEV AEW AEX AEY AEZ AJ AU CA CAB CAD CAE CAF CAI CAJ CAK CAL CAM CAN CAO CAP CAQ CAR CAS CAT CAU CAV CAW CAX CAY CAZ CD CG CS CT DAB DAD DAC DAF DAG DAH DAI DAJ DAK DAL DAM DAN DAO DAP DAQ DL EG EP ER FAA FAB FAC FC FH FI GAA HAA HD HH IAA IAB ID IF IR IS KO L1 LA LAA LAB LF MAE MI ML NAA OA PA PAA PC PL PRV RAB RAC RAD RAF RE RF RH RV SA SAA SAD SAE SAI SG SH SM SU TAB TAC TT TV V1 V2 WH XAA YY ZZZ ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AA AAA AAC AAD AAE AAF AAH AAI AAS AAT AAV AAY AAZ ABA ABB ABC ABD ABF ABK ABL ABN ABR ABS ABT ABU ACF ACG ACH ACI ACJ ACK ACL ACM ACS ADC ADE ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADT ADW ADY ADZ AEA AEB AEC AED AEF AEH AEI AEJ AEK AEL AEM AEN AEO AEP AES AET AEU AEV AEW AEX AEY AEZ AJ AU CA CAB CAD CAE CAF CAI CAJ CAK CAL CAM CAN CAO CAP CAQ CAR CAS CAT CAU CAV CAW CAX CAY CAZ CD CG CS CT DAB DAD DAC DAF DAG DAH DAI DAJ DAK DAL DAM DAN DAO DAP DAQ DL EG EP ER FAA FAB FAC FC FH FI GAA HAA HD HH IAA IAB ID IF IR IS KO L1 LA LAA LAB LF MAE MI ML NAA OA PA PAA PC PL PRV RAB RAC RAD RAF RE RF RH RV SA SAA SAD SAE SAI SG SH SM SU TAB TAC TT TV V1 V2 WH XAA YY ZZZ ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CL-20", Flag: "fatal", Message: "[BR-FREXT-CL-20]-Coded charge reasons MUST belong to the UNCL 7161 code list", Location: d.Location(c0)})
	}
}

// contexte : ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator = true()]/ram:ReasonCode[@listID='5153']
func m117(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && rt.AnyStr(d.AttrSeq(node, "", "listID"), "5153", rt.Eq) && func() bool {
		p3372, ok := d.Parent(node)
		return ok && ((ix.Code(p3372) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p3372, 18), func(n3373 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3373, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r117(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FREXT-CL-20-TAX] ((not(contains(normalize-space(.), ' '))           and contains(' AAA AAB AAC AAD AAE AAF AAG AAH AAI AAJ AAK AAL AAM AAO AAP ADD BOL CAP CAR COC CST CUD CVD ENV EXC EXP FET FRE GCN GST ILL IMP IND LAC LCN LDP LOC LST MCA MCD OTH PDB PDC PRF SCN SSS STT SUP SUR SWT TAC TOT TOX TTA VAD ',concat(' ',normalize-space(.),' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AAA AAB AAC AAD AAE AAF AAG AAH AAI AAJ AAK AAL AAM AAO AAP ADD BOL CAP CAR COC CST CUD CVD ENV EXC EXP FET FRE GCN GST ILL IMP IND LAC LCN LDP LOC LST MCA MCD OTH PDB PDC PRF SCN SSS STT SUP SUR SWT TAC TOT TOX TTA VAD ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CL-20-TAX", Flag: "fatal", Message: "[BR-FREXT-CL-20-TAX]-Coded charge reasons MUST belong to the UNCL 5153 except \"VAT\" code list", Location: d.Location(c0)})
	}
}

// contexte : ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator = true()]/ram:ReasonCode[@listID!=”]
func m118(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && rt.AnyStr(d.AttrSeq(node, "", "listID"), "", rt.Ne) && func() bool {
		p3374, ok := d.Parent(node)
		return ok && ((ix.Code(p3374) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p3374, 18), func(n3375 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3375, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r118(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FREXT-CL-20-LISTID] ((not(contains(normalize-space(./@listID), ' '))           and contains(' 7161 5153 ', concat(' ', normalize-space(./@listID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "listID"))), " ") && strings.Contains(" 7161 5153 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "listID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CL-20-LISTID", Flag: "fatal", Message: "[BR-FREXT-CL-20-LISTID]- ListID for Charges and Tax reason code, if present, SHALL be equal to 7161 or 5153", Location: d.Location(c0)})
	}
}

// contexte : ram:SpecifiedTradeProduct/ram:GlobalID[@schemeID]
func m119(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 64) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && func() bool { p3376, ok := d.Parent(node); return ok && (ix.Code(p3376) == 63) }())
}

func r119(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-21] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-21", Flag: "fatal", Message: "[BR-CL-21]-Item standard identifier scheme identifier MUST belong to the ISO 6523 ICD code list", Location: d.Location(c0)})
	}
}

// contexte : ram:ExemptionReasonCode
func m120(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 84)
}

func r120(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-22] ((not(contains(normalize-space(.), ' ')) and contains(' VATEX-EU-79-C VATEX-EU-132 VATEX-EU-132-1A VATEX-EU-132-1B VATEX-EU-132-1C VATEX-EU-132-1D VATEX-EU-132-1E VATEX-EU-132-1F VATEX-EU-132-1G VATEX-EU-132-1H VATEX-EU-132-1I VATEX-EU-132-1J VATEX-EU-132-1K VATEX-EU-132-1L VATEX-EU-132-1M VATEX-EU-132-1N VATEX-EU-132-1O VATEX-EU-132-1P VATEX-EU-132-1Q VATEX-EU-135-1 VATEX-EU-143 VATEX-EU-143-1A VATEX-EU-143-1B VATEX-EU-143-1C VATEX-EU-143-1D VATEX-EU-143-1E VATEX-EU-143-1F VATEX-EU-143-1FA VATEX-EU-143-1G VATEX-EU-143-1H VATEX-EU-143-1I VATEX-EU-143-1J VATEX-EU-143-1K VATEX-EU-143-1L VATEX-EU-144 VATEX-EU-146-1E VATEX-EU-159 VATEX-EU-309 VATEX-EU-148 VATEX-EU-148-A VATEX-EU-148-B VATEX-EU-148-C VATEX-EU-148-D VATEX-EU-148-E VATEX-EU-148-F VATEX-EU-148-G VATEX-EU-151 VATEX-EU-151-1A VATEX-EU-151-1AA VATEX-EU-151-1B VATEX-EU-151-1C VATEX-EU-151-1D VATEX-EU-151-1E VATEX-EU-G VATEX-EU-O VATEX-EU-IC VATEX-EU-AE VATEX-EU-D VATEX-EU-F VATEX-EU-I VATEX-EU-J VATEX-FR-FRANCHISE VATEX-FR-CNWVAT VATEX-EU-153 VATEX-FR-CGI261-1 VATEX-FR-CGI261-2 VATEX-FR-CGI261-3 VATEX-FR-CGI261-4 VATEX-FR-CGI261-5 VATEX-FR-CGI261-7 VATEX-FR-CGI261-8 VATEX-FR-CGI261A VATEX-FR-CGI261B VATEX-FR-CGI261C-1 VATEX-FR-CGI261C-2 VATEX-FR-CGI261C-3 VATEX-FR-CGI261D-1 VATEX-FR-CGI261D-1BIS VATEX-FR-CGI261D-2 VATEX-FR-CGI261D-3 VATEX-FR-CGI261D-4 VATEX-FR-CGI261E-1 VATEX-FR-CGI261E-2 VATEX-FR-CGI277A VATEX-FR-CGI275 VATEX-FR-298SEXDECIESA VATEX-FR-CGI295 VATEX-FR-AE ', concat(' ', normalize-space(upper-case(.)), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" VATEX-EU-79-C VATEX-EU-132 VATEX-EU-132-1A VATEX-EU-132-1B VATEX-EU-132-1C VATEX-EU-132-1D VATEX-EU-132-1E VATEX-EU-132-1F VATEX-EU-132-1G VATEX-EU-132-1H VATEX-EU-132-1I VATEX-EU-132-1J VATEX-EU-132-1K VATEX-EU-132-1L VATEX-EU-132-1M VATEX-EU-132-1N VATEX-EU-132-1O VATEX-EU-132-1P VATEX-EU-132-1Q VATEX-EU-135-1 VATEX-EU-143 VATEX-EU-143-1A VATEX-EU-143-1B VATEX-EU-143-1C VATEX-EU-143-1D VATEX-EU-143-1E VATEX-EU-143-1F VATEX-EU-143-1FA VATEX-EU-143-1G VATEX-EU-143-1H VATEX-EU-143-1I VATEX-EU-143-1J VATEX-EU-143-1K VATEX-EU-143-1L VATEX-EU-144 VATEX-EU-146-1E VATEX-EU-159 VATEX-EU-309 VATEX-EU-148 VATEX-EU-148-A VATEX-EU-148-B VATEX-EU-148-C VATEX-EU-148-D VATEX-EU-148-E VATEX-EU-148-F VATEX-EU-148-G VATEX-EU-151 VATEX-EU-151-1A VATEX-EU-151-1AA VATEX-EU-151-1B VATEX-EU-151-1C VATEX-EU-151-1D VATEX-EU-151-1E VATEX-EU-G VATEX-EU-O VATEX-EU-IC VATEX-EU-AE VATEX-EU-D VATEX-EU-F VATEX-EU-I VATEX-EU-J VATEX-FR-FRANCHISE VATEX-FR-CNWVAT VATEX-EU-153 VATEX-FR-CGI261-1 VATEX-FR-CGI261-2 VATEX-FR-CGI261-3 VATEX-FR-CGI261-4 VATEX-FR-CGI261-5 VATEX-FR-CGI261-7 VATEX-FR-CGI261-8 VATEX-FR-CGI261A VATEX-FR-CGI261B VATEX-FR-CGI261C-1 VATEX-FR-CGI261C-2 VATEX-FR-CGI261C-3 VATEX-FR-CGI261D-1 VATEX-FR-CGI261D-1BIS VATEX-FR-CGI261D-2 VATEX-FR-CGI261D-3 VATEX-FR-CGI261D-4 VATEX-FR-CGI261E-1 VATEX-FR-CGI261E-2 VATEX-FR-CGI277A VATEX-FR-CGI275 VATEX-FR-298SEXDECIESA VATEX-FR-CGI295 VATEX-FR-AE ", (" "+rt.NormalizeSpace(rt.UpperCase(d.StringValue(c0)))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-22", Flag: "fatal", Message: "[BR-CL-22]-Tax exemption reason code identifier scheme identifier MUST belong to the CEF VATEX code list", Location: d.Location(c0)})
	}
}

// contexte : ram:BasisQuantity[@unitCode] | ram:BilledQuantity[@unitCode]
func m121(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 184) && rt.Exists(d.AttrSeq(node, "", "unitCode"))) || ((ix.Code(node) == 66) && rt.Exists(d.AttrSeq(node, "", "unitCode")))
}

func r121(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-23] ((not(contains(normalize-space(@unitCode), ' ')) and contains(' 10 11 13 14 15 20 21 22 23 24 25 27 28 33 34 35 37 38 40 41 56 57 58 59 60 61 74 77 80 81 85 87 89 91 1I 2A 2B 2C 2G 2H 2I 2J 2K 2L 2M 2N 2P 2Q 2R 2U 2X 2Y 2Z 3B 3C 4C 4G 4H 4K 4L 4M 4N 4O 4P 4Q 4R 4T 4U 4W 4X 5A 5B 5E 5J A10 A11 A12 A13 A14 A15 A16 A17 A18 A19 A2 A20 A21 A22 A23 A24 A26 A27 A28 A29 A3 A30 A31 A32 A33 A34 A35 A36 A37 A38 A39 A4 A40 A41 A42 A43 A44 A45 A47 A48 A49 A5 A53 A54 A55 A56 A59 A6 A68 A69 A7 A70 A71 A73 A74 A75 A76 A8 A84 A85 A86 A87 A88 A89 A9 A90 A91 A93 A94 A95 A96 A97 A98 A99 AA AB ACR ACT AD AE AH AI AK AL AMH AMP ANN APZ AQ AS ASM ASU ATM AWG AY AZ B1 B10 B11 B12 B13 B14 B15 B16 B17 B18 B19 B20 B21 B22 B23 B24 B25 B26 B27 B28 B29 B3 B30 B31 B32 B33 B34 B35 B4 B41 B42 B43 B44 B45 B46 B47 B48 B49 B50 B52 B53 B54 B55 B56 B57 B58 B59 B60 B61 B62 B63 B64 B66 B67 B68 B69 B7 B70 B71 B72 B73 B74 B75 B76 B77 B78 B79 B8 B80 B81 B82 B83 B84 B85 B86 B87 B88 B89 B90 B91 B92 B93 B94 B95 B96 B97 B98 B99 BAR BB BFT BHP BIL BLD BLL BP BPM BQL BTU BUA BUI C0 C10 C11 C12 C13 C14 C15 C16 C17 C18 C19 C20 C21 C22 C23 C24 C25 C26 C27 C28 C29 C3 C30 C31 C32 C33 C34 C35 C36 C37 C38 C39 C40 C41 C42 C43 C44 C45 C46 C47 C48 C49 C50 C51 C52 C53 C54 C55 C56 C57 C58 C59 C60 C61 C62 C63 C64 C65 C66 C67 C68 C69 C7 C70 C71 C72 C73 C74 C75 C76 C78 C79 C8 C80 C81 C82 C83 C84 C85 C86 C87 C88 C89 C9 C90 C91 C92 C93 C94 C95 C96 C97 C99 CCT CDL CEL CEN CG CGM CKG CLF CLT CMK CMQ CMT CNP CNT COU CTG CTM CTN CUR CWA CWI D03 D04 D1 D10 D11 D12 D13 D15 D16 D17 D18 D19 D2 D20 D21 D22 D23 D24 D25 D26 D27 D29 D30 D31 D32 D33 D34 D36 D41 D42 D43 D44 D45 D46 D47 D48 D49 D5 D50 D51 D52 D53 D54 D55 D56 D57 D58 D59 D6 D60 D61 D62 D63 D65 D68 D69 D73 D74 D77 D78 D80 D81 D82 D83 D85 D86 D87 D88 D89 D91 D93 D94 D95 DAA DAD DAY DB DBM DBW DD DEC DG DJ DLT DMA DMK DMO DMQ DMT DN DPC DPR DPT DRA DRI DRL DT DTN DWT DZN DZP E01 E07 E08 E09 E10 E12 E14 E15 E16 E17 E18 E19 E20 E21 E22 E23 E25 E27 E28 E30 E31 E32 E33 E34 E35 E36 E37 E38 E39 E4 E40 E41 E42 E43 E44 E45 E46 E47 E48 E49 E50 E51 E52 E53 E54 E55 E56 E57 E58 E59 E60 E61 E62 E63 E64 E65 E66 E67 E68 E69 E70 E71 E72 E73 E74 E75 E76 E77 E78 E79 E80 E81 E82 E83 E84 E85 E86 E87 E88 E89 E90 E91 E92 E93 E94 E95 E96 E97 E98 E99 EA EB EQ F01 F02 F03 F04 F05 F06 F07 F08 F10 F11 F12 F13 F14 F15 F16 F17 F18 F19 F20 F21 F22 F23 F24 F25 F26 F27 F28 F29 F30 F31 F32 F33 F34 F35 F36 F37 F38 F39 F40 F41 F42 F43 F44 F45 F46 F47 F48 F49 F50 F51 F52 F53 F54 F55 F56 F57 F58 F59 F60 F61 F62 F63 F64 F65 F66 F67 F68 F69 F70 F71 F72 F73 F74 F75 F76 F77 F78 F79 F80 F81 F82 F83 F84 F85 F86 F87 F88 F89 F90 F91 F92 F93 F94 F95 F96 F97 F98 F99 FAH FAR FBM FC FF FH FIT FL FNU FOT FP FR FS FTK FTQ G01 G04 G05 G06 G08 G09 G10 G11 G12 G13 G14 G15 G16 G17 G18 G19 G2 G20 G21 G23 G24 G25 G26 G27 G28 G29 G3 G30 G31 G32 G33 G34 G35 G36 G37 G38 G39 G40 G41 G42 G43 G44 G45 G46 G47 G48 G49 G50 G51 G52 G53 G54 G55 G56 G57 G58 G59 G60 G61 G62 G63 G64 G65 G66 G67 G68 G69 G70 G71 G72 G73 G74 G75 G76 G77 G78 G79 G80 G81 G82 G83 G84 G85 G86 G87 G88 G89 G90 G91 G92 G93 G94 G95 G96 G97 G98 G99 GB GBQ GDW GE GF GFI GGR GIA GIC GII GIP GJ GL GLD GLI GLL GM GO GP GQ GRM GRN GRO GV GWH H03 H04 H05 H06 H07 H08 H09 H10 H11 H12 H13 H14 H15 H16 H18 H19 H20 H21 H22 H23 H24 H25 H26 H27 H28 H29 H30 H31 H32 H33 H34 H35 H36 H37 H38 H39 H40 H41 H42 H43 H44 H45 H46 H47 H48 H49 H50 H51 H52 H53 H54 H55 H56 H57 H58 H59 H60 H61 H62 H63 H64 H65 H66 H67 H68 H69 H70 H71 H72 H73 H74 H75 H76 H77 H79 H80 H81 H82 H83 H84 H85 H87 H88 H89 H90 H91 H92 H93 H94 H95 H96 H98 H99 HA HAD HBA HBX HC HDW HEA HGM HH HIU HKM HLT HM HMO HMQ HMT HPA HTZ HUR HWE IA IE INH INK INQ ISD IU IUG IV J10 J12 J13 J14 J15 J16 J17 J18 J19 J2 J20 J21 J22 J23 J24 J25 J26 J27 J28 J29 J30 J31 J32 J33 J34 J35 J36 J38 J39 J40 J41 J42 J43 J44 J45 J46 J47 J48 J49 J50 J51 J52 J53 J54 J55 J56 J57 J58 J59 J60 J61 J62 J63 J64 J65 J66 J67 J68 J69 J70 J71 J72 J73 J74 J75 J76 J78 J79 J81 J82 J83 J84 J85 J87 J90 J91 J92 J93 J95 J96 J97 J98 J99 JE JK JM JNT JOU JPS JWL K1 K10 K11 K12 K13 K14 K15 K16 K17 K18 K19 K2 K20 K21 K22 K23 K26 K27 K28 K3 K30 K31 K32 K33 K34 K35 K36 K37 K38 K39 K40 K41 K42 K43 K45 K46 K47 K48 K49 K50 K51 K52 K53 K54 K55 K58 K59 K6 K60 K61 K62 K63 K64 K65 K66 K67 K68 K69 K70 K71 K73 K74 K75 K76 K77 K78 K79 K80 K81 K82 K83 K84 K85 K86 K87 K88 K89 K90 K91 K92 K93 K94 K95 K96 K97 K98 K99 KA KAT KB KBA KCC KDW KEL KGM KGS KHY KHZ KI KIC KIP KJ KJO KL KLK KLX KMA KMH KMK KMQ KMT KNI KNM KNS KNT KO KPA KPH KPO KPP KR KSD KSH KT KTN KUR KVA KVR KVT KW KWH KWN KWO KWS KWT KWY KX L10 L11 L12 L13 L14 L15 L16 L17 L18 L19 L2 L20 L21 L23 L24 L25 L26 L27 L28 L29 L30 L31 L32 L33 L34 L35 L36 L37 L38 L39 L40 L41 L42 L43 L44 L45 L46 L47 L48 L49 L50 L51 L52 L53 L54 L55 L56 L57 L58 L59 L60 L63 L64 L65 L66 L67 L68 L69 L70 L71 L72 L73 L74 L75 L76 L77 L78 L79 L80 L81 L82 L83 L84 L85 L86 L87 L88 L89 L90 L91 L92 L93 L94 L95 L96 L98 L99 LA LAC LBR LBT LD LEF LF LH LK LM LN LO LP LPA LR LS LTN LTR LUB LUM LUX LY M1 M10 M11 M12 M13 M14 M15 M16 M17 M18 M19 M20 M21 M22 M23 M24 M25 M26 M27 M29 M30 M31 M32 M33 M34 M35 M36 M37 M38 M39 M4 M40 M41 M42 M43 M44 M45 M46 M47 M48 M49 M5 M50 M51 M52 M53 M55 M56 M57 M58 M59 M60 M61 M62 M63 M64 M65 M66 M67 M68 M69 M7 M70 M71 M72 M73 M74 M75 M76 M77 M78 M79 M80 M81 M82 M83 M84 M85 M86 M87 M88 M89 M9 M90 M91 M92 M93 M94 M95 M96 M97 M98 M99 MAH MAL MAM MAR MAW MBE MBF MBR MC MCU MD MGM MHZ MIK MIL MIN MIO MIU MKD MKM MKW MLD MLT MMK MMQ MMT MND MNJ MON MPA MQD MQH MQM MQS MQW MRD MRM MRW MSK MTK MTQ MTR MTS MTZ MVA MWH N1 N10 N11 N12 N13 N14 N15 N16 N17 N18 N19 N20 N21 N22 N23 N24 N25 N26 N27 N28 N29 N3 N30 N31 N32 N33 N34 N35 N36 N37 N38 N39 N40 N41 N42 N43 N44 N45 N46 N47 N48 N49 N50 N51 N52 N53 N54 N55 N56 N57 N58 N59 N60 N61 N62 N63 N64 N65 N66 N67 N68 N69 N70 N71 N72 N73 N74 N75 N76 N77 N78 N79 N80 N81 N82 N83 N84 N85 N86 N87 N88 N89 N90 N91 N92 N93 N94 N95 N96 N97 N98 N99 NA NAR NCL NEW NF NIL NIU NL NM3 NMI NMP NPT NT NTU NU NX OA ODE ODG ODK ODM OHM ON ONZ OPM OT OZA OZI P1 P10 P11 P12 P13 P14 P15 P16 P17 P18 P19 P2 P20 P21 P22 P23 P24 P25 P26 P27 P28 P29 P30 P31 P32 P33 P34 P35 P36 P37 P38 P39 P40 P41 P42 P43 P44 P45 P46 P47 P48 P49 P5 P50 P51 P52 P53 P54 P55 P56 P57 P58 P59 P60 P61 P62 P63 P64 P65 P66 P67 P68 P69 P70 P71 P72 P73 P74 P75 P76 P77 P78 P79 P80 P81 P82 P83 P84 P85 P86 P87 P88 P89 P90 P91 P92 P93 P94 P95 P96 P97 P98 P99 PAL PD PFL PGL PI PLA PO PQ PR PS PTD PTI PTL PTN Q10 Q11 Q12 Q13 Q14 Q15 Q16 Q17 Q18 Q19 Q20 Q21 Q22 Q23 Q24 Q25 Q26 Q27 Q28 Q29 Q3 Q30 Q31 Q32 Q33 Q34 Q35 Q36 Q37 Q38 Q39 Q40 Q41 Q42 QA QAN QB QR QTD QTI QTL QTR R1 R9 RH RM ROM RP RPM RPS RT S3 S4 SAN SCO SCR SEC SET SG SIE SM3 SMI SQ SQR SR STC STI STK STL STN STW SW SX SYR T0 T3 TAH TAN TI TIC TIP TKM TMS TNE TP TPI TPR TQD TRL TST TTS U1 U2 UB UC VA VLT VP W2 WA WB WCD WE WEB WEE WG WHR WM WSD WTT X1 YDK YDQ YRD Z11 Z9 ZP ZZ X1A X1B X1D X1F X1G X1W X2C X3A X3H X43 X44 X4A X4B X4C X4D X4F X4G X4H X5H X5L X5M X6H X6P X7A X7B X8A X8B X8C XAA XAB XAC XAD XAE XAF XAG XAH XAI XAJ XAL XAM XAP XAT XAV XB4 XBA XBB XBC XBD XBE XBF XBG XBH XBI XBJ XBK XBL XBM XBN XBO XBP XBQ XBR XBS XBT XBU XBV XBW XBX XBY XBZ XCA XCB XCC XCD XCE XCF XCG XCH XCI XCJ XCK XCL XCM XCN XCO XCP XCQ XCR XCS XCT XCU XCV XCW XCX XCY XCZ XDA XDB XDC XDG XDH XDI XDJ XDK XDL XDM XDN XDP XDR XDS XDT XDU XDV XDW XDX XDY XEC XED XEE XEF XEG XEH XEI XEN XFB XFC XFD XFE XFI XFL XFO XFP XFR XFT XFW XFX XGB XGI XGL XGR XGU XGY XGZ XHA XHB XHC XHG XHN XHR XIA XIB XIC XID XIE XIF XIG XIH XIK XIL XIN XIZ XJB XJC XJG XJR XJT XJY XKG XKI XLE XLG XLT XLU XLV XLZ XMA XMB XMC XME XMR XMS XMT XMW XMX XNA XNE XNF XNG XNS XNT XNU XNV XO1 XO2 XO3 XO4 XO5 XO6 XO7 XO8 XO9 XOA XOB XOC XOD XOE XOF XOG XOH XOI XOJ XOK XOL XOM XON XOP XOQ XOR XOS XOT XOU XOV XOW XOX XOY XOZ XP1 XP2 XP3 XP4 XPA XPB XPC XPD XPE XPF XPG XPH XPI XPJ XPK XPL XPN XPO XPP XPR XPT XPU XPV XPX XPY XPZ XQA XQB XQC XQD XQF XQG XQH XQJ XQK XQL XQM XQN XQP XQQ XQR XQS XRD XRG XRJ XRK XRL XRO XRT XRZ XSA XSB XSC XSD XSE XSH XSI XSK XSL XSM XSO XSP XSS XST XSU XSV XSW XSX XSY XSZ XT1 XTB XTC XTD XTE XTG XTI XTK XTL XTN XTO XTR XTS XTT XTU XTV XTW XTY XTZ XUC XUN XVA XVG XVI XVK XVL XVN XVO XVP XVQ XVR XVS XVY XWA XWB XWC XWD XWF XWG XWH XWJ XWK XWL XWM XWN XWP XWQ XWR XWS XWT XWU XWV XWW XWX XWY XWZ XXA XXB XXC XXD XXF XXG XXH XXJ XXK XYA XYB XYC XYD XYF XYG XYH XYJ XYK XYL XYM XYN XYP XYQ XYR XYS XYT XYV XYW XYX XYY XYZ XZA XZB XZC XZD XZF XZG XZH XZJ XZK XZL XZM XZN XZP XZQ XZR XZS XZT XZU XZV XZW XZX XZY XZZ ', concat(' ', normalize-space(@unitCode), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "unitCode"))), " ") && strings.Contains(" 10 11 13 14 15 20 21 22 23 24 25 27 28 33 34 35 37 38 40 41 56 57 58 59 60 61 74 77 80 81 85 87 89 91 1I 2A 2B 2C 2G 2H 2I 2J 2K 2L 2M 2N 2P 2Q 2R 2U 2X 2Y 2Z 3B 3C 4C 4G 4H 4K 4L 4M 4N 4O 4P 4Q 4R 4T 4U 4W 4X 5A 5B 5E 5J A10 A11 A12 A13 A14 A15 A16 A17 A18 A19 A2 A20 A21 A22 A23 A24 A26 A27 A28 A29 A3 A30 A31 A32 A33 A34 A35 A36 A37 A38 A39 A4 A40 A41 A42 A43 A44 A45 A47 A48 A49 A5 A53 A54 A55 A56 A59 A6 A68 A69 A7 A70 A71 A73 A74 A75 A76 A8 A84 A85 A86 A87 A88 A89 A9 A90 A91 A93 A94 A95 A96 A97 A98 A99 AA AB ACR ACT AD AE AH AI AK AL AMH AMP ANN APZ AQ AS ASM ASU ATM AWG AY AZ B1 B10 B11 B12 B13 B14 B15 B16 B17 B18 B19 B20 B21 B22 B23 B24 B25 B26 B27 B28 B29 B3 B30 B31 B32 B33 B34 B35 B4 B41 B42 B43 B44 B45 B46 B47 B48 B49 B50 B52 B53 B54 B55 B56 B57 B58 B59 B60 B61 B62 B63 B64 B66 B67 B68 B69 B7 B70 B71 B72 B73 B74 B75 B76 B77 B78 B79 B8 B80 B81 B82 B83 B84 B85 B86 B87 B88 B89 B90 B91 B92 B93 B94 B95 B96 B97 B98 B99 BAR BB BFT BHP BIL BLD BLL BP BPM BQL BTU BUA BUI C0 C10 C11 C12 C13 C14 C15 C16 C17 C18 C19 C20 C21 C22 C23 C24 C25 C26 C27 C28 C29 C3 C30 C31 C32 C33 C34 C35 C36 C37 C38 C39 C40 C41 C42 C43 C44 C45 C46 C47 C48 C49 C50 C51 C52 C53 C54 C55 C56 C57 C58 C59 C60 C61 C62 C63 C64 C65 C66 C67 C68 C69 C7 C70 C71 C72 C73 C74 C75 C76 C78 C79 C8 C80 C81 C82 C83 C84 C85 C86 C87 C88 C89 C9 C90 C91 C92 C93 C94 C95 C96 C97 C99 CCT CDL CEL CEN CG CGM CKG CLF CLT CMK CMQ CMT CNP CNT COU CTG CTM CTN CUR CWA CWI D03 D04 D1 D10 D11 D12 D13 D15 D16 D17 D18 D19 D2 D20 D21 D22 D23 D24 D25 D26 D27 D29 D30 D31 D32 D33 D34 D36 D41 D42 D43 D44 D45 D46 D47 D48 D49 D5 D50 D51 D52 D53 D54 D55 D56 D57 D58 D59 D6 D60 D61 D62 D63 D65 D68 D69 D73 D74 D77 D78 D80 D81 D82 D83 D85 D86 D87 D88 D89 D91 D93 D94 D95 DAA DAD DAY DB DBM DBW DD DEC DG DJ DLT DMA DMK DMO DMQ DMT DN DPC DPR DPT DRA DRI DRL DT DTN DWT DZN DZP E01 E07 E08 E09 E10 E12 E14 E15 E16 E17 E18 E19 E20 E21 E22 E23 E25 E27 E28 E30 E31 E32 E33 E34 E35 E36 E37 E38 E39 E4 E40 E41 E42 E43 E44 E45 E46 E47 E48 E49 E50 E51 E52 E53 E54 E55 E56 E57 E58 E59 E60 E61 E62 E63 E64 E65 E66 E67 E68 E69 E70 E71 E72 E73 E74 E75 E76 E77 E78 E79 E80 E81 E82 E83 E84 E85 E86 E87 E88 E89 E90 E91 E92 E93 E94 E95 E96 E97 E98 E99 EA EB EQ F01 F02 F03 F04 F05 F06 F07 F08 F10 F11 F12 F13 F14 F15 F16 F17 F18 F19 F20 F21 F22 F23 F24 F25 F26 F27 F28 F29 F30 F31 F32 F33 F34 F35 F36 F37 F38 F39 F40 F41 F42 F43 F44 F45 F46 F47 F48 F49 F50 F51 F52 F53 F54 F55 F56 F57 F58 F59 F60 F61 F62 F63 F64 F65 F66 F67 F68 F69 F70 F71 F72 F73 F74 F75 F76 F77 F78 F79 F80 F81 F82 F83 F84 F85 F86 F87 F88 F89 F90 F91 F92 F93 F94 F95 F96 F97 F98 F99 FAH FAR FBM FC FF FH FIT FL FNU FOT FP FR FS FTK FTQ G01 G04 G05 G06 G08 G09 G10 G11 G12 G13 G14 G15 G16 G17 G18 G19 G2 G20 G21 G23 G24 G25 G26 G27 G28 G29 G3 G30 G31 G32 G33 G34 G35 G36 G37 G38 G39 G40 G41 G42 G43 G44 G45 G46 G47 G48 G49 G50 G51 G52 G53 G54 G55 G56 G57 G58 G59 G60 G61 G62 G63 G64 G65 G66 G67 G68 G69 G70 G71 G72 G73 G74 G75 G76 G77 G78 G79 G80 G81 G82 G83 G84 G85 G86 G87 G88 G89 G90 G91 G92 G93 G94 G95 G96 G97 G98 G99 GB GBQ GDW GE GF GFI GGR GIA GIC GII GIP GJ GL GLD GLI GLL GM GO GP GQ GRM GRN GRO GV GWH H03 H04 H05 H06 H07 H08 H09 H10 H11 H12 H13 H14 H15 H16 H18 H19 H20 H21 H22 H23 H24 H25 H26 H27 H28 H29 H30 H31 H32 H33 H34 H35 H36 H37 H38 H39 H40 H41 H42 H43 H44 H45 H46 H47 H48 H49 H50 H51 H52 H53 H54 H55 H56 H57 H58 H59 H60 H61 H62 H63 H64 H65 H66 H67 H68 H69 H70 H71 H72 H73 H74 H75 H76 H77 H79 H80 H81 H82 H83 H84 H85 H87 H88 H89 H90 H91 H92 H93 H94 H95 H96 H98 H99 HA HAD HBA HBX HC HDW HEA HGM HH HIU HKM HLT HM HMO HMQ HMT HPA HTZ HUR HWE IA IE INH INK INQ ISD IU IUG IV J10 J12 J13 J14 J15 J16 J17 J18 J19 J2 J20 J21 J22 J23 J24 J25 J26 J27 J28 J29 J30 J31 J32 J33 J34 J35 J36 J38 J39 J40 J41 J42 J43 J44 J45 J46 J47 J48 J49 J50 J51 J52 J53 J54 J55 J56 J57 J58 J59 J60 J61 J62 J63 J64 J65 J66 J67 J68 J69 J70 J71 J72 J73 J74 J75 J76 J78 J79 J81 J82 J83 J84 J85 J87 J90 J91 J92 J93 J95 J96 J97 J98 J99 JE JK JM JNT JOU JPS JWL K1 K10 K11 K12 K13 K14 K15 K16 K17 K18 K19 K2 K20 K21 K22 K23 K26 K27 K28 K3 K30 K31 K32 K33 K34 K35 K36 K37 K38 K39 K40 K41 K42 K43 K45 K46 K47 K48 K49 K50 K51 K52 K53 K54 K55 K58 K59 K6 K60 K61 K62 K63 K64 K65 K66 K67 K68 K69 K70 K71 K73 K74 K75 K76 K77 K78 K79 K80 K81 K82 K83 K84 K85 K86 K87 K88 K89 K90 K91 K92 K93 K94 K95 K96 K97 K98 K99 KA KAT KB KBA KCC KDW KEL KGM KGS KHY KHZ KI KIC KIP KJ KJO KL KLK KLX KMA KMH KMK KMQ KMT KNI KNM KNS KNT KO KPA KPH KPO KPP KR KSD KSH KT KTN KUR KVA KVR KVT KW KWH KWN KWO KWS KWT KWY KX L10 L11 L12 L13 L14 L15 L16 L17 L18 L19 L2 L20 L21 L23 L24 L25 L26 L27 L28 L29 L30 L31 L32 L33 L34 L35 L36 L37 L38 L39 L40 L41 L42 L43 L44 L45 L46 L47 L48 L49 L50 L51 L52 L53 L54 L55 L56 L57 L58 L59 L60 L63 L64 L65 L66 L67 L68 L69 L70 L71 L72 L73 L74 L75 L76 L77 L78 L79 L80 L81 L82 L83 L84 L85 L86 L87 L88 L89 L90 L91 L92 L93 L94 L95 L96 L98 L99 LA LAC LBR LBT LD LEF LF LH LK LM LN LO LP LPA LR LS LTN LTR LUB LUM LUX LY M1 M10 M11 M12 M13 M14 M15 M16 M17 M18 M19 M20 M21 M22 M23 M24 M25 M26 M27 M29 M30 M31 M32 M33 M34 M35 M36 M37 M38 M39 M4 M40 M41 M42 M43 M44 M45 M46 M47 M48 M49 M5 M50 M51 M52 M53 M55 M56 M57 M58 M59 M60 M61 M62 M63 M64 M65 M66 M67 M68 M69 M7 M70 M71 M72 M73 M74 M75 M76 M77 M78 M79 M80 M81 M82 M83 M84 M85 M86 M87 M88 M89 M9 M90 M91 M92 M93 M94 M95 M96 M97 M98 M99 MAH MAL MAM MAR MAW MBE MBF MBR MC MCU MD MGM MHZ MIK MIL MIN MIO MIU MKD MKM MKW MLD MLT MMK MMQ MMT MND MNJ MON MPA MQD MQH MQM MQS MQW MRD MRM MRW MSK MTK MTQ MTR MTS MTZ MVA MWH N1 N10 N11 N12 N13 N14 N15 N16 N17 N18 N19 N20 N21 N22 N23 N24 N25 N26 N27 N28 N29 N3 N30 N31 N32 N33 N34 N35 N36 N37 N38 N39 N40 N41 N42 N43 N44 N45 N46 N47 N48 N49 N50 N51 N52 N53 N54 N55 N56 N57 N58 N59 N60 N61 N62 N63 N64 N65 N66 N67 N68 N69 N70 N71 N72 N73 N74 N75 N76 N77 N78 N79 N80 N81 N82 N83 N84 N85 N86 N87 N88 N89 N90 N91 N92 N93 N94 N95 N96 N97 N98 N99 NA NAR NCL NEW NF NIL NIU NL NM3 NMI NMP NPT NT NTU NU NX OA ODE ODG ODK ODM OHM ON ONZ OPM OT OZA OZI P1 P10 P11 P12 P13 P14 P15 P16 P17 P18 P19 P2 P20 P21 P22 P23 P24 P25 P26 P27 P28 P29 P30 P31 P32 P33 P34 P35 P36 P37 P38 P39 P40 P41 P42 P43 P44 P45 P46 P47 P48 P49 P5 P50 P51 P52 P53 P54 P55 P56 P57 P58 P59 P60 P61 P62 P63 P64 P65 P66 P67 P68 P69 P70 P71 P72 P73 P74 P75 P76 P77 P78 P79 P80 P81 P82 P83 P84 P85 P86 P87 P88 P89 P90 P91 P92 P93 P94 P95 P96 P97 P98 P99 PAL PD PFL PGL PI PLA PO PQ PR PS PTD PTI PTL PTN Q10 Q11 Q12 Q13 Q14 Q15 Q16 Q17 Q18 Q19 Q20 Q21 Q22 Q23 Q24 Q25 Q26 Q27 Q28 Q29 Q3 Q30 Q31 Q32 Q33 Q34 Q35 Q36 Q37 Q38 Q39 Q40 Q41 Q42 QA QAN QB QR QTD QTI QTL QTR R1 R9 RH RM ROM RP RPM RPS RT S3 S4 SAN SCO SCR SEC SET SG SIE SM3 SMI SQ SQR SR STC STI STK STL STN STW SW SX SYR T0 T3 TAH TAN TI TIC TIP TKM TMS TNE TP TPI TPR TQD TRL TST TTS U1 U2 UB UC VA VLT VP W2 WA WB WCD WE WEB WEE WG WHR WM WSD WTT X1 YDK YDQ YRD Z11 Z9 ZP ZZ X1A X1B X1D X1F X1G X1W X2C X3A X3H X43 X44 X4A X4B X4C X4D X4F X4G X4H X5H X5L X5M X6H X6P X7A X7B X8A X8B X8C XAA XAB XAC XAD XAE XAF XAG XAH XAI XAJ XAL XAM XAP XAT XAV XB4 XBA XBB XBC XBD XBE XBF XBG XBH XBI XBJ XBK XBL XBM XBN XBO XBP XBQ XBR XBS XBT XBU XBV XBW XBX XBY XBZ XCA XCB XCC XCD XCE XCF XCG XCH XCI XCJ XCK XCL XCM XCN XCO XCP XCQ XCR XCS XCT XCU XCV XCW XCX XCY XCZ XDA XDB XDC XDG XDH XDI XDJ XDK XDL XDM XDN XDP XDR XDS XDT XDU XDV XDW XDX XDY XEC XED XEE XEF XEG XEH XEI XEN XFB XFC XFD XFE XFI XFL XFO XFP XFR XFT XFW XFX XGB XGI XGL XGR XGU XGY XGZ XHA XHB XHC XHG XHN XHR XIA XIB XIC XID XIE XIF XIG XIH XIK XIL XIN XIZ XJB XJC XJG XJR XJT XJY XKG XKI XLE XLG XLT XLU XLV XLZ XMA XMB XMC XME XMR XMS XMT XMW XMX XNA XNE XNF XNG XNS XNT XNU XNV XO1 XO2 XO3 XO4 XO5 XO6 XO7 XO8 XO9 XOA XOB XOC XOD XOE XOF XOG XOH XOI XOJ XOK XOL XOM XON XOP XOQ XOR XOS XOT XOU XOV XOW XOX XOY XOZ XP1 XP2 XP3 XP4 XPA XPB XPC XPD XPE XPF XPG XPH XPI XPJ XPK XPL XPN XPO XPP XPR XPT XPU XPV XPX XPY XPZ XQA XQB XQC XQD XQF XQG XQH XQJ XQK XQL XQM XQN XQP XQQ XQR XQS XRD XRG XRJ XRK XRL XRO XRT XRZ XSA XSB XSC XSD XSE XSH XSI XSK XSL XSM XSO XSP XSS XST XSU XSV XSW XSX XSY XSZ XT1 XTB XTC XTD XTE XTG XTI XTK XTL XTN XTO XTR XTS XTT XTU XTV XTW XTY XTZ XUC XUN XVA XVG XVI XVK XVL XVN XVO XVP XVQ XVR XVS XVY XWA XWB XWC XWD XWF XWG XWH XWJ XWK XWL XWM XWN XWP XWQ XWR XWS XWT XWU XWV XWW XWX XWY XWZ XXA XXB XXC XXD XXF XXG XXH XXJ XXK XYA XYB XYC XYD XYF XYG XYH XYJ XYK XYL XYM XYN XYP XYQ XYR XYS XYT XYV XYW XYX XYY XYZ XZA XZB XZC XZD XZF XZG XZH XZJ XZK XZL XZM XZN XZP XZQ XZR XZS XZT XZU XZV XZW XZX XZY XZZ ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "unitCode")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-23", Flag: "fatal", Message: "[BR-CL-23]-Unit code MUST be coded according to the UN/ECE Recommendation 20 with Rec 21 extension", Location: d.Location(c0)})
	}
}

// contexte : ram:AttachmentBinaryObject[@mimeCode]
func m122(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 272) && rt.Exists(d.AttrSeq(node, "", "mimeCode")))
}

func r122(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FREXT-CL-24] ((@mimeCode = 'application/pdf' or @mimeCode  = 'image/png' or @mimeCode  = 'image/jpeg' or @mimeCode  = 'text/csv' or @mimeCode  = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' or @mimeCode  = 'application/vnd.oasis.opendocument.spreadsheet' or @mimeCode = 'application/xml' or @mimeCode = 'text/xml'))
	if !(((((((rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "application/pdf", rt.Eq) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "image/png", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "image/jpeg", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "text/csv", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "application/vnd.oasis.opendocument.spreadsheet", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "application/xml", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "text/xml", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CL-24", Flag: "fatal", Message: "[BR-FREXT-CL-24]-For Mime code in attribute use MIMEMediaType.", Location: d.Location(c0)})
	}
}

// contexte : ram:URIUniversalCommunication/ram:URIID[@schemeID]
func m123(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 57) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && func() bool { p3377, ok := d.Parent(node); return ok && (ix.Code(p3377) == 56) }())
}

func r123(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-25] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0007 0009 0037 0060 0088 0096 0097 0106 0130 0135 0142 0147 0151 0154 0158 0170 0177 0183 0184 0188 0190 0191 0192 0193 0194 0195 0196 0198 0199 0200 0201 0202 0203 0204 0205 0208 0209 0210 0211 0212 0213 0215 0216 0217 0218 0219 0220 0221 0225 0230 0235 0240 0244 0242 0245 0246 0248 9910 9913 9914 9915 9918 9919 9920 9922 9923 9924 9925 9926 9927 9928 9929 9930 9931 9932 9933 9934 9935 9936 9937 9938 9939 9940 9941 9942 9943 9944 9945 9946 9947 9948 9949 9950 9951 9952 9953 9957 9959 AN AQ AS AU EM ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0007 0009 0037 0060 0088 0096 0097 0106 0130 0135 0142 0147 0151 0154 0158 0170 0177 0183 0184 0188 0190 0191 0192 0193 0194 0195 0196 0198 0199 0200 0201 0202 0203 0204 0205 0208 0209 0210 0211 0212 0213 0215 0216 0217 0218 0219 0220 0221 0225 0230 0235 0240 0244 0242 0245 0246 0248 9910 9913 9914 9915 9918 9919 9920 9922 9923 9924 9925 9926 9927 9928 9929 9930 9931 9932 9933 9934 9935 9936 9937 9938 9939 9940 9941 9942 9943 9944 9945 9946 9947 9948 9949 9950 9951 9952 9953 9957 9959 AN AQ AS AU EM ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-25", Flag: "fatal", Message: "[BR-CL-25]-Endpoint identifier scheme identifier MUST belong to the CEF EAS code list", Location: d.Location(c0)})
	}
}

// contexte : ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty/ram:GlobalID[@schemeID]
func m124(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 64) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && func() bool {
		p3378, ok := d.Parent(node)
		return ok && ((ix.Code(p3378) == 15) && func() bool { p3379, ok := d.Parent(p3378); return ok && (ix.Code(p3379) == 12) }())
	}())
}

func r124(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-26] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-26", Flag: "fatal", Message: "[BR-CL-26]-Delivery location identifier scheme identifier MUST belong to the ISO 6523 ICD code list", Location: d.Location(c0)})
	}
}

// contexte : ram:ApplicableTradeDeliveryTerms/ram:DeliveryTypeCode
func m125(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 170) && func() bool { p3380, ok := d.Parent(node); return ok && (ix.Code(p3380) == 169) }())
}

func r125(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-FREXT-CL-27] ((not(contains(normalize-space(.), ' ')) and contains('  1 2 CFR CIF CIP CPT DAP DDP DPU EXW FAS FCA FOB ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains("  1 2 CFR CIF CIP CPT DAP DDP DPU EXW FAS FCA FOB ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-CL-27", Flag: "fatal", Message: "[BR-FREXT-CL-27]- INCOTERMS shall be in restricted code list", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableProductCharacteristic/ram:TypeCode
func m126(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool { p3381, ok := d.Parent(node); return ok && (ix.Code(p3381) == 73) }())
}

func r126(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] not(contains(normalize-space(.), ' ')) and contains(' A AAA AAB AAC AAD AAF AAG AAH AAI AAJ AAK AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABS ABT ABX ABY ABZ ACA ACE ACG ACN ACP ACS ACV ACW ACX ADR ADS ADT ADU ADV ADW ADX ADY ADZ AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AF AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX B BL BMY BMZ BNA BNB BNC BND BNE BNF BNG BNH BNI BNJ BNK BNL BNM BNN BNO BNP BNQ BNR BNS BNT BNU BNV BNW BNX BNY BNZ BR BRA BRB BRC BRD BRE BRF BRG BRH BRI BRJ BRK BRL BRM BRN BRO BRP BRQ BRR BRS BRT BRU BRV BS BSW BSX BSY BSZ BTA BTB BTC BTD BTE BTF BTG BTH BTI BTJ BTK BTL BTM BW CHN CHO CM CT CV CZ D DI DL DN DP DR DS DW E EA F FI FL FN FV GG GW HF HM HT IB ID L LM LN LND M MO MW N OD PRS PTN RA RF RJ RMW RP RUN RY SQ T TC TH TN TT VGM VH VW WA WD WM WU XH XQ XZ YS ZAL ZAS ZB ZBI ZC ZCA ZCB ZCE ZCL ZCO ZCR ZCU ZFE ZFS ZGE ZH ZK ZMG ZMN ZMO ZN ZNA ZNB ZNI ZO ZP ZPB ZS ZSB ZSE ZSI ZSL ZSN ZTA ZTE ZTI ZV ZW ZWA ZZN ZZR ZZZ BEST_BEFORE_DATE COLOR_TEXT COMMISSION DEPOSIT_SYSTEM DEPOSIT_TYPE ENERGY_CLASS EXPIRATION_DATE FEE KIND_OF_ARTICLE MATERIAL METER_LOCATION METER_NUMBER ORGANIC_CONTROL_BODY PACKAGING_MATERIAL PACKAGING_TYPE PROMOTIONAL_VARIANT SEAL_NUMBER SIZE_CODE SIZE_TEXT TRADING_UNIT WASTE_CODE WASTE_FRACTION WEEE_NUMBER ', concat(' ', normalize-space(.), ' '))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" A AAA AAB AAC AAD AAF AAG AAH AAI AAJ AAK AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABS ABT ABX ABY ABZ ACA ACE ACG ACN ACP ACS ACV ACW ACX ADR ADS ADT ADU ADV ADW ADX ADY ADZ AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AF AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX B BL BMY BMZ BNA BNB BNC BND BNE BNF BNG BNH BNI BNJ BNK BNL BNM BNN BNO BNP BNQ BNR BNS BNT BNU BNV BNW BNX BNY BNZ BR BRA BRB BRC BRD BRE BRF BRG BRH BRI BRJ BRK BRL BRM BRN BRO BRP BRQ BRR BRS BRT BRU BRV BS BSW BSX BSY BSZ BTA BTB BTC BTD BTE BTF BTG BTH BTI BTJ BTK BTL BTM BW CHN CHO CM CT CV CZ D DI DL DN DP DR DS DW E EA F FI FL FN FV GG GW HF HM HT IB ID L LM LN LND M MO MW N OD PRS PTN RA RF RJ RMW RP RUN RY SQ T TC TH TN TT VGM VH VW WA WD WM WU XH XQ XZ YS ZAL ZAS ZB ZBI ZC ZCA ZCB ZCE ZCL ZCO ZCR ZCU ZFE ZFS ZGE ZH ZK ZMG ZMN ZMO ZN ZNA ZNB ZNI ZO ZP ZPB ZS ZSB ZSE ZSI ZSL ZSN ZTA ZTE ZTI ZV ZW ZWA ZZN ZZR ZZZ BEST_BEFORE_DATE COLOR_TEXT COMMISSION DEPOSIT_SYSTEM DEPOSIT_TYPE ENERGY_CLASS EXPIRATION_DATE FEE KIND_OF_ARTICLE MATERIAL METER_LOCATION METER_NUMBER ORGANIC_CONTROL_BODY PACKAGING_MATERIAL PACKAGING_TYPE PROMOTIONAL_VARIANT SEAL_NUMBER SIZE_CODE SIZE_TEXT TRADING_UNIT WASTE_CODE WASTE_FRACTION WEEE_NUMBER ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "warning", Message: "[BR-FXEXT-04]-To ensure automated processing of the article attributes without bilateral reconciliation, only values from the code list UNTDED 6313+Factur-X-Extension should be used.", Location: d.Location(c0)})
	}
}

// contexte : //ram:IncludedSupplyChainTradeLineItem
func m127(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 36)
}

func r127(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $lineID := ram:AssociatedDocumentLineDocument/ram:LineID
	v_lineID := rt.FlatMap(ix.Children(c0, 37), func(n3382 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3382, 62) })
	_ = v_lineID
	// $subLineCode := ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode
	v_subLineCode := rt.FlatMap(ix.Children(c0, 37), func(n3383 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3383, 38) })
	_ = v_subLineCode
	// $parentID := normalize-space(ram:AssociatedDocumentLineDocument/ram:ParentLineID)
	v_parentID := rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 37), func(n3384 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3384, 116) })))
	_ = v_parentID
	// $isSublineGroup := $subLineCode = 'GROUP' and exists(ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount)
	v_isSublineGroup := (rt.AnyStr(d.Strings(v_subLineCode), "GROUP", rt.Eq) && rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 39), func(n3385 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3385, 40) }), func(n3386 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3386, 29) })))
	_ = v_isSublineGroup
	// $calculatedAmountBT131 := (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:ParentLineID = $lineID and (ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP' or ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'DETAIL')]/ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount)*100) div 100)
	v_calculatedAmountBT131 := rt.Div(rt.Round(rt.Mul(d.SumNodes(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n3391 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3391, 13) }), func(n3392 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n3392, 36), func(p3393 rt.Node) bool {
			return (rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p3393, 37), func(n3394 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3394, 116) })), d.Strings(v_lineID), rt.Eq) && (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p3393, 37), func(n3395 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3395, 38) })), "GROUP", rt.Eq) || rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p3393, 37), func(n3396 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3396, 38) })), "DETAIL", rt.Eq)))
		})
	}), func(n3397 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3397, 39) }), func(n3398 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3398, 40) }), func(n3399 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3399, 29) })), rt.DecInt(100))), rt.DecInt(100))
	_ = v_calculatedAmountBT131
	// $numberChildWG := count(//rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:ParentLineID = $lineID and ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP'])
	v_numberChildWG := rt.Count(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 14), func(n3404 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3404, 13) }), func(n3405 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n3405, 36), func(p3406 rt.Node) bool {
			return (rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p3406, 37), func(n3407 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3407, 116) })), d.Strings(v_lineID), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p3406, 37), func(n3408 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3408, 38) })), "GROUP", rt.Eq))
		})
	}))
	_ = v_numberChildWG
	// $numberChildWGAndBT131 := count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:ParentLineID = $lineID and ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode = 'GROUP']/ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount)
	v_numberChildWGAndBT131 := rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n3413 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3413, 13) }), func(n3414 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n3414, 36), func(p3415 rt.Node) bool {
			return (rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p3415, 37), func(n3416 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3416, 116) })), d.Strings(v_lineID), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p3415, 37), func(n3417 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3417, 38) })), "GROUP", rt.Eq))
		})
	}), func(n3418 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3418, 39) }), func(n3419 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3419, 40) }), func(n3420 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3420, 29) }))
	_ = v_numberChildWGAndBT131
	// [BR-FREXT-05] not(exists($subLineCode)) or (exists($subLineCode) and not(contains($subLineCode, ' ')) and contains(' DETAIL GROUP INFORMATION ', concat(' ', $subLineCode, ' ')))
	if !(!rt.Exists(v_subLineCode) || ((rt.Exists(v_subLineCode) && !strings.Contains(d.FirstString(v_subLineCode), " ")) && strings.Contains(" DETAIL GROUP INFORMATION ", (" "+d.FirstString(v_subLineCode)+" ")))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-05", Flag: "fatal", Message: "Code : '{ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode}' - [BR-FREXT-05]-The code for the subtype of the invoice line item (EXT-FR-FE-163) must be used from the Line Status Reason code list.", Location: d.Location(c0)})
	}
	// [BR-FREXT-06] $parentID ='' or ($parentID != '' and $subLineCode != '')
	if !(rt.CmpStr(v_parentID, "", rt.Eq) || (rt.CmpStr(v_parentID, "", rt.Ne) && rt.AnyStr(d.Strings(v_subLineCode), "", rt.Ne))) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-06", Flag: "fatal", Message: "[BR-FREXT-06]- For each item (BG-25), if the \"ID of the parent line\" (BT-X-304 / EXT-FR-FE-162) is used, the \"Subtype of the invoice item\" (BT-X-8 / EXT-FR-FE-163) must be specified.\"", Location: d.Location(c0)})
	}
	// [BR-FREXT-08] ($isSublineGroup and ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount = $calculatedAmountBT131) or not($isSublineGroup)
	if !((v_isSublineGroup && rt.AnyNum(d.Decs(rt.FlatMap(rt.FlatMap(ix.Children(c0, 39), func(n3421 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3421, 40) }), func(n3422 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3422, 29) })), v_calculatedAmountBT131, rt.Eq)) || !v_isSublineGroup) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-08", Flag: "fatal", Message: "Num line : {ram:AssociatedDocumentLineDocument/ram:LineID}, BT-131 : {ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount}, SommeBT-131 : {$calculatedAmountBT131}, Subline Code : {ram:AssociatedDocumentLineDocument/ram:LineStatusReasonCode} - [BR-FREXT-08]-If the \"Subtype of invoice line item\" (EXT-FR-FE-163 / BT-X-8) has the value \"GROUP\" and if the \"Invoice line net amount\" (BT-131) is specified, it MUST correspond to the sum of the \"Invoice line net amount\" (BT-131) of the next lower level for which the \"Subtype of the invoice line item\" (EXT-FR-FE-163) has the value \"DETAIL\" or \"GROUP\".", Location: d.Location(c0)})
	}
	// [BR-FREXT-11] ($parentID != '' and exists(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem[ram:AssociatedDocumentLineDocument/ram:LineID = $parentID and ram:AssociatedDocumentLineDocument/ram:LineID != $lineID])) or $parentID = ''
	if !((rt.CmpStr(v_parentID, "", rt.Ne) && rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n3427 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3427, 13) }), func(n3428 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n3428, 36), func(p3429 rt.Node) bool {
			return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p3429, 37), func(n3430 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3430, 62) })), v_parentID, rt.Eq) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(p3429, 37), func(n3431 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3431, 62) })), d.Strings(v_lineID), rt.Ne))
		})
	}))) || rt.CmpStr(v_parentID, "", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-11", Flag: "fatal", Message: "Num line : {ram:AssociatedDocumentLineDocument/ram:LineID}, ParentID : {$parentID} - [BR-FREXT-11]-Each \"Identifier of parent line\" (EXT-FR-FE-162) must refer to an existing \"Invoice line Identifier\" (BT-126) of another invoice line (BG-25).", Location: d.Location(c0)})
	}
	// [BR-FREXT-12] ($isSublineGroup and $numberChildWG = $numberChildWGAndBT131) or not($isSublineGroup)
	if !((v_isSublineGroup && rt.CmpNum(v_numberChildWG, v_numberChildWGAndBT131, rt.Eq)) || !v_isSublineGroup) {
		*out = append(*out, rt.ValidationError{ID: "BR-FREXT-12", Flag: "fatal", Message: "Num line : {ram:AssociatedDocumentLineDocument/ram:LineID} - [BR-FREXT-12]-If the \"Subtype of invoice line item\" (EXT-FR-FE-163 / BT-X-8) has the value \"GROUP\" and if the \"Invoice line net amount\" (BT-131) is specified, all lower levels which has \"Subtype of invoice line item\" (EXT-FR-FE-163) equal to \"GROUP\" MUST contain a \"Invoice line net amount\" (BT-131) value.", Location: d.Location(c0)})
	}
}

func dispatch(d *rt.Doc, ix *rt.Index, g *globals, n rt.Node, out *[]rt.ValidationError) {
	code := ix.Code(n)
	_ = code
	// pattern "EN16931-CII-Model"
	switch code {
	case 1:
		if m1(d, ix, g, n) {
			r1(d, ix, g, n, out)
		}
	case 3:
		if m2(d, ix, g, n) {
			r2(d, ix, g, n, out)
		}
	case 5:
		if m3(d, ix, g, n) {
			r3(d, ix, g, n, out)
		}
	case 6:
		if m23(d, ix, g, n) {
			r23(d, ix, g, n, out)
		}
	case 7:
		if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		}
	case 8:
		if m18(d, ix, g, n) {
			r18(d, ix, g, n, out)
		}
	case 12:
		if m5(d, ix, g, n) {
			r5(d, ix, g, n, out)
		}
	case 14:
		if m9(d, ix, g, n) {
			r9(d, ix, g, n, out)
		}
	case 18:
		if m6(d, ix, g, n) {
			r6(d, ix, g, n, out)
		} else if m7(d, ix, g, n) {
			r7(d, ix, g, n, out)
		} else if m12(d, ix, g, n) {
			r12(d, ix, g, n, out)
		} else if m13(d, ix, g, n) {
			r13(d, ix, g, n, out)
		}
	case 23:
		if m26(d, ix, g, n) {
			r26(d, ix, g, n, out)
		} else if m27(d, ix, g, n) {
			r27(d, ix, g, n, out)
		} else if m32(d, ix, g, n) {
			r32(d, ix, g, n, out)
		} else if m33(d, ix, g, n) {
			r33(d, ix, g, n, out)
		} else if m37(d, ix, g, n) {
			r37(d, ix, g, n, out)
		} else if m38(d, ix, g, n) {
			r38(d, ix, g, n, out)
		} else if m41(d, ix, g, n) {
			r41(d, ix, g, n, out)
		} else if m42(d, ix, g, n) {
			r42(d, ix, g, n, out)
		} else if m46(d, ix, g, n) {
			r46(d, ix, g, n, out)
		} else if m47(d, ix, g, n) {
			r47(d, ix, g, n, out)
		} else if m51(d, ix, g, n) {
			r51(d, ix, g, n, out)
		} else if m52(d, ix, g, n) {
			r52(d, ix, g, n, out)
		} else if m55(d, ix, g, n) {
			r55(d, ix, g, n, out)
		} else if m56(d, ix, g, n) {
			r56(d, ix, g, n, out)
		} else if m60(d, ix, g, n) {
			r60(d, ix, g, n, out)
		} else if m61(d, ix, g, n) {
			r61(d, ix, g, n, out)
		} else if m64(d, ix, g, n) {
			r64(d, ix, g, n, out)
		} else if m65(d, ix, g, n) {
			r65(d, ix, g, n, out)
		}
	case 24:
		if m25(d, ix, g, n) {
			r25(d, ix, g, n, out)
		} else if m40(d, ix, g, n) {
			r40(d, ix, g, n, out)
		} else if m45(d, ix, g, n) {
			r45(d, ix, g, n, out)
		} else if m50(d, ix, g, n) {
			r50(d, ix, g, n, out)
		} else if m63(d, ix, g, n) {
			r63(d, ix, g, n, out)
		}
	case 28:
		if m8(d, ix, g, n) {
			r8(d, ix, g, n, out)
		}
	case 34:
		if m22(d, ix, g, n) {
			r22(d, ix, g, n, out)
		}
	case 36:
		if m10(d, ix, g, n) {
			r10(d, ix, g, n, out)
		}
	case 37:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	case 53:
		if m20(d, ix, g, n) {
			r20(d, ix, g, n, out)
		}
	case 61:
		if m24(d, ix, g, n) {
			r24(d, ix, g, n, out)
		} else if m28(d, ix, g, n) {
			r28(d, ix, g, n, out)
		} else if m29(d, ix, g, n) {
			r29(d, ix, g, n, out)
		} else if m30(d, ix, g, n) {
			r30(d, ix, g, n, out)
		} else if m31(d, ix, g, n) {
			r31(d, ix, g, n, out)
		} else if m34(d, ix, g, n) {
			r34(d, ix, g, n, out)
		} else if m35(d, ix, g, n) {
			r35(d, ix, g, n, out)
		} else if m36(d, ix, g, n) {
			r36(d, ix, g, n, out)
		} else if m39(d, ix, g, n) {
			r39(d, ix, g, n, out)
		} else if m43(d, ix, g, n) {
			r43(d, ix, g, n, out)
		} else if m44(d, ix, g, n) {
			r44(d, ix, g, n, out)
		} else if m48(d, ix, g, n) {
			r48(d, ix, g, n, out)
		} else if m49(d, ix, g, n) {
			r49(d, ix, g, n, out)
		} else if m53(d, ix, g, n) {
			r53(d, ix, g, n, out)
		} else if m54(d, ix, g, n) {
			r54(d, ix, g, n, out)
		} else if m57(d, ix, g, n) {
			r57(d, ix, g, n, out)
		} else if m58(d, ix, g, n) {
			r58(d, ix, g, n, out)
		} else if m59(d, ix, g, n) {
			r59(d, ix, g, n, out)
		} else if m62(d, ix, g, n) {
			r62(d, ix, g, n, out)
		} else if m66(d, ix, g, n) {
			r66(d, ix, g, n, out)
		} else if m67(d, ix, g, n) {
			r67(d, ix, g, n, out)
		}
	case 70:
		if m14(d, ix, g, n) {
			r14(d, ix, g, n, out)
		} else if m15(d, ix, g, n) {
			r15(d, ix, g, n, out)
		}
	case 73:
		if m16(d, ix, g, n) {
			r16(d, ix, g, n, out)
		}
	case 76:
		if m17(d, ix, g, n) {
			r17(d, ix, g, n, out)
		}
	case 78:
		if m19(d, ix, g, n) {
			r19(d, ix, g, n, out)
		}
	case 80:
		if m21(d, ix, g, n) {
			r21(d, ix, g, n, out)
		}
	}
	// pattern "EN16931-CII-Syntax"
	switch code {
	case 6:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 8:
		if m68(d, ix, g, n) {
			r68(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 9:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m89(d, ix, g, n) {
			r89(d, ix, g, n, out)
		} else if m90(d, ix, g, n) {
			r90(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 12:
		if m82(d, ix, g, n) {
			r82(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 14:
		if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 16:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		} else if m97(d, ix, g, n) {
			r97(d, ix, g, n, out)
		}
	case 20:
		if m77(d, ix, g, n) {
			r77(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 21:
		if m83(d, ix, g, n) {
			r83(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 24:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m91(d, ix, g, n) {
			r91(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 28:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 36:
		if m72(d, ix, g, n) {
			r72(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 37:
		if m73(d, ix, g, n) {
			r73(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 39:
		if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 47:
		if m69(d, ix, g, n) {
			r69(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 49:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 51:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		} else if m98(d, ix, g, n) {
			r98(d, ix, g, n, out)
		}
	case 52:
		if m81(d, ix, g, n) {
			r81(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 62:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 63:
		if m74(d, ix, g, n) {
			r74(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 65:
		if m79(d, ix, g, n) {
			r79(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 67:
		if m76(d, ix, g, n) {
			r76(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 70:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		} else if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
		}
	case 73:
		if m75(d, ix, g, n) {
			r75(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 109:
		if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 181:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 327:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	default:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	}
	// pattern "EN16931-Codes"
	switch code {
	case 2:
		if m108(d, ix, g, n) {
			r108(d, ix, g, n, out)
		}
	case 6:
		if m107(d, ix, g, n) {
			r107(d, ix, g, n, out)
		} else if m110(d, ix, g, n) {
			r110(d, ix, g, n, out)
		}
	case 9:
		if m99(d, ix, g, n) {
			r99(d, ix, g, n, out)
		} else if m111(d, ix, g, n) {
			r111(d, ix, g, n, out)
		}
	case 17:
		if m109(d, ix, g, n) {
			r109(d, ix, g, n, out)
		}
	case 24:
		if m112(d, ix, g, n) {
			r112(d, ix, g, n, out)
		} else if m113(d, ix, g, n) {
			r113(d, ix, g, n, out)
		}
	case 26:
		if m114(d, ix, g, n) {
			r114(d, ix, g, n, out)
		} else if m115(d, ix, g, n) {
			r115(d, ix, g, n, out)
		} else if m116(d, ix, g, n) {
			r116(d, ix, g, n, out)
		} else if m117(d, ix, g, n) {
			r117(d, ix, g, n, out)
		} else if m118(d, ix, g, n) {
			r118(d, ix, g, n, out)
		}
	case 33:
		if m102(d, ix, g, n) {
			r102(d, ix, g, n, out)
		}
	case 34:
		if m100(d, ix, g, n) {
			r100(d, ix, g, n, out)
		}
	case 35:
		if m101(d, ix, g, n) {
			r101(d, ix, g, n, out)
		}
	case 57:
		if m123(d, ix, g, n) {
			r123(d, ix, g, n, out)
		}
	case 64:
		if m106(d, ix, g, n) {
			r106(d, ix, g, n, out)
		} else if m119(d, ix, g, n) {
			r119(d, ix, g, n, out)
		} else if m124(d, ix, g, n) {
			r124(d, ix, g, n, out)
		}
	case 66:
		if m121(d, ix, g, n) {
			r121(d, ix, g, n, out)
		}
	case 84:
		if m120(d, ix, g, n) {
			r120(d, ix, g, n, out)
		}
	case 89:
		if m103(d, ix, g, n) {
			r103(d, ix, g, n, out)
		}
	case 170:
		if m125(d, ix, g, n) {
			r125(d, ix, g, n, out)
		}
	case 184:
		if m121(d, ix, g, n) {
			r121(d, ix, g, n, out)
		}
	case 272:
		if m122(d, ix, g, n) {
			r122(d, ix, g, n, out)
		}
	case 329:
		if m104(d, ix, g, n) {
			r104(d, ix, g, n, out)
		}
	case 371:
		if m105(d, ix, g, n) {
			r105(d, ix, g, n, out)
		}
	}
	// pattern "pattern27"
	switch code {
	case 9:
		if m126(d, ix, g, n) {
			r126(d, ix, g, n, out)
		}
	}
	// pattern "pattern29"
	switch code {
	case 36:
		if m127(d, ix, g, n) {
			r127(d, ix, g, n, out)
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
