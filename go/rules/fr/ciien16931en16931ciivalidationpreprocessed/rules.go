// Code généré par sch2go — NE PAS MODIFIER.

package ciien16931en16931ciivalidationpreprocessed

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
	AssertsTotal    = 806
	AssertsCompiled = 806
)

// Unsupported liste ce que le générateur n'a pas pu traduire.
var Unsupported = []rt.Unsupported{}

var re0 = regexp.MustCompile("^\\s*(\\d{4})(1[0-2]|0[1-9]){1}(3[01]|[12][0-9]|0[1-9]){1}\\s*$")

// nameCode : code entier de chaque nom qualifié utilisé par les règles.
func nameCode(ns, local string) uint16 {
	switch local {
	case "AccountName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 309
		}
	case "ActualAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 22
		}
	case "ActualDeliverySupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 80
		}
	case "ActualDespatchSupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 207
		}
	case "ActualPickUpSupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 208
		}
	case "ActualReceiptSupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 210
		}
	case "ActualTradeCurrencyExchange":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 183
		}
	case "AdditionalReferenceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 159
		}
	case "AdditionalReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 3
		}
	case "AdditionalStreetName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 376
		}
	case "AllowanceChargeBasisAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 343
		}
	case "AllowanceTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 39
		}
	case "AmountTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 235
		}
	case "ApplicableHeaderTradeAgreement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 48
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
			return 142
		}
	case "ApplicableProductCharacteristic":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 68
		}
	case "ApplicableProductCharacteristicCondition":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 140
		}
	case "ApplicableReferencedStandard":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 141
		}
	case "ApplicableTradeDeliveryTerms":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 166
		}
	case "ApplicableTradePaymentDiscountTerms":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 320
		}
	case "ApplicableTradePaymentPenaltyTerms":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 319
		}
	case "ApplicableTradeSettlementFinancialCard":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 5
		}
	case "ApplicableTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 54
		}
	case "ApplicationSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 90
		}
	case "AppliedTradeAllowanceCharge":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 177
		}
	case "AreaDensityMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 122
		}
	case "AssociatedDocumentLineDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 55
		}
	case "AssociatedReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 188
		}
	case "AssociatedRegisteredTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 260
		}
	case "AttachedSpecifiedBinaryFile":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 339
		}
	case "AttachmentBinaryObject":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 275
		}
	case "AttentionOf":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 373
		}
	case "AuthorizedLegalRegistration":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 243
		}
	case "BIMSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 88
		}
	case "BasisAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 27
		}
	case "BasisQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 180
		}
	case "BilledQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 58
		}
	case "BillingSpecifiedPeriod":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 65
		}
	case "BrandName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 124
		}
	case "BrandOwnerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 161
		}
	case "BuildingName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 366
		}
	case "BuildingNumber":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 375
		}
	case "BusinessProcessSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 87
		}
	case "BuyerAgentTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 270
		}
	case "BuyerAssignedAccountantTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 264
		}
	case "BuyerDeductibleTaxSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 355
		}
	case "BuyerNonDeductibleTaxSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 356
		}
	case "BuyerOrderReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 168
		}
	case "BuyerReference":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 164
		}
	case "BuyerRepayableTaxSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 352
		}
	case "BuyerRequisitionerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 165
		}
	case "BuyerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 51
		}
	case "CalculatedAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 76
		}
	case "CalculatedRate":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 340
		}
	case "CalculationPercent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 179
		}
	case "CalculationSequenceNumeric":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 341
		}
	case "CareOf":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 374
		}
	case "CategoryCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 24
		}
	case "CategoryName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 349
		}
	case "CategoryTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 23
		}
	case "CertificationEvidenceReferenceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 149
		}
	case "ChangeReason":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 175
		}
	case "ChannelCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 249
		}
	case "ChargeAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 62
		}
	case "ChargeFreeQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 196
		}
	case "ChargeIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 18
		}
	case "ChargeTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 40
		}
	case "CitySubDivisionName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 370
		}
	case "ClassCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 2
		}
	case "ClassName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 145
		}
	case "ClassProductCharacteristic":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 147
		}
	case "ClearingSystemName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 310
		}
	case "ColourCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 128
		}
	case "ColourDescription":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 129
		}
	case "CompleteDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 360
		}
	case "CompleteNumber":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 254
		}
	case "ConsumptionReportReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 214
		}
	case "Content":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 108
		}
	case "ContentCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 105
		}
	case "ContentTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 138
		}
	case "ContinuousIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 364
		}
	case "ContractReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 170
		}
	case "ControlRequirementIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 96
		}
	case "CopyIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 94
		}
	case "CostReferenceDimensionPattern":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 236
		}
	case "CountryID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 17
		}
	case "CountryName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 371
		}
	case "CountrySubDivisionID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 372
		}
	case "CreditAvailableAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 306
		}
	case "CreditLimitAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 305
		}
	case "CreditReason":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 290
		}
	case "CreditReasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 289
		}
	case "CreditorReferenceIssuerID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 285
		}
	case "CreditorReferenceType":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 284
		}
	case "CreditorReferenceTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 283
		}
	case "CrossIndustryInvoice":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 14
		}
	case "CurrencyCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 344
		}
	case "CustomsDutyIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 346
		}
	case "DateTime":
		if ns == "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100" {
			return 93
		}
	case "DateTimeString":
		if ns == "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100" {
			return 47
		}
	case "DefinedTradeContact":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 244
		}
	case "DeliveryNoteReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 213
		}
	case "DeliveryTradeLocation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 186
		}
	case "DemandForecastReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 171
		}
	case "DepartmentName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 274
		}
	case "Description":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 69
		}
	case "DescriptionBinaryObject":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 276
		}
	case "DescriptionCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 109
		}
	case "DesignatedProductClassification":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 1
		}
	case "Designation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 130
		}
	case "DespatchAdviceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 211
		}
	case "DespatchedQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 201
		}
	case "DirectTelephoneUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 250
		}
	case "DiscountIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 219
		}
	case "DrainedNetWeightMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 126
		}
	case "DueDateDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 314
		}
	case "DueDateTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 83
		}
	case "DuePayableAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 32
		}
	case "DurationMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 358
		}
	case "EarliestOccurrenceDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 279
		}
	case "EffectiveSpecifiedPeriod":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 106
		}
	case "EmailURIUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 253
		}
	case "EndDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 66
		}
	case "EndItemName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 121
		}
	case "EndItemTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 120
		}
	case "EndPointURIUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 261
		}
	case "ExchangedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 45
		}
	case "ExchangedDocumentContext":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 43
		}
	case "ExemptionReason":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 77
		}
	case "ExemptionReasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 78
		}
	case "ExpiryDate":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 302
		}
	case "FactoringAgreementReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 323
		}
	case "FactoringListReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 324
		}
	case "FaxUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 252
		}
	case "FormattedCancellationAnnouncedLaunchDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 131
		}
	case "FormattedIssueDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 338
		}
	case "FormattedLatestProductDataChangeDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 132
		}
	case "FromEventCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 312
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
			return 227
		}
	case "GrossPriceProductTradePrice":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 63
		}
	case "GrossWeightMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 118
		}
	case "GuaranteeMethodCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 299
		}
	case "GuidelineSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 44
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
			return 103
		}
	case "IncludedReferencedProduct":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 162
		}
	case "IncludedSpecifiedMarketplace":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 192
		}
	case "IncludedSubordinateTradeLineItem":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 113
		}
	case "IncludedSupplyChainPackaging":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 203
		}
	case "IncludedSupplyChainTradeLineItem":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 36
		}
	case "IncludedTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 184
		}
	case "InclusiveIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 359
		}
	case "Indicator":
		if ns == "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100" {
			return 19
		}
	case "IndicatorString":
		if ns == "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100" {
			return 220
		}
	case "IndividualTradeProductInstance":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 148
		}
	case "Information":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 332
		}
	case "InformationAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 224
		}
	case "InformationNote":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 163
		}
	case "InspectionReferenceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 150
		}
	case "InstantMessagingUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 257
		}
	case "InstructionTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 315
		}
	case "InterestRatePercent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 307
		}
	case "InvoiceApplicableTradeCurrencyExchange":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 296
		}
	case "InvoiceCurrencyCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 35
		}
	case "InvoiceDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 287
		}
	case "InvoiceIssuerReference":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 217
		}
	case "InvoiceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 73
		}
	case "InvoiceeTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 292
		}
	case "InvoicerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 291
		}
	case "IssueDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 46
		}
	case "IssuerAssignedID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 4
		}
	case "IssuerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 107
		}
	case "ItemBuyerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 191
		}
	case "ItemSellerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 190
		}
	case "JobTitle":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 245
		}
	case "Jurisdiction":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 345
		}
	case "LanguageID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 97
		}
	case "LatestOccurrenceDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 278
		}
	case "LegalClassificationCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 242
		}
	case "LegalRightsOwnerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 160
		}
	case "LetterOfCreditReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 322
		}
	case "LineFive":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 368
		}
	case "LineFour":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 367
		}
	case "LineID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 56
		}
	case "LineStatusCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 111
		}
	case "LineStatusReasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 112
		}
	case "LineTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 29
		}
	case "LineTotalBasisAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 342
		}
	case "LinearSpatialDimension":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 153
		}
	case "LocationFinancialInstitutionAddress":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 311
		}
	case "LogoAssociatedSpecifiedBinaryFile":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 262
		}
	case "MSDSReferenceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 158
		}
	case "ManufacturerAssignedID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 115
		}
	case "ManufacturerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 156
		}
	case "MaximumLinearSpatialDimension":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 155
		}
	case "MaximumQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 174
		}
	case "MeasurementMethodCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 134
		}
	case "MessageStandardSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 92
		}
	case "MicrochipIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 301
		}
	case "MinimumLinearSpatialDimension":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 154
		}
	case "MinimumQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 173
		}
	case "MobileTelephoneUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 251
		}
	case "Name":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 50
		}
	case "NetIncludingTaxesLineTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 229
		}
	case "NetLineTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 228
		}
	case "NetPriceProductTradePrice":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 61
		}
	case "NetWeightMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 117
		}
	case "NextInvoiceDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 288
		}
	case "OccurrenceDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 81
		}
	case "OccurrenceLogisticsLocation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 281
		}
	case "OccurrenceSpecifiedPeriod":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 280
		}
	case "OpenIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 361
		}
	case "OrderResponseReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 267
		}
	case "OrderUnitConversionFactorNumeric":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 176
		}
	case "OriginTradeCountry":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 151
		}
	case "PackageQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 197
		}
	case "PackingListReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 215
		}
	case "ParentLineID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 110
		}
	case "PartialPaymentAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 318
		}
	case "PartialPaymentPercent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 316
		}
	case "PayableSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 232
		}
	case "PayeePartyCreditorFinancialAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 7
		}
	case "PayeeTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 71
		}
	case "PayerPartyDebtorFinancialAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 308
		}
	case "PayerSpecifiedDebtorFinancialInstitution":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 84
		}
	case "PayerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 294
		}
	case "PaymentApplicableTradeCurrencyExchange":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 297
		}
	case "PaymentChannelCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 298
		}
	case "PaymentCurrencyCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 286
		}
	case "PaymentMeansID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 317
		}
	case "PaymentMethodCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 300
		}
	case "PaymentReference":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 216
		}
	case "PerPackageUnitQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 199
		}
	case "PersonID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 247
		}
	case "PersonName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 273
		}
	case "PlaceApplicableTradeLocation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 357
		}
	case "PostOfficeBox":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 365
		}
	case "PostalTradeAddress":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 16
		}
	case "PrepaidIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 181
		}
	case "PresentationSpecifiedBinaryFile":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 157
		}
	case "PreviousDeliverySupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 282
		}
	case "PreviousRevisionID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 102
		}
	case "PriceListReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 269
		}
	case "ProFormaInvoiceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 321
		}
	case "ProductEndUserTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 266
		}
	case "ProductGroupID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 119
		}
	case "ProductUnitQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 198
		}
	case "ProductValueExcludingTobaccoTaxInformationAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 330
		}
	case "ProductWeightLossInformationAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 230
		}
	case "PromotionalDealReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 172
		}
	case "ProprietaryID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 11
		}
	case "PurchaseConditionsReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 271
		}
	case "PurchaseSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 237
		}
	case "Purpose":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 95
		}
	case "PurposeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 98
		}
	case "QuotationReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 169
		}
	case "RateApplicablePercent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 79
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
			return 233
		}
	case "ReceivedQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 195
		}
	case "ReceivingAdviceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 212
		}
	case "Reference":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 240
		}
	case "ReferenceTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 336
		}
	case "RelatedSupplyChainConsignment":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 204
		}
	case "RequestedDeliverySupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 209
		}
	case "RequestedQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 194
		}
	case "RequisitionerReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 189
		}
	case "Responsibility":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 246
		}
	case "RetailValueExcludingTaxInformationAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 328
		}
	case "RevisionDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 99
		}
	case "RevisionID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 101
		}
	case "RoleCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 241
		}
	case "RoundingAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 42
		}
	case "SalesAgentTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 263
		}
	case "SalesSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 238
		}
	case "ScenarioSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 89
		}
	case "SeasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 362
		}
	case "SectionName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 337
		}
	case "SellerAssignedAccountantTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 265
		}
	case "SellerAssignedID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 334
		}
	case "SellerOrderReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 167
		}
	case "SellerPayableTaxSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 353
		}
	case "SellerRefundableTaxSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 354
		}
	case "SellerTaxRepresentativeTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 75
		}
	case "SellerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 49
		}
	case "SequenceNumeric":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 178
		}
	case "ServiceSupplyTradeCountry":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 351
		}
	case "SetTriggerCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 234
		}
	case "SettlementPeriodMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 313
		}
	case "ShipFromTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 206
		}
	case "ShipToTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 15
		}
	case "SpecifiedAdvancePayment":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 325
		}
	case "SpecifiedContactPerson":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 259
		}
	case "SpecifiedDeliveryAdjustment":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 202
		}
	case "SpecifiedDocumentVersion":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 333
		}
	case "SpecifiedFinancialAdjustment":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 231
		}
	case "SpecifiedLegalOrganization":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 72
		}
	case "SpecifiedLineTradeAgreement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 60
		}
	case "SpecifiedLineTradeDelivery":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 57
		}
	case "SpecifiedLineTradeSettlement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 37
		}
	case "SpecifiedLogisticsServiceCharge":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 222
		}
	case "SpecifiedNote":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 258
		}
	case "SpecifiedProcuringProject":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 272
		}
	case "SpecifiedTaxRegistration":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 74
		}
	case "SpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 350
		}
	case "SpecifiedTradeAllowanceCharge":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 20
		}
	case "SpecifiedTradePaymentTerms":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 223
		}
	case "SpecifiedTradeProduct":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 59
		}
	case "SpecifiedTradeSettlementFinancialCard":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 239
		}
	case "SpecifiedTradeSettlementHeaderMonetarySummation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 28
		}
	case "SpecifiedTradeSettlementLineMonetarySummation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 38
		}
	case "SpecifiedTradeSettlementPaymentMeans":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 8
		}
	case "SpecifiedTransactionID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 85
		}
	case "StartDateFlexibilityCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 363
		}
	case "StartDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 67
		}
	case "StatusCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 335
		}
	case "StreetName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 369
		}
	case "SubBrandName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 125
		}
	case "SubClassCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 146
		}
	case "Subject":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 104
		}
	case "SubjectCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 114
		}
	case "SubordinateTradeCountrySubDivision":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 152
		}
	case "SubsetSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 91
		}
	case "SubtotalCalculatedTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 221
		}
	case "SupplyChainTradeTransaction":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 13
		}
	case "SupplyInstructionReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 268
		}
	case "SystemID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 143
		}
	case "SystemName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 144
		}
	case "TaxApplicableTradeCurrencyExchange":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 295
		}
	case "TaxBasisAllowanceRate":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 347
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
			return 82
		}
	case "TaxTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 34
		}
	case "TelephoneUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 248
		}
	case "TelexUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 255
		}
	case "TestIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 86
		}
	case "TheoreticalWeightMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 200
		}
	case "TotalAdjustmentAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 218
		}
	case "TotalAllowanceChargeAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 225
		}
	case "TotalDepositFeeInformationAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 329
		}
	case "TotalDiscountAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 327
		}
	case "TotalPrepaidAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 41
		}
	case "TotalRetailValueInformationAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 226
		}
	case "TradeComparisonReferencePrice":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 187
		}
	case "TradeName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 116
		}
	case "TradingBusinessName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 293
		}
	case "Type":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 348
		}
	case "TypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 9
		}
	case "URIID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 53
		}
	case "URIUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 52
		}
	case "UltimateCustomerOrderReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 193
		}
	case "UltimatePayeeTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 326
		}
	case "UltimateShipToTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 205
		}
	case "UnitBasisAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 182
		}
	case "UnitQuantity":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 277
		}
	case "UseDescription":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 123
		}
	case "VOIPUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 256
		}
	case "ValidFromDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 304
		}
	case "ValiditySpecifiedPeriod":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 185
		}
	case "ValuationBreakdownStatement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 331
		}
	case "Value":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 70
		}
	case "ValueCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 135
		}
	case "ValueDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 136
		}
	case "ValueIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 137
		}
	case "ValueMeasure":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 133
		}
	case "ValueSpecifiedBinaryFile":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 139
		}
	case "VariableMeasureIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 127
		}
	case "VerificationNumeric":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 303
		}
	case "VersionID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 100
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
	h6v    []rt.Node
	h6ok   bool
	h7v    []rt.Node
	h7ok   bool
	h8v    []rt.Node
	h8ok   bool
	h9v    []rt.Node
	h9ok   bool
	h10v   []rt.Node
	h10ok  bool
	h11v   []rt.Node
	h11ok  bool
	h12v   []rt.Node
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
	h76v   []rt.Dec
	h76ok  bool
	h77v   []rt.Dec
	h77ok  bool
	h78v   []rt.Dec
	h78ok  bool
	h79v   []rt.Dec
	h79ok  bool
	h80v   []rt.Dec
	h80ok  bool
	h81v   []rt.Dec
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
	h106v  []rt.Dec
	h106ok bool
	h107v  []rt.Dec
	h107ok bool
	h108v  []rt.Dec
	h108ok bool
	h109v  []rt.Dec
	h109ok bool
	h110v  []rt.Dec
	h110ok bool
	h111v  []rt.Dec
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
	h118v  []rt.Dec
	h118ok bool
	h119v  []rt.Dec
	h119ok bool
	h120v  []rt.Dec
	h120ok bool
	h121v  []rt.Dec
	h121ok bool
	h122v  []rt.Dec
	h122ok bool
	h123v  []rt.Dec
	h123ok bool
	h124v  []rt.Node
	h124ok bool
	h125v  []rt.Node
	h125ok bool
	h126v  []rt.Node
	h126ok bool
	h127v  []rt.Node
	h127ok bool
	h128v  []rt.Node
	h128ok bool
	h129v  []rt.Node
	h129ok bool
	h130v  []rt.Dec
	h130ok bool
	h131v  []rt.Dec
	h131ok bool
	h132v  []rt.Dec
	h132ok bool
	h133v  []rt.Dec
	h133ok bool
	h134v  []rt.Dec
	h134ok bool
	h135v  []rt.Dec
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
	h147v  []rt.Dec
	h147ok bool
	h148v  []rt.Dec
	h148ok bool
	h149v  []rt.Dec
	h149ok bool
	h150v  []rt.Node
	h150ok bool
	h151v  []rt.Node
	h151ok bool
	h152v  []rt.Node
	h152ok bool
	h153v  []rt.Node
	h153ok bool
	h154v  []rt.Node
	h154ok bool
	h155v  []rt.Node
	h155ok bool
	h156v  []rt.Node
	h156ok bool
	h157v  []rt.Node
	h157ok bool
	h158v  []rt.Node
	h158ok bool
	h159v  []rt.Node
	h159ok bool
	h160v  []rt.Node
	h160ok bool
	h161v  []rt.Node
	h161ok bool
	h162v  []rt.Node
	h162ok bool
	h163v  []rt.Node
	h163ok bool
	h164v  []rt.Node
	h164ok bool
	h165v  []rt.Node
	h165ok bool
	h166v  []rt.Node
	h166ok bool
	h167v  []rt.Node
	h167ok bool
	h168v  []rt.Node
	h168ok bool
	h169v  []rt.Dec
	h169ok bool
	h170v  []rt.Dec
	h170ok bool
	h171v  []rt.Dec
	h171ok bool
	h172v  []rt.Dec
	h172ok bool
	h173v  []rt.Dec
	h173ok bool
	h174v  []rt.Dec
	h174ok bool
	h175v  []rt.Node
	h175ok bool
	h176v  []rt.Node
	h176ok bool
	h177v  []rt.Node
	h177ok bool
	h178v  []rt.Node
	h178ok bool
	h179v  []rt.Node
	h179ok bool
	h180v  []rt.Node
	h180ok bool
	h181v  []rt.Node
	h181ok bool
	h182v  []rt.Node
	h182ok bool
	h183v  []rt.Node
	h183ok bool
	h184v  []rt.Node
	h184ok bool
	h185v  []rt.Node
	h185ok bool
	h186v  []rt.Node
	h186ok bool
	h187v  []rt.Node
	h187ok bool
	h188v  []string
	h188ok bool
}

func newGlobals(d *rt.Doc, ix *rt.Index) *globals {
	g := &globals{d: d, ix: ix}
	return g
}

func (g *globals) h0() iter.Seq[rt.Node] {
	if !g.h0ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h0v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n34 rt.Node) iter.Seq[rt.Node] { return ix.Children(n34, 13) }), func(n35 rt.Node) iter.Seq[rt.Node] { return ix.Children(n35, 21) }), func(n36 rt.Node) iter.Seq[rt.Node] { return ix.Children(n36, 33) }))
		g.h0ok = true
	}
	return rt.SliceSeq(g.h0v)
}

func (g *globals) h1() iter.Seq[rt.Node] {
	if !g.h1ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h1v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n37 rt.Node) iter.Seq[rt.Node] { return ix.Children(n37, 13) }), func(n38 rt.Node) iter.Seq[rt.Node] { return ix.Children(n38, 21) }), func(n39 rt.Node) iter.Seq[rt.Node] { return ix.Children(n39, 33) }))
		g.h1ok = true
	}
	return rt.SliceSeq(g.h1v)
}

func (g *globals) h2() iter.Seq[rt.Node] {
	if !g.h2ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h2v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n41 rt.Node) iter.Seq[rt.Node] { return ix.Children(n41, 13) }), func(n42 rt.Node) iter.Seq[rt.Node] { return ix.Children(n42, 21) }), func(n43 rt.Node) iter.Seq[rt.Node] { return ix.Children(n43, 33) }))
		g.h2ok = true
	}
	return rt.SliceSeq(g.h2v)
}

func (g *globals) h3() iter.Seq[rt.Node] {
	if !g.h3ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h3v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n44 rt.Node) iter.Seq[rt.Node] { return ix.Children(n44, 13) }), func(n45 rt.Node) iter.Seq[rt.Node] { return ix.Children(n45, 21) }), func(n46 rt.Node) iter.Seq[rt.Node] { return ix.Children(n46, 33) }))
		g.h3ok = true
	}
	return rt.SliceSeq(g.h3v)
}

func (g *globals) h4() iter.Seq[rt.Node] {
	if !g.h4ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h4v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n47 rt.Node) iter.Seq[rt.Node] { return ix.Children(n47, 13) }), func(n48 rt.Node) iter.Seq[rt.Node] { return ix.Children(n48, 21) }), func(n49 rt.Node) iter.Seq[rt.Node] { return ix.Children(n49, 35) }))
		g.h4ok = true
	}
	return rt.SliceSeq(g.h4v)
}

func (g *globals) h5() iter.Seq[rt.Node] {
	if !g.h5ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h5v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n55 rt.Node) iter.Seq[rt.Node] { return ix.Children(n55, 13) }), func(n56 rt.Node) iter.Seq[rt.Node] { return ix.Children(n56, 21) }), func(n57 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n57, 20), func(p58 rt.Node) bool {
				return rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p58, 18), func(n59 rt.Node) iter.Seq[rt.Node] { return ix.Children(n59, 19) })), rt.BoolOpt(false), rt.Eq)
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
		g.h6v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n60 rt.Node) iter.Seq[rt.Node] { return ix.Children(n60, 13) }), func(n61 rt.Node) iter.Seq[rt.Node] { return ix.Children(n61, 21) }), func(n62 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n62, 20), func(p63 rt.Node) bool {
				return rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p63, 18), func(n64 rt.Node) iter.Seq[rt.Node] { return ix.Children(n64, 19) })), rt.BoolOpt(false), rt.Eq)
			})
		}), func(n65 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n65, 22), 0) }))
		g.h6ok = true
	}
	return rt.SliceSeq(g.h6v)
}

func (g *globals) h7() iter.Seq[rt.Node] {
	if !g.h7ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h7v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n66 rt.Node) iter.Seq[rt.Node] { return ix.Children(n66, 13) }), func(n67 rt.Node) iter.Seq[rt.Node] { return ix.Children(n67, 21) }), func(n68 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n68, 20), func(p69 rt.Node) bool {
				return rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p69, 18), func(n70 rt.Node) iter.Seq[rt.Node] { return ix.Children(n70, 19) })), rt.BoolOpt(true), rt.Eq)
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
		g.h8v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n71 rt.Node) iter.Seq[rt.Node] { return ix.Children(n71, 13) }), func(n72 rt.Node) iter.Seq[rt.Node] { return ix.Children(n72, 21) }), func(n73 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n73, 20), func(p74 rt.Node) bool {
				return rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p74, 18), func(n75 rt.Node) iter.Seq[rt.Node] { return ix.Children(n75, 19) })), rt.BoolOpt(true), rt.Eq)
			})
		}), func(n76 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n76, 22), 0) }))
		g.h8ok = true
	}
	return rt.SliceSeq(g.h8v)
}

func (g *globals) h9() iter.Seq[rt.Node] {
	if !g.h9ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h9v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n78 rt.Node) iter.Seq[rt.Node] { return ix.Children(n78, 13) }), func(n79 rt.Node) iter.Seq[rt.Node] { return ix.Children(n79, 21) }), func(n80 rt.Node) iter.Seq[rt.Node] { return ix.Children(n80, 35) }))
		g.h9ok = true
	}
	return rt.SliceSeq(g.h9v)
}

func (g *globals) h10() iter.Seq[rt.Node] {
	if !g.h10ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h10v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n81 rt.Node) iter.Seq[rt.Node] { return ix.Children(n81, 13) }), func(n82 rt.Node) iter.Seq[rt.Node] { return ix.Children(n82, 21) }), func(n83 rt.Node) iter.Seq[rt.Node] { return ix.Children(n83, 35) }))
		g.h10ok = true
	}
	return rt.SliceSeq(g.h10v)
}

func (g *globals) h11() iter.Seq[rt.Node] {
	if !g.h11ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h11v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n85 rt.Node) iter.Seq[rt.Node] { return ix.Children(n85, 13) }), func(n86 rt.Node) iter.Seq[rt.Node] { return ix.Children(n86, 21) }), func(n87 rt.Node) iter.Seq[rt.Node] { return ix.Children(n87, 33) }))
		g.h11ok = true
	}
	return rt.SliceSeq(g.h11v)
}

func (g *globals) h12() iter.Seq[rt.Node] {
	if !g.h12ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h12v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n88 rt.Node) iter.Seq[rt.Node] { return ix.Children(n88, 13) }), func(n89 rt.Node) iter.Seq[rt.Node] { return ix.Children(n89, 21) }), func(n90 rt.Node) iter.Seq[rt.Node] { return ix.Children(n90, 33) }))
		g.h12ok = true
	}
	return rt.SliceSeq(g.h12v)
}

func (g *globals) h13() iter.Seq[rt.Node] {
	if !g.h13ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h13v = rt.Collect(ix.Descendants(rt.Node(0), 36))
		g.h13ok = true
	}
	return rt.SliceSeq(g.h13v)
}

func (g *globals) h14() iter.Seq[rt.Node] {
	if !g.h14ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h14v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n137 rt.Node) iter.Seq[rt.Node] { return ix.Children(n137, 13) }), func(n138 rt.Node) iter.Seq[rt.Node] { return ix.Children(n138, 21) }), func(n139 rt.Node) iter.Seq[rt.Node] { return ix.Children(n139, 35) }))
		g.h14ok = true
	}
	return rt.SliceSeq(g.h14v)
}

func (g *globals) h15() iter.Seq[rt.Node] {
	if !g.h15ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h15v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n151 rt.Node) iter.Seq[rt.Node] { return ix.Children(n151, 13) }), func(n152 rt.Node) iter.Seq[rt.Node] { return ix.Children(n152, 21) }), func(n153 rt.Node) iter.Seq[rt.Node] { return ix.Children(n153, 28) }), func(n154 rt.Node) iter.Seq[rt.Node] { return ix.Children(n154, 31) }))
		g.h15ok = true
	}
	return rt.SliceSeq(g.h15v)
}

func (g *globals) h16() iter.Seq[rt.Node] {
	if !g.h16ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h16v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n155 rt.Node) iter.Seq[rt.Node] { return ix.Children(n155, 13) }), func(n156 rt.Node) iter.Seq[rt.Node] { return ix.Children(n156, 21) }), func(n157 rt.Node) iter.Seq[rt.Node] { return ix.Children(n157, 28) }), func(n158 rt.Node) iter.Seq[rt.Node] { return ix.Children(n158, 30) }))
		g.h16ok = true
	}
	return rt.SliceSeq(g.h16v)
}

func (g *globals) h17() iter.Seq[rt.Node] {
	if !g.h17ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h17v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n169 rt.Node) iter.Seq[rt.Node] { return ix.Children(n169, 13) }), func(n170 rt.Node) iter.Seq[rt.Node] { return ix.Children(n170, 21) }), func(n171 rt.Node) iter.Seq[rt.Node] { return ix.Children(n171, 28) }), func(n172 rt.Node) iter.Seq[rt.Node] { return ix.Children(n172, 31) }))
		g.h17ok = true
	}
	return rt.SliceSeq(g.h17v)
}

func (g *globals) h18() iter.Seq[rt.Node] {
	if !g.h18ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h18v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n173 rt.Node) iter.Seq[rt.Node] { return ix.Children(n173, 13) }), func(n174 rt.Node) iter.Seq[rt.Node] { return ix.Children(n174, 21) }), func(n175 rt.Node) iter.Seq[rt.Node] { return ix.Children(n175, 28) }), func(n176 rt.Node) iter.Seq[rt.Node] { return ix.Children(n176, 30) }))
		g.h18ok = true
	}
	return rt.SliceSeq(g.h18v)
}

func (g *globals) h19() iter.Seq[rt.Node] {
	if !g.h19ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h19v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n177 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n177, 54), func(p178 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p178, 24)), "S", rt.Eq) })
		}))
		g.h19ok = true
	}
	return rt.SliceSeq(g.h19v)
}

func (g *globals) h20() iter.Seq[rt.Node] {
	if !g.h20ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h20v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n179 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n179, 54), func(p180 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p180, 24)), "S", rt.Eq) })
		}))
		g.h20ok = true
	}
	return rt.SliceSeq(g.h20v)
}

func (g *globals) h21() iter.Seq[rt.Node] {
	if !g.h21ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h21v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n181 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n181, 54), func(p182 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p182, 24)), "S", rt.Eq) })
		}))
		g.h21ok = true
	}
	return rt.SliceSeq(g.h21v)
}

func (g *globals) h22() iter.Seq[rt.Node] {
	if !g.h22ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h22v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p183 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p183, 24)), "S", rt.Eq) }))
		g.h22ok = true
	}
	return rt.SliceSeq(g.h22v)
}

func (g *globals) h23() iter.Seq[rt.Node] {
	if !g.h23ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h23v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n184 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n184, 54), func(p185 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p185, 24)), "S", rt.Eq) })
		}))
		g.h23ok = true
	}
	return rt.SliceSeq(g.h23v)
}

func (g *globals) h24() iter.Seq[rt.Node] {
	if !g.h24ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h24v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p186 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p186, 24)), "S", rt.Eq) }))
		g.h24ok = true
	}
	return rt.SliceSeq(g.h24v)
}

func (g *globals) h25() iter.Seq[rt.Node] {
	if !g.h25ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h25v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n187 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n187, 54), func(p188 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p188, 24)), "Z", rt.Eq) })
		}))
		g.h25ok = true
	}
	return rt.SliceSeq(g.h25v)
}

func (g *globals) h26() iter.Seq[rt.Node] {
	if !g.h26ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h26v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n189 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n189, 54), func(p190 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p190, 24)), "Z", rt.Eq) })
		}))
		g.h26ok = true
	}
	return rt.SliceSeq(g.h26v)
}

func (g *globals) h27() iter.Seq[rt.Node] {
	if !g.h27ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h27v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p191 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p191, 24)), "Z", rt.Eq) }))
		g.h27ok = true
	}
	return rt.SliceSeq(g.h27v)
}

func (g *globals) h28() iter.Seq[rt.Node] {
	if !g.h28ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h28v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n192 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n192, 54), func(p193 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p193, 24)), "Z", rt.Eq) })
		}))
		g.h28ok = true
	}
	return rt.SliceSeq(g.h28v)
}

func (g *globals) h29() iter.Seq[rt.Node] {
	if !g.h29ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h29v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n194 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n194, 54), func(p195 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p195, 24)), "Z", rt.Eq) })
		}))
		g.h29ok = true
	}
	return rt.SliceSeq(g.h29v)
}

func (g *globals) h30() iter.Seq[rt.Node] {
	if !g.h30ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h30v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p196 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p196, 24)), "Z", rt.Eq) }))
		g.h30ok = true
	}
	return rt.SliceSeq(g.h30v)
}

func (g *globals) h31() iter.Seq[rt.Node] {
	if !g.h31ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h31v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n197 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n197, 54), func(p198 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p198, 24)), "E", rt.Eq) })
		}))
		g.h31ok = true
	}
	return rt.SliceSeq(g.h31v)
}

func (g *globals) h32() iter.Seq[rt.Node] {
	if !g.h32ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h32v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n199 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n199, 54), func(p200 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p200, 24)), "E", rt.Eq) })
		}))
		g.h32ok = true
	}
	return rt.SliceSeq(g.h32v)
}

func (g *globals) h33() iter.Seq[rt.Node] {
	if !g.h33ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h33v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p201 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p201, 24)), "E", rt.Eq) }))
		g.h33ok = true
	}
	return rt.SliceSeq(g.h33v)
}

func (g *globals) h34() iter.Seq[rt.Node] {
	if !g.h34ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h34v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n202 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n202, 54), func(p203 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p203, 24)), "E", rt.Eq) })
		}))
		g.h34ok = true
	}
	return rt.SliceSeq(g.h34v)
}

func (g *globals) h35() iter.Seq[rt.Node] {
	if !g.h35ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h35v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n204 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n204, 54), func(p205 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p205, 24)), "E", rt.Eq) })
		}))
		g.h35ok = true
	}
	return rt.SliceSeq(g.h35v)
}

func (g *globals) h36() iter.Seq[rt.Node] {
	if !g.h36ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h36v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p206 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p206, 24)), "E", rt.Eq) }))
		g.h36ok = true
	}
	return rt.SliceSeq(g.h36v)
}

func (g *globals) h37() iter.Seq[rt.Node] {
	if !g.h37ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h37v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n207 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n207, 54), func(p208 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p208, 24)), "AE", rt.Eq) })
		}))
		g.h37ok = true
	}
	return rt.SliceSeq(g.h37v)
}

func (g *globals) h38() iter.Seq[rt.Node] {
	if !g.h38ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h38v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n209 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n209, 54), func(p210 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p210, 24)), "AE", rt.Eq) })
		}))
		g.h38ok = true
	}
	return rt.SliceSeq(g.h38v)
}

func (g *globals) h39() iter.Seq[rt.Node] {
	if !g.h39ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h39v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p211 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p211, 24)), "AE", rt.Eq) }))
		g.h39ok = true
	}
	return rt.SliceSeq(g.h39v)
}

func (g *globals) h40() iter.Seq[rt.Node] {
	if !g.h40ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h40v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n212 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n212, 54), func(p213 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p213, 24)), "AE", rt.Eq) })
		}))
		g.h40ok = true
	}
	return rt.SliceSeq(g.h40v)
}

func (g *globals) h41() iter.Seq[rt.Node] {
	if !g.h41ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h41v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n214 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n214, 54), func(p215 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p215, 24)), "AE", rt.Eq) })
		}))
		g.h41ok = true
	}
	return rt.SliceSeq(g.h41v)
}

func (g *globals) h42() iter.Seq[rt.Node] {
	if !g.h42ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h42v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p216 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p216, 24)), "AE", rt.Eq) }))
		g.h42ok = true
	}
	return rt.SliceSeq(g.h42v)
}

func (g *globals) h43() iter.Seq[rt.Node] {
	if !g.h43ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h43v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n217 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n217, 54), func(p218 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p218, 24)), "K", rt.Eq) })
		}))
		g.h43ok = true
	}
	return rt.SliceSeq(g.h43v)
}

func (g *globals) h44() iter.Seq[rt.Node] {
	if !g.h44ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h44v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n219 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n219, 54), func(p220 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p220, 24)), "K", rt.Eq) })
		}))
		g.h44ok = true
	}
	return rt.SliceSeq(g.h44v)
}

func (g *globals) h45() iter.Seq[rt.Node] {
	if !g.h45ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h45v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p221 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p221, 24)), "K", rt.Eq) }))
		g.h45ok = true
	}
	return rt.SliceSeq(g.h45v)
}

func (g *globals) h46() iter.Seq[rt.Node] {
	if !g.h46ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h46v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n222 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n222, 54), func(p223 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p223, 24)), "K", rt.Eq) })
		}))
		g.h46ok = true
	}
	return rt.SliceSeq(g.h46v)
}

func (g *globals) h47() iter.Seq[rt.Node] {
	if !g.h47ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h47v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n224 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n224, 54), func(p225 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p225, 24)), "K", rt.Eq) })
		}))
		g.h47ok = true
	}
	return rt.SliceSeq(g.h47v)
}

func (g *globals) h48() iter.Seq[rt.Node] {
	if !g.h48ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h48v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p226 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p226, 24)), "K", rt.Eq) }))
		g.h48ok = true
	}
	return rt.SliceSeq(g.h48v)
}

func (g *globals) h49() iter.Seq[rt.Node] {
	if !g.h49ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h49v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n227 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n227, 54), func(p228 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p228, 24)), "G", rt.Eq) })
		}))
		g.h49ok = true
	}
	return rt.SliceSeq(g.h49v)
}

func (g *globals) h50() iter.Seq[rt.Node] {
	if !g.h50ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h50v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n229 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n229, 54), func(p230 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p230, 24)), "G", rt.Eq) })
		}))
		g.h50ok = true
	}
	return rt.SliceSeq(g.h50v)
}

func (g *globals) h51() iter.Seq[rt.Node] {
	if !g.h51ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h51v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p231 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p231, 24)), "G", rt.Eq) }))
		g.h51ok = true
	}
	return rt.SliceSeq(g.h51v)
}

func (g *globals) h52() iter.Seq[rt.Node] {
	if !g.h52ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h52v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n232 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n232, 54), func(p233 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p233, 24)), "G", rt.Eq) })
		}))
		g.h52ok = true
	}
	return rt.SliceSeq(g.h52v)
}

func (g *globals) h53() iter.Seq[rt.Node] {
	if !g.h53ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h53v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n234 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n234, 54), func(p235 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p235, 24)), "G", rt.Eq) })
		}))
		g.h53ok = true
	}
	return rt.SliceSeq(g.h53v)
}

func (g *globals) h54() iter.Seq[rt.Node] {
	if !g.h54ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h54v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p236 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p236, 24)), "G", rt.Eq) }))
		g.h54ok = true
	}
	return rt.SliceSeq(g.h54v)
}

func (g *globals) h55() iter.Seq[rt.Node] {
	if !g.h55ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h55v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n237 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n237, 54), func(p238 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p238, 24)), "O", rt.Eq) })
		}))
		g.h55ok = true
	}
	return rt.SliceSeq(g.h55v)
}

func (g *globals) h56() iter.Seq[rt.Node] {
	if !g.h56ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h56v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n239 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n239, 54), func(p240 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p240, 24)), "O", rt.Eq) })
		}))
		g.h56ok = true
	}
	return rt.SliceSeq(g.h56v)
}

func (g *globals) h57() iter.Seq[rt.Node] {
	if !g.h57ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h57v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n241 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n241, 54), func(p242 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p242, 24)), "O", rt.Eq) })
		}))
		g.h57ok = true
	}
	return rt.SliceSeq(g.h57v)
}

func (g *globals) h58() iter.Seq[rt.Node] {
	if !g.h58ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h58v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p243 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p243, 24)), "O", rt.Eq) }))
		g.h58ok = true
	}
	return rt.SliceSeq(g.h58v)
}

func (g *globals) h59() iter.Seq[rt.Node] {
	if !g.h59ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h59v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n244 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n244, 54), func(p245 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p245, 24)), "L", rt.Eq) })
		}))
		g.h59ok = true
	}
	return rt.SliceSeq(g.h59v)
}

func (g *globals) h60() iter.Seq[rt.Node] {
	if !g.h60ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h60v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n246 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n246, 54), func(p247 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p247, 24)), "L", rt.Eq) })
		}))
		g.h60ok = true
	}
	return rt.SliceSeq(g.h60v)
}

func (g *globals) h61() iter.Seq[rt.Node] {
	if !g.h61ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h61v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n248 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n248, 54), func(p249 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p249, 24)), "L", rt.Eq) })
		}))
		g.h61ok = true
	}
	return rt.SliceSeq(g.h61v)
}

func (g *globals) h62() iter.Seq[rt.Node] {
	if !g.h62ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h62v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p250 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p250, 24)), "L", rt.Eq) }))
		g.h62ok = true
	}
	return rt.SliceSeq(g.h62v)
}

func (g *globals) h63() iter.Seq[rt.Node] {
	if !g.h63ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h63v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n251 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n251, 54), func(p252 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p252, 24)), "L", rt.Eq) })
		}))
		g.h63ok = true
	}
	return rt.SliceSeq(g.h63v)
}

func (g *globals) h64() iter.Seq[rt.Node] {
	if !g.h64ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h64v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p253 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p253, 24)), "L", rt.Eq) }))
		g.h64ok = true
	}
	return rt.SliceSeq(g.h64v)
}

func (g *globals) h65() iter.Seq[rt.Node] {
	if !g.h65ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h65v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n254 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n254, 54), func(p255 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p255, 24)), "M", rt.Eq) })
		}))
		g.h65ok = true
	}
	return rt.SliceSeq(g.h65v)
}

func (g *globals) h66() iter.Seq[rt.Node] {
	if !g.h66ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h66v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n256 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n256, 54), func(p257 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p257, 24)), "M", rt.Eq) })
		}))
		g.h66ok = true
	}
	return rt.SliceSeq(g.h66v)
}

func (g *globals) h67() iter.Seq[rt.Node] {
	if !g.h67ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h67v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 37), func(n258 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n258, 54), func(p259 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p259, 24)), "M", rt.Eq) })
		}))
		g.h67ok = true
	}
	return rt.SliceSeq(g.h67v)
}

func (g *globals) h68() iter.Seq[rt.Node] {
	if !g.h68ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h68v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p260 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p260, 24)), "M", rt.Eq) }))
		g.h68ok = true
	}
	return rt.SliceSeq(g.h68v)
}

func (g *globals) h69() iter.Seq[rt.Node] {
	if !g.h69ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h69v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n261 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n261, 54), func(p262 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p262, 24)), "M", rt.Eq) })
		}))
		g.h69ok = true
	}
	return rt.SliceSeq(g.h69v)
}

func (g *globals) h70() iter.Seq[rt.Node] {
	if !g.h70ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h70v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p263 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p263, 24)), "M", rt.Eq) }))
		g.h70ok = true
	}
	return rt.SliceSeq(g.h70v)
}

func (g *globals) h71() iter.Seq[rt.Node] {
	if !g.h71ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h71v = rt.Collect(ix.Descendants(rt.Node(0), 17))
		g.h71ok = true
	}
	return rt.SliceSeq(g.h71v)
}

func (g *globals) h72() iter.Seq[rt.Node] {
	if !g.h72ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h72v = rt.Collect(ix.Descendants(rt.Node(0), 24))
		g.h72ok = true
	}
	return rt.SliceSeq(g.h72v)
}

func (g *globals) h73() iter.Seq[rt.Node] {
	if !g.h73ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h73v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 13), func(n285 rt.Node) iter.Seq[rt.Node] { return ix.Children(n285, 21) }), func(n286 rt.Node) iter.Seq[rt.Node] { return ix.Children(n286, 54) }))
		g.h73ok = true
	}
	return rt.SliceSeq(g.h73v)
}

func (g *globals) h74() iter.Seq[rt.Node] {
	if !g.h74ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h74v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n341 rt.Node) iter.Seq[rt.Node] { return ix.Children(n341, 13) }), func(n342 rt.Node) iter.Seq[rt.Node] { return ix.Children(n342, 21) }), func(n343 rt.Node) iter.Seq[rt.Node] { return ix.Children(n343, 35) }))
		g.h74ok = true
	}
	return rt.SliceSeq(g.h74v)
}

func (g *globals) h75() iter.Seq[rt.Node] {
	if !g.h75ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h75v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n345 rt.Node) iter.Seq[rt.Node] { return ix.Children(n345, 13) }), func(n346 rt.Node) iter.Seq[rt.Node] { return ix.Children(n346, 21) }), func(n347 rt.Node) iter.Seq[rt.Node] { return ix.Children(n347, 54) }), func(n348 rt.Node) iter.Seq[rt.Node] { return ix.Children(n348, 76) }))
		g.h75ok = true
	}
	return rt.SliceSeq(g.h75v)
}

func (g *globals) h76() iter.Seq[rt.Dec] {
	if !g.h76ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h76v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n355 rt.Node) iter.Seq[rt.Node] { return ix.Children(n355, 13) }), func(n356 rt.Node) iter.Seq[rt.Node] { return ix.Children(n356, 36) }), func(n357 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n357, 37), func(p358 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p358, 54), func(n359 rt.Node) iter.Seq[rt.Node] { return ix.Children(n359, 24) })), "AE", rt.Eq)
			})
		}), func(n360 rt.Node) iter.Seq[rt.Node] { return ix.Children(n360, 38) }), func(m361 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m361, 29)) }))
		g.h76ok = true
	}
	return rt.SliceSeq(g.h76v)
}

func (g *globals) h77() iter.Seq[rt.Dec] {
	if !g.h77ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h77v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n362 rt.Node) iter.Seq[rt.Node] { return ix.Children(n362, 13) }), func(n363 rt.Node) iter.Seq[rt.Node] { return ix.Children(n363, 21) }), func(n364 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n364, 20), func(p365 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p365, 18), func(n366 rt.Node) iter.Seq[rt.Node] { return ix.Children(n366, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p365, 23), func(n367 rt.Node) iter.Seq[rt.Node] { return ix.Children(n367, 24) })), "AE", rt.Eq))
			})
		}), func(m368 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m368, 22), 0)) }))
		g.h77ok = true
	}
	return rt.SliceSeq(g.h77v)
}

func (g *globals) h78() iter.Seq[rt.Dec] {
	if !g.h78ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h78v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n369 rt.Node) iter.Seq[rt.Node] { return ix.Children(n369, 13) }), func(n370 rt.Node) iter.Seq[rt.Node] { return ix.Children(n370, 21) }), func(n371 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n371, 20), func(p372 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p372, 18), func(n373 rt.Node) iter.Seq[rt.Node] { return ix.Children(n373, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p372, 23), func(n374 rt.Node) iter.Seq[rt.Node] { return ix.Children(n374, 24) })), "AE", rt.Eq))
			})
		}), func(m375 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m375, 22), 0)) }))
		g.h78ok = true
	}
	return rt.SliceSeq(g.h78v)
}

func (g *globals) h79() iter.Seq[rt.Dec] {
	if !g.h79ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h79v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n377 rt.Node) iter.Seq[rt.Node] { return ix.Children(n377, 13) }), func(n378 rt.Node) iter.Seq[rt.Node] { return ix.Children(n378, 36) }), func(n379 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n379, 37), func(p380 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p380, 54), func(n381 rt.Node) iter.Seq[rt.Node] { return ix.Children(n381, 24) })), "AE", rt.Eq)
			})
		}), func(n382 rt.Node) iter.Seq[rt.Node] { return ix.Children(n382, 38) }), func(m383 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m383, 29)) }))
		g.h79ok = true
	}
	return rt.SliceSeq(g.h79v)
}

func (g *globals) h80() iter.Seq[rt.Dec] {
	if !g.h80ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h80v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n384 rt.Node) iter.Seq[rt.Node] { return ix.Children(n384, 13) }), func(n385 rt.Node) iter.Seq[rt.Node] { return ix.Children(n385, 21) }), func(n386 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n386, 20), func(p387 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p387, 18), func(n388 rt.Node) iter.Seq[rt.Node] { return ix.Children(n388, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p387, 23), func(n389 rt.Node) iter.Seq[rt.Node] { return ix.Children(n389, 24) })), "AE", rt.Eq))
			})
		}), func(m390 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m390, 22), 0)) }))
		g.h80ok = true
	}
	return rt.SliceSeq(g.h80v)
}

func (g *globals) h81() iter.Seq[rt.Dec] {
	if !g.h81ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h81v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n391 rt.Node) iter.Seq[rt.Node] { return ix.Children(n391, 13) }), func(n392 rt.Node) iter.Seq[rt.Node] { return ix.Children(n392, 21) }), func(n393 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n393, 20), func(p394 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p394, 18), func(n395 rt.Node) iter.Seq[rt.Node] { return ix.Children(n395, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p394, 23), func(n396 rt.Node) iter.Seq[rt.Node] { return ix.Children(n396, 24) })), "AE", rt.Eq))
			})
		}), func(m397 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m397, 22), 0)) }))
		g.h81ok = true
	}
	return rt.SliceSeq(g.h81v)
}

func (g *globals) h82() iter.Seq[rt.Node] {
	if !g.h82ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h82v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 49), func(n403 rt.Node) iter.Seq[rt.Node] { return ix.Children(n403, 74) }), func(n404 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n404, 6), func(p405 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p405, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h82ok = true
	}
	return rt.SliceSeq(g.h82v)
}

func (g *globals) h83() iter.Seq[rt.Node] {
	if !g.h83ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h83v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 75), func(n406 rt.Node) iter.Seq[rt.Node] { return ix.Children(n406, 74) }), func(n407 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n407, 6), func(p408 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p408, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h83ok = true
	}
	return rt.SliceSeq(g.h83v)
}

func (g *globals) h84() iter.Seq[rt.Node] {
	if !g.h84ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h84v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n409 rt.Node) iter.Seq[rt.Node] { return ix.Children(n409, 74) }), func(n410 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n410, 6), func(p411 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p411, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h84ok = true
	}
	return rt.SliceSeq(g.h84v)
}

func (g *globals) h85() iter.Seq[rt.Node] {
	if !g.h85ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h85v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n412 rt.Node) iter.Seq[rt.Node] { return ix.Children(n412, 72) }), func(n413 rt.Node) iter.Seq[rt.Node] { return ix.Children(n413, 6) }))
		g.h85ok = true
	}
	return rt.SliceSeq(g.h85v)
}

func (g *globals) h86() iter.Seq[rt.Node] {
	if !g.h86ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h86v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 49), func(n416 rt.Node) iter.Seq[rt.Node] { return ix.Children(n416, 74) }), func(n417 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n417, 6), func(p418 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p418, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h86ok = true
	}
	return rt.SliceSeq(g.h86v)
}

func (g *globals) h87() iter.Seq[rt.Node] {
	if !g.h87ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h87v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 75), func(n419 rt.Node) iter.Seq[rt.Node] { return ix.Children(n419, 74) }), func(n420 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n420, 6), func(p421 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p421, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h87ok = true
	}
	return rt.SliceSeq(g.h87v)
}

func (g *globals) h88() iter.Seq[rt.Node] {
	if !g.h88ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h88v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n422 rt.Node) iter.Seq[rt.Node] { return ix.Children(n422, 74) }), func(n423 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n423, 6), func(p424 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p424, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h88ok = true
	}
	return rt.SliceSeq(g.h88v)
}

func (g *globals) h89() iter.Seq[rt.Node] {
	if !g.h89ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h89v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n425 rt.Node) iter.Seq[rt.Node] { return ix.Children(n425, 72) }), func(n426 rt.Node) iter.Seq[rt.Node] { return ix.Children(n426, 6) }))
		g.h89ok = true
	}
	return rt.SliceSeq(g.h89v)
}

func (g *globals) h90() iter.Seq[rt.Node] {
	if !g.h90ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h90v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 49), func(n430 rt.Node) iter.Seq[rt.Node] { return ix.Children(n430, 74) }), func(n431 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n431, 6), func(p432 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p432, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h90ok = true
	}
	return rt.SliceSeq(g.h90v)
}

func (g *globals) h91() iter.Seq[rt.Node] {
	if !g.h91ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h91v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 75), func(n433 rt.Node) iter.Seq[rt.Node] { return ix.Children(n433, 74) }), func(n434 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n434, 6), func(p435 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p435, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h91ok = true
	}
	return rt.SliceSeq(g.h91v)
}

func (g *globals) h92() iter.Seq[rt.Node] {
	if !g.h92ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h92v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n436 rt.Node) iter.Seq[rt.Node] { return ix.Children(n436, 74) }), func(n437 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n437, 6), func(p438 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p438, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h92ok = true
	}
	return rt.SliceSeq(g.h92v)
}

func (g *globals) h93() iter.Seq[rt.Node] {
	if !g.h93ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h93v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n439 rt.Node) iter.Seq[rt.Node] { return ix.Children(n439, 72) }), func(n440 rt.Node) iter.Seq[rt.Node] { return ix.Children(n440, 6) }))
		g.h93ok = true
	}
	return rt.SliceSeq(g.h93v)
}

func (g *globals) h94() iter.Seq[rt.Node] {
	if !g.h94ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h94v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n494 rt.Node) iter.Seq[rt.Node] { return ix.Children(n494, 13) }), func(n495 rt.Node) iter.Seq[rt.Node] { return ix.Children(n495, 48) }), func(n496 rt.Node) iter.Seq[rt.Node] { return ix.Children(n496, 49) }), func(n497 rt.Node) iter.Seq[rt.Node] { return ix.Children(n497, 74) }), func(n498 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n498, 6), func(p499 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p499, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h94ok = true
	}
	return rt.SliceSeq(g.h94v)
}

func (g *globals) h95() iter.Seq[rt.Node] {
	if !g.h95ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h95v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n500 rt.Node) iter.Seq[rt.Node] { return ix.Children(n500, 13) }), func(n501 rt.Node) iter.Seq[rt.Node] { return ix.Children(n501, 48) }), func(n502 rt.Node) iter.Seq[rt.Node] { return ix.Children(n502, 75) }), func(n503 rt.Node) iter.Seq[rt.Node] { return ix.Children(n503, 74) }), func(n504 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n504, 6), func(p505 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p505, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h95ok = true
	}
	return rt.SliceSeq(g.h95v)
}

func (g *globals) h96() iter.Seq[rt.Node] {
	if !g.h96ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h96v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n508 rt.Node) iter.Seq[rt.Node] { return ix.Children(n508, 13) }), func(n509 rt.Node) iter.Seq[rt.Node] { return ix.Children(n509, 48) }), func(n510 rt.Node) iter.Seq[rt.Node] { return ix.Children(n510, 49) }), func(n511 rt.Node) iter.Seq[rt.Node] { return ix.Children(n511, 74) }), func(n512 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n512, 6), func(p513 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p513, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h96ok = true
	}
	return rt.SliceSeq(g.h96v)
}

func (g *globals) h97() iter.Seq[rt.Node] {
	if !g.h97ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h97v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n514 rt.Node) iter.Seq[rt.Node] { return ix.Children(n514, 13) }), func(n515 rt.Node) iter.Seq[rt.Node] { return ix.Children(n515, 48) }), func(n516 rt.Node) iter.Seq[rt.Node] { return ix.Children(n516, 75) }), func(n517 rt.Node) iter.Seq[rt.Node] { return ix.Children(n517, 74) }), func(n518 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n518, 6), func(p519 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p519, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h97ok = true
	}
	return rt.SliceSeq(g.h97v)
}

func (g *globals) h98() iter.Seq[rt.Node] {
	if !g.h98ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h98v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n522 rt.Node) iter.Seq[rt.Node] { return ix.Children(n522, 13) }), func(n523 rt.Node) iter.Seq[rt.Node] { return ix.Children(n523, 48) }), func(n524 rt.Node) iter.Seq[rt.Node] { return ix.Children(n524, 49) }), func(n525 rt.Node) iter.Seq[rt.Node] { return ix.Children(n525, 74) }), func(n526 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n526, 6), func(p527 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p527, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h98ok = true
	}
	return rt.SliceSeq(g.h98v)
}

func (g *globals) h99() iter.Seq[rt.Node] {
	if !g.h99ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h99v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n528 rt.Node) iter.Seq[rt.Node] { return ix.Children(n528, 13) }), func(n529 rt.Node) iter.Seq[rt.Node] { return ix.Children(n529, 48) }), func(n530 rt.Node) iter.Seq[rt.Node] { return ix.Children(n530, 75) }), func(n531 rt.Node) iter.Seq[rt.Node] { return ix.Children(n531, 74) }), func(n532 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n532, 6), func(p533 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p533, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h99ok = true
	}
	return rt.SliceSeq(g.h99v)
}

func (g *globals) h100() iter.Seq[rt.Node] {
	if !g.h100ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h100v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n587 rt.Node) iter.Seq[rt.Node] { return ix.Children(n587, 13) }), func(n588 rt.Node) iter.Seq[rt.Node] { return ix.Children(n588, 48) }), func(n589 rt.Node) iter.Seq[rt.Node] { return ix.Children(n589, 49) }), func(n590 rt.Node) iter.Seq[rt.Node] { return ix.Children(n590, 74) }), func(n591 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n591, 6), func(p592 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p592, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h100ok = true
	}
	return rt.SliceSeq(g.h100v)
}

func (g *globals) h101() iter.Seq[rt.Node] {
	if !g.h101ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h101v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n593 rt.Node) iter.Seq[rt.Node] { return ix.Children(n593, 13) }), func(n594 rt.Node) iter.Seq[rt.Node] { return ix.Children(n594, 48) }), func(n595 rt.Node) iter.Seq[rt.Node] { return ix.Children(n595, 75) }), func(n596 rt.Node) iter.Seq[rt.Node] { return ix.Children(n596, 74) }), func(n597 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n597, 6), func(p598 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p598, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h101ok = true
	}
	return rt.SliceSeq(g.h101v)
}

func (g *globals) h102() iter.Seq[rt.Node] {
	if !g.h102ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h102v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n601 rt.Node) iter.Seq[rt.Node] { return ix.Children(n601, 13) }), func(n602 rt.Node) iter.Seq[rt.Node] { return ix.Children(n602, 48) }), func(n603 rt.Node) iter.Seq[rt.Node] { return ix.Children(n603, 49) }), func(n604 rt.Node) iter.Seq[rt.Node] { return ix.Children(n604, 74) }), func(n605 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n605, 6), func(p606 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p606, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h102ok = true
	}
	return rt.SliceSeq(g.h102v)
}

func (g *globals) h103() iter.Seq[rt.Node] {
	if !g.h103ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h103v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n607 rt.Node) iter.Seq[rt.Node] { return ix.Children(n607, 13) }), func(n608 rt.Node) iter.Seq[rt.Node] { return ix.Children(n608, 48) }), func(n609 rt.Node) iter.Seq[rt.Node] { return ix.Children(n609, 75) }), func(n610 rt.Node) iter.Seq[rt.Node] { return ix.Children(n610, 74) }), func(n611 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n611, 6), func(p612 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p612, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h103ok = true
	}
	return rt.SliceSeq(g.h103v)
}

func (g *globals) h104() iter.Seq[rt.Node] {
	if !g.h104ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h104v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n615 rt.Node) iter.Seq[rt.Node] { return ix.Children(n615, 13) }), func(n616 rt.Node) iter.Seq[rt.Node] { return ix.Children(n616, 48) }), func(n617 rt.Node) iter.Seq[rt.Node] { return ix.Children(n617, 49) }), func(n618 rt.Node) iter.Seq[rt.Node] { return ix.Children(n618, 74) }), func(n619 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n619, 6), func(p620 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p620, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h104ok = true
	}
	return rt.SliceSeq(g.h104v)
}

func (g *globals) h105() iter.Seq[rt.Node] {
	if !g.h105ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h105v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n621 rt.Node) iter.Seq[rt.Node] { return ix.Children(n621, 13) }), func(n622 rt.Node) iter.Seq[rt.Node] { return ix.Children(n622, 48) }), func(n623 rt.Node) iter.Seq[rt.Node] { return ix.Children(n623, 75) }), func(n624 rt.Node) iter.Seq[rt.Node] { return ix.Children(n624, 74) }), func(n625 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n625, 6), func(p626 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p626, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h105ok = true
	}
	return rt.SliceSeq(g.h105v)
}

func (g *globals) h106() iter.Seq[rt.Dec] {
	if !g.h106ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h106v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n632 rt.Node) iter.Seq[rt.Node] { return ix.Children(n632, 13) }), func(n633 rt.Node) iter.Seq[rt.Node] { return ix.Children(n633, 36) }), func(n634 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n634, 37), func(p635 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p635, 54), func(n636 rt.Node) iter.Seq[rt.Node] { return ix.Children(n636, 24) })), "E", rt.Eq)
			})
		}), func(n637 rt.Node) iter.Seq[rt.Node] { return ix.Children(n637, 38) }), func(m638 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m638, 29)) }))
		g.h106ok = true
	}
	return rt.SliceSeq(g.h106v)
}

func (g *globals) h107() iter.Seq[rt.Dec] {
	if !g.h107ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h107v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n639 rt.Node) iter.Seq[rt.Node] { return ix.Children(n639, 13) }), func(n640 rt.Node) iter.Seq[rt.Node] { return ix.Children(n640, 21) }), func(n641 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n641, 20), func(p642 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p642, 18), func(n643 rt.Node) iter.Seq[rt.Node] { return ix.Children(n643, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p642, 23), func(n644 rt.Node) iter.Seq[rt.Node] { return ix.Children(n644, 24) })), "E", rt.Eq))
			})
		}), func(m645 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m645, 22), 0)) }))
		g.h107ok = true
	}
	return rt.SliceSeq(g.h107v)
}

func (g *globals) h108() iter.Seq[rt.Dec] {
	if !g.h108ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h108v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n646 rt.Node) iter.Seq[rt.Node] { return ix.Children(n646, 13) }), func(n647 rt.Node) iter.Seq[rt.Node] { return ix.Children(n647, 21) }), func(n648 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n648, 20), func(p649 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p649, 18), func(n650 rt.Node) iter.Seq[rt.Node] { return ix.Children(n650, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p649, 23), func(n651 rt.Node) iter.Seq[rt.Node] { return ix.Children(n651, 24) })), "E", rt.Eq))
			})
		}), func(m652 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m652, 22), 0)) }))
		g.h108ok = true
	}
	return rt.SliceSeq(g.h108v)
}

func (g *globals) h109() iter.Seq[rt.Dec] {
	if !g.h109ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h109v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n654 rt.Node) iter.Seq[rt.Node] { return ix.Children(n654, 13) }), func(n655 rt.Node) iter.Seq[rt.Node] { return ix.Children(n655, 36) }), func(n656 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n656, 37), func(p657 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p657, 54), func(n658 rt.Node) iter.Seq[rt.Node] { return ix.Children(n658, 24) })), "E", rt.Eq)
			})
		}), func(n659 rt.Node) iter.Seq[rt.Node] { return ix.Children(n659, 38) }), func(m660 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m660, 29)) }))
		g.h109ok = true
	}
	return rt.SliceSeq(g.h109v)
}

func (g *globals) h110() iter.Seq[rt.Dec] {
	if !g.h110ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h110v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n661 rt.Node) iter.Seq[rt.Node] { return ix.Children(n661, 13) }), func(n662 rt.Node) iter.Seq[rt.Node] { return ix.Children(n662, 21) }), func(n663 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n663, 20), func(p664 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p664, 18), func(n665 rt.Node) iter.Seq[rt.Node] { return ix.Children(n665, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p664, 23), func(n666 rt.Node) iter.Seq[rt.Node] { return ix.Children(n666, 24) })), "E", rt.Eq))
			})
		}), func(m667 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m667, 22), 0)) }))
		g.h110ok = true
	}
	return rt.SliceSeq(g.h110v)
}

func (g *globals) h111() iter.Seq[rt.Dec] {
	if !g.h111ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h111v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n668 rt.Node) iter.Seq[rt.Node] { return ix.Children(n668, 13) }), func(n669 rt.Node) iter.Seq[rt.Node] { return ix.Children(n669, 21) }), func(n670 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n670, 20), func(p671 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p671, 18), func(n672 rt.Node) iter.Seq[rt.Node] { return ix.Children(n672, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p671, 23), func(n673 rt.Node) iter.Seq[rt.Node] { return ix.Children(n673, 24) })), "E", rt.Eq))
			})
		}), func(m674 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m674, 22), 0)) }))
		g.h111ok = true
	}
	return rt.SliceSeq(g.h111v)
}

func (g *globals) h112() iter.Seq[rt.Node] {
	if !g.h112ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h112v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n680 rt.Node) iter.Seq[rt.Node] { return ix.Children(n680, 13) }), func(n681 rt.Node) iter.Seq[rt.Node] { return ix.Children(n681, 48) }), func(n682 rt.Node) iter.Seq[rt.Node] { return ix.Children(n682, 49) }), func(n683 rt.Node) iter.Seq[rt.Node] { return ix.Children(n683, 74) }), func(n684 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n684, 6), func(p685 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p685, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h112ok = true
	}
	return rt.SliceSeq(g.h112v)
}

func (g *globals) h113() iter.Seq[rt.Node] {
	if !g.h113ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h113v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n686 rt.Node) iter.Seq[rt.Node] { return ix.Children(n686, 13) }), func(n687 rt.Node) iter.Seq[rt.Node] { return ix.Children(n687, 48) }), func(n688 rt.Node) iter.Seq[rt.Node] { return ix.Children(n688, 75) }), func(n689 rt.Node) iter.Seq[rt.Node] { return ix.Children(n689, 74) }), func(n690 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n690, 6), func(p691 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p691, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h113ok = true
	}
	return rt.SliceSeq(g.h113v)
}

func (g *globals) h114() iter.Seq[rt.Node] {
	if !g.h114ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h114v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n694 rt.Node) iter.Seq[rt.Node] { return ix.Children(n694, 13) }), func(n695 rt.Node) iter.Seq[rt.Node] { return ix.Children(n695, 48) }), func(n696 rt.Node) iter.Seq[rt.Node] { return ix.Children(n696, 49) }), func(n697 rt.Node) iter.Seq[rt.Node] { return ix.Children(n697, 74) }), func(n698 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n698, 6), func(p699 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p699, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h114ok = true
	}
	return rt.SliceSeq(g.h114v)
}

func (g *globals) h115() iter.Seq[rt.Node] {
	if !g.h115ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h115v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n700 rt.Node) iter.Seq[rt.Node] { return ix.Children(n700, 13) }), func(n701 rt.Node) iter.Seq[rt.Node] { return ix.Children(n701, 48) }), func(n702 rt.Node) iter.Seq[rt.Node] { return ix.Children(n702, 75) }), func(n703 rt.Node) iter.Seq[rt.Node] { return ix.Children(n703, 74) }), func(n704 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n704, 6), func(p705 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p705, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h115ok = true
	}
	return rt.SliceSeq(g.h115v)
}

func (g *globals) h116() iter.Seq[rt.Node] {
	if !g.h116ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h116v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n709 rt.Node) iter.Seq[rt.Node] { return ix.Children(n709, 13) }), func(n710 rt.Node) iter.Seq[rt.Node] { return ix.Children(n710, 48) }), func(n711 rt.Node) iter.Seq[rt.Node] { return ix.Children(n711, 49) }), func(n712 rt.Node) iter.Seq[rt.Node] { return ix.Children(n712, 74) }), func(n713 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n713, 6), func(p714 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p714, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h116ok = true
	}
	return rt.SliceSeq(g.h116v)
}

func (g *globals) h117() iter.Seq[rt.Node] {
	if !g.h117ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h117v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n715 rt.Node) iter.Seq[rt.Node] { return ix.Children(n715, 13) }), func(n716 rt.Node) iter.Seq[rt.Node] { return ix.Children(n716, 48) }), func(n717 rt.Node) iter.Seq[rt.Node] { return ix.Children(n717, 75) }), func(n718 rt.Node) iter.Seq[rt.Node] { return ix.Children(n718, 74) }), func(n719 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n719, 6), func(p720 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p720, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h117ok = true
	}
	return rt.SliceSeq(g.h117v)
}

func (g *globals) h118() iter.Seq[rt.Dec] {
	if !g.h118ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h118v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n726 rt.Node) iter.Seq[rt.Node] { return ix.Children(n726, 13) }), func(n727 rt.Node) iter.Seq[rt.Node] { return ix.Children(n727, 36) }), func(n728 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n728, 37), func(p729 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p729, 54), func(n730 rt.Node) iter.Seq[rt.Node] { return ix.Children(n730, 24) })), "G", rt.Eq)
			})
		}), func(n731 rt.Node) iter.Seq[rt.Node] { return ix.Children(n731, 38) }), func(m732 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m732, 29)) }))
		g.h118ok = true
	}
	return rt.SliceSeq(g.h118v)
}

func (g *globals) h119() iter.Seq[rt.Dec] {
	if !g.h119ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h119v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n733 rt.Node) iter.Seq[rt.Node] { return ix.Children(n733, 13) }), func(n734 rt.Node) iter.Seq[rt.Node] { return ix.Children(n734, 21) }), func(n735 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n735, 20), func(p736 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p736, 18), func(n737 rt.Node) iter.Seq[rt.Node] { return ix.Children(n737, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p736, 23), func(n738 rt.Node) iter.Seq[rt.Node] { return ix.Children(n738, 24) })), "G", rt.Eq))
			})
		}), func(m739 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m739, 22), 0)) }))
		g.h119ok = true
	}
	return rt.SliceSeq(g.h119v)
}

func (g *globals) h120() iter.Seq[rt.Dec] {
	if !g.h120ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h120v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n740 rt.Node) iter.Seq[rt.Node] { return ix.Children(n740, 13) }), func(n741 rt.Node) iter.Seq[rt.Node] { return ix.Children(n741, 21) }), func(n742 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n742, 20), func(p743 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p743, 18), func(n744 rt.Node) iter.Seq[rt.Node] { return ix.Children(n744, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p743, 23), func(n745 rt.Node) iter.Seq[rt.Node] { return ix.Children(n745, 24) })), "G", rt.Eq))
			})
		}), func(m746 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m746, 22), 0)) }))
		g.h120ok = true
	}
	return rt.SliceSeq(g.h120v)
}

func (g *globals) h121() iter.Seq[rt.Dec] {
	if !g.h121ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h121v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n748 rt.Node) iter.Seq[rt.Node] { return ix.Children(n748, 13) }), func(n749 rt.Node) iter.Seq[rt.Node] { return ix.Children(n749, 36) }), func(n750 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n750, 37), func(p751 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p751, 54), func(n752 rt.Node) iter.Seq[rt.Node] { return ix.Children(n752, 24) })), "G", rt.Eq)
			})
		}), func(n753 rt.Node) iter.Seq[rt.Node] { return ix.Children(n753, 38) }), func(m754 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m754, 29)) }))
		g.h121ok = true
	}
	return rt.SliceSeq(g.h121v)
}

func (g *globals) h122() iter.Seq[rt.Dec] {
	if !g.h122ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h122v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n755 rt.Node) iter.Seq[rt.Node] { return ix.Children(n755, 13) }), func(n756 rt.Node) iter.Seq[rt.Node] { return ix.Children(n756, 21) }), func(n757 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n757, 20), func(p758 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p758, 18), func(n759 rt.Node) iter.Seq[rt.Node] { return ix.Children(n759, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p758, 23), func(n760 rt.Node) iter.Seq[rt.Node] { return ix.Children(n760, 24) })), "G", rt.Eq))
			})
		}), func(m761 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m761, 22), 0)) }))
		g.h122ok = true
	}
	return rt.SliceSeq(g.h122v)
}

func (g *globals) h123() iter.Seq[rt.Dec] {
	if !g.h123ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h123v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n762 rt.Node) iter.Seq[rt.Node] { return ix.Children(n762, 13) }), func(n763 rt.Node) iter.Seq[rt.Node] { return ix.Children(n763, 21) }), func(n764 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n764, 20), func(p765 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p765, 18), func(n766 rt.Node) iter.Seq[rt.Node] { return ix.Children(n766, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p765, 23), func(n767 rt.Node) iter.Seq[rt.Node] { return ix.Children(n767, 24) })), "G", rt.Eq))
			})
		}), func(m768 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m768, 22), 0)) }))
		g.h123ok = true
	}
	return rt.SliceSeq(g.h123v)
}

func (g *globals) h124() iter.Seq[rt.Node] {
	if !g.h124ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h124v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 49), func(n774 rt.Node) iter.Seq[rt.Node] { return ix.Children(n774, 74) }), func(n775 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n775, 6), func(p776 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p776, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h124ok = true
	}
	return rt.SliceSeq(g.h124v)
}

func (g *globals) h125() iter.Seq[rt.Node] {
	if !g.h125ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h125v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 75), func(n777 rt.Node) iter.Seq[rt.Node] { return ix.Children(n777, 74) }), func(n778 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n778, 6), func(p779 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p779, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h125ok = true
	}
	return rt.SliceSeq(g.h125v)
}

func (g *globals) h126() iter.Seq[rt.Node] {
	if !g.h126ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h126v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 49), func(n782 rt.Node) iter.Seq[rt.Node] { return ix.Children(n782, 74) }), func(n783 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n783, 6), func(p784 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p784, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h126ok = true
	}
	return rt.SliceSeq(g.h126v)
}

func (g *globals) h127() iter.Seq[rt.Node] {
	if !g.h127ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h127v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 75), func(n785 rt.Node) iter.Seq[rt.Node] { return ix.Children(n785, 74) }), func(n786 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n786, 6), func(p787 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p787, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h127ok = true
	}
	return rt.SliceSeq(g.h127v)
}

func (g *globals) h128() iter.Seq[rt.Node] {
	if !g.h128ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h128v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 49), func(n791 rt.Node) iter.Seq[rt.Node] { return ix.Children(n791, 74) }), func(n792 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n792, 6), func(p793 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p793, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h128ok = true
	}
	return rt.SliceSeq(g.h128v)
}

func (g *globals) h129() iter.Seq[rt.Node] {
	if !g.h129ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h129v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 75), func(n794 rt.Node) iter.Seq[rt.Node] { return ix.Children(n794, 74) }), func(n795 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n795, 6), func(p796 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p796, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h129ok = true
	}
	return rt.SliceSeq(g.h129v)
}

func (g *globals) h130() iter.Seq[rt.Dec] {
	if !g.h130ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h130v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n802 rt.Node) iter.Seq[rt.Node] { return ix.Children(n802, 13) }), func(n803 rt.Node) iter.Seq[rt.Node] { return ix.Children(n803, 36) }), func(n804 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n804, 37), func(p805 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p805, 54), func(n806 rt.Node) iter.Seq[rt.Node] { return ix.Children(n806, 24) })), "K", rt.Eq)
			})
		}), func(n807 rt.Node) iter.Seq[rt.Node] { return ix.Children(n807, 38) }), func(m808 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m808, 29)) }))
		g.h130ok = true
	}
	return rt.SliceSeq(g.h130v)
}

func (g *globals) h131() iter.Seq[rt.Dec] {
	if !g.h131ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h131v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n809 rt.Node) iter.Seq[rt.Node] { return ix.Children(n809, 13) }), func(n810 rt.Node) iter.Seq[rt.Node] { return ix.Children(n810, 21) }), func(n811 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n811, 20), func(p812 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p812, 18), func(n813 rt.Node) iter.Seq[rt.Node] { return ix.Children(n813, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p812, 23), func(n814 rt.Node) iter.Seq[rt.Node] { return ix.Children(n814, 24) })), "K", rt.Eq))
			})
		}), func(m815 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m815, 22), 0)) }))
		g.h131ok = true
	}
	return rt.SliceSeq(g.h131v)
}

func (g *globals) h132() iter.Seq[rt.Dec] {
	if !g.h132ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h132v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n816 rt.Node) iter.Seq[rt.Node] { return ix.Children(n816, 13) }), func(n817 rt.Node) iter.Seq[rt.Node] { return ix.Children(n817, 21) }), func(n818 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n818, 20), func(p819 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p819, 18), func(n820 rt.Node) iter.Seq[rt.Node] { return ix.Children(n820, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p819, 23), func(n821 rt.Node) iter.Seq[rt.Node] { return ix.Children(n821, 24) })), "K", rt.Eq))
			})
		}), func(m822 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m822, 22), 0)) }))
		g.h132ok = true
	}
	return rt.SliceSeq(g.h132v)
}

func (g *globals) h133() iter.Seq[rt.Dec] {
	if !g.h133ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h133v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n824 rt.Node) iter.Seq[rt.Node] { return ix.Children(n824, 13) }), func(n825 rt.Node) iter.Seq[rt.Node] { return ix.Children(n825, 36) }), func(n826 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n826, 37), func(p827 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p827, 54), func(n828 rt.Node) iter.Seq[rt.Node] { return ix.Children(n828, 24) })), "K", rt.Eq)
			})
		}), func(n829 rt.Node) iter.Seq[rt.Node] { return ix.Children(n829, 38) }), func(m830 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m830, 29)) }))
		g.h133ok = true
	}
	return rt.SliceSeq(g.h133v)
}

func (g *globals) h134() iter.Seq[rt.Dec] {
	if !g.h134ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h134v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n831 rt.Node) iter.Seq[rt.Node] { return ix.Children(n831, 13) }), func(n832 rt.Node) iter.Seq[rt.Node] { return ix.Children(n832, 21) }), func(n833 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n833, 20), func(p834 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p834, 18), func(n835 rt.Node) iter.Seq[rt.Node] { return ix.Children(n835, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p834, 23), func(n836 rt.Node) iter.Seq[rt.Node] { return ix.Children(n836, 24) })), "K", rt.Eq))
			})
		}), func(m837 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m837, 22), 0)) }))
		g.h134ok = true
	}
	return rt.SliceSeq(g.h134v)
}

func (g *globals) h135() iter.Seq[rt.Dec] {
	if !g.h135ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h135v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n838 rt.Node) iter.Seq[rt.Node] { return ix.Children(n838, 13) }), func(n839 rt.Node) iter.Seq[rt.Node] { return ix.Children(n839, 21) }), func(n840 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n840, 20), func(p841 rt.Node) bool {
				return (rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p841, 18), func(n842 rt.Node) iter.Seq[rt.Node] { return ix.Children(n842, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p841, 23), func(n843 rt.Node) iter.Seq[rt.Node] { return ix.Children(n843, 24) })), "K", rt.Eq))
			})
		}), func(m844 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m844, 22), 0)) }))
		g.h135ok = true
	}
	return rt.SliceSeq(g.h135v)
}

func (g *globals) h136() iter.Seq[rt.Node] {
	if !g.h136ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h136v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n848 rt.Node) iter.Seq[rt.Node] { return ix.Children(n848, 13) }), func(n849 rt.Node) iter.Seq[rt.Node] { return ix.Children(n849, 12) }), func(n850 rt.Node) iter.Seq[rt.Node] { return ix.Children(n850, 80) }), func(n851 rt.Node) iter.Seq[rt.Node] { return ix.Children(n851, 81) }), func(n852 rt.Node) iter.Seq[rt.Node] { return ix.Children(n852, 47) }))
		g.h136ok = true
	}
	return rt.SliceSeq(g.h136v)
}

func (g *globals) h137() iter.Seq[rt.Node] {
	if !g.h137ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h137v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n859 rt.Node) iter.Seq[rt.Node] { return ix.Children(n859, 13) }), func(n860 rt.Node) iter.Seq[rt.Node] { return ix.Children(n860, 12) }), func(n861 rt.Node) iter.Seq[rt.Node] { return ix.Children(n861, 15) }), func(n862 rt.Node) iter.Seq[rt.Node] { return ix.Children(n862, 16) }), func(n863 rt.Node) iter.Seq[rt.Node] { return ix.Children(n863, 17) }))
		g.h137ok = true
	}
	return rt.SliceSeq(g.h137v)
}

func (g *globals) h138() iter.Seq[rt.Node] {
	if !g.h138ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h138v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 49), func(n866 rt.Node) iter.Seq[rt.Node] { return ix.Children(n866, 74) }), func(n867 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n867, 6), func(p868 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p868, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h138ok = true
	}
	return rt.SliceSeq(g.h138v)
}

func (g *globals) h139() iter.Seq[rt.Node] {
	if !g.h139ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h139v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 75), func(n869 rt.Node) iter.Seq[rt.Node] { return ix.Children(n869, 74) }), func(n870 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n870, 6), func(p871 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p871, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h139ok = true
	}
	return rt.SliceSeq(g.h139v)
}

func (g *globals) h140() iter.Seq[rt.Node] {
	if !g.h140ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h140v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n872 rt.Node) iter.Seq[rt.Node] { return ix.Children(n872, 74) }), func(n873 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n873, 6), func(p874 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p874, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h140ok = true
	}
	return rt.SliceSeq(g.h140v)
}

func (g *globals) h141() iter.Seq[rt.Node] {
	if !g.h141ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h141v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 49), func(n877 rt.Node) iter.Seq[rt.Node] { return ix.Children(n877, 74) }), func(n878 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n878, 6), func(p879 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p879, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h141ok = true
	}
	return rt.SliceSeq(g.h141v)
}

func (g *globals) h142() iter.Seq[rt.Node] {
	if !g.h142ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h142v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 75), func(n880 rt.Node) iter.Seq[rt.Node] { return ix.Children(n880, 74) }), func(n881 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n881, 6), func(p882 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p882, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h142ok = true
	}
	return rt.SliceSeq(g.h142v)
}

func (g *globals) h143() iter.Seq[rt.Node] {
	if !g.h143ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h143v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n883 rt.Node) iter.Seq[rt.Node] { return ix.Children(n883, 74) }), func(n884 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n884, 6), func(p885 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p885, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h143ok = true
	}
	return rt.SliceSeq(g.h143v)
}

func (g *globals) h144() iter.Seq[rt.Node] {
	if !g.h144ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h144v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 49), func(n889 rt.Node) iter.Seq[rt.Node] { return ix.Children(n889, 74) }), func(n890 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n890, 6), func(p891 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p891, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h144ok = true
	}
	return rt.SliceSeq(g.h144v)
}

func (g *globals) h145() iter.Seq[rt.Node] {
	if !g.h145ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h145v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 75), func(n892 rt.Node) iter.Seq[rt.Node] { return ix.Children(n892, 74) }), func(n893 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n893, 6), func(p894 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p894, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h145ok = true
	}
	return rt.SliceSeq(g.h145v)
}

func (g *globals) h146() iter.Seq[rt.Node] {
	if !g.h146ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h146v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n895 rt.Node) iter.Seq[rt.Node] { return ix.Children(n895, 74) }), func(n896 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n896, 6), func(p897 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p897, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h146ok = true
	}
	return rt.SliceSeq(g.h146v)
}

func (g *globals) h147() iter.Seq[rt.Dec] {
	if !g.h147ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h147v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n900 rt.Node) iter.Seq[rt.Node] { return ix.Children(n900, 13) }), func(n901 rt.Node) iter.Seq[rt.Node] { return ix.Children(n901, 36) }), func(n902 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n902, 37), func(p903 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p903, 54), func(n904 rt.Node) iter.Seq[rt.Node] { return ix.Children(n904, 24) })), "O", rt.Eq)
			})
		}), func(n905 rt.Node) iter.Seq[rt.Node] { return ix.Children(n905, 38) }), func(m906 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m906, 29)) }))
		g.h147ok = true
	}
	return rt.SliceSeq(g.h147v)
}

func (g *globals) h148() iter.Seq[rt.Dec] {
	if !g.h148ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h148v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n907 rt.Node) iter.Seq[rt.Node] { return ix.Children(n907, 13) }), func(n908 rt.Node) iter.Seq[rt.Node] { return ix.Children(n908, 21) }), func(n909 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n909, 20), func(p910 rt.Node) bool {
				return (rt.CmpBool(rt.BoolOpt((rt.UntypedBool(d.FirstString(rt.FlatMap(ix.Children(p910, 18), func(n911 rt.Node) iter.Seq[rt.Node] { return ix.Children(n911, 19) }))) == rt.BoolTrue)), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p910, 23), func(n912 rt.Node) iter.Seq[rt.Node] { return ix.Children(n912, 24) })), "O", rt.Eq))
			})
		}), func(m913 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m913, 22), 0)) }))
		g.h148ok = true
	}
	return rt.SliceSeq(g.h148v)
}

func (g *globals) h149() iter.Seq[rt.Dec] {
	if !g.h149ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h149v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n914 rt.Node) iter.Seq[rt.Node] { return ix.Children(n914, 13) }), func(n915 rt.Node) iter.Seq[rt.Node] { return ix.Children(n915, 21) }), func(n916 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n916, 20), func(p917 rt.Node) bool {
				return (rt.CmpBool(rt.BoolOpt((rt.UntypedBool(d.FirstString(rt.FlatMap(ix.Children(p917, 18), func(n918 rt.Node) iter.Seq[rt.Node] { return ix.Children(n918, 19) }))) == rt.BoolTrue)), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p917, 23), func(n919 rt.Node) iter.Seq[rt.Node] { return ix.Children(n919, 24) })), "O", rt.Eq))
			})
		}), func(m920 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m920, 22), 0)) }))
		g.h149ok = true
	}
	return rt.SliceSeq(g.h149v)
}

func (g *globals) h150() iter.Seq[rt.Node] {
	if !g.h150ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h150v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 54), func(p921 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p921, 24)), "O", rt.Ne) }))
		g.h150ok = true
	}
	return rt.SliceSeq(g.h150v)
}

func (g *globals) h151() iter.Seq[rt.Node] {
	if !g.h151ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h151v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 54), func(p922 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p922, 24)), "O", rt.Ne) }))
		g.h151ok = true
	}
	return rt.SliceSeq(g.h151v)
}

func (g *globals) h152() iter.Seq[rt.Node] {
	if !g.h152ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h152v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p923 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p923, 24)), "O", rt.Ne) }))
		g.h152ok = true
	}
	return rt.SliceSeq(g.h152v)
}

func (g *globals) h153() iter.Seq[rt.Node] {
	if !g.h153ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h153v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 23), func(p924 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p924, 24)), "O", rt.Ne) }))
		g.h153ok = true
	}
	return rt.SliceSeq(g.h153v)
}

func (g *globals) h154() iter.Seq[rt.Node] {
	if !g.h154ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h154v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n927 rt.Node) iter.Seq[rt.Node] { return ix.Children(n927, 13) }), func(n928 rt.Node) iter.Seq[rt.Node] { return ix.Children(n928, 48) }), func(n929 rt.Node) iter.Seq[rt.Node] { return ix.Children(n929, 49) }), func(n930 rt.Node) iter.Seq[rt.Node] { return ix.Children(n930, 74) }), func(n931 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n931, 6), func(p932 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p932, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h154ok = true
	}
	return rt.SliceSeq(g.h154v)
}

func (g *globals) h155() iter.Seq[rt.Node] {
	if !g.h155ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h155v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n933 rt.Node) iter.Seq[rt.Node] { return ix.Children(n933, 13) }), func(n934 rt.Node) iter.Seq[rt.Node] { return ix.Children(n934, 48) }), func(n935 rt.Node) iter.Seq[rt.Node] { return ix.Children(n935, 75) }), func(n936 rt.Node) iter.Seq[rt.Node] { return ix.Children(n936, 74) }), func(n937 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n937, 6), func(p938 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p938, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h155ok = true
	}
	return rt.SliceSeq(g.h155v)
}

func (g *globals) h156() iter.Seq[rt.Node] {
	if !g.h156ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h156v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n939 rt.Node) iter.Seq[rt.Node] { return ix.Children(n939, 74) }), func(n940 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n940, 6), func(p941 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p941, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h156ok = true
	}
	return rt.SliceSeq(g.h156v)
}

func (g *globals) h157() iter.Seq[rt.Node] {
	if !g.h157ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h157v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n944 rt.Node) iter.Seq[rt.Node] { return ix.Children(n944, 13) }), func(n945 rt.Node) iter.Seq[rt.Node] { return ix.Children(n945, 48) }), func(n946 rt.Node) iter.Seq[rt.Node] { return ix.Children(n946, 49) }), func(n947 rt.Node) iter.Seq[rt.Node] { return ix.Children(n947, 74) }), func(n948 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n948, 6), func(p949 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p949, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h157ok = true
	}
	return rt.SliceSeq(g.h157v)
}

func (g *globals) h158() iter.Seq[rt.Node] {
	if !g.h158ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h158v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n950 rt.Node) iter.Seq[rt.Node] { return ix.Children(n950, 13) }), func(n951 rt.Node) iter.Seq[rt.Node] { return ix.Children(n951, 48) }), func(n952 rt.Node) iter.Seq[rt.Node] { return ix.Children(n952, 75) }), func(n953 rt.Node) iter.Seq[rt.Node] { return ix.Children(n953, 74) }), func(n954 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n954, 6), func(p955 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p955, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h158ok = true
	}
	return rt.SliceSeq(g.h158v)
}

func (g *globals) h159() iter.Seq[rt.Node] {
	if !g.h159ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h159v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n956 rt.Node) iter.Seq[rt.Node] { return ix.Children(n956, 74) }), func(n957 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n957, 6), func(p958 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p958, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h159ok = true
	}
	return rt.SliceSeq(g.h159v)
}

func (g *globals) h160() iter.Seq[rt.Node] {
	if !g.h160ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h160v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n962 rt.Node) iter.Seq[rt.Node] { return ix.Children(n962, 13) }), func(n963 rt.Node) iter.Seq[rt.Node] { return ix.Children(n963, 48) }), func(n964 rt.Node) iter.Seq[rt.Node] { return ix.Children(n964, 49) }), func(n965 rt.Node) iter.Seq[rt.Node] { return ix.Children(n965, 74) }), func(n966 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n966, 6), func(p967 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p967, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h160ok = true
	}
	return rt.SliceSeq(g.h160v)
}

func (g *globals) h161() iter.Seq[rt.Node] {
	if !g.h161ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h161v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n968 rt.Node) iter.Seq[rt.Node] { return ix.Children(n968, 13) }), func(n969 rt.Node) iter.Seq[rt.Node] { return ix.Children(n969, 48) }), func(n970 rt.Node) iter.Seq[rt.Node] { return ix.Children(n970, 75) }), func(n971 rt.Node) iter.Seq[rt.Node] { return ix.Children(n971, 74) }), func(n972 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n972, 6), func(p973 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p973, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h161ok = true
	}
	return rt.SliceSeq(g.h161v)
}

func (g *globals) h162() iter.Seq[rt.Node] {
	if !g.h162ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h162v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n974 rt.Node) iter.Seq[rt.Node] { return ix.Children(n974, 74) }), func(n975 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n975, 6), func(p976 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p976, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h162ok = true
	}
	return rt.SliceSeq(g.h162v)
}

func (g *globals) h163() iter.Seq[rt.Node] {
	if !g.h163ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h163v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1038 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1038, 13) }), func(n1039 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1039, 48) }), func(n1040 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1040, 49) }), func(n1041 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1041, 74) }), func(n1042 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1042, 6), func(p1043 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1043, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h163ok = true
	}
	return rt.SliceSeq(g.h163v)
}

func (g *globals) h164() iter.Seq[rt.Node] {
	if !g.h164ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h164v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1044 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1044, 13) }), func(n1045 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1045, 48) }), func(n1046 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1046, 75) }), func(n1047 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1047, 74) }), func(n1048 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1048, 6), func(p1049 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1049, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h164ok = true
	}
	return rt.SliceSeq(g.h164v)
}

func (g *globals) h165() iter.Seq[rt.Node] {
	if !g.h165ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h165v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1052 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1052, 13) }), func(n1053 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1053, 48) }), func(n1054 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1054, 49) }), func(n1055 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1055, 74) }), func(n1056 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1056, 6), func(p1057 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1057, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h165ok = true
	}
	return rt.SliceSeq(g.h165v)
}

func (g *globals) h166() iter.Seq[rt.Node] {
	if !g.h166ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h166v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1058 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1058, 13) }), func(n1059 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1059, 48) }), func(n1060 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1060, 75) }), func(n1061 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1061, 74) }), func(n1062 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1062, 6), func(p1063 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1063, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h166ok = true
	}
	return rt.SliceSeq(g.h166v)
}

func (g *globals) h167() iter.Seq[rt.Node] {
	if !g.h167ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h167v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1066 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1066, 13) }), func(n1067 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1067, 48) }), func(n1068 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1068, 49) }), func(n1069 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1069, 74) }), func(n1070 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1070, 6), func(p1071 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1071, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h167ok = true
	}
	return rt.SliceSeq(g.h167v)
}

func (g *globals) h168() iter.Seq[rt.Node] {
	if !g.h168ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h168v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1072 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1072, 13) }), func(n1073 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1073, 48) }), func(n1074 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1074, 75) }), func(n1075 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1075, 74) }), func(n1076 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1076, 6), func(p1077 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1077, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h168ok = true
	}
	return rt.SliceSeq(g.h168v)
}

func (g *globals) h169() iter.Seq[rt.Dec] {
	if !g.h169ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h169v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1081 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1081, 13) }), func(n1082 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1082, 36) }), func(n1083 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1083, 37), func(p1084 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1084, 54), func(n1085 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1085, 24) })), "Z", rt.Eq)
			})
		}), func(n1086 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1086, 38) }), func(m1087 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1087, 29)) }))
		g.h169ok = true
	}
	return rt.SliceSeq(g.h169v)
}

func (g *globals) h170() iter.Seq[rt.Dec] {
	if !g.h170ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h170v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1088 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1088, 13) }), func(n1089 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1089, 21) }), func(n1090 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1090, 20), func(p1091 rt.Node) bool {
				return (rt.CmpBool(rt.BoolOpt((rt.UntypedBool(d.FirstString(rt.FlatMap(ix.Children(p1091, 18), func(n1092 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1092, 19) }))) == rt.BoolTrue)), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1091, 23), func(n1093 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1093, 24) })), "Z", rt.Eq))
			})
		}), func(m1094 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m1094, 22), 0)) }))
		g.h170ok = true
	}
	return rt.SliceSeq(g.h170v)
}

func (g *globals) h171() iter.Seq[rt.Dec] {
	if !g.h171ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h171v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1095 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1095, 13) }), func(n1096 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1096, 21) }), func(n1097 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1097, 20), func(p1098 rt.Node) bool {
				return (rt.CmpBool(rt.BoolOpt((rt.UntypedBool(d.FirstString(rt.FlatMap(ix.Children(p1098, 18), func(n1099 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1099, 19) }))) == rt.BoolTrue)), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1098, 23), func(n1100 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1100, 24) })), "Z", rt.Eq))
			})
		}), func(m1101 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m1101, 22), 0)) }))
		g.h171ok = true
	}
	return rt.SliceSeq(g.h171v)
}

func (g *globals) h172() iter.Seq[rt.Dec] {
	if !g.h172ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h172v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1103 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1103, 13) }), func(n1104 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1104, 36) }), func(n1105 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1105, 37), func(p1106 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1106, 54), func(n1107 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1107, 24) })), "Z", rt.Eq)
			})
		}), func(n1108 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1108, 38) }), func(m1109 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1109, 29)) }))
		g.h172ok = true
	}
	return rt.SliceSeq(g.h172v)
}

func (g *globals) h173() iter.Seq[rt.Dec] {
	if !g.h173ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h173v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1110 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1110, 13) }), func(n1111 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1111, 21) }), func(n1112 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1112, 20), func(p1113 rt.Node) bool {
				return (rt.CmpBool(rt.BoolOpt((rt.UntypedBool(d.FirstString(rt.FlatMap(ix.Children(p1113, 18), func(n1114 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1114, 19) }))) == rt.BoolTrue)), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1113, 23), func(n1115 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1115, 24) })), "Z", rt.Eq))
			})
		}), func(m1116 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m1116, 22), 0)) }))
		g.h173ok = true
	}
	return rt.SliceSeq(g.h173v)
}

func (g *globals) h174() iter.Seq[rt.Dec] {
	if !g.h174ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h174v = rt.Collect(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1117 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1117, 13) }), func(n1118 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1118, 21) }), func(n1119 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1119, 20), func(p1120 rt.Node) bool {
				return (rt.CmpBool(rt.BoolOpt((rt.UntypedBool(d.FirstString(rt.FlatMap(ix.Children(p1120, 18), func(n1121 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1121, 19) }))) == rt.BoolTrue)), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1120, 23), func(n1122 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1122, 24) })), "Z", rt.Eq))
			})
		}), func(m1123 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m1123, 22), 0)) }))
		g.h174ok = true
	}
	return rt.SliceSeq(g.h174v)
}

func (g *globals) h175() iter.Seq[rt.Node] {
	if !g.h175ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h175v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1129 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1129, 13) }), func(n1130 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1130, 48) }), func(n1131 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1131, 49) }), func(n1132 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1132, 74) }), func(n1133 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1133, 6), func(p1134 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1134, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h175ok = true
	}
	return rt.SliceSeq(g.h175v)
}

func (g *globals) h176() iter.Seq[rt.Node] {
	if !g.h176ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h176v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1135 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1135, 13) }), func(n1136 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1136, 48) }), func(n1137 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1137, 75) }), func(n1138 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1138, 74) }), func(n1139 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1139, 6), func(p1140 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1140, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h176ok = true
	}
	return rt.SliceSeq(g.h176v)
}

func (g *globals) h177() iter.Seq[rt.Node] {
	if !g.h177ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h177v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1143 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1143, 13) }), func(n1144 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1144, 48) }), func(n1145 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1145, 49) }), func(n1146 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1146, 74) }), func(n1147 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1147, 6), func(p1148 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1148, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h177ok = true
	}
	return rt.SliceSeq(g.h177v)
}

func (g *globals) h178() iter.Seq[rt.Node] {
	if !g.h178ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h178v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1149 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1149, 13) }), func(n1150 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1150, 48) }), func(n1151 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1151, 75) }), func(n1152 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1152, 74) }), func(n1153 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1153, 6), func(p1154 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1154, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h178ok = true
	}
	return rt.SliceSeq(g.h178v)
}

func (g *globals) h179() iter.Seq[rt.Node] {
	if !g.h179ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h179v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1158 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1158, 13) }), func(n1159 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1159, 48) }), func(n1160 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1160, 49) }), func(n1161 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1161, 74) }), func(n1162 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1162, 6), func(p1163 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p1163, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq)
			})
		}))
		g.h179ok = true
	}
	return rt.SliceSeq(g.h179v)
}

func (g *globals) h180() iter.Seq[rt.Node] {
	if !g.h180ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h180v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1164 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1164, 13) }), func(n1165 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1165, 48) }), func(n1166 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1166, 75) }), func(n1167 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1167, 74) }), func(n1168 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1168, 6), func(p1169 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p1169, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h180ok = true
	}
	return rt.SliceSeq(g.h180v)
}

func (g *globals) h181() iter.Seq[rt.Node] {
	if !g.h181ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h181v = rt.Collect(ix.Descendants(rt.Node(0), 82))
		g.h181ok = true
	}
	return rt.SliceSeq(g.h181v)
}

func (g *globals) h182() iter.Seq[rt.Node] {
	if !g.h182ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h182v = rt.Collect(ix.Descendants(rt.Node(0), 83))
		g.h182ok = true
	}
	return rt.SliceSeq(g.h182v)
}

func (g *globals) h183() iter.Seq[rt.Node] {
	if !g.h183ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h183v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 54), func(n1614 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1614, 83) }))
		g.h183ok = true
	}
	return rt.SliceSeq(g.h183v)
}

func (g *globals) h184() iter.Seq[rt.Node] {
	if !g.h184ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h184v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 54), func(n1615 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1615, 83) }))
		g.h184ok = true
	}
	return rt.SliceSeq(g.h184v)
}

func (g *globals) h185() iter.Seq[rt.Node] {
	if !g.h185ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h185v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 8), func(n1624 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1624, 9), func(p1625 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p1625)), rt.NormalizeSpace(d.FirstString(rt.Nth(rt.FlatMap(ix.Descendants(rt.Node(0), 8), func(n1626 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1626, 9) }), 0))), rt.Ne)
			})
		}))
		g.h185ok = true
	}
	return rt.SliceSeq(g.h185v)
}

func (g *globals) h186() iter.Seq[rt.Node] {
	if !g.h186ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h186v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 8), func(n1627 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1627, 332), func(p1628 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p1628)), rt.NormalizeSpace(d.FirstString(rt.Nth(rt.FlatMap(ix.Descendants(rt.Node(0), 8), func(n1629 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1629, 332) }), 0))), rt.Ne)
			})
		}))
		g.h186ok = true
	}
	return rt.SliceSeq(g.h186v)
}

func (g *globals) h187() iter.Seq[rt.Node] {
	if !g.h187ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h187v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 21), func(n1630 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1630, 216) }))
		g.h187ok = true
	}
	return rt.SliceSeq(g.h187v)
}

func (g *globals) h188() iter.Seq[string] {
	if !g.h188ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h188v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1664 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1664, 13) }), func(n1665 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1665, 36) }), func(n1666 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1666, 57) }), func(n1667 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1667, 58) }), func(n1668 rt.Node) iter.Seq[string] { return d.AttrSeq(n1668, "", "unitCode") }))
		g.h188ok = true
	}
	return rt.SliceSeq(g.h188v)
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
	// [BR-38] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n28 rt.Node) iter.Seq[rt.Node] { return ix.Children(n28, 25) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n29 rt.Node) iter.Seq[rt.Node] { return ix.Children(n29, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-38", Flag: "fatal", Message: "[BR-38]-Each Document level charge (BG-21) shall have a Document level charge reason (BT-104) or a Document level charge reason code (BT-105).", Location: d.Location(c0)})
	}
	// [BR-CO-06] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-06", Flag: "fatal", Message: "[BR-CO-06]-Document level charge reason code (BT-105) and Document level charge reason (BT-104) shall indicate the same type of charge.", Location: d.Location(c0)})
	}
	// [BR-CO-22] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n30 rt.Node) iter.Seq[rt.Node] { return ix.Children(n30, 25) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n31 rt.Node) iter.Seq[rt.Node] { return ix.Children(n31, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-22", Flag: "fatal", Message: "[BR-CO-22]-Each Document level charge (BG-21) shall contain a Document level charge reason (BT-104) or a Document level charge reason code (BT-105), or both.", Location: d.Location(c0)})
	}
	// [BR-DEC-05] string-length(substring-after(../ram:ActualAmount[1],'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n32 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n32, 22), 0) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-05", Flag: "fatal", Message: "[BR-DEC-05]-The allowed maximum number of decimals for the Document level charge amount (BT-99) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-06] string-length(substring-after(../ram:BasisAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n33 rt.Node) iter.Seq[rt.Node] { return ix.Children(n33, 27) })), ".")), rt.DecInt(2), rt.Le)) {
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
	if !(!rt.Exists(g.h0()) || ((rt.Exists(g.h1()) && rt.AnyStr2(rt.FlatMap(ix.Children(c0, 34), func(n40 rt.Node) iter.Seq[string] { return d.AttrSeq(n40, "", "currencyID") }), d.Strings(g.h2()), rt.Eq)) && !rt.AnyStr2(d.Strings(g.h3()), d.Strings(g.h4()), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-53", Flag: "fatal", Message: "[BR-53]-If the VAT accounting currency code (BT-6) is present, then the Invoice total VAT amount in accounting currency (BT-111) shall be provided.", Location: d.Location(c0)})
	}
	// [BR-CO-10] xs:decimal(ram:LineTotalAmount) = round(xs:decimal(sum(../../ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount)) * xs:decimal(100)) div xs:decimal(100)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 29)), rt.Div(rt.Round(rt.Mul(d.SumNodes(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n50 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n50) }), func(n51 rt.Node) iter.Seq[rt.Node] { return ix.Children(n51, 36) }), func(n52 rt.Node) iter.Seq[rt.Node] { return ix.Children(n52, 37) }), func(n53 rt.Node) iter.Seq[rt.Node] { return ix.Children(n53, 38) }), func(n54 rt.Node) iter.Seq[rt.Node] { return ix.Children(n54, 29) })), rt.DecInt(100))), rt.DecInt(100)), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-10", Flag: "fatal", Message: "[BR-CO-10]-Sum of Invoice line net amount (BT-106) = Σ Invoice line net amount (BT-131).", Location: d.Location(c0)})
	}
	// [BR-CO-11] (not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()])and not (ram:AllowanceTotalAmount)) or ram:AllowanceTotalAmount = (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:ActualAmount[1])* 10 * 10 ) div 100)
	if !((!rt.Exists(g.h5()) && !rt.Exists(ix.Children(c0, 39))) || rt.AnyNum(d.Decs(ix.Children(c0, 39)), rt.Div(rt.Round(rt.Mul(rt.Mul(d.SumNodes(g.h6()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-11", Flag: "fatal", Message: "[BR-CO-11]-Sum of allowances on document level (BT-107) = Σ Document level allowance amount (BT-92).", Location: d.Location(c0)})
	}
	// [BR-CO-12] (not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()])and not (ram:ChargeTotalAmount)) or ram:ChargeTotalAmount = (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:ActualAmount[1])* 10 * 10 ) div 100)
	if !((!rt.Exists(g.h7()) && !rt.Exists(ix.Children(c0, 40))) || rt.AnyNum(d.Decs(ix.Children(c0, 40)), rt.Div(rt.Round(rt.Mul(rt.Mul(d.SumNodes(g.h8()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-12", Flag: "fatal", Message: "[BR-CO-12]-Sum of charges on document level (BT-108) = Σ Document level charge amount (BT-99).", Location: d.Location(c0)})
	}
	// [BR-CO-13] (xs:decimal(ram:TaxBasisTotalAmount[1]) = round((xs:decimal(ram:LineTotalAmount[1]) - xs:decimal(ram:AllowanceTotalAmount[1]) + xs:decimal(ram:ChargeTotalAmount[1])) * 10 * 10) div 100)     or ((xs:decimal(ram:TaxBasisTotalAmount[1]) = round((xs:decimal(ram:LineTotalAmount[1]) - xs:decimal(ram:AllowanceTotalAmount[1])) * 10 * 10) div 100) and not(ram:ChargeTotalAmount))     or ((xs:decimal(ram:TaxBasisTotalAmount[1]) = round((xs:decimal(ram:LineTotalAmount[1]) + xs:decimal(ram:ChargeTotalAmount[1])) * 10 * 10) div 100) and not(ram:AllowanceTotalAmount))     or ((xs:decimal(ram:TaxBasisTotalAmount[1]) = round((xs:decimal(ram:LineTotalAmount[1])) * 10 * 10) div 100) and not(ram:ChargeTotalAmount) and not(ram:AllowanceTotalAmount))
	if !(((rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 30), 0)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Add(rt.Sub(d.FirstDec(rt.Nth(ix.Children(c0, 29), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 39), 0))), d.FirstDec(rt.Nth(ix.Children(c0, 40), 0))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq) || (rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 30), 0)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Sub(d.FirstDec(rt.Nth(ix.Children(c0, 29), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 39), 0))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq) && !rt.Exists(ix.Children(c0, 40)))) || (rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 30), 0)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Add(d.FirstDec(rt.Nth(ix.Children(c0, 29), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 40), 0))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq) && !rt.Exists(ix.Children(c0, 39)))) || ((rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 30), 0)), rt.Div(rt.Round(rt.Mul(rt.Mul(d.FirstDec(rt.Nth(ix.Children(c0, 29), 0)), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq) && !rt.Exists(ix.Children(c0, 40))) && !rt.Exists(ix.Children(c0, 39)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-13", Flag: "fatal", Message: "[BR-CO-13]-Invoice total amount without VAT (BT-109) = Σ Invoice line net amount (BT-131) - Sum of allowances on document level (BT-107) + Sum of charges on document level (BT-108).", Location: d.Location(c0)})
	}
	// [BR-CO-16] (xs:decimal(ram:DuePayableAmount[1]) = xs:decimal(ram:GrandTotalAmount[1]) - xs:decimal(ram:TotalPrepaidAmount[1]) + xs:decimal(ram:RoundingAmount[1]))     or ((xs:decimal(ram:DuePayableAmount[1]) = xs:decimal(ram:GrandTotalAmount[1]) + xs:decimal(ram:RoundingAmount[1])) and not(ram:TotalPrepaidAmount))     or ((xs:decimal(ram:DuePayableAmount[1]) = xs:decimal(ram:GrandTotalAmount[1]) - xs:decimal(ram:TotalPrepaidAmount[1])) and not(ram:RoundingAmount))     or ((xs:decimal(ram:DuePayableAmount[1]) = xs:decimal(ram:GrandTotalAmount[1])) and not(ram:TotalPrepaidAmount) and not(ram:RoundingAmount))
	if !(((rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 32), 0)), rt.Add(rt.Sub(d.FirstDec(rt.Nth(ix.Children(c0, 31), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 41), 0))), d.FirstDec(rt.Nth(ix.Children(c0, 42), 0))), rt.Eq) || (rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 32), 0)), rt.Add(d.FirstDec(rt.Nth(ix.Children(c0, 31), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 42), 0))), rt.Eq) && !rt.Exists(ix.Children(c0, 41)))) || (rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 32), 0)), rt.Sub(d.FirstDec(rt.Nth(ix.Children(c0, 31), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 41), 0))), rt.Eq) && !rt.Exists(ix.Children(c0, 42)))) || ((rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 32), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 31), 0)), rt.Eq) && !rt.Exists(ix.Children(c0, 41))) && !rt.Exists(ix.Children(c0, 42)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-16", Flag: "fatal", Message: "[BR-CO-16]-Amount due for payment (BT-115) = Invoice total amount with VAT (BT-112) -Paid amount (BT-113) +Rounding amount (BT-114).", Location: d.Location(c0)})
	}
	// [BR-DEC-09] string-length(substring-after(ram:LineTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 29)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-09", Flag: "fatal", Message: "[BR-DEC-09]-The allowed maximum number of decimals for the Sum of Invoice line net amount (BT-106) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-10] string-length(substring-after(ram:AllowanceTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 39)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-10", Flag: "fatal", Message: "[BR-DEC-10]-The allowed maximum number of decimals for the Sum of allowanced on document level (BT-107) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-11] string-length(substring-after(ram:ChargeTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 40)), ".")), rt.DecInt(2), rt.Le)) {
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
	if !(!rt.Exists(ix.Children(c0, 34)) || rt.Exists(rt.Filter(ix.Children(c0, 34), func(p77 rt.Node) bool {
		return ((rt.AnyStr2(d.AttrSeq(p77, "", "currencyID"), d.Strings(g.h9()), rt.Eq) && rt.CmpNum(d.NodeDec(p77), rt.Div(rt.Round(rt.Mul(d.NodeDec(p77), rt.DecInt(100))), rt.DecInt(100)), rt.Eq)) || !rt.AnyStr2(d.AttrSeq(p77, "", "currencyID"), d.Strings(g.h10()), rt.Eq))
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-13", Flag: "fatal", Message: "[BR-DEC-13]-The allowed maximum number of decimals for the Invoice total VAT amount (BT-110) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-15] not(ram:TaxTotalAmount) or ram:TaxTotalAmount[(@currencyID =/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode and . = round(. * 100) div 100) or not (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode)]
	if !(!rt.Exists(ix.Children(c0, 34)) || rt.Exists(rt.Filter(ix.Children(c0, 34), func(p84 rt.Node) bool {
		return ((rt.AnyStr2(d.AttrSeq(p84, "", "currencyID"), d.Strings(g.h11()), rt.Eq) && rt.CmpNum(d.NodeDec(p84), rt.Div(rt.Round(rt.Mul(d.NodeDec(p84), rt.DecInt(100))), rt.DecInt(100)), rt.Eq)) || !rt.Exists(g.h12()))
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-15", Flag: "fatal", Message: "[BR-DEC-15]-The allowed maximum number of decimals for the Invoice total VAT amount in accounting currency (BT-111) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-16] string-length(substring-after(ram:TotalPrepaidAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 41)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-16", Flag: "fatal", Message: "[BR-DEC-16]-The allowed maximum number of decimals for the Paid amount (BT-113) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-17] string-length(substring-after(ram:RoundingAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 42)), ".")), rt.DecInt(2), rt.Le)) {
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
	return ((ix.Code(node) == 14) && func() bool { p91, ok := d.Parent(node); return ok && (p91 == 0) }())
}

func r9(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-01] normalize-space(rsm:ExchangedDocumentContext/ram:GuidelineSpecifiedDocumentContextParameter/ram:ID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 43), func(n92 rt.Node) iter.Seq[rt.Node] { return ix.Children(n92, 44) }), func(n93 rt.Node) iter.Seq[rt.Node] { return ix.Children(n93, 6) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-01", Flag: "fatal", Message: "[BR-01]-An Invoice shall have a Specification identifier (BT-24).", Location: d.Location(c0)})
	}
	// [BR-02] normalize-space(rsm:ExchangedDocument/ram:ID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 45), func(n94 rt.Node) iter.Seq[rt.Node] { return ix.Children(n94, 6) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-02", Flag: "fatal", Message: "[BR-02]-An Invoice shall have an Invoice number (BT-1).", Location: d.Location(c0)})
	}
	// [BR-03] normalize-space(rsm:ExchangedDocument/ram:IssueDateTime/udt:DateTimeString[@format='102']) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n95 rt.Node) iter.Seq[rt.Node] { return ix.Children(n95, 46) }), func(n96 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n96, 47), func(p97 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p97, "", "format"), "102", rt.Eq) })
	}))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-03", Flag: "fatal", Message: "[BR-03]-An Invoice shall have an Invoice issue date (BT-2).", Location: d.Location(c0)})
	}
	// [BR-04] normalize-space(rsm:ExchangedDocument/ram:TypeCode) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 45), func(n98 rt.Node) iter.Seq[rt.Node] { return ix.Children(n98, 9) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-04", Flag: "fatal", Message: "[BR-04]-An Invoice shall have an Invoice type code (BT-3).", Location: d.Location(c0)})
	}
	// [BR-05] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n99 rt.Node) iter.Seq[rt.Node] { return ix.Children(n99, 21) }), func(n100 rt.Node) iter.Seq[rt.Node] { return ix.Children(n100, 35) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-05", Flag: "fatal", Message: "[BR-05]-An Invoice shall have an Invoice currency code (BT-5).", Location: d.Location(c0)})
	}
	// [BR-06] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:Name) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n101 rt.Node) iter.Seq[rt.Node] { return ix.Children(n101, 48) }), func(n102 rt.Node) iter.Seq[rt.Node] { return ix.Children(n102, 49) }), func(n103 rt.Node) iter.Seq[rt.Node] { return ix.Children(n103, 50) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-06", Flag: "fatal", Message: "[BR-06]-An Invoice shall contain the Seller name (BT-27).", Location: d.Location(c0)})
	}
	// [BR-07] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:Name) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n104 rt.Node) iter.Seq[rt.Node] { return ix.Children(n104, 48) }), func(n105 rt.Node) iter.Seq[rt.Node] { return ix.Children(n105, 51) }), func(n106 rt.Node) iter.Seq[rt.Node] { return ix.Children(n106, 50) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-07", Flag: "fatal", Message: "[BR-07]-An Invoice shall contain the Buyer name (BT-44).", Location: d.Location(c0)})
	}
	// [BR-08] rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:PostalTradeAddress
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n107 rt.Node) iter.Seq[rt.Node] { return ix.Children(n107, 48) }), func(n108 rt.Node) iter.Seq[rt.Node] { return ix.Children(n108, 49) }), func(n109 rt.Node) iter.Seq[rt.Node] { return ix.Children(n109, 16) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-08", Flag: "fatal", Message: "[BR-08]-An Invoice shall contain the Seller postal address (BG-5).", Location: d.Location(c0)})
	}
	// [BR-09] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:PostalTradeAddress/ram:CountryID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n110 rt.Node) iter.Seq[rt.Node] { return ix.Children(n110, 48) }), func(n111 rt.Node) iter.Seq[rt.Node] { return ix.Children(n111, 49) }), func(n112 rt.Node) iter.Seq[rt.Node] { return ix.Children(n112, 16) }), func(n113 rt.Node) iter.Seq[rt.Node] { return ix.Children(n113, 17) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-09", Flag: "fatal", Message: "[BR-09]-The Seller postal address (BG-5) shall contain a Seller country code (BT-40).", Location: d.Location(c0)})
	}
	// [BR-10] rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:PostalTradeAddress
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n114 rt.Node) iter.Seq[rt.Node] { return ix.Children(n114, 48) }), func(n115 rt.Node) iter.Seq[rt.Node] { return ix.Children(n115, 51) }), func(n116 rt.Node) iter.Seq[rt.Node] { return ix.Children(n116, 16) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-10", Flag: "fatal", Message: "[BR-10]-An Invoice shall contain the Buyer postal address (BG-8).", Location: d.Location(c0)})
	}
	// [BR-11] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:PostalTradeAddress/ram:CountryID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n117 rt.Node) iter.Seq[rt.Node] { return ix.Children(n117, 48) }), func(n118 rt.Node) iter.Seq[rt.Node] { return ix.Children(n118, 51) }), func(n119 rt.Node) iter.Seq[rt.Node] { return ix.Children(n119, 16) }), func(n120 rt.Node) iter.Seq[rt.Node] { return ix.Children(n120, 17) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-11", Flag: "fatal", Message: "[BR-11]-The Buyer postal address shall contain a Buyer country code (BT-55).", Location: d.Location(c0)})
	}
	// [BR-16] //ram:IncludedSupplyChainTradeLineItem
	if !(rt.Exists(g.h13())) {
		*out = append(*out, rt.ValidationError{ID: "BR-16", Flag: "fatal", Message: "[BR-16]-An Invoice shall have at least one Invoice line (BG-25).", Location: d.Location(c0)})
	}
	// [BR-62] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication[1]/ram:URIID/@schemeID) != '' or not (rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication)
	if !(rt.CmpStr(rt.NormalizeSpace(rt.FirstStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n121 rt.Node) iter.Seq[rt.Node] { return ix.Children(n121, 48) }), func(n122 rt.Node) iter.Seq[rt.Node] { return ix.Children(n122, 49) }), func(n123 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n123, 52), 0) }), func(n124 rt.Node) iter.Seq[rt.Node] { return ix.Children(n124, 53) }), func(n125 rt.Node) iter.Seq[string] { return d.AttrSeq(n125, "", "schemeID") }))), "", rt.Ne) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n126 rt.Node) iter.Seq[rt.Node] { return ix.Children(n126, 48) }), func(n127 rt.Node) iter.Seq[rt.Node] { return ix.Children(n127, 49) }), func(n128 rt.Node) iter.Seq[rt.Node] { return ix.Children(n128, 52) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-62", Flag: "fatal", Message: "[BR-62]-The Seller electronic address (BT-34) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
	// [BR-63] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication[1]/ram:URIID/@schemeID) != '' or not (rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication)
	if !(rt.CmpStr(rt.NormalizeSpace(rt.FirstStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n129 rt.Node) iter.Seq[rt.Node] { return ix.Children(n129, 48) }), func(n130 rt.Node) iter.Seq[rt.Node] { return ix.Children(n130, 51) }), func(n131 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n131, 52), 0) }), func(n132 rt.Node) iter.Seq[rt.Node] { return ix.Children(n132, 53) }), func(n133 rt.Node) iter.Seq[string] { return d.AttrSeq(n133, "", "schemeID") }))), "", rt.Ne) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 13), func(n134 rt.Node) iter.Seq[rt.Node] { return ix.Children(n134, 48) }), func(n135 rt.Node) iter.Seq[rt.Node] { return ix.Children(n135, 51) }), func(n136 rt.Node) iter.Seq[rt.Node] { return ix.Children(n136, 52) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-63", Flag: "fatal", Message: "[BR-63]-The Buyer electronic address (BT-49) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
	// [BR-CO-15] every $Currency in /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode     satisfies     (     (     count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount[@currencyID = $Currency]) = 1     and     xs:decimal((/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:GrandTotalAmount)[1])     =     round(     (     xs:decimal((/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxBasisTotalAmount)[1])     +     xs:decimal((/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount[@currencyID = $Currency])[1])     ) * 100     ) div 100     )     or     (     xs:decimal((/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:GrandTotalAmount)[1])     =     xs:decimal((/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxBasisTotalAmount)[1])     )     )
	if !(rt.All(g.h14(), func(v140 rt.Node) bool {
		return ((rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n146 rt.Node) iter.Seq[rt.Node] { return ix.Children(n146, 13) }), func(n147 rt.Node) iter.Seq[rt.Node] { return ix.Children(n147, 21) }), func(n148 rt.Node) iter.Seq[rt.Node] { return ix.Children(n148, 28) }), func(n149 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n149, 34), func(p150 rt.Node) bool {
				return rt.AnyStr(d.AttrSeq(p150, "", "currencyID"), d.StringValue(v140), rt.Eq)
			})
		})), rt.DecInt(1), rt.Eq) && rt.CmpNum(d.FirstDec(rt.Nth(g.h15(), 0)), rt.Div(rt.Round(rt.Mul(rt.Add(d.FirstDec(rt.Nth(g.h16(), 0)), d.FirstDec(rt.Nth(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n164 rt.Node) iter.Seq[rt.Node] { return ix.Children(n164, 13) }), func(n165 rt.Node) iter.Seq[rt.Node] { return ix.Children(n165, 21) }), func(n166 rt.Node) iter.Seq[rt.Node] { return ix.Children(n166, 28) }), func(n167 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n167, 34), func(p168 rt.Node) bool {
				return rt.AnyStr(d.AttrSeq(p168, "", "currencyID"), d.StringValue(v140), rt.Eq)
			})
		}), 0))), rt.DecInt(100))), rt.DecInt(100)), rt.Eq)) || rt.CmpNum(d.FirstDec(rt.Nth(g.h17(), 0)), d.FirstDec(rt.Nth(g.h18(), 0)), rt.Eq))
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-15", Flag: "fatal", Message: "[BR-CO-15]-Invoice total amount with VAT (BT-112) = Invoice total amount without VAT (BT-109) + Invoice total VAT amount (BT-110).", Location: d.Location(c0)})
	}
	// [BR-S-01] ((count(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='S']) + count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='S'])) >=2 or not (//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='S'])) and      ((count(//ram:CategoryTradeTax[ram:CategoryCode='S']) + count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='S'])) >=2 or not (//ram:CategoryTradeTax[ram:CategoryCode='S']))
	if !((rt.CmpNum(rt.Add(rt.Count(g.h19()), rt.Count(g.h20())), rt.DecInt(2), rt.Ge) || !rt.Exists(g.h21())) && (rt.CmpNum(rt.Add(rt.Count(g.h22()), rt.Count(g.h23())), rt.DecInt(2), rt.Ge) || !rt.Exists(g.h24()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-01", Flag: "fatal", Message: "[BR-S-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Standard rated\" shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with \"Standard rated\".", Location: d.Location(c0)})
	}
	// [BR-Z-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='Z'])=0 and count(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='Z'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='Z'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='Z'])=1 and (exists(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='Z']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='Z'])))
	if !(((rt.CmpNum(rt.Count(g.h25()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h26()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h27()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h28()), rt.DecInt(1), rt.Eq) && (rt.Exists(g.h29()) || rt.Exists(g.h30())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-01", Flag: "fatal", Message: "[BR-Z-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Zero rated\" shall contain in the VAT breakdown (BG-23) exactly one VAT category code (BT-118) equal with \"Zero rated\".", Location: d.Location(c0)})
	}
	// [BR-E-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='E'])=0 and count(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='E'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='E'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='E'])=1 and (exists(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='E']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='E'])))
	if !(((rt.CmpNum(rt.Count(g.h31()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h32()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h33()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h34()), rt.DecInt(1), rt.Eq) && (rt.Exists(g.h35()) || rt.Exists(g.h36())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-01", Flag: "fatal", Message: "[BR-E-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Exempt from VAT\" shall contain exactly one VAT breakdown (BG-23) with the VAT category code (BT-118) equal to \"Exempt from VAT\".", Location: d.Location(c0)})
	}
	// [BR-AE-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='AE'])=0 and count(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='AE'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='AE'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='AE'])=1 and (exists(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='AE']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='AE'])))
	if !(((rt.CmpNum(rt.Count(g.h37()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h38()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h39()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h40()), rt.DecInt(1), rt.Eq) && (rt.Exists(g.h41()) || rt.Exists(g.h42())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-01", Flag: "fatal", Message: "[BR-AE-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Reverse charge\" shall contain in the VAT breakdown (BG-23) exactly one VAT category code (BT-118) equal with \"VAT reverse charge\".", Location: d.Location(c0)})
	}
	// [BR-IC-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='K'])=0 and count(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='K'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='K'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='K'])=1 and (exists(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='K']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='K'])))
	if !(((rt.CmpNum(rt.Count(g.h43()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h44()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h45()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h46()), rt.DecInt(1), rt.Eq) && (rt.Exists(g.h47()) || rt.Exists(g.h48())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-01", Flag: "fatal", Message: "[BR-IC-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Intra-community supply\" shall contain in the VAT breakdown (BG-23) exactly one VAT category code (BT-118) equal with \"Intra-community supply\".", Location: d.Location(c0)})
	}
	// [BR-G-01] (count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='G'])=0 and count(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='G'])=0 and count(//ram:CategoryTradeTax[ram:CategoryCode='G'])=0) or ( count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='G'])=1 and (exists(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='G']) or exists(//ram:CategoryTradeTax[ram:CategoryCode='G'])))
	if !(((rt.CmpNum(rt.Count(g.h49()), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(g.h50()), rt.DecInt(0), rt.Eq)) && rt.CmpNum(rt.Count(g.h51()), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Count(g.h52()), rt.DecInt(1), rt.Eq) && (rt.Exists(g.h53()) || rt.Exists(g.h54())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-01", Flag: "fatal", Message: "[BR-G-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Export outside the EU\" shall contain in the VAT breakdown (BG-23) exactly one VAT category code (BT-118) equal with \"Export outside the EU\".", Location: d.Location(c0)})
	}
	// [BR-O-01] not(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='O']) or (      count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='O'])=1 and      (exists(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='O']) or     exists(//ram:CategoryTradeTax[ram:CategoryCode='O'])))
	if !(!rt.Exists(g.h55()) || (rt.CmpNum(rt.Count(g.h56()), rt.DecInt(1), rt.Eq) && (rt.Exists(g.h57()) || rt.Exists(g.h58())))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-01", Flag: "fatal", Message: "[BR-O-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Not subject to VAT\" shall contain exactly one VAT breakdown group (BG-23) with the VAT category code (BT-118) equal to \"Not subject to VAT\".", Location: d.Location(c0)})
	}
	// [BR-AF-01] ((count(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='L']) + count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='L'])) >=2 or not (//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='L'])) and      ((count(//ram:CategoryTradeTax[ram:CategoryCode='L']) + count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='L'])) >=2 or not (//ram:CategoryTradeTax[ram:CategoryCode='L']))
	if !((rt.CmpNum(rt.Add(rt.Count(g.h59()), rt.Count(g.h60())), rt.DecInt(2), rt.Ge) || !rt.Exists(g.h61())) && (rt.CmpNum(rt.Add(rt.Count(g.h62()), rt.Count(g.h63())), rt.DecInt(2), rt.Ge) || !rt.Exists(g.h64()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-01", Flag: "fatal", Message: "[BR-AF-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"IGIC\" shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with \"IGIC\".", Location: d.Location(c0)})
	}
	// [BR-AG-01] ((count(//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='M']) + count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='M'])) >=2 or not (//ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='M'])) and      ((count(//ram:CategoryTradeTax[ram:CategoryCode='M']) + count(//ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode='M'])) >=2 or not (//ram:CategoryTradeTax[ram:CategoryCode='M']))
	if !((rt.CmpNum(rt.Add(rt.Count(g.h65()), rt.Count(g.h66())), rt.DecInt(2), rt.Ge) || !rt.Exists(g.h67())) && (rt.CmpNum(rt.Add(rt.Count(g.h68()), rt.Count(g.h69())), rt.DecInt(2), rt.Ge) || !rt.Exists(g.h70()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-01", Flag: "fatal", Message: "[BR-AG-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"IPSI\" shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with \"IPSI\".", Location: d.Location(c0)})
	}
	// [BR-B-01] (not(//ram:CountryID != 'IT') and //ram:CategoryCode ='B') or (not(//ram:CategoryCode ='B'))
	if !((!rt.AnyStr(d.Strings(g.h71()), "IT", rt.Ne) && rt.AnyStr(d.Strings(g.h72()), "B", rt.Eq)) || !rt.AnyStr(d.Strings(g.h72()), "B", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-B-01", Flag: "fatal", Message: "[BR-B-01]-An Invoice where the VAT category code (BT-151, BT-95 or BT-102) is “Split payment” shall be a domestic Italian invoice.", Location: d.Location(c0)})
	}
	// [BR-B-02] (//ram:CategoryCode ='B' and (not(//ram:CategoryCode ='S'))) or (not(//ram:CategoryCode ='B'))
	if !((rt.AnyStr(d.Strings(g.h72()), "B", rt.Eq) && !rt.AnyStr(d.Strings(g.h72()), "S", rt.Eq)) || !rt.AnyStr(d.Strings(g.h72()), "B", rt.Eq)) {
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
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 55), func(n264 rt.Node) iter.Seq[rt.Node] { return ix.Children(n264, 56) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-21", Flag: "fatal", Message: "[BR-21]-Each Invoice line (BG-25) shall have an Invoice line identifier (BT-126).", Location: d.Location(c0)})
	}
	// [BR-22] (ram:SpecifiedLineTradeDelivery/ram:BilledQuantity)
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 57), func(n265 rt.Node) iter.Seq[rt.Node] { return ix.Children(n265, 58) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-22", Flag: "fatal", Message: "[BR-22]-Each Invoice line (BG-25) shall have an Invoiced quantity (BT-129).", Location: d.Location(c0)})
	}
	// [BR-23] (ram:SpecifiedLineTradeDelivery/ram:BilledQuantity/@unitCode)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 57), func(n266 rt.Node) iter.Seq[rt.Node] { return ix.Children(n266, 58) }), func(n267 rt.Node) iter.Seq[string] { return d.AttrSeq(n267, "", "unitCode") }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-23", Flag: "fatal", Message: "[BR-23]-An Invoice line (BG-25) shall have an Invoiced quantity unit of measure code (BT-130).", Location: d.Location(c0)})
	}
	// [BR-24] (ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 37), func(n268 rt.Node) iter.Seq[rt.Node] { return ix.Children(n268, 38) }), func(n269 rt.Node) iter.Seq[rt.Node] { return ix.Children(n269, 29) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-24", Flag: "fatal", Message: "[BR-24]-Each Invoice line (BG-25) shall have an Invoice line net amount (BT-131).", Location: d.Location(c0)})
	}
	// [BR-25] normalize-space(ram:SpecifiedTradeProduct/ram:Name) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 59), func(n270 rt.Node) iter.Seq[rt.Node] { return ix.Children(n270, 50) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-25", Flag: "fatal", Message: "[BR-25]-Each Invoice line (BG-25) shall contain the Item name (BT-153).", Location: d.Location(c0)})
	}
	// [BR-26] (ram:SpecifiedLineTradeAgreement/ram:NetPriceProductTradePrice/ram:ChargeAmount)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 60), func(n271 rt.Node) iter.Seq[rt.Node] { return ix.Children(n271, 61) }), func(n272 rt.Node) iter.Seq[rt.Node] { return ix.Children(n272, 62) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-26", Flag: "fatal", Message: "[BR-26]-Each Invoice line (BG-25) shall contain the Item net price (BT-146).", Location: d.Location(c0)})
	}
	// [BR-27] (ram:SpecifiedLineTradeAgreement/ram:NetPriceProductTradePrice/ram:ChargeAmount) >= 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(rt.FlatMap(ix.Children(c0, 60), func(n273 rt.Node) iter.Seq[rt.Node] { return ix.Children(n273, 61) }), func(n274 rt.Node) iter.Seq[rt.Node] { return ix.Children(n274, 62) })), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-27", Flag: "fatal", Message: "[BR-27]-The Item net price (BT-146) shall NOT be negative.", Location: d.Location(c0)})
	}
	// [BR-28] (ram:SpecifiedLineTradeAgreement/ram:GrossPriceProductTradePrice/ram:ChargeAmount >= 0) or not(ram:SpecifiedLineTradeAgreement/ram:GrossPriceProductTradePrice/ram:ChargeAmount)
	if !(rt.AnyNum(d.Decs(rt.FlatMap(rt.FlatMap(ix.Children(c0, 60), func(n275 rt.Node) iter.Seq[rt.Node] { return ix.Children(n275, 63) }), func(n276 rt.Node) iter.Seq[rt.Node] { return ix.Children(n276, 62) })), rt.DecInt(0), rt.Ge) || !rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 60), func(n277 rt.Node) iter.Seq[rt.Node] { return ix.Children(n277, 63) }), func(n278 rt.Node) iter.Seq[rt.Node] { return ix.Children(n278, 62) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-28", Flag: "fatal", Message: "[BR-28]-The Item gross price (BT-148) shall NOT be negative.", Location: d.Location(c0)})
	}
	// [BR-64] normalize-space(ram:SpecifiedTradeProduct/ram:GlobalID/@schemeID) != '' or not (ram:SpecifiedTradeProduct/ram:GlobalID)
	if !(rt.CmpStr(rt.NormalizeSpace(rt.FirstStr(rt.FlatMap(rt.FlatMap(ix.Children(c0, 59), func(n279 rt.Node) iter.Seq[rt.Node] { return ix.Children(n279, 64) }), func(n280 rt.Node) iter.Seq[string] { return d.AttrSeq(n280, "", "schemeID") }))), "", rt.Ne) || !rt.Exists(rt.FlatMap(ix.Children(c0, 59), func(n281 rt.Node) iter.Seq[rt.Node] { return ix.Children(n281, 64) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-64", Flag: "fatal", Message: "[BR-64]-The Item standard identifier (BT-157) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
	// [BR-CO-04] (ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[upper-case(ram:TypeCode) = 'VAT']/ram:CategoryCode)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 37), func(n282 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n282, 54), func(p283 rt.Node) bool {
			return rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(p283, 9))), "VAT", rt.Eq)
		})
	}), func(n284 rt.Node) iter.Seq[rt.Node] { return ix.Children(n284, 24) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-04", Flag: "fatal", Message: "[BR-CO-04]-Each Invoice line (BG-25) shall be categorized with an Invoiced item VAT category code (BT-151).", Location: d.Location(c0)})
	}
	// [BR-CO-18] //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax
	if !(rt.Exists(g.h73())) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-18", Flag: "fatal", Message: "[BR-CO-18]-An Invoice shall at least have one VAT breakdown group (BG-23).", Location: d.Location(c0)})
	}
	// [BR-DEC-23] string-length(substring-after(ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeSettlementLineMonetarySummation/ram:LineTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(rt.FlatMap(ix.Children(c0, 37), func(n287 rt.Node) iter.Seq[rt.Node] { return ix.Children(n287, 38) }), func(n288 rt.Node) iter.Seq[rt.Node] { return ix.Children(n288, 29) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-23", Flag: "fatal", Message: "[BR-DEC-23]-The allowed maximum number of decimals for the Invoice line net amount (BT-131) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:ChargeIndicator[udt:Indicator = 'false']
func m11(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && rt.AnyStr(d.Strings(ix.Children(node, 19)), "false", rt.Eq) && func() bool {
		p289, ok := d.Parent(node)
		return ok && ((ix.Code(p289) == 20) && func() bool { p290, ok := d.Parent(p289); return ok && (ix.Code(p290) == 37) }())
	}())
}

func r11(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-41] (../ram:ActualAmount)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n291 rt.Node) iter.Seq[rt.Node] { return ix.Children(n291, 22) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-41", Flag: "fatal", Message: "[BR-41]-Each Invoice line allowance (BG-27) shall have an Invoice line allowance amount (BT-136).", Location: d.Location(c0)})
	}
	// [BR-42] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n292 rt.Node) iter.Seq[rt.Node] { return ix.Children(n292, 25) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n293 rt.Node) iter.Seq[rt.Node] { return ix.Children(n293, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-42", Flag: "fatal", Message: "[BR-42]-Each Invoice line allowance (BG-27) shall have an Invoice line allowance reason (BT-139) or an Invoice line allowance reason code (BT-140).", Location: d.Location(c0)})
	}
	// [BR-CO-07] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-07", Flag: "fatal", Message: "[BR-CO-07]-Invoice line allowance reason code (BT-140) and Invoice line allowance reason (BT-139) shall indicate the same type of allowance reason.", Location: d.Location(c0)})
	}
	// [BR-CO-23] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n294 rt.Node) iter.Seq[rt.Node] { return ix.Children(n294, 25) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n295 rt.Node) iter.Seq[rt.Node] { return ix.Children(n295, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-23", Flag: "fatal", Message: "[BR-CO-23]-Each Invoice line allowance (BG-27) shall contain an Invoice line allowance reason (BT-139) or an Invoice line allowance reason code (BT-140), or both.", Location: d.Location(c0)})
	}
	// [BR-DEC-24] string-length(substring-after(../ram:ActualAmount[1],'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n296 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n296, 22), 0) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-24", Flag: "fatal", Message: "[BR-DEC-24]-The allowed maximum number of decimals for the Invoice line allowance amount (BT-136) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-25] string-length(substring-after(../ram:BasisAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n297 rt.Node) iter.Seq[rt.Node] { return ix.Children(n297, 27) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-25", Flag: "fatal", Message: "[BR-DEC-25]-The allowed maximum number of decimals for the Invoice line allowance base amount (BT-137) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedLineTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:ChargeIndicator[udt:Indicator = 'true']
func m12(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && rt.AnyStr(d.Strings(ix.Children(node, 19)), "true", rt.Eq) && func() bool {
		p298, ok := d.Parent(node)
		return ok && ((ix.Code(p298) == 20) && func() bool { p299, ok := d.Parent(p298); return ok && (ix.Code(p299) == 37) }())
	}())
}

func r12(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-43] (../ram:ActualAmount)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n300 rt.Node) iter.Seq[rt.Node] { return ix.Children(n300, 22) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-43", Flag: "fatal", Message: "[BR-43]-Each Invoice line charge (BG-28) shall have an Invoice line charge amount (BT-141).", Location: d.Location(c0)})
	}
	// [BR-44] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n301 rt.Node) iter.Seq[rt.Node] { return ix.Children(n301, 25) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n302 rt.Node) iter.Seq[rt.Node] { return ix.Children(n302, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-44", Flag: "fatal", Message: "[BR-44]-Each Invoice line charge (BG-28) shall have an Invoice line charge reason (BT-144) or an Invoice line charge reason code (BT-145).", Location: d.Location(c0)})
	}
	// [BR-CO-08] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-08", Flag: "fatal", Message: "[BR-CO-08]-Invoice line charge reason code (BT-145) and Invoice line charge reason (BT-144) shall indicate the same type of charge reason.", Location: d.Location(c0)})
	}
	// [BR-CO-24] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n303 rt.Node) iter.Seq[rt.Node] { return ix.Children(n303, 25) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n304 rt.Node) iter.Seq[rt.Node] { return ix.Children(n304, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-24", Flag: "fatal", Message: "[BR-CO-24]-Each Invoice line charge (BG-28) shall contain an Invoice line charge reason (BT-144) or an Invoice line charge reason code (BT-145), or both.", Location: d.Location(c0)})
	}
	// [BR-DEC-27] string-length(substring-after(../ram:ActualAmount[1],'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n305 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n305, 22), 0) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-27", Flag: "fatal", Message: "[BR-DEC-27]-The allowed maximum number of decimals for the Invoice line charge amount (BT-141) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-28] string-length(substring-after(../ram:BasisAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n306 rt.Node) iter.Seq[rt.Node] { return ix.Children(n306, 27) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-28", Flag: "fatal", Message: "[BR-DEC-28]-The allowed maximum number of decimals for the Invoice line charge base amount (BT-142) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedLineTradeSettlement/ram:BillingSpecifiedPeriod
func m13(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 65) && func() bool { p307, ok := d.Parent(node); return ok && (ix.Code(p307) == 37) }())
}

func r13(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-30] (ram:EndDateTime/udt:DateTimeString[@format = '102']) >= (ram:StartDateTime/udt:DateTimeString[@format = '102']) or not (ram:EndDateTime) or not (ram:StartDateTime)
	if !((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 66), func(n308 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n308, 47), func(p309 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p309, "", "format"), "102", rt.Eq) })
	})), d.Strings(rt.FlatMap(ix.Children(c0, 67), func(n310 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n310, 47), func(p311 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p311, "", "format"), "102", rt.Eq) })
	})), rt.Ge) || !rt.Exists(ix.Children(c0, 66))) || !rt.Exists(ix.Children(c0, 67))) {
		*out = append(*out, rt.ValidationError{ID: "BR-30", Flag: "fatal", Message: "[BR-30]-If both Invoice line period start date (BT-134) and Invoice line period end date (BT-135) are given then the Invoice line period end date (BT-135) shall be later or equal to the Invoice line period start date (BT-134).", Location: d.Location(c0)})
	}
	// [BR-CO-20] (ram:StartDateTime) or (ram:EndDateTime)
	if !(rt.Exists(ix.Children(c0, 67)) || rt.Exists(ix.Children(c0, 66))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-20", Flag: "fatal", Message: "[BR-CO-20]-If Invoice line period (BG-26) is used, the Invoice line period start date (BT-134) or the Invoice line period end date (BT-135) shall be filled, or both.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:BillingSpecifiedPeriod
func m14(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 65) && func() bool { p312, ok := d.Parent(node); return ok && (ix.Code(p312) == 21) }())
}

func r14(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-29] (ram:EndDateTime/udt:DateTimeString[@format = '102']) >= (ram:StartDateTime/udt:DateTimeString[@format = '102']) or not (ram:EndDateTime) or not (ram:StartDateTime)
	if !((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 66), func(n313 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n313, 47), func(p314 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p314, "", "format"), "102", rt.Eq) })
	})), d.Strings(rt.FlatMap(ix.Children(c0, 67), func(n315 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n315, 47), func(p316 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p316, "", "format"), "102", rt.Eq) })
	})), rt.Ge) || !rt.Exists(ix.Children(c0, 66))) || !rt.Exists(ix.Children(c0, 67))) {
		*out = append(*out, rt.ValidationError{ID: "BR-29", Flag: "fatal", Message: "[BR-29]-If both Invoicing period start date (BT-73) and Invoicing period end date (BT-74) are given then the Invoicing period end date (BT-74) shall be later or equal to the Invoicing period start date (BT-73).", Location: d.Location(c0)})
	}
	// [BR-CO-19] (ram:StartDateTime) or (ram:EndDateTime)
	if !(rt.Exists(ix.Children(c0, 67)) || rt.Exists(ix.Children(c0, 66))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-19", Flag: "fatal", Message: "[BR-CO-19]-If Invoicing period (BG-14) is used, the Invoicing period start date (BT-73) or the Invoicing period end date (BT-74) shall be filled, or both.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableProductCharacteristic
func m15(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 68)
}

func r15(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-54] (ram:Description) and (ram:Value)
	if !(rt.Exists(ix.Children(c0, 69)) && rt.Exists(ix.Children(c0, 70))) {
		*out = append(*out, rt.ValidationError{ID: "BR-54", Flag: "fatal", Message: "[BR-54]-Each Item attribute (BG-32) shall contain an Item attribute name (BT-160) and an Item attribute value (BT-161).", Location: d.Location(c0)})
	}
}

// contexte : //ram:PayeeTradeParty
func m16(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 71)
}

func r16(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-17] (ram:Name) and (not(ram:Name = ../../ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:Name) and not(ram:ID = ../../ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:ID) and not(ram:SpecifiedLegalOrganization/ram:ID = ../../ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID))
	if !(rt.Exists(ix.Children(c0, 50)) && ((!rt.AnyStr2(d.Strings(ix.Children(c0, 50)), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n317 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n317) }), func(n318 rt.Node) iter.Seq[rt.Node] { return ix.Children(n318, 48) }), func(n319 rt.Node) iter.Seq[rt.Node] { return ix.Children(n319, 49) }), func(n320 rt.Node) iter.Seq[rt.Node] { return ix.Children(n320, 50) })), rt.Eq) && !rt.AnyStr2(d.Strings(ix.Children(c0, 6)), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n321 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n321) }), func(n322 rt.Node) iter.Seq[rt.Node] { return ix.Children(n322, 48) }), func(n323 rt.Node) iter.Seq[rt.Node] { return ix.Children(n323, 49) }), func(n324 rt.Node) iter.Seq[rt.Node] { return ix.Children(n324, 6) })), rt.Eq)) && !rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 72), func(n325 rt.Node) iter.Seq[rt.Node] { return ix.Children(n325, 6) })), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n326 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n326) }), func(n327 rt.Node) iter.Seq[rt.Node] { return ix.Children(n327, 48) }), func(n328 rt.Node) iter.Seq[rt.Node] { return ix.Children(n328, 49) }), func(n329 rt.Node) iter.Seq[rt.Node] { return ix.Children(n329, 72) }), func(n330 rt.Node) iter.Seq[rt.Node] { return ix.Children(n330, 6) })), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-17", Flag: "fatal", Message: "[BR-17]-The Payee name (BT-59) shall be provided in the Invoice, if the Payee (BG-10) is different from the Seller (BG-4).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementPaymentMeans
func m17(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 8)
}

func r17(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-49] (ram:TypeCode)
	if !(rt.Exists(ix.Children(c0, 9))) {
		*out = append(*out, rt.ValidationError{ID: "BR-49", Flag: "fatal", Message: "[BR-49]-A Payment instruction (BG-16) shall specify the Payment means type code (BT-81).", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceReferencedDocument
func m18(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 73) && func() bool {
		p331, ok := d.Parent(node)
		return ok && ((ix.Code(p331) == 21) && func() bool {
			p332, ok := d.Parent(p331)
			return ok && ((ix.Code(p332) == 13) && func() bool {
				p333, ok := d.Parent(p332)
				return ok && ((ix.Code(p333) == 14) && func() bool { p334, ok := d.Parent(p333); return ok && (p334 == 0) }())
			}())
		}())
	}())
}

func r18(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-55] normalize-space(ram:IssuerAssignedID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 4))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-55", Flag: "fatal", Message: "[BR-55]-Each Preceding Invoice reference (BG-3) shall contain a Preceding Invoice reference (BT-25).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SellerTradeParty
func m19(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 49)
}

func r19(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-26] (ram:ID) or (ram:GlobalID) or (ram:SpecifiedLegalOrganization/ram:ID) or (ram:SpecifiedTaxRegistration/ram:ID[@schemeID='VA'])
	if !(((rt.Exists(ix.Children(c0, 6)) || rt.Exists(ix.Children(c0, 64))) || rt.Exists(rt.FlatMap(ix.Children(c0, 72), func(n335 rt.Node) iter.Seq[rt.Node] { return ix.Children(n335, 6) }))) || rt.Exists(rt.FlatMap(ix.Children(c0, 74), func(n336 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n336, 6), func(p337 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p337, "", "schemeID"), "VA", rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-26", Flag: "fatal", Message: "[BR-CO-26]-In order for the buyer to automatically identify a supplier, the Seller identifier (BT-29), the Seller legal registration identifier (BT-30) and/or the Seller VAT identifier (BT-31) shall be present.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SellerTaxRepresentativeTradeParty
func m20(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 75)
}

func r20(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-18] normalize-space(ram:Name) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 50))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-18", Flag: "fatal", Message: "[BR-18]-The Seller tax representative name (BT-62) shall be provided in the Invoice, if the Seller (BG-4) has a Seller tax representative party (BG-11).", Location: d.Location(c0)})
	}
	// [BR-19] (ram:PostalTradeAddress)
	if !(rt.Exists(ix.Children(c0, 16))) {
		*out = append(*out, rt.ValidationError{ID: "BR-19", Flag: "fatal", Message: "[BR-19]-The Seller tax representative postal address (BG-12) shall be provided in the Invoice, if the Seller (BG-4) has a Seller tax representative party (BG-11).", Location: d.Location(c0)})
	}
	// [BR-20] normalize-space(ram:PostalTradeAddress/ram:CountryID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 16), func(n338 rt.Node) iter.Seq[rt.Node] { return ix.Children(n338, 17) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-20", Flag: "fatal", Message: "[BR-20]-The Seller tax representative postal address (BG-12) shall contain a Tax representative country code (BT-69), if the Seller (BG-4) has a Seller tax representative party (BG-11).", Location: d.Location(c0)})
	}
	// [BR-56] normalize-space(ram:SpecifiedTaxRegistration/ram:ID[@schemeID='VA']) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 74), func(n339 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n339, 6), func(p340 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p340, "", "schemeID"), "VA", rt.Eq) })
	}))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-56", Flag: "fatal", Message: "[BR-56]-Each Seller tax representative party (BG-11) shall have a Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount[@currencyID=/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode]
func m21(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 34) && rt.AnyStr2(d.AttrSeq(node, "", "currencyID"), d.Strings(g.h74()), rt.Eq) && func() bool { p344, ok := d.Parent(node); return ok && (ix.Code(p344) == 28) }())
}

func r21(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-14] . = (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CalculatedAmount)*10*10)div 100)
	if !(rt.CmpNum(d.NodeDec(c0), rt.Div(rt.Round(rt.Mul(rt.Mul(d.SumNodes(g.h75()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-14", Flag: "fatal", Message: "[BR-CO-14]-Invoice total VAT amount (BT-110) = Σ VAT category tax amount (BT-117).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTaxRegistration/ram:ID[@schemeID='VA']
func m22(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "VA", rt.Eq) && func() bool { p349, ok := d.Parent(node); return ok && (ix.Code(p349) == 74) }())
}

func r22(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-09] contains(' 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH EL ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ', concat(' ', substring(.,1,2), ' '))
	if !(strings.Contains(" 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH EL ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ", (" " + rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(2)) + " "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-09", Flag: "fatal", Message: "[BR-CO-09]-The Seller VAT identifier (BT-31), the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) shall have a prefix in accordance with ISO code ISO 3166-1 alpha-2 by which the country of issue may be identified. Nevertheless, Greece may use the prefix ‘EL’.", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[. = 'AE'][upper-case(../ram:TypeCode) = 'VAT']
func m23(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && rt.CmpStr(d.StringValue(node), "AE", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(rt.FlatMap(d.ParentSeq(node), func(n350 rt.Node) iter.Seq[rt.Node] { return ix.Children(n350, 9) }))), "VAT", rt.Eq) && func() bool {
		p351, ok := d.Parent(node)
		return ok && ((ix.Code(p351) == 54) && func() bool {
			p352, ok := d.Parent(p351)
			return ok && ((ix.Code(p352) == 21) && func() bool { p353, ok := d.Parent(p352); return ok && (ix.Code(p353) == 13) }())
		}())
	}())
}

func r23(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-08] (../ram:BasisAmount -1 < (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'AE']/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount))*10*10)div 100) + (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='AE']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100) - (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='AE']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100)) and (../ram:BasisAmount +1 > (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'AE']/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount))*10*10)div 100) + (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='AE']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100) - (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='AE']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100))
	if !(rt.CmpNum(rt.Sub(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n354 rt.Node) iter.Seq[rt.Node] { return ix.Children(n354, 27) })), rt.DecInt(1)), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h76()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h77()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h78()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Lt) && rt.CmpNum(rt.Add(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n376 rt.Node) iter.Seq[rt.Node] { return ix.Children(n376, 27) })), rt.DecInt(1)), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h79()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h80()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h81()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-08", Flag: "fatal", Message: "[BR-AE-08]-In a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Reverse charge\" the VAT category taxable amount (BT-116) shall equal the sum of Invoice line net amounts (BT-131) minus the sum of Document level allowance amounts (BT-92) plus the sum of Document level charge amounts (BT-99) where the VAT category codes (BT-151, BT-95, BT-102) are \"Reverse charge\".", Location: d.Location(c0)})
	}
	// [BR-AE-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n398 rt.Node) iter.Seq[rt.Node] { return ix.Children(n398, 76) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-09", Flag: "fatal", Message: "[BR-AE-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Reverse charge\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-AE-10] (../ram:ExemptionReason) or (../ram:ExemptionReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n399 rt.Node) iter.Seq[rt.Node] { return ix.Children(n399, 77) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n400 rt.Node) iter.Seq[rt.Node] { return ix.Children(n400, 78) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-10", Flag: "fatal", Message: "[BR-AE-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"Reverse charge\" shall have a VAT exemption reason code (BT-121), meaning \"Reverse charge\" or the VAT exemption reason text (BT-120) \"Reverse charge\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'AE'][upper-case(ram:TypeCode) = 'VAT']
func m24(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "AE", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p401, ok := d.Parent(node)
		return ok && ((ix.Code(p401) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p401, 18), func(n402 rt.Node) iter.Seq[rt.Node] { return ix.Children(n402, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r24(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-03] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:ID)
	if !((rt.Exists(g.h82()) || rt.Exists(g.h83())) && (rt.Exists(g.h84()) || rt.Exists(g.h85()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-03", Flag: "fatal", Message: "[BR-AE-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Reverse charge\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) and/or the Buyer legal registration identifier (BT-47).", Location: d.Location(c0)})
	}
	// [BR-AE-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-06", Flag: "fatal", Message: "[BR-AE-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Reverse charge\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'AE'][upper-case(ram:TypeCode) = 'VAT']
func m25(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "AE", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p414, ok := d.Parent(node)
		return ok && ((ix.Code(p414) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p414, 18), func(n415 rt.Node) iter.Seq[rt.Node] { return ix.Children(n415, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r25(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-04] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:ID)
	if !((rt.Exists(g.h86()) || rt.Exists(g.h87())) && (rt.Exists(g.h88()) || rt.Exists(g.h89()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-04", Flag: "fatal", Message: "[BR-AE-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Reverse charge\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) and/or the Buyer legal registration identifier (BT-47).", Location: d.Location(c0)})
	}
	// [BR-AE-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-07", Flag: "fatal", Message: "[BR-AE-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Reverse charge\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'AE'][upper-case(ram:TypeCode) = 'VAT']
func m26(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "AE", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p427, ok := d.Parent(node)
		return ok && ((ix.Code(p427) == 37) && func() bool {
			p428, ok := d.Parent(p427)
			return ok && ((ix.Code(p428) == 36) && func() bool { p429, ok := d.Parent(p428); return ok && (ix.Code(p429) == 13) }())
		}())
	}())
}

func r26(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-02] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:ID)
	if !((rt.Exists(g.h90()) || rt.Exists(g.h91())) && (rt.Exists(g.h92()) || rt.Exists(g.h93()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-02", Flag: "fatal", Message: "[BR-AE-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Reverse charge\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) and/or the Buyer legal registration identifier (BT-47).", Location: d.Location(c0)})
	}
	// [BR-AE-05] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-05", Flag: "fatal", Message: "[BR-AE-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Reverse charge\" the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'L'][upper-case(ram:TypeCode) = 'VAT']
func m27(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "L", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p441, ok := d.Parent(node)
		return ok && ((ix.Code(p441) == 21) && func() bool { p442, ok := d.Parent(p441); return ok && (ix.Code(p442) == 13) }())
	}())
}

func r27(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AF-08] every $rate in ../ram:RateApplicablePercent/xs:decimal(.) satisfies (../ram:BasisAmount = (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'L' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 10 * 10) div 100 + round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='L' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount[1])) * 10 * 10) div 100 - round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='L' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount[1])) * 10 * 10) div 100))
	if !(rt.All(rt.MapDec(rt.FlatMap(d.ParentSeq(c0), func(n443 rt.Node) iter.Seq[rt.Node] { return ix.Children(n443, 79) }), func(m444 rt.Node) rt.Dec { return d.NodeDec(m444) }), func(v445 rt.Dec) bool {
		return rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n446 rt.Node) iter.Seq[rt.Node] { return ix.Children(n446, 27) })), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n453 rt.Node) iter.Seq[rt.Node] { return ix.Children(n453, 13) }), func(n454 rt.Node) iter.Seq[rt.Node] { return ix.Children(n454, 36) }), func(n455 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n455, 37), func(p456 rt.Node) bool {
				return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p456, 54), func(n457 rt.Node) iter.Seq[rt.Node] { return ix.Children(n457, 24) })), "L", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p456, 54), func(m458 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m458, 79)) }), v445, rt.Eq))
			})
		}), func(n459 rt.Node) iter.Seq[rt.Node] { return ix.Children(n459, 38) }), func(m460 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m460, 29)) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n468 rt.Node) iter.Seq[rt.Node] { return ix.Children(n468, 13) }), func(n469 rt.Node) iter.Seq[rt.Node] { return ix.Children(n469, 21) }), func(n470 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n470, 20), func(p471 rt.Node) bool {
				return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p471, 18), func(n472 rt.Node) iter.Seq[rt.Node] { return ix.Children(n472, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p471, 23), func(n473 rt.Node) iter.Seq[rt.Node] { return ix.Children(n473, 24) })), "L", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p471, 23), func(m474 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m474, 79)) }), v445, rt.Eq))
			})
		}), func(m475 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m475, 22), 0)) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n483 rt.Node) iter.Seq[rt.Node] { return ix.Children(n483, 13) }), func(n484 rt.Node) iter.Seq[rt.Node] { return ix.Children(n484, 21) }), func(n485 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n485, 20), func(p486 rt.Node) bool {
				return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p486, 18), func(n487 rt.Node) iter.Seq[rt.Node] { return ix.Children(n487, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p486, 23), func(n488 rt.Node) iter.Seq[rt.Node] { return ix.Children(n488, 24) })), "L", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p486, 23), func(m489 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m489, 79)) }), v445, rt.Eq))
			})
		}), func(m490 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m490, 22), 0)) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Eq)
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-08", Flag: "fatal", Message: "[BR-AF-08]-For each different value of VAT category rate (BT-119) where the VAT category code (BT-118) is \"IGIC\", the VAT category taxable amount (BT-116) in a VAT breakdown (BG-23) shall equal the sum of Invoice line net amounts (BT-131) plus the sum of document level charge amounts (BT-99) minus the sum of document level allowance amounts (BT-92) where the VAT category code (BT-151, BT-102, BT-95) is \"IGIC\" and the VAT rate (BT-152, BT-103, BT-96) equals the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-AF-09] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-09", Flag: "fatal", Message: "[BR-AF-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"IGIC\" shall equal the VAT category taxable amount (BT-116) multiplied by the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-AF-10] not(ram:ExemptionReason) and not (ram:ExemptionReasonCode)
	if !(!rt.Exists(ix.Children(c0, 77)) && !rt.Exists(ix.Children(c0, 78))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-10", Flag: "fatal", Message: "[BR-AF-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"IGIC\" shall not have a VAT exemption reason code (BT-121) or VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'L'][upper-case(ram:TypeCode) = 'VAT']
func m28(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "L", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p491, ok := d.Parent(node)
		return ok && ((ix.Code(p491) == 37) && func() bool {
			p492, ok := d.Parent(p491)
			return ok && ((ix.Code(p492) == 36) && func() bool { p493, ok := d.Parent(p492); return ok && (ix.Code(p493) == 13) }())
		}())
	}())
}

func r28(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AF-02] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h94()) || rt.Exists(g.h95())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-02", Flag: "fatal", Message: "[BR-AF-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"IGIC\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AF-05] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-05", Flag: "fatal", Message: "[BR-AF-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"IGIC\" the invoiced item VAT rate (BT-152) shall be greater than 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'L'][upper-case(ram:TypeCode) = 'VAT']
func m29(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "L", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p506, ok := d.Parent(node)
		return ok && ((ix.Code(p506) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p506, 18), func(n507 rt.Node) iter.Seq[rt.Node] { return ix.Children(n507, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r29(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AF-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h96()) || rt.Exists(g.h97())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-03", Flag: "fatal", Message: "[BR-AF-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IGIC\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AF-06] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-06", Flag: "fatal", Message: "[BR-AF-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IGIC\" the Document level allowance VAT rate (BT-96) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'L'][upper-case(ram:TypeCode) = 'VAT']
func m30(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "L", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p520, ok := d.Parent(node)
		return ok && ((ix.Code(p520) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p520, 18), func(n521 rt.Node) iter.Seq[rt.Node] { return ix.Children(n521, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r30(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AF-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h98()) || rt.Exists(g.h99())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-04", Flag: "fatal", Message: "[BR-AF-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IGIC\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AF-07] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-07", Flag: "fatal", Message: "[BR-AF-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IGIC\" the Document level charge VAT rate (BT-103) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'M'][upper-case(ram:TypeCode) = 'VAT']
func m31(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "M", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p534, ok := d.Parent(node)
		return ok && ((ix.Code(p534) == 21) && func() bool { p535, ok := d.Parent(p534); return ok && (ix.Code(p535) == 13) }())
	}())
}

func r31(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AG-08] every $rate in ../ram:RateApplicablePercent/xs:decimal(.) satisfies (../ram:BasisAmount = (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'M' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 10 * 10) div 100 + round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='M' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount[1])) * 10 * 10) div 100 - round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='M' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount[1])) * 10 * 10) div 100))
	if !(rt.All(rt.MapDec(rt.FlatMap(d.ParentSeq(c0), func(n536 rt.Node) iter.Seq[rt.Node] { return ix.Children(n536, 79) }), func(m537 rt.Node) rt.Dec { return d.NodeDec(m537) }), func(v538 rt.Dec) bool {
		return rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n539 rt.Node) iter.Seq[rt.Node] { return ix.Children(n539, 27) })), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n546 rt.Node) iter.Seq[rt.Node] { return ix.Children(n546, 13) }), func(n547 rt.Node) iter.Seq[rt.Node] { return ix.Children(n547, 36) }), func(n548 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n548, 37), func(p549 rt.Node) bool {
				return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p549, 54), func(n550 rt.Node) iter.Seq[rt.Node] { return ix.Children(n550, 24) })), "M", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p549, 54), func(m551 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m551, 79)) }), v538, rt.Eq))
			})
		}), func(n552 rt.Node) iter.Seq[rt.Node] { return ix.Children(n552, 38) }), func(m553 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m553, 29)) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n561 rt.Node) iter.Seq[rt.Node] { return ix.Children(n561, 13) }), func(n562 rt.Node) iter.Seq[rt.Node] { return ix.Children(n562, 21) }), func(n563 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n563, 20), func(p564 rt.Node) bool {
				return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p564, 18), func(n565 rt.Node) iter.Seq[rt.Node] { return ix.Children(n565, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p564, 23), func(n566 rt.Node) iter.Seq[rt.Node] { return ix.Children(n566, 24) })), "M", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p564, 23), func(m567 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m567, 79)) }), v538, rt.Eq))
			})
		}), func(m568 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m568, 22), 0)) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n576 rt.Node) iter.Seq[rt.Node] { return ix.Children(n576, 13) }), func(n577 rt.Node) iter.Seq[rt.Node] { return ix.Children(n577, 21) }), func(n578 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n578, 20), func(p579 rt.Node) bool {
				return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p579, 18), func(n580 rt.Node) iter.Seq[rt.Node] { return ix.Children(n580, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p579, 23), func(n581 rt.Node) iter.Seq[rt.Node] { return ix.Children(n581, 24) })), "M", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p579, 23), func(m582 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m582, 79)) }), v538, rt.Eq))
			})
		}), func(m583 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m583, 22), 0)) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Eq)
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-08", Flag: "fatal", Message: "[BR-AG-08]-For each different value of VAT category rate (BT-119) where the VAT category code (BT-118) is \"IPSI\", the VAT category taxable amount (BT-116) in a VAT breakdown (BG-23) shall equal the sum of Invoice line net amounts (BT-131) plus the sum of document level charge amounts (BT-99) minus the sum of document level allowance amounts (BT-92) where the VAT category code (BT-151, BT-102, BT-95) is \"IPSI\" and the VAT rate (BT-152, BT-103, BT-96) equals the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-AG-09] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-09", Flag: "fatal", Message: "[BR-AG-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"IPSI\" shall equal the VAT category taxable amount (BT-116) multiplied by the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-AG-10] not(ram:ExemptionReason) and not (ram:ExemptionReasonCode)
	if !(!rt.Exists(ix.Children(c0, 77)) && !rt.Exists(ix.Children(c0, 78))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-10", Flag: "fatal", Message: "[BR-AG-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"IPSI\" shall not have a VAT exemption reason code (BT-121) or VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'M'][upper-case(ram:TypeCode) = 'VAT']
func m32(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "M", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p584, ok := d.Parent(node)
		return ok && ((ix.Code(p584) == 37) && func() bool {
			p585, ok := d.Parent(p584)
			return ok && ((ix.Code(p585) == 36) && func() bool { p586, ok := d.Parent(p585); return ok && (ix.Code(p586) == 13) }())
		}())
	}())
}

func r32(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AG-02] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h100()) || rt.Exists(g.h101())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-02", Flag: "fatal", Message: "[BR-AG-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"IPSI\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AG-05] ram:RateApplicablePercent >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-05", Flag: "fatal", Message: "[BR-AG-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"IPSI\" the Invoiced item VAT rate (BT-152) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'M'][upper-case(ram:TypeCode) = 'VAT']
func m33(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "M", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p599, ok := d.Parent(node)
		return ok && ((ix.Code(p599) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p599, 18), func(n600 rt.Node) iter.Seq[rt.Node] { return ix.Children(n600, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r33(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AG-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h102()) || rt.Exists(g.h103())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-03", Flag: "fatal", Message: "[BR-AG-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IPSI\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AG-06] ram:RateApplicablePercent >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-06", Flag: "fatal", Message: "[BR-AG-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IPSI\" the Document level allowance VAT rate (BT-96) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'M'][upper-case(ram:TypeCode) = 'VAT']
func m34(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "M", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p613, ok := d.Parent(node)
		return ok && ((ix.Code(p613) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p613, 18), func(n614 rt.Node) iter.Seq[rt.Node] { return ix.Children(n614, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r34(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AG-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h104()) || rt.Exists(g.h105())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-04", Flag: "fatal", Message: "[BR-AG-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IPSI\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AG-07] ram:RateApplicablePercent >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-07", Flag: "fatal", Message: "[BR-AG-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IPSI\" the Document level charge VAT rate (BT-103) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[. = 'E'][upper-case(../ram:TypeCode) = 'VAT']
func m35(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && rt.CmpStr(d.StringValue(node), "E", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(rt.FlatMap(d.ParentSeq(node), func(n627 rt.Node) iter.Seq[rt.Node] { return ix.Children(n627, 9) }))), "VAT", rt.Eq) && func() bool {
		p628, ok := d.Parent(node)
		return ok && ((ix.Code(p628) == 54) && func() bool {
			p629, ok := d.Parent(p628)
			return ok && ((ix.Code(p629) == 21) && func() bool { p630, ok := d.Parent(p629); return ok && (ix.Code(p630) == 13) }())
		}())
	}())
}

func r35(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-08] (../ram:BasisAmount - 1 < (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'E']/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount))*10*10)div 100) + (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='E']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100) - (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='E']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100)) and (../ram:BasisAmount + 1 > (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'E']/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount))*10*10)div 100) + (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='E']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100) - (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='E']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100))
	if !(rt.CmpNum(rt.Sub(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n631 rt.Node) iter.Seq[rt.Node] { return ix.Children(n631, 27) })), rt.DecInt(1)), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h106()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h107()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h108()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Lt) && rt.CmpNum(rt.Add(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n653 rt.Node) iter.Seq[rt.Node] { return ix.Children(n653, 27) })), rt.DecInt(1)), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h109()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h110()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h111()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-08", Flag: "fatal", Message: "[BR-E-08]-In a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Exempt from VAT\" the VAT category taxable amount (BT-116) shall equal the sum of Invoice line net amounts (BT-131) minus the sum of Document level allowance amounts (BT-92) plus the sum of Document level charge amounts (BT-99) where the VAT category codes (BT-151, BT-95, BT-102) are \"Exempt from VAT\".", Location: d.Location(c0)})
	}
	// [BR-E-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n675 rt.Node) iter.Seq[rt.Node] { return ix.Children(n675, 76) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-09", Flag: "fatal", Message: "[BR-E-09]-The VAT category tax amount (BT-117) In a VAT breakdown (BG-23) where the VAT category code (BT-118) equals \"Exempt from VAT\" shall equal 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-E-10] (../ram:ExemptionReason) or (../ram:ExemptionReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n676 rt.Node) iter.Seq[rt.Node] { return ix.Children(n676, 77) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n677 rt.Node) iter.Seq[rt.Node] { return ix.Children(n677, 78) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-10", Flag: "fatal", Message: "[BR-E-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"Exempt from VAT\" shall have a VAT exemption reason code (BT-121) or a VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'E'][upper-case(ram:TypeCode) = 'VAT']
func m36(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "E", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p678, ok := d.Parent(node)
		return ok && ((ix.Code(p678) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p678, 18), func(n679 rt.Node) iter.Seq[rt.Node] { return ix.Children(n679, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r36(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h112()) || rt.Exists(g.h113())) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-03", Flag: "fatal", Message: "[BR-E-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Exempt from VAT\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-E-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-06", Flag: "fatal", Message: "[BR-E-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Exempt from VAT\", the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'E'][upper-case(ram:TypeCode) = 'VAT']
func m37(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "E", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p692, ok := d.Parent(node)
		return ok && ((ix.Code(p692) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p692, 18), func(n693 rt.Node) iter.Seq[rt.Node] { return ix.Children(n693, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r37(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h114()) || rt.Exists(g.h115())) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-04", Flag: "fatal", Message: "[BR-E-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Exempt from VAT\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-E-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-07", Flag: "fatal", Message: "[BR-E-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Exempt from VAT\", the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'E'][upper-case(ram:TypeCode) = 'VAT']
func m38(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "E", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p706, ok := d.Parent(node)
		return ok && ((ix.Code(p706) == 37) && func() bool {
			p707, ok := d.Parent(p706)
			return ok && ((ix.Code(p707) == 36) && func() bool { p708, ok := d.Parent(p707); return ok && (ix.Code(p708) == 13) }())
		}())
	}())
}

func r38(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-02] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h116()) || rt.Exists(g.h117())) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-02", Flag: "fatal", Message: "[BR-E-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Exempt from VAT\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-E-05] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-05", Flag: "fatal", Message: "[BR-E-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Exempt from VAT\", the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[. = 'G'][upper-case(../ram:TypeCode) = 'VAT']
func m39(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && rt.CmpStr(d.StringValue(node), "G", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(rt.FlatMap(d.ParentSeq(node), func(n721 rt.Node) iter.Seq[rt.Node] { return ix.Children(n721, 9) }))), "VAT", rt.Eq) && func() bool {
		p722, ok := d.Parent(node)
		return ok && ((ix.Code(p722) == 54) && func() bool {
			p723, ok := d.Parent(p722)
			return ok && ((ix.Code(p723) == 21) && func() bool { p724, ok := d.Parent(p723); return ok && (ix.Code(p724) == 13) }())
		}())
	}())
}

func r39(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-08] (../ram:BasisAmount -1 < (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'G']/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount))*10*10)div 100) + (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='G']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100) - (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='G']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100)) and (../ram:BasisAmount +1 > (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'G']/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount))*10*10)div 100) + (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='G']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100) - (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='G']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100))
	if !(rt.CmpNum(rt.Sub(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n725 rt.Node) iter.Seq[rt.Node] { return ix.Children(n725, 27) })), rt.DecInt(1)), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h118()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h119()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h120()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Lt) && rt.CmpNum(rt.Add(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n747 rt.Node) iter.Seq[rt.Node] { return ix.Children(n747, 27) })), rt.DecInt(1)), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h121()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h122()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h123()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-08", Flag: "fatal", Message: "[BR-G-08]-In a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Export outside the EU\" the VAT category taxable amount (BT-116) shall equal the sum of Invoice line net amounts (BT-131) minus the sum of Document level allowance amounts (BT-92) plus the sum of Document level charge amounts (BT-99) where the VAT category codes (BT-151, BT-95, BT-102) are \"Export outside the EU\".", Location: d.Location(c0)})
	}
	// [BR-G-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n769 rt.Node) iter.Seq[rt.Node] { return ix.Children(n769, 76) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-09", Flag: "fatal", Message: "[BR-G-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Export outside the EU\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-G-10] (../ram:ExemptionReason) or (../ram:ExemptionReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n770 rt.Node) iter.Seq[rt.Node] { return ix.Children(n770, 77) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n771 rt.Node) iter.Seq[rt.Node] { return ix.Children(n771, 78) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-10", Flag: "fatal", Message: "[BR-G-10]-A VAT Breakdown (BG-23) with the VAT Category code (BT-118) \"Export outside the EU\" shall have a VAT exemption reason code (BT-121), meaning \"Export outside the EU\" or the VAT exemption reason text (BT-120) \"Export outside the EU\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'G'][upper-case(ram:TypeCode) = 'VAT']
func m40(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "G", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p772, ok := d.Parent(node)
		return ok && ((ix.Code(p772) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p772, 18), func(n773 rt.Node) iter.Seq[rt.Node] { return ix.Children(n773, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r40(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-03] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !(rt.Exists(g.h124()) || rt.Exists(g.h125())) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-03", Flag: "fatal", Message: "[BR-G-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Export outside the EU\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-G-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-06", Flag: "fatal", Message: "[BR-G-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Export outside the EU\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'G'][upper-case(ram:TypeCode) = 'VAT']
func m41(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "G", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p780, ok := d.Parent(node)
		return ok && ((ix.Code(p780) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p780, 18), func(n781 rt.Node) iter.Seq[rt.Node] { return ix.Children(n781, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r41(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-04] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !(rt.Exists(g.h126()) || rt.Exists(g.h127())) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-04", Flag: "fatal", Message: "[BR-G-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Export outside the EU\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-G-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-07", Flag: "fatal", Message: "[BR-G-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Export outside the EU\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'G'][upper-case(ram:TypeCode) = 'VAT']
func m42(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "G", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p788, ok := d.Parent(node)
		return ok && ((ix.Code(p788) == 37) && func() bool {
			p789, ok := d.Parent(p788)
			return ok && ((ix.Code(p789) == 36) && func() bool { p790, ok := d.Parent(p789); return ok && (ix.Code(p790) == 13) }())
		}())
	}())
}

func r42(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-02] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !(rt.Exists(g.h128()) || rt.Exists(g.h129())) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-02", Flag: "fatal", Message: "[BR-G-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Export outside the EU\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-G-05] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-05", Flag: "fatal", Message: "[BR-G-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Export outside the EU\" the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[.= 'K'][upper-case(../ram:TypeCode) = 'VAT']
func m43(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && rt.CmpStr(d.StringValue(node), "K", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(rt.FlatMap(d.ParentSeq(node), func(n797 rt.Node) iter.Seq[rt.Node] { return ix.Children(n797, 9) }))), "VAT", rt.Eq) && func() bool {
		p798, ok := d.Parent(node)
		return ok && ((ix.Code(p798) == 54) && func() bool {
			p799, ok := d.Parent(p798)
			return ok && ((ix.Code(p799) == 21) && func() bool { p800, ok := d.Parent(p799); return ok && (ix.Code(p800) == 13) }())
		}())
	}())
}

func r43(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-08] (../ram:BasisAmount - 1 < (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'K']/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount))*10*10)div 100) + (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='K']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100) - (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='K']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100)) and (../ram:BasisAmount + 1 > (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'K']/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount))*10*10)div 100) + (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='K']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100) - (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='K']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100))
	if !(rt.CmpNum(rt.Sub(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n801 rt.Node) iter.Seq[rt.Node] { return ix.Children(n801, 27) })), rt.DecInt(1)), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h130()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h131()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h132()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Lt) && rt.CmpNum(rt.Add(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n823 rt.Node) iter.Seq[rt.Node] { return ix.Children(n823, 27) })), rt.DecInt(1)), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h133()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h134()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h135()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-08", Flag: "fatal", Message: "[BR-IC-08]-In a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" the VAT category taxable amount (BT-116) shall equal the sum of Invoice line net amounts (BT-131) minus the sum of Document level allowance amounts (BT-92) plus the sum of Document level charge amounts (BT-99) where the VAT category codes (BT-151, BT-95, BT-102) are \"Intra-community supply\".", Location: d.Location(c0)})
	}
	// [BR-IC-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n845 rt.Node) iter.Seq[rt.Node] { return ix.Children(n845, 76) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-09", Flag: "fatal", Message: "[BR-IC-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-IC-10] (../ram:ExemptionReason) or (../ram:ExemptionReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n846 rt.Node) iter.Seq[rt.Node] { return ix.Children(n846, 77) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n847 rt.Node) iter.Seq[rt.Node] { return ix.Children(n847, 78) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-10", Flag: "fatal", Message: "[BR-IC-10]-A VAT Breakdown (BG-23) with the VAT Category code (BT-118) \"Intra-community supply\" shall have a VAT exemption reason code (BT-121), meaning \"Intra-community supply\" or the VAT exemption reason text (BT-120) \"Intra-community supply\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
	// [BR-IC-11] (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ActualDeliverySupplyChainEvent/ram:OccurrenceDateTime/udt:DateTimeString) or (../../ram:BillingSpecifiedPeriod/ram:StartDateTime) or (../../ram:BillingSpecifiedPeriod/ram:EndDateTime)
	if !((rt.Exists(g.h136()) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n853 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n853) }), func(n854 rt.Node) iter.Seq[rt.Node] { return ix.Children(n854, 65) }), func(n855 rt.Node) iter.Seq[rt.Node] { return ix.Children(n855, 67) }))) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n856 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n856) }), func(n857 rt.Node) iter.Seq[rt.Node] { return ix.Children(n857, 65) }), func(n858 rt.Node) iter.Seq[rt.Node] { return ix.Children(n858, 66) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-11", Flag: "fatal", Message: "[BR-IC-11]-In an Invoice with a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" the Actual delivery date (BT-72) or the Invoicing period (BG-14) shall not be blank.", Location: d.Location(c0)})
	}
	// [BR-IC-12] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty/ram:PostalTradeAddress/ram:CountryID
	if !(rt.Exists(g.h137())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-12", Flag: "fatal", Message: "[BR-IC-12]-In an Invoice with a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" the Deliver to country code (BT-80) shall not be blank.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'K'][upper-case(ram:TypeCode) = 'VAT']
func m44(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "K", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p864, ok := d.Parent(node)
		return ok && ((ix.Code(p864) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p864, 18), func(n865 rt.Node) iter.Seq[rt.Node] { return ix.Children(n865, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r44(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-03] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and //ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !((rt.Exists(g.h138()) || rt.Exists(g.h139())) && rt.Exists(g.h140())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-03", Flag: "fatal", Message: "[BR-IC-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Intra-community supply\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-IC-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-06", Flag: "fatal", Message: "[BR-IC-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Intra-community supply\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'K'][upper-case(ram:TypeCode) = 'VAT']
func m45(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "K", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p875, ok := d.Parent(node)
		return ok && ((ix.Code(p875) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p875, 18), func(n876 rt.Node) iter.Seq[rt.Node] { return ix.Children(n876, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r45(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-04] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and //ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !((rt.Exists(g.h141()) || rt.Exists(g.h142())) && rt.Exists(g.h143())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-04", Flag: "fatal", Message: "[BR-IC-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Intra-community supply\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-IC-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-07", Flag: "fatal", Message: "[BR-IC-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Intra-community supply\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'K'][upper-case(ram:TypeCode) = 'VAT']
func m46(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "K", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p886, ok := d.Parent(node)
		return ok && ((ix.Code(p886) == 37) && func() bool {
			p887, ok := d.Parent(p886)
			return ok && ((ix.Code(p887) == 36) && func() bool { p888, ok := d.Parent(p887); return ok && (ix.Code(p888) == 13) }())
		}())
	}())
}

func r46(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-02] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and //ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !((rt.Exists(g.h144()) || rt.Exists(g.h145())) && rt.Exists(g.h146())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-02", Flag: "fatal", Message: "[BR-IC-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Intra-community supply\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-IC-05] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-05", Flag: "fatal", Message: "[BR-IC-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Intracommunity supply\" the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'O'][upper-case(ram:TypeCode) = 'VAT']
func m47(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "O", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p898, ok := d.Parent(node)
		return ok && ((ix.Code(p898) == 21) && func() bool { p899, ok := d.Parent(p898); return ok && (ix.Code(p899) == 13) }())
	}())
}

func r47(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-08] ram:BasisAmount = (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'O']/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount))*10*10)div 100) + (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[(ram:ChargeIndicator/udt:Indicator cast as xs:boolean)=true() and ram:CategoryTradeTax/ram:CategoryCode='O']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100) - (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[(ram:ChargeIndicator/udt:Indicator cast as xs:boolean)=false() and ram:CategoryTradeTax/ram:CategoryCode='O']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100)
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 27)), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h147()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h148()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h149()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-08", Flag: "fatal", Message: "[BR-O-08]-In a VAT breakdown (BG-23) where the VAT category code (BT-118) is \" Not subject to VAT\" the VAT category taxable amount (BT-116) shall equal the sum of Invoice line net amounts (BT-131) minus the sum of Document level allowance amounts (BT-92) plus the sum of Document level charge amounts (BT-99) where the VAT category codes (BT-151, BT-95, BT-102) are \"Not subject to VAT\".", Location: d.Location(c0)})
	}
	// [BR-O-09] ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 76)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-09", Flag: "fatal", Message: "[BR-O-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Not subject to VAT\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-O-10] (ram:ExemptionReason) or (ram:ExemptionReasonCode)
	if !(rt.Exists(ix.Children(c0, 77)) || rt.Exists(ix.Children(c0, 78))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-10", Flag: "fatal", Message: "[BR-O-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \" Not subject to VAT\" shall have a VAT exemption reason code (BT-121), meaning \" Not subject to VAT\" or a VAT exemption reason text (BT-120) \" Not subject to VAT\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
	// [BR-O-11] not(//ram:ApplicableTradeTax[ram:CategoryCode != 'O'])
	if !(!rt.Exists(g.h150())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-11", Flag: "fatal", Message: "[BR-O-11]-An Invoice that contains a VAT breakdown group (BG-23) with a VAT category code (BT-118) \"Not subject to VAT\" shall not contain other VAT breakdown groups (BG-23).", Location: d.Location(c0)})
	}
	// [BR-O-12] not(//ram:ApplicableTradeTax[ram:CategoryCode != 'O'])
	if !(!rt.Exists(g.h151())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-12", Flag: "fatal", Message: "[BR-O-12]-An Invoice that contains a VAT breakdown group (BG-23) with a VAT category code (BT-118) \"Not subject to VAT\" shall not contain an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is not \"Not subject to VAT\".", Location: d.Location(c0)})
	}
	// [BR-O-13] not(//ram:CategoryTradeTax[ram:CategoryCode != 'O'])
	if !(!rt.Exists(g.h152())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-13", Flag: "fatal", Message: "[BR-O-13]-An Invoice that contains a VAT breakdown group (BG-23) with a VAT category code (BT-118) \"Not subject to VAT\" shall not contain Document level allowances (BG-20) where Document level allowance VAT category code (BT-95) is not \"Not subject to VAT\".", Location: d.Location(c0)})
	}
	// [BR-O-14] not(//ram:CategoryTradeTax[ram:CategoryCode != 'O'])
	if !(!rt.Exists(g.h153())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-14", Flag: "fatal", Message: "[BR-O-14]-An Invoice that contains a VAT breakdown group (BG-23) with a VAT category code (BT-118) \"Not subject to VAT\" shall not contain Document level charges (BG-21) where Document level charge VAT category code (BT-102) is not \"Not subject to VAT\".", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'O'][upper-case(ram:TypeCode) = 'VAT']
func m48(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "O", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p925, ok := d.Parent(node)
		return ok && ((ix.Code(p925) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p925, 18), func(n926 rt.Node) iter.Seq[rt.Node] { return ix.Children(n926, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r48(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-03] not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and not (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and not (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !((!rt.Exists(g.h154()) && !rt.Exists(g.h155())) && !rt.Exists(g.h156())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-03", Flag: "fatal", Message: "[BR-O-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Not subject to VAT\" shall not contain the Seller VAT identifier (BT-31), the Seller tax representative VAT identifier (BT-63) or the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-O-06] not(ram:RateApplicablePercent)
	if !(!rt.Exists(ix.Children(c0, 79))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-06", Flag: "fatal", Message: "[BR-O-06]-A Document level allowance (BG-20) where VAT category code (BT-95) is \"Not subject to VAT\" shall not contain a Document level allowance VAT rate (BT-96).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'O'][upper-case(ram:TypeCode) = 'VAT']
func m49(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "O", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p942, ok := d.Parent(node)
		return ok && ((ix.Code(p942) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p942, 18), func(n943 rt.Node) iter.Seq[rt.Node] { return ix.Children(n943, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r49(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-04] not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and not (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and not (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !((!rt.Exists(g.h157()) && !rt.Exists(g.h158())) && !rt.Exists(g.h159())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-04", Flag: "fatal", Message: "[BR-O-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Not subject to VAT\" shall not contain the Seller VAT identifier (BT-31), the Seller tax representative VAT identifier (BT-63) or the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-O-07] not(ram:RateApplicablePercent)
	if !(!rt.Exists(ix.Children(c0, 79))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-07", Flag: "fatal", Message: "[BR-O-07]-A Document level charge (BG-21) where the VAT category code (BT-102) is \"Not subject to VAT\" shall not contain a Document level charge VAT rate (BT-103).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'O'][upper-case(ram:TypeCode) = 'VAT']
func m50(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "O", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p959, ok := d.Parent(node)
		return ok && ((ix.Code(p959) == 37) && func() bool {
			p960, ok := d.Parent(p959)
			return ok && ((ix.Code(p960) == 36) && func() bool { p961, ok := d.Parent(p960); return ok && (ix.Code(p961) == 13) }())
		}())
	}())
}

func r50(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-02] not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and not (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and not (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !((!rt.Exists(g.h160()) && !rt.Exists(g.h161())) && !rt.Exists(g.h162())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-02", Flag: "fatal", Message: "[BR-O-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Not subject to VAT\" shall not contain the Seller VAT identifier (BT-31), the Seller tax representative VAT identifier (BT-63) or the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-O-05] not(ram:RateApplicablePercent)
	if !(!rt.Exists(ix.Children(c0, 79))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-05", Flag: "fatal", Message: "[BR-O-05]-An Invoice line (BG-25) where the VAT category code (BT-151) is \"Not subject to VAT\" shall not contain an Invoiced item VAT rate (BT-152).", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[.='S']
func m51(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && rt.CmpStr(d.StringValue(node), "S", rt.Eq) && func() bool {
		p977, ok := d.Parent(node)
		return ok && ((ix.Code(p977) == 54) && func() bool { p978, ok := d.Parent(p977); return ok && (ix.Code(p978) == 21) }())
	}())
}

func r51(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-08] every $rate in ../ram:RateApplicablePercent/xs:decimal(.) satisfies (../ram:BasisAmount = (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'S' and ram:ApplicableTradeTax/xs:decimal(ram:RateApplicablePercent) =$rate]/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount)) * 10 * 10) div 100 + round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true() and ram:CategoryTradeTax/ram:CategoryCode='S' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount[1])) * 10 * 10) div 100 - round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false() and ram:CategoryTradeTax/ram:CategoryCode='S' and ram:CategoryTradeTax/xs:decimal(ram:RateApplicablePercent)=$rate]/xs:decimal(ram:ActualAmount[1])) * 10 * 10) div 100))
	if !(rt.All(rt.MapDec(rt.FlatMap(d.ParentSeq(c0), func(n979 rt.Node) iter.Seq[rt.Node] { return ix.Children(n979, 79) }), func(m980 rt.Node) rt.Dec { return d.NodeDec(m980) }), func(v981 rt.Dec) bool {
		return rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n982 rt.Node) iter.Seq[rt.Node] { return ix.Children(n982, 27) })), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n989 rt.Node) iter.Seq[rt.Node] { return ix.Children(n989, 13) }), func(n990 rt.Node) iter.Seq[rt.Node] { return ix.Children(n990, 36) }), func(n991 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n991, 37), func(p992 rt.Node) bool {
				return (rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p992, 54), func(n993 rt.Node) iter.Seq[rt.Node] { return ix.Children(n993, 24) })), "S", rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(p992, 54), func(m994 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m994, 79)) }), v981, rt.Eq))
			})
		}), func(n995 rt.Node) iter.Seq[rt.Node] { return ix.Children(n995, 38) }), func(m996 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m996, 29)) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1004 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1004, 13) }), func(n1005 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1005, 21) }), func(n1006 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1006, 20), func(p1007 rt.Node) bool {
				return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1007, 18), func(n1008 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1008, 19) })), rt.BoolOpt(true), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1007, 23), func(n1009 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1009, 24) })), "S", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1007, 23), func(m1010 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1010, 79)) }), v981, rt.Eq))
			})
		}), func(m1011 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m1011, 22), 0)) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 14), func(n1019 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1019, 13) }), func(n1020 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1020, 21) }), func(n1021 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n1021, 20), func(p1022 rt.Node) bool {
				return ((rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1022, 18), func(n1023 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1023, 19) })), rt.BoolOpt(false), rt.Eq) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1022, 23), func(n1024 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1024, 24) })), "S", rt.Eq)) && rt.AnyNum(rt.MapDec(ix.Children(p1022, 23), func(m1025 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1025, 79)) }), v981, rt.Eq))
			})
		}), func(m1026 rt.Node) rt.Dec { return d.FirstDec(rt.Nth(ix.Children(m1026, 22), 0)) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Eq)
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-08", Flag: "fatal", Message: "[BR-S-08]-For each different value of VAT category rate (BT-119) where the VAT category code (BT-118) is \"Standard rated\", the VAT category taxable amount (BT-116) in a VAT breakdown (BG-23) shall equal the sum of Invoice line net amounts (BT-131) plus the sum of document level charge amounts (BT-99) minus the sum of document level allowance amounts (BT-92) where the VAT category code (BT-151, BT-102, BT-95) is \"Standard rated\" and the VAT rate (BT-152, BT-103, BT-96) equals the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-S-09] (abs(xs:decimal(../ram:CalculatedAmount)) - 1 < round(abs(xs:decimal(../ram:BasisAmount)) * ../ram:RateApplicablePercent) div 100 ) and (abs(xs:decimal(../ram:CalculatedAmount)) + 1 > round(abs(xs:decimal(../ram:BasisAmount)) * ../ram:RateApplicablePercent) div 100 )
	if !(rt.CmpNum(rt.Sub(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1027 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1027, 76) }))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1028 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1028, 27) }))), d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1029 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1029, 79) })))), rt.DecInt(100)), rt.Lt) && rt.CmpNum(rt.Add(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1030 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1030, 76) }))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1031 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1031, 27) }))), d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1032 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1032, 79) })))), rt.DecInt(100)), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-09", Flag: "fatal", Message: "[BR-S-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"Standard rated\" shall equal the VAT category taxable amount (BT-116) multiplied by the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-S-10] not(../ram:ExemptionReason) and not (../ram:ExemptionReasonCode)
	if !(!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n1033 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1033, 77) })) && !rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n1034 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1034, 78) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-10", Flag: "fatal", Message: "[BR-S-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"Standard rate\" shall not have a VAT exemption reason code (BT-121) or VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'S'][upper-case(ram:TypeCode) = 'VAT']
func m52(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "S", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1035, ok := d.Parent(node)
		return ok && ((ix.Code(p1035) == 37) && func() bool {
			p1036, ok := d.Parent(p1035)
			return ok && ((ix.Code(p1036) == 36) && func() bool { p1037, ok := d.Parent(p1036); return ok && (ix.Code(p1037) == 13) }())
		}())
	}())
}

func r52(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-02] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h163()) || rt.Exists(g.h164())) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-02", Flag: "fatal", Message: "[BR-S-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Standard rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-S-05] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-05", Flag: "fatal", Message: "[BR-S-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Standard rated\" the Invoiced item VAT rate (BT-152) shall be greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'S'][upper-case(ram:TypeCode) = 'VAT']
func m53(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "S", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1050, ok := d.Parent(node)
		return ok && ((ix.Code(p1050) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1050, 18), func(n1051 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1051, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r53(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h165()) || rt.Exists(g.h166())) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-03", Flag: "fatal", Message: "[BR-S-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Standard rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-S-06] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-06", Flag: "fatal", Message: "[BR-S-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Standard rated\" the Document level allowance VAT rate (BT-96) shall be greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'S'][upper-case(ram:TypeCode) = 'VAT']
func m54(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "S", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1064, ok := d.Parent(node)
		return ok && ((ix.Code(p1064) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1064, 18), func(n1065 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1065, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r54(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h167()) || rt.Exists(g.h168())) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-04", Flag: "fatal", Message: "[BR-S-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Standard rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-S-07] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-07", Flag: "fatal", Message: "[BR-S-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Standard rated\" the Document level charge VAT rate (BT-103) shall be greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[. = 'Z']
func m55(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && rt.CmpStr(d.StringValue(node), "Z", rt.Eq) && func() bool {
		p1078, ok := d.Parent(node)
		return ok && ((ix.Code(p1078) == 54) && func() bool { p1079, ok := d.Parent(p1078); return ok && (ix.Code(p1079) == 21) }())
	}())
}

func r55(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-08] (../ram:BasisAmount -1 < (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'Z']/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount))*10*10)div 100) + (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[(ram:ChargeIndicator/udt:Indicator cast as xs:boolean)=true() and ram:CategoryTradeTax/ram:CategoryCode='Z']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100) - (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[(ram:ChargeIndicator/udt:Indicator cast as xs:boolean)=false() and ram:CategoryTradeTax/ram:CategoryCode='Z']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100)) and (../ram:BasisAmount +1 > (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement[ram:ApplicableTradeTax/ram:CategoryCode = 'Z']/ram:SpecifiedTradeSettlementLineMonetarySummation/xs:decimal(ram:LineTotalAmount))*10*10)div 100) + (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[(ram:ChargeIndicator/udt:Indicator cast as xs:boolean)=true() and ram:CategoryTradeTax/ram:CategoryCode='Z']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100) - (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[(ram:ChargeIndicator/udt:Indicator cast as xs:boolean)=false() and ram:CategoryTradeTax/ram:CategoryCode='Z']/xs:decimal(ram:ActualAmount[1]))*10*10)div 100))
	if !(rt.CmpNum(rt.Sub(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1080 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1080, 27) })), rt.DecInt(1)), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h169()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h170()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h171()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Lt) && rt.CmpNum(rt.Add(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1102 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1102, 27) })), rt.DecInt(1)), rt.Sub(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h172()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h173()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h174()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-08", Flag: "fatal", Message: "[BR-Z-08]-In a VAT breakdown (BG-23) where VAT category code (BT-118) is \"Zero rated\" the VAT category taxable amount (BT-116) shall equal the sum of Invoice line net amount (BT-131) minus the sum of Document level allowance amounts (BT-92) plus the sum of Document level charge amounts (BT-99) where the VAT category codes (BT-151, BT-95, BT-102) are \"Zero rated\".", Location: d.Location(c0)})
	}
	// [BR-Z-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n1124 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1124, 76) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-09", Flag: "fatal", Message: "[BR-Z-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"Zero rated\" shall equal 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-Z-10] not(../ram:ExemptionReason) and not (../ram:ExemptionReasonCode)
	if !(!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n1125 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1125, 77) })) && !rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n1126 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1126, 78) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-10", Flag: "fatal", Message: "[BR-Z-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"Zero rated\" shall not have a VAT exemption reason code (BT-121) or VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=false()]/ram:CategoryTradeTax[ram:CategoryCode = 'Z'][upper-case(ram:TypeCode) = 'VAT']
func m56(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "Z", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1127, ok := d.Parent(node)
		return ok && ((ix.Code(p1127) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1127, 18), func(n1128 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1128, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r56(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h175()) || rt.Exists(g.h176())) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-03", Flag: "fatal", Message: "[BR-Z-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Zero rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-Z-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-06", Flag: "fatal", Message: "[BR-Z-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Zero rated\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator=true()]/ram:CategoryTradeTax[ram:CategoryCode = 'Z'][upper-case(ram:TypeCode) = 'VAT']
func m57(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "Z", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1141, ok := d.Parent(node)
		return ok && ((ix.Code(p1141) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1141, 18), func(n1142 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1142, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r57(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h177()) || rt.Exists(g.h178())) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-04", Flag: "fatal", Message: "[BR-Z-04]-An Invoice that contains a Document level charge where the Document level charge VAT category code (BT-102) is \"Zero rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-Z-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-07", Flag: "fatal", Message: "[BR-Z-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Zero rated\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'Z'][upper-case(ram:TypeCode) = 'VAT']
func m58(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && rt.AnyStr(d.Strings(ix.Children(node, 24)), "Z", rt.Eq) && rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(node, 9))), "VAT", rt.Eq) && func() bool {
		p1155, ok := d.Parent(node)
		return ok && ((ix.Code(p1155) == 37) && func() bool {
			p1156, ok := d.Parent(p1155)
			return ok && ((ix.Code(p1156) == 36) && func() bool { p1157, ok := d.Parent(p1156); return ok && (ix.Code(p1157) == 13) }())
		}())
	}())
}

func r58(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-02] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h179()) || rt.Exists(g.h180())) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-02", Flag: "fatal", Message: "[BR-Z-02]-An Invoice that contains an Invoice line where the Invoiced item VAT category code (BT-151) is \"Zero rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-Z-05] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 79)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-05", Flag: "fatal", Message: "[BR-Z-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Zero rated\" the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax
func m59(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && func() bool { p1170, ok := d.Parent(node); return ok && (ix.Code(p1170) == 21) }())
}

func r59(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-45] (ram:BasisAmount)
	if !(rt.Exists(ix.Children(c0, 27))) {
		*out = append(*out, rt.ValidationError{ID: "BR-45", Flag: "fatal", Message: "[BR-45]-Each VAT breakdown (BG-23) shall have a VAT category taxable amount (BT-116).", Location: d.Location(c0)})
	}
	// [BR-46] (ram:CalculatedAmount)
	if !(rt.Exists(ix.Children(c0, 76))) {
		*out = append(*out, rt.ValidationError{ID: "BR-46", Flag: "fatal", Message: "[BR-46]-Each VAT breakdown (BG-23) shall have a VAT category tax amount (BT-117).", Location: d.Location(c0)})
	}
	// [BR-47] (.[upper-case(ram:TypeCode) = 'VAT']/ram:CategoryCode)
	if !(rt.Exists(rt.FlatMap(rt.Filter(rt.Once(c0), func(p1171 rt.Node) bool {
		return rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(p1171, 9))), "VAT", rt.Eq)
	}), func(n1172 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1172, 24) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-47", Flag: "fatal", Message: "[BR-47]-Each VAT breakdown (BG-23) shall be defined through a VAT category code (BT-118).", Location: d.Location(c0)})
	}
	// [BR-48] (.[upper-case(ram:TypeCode) = 'VAT']/ram:RateApplicablePercent) or (.[upper-case(ram:TypeCode) = 'VAT']/ram:CategoryCode = 'O')
	if !(rt.Exists(rt.FlatMap(rt.Filter(rt.Once(c0), func(p1173 rt.Node) bool {
		return rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(p1173, 9))), "VAT", rt.Eq)
	}), func(n1174 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1174, 79) })) || rt.AnyStr(d.Strings(rt.FlatMap(rt.Filter(rt.Once(c0), func(p1175 rt.Node) bool {
		return rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(p1175, 9))), "VAT", rt.Eq)
	}), func(n1176 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1176, 24) })), "O", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-48", Flag: "fatal", Message: "[BR-48]-Each VAT breakdown (BG-23) shall have a VAT category rate (BT-119), except if the Invoice is not subject to VAT.", Location: d.Location(c0)})
	}
	// [BR-CO-03] ((//ram:TaxPointDate) and not(//ram:DueDateTypeCode)) or (not (//ram:TaxPointDate) and (//ram:DueDateTypeCode)) or (not (//ram:TaxPointDate) and not (//ram:DueDateTypeCode))
	if !(((rt.Exists(g.h181()) && !rt.Exists(g.h182())) || (!rt.Exists(g.h181()) && rt.Exists(g.h182()))) || (!rt.Exists(g.h181()) && !rt.Exists(g.h182()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-03", Flag: "fatal", Message: "[BR-CO-03]-Value added tax point date (BT-7) and Value added tax point date code (BT-8) are mutually exclusive.", Location: d.Location(c0)})
	}
	// [BR-CO-17] (round(.[normalize-space(upper-case(ram:TypeCode)) = 'VAT']/xs:decimal(ram:RateApplicablePercent)) = 0 and (round(xs:decimal(ram:CalculatedAmount)) = 0)) or (round(.[normalize-space(upper-case(ram:TypeCode)) = 'VAT']/xs:decimal(ram:RateApplicablePercent)) != 0 and ((abs(xs:decimal(ram:CalculatedAmount)) - 1 <= round(abs(xs:decimal(ram:BasisAmount)) * (.[normalize-space(upper-case(ram:TypeCode)) = 'VAT']/xs:decimal(ram:RateApplicablePercent) div 100) * 10 * 10) div 100 ) and (abs(xs:decimal(ram:CalculatedAmount)) + 1 >= round(abs(xs:decimal(ram:BasisAmount)) * (.[normalize-space(upper-case(ram:TypeCode)) = 'VAT']/xs:decimal(ram:RateApplicablePercent) div 100) * 10 * 10) div 100 ))) or (not(exists(.[normalize-space(upper-case(ram:TypeCode))='VAT']/xs:decimal(ram:RateApplicablePercent))) and (round(xs:decimal(ram:CalculatedAmount)) = 0))
	if !(((rt.CmpNum(rt.Round(rt.FirstNum(rt.MapDec(rt.Filter(rt.Once(c0), func(p1177 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(p1177, 9)))), "VAT", rt.Eq)
	}), func(m1178 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1178, 79)) }))), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Round(d.FirstDec(ix.Children(c0, 76))), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Round(rt.FirstNum(rt.MapDec(rt.Filter(rt.Once(c0), func(p1179 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(p1179, 9)))), "VAT", rt.Eq)
	}), func(m1180 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1180, 79)) }))), rt.DecInt(0), rt.Ne) && (rt.CmpNum(rt.Sub(rt.Abs(d.FirstDec(ix.Children(c0, 76))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Mul(rt.Abs(d.FirstDec(ix.Children(c0, 27))), rt.Div(rt.FirstNum(rt.MapDec(rt.Filter(rt.Once(c0), func(p1181 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(p1181, 9)))), "VAT", rt.Eq)
	}), func(m1182 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1182, 79)) })), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Le) && rt.CmpNum(rt.Add(rt.Abs(d.FirstDec(ix.Children(c0, 76))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Mul(rt.Abs(d.FirstDec(ix.Children(c0, 27))), rt.Div(rt.FirstNum(rt.MapDec(rt.Filter(rt.Once(c0), func(p1183 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(p1183, 9)))), "VAT", rt.Eq)
	}), func(m1184 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1184, 79)) })), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Ge)))) || (!rt.Exists(rt.MapDec(rt.Filter(rt.Once(c0), func(p1185 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(p1185, 9)))), "VAT", rt.Eq)
	}), func(m1186 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1186, 79)) })) && rt.CmpNum(rt.Round(d.FirstDec(ix.Children(c0, 76))), rt.DecInt(0), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-17", Flag: "fatal", Message: "[BR-CO-17]-VAT category tax amount (BT-117) = VAT category taxable amount (BT-116) x (VAT category rate (BT-119) / 100), rounded to two decimals.", Location: d.Location(c0)})
	}
	// [BR-DEC-19] string-length(substring-after(ram:BasisAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 27)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-19", Flag: "fatal", Message: "[BR-DEC-19]-The allowed maximum number of decimals for the VAT category taxable amount (BT-116) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-20] string-length(substring-after(ram:CalculatedAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 76)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-20", Flag: "fatal", Message: "[BR-DEC-20]-The allowed maximum number of decimals for the VAT category tax amount (BT-117) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementPaymentMeans
func m60(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 8)
}

func r60(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-464] not(ram:PayerSpecifiedDebtorFinancialInstitution)
	if !(!rt.Exists(ix.Children(c0, 84))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-464", Flag: "warning", Message: "[CII-SR-464] - PayerSpecifiedDebtorFincancialInstitution shall not be used.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocumentContext
func m61(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 43) && func() bool {
		p1187, ok := d.Parent(node)
		return ok && ((ix.Code(p1187) == 14) && func() bool { p1188, ok := d.Parent(p1187); return ok && (p1188 == 0) }())
	}())
}

func r61(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-001] not(ram:SpecifiedTransactionID)
	if !(!rt.Exists(ix.Children(c0, 85))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-001", Flag: "warning", Message: "[CII-SR-001] - SpecifiedTransactionID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-002] not(ram:TestIndicator)
	if !(!rt.Exists(ix.Children(c0, 86))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-002", Flag: "warning", Message: "[CII-SR-002] - TestIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-003] (count(ram:BusinessProcessSpecifiedDocumentContextParameter) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 87)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-003", Flag: "warning", Message: "[CII-SR-003] - BusinessProcessSpecifiedDocumentContextParameter should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-006] not(ram:BIMSpecifiedDocumentContextParameter)
	if !(!rt.Exists(ix.Children(c0, 88))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-006", Flag: "warning", Message: "[CII-SR-006] - BIMSpecifiedDocumentContextParameter should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-007] not(ram:ScenarioSpecifiedDocumentContextParameter)
	if !(!rt.Exists(ix.Children(c0, 89))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-007", Flag: "warning", Message: "[CII-SR-007] - ScenarioSpecifiedDocumentContextParameter should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-008] not(ram:ApplicationSpecifiedDocumentContextParameter)
	if !(!rt.Exists(ix.Children(c0, 90))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-008", Flag: "warning", Message: "[CII-SR-008] - ApplicationSpecifiedDocumentContextParameter should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-009] count(ram:GuidelineSpecifiedDocumentContextParameter) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 44)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-009", Flag: "fatal", Message: "[CII-SR-009] - GuidelineSpecifiedDocumentContextParameter must exist exactly once", Location: d.Location(c0)})
	}
	// [CII-SR-010] count(ram:GuidelineSpecifiedDocumentContextParameter/ram:ID) = 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 44), func(n1189 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1189, 6) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-010", Flag: "fatal", Message: "[CII-SR-010] - ID must exist exactly once", Location: d.Location(c0)})
	}
	// [CII-SR-011] not(ram:SubsetSpecifiedDocumentContextParameter)
	if !(!rt.Exists(ix.Children(c0, 91))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-011", Flag: "warning", Message: "[CII-SR-011] - SubsetSpecifiedDocumentContextParameter should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-012] not(ram:MessageStandardSpecifiedDocumentContextParameter)
	if !(!rt.Exists(ix.Children(c0, 92))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-012", Flag: "warning", Message: "[CII-SR-012] - MessageStandardSpecifiedDocumentContextParameter should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocument
func m62(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 45) && func() bool {
		p1190, ok := d.Parent(node)
		return ok && ((ix.Code(p1190) == 14) && func() bool { p1191, ok := d.Parent(p1190); return ok && (p1191 == 0) }())
	}())
}

func r62(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-013] not(ram:Name)
	if !(!rt.Exists(ix.Children(c0, 50))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-013", Flag: "warning", Message: "[CII-SR-013] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-014] count(ram:TypeCode) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-014", Flag: "fatal", Message: "[CII-SR-014] - TypeCode must exist exactly once", Location: d.Location(c0)})
	}
	// [CII-SR-015] not(ram:IssueDateTime/udt:DateTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 46), func(n1192 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1192, 93) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-015", Flag: "warning", Message: "[CII-SR-015] - DateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-016] not(ram:CopyIndicator)
	if !(!rt.Exists(ix.Children(c0, 94))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-016", Flag: "warning", Message: "[CII-SR-016] - CopyIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-017] not(ram:Purpose)
	if !(!rt.Exists(ix.Children(c0, 95))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-017", Flag: "warning", Message: "[CII-SR-017] - Purpose should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-018] not(ram:ControlRequirementIndicator)
	if !(!rt.Exists(ix.Children(c0, 96))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-018", Flag: "warning", Message: "[CII-SR-018] - ControlRequirementIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-019] not(ram:LanguageID)
	if !(!rt.Exists(ix.Children(c0, 97))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-019", Flag: "warning", Message: "[CII-SR-019] - LanguageID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-020] not(ram:PurposeCode)
	if !(!rt.Exists(ix.Children(c0, 98))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-020", Flag: "warning", Message: "[CII-SR-020] - PurposeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-021] not(ram:RevisionDateTime)
	if !(!rt.Exists(ix.Children(c0, 99))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-021", Flag: "warning", Message: "[CII-SR-021] - RevisionDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-022] not(ram:VersionID)
	if !(!rt.Exists(ix.Children(c0, 100))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-022", Flag: "warning", Message: "[CII-SR-022] - VersionID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-023] not(ram:GlobalID)
	if !(!rt.Exists(ix.Children(c0, 64))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-023", Flag: "warning", Message: "[CII-SR-023] - GlobalID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-024] not(ram:RevisionID)
	if !(!rt.Exists(ix.Children(c0, 101))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-024", Flag: "warning", Message: "[CII-SR-024] - RevisionID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-025] not(ram:PreviousRevisionID)
	if !(!rt.Exists(ix.Children(c0, 102))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-025", Flag: "warning", Message: "[CII-SR-025] - PreviousRevisionID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-026] not(ram:CategoryCode)
	if !(!rt.Exists(ix.Children(c0, 24))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-026", Flag: "warning", Message: "[CII-SR-026] - CategoryCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-027] not(ram:IncludedNote/ram:Subject)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 103), func(n1193 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1193, 104) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-027", Flag: "warning", Message: "[CII-SR-027] - Subject should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-028] not(ram:IncludedNote/ram:ContentCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 103), func(n1194 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1194, 105) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-028", Flag: "warning", Message: "[CII-SR-028] - ContentCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-032] not(ram:IncludedNote/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 103), func(n1195 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1195, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-032", Flag: "warning", Message: "[CII-SR-032] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-033] not(ram:EffectiveSpecifiedPeriod)
	if !(!rt.Exists(ix.Children(c0, 106))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-033", Flag: "warning", Message: "[CII-SR-033] - EffectiveSpecifiedPeriod should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-034] not(ram:IssuerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 107))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-034", Flag: "warning", Message: "[CII-SR-034] - IssuerTradeParty should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:IncludedNote
func m63(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 103) && func() bool {
		p1196, ok := d.Parent(node)
		return ok && ((ix.Code(p1196) == 45) && func() bool {
			p1197, ok := d.Parent(p1196)
			return ok && ((ix.Code(p1197) == 14) && func() bool { p1198, ok := d.Parent(p1197); return ok && (p1198 == 0) }())
		}())
	}())
}

func r63(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-030] count(ram:Content) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 108)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-030", Flag: "warning", Message: "[CII-SR-030] - Content should exist maximum once", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem
func m64(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 36) && func() bool {
		p1199, ok := d.Parent(node)
		return ok && ((ix.Code(p1199) == 13) && func() bool {
			p1200, ok := d.Parent(p1199)
			return ok && ((ix.Code(p1200) == 14) && func() bool { p1201, ok := d.Parent(p1200); return ok && (p1201 == 0) }())
		}())
	}())
}

func r64(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-035] not(ram:DescriptionCode)
	if !(!rt.Exists(ix.Children(c0, 109))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-035", Flag: "warning", Message: "[CII-SR-035] - DescriptionCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-036] not(ram:ParentLineID)
	if !(!rt.Exists(ix.Children(c0, 110))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-036", Flag: "warning", Message: "[CII-SR-036] - ParentLineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-037] not(ram:LineStatusCode)
	if !(!rt.Exists(ix.Children(c0, 111))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-037", Flag: "warning", Message: "[CII-SR-037] - LineStatusCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-038] not(ram:LineStatusReasonCode)
	if !(!rt.Exists(ix.Children(c0, 112))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-038", Flag: "warning", Message: "[CII-SR-038] - LineStatusReasonCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-221] not(ram:IncludedSubordinateTradeLineItem)
	if !(!rt.Exists(ix.Children(c0, 113))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-221", Flag: "warning", Message: "[CII-SR-221] - IncludedSubordinateTradeLineItem should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:AssociatedDocumentLineDocument
func m65(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 55) && func() bool {
		p1202, ok := d.Parent(node)
		return ok && ((ix.Code(p1202) == 36) && func() bool {
			p1203, ok := d.Parent(p1202)
			return ok && ((ix.Code(p1203) == 13) && func() bool {
				p1204, ok := d.Parent(p1203)
				return ok && ((ix.Code(p1204) == 14) && func() bool { p1205, ok := d.Parent(p1204); return ok && (p1205 == 0) }())
			}())
		}())
	}())
}

func r65(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-039] count(ram:IncludedNote) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 103)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-039", Flag: "warning", Message: "[CII-SR-039] - IncludedNote should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-040] count(ram:IncludedNote/ram:Content) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 103), func(n1206 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1206, 108) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-040", Flag: "warning", Message: "[CII-SR-040] - Content should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-041] not(ram:IncludedNote/ram:SubjectCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 103), func(n1207 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1207, 114) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-041", Flag: "warning", Message: "[CII-SR-041] - SubjectCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-042] not(ram:IncludedNote/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 103), func(n1208 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1208, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-042", Flag: "warning", Message: "[CII-SR-042] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-043] not(ram:IncludedNote/ram:Subject)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 103), func(n1209 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1209, 104) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-043", Flag: "warning", Message: "[CII-SR-043] - CategoryCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-044] not(ram:IncludedNote/ram:ContentCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 103), func(n1210 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1210, 105) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-044", Flag: "warning", Message: "[CII-SR-044] - Subject should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedTradeProduct
func m66(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 59) && func() bool {
		p1211, ok := d.Parent(node)
		return ok && ((ix.Code(p1211) == 36) && func() bool {
			p1212, ok := d.Parent(p1211)
			return ok && ((ix.Code(p1212) == 13) && func() bool {
				p1213, ok := d.Parent(p1212)
				return ok && ((ix.Code(p1213) == 14) && func() bool { p1214, ok := d.Parent(p1213); return ok && (p1214 == 0) }())
			}())
		}())
	}())
}

func r66(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-045] not(ram:ID)
	if !(!rt.Exists(ix.Children(c0, 6))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-045", Flag: "warning", Message: "[CII-SR-045] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-046] not(ram:GlobalID) or (ram:GlobalID/@schemeID)
	if !(!rt.Exists(ix.Children(c0, 64)) || rt.Exists(rt.FlatMap(ix.Children(c0, 64), func(n1215 rt.Node) iter.Seq[string] { return d.AttrSeq(n1215, "", "schemeID") }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-046", Flag: "fatal", Message: "[CII-SR-046] - schemeID must be present if GlobalID is present", Location: d.Location(c0)})
	}
	// [CII-SR-048] not(ram:ManufacturerAssignedID)
	if !(!rt.Exists(ix.Children(c0, 115))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-048", Flag: "warning", Message: "[CII-SR-048] - ManufacturerAssignedID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-049] not(ram:TradeName)
	if !(!rt.Exists(ix.Children(c0, 116))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-049", Flag: "warning", Message: "[CII-SR-049] - TradeName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-050] not(ram:TypeCode)
	if !(!rt.Exists(ix.Children(c0, 9))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-050", Flag: "warning", Message: "[CII-SR-050] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-051] not(ram:NetWeightMeasure)
	if !(!rt.Exists(ix.Children(c0, 117))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-051", Flag: "warning", Message: "[CII-SR-051] - NetWeightMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-052] not(ram:GrossWeightMeasure)
	if !(!rt.Exists(ix.Children(c0, 118))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-052", Flag: "warning", Message: "[CII-SR-052] - GrossWeightMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-053] not(ram:ProductGroupID)
	if !(!rt.Exists(ix.Children(c0, 119))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-053", Flag: "warning", Message: "[CII-SR-053] - ProductGroupID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-054] not(ram:EndItemTypeCode)
	if !(!rt.Exists(ix.Children(c0, 120))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-054", Flag: "warning", Message: "[CII-SR-054] - EndItemTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-055] not(ram:EndItemName)
	if !(!rt.Exists(ix.Children(c0, 121))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-055", Flag: "warning", Message: "[CII-SR-055] - EndItemName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-056] not(ram:AreaDensityMeasure)
	if !(!rt.Exists(ix.Children(c0, 122))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-056", Flag: "warning", Message: "[CII-SR-056] - AreaDensityMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-057] not(ram:UseDescription)
	if !(!rt.Exists(ix.Children(c0, 123))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-057", Flag: "warning", Message: "[CII-SR-057] - UseDescription should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-058] not(ram:BrandName)
	if !(!rt.Exists(ix.Children(c0, 124))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-058", Flag: "warning", Message: "[CII-SR-058] - BrandName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-059] not(ram:SubBrandName)
	if !(!rt.Exists(ix.Children(c0, 125))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-059", Flag: "warning", Message: "[CII-SR-059] - SubBrandName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-060] not(ram:DrainedNetWeightMeasure)
	if !(!rt.Exists(ix.Children(c0, 126))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-060", Flag: "warning", Message: "[CII-SR-060] - DrainedNetWeightMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-061] not(ram:VariableMeasureIndicator)
	if !(!rt.Exists(ix.Children(c0, 127))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-061", Flag: "warning", Message: "[CII-SR-061] - VariableMeasureIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-062] not(ram:ColourCode)
	if !(!rt.Exists(ix.Children(c0, 128))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-062", Flag: "warning", Message: "[CII-SR-062] - ColourCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-063] not(ram:ColourDescription)
	if !(!rt.Exists(ix.Children(c0, 129))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-063", Flag: "warning", Message: "[CII-SR-063] - ColourDescription should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-064] not(ram:Designation)
	if !(!rt.Exists(ix.Children(c0, 130))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-064", Flag: "warning", Message: "[CII-SR-064] - Designation should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-065] not(ram:FormattedCancellationAnnouncedLaunchDateTime)
	if !(!rt.Exists(ix.Children(c0, 131))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-065", Flag: "warning", Message: "[CII-SR-065] - FormattedCancellationAnnouncedLaunchDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-066] not(ram:FormattedLatestProductDataChangeDateTime)
	if !(!rt.Exists(ix.Children(c0, 132))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-066", Flag: "warning", Message: "[CII-SR-066] - FormattedLatestProductDataChangeDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-067] not(ram:ApplicableProductCharacteristic/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n1216 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1216, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-067", Flag: "warning", Message: "[CII-SR-067] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-068] not(ram:ApplicableProductCharacteristic/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n1217 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1217, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-068", Flag: "warning", Message: "[CII-SR-068] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-070] not(ram:ApplicableProductCharacteristic/ram:ValueMeasure)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n1218 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1218, 133) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-070", Flag: "warning", Message: "[CII-SR-070] - ValueMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-071] not(ram:ApplicableProductCharacteristic/ram:MeasurementMethodCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n1219 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1219, 134) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-071", Flag: "warning", Message: "[CII-SR-071] - MeasurementMethodCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-073] not(ram:ApplicableProductCharacteristic/ram:ValueCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n1220 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1220, 135) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-073", Flag: "warning", Message: "[CII-SR-073] - ValueCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-074] not(ram:ApplicableProductCharacteristic/ram:ValueDateTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n1221 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1221, 136) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-074", Flag: "warning", Message: "[CII-SR-074] - ValueDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-075] not(ram:ApplicableProductCharacteristic/ram:ValueIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n1222 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1222, 137) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-075", Flag: "warning", Message: "[CII-SR-075] - ValueIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-076] not(ram:ApplicableProductCharacteristic/ram:ContentTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n1223 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1223, 138) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-076", Flag: "warning", Message: "[CII-SR-076] - ContentTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-077] not(ram:ApplicableProductCharacteristic/ram:ValueSpecifiedBinaryFile)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n1224 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1224, 139) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-077", Flag: "warning", Message: "[CII-SR-077] - ValueSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-078] not(ram:ApplicableProductCharacteristic/ram:ApplicableProductCharacteristicCondition)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n1225 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1225, 140) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-078", Flag: "warning", Message: "[CII-SR-078] - ApplicableProductCharacteristicCondition should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-079] not(ram:ApplicableProductCharacteristic/ram:ApplicableReferencedStandard)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 68), func(n1226 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1226, 141) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-079", Flag: "warning", Message: "[CII-SR-079] - ApplicableReferencedStandard should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-080] not(ram:ApplicableMaterialGoodsCharacteristic)
	if !(!rt.Exists(ix.Children(c0, 142))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-080", Flag: "warning", Message: "[CII-SR-080] - ApplicableMaterialGoodsCharacteristic should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-081] not(ram:DesignatedProductClassification/ram:SystemID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1227 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1227, 143) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-081", Flag: "warning", Message: "[CII-SR-081] - SystemID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-082] not(ram:DesignatedProductClassification/ram:SystemName)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1228 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1228, 144) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-082", Flag: "warning", Message: "[CII-SR-082] - SystemName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-083] not(ram:DesignatedProductClassification/ram:ClassName)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1229 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1229, 145) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-083", Flag: "warning", Message: "[CII-SR-083] - ClassName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-084] not(ram:DesignatedProductClassification/ram:SubClassCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1230 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1230, 146) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-084", Flag: "warning", Message: "[CII-SR-084] - SubClassCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-085] not(ram:DesignatedProductClassification/ram:ClassProductCharacteristic)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1231 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1231, 147) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-085", Flag: "warning", Message: "[CII-SR-085] - ClassProductCharacteristic should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-086] not(ram:DesignatedProductClassification/ram:ApplicableReferencedStandard)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1232 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1232, 141) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-086", Flag: "warning", Message: "[CII-SR-086] - ApplicableReferencedStandard should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-087] not(ram:IndividualTradeProductInstance)
	if !(!rt.Exists(ix.Children(c0, 148))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-087", Flag: "warning", Message: "[CII-SR-087] - IndividualTradeProductInstance should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-088] not(ram:CertificationEvidenceReferenceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 149))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-088", Flag: "warning", Message: "[CII-SR-088] - CertificationEvidenceReferenceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-089] not(ram:InspectionReferenceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 150))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-089", Flag: "warning", Message: "[CII-SR-089] - InspectionReferenceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-090] not (ram:OriginTradeCountry) or (count(ram:OriginTradeCountry/ram:ID) =1)
	if !(!rt.Exists(ix.Children(c0, 151)) || rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 151), func(n1233 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1233, 6) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-090", Flag: "fatal", Message: "[CII-SR-090] - ID should exist maximum once.", Location: d.Location(c0)})
	}
	// [CII-SR-091] not(ram:OriginTradeCountry/ram:Name)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 151), func(n1234 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1234, 50) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-091", Flag: "warning", Message: "[CII-SR-091] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-092] not(ram:OriginTradeCountry/ram:SubordinateTradeCountrySubDivision)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 151), func(n1235 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1235, 152) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-092", Flag: "warning", Message: "[CII-SR-092] - SubordinateTradeCountrySubDivision should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-093] not(ram:LinearSpatialDimension)
	if !(!rt.Exists(ix.Children(c0, 153))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-093", Flag: "warning", Message: "[CII-SR-093] - LinearSpatialDimension should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-094] not(ram:MinimumLinearSpatialDimension)
	if !(!rt.Exists(ix.Children(c0, 154))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-094", Flag: "warning", Message: "[CII-SR-094] - MinimumLinearSpatialDimension should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-095] not(ram:MaximumLinearSpatialDimension)
	if !(!rt.Exists(ix.Children(c0, 155))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-095", Flag: "warning", Message: "[CII-SR-095] - MaximumLinearSpatialDimension should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-096] not(ram:ManufacturerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 156))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-096", Flag: "warning", Message: "[CII-SR-096] - ManufacturerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-097] not(ram:PresentationSpecifiedBinaryFile)
	if !(!rt.Exists(ix.Children(c0, 157))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-097", Flag: "warning", Message: "[CII-SR-097] - PresentationSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-098] not(ram:MSDSReferenceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 158))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-098", Flag: "warning", Message: "[CII-SR-098] - MSDSReferenceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-099] not(ram:AdditionalReferenceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 159))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-099", Flag: "warning", Message: "[CII-SR-099] - AdditionalReferenceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-100] not(ram:LegalRightsOwnerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 160))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-100", Flag: "warning", Message: "[CII-SR-100] - LegalRightsOwnerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-101] not(ram:BrandOwnerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 161))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-101", Flag: "warning", Message: "[CII-SR-101] -BrandOwnerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-102] not(ram:IncludedReferencedProduct)
	if !(!rt.Exists(ix.Children(c0, 162))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-102", Flag: "warning", Message: "[CII-SR-102] -IncludedReferencedProduct should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-103] not(ram:InformationNote)
	if !(!rt.Exists(ix.Children(c0, 163))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-103", Flag: "warning", Message: "[CII-SR-103] - InformationNoteshould not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedTradeProduct/ram:ApplicableProductCharacteristic
func m67(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 68) && func() bool {
		p1236, ok := d.Parent(node)
		return ok && ((ix.Code(p1236) == 59) && func() bool {
			p1237, ok := d.Parent(p1236)
			return ok && ((ix.Code(p1237) == 36) && func() bool {
				p1238, ok := d.Parent(p1237)
				return ok && ((ix.Code(p1238) == 13) && func() bool {
					p1239, ok := d.Parent(p1238)
					return ok && ((ix.Code(p1239) == 14) && func() bool { p1240, ok := d.Parent(p1239); return ok && (p1240 == 0) }())
				}())
			}())
		}())
	}())
}

func r67(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-069] (count(ram:Description) =1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 69)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-069", Flag: "fatal", Message: "[CII-SR-069] - Description should exist maximum once.", Location: d.Location(c0)})
	}
	// [CII-SR-072] (count(ram:Value) =1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 70)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-072", Flag: "fatal", Message: "[CII-SR-072] - Value should exist maximum once.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeAgreement
func m68(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 60) && func() bool {
		p1241, ok := d.Parent(node)
		return ok && ((ix.Code(p1241) == 36) && func() bool {
			p1242, ok := d.Parent(p1241)
			return ok && ((ix.Code(p1242) == 13) && func() bool {
				p1243, ok := d.Parent(p1242)
				return ok && ((ix.Code(p1243) == 14) && func() bool { p1244, ok := d.Parent(p1243); return ok && (p1244 == 0) }())
			}())
		}())
	}())
}

func r68(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-104] not(ram:BuyerReference)
	if !(!rt.Exists(ix.Children(c0, 164))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-104", Flag: "warning", Message: "[CII-SR-104] - BuyerReference should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-105] not(ram:BuyerRequisitionerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 165))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-105", Flag: "warning", Message: "[CII-SR-105] - BuyerRequisitionerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-106] not(ram:ApplicableTradeDeliveryTerms)
	if !(!rt.Exists(ix.Children(c0, 166))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-106", Flag: "warning", Message: "[CII-SR-106] - ApplicableTradeDeliveryTerms should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-107] not(ram:SellerOrderReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 167))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-107", Flag: "warning", Message: "[CII-SR-107] - SellerOrderReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-108] not(ram:BuyerOrderReferencedDocument/ram:IssuerAssignedID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 168), func(n1245 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1245, 4) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-108", Flag: "warning", Message: "[CII-SR-108] - IssuerAssignedID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-109] not(ram:QuotationReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 169))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-109", Flag: "warning", Message: "[CII-SR-109] - QuotationReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-110] not(ram:ContractReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 170))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-110", Flag: "warning", Message: "[CII-SR-110] - ContractReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-111] not(ram:DemandForecastReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 171))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-111", Flag: "warning", Message: "[CII-SR-111] - DemandForecastReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-112] not(ram:PromotionalDealReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 172))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-112", Flag: "warning", Message: "[CII-SR-112] - PromotionalDealReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-113] not(ram:AdditionalReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 3))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-113", Flag: "warning", Message: "[CII-SR-113] - AdditionalReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-114] not(ram:GrossPriceProductTradePrice/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 63), func(n1246 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1246, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-114", Flag: "warning", Message: "[CII-SR-114] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-115] not(ram:GrossPriceProductTradePrice/ram:MinimumQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 63), func(n1247 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1247, 173) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-115", Flag: "warning", Message: "[CII-SR-115] - MinimumQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-116] not(ram:GrossPriceProductTradePrice/ram:MaximumQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 63), func(n1248 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1248, 174) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-116", Flag: "warning", Message: "[CII-SR-116] - MaximumQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-117] not(ram:GrossPriceProductTradePrice/ram:ChangeReason)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 63), func(n1249 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1249, 175) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-117", Flag: "warning", Message: "[CII-SR-117] - ChangeReason should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-118] not(ram:GrossPriceProductTradePrice/ram:OrderUnitConversionFactorNumeric)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 63), func(n1250 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1250, 176) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-118", Flag: "warning", Message: "[CII-SR-118] - OrderUnitConversionFactorNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-439] count(ram:NetPriceProductTradePrice/ram:ChargeAmount) = 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 61), func(n1251 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1251, 62) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-439", Flag: "fatal", Message: "[CII-SR-439] - ChargeAmount should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-119] (ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ChargeIndicator[udt:Indicator=false()] and ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ActualAmount) or (not (ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ChargeIndicator) and not (ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ActualAmount))
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1252 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1252, 177) }), func(n1253 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1253, 18), func(p1254 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1254, 19)), rt.BoolOpt(false), rt.Eq) })
	})) && rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1255 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1255, 177) }), func(n1256 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1256, 22) }))) || (!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1257 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1257, 177) }), func(n1258 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1258, 18) })) && !rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1259 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1259, 177) }), func(n1260 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1260, 22) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-119", Flag: "warning", Message: "[CII-SR-119] - Only allowances on price a price should be present", Location: d.Location(c0)})
	}
	// [CII-SR-120] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1261 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1261, 177) }), func(n1262 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1262, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-120", Flag: "warning", Message: "[CII-SR-120] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-121] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:SequenceNumeric)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1263 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1263, 177) }), func(n1264 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1264, 178) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-121", Flag: "warning", Message: "[CII-SR-121] - SequenceNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-122] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:CalculationPercent)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1265 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1265, 177) }), func(n1266 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1266, 179) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-122", Flag: "warning", Message: "[CII-SR-122] - CalculationPercent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-123] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:BasisAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1267 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1267, 177) }), func(n1268 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1268, 27) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-123", Flag: "warning", Message: "[CII-SR-123] - BasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-124] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:BasisQuantity)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1269 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1269, 177) }), func(n1270 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1270, 180) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-124", Flag: "warning", Message: "[CII-SR-124] - BasisQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-125] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:PrepaidIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1271 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1271, 177) }), func(n1272 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1272, 181) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-125", Flag: "warning", Message: "[CII-SR-125] - PrepaidIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-126] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:UnitBasisAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1273 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1273, 177) }), func(n1274 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1274, 182) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-126", Flag: "warning", Message: "[CII-SR-126] - UnitBasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-127] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ReasonCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1275 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1275, 177) }), func(n1276 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1276, 26) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-127", Flag: "warning", Message: "[CII-SR-127] - ReasonCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-128] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:Reason)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1277 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1277, 177) }), func(n1278 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1278, 25) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-128", Flag: "warning", Message: "[CII-SR-128] - Reason should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-129] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1279 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1279, 177) }), func(n1280 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1280, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-129", Flag: "warning", Message: "[CII-SR-129] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-130] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:CategoryTradeTax)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1281 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1281, 177) }), func(n1282 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1282, 23) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-130", Flag: "warning", Message: "[CII-SR-130] - CategoryTradeTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-131] not(ram:GrossPriceProductTradePrice/ram:AppliedTradeAllowanceCharge/ram:ActualTradeCurrencyExchange)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n1283 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1283, 177) }), func(n1284 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1284, 183) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-131", Flag: "warning", Message: "[CII-SR-131] - ActualTradeCurrencyExchange should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-445] not(ram:GrossPriceProductTradePrice/ram:IncludedTradeTax)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 63), func(n1285 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1285, 184) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-445", Flag: "warning", Message: "[CII-SR-445] - IncludedTradeTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-132] not(ram:GrossPriceProductTradePrice/ram:ValiditySpecifiedPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 63), func(n1286 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1286, 185) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-132", Flag: "warning", Message: "[CII-SR-132] - ValiditySpecifiedPeriod should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-133] not(ram:GrossPriceProductTradePrice/ram:DeliveryTradeLocation)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 63), func(n1287 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1287, 186) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-133", Flag: "warning", Message: "[CII-SR-133] - DeliveryTradeLocation should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-134] not(ram:GrossPriceProductTradePrice/ram:TradeComparisonReferencePrice)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 63), func(n1288 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1288, 187) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-134", Flag: "warning", Message: "[CII-SR-134] - TradeComparisonReferencePrice should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-135] not(ram:GrossPriceProductTradePrice/ram:AssociatedReferencedDocument)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 63), func(n1289 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1289, 188) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-135", Flag: "warning", Message: "[CII-SR-135] - AssociatedReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-136] not(ram:NetPriceProductTradePrice/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 61), func(n1290 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1290, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-136", Flag: "warning", Message: "[CII-SR-136] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-138] not(ram:NetPriceProductTradePrice/ram:MinimumQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 61), func(n1291 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1291, 173) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-138", Flag: "warning", Message: "[CII-SR-138] - MinimumQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-139] not(ram:NetPriceProductTradePrice/ram:MaximumQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 61), func(n1292 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1292, 174) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-139", Flag: "warning", Message: "[CII-SR-139] - MaximumQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-140] not(ram:NetPriceProductTradePrice/ram:ChangeReason)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 61), func(n1293 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1293, 175) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-140", Flag: "warning", Message: "[CII-SR-140] - ChangeReason should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-141] not(ram:NetPriceProductTradePrice/ram:OrderUnitConversionFactorNumeric)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 61), func(n1294 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1294, 176) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-141", Flag: "warning", Message: "[CII-SR-141] - OrderUnitConversionFactorNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-142] not(ram:NetPriceProductTradePrice/ram:AppliedTradeAllowanceCharge)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 61), func(n1295 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1295, 177) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-142", Flag: "warning", Message: "[CII-SR-142] - AppliedTradeAllowanceCharge should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-446] not(ram:NetPriceProductTradePrice/ram:IncludedTradeTax)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 61), func(n1296 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1296, 184) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-446", Flag: "warning", Message: "[CII-SR-446] - IncludedTradeTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-143] not(ram:NetPriceProductTradePrice/ram:ValiditySpecifiedPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 61), func(n1297 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1297, 185) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-143", Flag: "warning", Message: "[CII-SR-143] - ValiditySpecifiedPeriod should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-144] not(ram:NetPriceProductTradePrice/ram:DeliveryTradeLocation)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 61), func(n1298 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1298, 186) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-144", Flag: "warning", Message: "[CII-SR-144] - DeliveryTradeLocation should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-145] not(ram:NetPriceProductTradePrice/ram:TradeComparisonReferencePrice)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 61), func(n1299 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1299, 187) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-145", Flag: "warning", Message: "[CII-SR-145] - TradeComparisonReferencePrice should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-146] not(ram:NetPriceProductTradePrice/ram:AssociatedReferencedDocument)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 61), func(n1300 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1300, 188) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-146", Flag: "warning", Message: "[CII-SR-146] - AssociatedReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-441] count(ram:NetPriceProductTradePrice/ram:ChargeAmount) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 61), func(n1301 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1301, 62) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-441", Flag: "fatal", Message: "[CII-SR-441] - ChargeAmount should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-147] not(ram:RequisitionerReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 189))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-147", Flag: "warning", Message: "[CII-SR-147] - RequisitionerReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-148] not(ram:ItemSellerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 190))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-148", Flag: "warning", Message: "[CII-SR-148] - ItemSellerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-149] not(ram:ItemBuyerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 191))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-149", Flag: "warning", Message: "[CII-SR-149] - ItemBuyerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-150] not(ram:IncludedSpecifiedMarketplace)
	if !(!rt.Exists(ix.Children(c0, 192))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-150", Flag: "warning", Message: "[CII-SR-150] - IncludedSpecifiedMarketplace should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-447] not(ram:UltimateCustomerOrderReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 193))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-447", Flag: "warning", Message: "[CII-SR-447] - UltimateCustomerOrderReferencedDocument should not be present", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge
func m69(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 20)
}

func r69(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-463] (ram:ChargeIndicator)
	if !(rt.Exists(ix.Children(c0, 18))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-463", Flag: "fatal", Message: "[CII-SR-463]-Each Specified Trade Allowance Charge (BG-20)(BG-21) shall contain a Charge Indicator.", Location: d.Location(c0)})
	}
	// [CII-SR-471] count(ram:RateApplicablePercent) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 79)), rt.DecInt(1), rt.Le)) {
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
func m70(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 177) && func() bool { p1302, ok := d.Parent(node); return ok && (ix.Code(p1302) == 63) }())
}

func r70(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-440] count(ram:ActualAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 22)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-440", Flag: "fatal", Message: "[CII-SR-440] - ActualAmount should exist maximum once", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeDelivery
func m71(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 57) && func() bool {
		p1303, ok := d.Parent(node)
		return ok && ((ix.Code(p1303) == 36) && func() bool {
			p1304, ok := d.Parent(p1303)
			return ok && ((ix.Code(p1304) == 13) && func() bool {
				p1305, ok := d.Parent(p1304)
				return ok && ((ix.Code(p1305) == 14) && func() bool { p1306, ok := d.Parent(p1305); return ok && (p1306 == 0) }())
			}())
		}())
	}())
}

func r71(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-151] not(ram:RequestedQuantity)
	if !(!rt.Exists(ix.Children(c0, 194))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-151", Flag: "warning", Message: "[CII-SR-151] - RequestedQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-152] not(ram:ReceivedQuantity)
	if !(!rt.Exists(ix.Children(c0, 195))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-152", Flag: "warning", Message: "[CII-SR-152] - ReceivedQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-153] not(ram:ChargeFreeQuantity)
	if !(!rt.Exists(ix.Children(c0, 196))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-153", Flag: "warning", Message: "[CII-SR-153] - ChargeFreeQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-154] not(ram:PackageQuantity)
	if !(!rt.Exists(ix.Children(c0, 197))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-154", Flag: "warning", Message: "[CII-SR-154] - PackageQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-155] not(ram:ProductUnitQuantity)
	if !(!rt.Exists(ix.Children(c0, 198))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-155", Flag: "warning", Message: "[CII-SR-155] - ProductUnitQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-156] not(ram:PerPackageUnitQuantity)
	if !(!rt.Exists(ix.Children(c0, 199))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-156", Flag: "warning", Message: "[CII-SR-156] - PerPackageUnitQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-157] not(ram:NetWeightMeasure)
	if !(!rt.Exists(ix.Children(c0, 117))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-157", Flag: "warning", Message: "[CII-SR-157] - NetWeightMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-158] not(ram:GrossWeightMeasure)
	if !(!rt.Exists(ix.Children(c0, 118))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-158", Flag: "warning", Message: "[CII-SR-158] - GrossWeightMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-159] not(ram:TheoreticalWeightMeasure)
	if !(!rt.Exists(ix.Children(c0, 200))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-159", Flag: "warning", Message: "[CII-SR-159] - TheoreticalWeightMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-160] not(ram:DespatchedQuantity)
	if !(!rt.Exists(ix.Children(c0, 201))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-160", Flag: "warning", Message: "[CII-SR-160] - DespatchedQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-161] not(ram:SpecifiedDeliveryAdjustment)
	if !(!rt.Exists(ix.Children(c0, 202))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-161", Flag: "warning", Message: "[CII-SR-161] - SpecifiedDeliveryAdjustment should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-162] not(ram:IncludedSupplyChainPackaging)
	if !(!rt.Exists(ix.Children(c0, 203))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-162", Flag: "warning", Message: "[CII-SR-162] - IncludedSupplyChainPackaging should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-163] not(ram:RelatedSupplyChainConsignment)
	if !(!rt.Exists(ix.Children(c0, 204))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-163", Flag: "warning", Message: "[CII-SR-163] - RelatedSupplyChainConsignment should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-164] not(ram:ShipToTradeParty)
	if !(!rt.Exists(ix.Children(c0, 15))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-164", Flag: "warning", Message: "[CII-SR-164] - ShipToTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-165] not(ram:UltimateShipToTradeParty)
	if !(!rt.Exists(ix.Children(c0, 205))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-165", Flag: "warning", Message: "[CII-SR-165] - UltimateShipToTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-166] not(ram:ShipFromTradeParty)
	if !(!rt.Exists(ix.Children(c0, 206))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-166", Flag: "warning", Message: "[CII-SR-166] - ShipFromTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-167] not(ram:ActualDespatchSupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 207))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-167", Flag: "warning", Message: "[CII-SR-167] - ActualDespatchSupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-168] not(ram:ActualPickUpSupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 208))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-168", Flag: "warning", Message: "[CII-SR-168] - ActualPickUpSupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-169] not(ram:RequestedDeliverySupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 209))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-169", Flag: "warning", Message: "[CII-SR-169] - RequestedDeliverySupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-170] not(ram:ActualDeliverySupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 80))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-170", Flag: "warning", Message: "[CII-SR-170] - ActualDeliverySupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-171] not(ram:ActualReceiptSupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 210))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-171", Flag: "warning", Message: "[CII-SR-171] - ActualReceiptSupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-172] not(ram:AdditionalReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 3))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-172", Flag: "warning", Message: "[CII-SR-172] - AdditionalReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-173] not(ram:DespatchAdviceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 211))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-173", Flag: "warning", Message: "[CII-SR-173] - DespatchAdviceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-174] not(ram:ReceivingAdviceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 212))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-174", Flag: "warning", Message: "[CII-SR-174] - ReceivingAdviceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-175] not(ram:DeliveryNoteReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 213))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-175", Flag: "warning", Message: "[CII-SR-175] - DeliveryNoteReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-176] not(ram:ConsumptionReportReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 214))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-176", Flag: "warning", Message: "[CII-SR-176] - ConsumptionReportReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-177] not(ram:PackingListReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 215))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-177", Flag: "warning", Message: "[CII-SR-177] - RequestedQuantity should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeSettlement
func m72(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 37) && func() bool {
		p1307, ok := d.Parent(node)
		return ok && ((ix.Code(p1307) == 36) && func() bool {
			p1308, ok := d.Parent(p1307)
			return ok && ((ix.Code(p1308) == 13) && func() bool {
				p1309, ok := d.Parent(p1308)
				return ok && ((ix.Code(p1309) == 14) && func() bool { p1310, ok := d.Parent(p1309); return ok && (p1310 == 0) }())
			}())
		}())
	}())
}

func r72(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-178] not(ram:PaymentReference)
	if !(!rt.Exists(ix.Children(c0, 216))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-178", Flag: "warning", Message: "[CII-SR-178] - PaymentReference should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-179] not(ram:InvoiceIssuerReference)
	if !(!rt.Exists(ix.Children(c0, 217))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-179", Flag: "warning", Message: "[CII-SR-179] - InvoiceIssuerReference should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-180] not(ram:TotalAdjustmentAmount)
	if !(!rt.Exists(ix.Children(c0, 218))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-180", Flag: "warning", Message: "[CII-SR-180] - TotalAdjustmentAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-181] not(ram:DiscountIndicator)
	if !(!rt.Exists(ix.Children(c0, 219))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-181", Flag: "warning", Message: "[CII-SR-181] - DiscountIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-182] not(ram:ApplicableTradeTax/ram:CalculatedAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 54), func(n1311 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1311, 76) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-182", Flag: "warning", Message: "[CII-SR-182] - CalculatedAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-183] not(ram:SpecifiedTradeAllowanceCharge/ram:ChargeIndicator/udt:IndicatorString)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 20), func(n1312 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1312, 18) }), func(n1313 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1313, 220) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-183", Flag: "warning", Message: "[CII-SR-183] - IndicatorString should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-184] not(ram:SpecifiedTradeAllowanceCharge/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1314 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1314, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-184", Flag: "warning", Message: "[CII-SR-184] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-185] not(ram:SpecifiedTradeAllowanceCharge/ram:SequenceNumeric)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1315 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1315, 178) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-185", Flag: "warning", Message: "[CII-SR-185] - SequenceNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-186] not(ram:SpecifiedTradeAllowanceCharge/ram:CalculationPercent/@format)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 20), func(n1316 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1316, 179) }), func(n1317 rt.Node) iter.Seq[string] { return d.AttrSeq(n1317, "", "format") }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-186", Flag: "warning", Message: "[CII-SR-186] - @format should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-187] not(ram:SpecifiedTradeAllowanceCharge/ram:BasisQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1318 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1318, 180) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-187", Flag: "warning", Message: "[CII-SR-187] - BasisQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-188] not(ram:SpecifiedTradeAllowanceCharge/ram:PrepaidIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1319 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1319, 181) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-188", Flag: "warning", Message: "[CII-SR-188] - PrepaidIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-189] not(ram:SpecifiedTradeAllowanceCharge/ram:UnitBasisAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1320 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1320, 182) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-189", Flag: "warning", Message: "[CII-SR-189] - UnitBasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-190] not(ram:SpecifiedTradeAllowanceCharge/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1321 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1321, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-190", Flag: "warning", Message: "[CII-SR-190] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-191] not(ram:SpecifiedTradeAllowanceCharge/ram:CategoryTradeTax)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1322 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1322, 23) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-191", Flag: "warning", Message: "[CII-SR-191] - CategoryTradeTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-192] not(ram:SpecifiedTradeAllowanceCharge/ram:ActualTradeCurrencyExchange)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1323 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1323, 183) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-192", Flag: "warning", Message: "[CII-SR-192] - ActualTradeCurrencyExchange should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-193] not(ram:SpecifiedTradeAllowanceCharge/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1324 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1324, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-193", Flag: "warning", Message: "[CII-SR-193] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-194] not(ram:SubtotalCalculatedTradeTax)
	if !(!rt.Exists(ix.Children(c0, 221))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-194", Flag: "warning", Message: "[CII-SR-194] - SubtotalCalculatedTradeTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-195] not(ram:SpecifiedLogisticsServiceCharge)
	if !(!rt.Exists(ix.Children(c0, 222))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-195", Flag: "warning", Message: "[CII-SR-195] - SpecifiedLogisticsServiceCharge should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-196] not(ram:SpecifiedTradePaymentTerms)
	if !(!rt.Exists(ix.Children(c0, 223))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-196", Flag: "warning", Message: "[CII-SR-196] - SpecifiedTradePaymentTerms should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-197] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:ChargeTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n1325 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1325, 40) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-197", Flag: "warning", Message: "[CII-SR-197] - ChargeTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-198] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:AllowanceTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n1326 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1326, 39) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-198", Flag: "warning", Message: "[CII-SR-198] - AllowanceTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-199] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TaxBasisTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n1327 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1327, 30) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-199", Flag: "warning", Message: "[CII-SR-199] - TaxBasisTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-200] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TaxTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n1328 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1328, 34) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-200", Flag: "warning", Message: "[CII-SR-200] - TaxTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-201] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:GrandTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n1329 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1329, 31) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-201", Flag: "warning", Message: "[CII-SR-201] - GrandTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-202] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:InformationAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n1330 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1330, 224) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-202", Flag: "warning", Message: "[CII-SR-202] - InformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-203] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TotalAllowanceChargeAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n1331 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1331, 225) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-203", Flag: "warning", Message: "[CII-SR-203] - TotalAllowanceChargeAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-204] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:TotalRetailValueInformationAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n1332 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1332, 226) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-204", Flag: "warning", Message: "[CII-SR-204] - TotalRetailValueInformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-205] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:GrossLineTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n1333 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1333, 227) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-205", Flag: "warning", Message: "[CII-SR-205] - GrossLineTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-206] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:NetLineTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n1334 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1334, 228) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-206", Flag: "warning", Message: "[CII-SR-206] - NetLineTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-207] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:NetIncludingTaxesLineTotalAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n1335 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1335, 229) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-207", Flag: "warning", Message: "[CII-SR-207] - NetIncludingTaxesLineTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-208] not(ram:SpecifiedTradeSettlementLineMonetarySummation/ram:ProductWeightLossInformationAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n1336 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1336, 230) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-208", Flag: "warning", Message: "[CII-SR-208] - ProductWeightLossInformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-209] not(ram:SpecifiedFinancialAdjustment)
	if !(!rt.Exists(ix.Children(c0, 231))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-209", Flag: "warning", Message: "[CII-SR-209] - SpecifiedFinancialAdjustment should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-210] not(ram:InvoiceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 73))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-210", Flag: "warning", Message: "[CII-SR-210] - InvoiceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-212] not(ram:PayableSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 232))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-212", Flag: "warning", Message: "[CII-SR-212] - PayableSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-213] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:SetTriggerCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 233), func(n1337 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1337, 234) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-213", Flag: "warning", Message: "[CII-SR-213] - SetTriggerCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-214] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 233), func(n1338 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1338, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-214", Flag: "warning", Message: "[CII-SR-214] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-215] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:AmountTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 233), func(n1339 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1339, 235) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-215", Flag: "warning", Message: "[CII-SR-215] - AmountTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-216] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:Name)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 233), func(n1340 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1340, 50) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-216", Flag: "warning", Message: "[CII-SR-216] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-217] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:CostReferenceDimensionPattern)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 233), func(n1341 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1341, 236) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-217", Flag: "warning", Message: "[CII-SR-217] - CostReferenceDimensionPattern should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-218] not(ram:PurchaseSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 237))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-218", Flag: "warning", Message: "[CII-SR-218] - PurchaseSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-219] not(ram:SalesSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 238))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-219", Flag: "warning", Message: "[CII-SR-219] - SalesSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-220] not(ram:SpecifiedTradeSettlementFinancialCard)
	if !(!rt.Exists(ix.Children(c0, 239))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-220", Flag: "warning", Message: "[CII-SR-220] - SpecifiedTradeSettlementFinancialCard should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-454] count(ram:ApplicableTradeTax) = 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 54)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-454", Flag: "warning", Message: "[CII-SR-454] - Only one ApplicableTradeTax should be present", Location: d.Location(c0)})
	}
	// [CII-SR-474] count(ram:AdditionalReferencedDocument[normalize-space(ram:TypeCode) = '130']) <= 1
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 3), func(p1342 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p1342, 9))), "130", rt.Eq)
	})), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-474", Flag: "warning", Message: "[CII-SR-474] - An invoice line shall not contain more than one AdditionalReferencedDocument with TypeCode 130.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement
func m73(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 48) && func() bool {
		p1343, ok := d.Parent(node)
		return ok && ((ix.Code(p1343) == 13) && func() bool {
			p1344, ok := d.Parent(p1343)
			return ok && ((ix.Code(p1344) == 14) && func() bool { p1345, ok := d.Parent(p1344); return ok && (p1345 == 0) }())
		}())
	}())
}

func r73(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-442] not(ram:Reference)
	if !(!rt.Exists(ix.Children(c0, 240))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-442", Flag: "warning", Message: "[CII-SR-442] - Reference should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-222] not(ram:SellerTradeParty/ram:RoleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 49), func(n1346 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1346, 241) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-222", Flag: "warning", Message: "[CII-SR-222] - RoleCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-223] not(ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:LegalClassificationCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1347 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1347, 72) }), func(n1348 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1348, 242) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-223", Flag: "warning", Message: "[CII-SR-223] - LegalClassificationCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-224] not(ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1349 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1349, 72) }), func(n1350 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1350, 50) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-224", Flag: "warning", Message: "[CII-SR-224] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-225] not(ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:PostalTradeAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1351 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1351, 72) }), func(n1352 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1352, 16) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-225", Flag: "warning", Message: "[CII-SR-225] - PostalTradeAddress should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-226] not(ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:AuthorizedLegalRegistration)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1353 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1353, 72) }), func(n1354 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1354, 243) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-226", Flag: "warning", Message: "[CII-SR-226] - RoleCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-227] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1355 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1355, 244) }), func(n1356 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1356, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-227", Flag: "warning", Message: "[CII-SR-227] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-228] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1357 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1357, 244) }), func(n1358 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1358, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-228", Flag: "warning", Message: "[CII-SR-228] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-229] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:JobTitle)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1359 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1359, 244) }), func(n1360 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1360, 245) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-229", Flag: "warning", Message: "[CII-SR-229] - JobTitle should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-230] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:Responsibility)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1361 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1361, 244) }), func(n1362 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1362, 246) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-230", Flag: "warning", Message: "[CII-SR-230] - Responsibility should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-231] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:PersonID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1363 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1363, 244) }), func(n1364 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1364, 247) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-231", Flag: "warning", Message: "[CII-SR-231] - PersonID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-232] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:TelephoneUniversalCommunication/ram:URIID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1365 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1365, 244) }), func(n1366 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1366, 248) }), func(n1367 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1367, 53) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-232", Flag: "warning", Message: "[CII-SR-232] - URIID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-233] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:TelephoneUniversalCommunication/ram:ChannelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1368 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1368, 244) }), func(n1369 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1369, 248) }), func(n1370 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1370, 249) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-233", Flag: "warning", Message: "[CII-SR-233] - ChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-234] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:DirectTelephoneUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1371 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1371, 244) }), func(n1372 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1372, 250) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-234", Flag: "warning", Message: "[CII-SR-234] - DirectTelephoneUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-235] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:MobileTelephoneUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1373 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1373, 244) }), func(n1374 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1374, 251) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-235", Flag: "warning", Message: "[CII-SR-235] - MobileTelephoneUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-236] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:FaxUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1375 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1375, 244) }), func(n1376 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1376, 252) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-236", Flag: "warning", Message: "[CII-SR-236] - FaxUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-237] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:EmailURIUniversalCommunication/ram:ChannelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1377 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1377, 244) }), func(n1378 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1378, 253) }), func(n1379 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1379, 249) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-237", Flag: "warning", Message: "[CII-SR-237] - ChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-238] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:EmailURIUniversalCommunication/ram:CompleteNumber)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1380 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1380, 244) }), func(n1381 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1381, 253) }), func(n1382 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1382, 254) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-238", Flag: "warning", Message: "[CII-SR-238] - CompleteNumber should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-239] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:TelexUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1383 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1383, 244) }), func(n1384 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1384, 255) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-239", Flag: "warning", Message: "[CII-SR-239] - TelexUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-240] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:VOIPUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1385 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1385, 244) }), func(n1386 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1386, 256) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-240", Flag: "warning", Message: "[CII-SR-240] - VOIPUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-241] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:InstantMessagingUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1387 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1387, 244) }), func(n1388 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1388, 257) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-241", Flag: "warning", Message: "[CII-SR-241] - InstantMessagingUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-242] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:SpecifiedNote)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1389 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1389, 244) }), func(n1390 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1390, 258) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-242", Flag: "warning", Message: "[CII-SR-242] - SpecifiedNote should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-243] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:SpecifiedContactPerson)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1391 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1391, 244) }), func(n1392 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1392, 259) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-243", Flag: "warning", Message: "[CII-SR-243] - SpecifiedContactPerson should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-244] not(ram:SellerTradeParty/ram:URIUniversalCommunication/ram:ChannelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1393 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1393, 52) }), func(n1394 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1394, 249) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-244", Flag: "warning", Message: "[CII-SR-244] - ChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-245] not(ram:SellerTradeParty/ram:URIUniversalCommunication/ram:CompleteNumber)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1395 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1395, 52) }), func(n1396 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1396, 254) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-245", Flag: "warning", Message: "[CII-SR-245] - CompleteNumber should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-246] not(ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:AssociatedRegisteredTax)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1397 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1397, 74) }), func(n1398 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1398, 260) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-246", Flag: "warning", Message: "[CII-SR-246] - AssociatedRegisteredTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-247] not(ram:SellerTradeParty/ram:EndPointURIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 49), func(n1399 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1399, 261) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-247", Flag: "warning", Message: "[CII-SR-247] - EndPointURIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-248] not(ram:SellerTradeParty/ram:LogoAssociatedSpecifiedBinaryFile)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 49), func(n1400 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1400, 262) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-248", Flag: "warning", Message: "[CII-SR-248] - LogoAssociatedSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-249] not(ram:BuyerTradeParty/ram:RoleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n1401 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1401, 241) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-249", Flag: "warning", Message: "[CII-SR-249] - RoleCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-250] not(ram:BuyerTradeParty/ram:Description)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n1402 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1402, 69) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-250", Flag: "warning", Message: "[CII-SR-250] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-251] not(ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:LegalClassificationCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1403 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1403, 72) }), func(n1404 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1404, 242) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-251", Flag: "warning", Message: "[CII-SR-251] - LegalClassificationCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-252] not(ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1405 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1405, 72) }), func(n1406 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1406, 50) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-252", Flag: "warning", Message: "[CII-SR-252] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-254] not(ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:PostalTradeAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1407 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1407, 72) }), func(n1408 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1408, 16) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-254", Flag: "warning", Message: "[CII-SR-254] - PostalTradeAddress should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-255] not(ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:AuthorizedLegalRegistration)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1409 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1409, 72) }), func(n1410 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1410, 243) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-255", Flag: "warning", Message: "[CII-SR-255] - AuthorizedLegalRegistration should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-256] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1411 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1411, 244) }), func(n1412 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1412, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-256", Flag: "warning", Message: "[CII-SR-256] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-257] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1413 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1413, 244) }), func(n1414 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1414, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-257", Flag: "warning", Message: "[CII-SR-257] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-258] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:JobTitle)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1415 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1415, 244) }), func(n1416 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1416, 245) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-258", Flag: "warning", Message: "[CII-SR-258] - JobTitle should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-259] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:Responsibility)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1417 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1417, 244) }), func(n1418 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1418, 246) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-259", Flag: "warning", Message: "[CII-SR-259] - Responsibility should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-260] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:PersonID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1419 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1419, 244) }), func(n1420 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1420, 247) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-260", Flag: "warning", Message: "[CII-SR-260] - PersonID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-261] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:TelephoneUniversalCommunication/ram:URIID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1421 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1421, 244) }), func(n1422 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1422, 248) }), func(n1423 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1423, 53) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-261", Flag: "warning", Message: "[CII-SR-261] - URIID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-262] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:TelephoneUniversalCommunication/ram:ChannelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1424 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1424, 244) }), func(n1425 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1425, 248) }), func(n1426 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1426, 249) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-262", Flag: "warning", Message: "[CII-SR-262] - ChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-263] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:DirectTelephoneUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1427 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1427, 244) }), func(n1428 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1428, 250) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-263", Flag: "warning", Message: "[CII-SR-263] - DirectTelephoneUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-264] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:MobileTelephoneUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1429 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1429, 244) }), func(n1430 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1430, 251) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-264", Flag: "warning", Message: "[CII-SR-264] - MobileTelephoneUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-265] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:FaxUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1431 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1431, 244) }), func(n1432 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1432, 252) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-265", Flag: "warning", Message: "[CII-SR-265] - FaxUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-266] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:EmailURIUniversalCommunication/ram:ChannelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1433 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1433, 244) }), func(n1434 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1434, 253) }), func(n1435 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1435, 249) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-266", Flag: "warning", Message: "[CII-SR-266] - ChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-267] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:EmailURIUniversalCommunication/ram:CompleteNumber)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1436 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1436, 244) }), func(n1437 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1437, 253) }), func(n1438 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1438, 254) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-267", Flag: "warning", Message: "[CII-SR-267] - CompleteNumber should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-268] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:TelexUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1439 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1439, 244) }), func(n1440 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1440, 255) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-268", Flag: "warning", Message: "[CII-SR-268] - TelexUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-269] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:VOIPUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1441 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1441, 244) }), func(n1442 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1442, 256) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-269", Flag: "warning", Message: "[CII-SR-269] - VOIPUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-270] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:InstantMessagingUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1443 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1443, 244) }), func(n1444 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1444, 257) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-270", Flag: "warning", Message: "[CII-SR-270] - InstantMessagingUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-271] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:SpecifiedNote)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1445 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1445, 244) }), func(n1446 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1446, 258) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-271", Flag: "warning", Message: "[CII-SR-271] - SpecifiedNote should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-272] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:SpecifiedContactPerson)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1447 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1447, 244) }), func(n1448 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1448, 259) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-272", Flag: "warning", Message: "[CII-SR-272] - SpecifiedContactPerson should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-273] not(ram:BuyerTradeParty/ram:URIUniversalCommunication/ram:ChannelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1449 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1449, 52) }), func(n1450 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1450, 249) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-273", Flag: "warning", Message: "[CII-SR-273] - ChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-274] not(ram:BuyerTradeParty/ram:URIUniversalCommunication/ram:CompleteNumber)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1451 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1451, 52) }), func(n1452 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1452, 254) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-274", Flag: "warning", Message: "[CII-SR-274] - CompleteNumber should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-275] not(ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:AssociatedRegisteredTax)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1453 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1453, 74) }), func(n1454 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1454, 260) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-275", Flag: "warning", Message: "[CII-SR-275] - AssociatedRegisteredTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-276] not(ram:BuyerTradeParty/ram:EndPointURIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n1455 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1455, 261) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-276", Flag: "warning", Message: "[CII-SR-276] - EndPointURIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-277] not(ram:BuyerTradeParty/ram:LogoAssociatedSpecifiedBinaryFile)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n1456 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1456, 262) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-277", Flag: "warning", Message: "[CII-SR-277] - LogoAssociatedSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-278] not(ram:SalesAgentTradeParty)
	if !(!rt.Exists(ix.Children(c0, 263))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-278", Flag: "warning", Message: "[CII-SR-278] - SalesAgentTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-279] not(ram:BuyerRequisitionerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 165))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-279", Flag: "warning", Message: "[CII-SR-279] - BuyerRequisitionerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-280] not(ram:BuyerAssignedAccountantTradeParty)
	if !(!rt.Exists(ix.Children(c0, 264))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-280", Flag: "warning", Message: "[CII-SR-280] - BuyerAssignedAccountantTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-281] not(ram:SellerAssignedAccountantTradeParty)
	if !(!rt.Exists(ix.Children(c0, 265))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-281", Flag: "warning", Message: "[CII-SR-281] - SellerAssignedAccountantTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-282] not(ram:SellerTaxRepresentativeTradeParty/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1457 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1457, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-282", Flag: "warning", Message: "[CII-SR-282] - BuyerTaxRepresentativeTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-283] not(ram:SellerTaxRepresentativeTradeParty/ram:GlobalID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1458 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1458, 64) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-283", Flag: "warning", Message: "[CII-SR-283] - GlobalID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-284] not(ram:SellerTaxRepresentativeTradeParty/ram:RoleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1459 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1459, 241) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-284", Flag: "warning", Message: "[CII-SR-284] - RoleCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-285] not(ram:SellerTaxRepresentativeTradeParty/ram:Description)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1460 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1460, 69) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-285", Flag: "warning", Message: "[CII-SR-285] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-286] not(ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedLegalOrganization)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1461 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1461, 72) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-286", Flag: "warning", Message: "[CII-SR-286] - SpecifiedLegalOrganization should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-287] not(ram:SellerTaxRepresentativeTradeParty/ram:DefinedTradeContact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1462 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1462, 244) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-287", Flag: "warning", Message: "[CII-SR-287] - DefinedTradeContact should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-288] not(ram:SellerTaxRepresentativeTradeParty/ram:URIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1463 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1463, 52) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-288", Flag: "warning", Message: "[CII-SR-288] - URIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-289] not(ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:AssociatedRegisteredTax)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1464 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1464, 74) }), func(n1465 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1465, 260) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-289", Flag: "warning", Message: "[CII-SR-289] - AssociatedRegisteredTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-290] not(ram:SellerTaxRepresentativeTradeParty/ram:EndPointURIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1466 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1466, 261) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-290", Flag: "warning", Message: "[CII-SR-290] - EndPointURIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-291] not(ram:SellerTaxRepresentativeTradeParty/ram:LogoAssociatedSpecifiedBinaryFile)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1467 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1467, 262) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-291", Flag: "warning", Message: "[CII-SR-291] - LogoAssociatedSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-292] not(ram:ProductEndUserTradeParty)
	if !(!rt.Exists(ix.Children(c0, 266))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-292", Flag: "warning", Message: "[CII-SR-292] - ProductEndUserTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-293] not(ram:ApplicableTradeDeliveryTerms)
	if !(!rt.Exists(ix.Children(c0, 166))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-293", Flag: "warning", Message: "[CII-SR-293] - ApplicableTradeDeliveryTerms should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-294] not(ram:SellerOrderReferencedDocument/ram:LineID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 167), func(n1468 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1468, 56) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-294", Flag: "warning", Message: "[CII-SR-294] - LineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-295] not(ram:BuyerOrderReferencedDocument/ram:LineID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 168), func(n1469 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1469, 56) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-295", Flag: "warning", Message: "[CII-SR-295] - LineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-296] not(ram:QuotationReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 169))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-296", Flag: "warning", Message: "[CII-SR-296] - QuotationReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-297] not(ram:OrderResponseReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 267))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-297", Flag: "warning", Message: "[CII-SR-297] - OrderResponseReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-298] not(ram:ContractReferencedDocument/ram:LineID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 170), func(n1470 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1470, 56) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-298", Flag: "warning", Message: "[CII-SR-298] - LineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-299] not(ram:DemandForecastReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 171))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-299", Flag: "warning", Message: "[CII-SR-299] - DemandForecastReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-300] not(ram:SupplyInstructionReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 268))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-300", Flag: "warning", Message: "[CII-SR-300] - SupplyInstructionReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-301] not(ram:PromotionalDealReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 172))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-301", Flag: "warning", Message: "[CII-SR-301] - PromotionalDealReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-302] not(ram:PriceListReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 269))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-302", Flag: "warning", Message: "[CII-SR-302] - PriceListReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-303] not(ram:AdditionalReferencedDocument/ram:LineID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 3), func(n1471 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1471, 56) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-303", Flag: "warning", Message: "[CII-SR-303] - LineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-304] not(ram:RequisitionerReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 189))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-304", Flag: "warning", Message: "[CII-SR-304] - RequisitionerReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-305] not(ram:BuyerAgentTradeParty)
	if !(!rt.Exists(ix.Children(c0, 270))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-305", Flag: "warning", Message: "[CII-SR-305] - BuyerAgentTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-306] not(ram:PurchaseConditionsReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 271))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-306", Flag: "warning", Message: "[CII-SR-306] - PurchaseConditionsReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-307] not(ram:SpecifiedProcuringProject/ram:Description)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 272), func(n1472 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1472, 69) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-307", Flag: "warning", Message: "[CII-SR-307] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-448] not(ram:UltimateCustomerOrderReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 193))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-448", Flag: "warning", Message: "[CII-SR-448] - UltimateCustomerOrderReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-450] (not(ram:BuyerTradeParty/ram:ID) and ram:BuyerTradeParty/ram:GlobalID) or (ram:BuyerTradeParty/ram:ID and not(ram:BuyerTradeParty/ram:GlobalID)) or (not(ram:BuyerTradeParty/ram:ID) and not(ram:BuyerTradeParty/ram:GlobalID))
	if !(((!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n1473 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1473, 6) })) && rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n1474 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1474, 64) }))) || (rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n1475 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1475, 6) })) && !rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n1476 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1476, 64) })))) || (!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n1477 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1477, 6) })) && !rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n1478 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1478, 64) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-450", Flag: "warning", Message: "[CII-SR-450] - Only one buyer identifier should be present (either the ID or the Global ID)", Location: d.Location(c0)})
	}
	// [CII-SR-455] ( count(ram:SellerTradeParty/ram:DefinedTradeContact)  <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 49), func(n1479 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1479, 244) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-455", Flag: "fatal", Message: "[CII-SR-455] - DefinedTradeContact of SellerTradeParty shall exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-456] ( count(ram:BuyerTradeParty/ram:DefinedTradeContact)  <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 51), func(n1480 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1480, 244) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-456", Flag: "fatal", Message: "[CII-SR-456] - DefinedTradeContact of BuyerTradeParty shall exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-457] ( count(ram:AdditionalReferencedDocument[ram:TypeCode='50'])  <= 1)
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 3), func(p1481 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p1481, 9)), "50", rt.Eq) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-457", Flag: "warning", Message: "[CII-SR-457] - IssuerAssignedID with TypeCode 50 should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-458] ( count(ram:AdditionalReferencedDocument[ram:TypeCode='130'])  <= 1)
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 3), func(p1482 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p1482, 9)), "130", rt.Eq) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-458", Flag: "warning", Message: "[CII-SR-458] - IssuerAssignedID with TypeCode 130 should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-459] count(ram:SellerTradeParty/ram:URIUniversalCommunication) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 49), func(n1483 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1483, 52) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-459", Flag: "fatal", Message: "[CII-SR-459] - SellerTradeParty URIUniversalCommunication should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-460] count(ram:BuyerTradeParty/ram:URIUniversalCommunication) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 51), func(n1484 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1484, 52) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-460", Flag: "fatal", Message: "[CII-SR-460] - BuyerTradeParty URIUniversalCommunication should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-465] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:PersonName and ram:SellerTradeParty/ram:DefinedTradeContact/ram:DepartmentName)
	if !(!(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1485 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1485, 244) }), func(n1486 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1486, 273) })) && rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 49), func(n1487 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1487, 244) }), func(n1488 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1488, 274) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-465", Flag: "warning", Message: "[CII-SR-465] - Only one BT-41 element is allowed on an invoice.", Location: d.Location(c0)})
	}
	// [CII-SR-466] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:PersonName and ram:BuyerTradeParty/ram:DefinedTradeContact/ram:DepartmentName)
	if !(!(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1489 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1489, 244) }), func(n1490 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1490, 273) })) && rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n1491 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1491, 244) }), func(n1492 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1492, 274) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-466", Flag: "warning", Message: "[CII-SR-466] - Only one BT-56 element is allowed on an invoice.", Location: d.Location(c0)})
	}
	// [CII-SR-475] count(ram:AdditionalReferencedDocument[normalize-space(ram:TypeCode) = '916']/ram:Name) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.Filter(ix.Children(c0, 3), func(p1493 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p1493, 9))), "916", rt.Eq)
	}), func(n1494 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1494, 50) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-475", Flag: "warning", Message: "[CII-SR-475] - Only one AdditionalReferencedDocument Name BT-123 is allowed with TypeCode 916.", Location: d.Location(c0)})
	}
	// [CII-SR-476] count(ram:AdditionalReferencedDocument[normalize-space(ram:TypeCode) = '916']/ram:AttachmentBinaryObject) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.Filter(ix.Children(c0, 3), func(p1495 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p1495, 9))), "916", rt.Eq)
	}), func(n1496 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1496, 275) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-476", Flag: "warning", Message: "[CII-SR-476] - Only one AdditionalReferencedDocument AttachmentBinaryObject BT-125 is allowed with TypeCode 916.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery
func m74(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool {
		p1497, ok := d.Parent(node)
		return ok && ((ix.Code(p1497) == 13) && func() bool {
			p1498, ok := d.Parent(p1497)
			return ok && ((ix.Code(p1498) == 14) && func() bool { p1499, ok := d.Parent(p1498); return ok && (p1499 == 0) }())
		}())
	}())
}

func r74(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-308] not(ram:RelatedSupplyChainConsignment)
	if !(!rt.Exists(ix.Children(c0, 204))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-308", Flag: "warning", Message: "[CII-SR-308] - RelatedSupplyChainConsignment should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-309] not(ram:ShipToTradeParty/ram:RoleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1500 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1500, 241) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-309", Flag: "warning", Message: "[CII-SR-309] - RoleCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-310] not(ram:ShipToTradeParty/ram:Description)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1501 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1501, 69) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-310", Flag: "warning", Message: "[CII-SR-310] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-311] not(ram:ShipToTradeParty/ram:SpecifiedLegalOrganization)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1502 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1502, 72) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-311", Flag: "warning", Message: "[CII-SR-311] - SpecifiedLegalOrganization should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-312] not(ram:ShipToTradeParty/ram:DefinedTradeContact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1503 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1503, 244) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-312", Flag: "warning", Message: "[CII-SR-312] - DefinedTradeContact should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-313] not(ram:ShipToTradeParty/ram:URIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1504 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1504, 52) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-313", Flag: "warning", Message: "[CII-SR-313] - URIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-314] not(ram:ShipToTradeParty/ram:SpecifiedTaxRegistration)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1505 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1505, 74) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-314", Flag: "warning", Message: "[CII-SR-314] - SpecifiedTaxRegistration should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-315] not(ram:ShipToTradeParty/ram:EndPointURIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1506 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1506, 261) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-315", Flag: "warning", Message: "[CII-SR-315] - EndPointURIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-316] not(ram:ShipToTradeParty/ram:LogoAssociatedSpecifiedBinaryFile)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1507 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1507, 262) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-316", Flag: "warning", Message: "[CII-SR-316] - LogoAssociatedSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-317] not(ram:UltimateShipToTradeParty)
	if !(!rt.Exists(ix.Children(c0, 205))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-317", Flag: "warning", Message: "[CII-SR-317] - UltimateShipToTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-318] not(ram:ShipFromTradeParty)
	if !(!rt.Exists(ix.Children(c0, 206))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-318", Flag: "warning", Message: "[CII-SR-318] - ShipFromTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-319] not(ram:ActualDespatchSupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 207))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-319", Flag: "warning", Message: "[CII-SR-319] - ActualDespatchSupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-320] not(ram:ActualPickUpSupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 208))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-320", Flag: "warning", Message: "[CII-SR-320] - ActualPickUpSupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-321] not(ram:ActualDeliverySupplyChainEvent/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n1508 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1508, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-321", Flag: "warning", Message: "[CII-SR-321] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-322] not(ram:ActualDeliverySupplyChainEvent/ram:OccurrenceDateTime/udt:DateTime)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 80), func(n1509 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1509, 81) }), func(n1510 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1510, 93) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-322", Flag: "warning", Message: "[CII-SR-322] - DateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-323] not(ram:ActualDeliverySupplyChainEvent/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n1511 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1511, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-323", Flag: "warning", Message: "[CII-SR-323] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-324] not(ram:ActualDeliverySupplyChainEvent/ram:Description)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n1512 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1512, 69) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-324", Flag: "warning", Message: "[CII-SR-324] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-325] not(ram:ActualDeliverySupplyChainEvent/ram:DescriptionBinaryObject)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n1513 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1513, 276) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-325", Flag: "warning", Message: "[CII-SR-325] - DescriptionBinaryObject should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-326] not(ram:ActualDeliverySupplyChainEvent/ram:UnitQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n1514 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1514, 277) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-326", Flag: "warning", Message: "[CII-SR-326] - UnitQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-327] not(ram:ActualDeliverySupplyChainEvent/ram:LatestOccurrenceDateTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n1515 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1515, 278) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-327", Flag: "warning", Message: "[CII-SR-327] - LatestOccurrenceDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-328] not(ram:ActualDeliverySupplyChainEvent/ram:EarliestOccurrenceDateTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n1516 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1516, 279) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-328", Flag: "warning", Message: "[CII-SR-328] - EarliestOccurrenceDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-329] not(ram:ActualDeliverySupplyChainEvent/ram:OccurrenceSpecifiedPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n1517 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1517, 280) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-329", Flag: "warning", Message: "[CII-SR-329] - OccurrenceSpecifiedPeriod should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-330] not(ram:ActualDeliverySupplyChainEvent/ram:OccurrenceLogisticsLocation)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 80), func(n1518 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1518, 281) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-330", Flag: "warning", Message: "[CII-SR-330] - OccurrenceLogisticsLocation should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-331] not(ram:ActualReceiptSupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 210))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-331", Flag: "warning", Message: "[CII-SR-331] - ActualReceiptSupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-332] not(ram:AdditionalReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 3))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-332", Flag: "warning", Message: "[CII-SR-332] - AdditionalReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-333] not(ram:DespatchAdviceReferencedDocument/ram:LineID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 211), func(n1519 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1519, 56) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-333", Flag: "warning", Message: "[CII-SR-333] - LineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-334] not(ram:DespatchAdviceReferencedDocument/ram:LineID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 211), func(n1520 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1520, 56) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-334", Flag: "warning", Message: "[CII-SR-334] - LineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-335] not(ram:DeliveryNoteReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 213))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-335", Flag: "warning", Message: "[CII-SR-335] - DeliveryNoteReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-336] not(ram:ConsumptionReportReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 214))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-336", Flag: "warning", Message: "[CII-SR-336] - ConsumptionReportReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-337] not(ram:PreviousDeliverySupplyChainEvent)
	if !(!rt.Exists(ix.Children(c0, 282))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-337", Flag: "warning", Message: "[CII-SR-337] - PreviousDeliverySupplyChainEvent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-338] not(ram:PackingListReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 215))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-338", Flag: "warning", Message: "[CII-SR-338] - PackingListReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-449] (not(ram:ShipToTradeParty/ram:ID) and ram:ShipToTradeParty/ram:GlobalID) or (ram:ShipToTradeParty/ram:ID and not(ram:ShipToTradeParty/ram:GlobalID)) or (not(ram:ShipToTradeParty/ram:ID) and not(ram:ShipToTradeParty/ram:GlobalID))
	if !(((!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1521 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1521, 6) })) && rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1522 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1522, 64) }))) || (rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1523 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1523, 6) })) && !rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1524 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1524, 64) })))) || (!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1525 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1525, 6) })) && !rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n1526 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1526, 64) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-449", Flag: "warning", Message: "[CII-SR-449] - Only one delivery to location identifier should be present (either the ID or the Global ID)", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement
func m75(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 21) && func() bool {
		p1527, ok := d.Parent(node)
		return ok && ((ix.Code(p1527) == 13) && func() bool {
			p1528, ok := d.Parent(p1527)
			return ok && ((ix.Code(p1528) == 14) && func() bool { p1529, ok := d.Parent(p1528); return ok && (p1529 == 0) }())
		}())
	}())
}

func r75(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-339] not(ram:DuePayableAmount)
	if !(!rt.Exists(ix.Children(c0, 32))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-339", Flag: "warning", Message: "[CII-SR-339] - DuePayableAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-340] not(ram:CreditorReferenceTypeCode)
	if !(!rt.Exists(ix.Children(c0, 283))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-340", Flag: "warning", Message: "[CII-SR-340] - CreditorReferenceTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-341] not(ram:CreditorReferenceType)
	if !(!rt.Exists(ix.Children(c0, 284))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-341", Flag: "warning", Message: "[CII-SR-341] - CreditorReferenceType should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-342] not(ram:CreditorReferenceIssuerID)
	if !(!rt.Exists(ix.Children(c0, 285))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-342", Flag: "warning", Message: "[CII-SR-342] - CreditorReferenceIssuerID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-344] not(ram:PaymentCurrencyCode)
	if !(!rt.Exists(ix.Children(c0, 286))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-344", Flag: "warning", Message: "[CII-SR-344] - PaymentCurrencyCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-345] not(ram:InvoiceIssuerReference)
	if !(!rt.Exists(ix.Children(c0, 217))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-345", Flag: "warning", Message: "[CII-SR-345] - InvoiceIssuerReference should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-346] not(ram:InvoiceDateTime)
	if !(!rt.Exists(ix.Children(c0, 287))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-346", Flag: "warning", Message: "[CII-SR-346] - InvoiceDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-347] not(ram:NextInvoiceDateTime)
	if !(!rt.Exists(ix.Children(c0, 288))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-347", Flag: "warning", Message: "[CII-SR-347] - NextInvoiceDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-348] not(ram:CreditReasonCode)
	if !(!rt.Exists(ix.Children(c0, 289))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-348", Flag: "warning", Message: "[CII-SR-348] - CreditReasonCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-349] not(ram:CreditReason)
	if !(!rt.Exists(ix.Children(c0, 290))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-349", Flag: "warning", Message: "[CII-SR-349] - CreditReason should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-350] not(ram:InvoicerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 291))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-350", Flag: "warning", Message: "[CII-SR-350] - InvoicerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-351] not(ram:InvoiceeTradeParty)
	if !(!rt.Exists(ix.Children(c0, 292))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-351", Flag: "warning", Message: "[CII-SR-351] - InvoiceeTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-352] not(ram:PayeeTradeParty/ram:RoleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1530 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1530, 241) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-352", Flag: "warning", Message: "[CII-SR-352] - RoleCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-353] not(ram:PayeeTradeParty/ram:Description)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1531 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1531, 69) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-353", Flag: "warning", Message: "[CII-SR-353] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-354] not(ram:PayeeTradeParty/ram:SpecifiedLegalOrganization/ram:LegalClassificationCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 71), func(n1532 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1532, 72) }), func(n1533 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1533, 242) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-354", Flag: "warning", Message: "[CII-SR-354] - LegalClassificationCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-355] not(ram:PayeeTradeParty/ram:SpecifiedLegalOrganization/ram:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 71), func(n1534 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1534, 72) }), func(n1535 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1535, 50) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-355", Flag: "warning", Message: "[CII-SR-355] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-356] not(ram:PayeeTradeParty/ram:SpecifiedLegalOrganization/ram:TradingBusinessName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 71), func(n1536 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1536, 72) }), func(n1537 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1537, 293) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-356", Flag: "warning", Message: "[CII-SR-356] - TradingBusinessName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-357] not(ram:PayeeTradeParty/ram:SpecifiedLegalOrganization/ram:PostalTradeAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 71), func(n1538 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1538, 72) }), func(n1539 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1539, 16) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-357", Flag: "warning", Message: "[CII-SR-357] - PostalTradeAddress should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-358] not(ram:PayeeTradeParty/ram:SpecifiedLegalOrganization/ram:AuthorizedLegalRegistration)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 71), func(n1540 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1540, 72) }), func(n1541 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1541, 243) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-358", Flag: "warning", Message: "[CII-SR-358] - AuthorizedLegalRegistration should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-359] not(ram:PayeeTradeParty/ram:DefinedTradeContact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1542 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1542, 244) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-359", Flag: "warning", Message: "[CII-SR-359] - DefinedTradeContact should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-360] not(ram:PayeeTradeParty/ram:PostalTradeAddress)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1543 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1543, 16) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-360", Flag: "warning", Message: "[CII-SR-360] - PostalTradeAddress should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-361] not(ram:PayeeTradeParty/ram:URIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1544 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1544, 52) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-361", Flag: "warning", Message: "[CII-SR-361] - URIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-362] not(ram:PayeeTradeParty/ram:SpecifiedTaxRegistration)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1545 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1545, 74) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-362", Flag: "warning", Message: "[CII-SR-362] - SpecifiedTaxRegistration should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-363] not(ram:PayeeTradeParty/ram:EndPointURIUniversalCommunication)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1546 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1546, 261) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-363", Flag: "warning", Message: "[CII-SR-363] - EndPointURIUniversalCommunication should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-364] not(ram:PayeeTradeParty/ram:LogoAssociatedSpecifiedBinaryFile)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1547 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1547, 262) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-364", Flag: "warning", Message: "[CII-SR-364] - LogoAssociatedSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-451] (not(ram:PayeeTradeParty/ram:ID) and ram:PayeeTradeParty/ram:GlobalID) or (ram:PayeeTradeParty/ram:ID and not(ram:PayeeTradeParty/ram:GlobalID)) or (not(ram:PayeeTradeParty/ram:ID) and not(ram:PayeeTradeParty/ram:GlobalID))
	if !(((!rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1548 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1548, 6) })) && rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1549 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1549, 64) }))) || (rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1550 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1550, 6) })) && !rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1551 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1551, 64) })))) || (!rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1552 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1552, 6) })) && !rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n1553 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1553, 64) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-451", Flag: "warning", Message: "[CII-SR-451] - Only one payee identifier should be present (either the ID or the Global ID)", Location: d.Location(c0)})
	}
	// [CII-SR-365] not(ram:PayerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 294))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-365", Flag: "warning", Message: "[CII-SR-365] - PayerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-366] not(ram:TaxApplicableTradeCurrencyExchange)
	if !(!rt.Exists(ix.Children(c0, 295))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-366", Flag: "warning", Message: "[CII-SR-366] - TaxApplicableTradeCurrencyExchange should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-367] not(ram:InvoiceApplicableTradeCurrencyExchange)
	if !(!rt.Exists(ix.Children(c0, 296))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-367", Flag: "warning", Message: "[CII-SR-367] - InvoiceApplicableTradeCurrencyExchange should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-368] not(ram:PaymentApplicableTradeCurrencyExchange)
	if !(!rt.Exists(ix.Children(c0, 297))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-368", Flag: "warning", Message: "[CII-SR-368] - PaymentApplicableTradeCurrencyExchange should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-369] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PaymentChannelCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 8), func(n1554 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1554, 298) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-369", Flag: "warning", Message: "[CII-SR-369] - PaymentChannelCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-370] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:GuaranteeMethodCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 8), func(n1555 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1555, 299) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-370", Flag: "warning", Message: "[CII-SR-370] - GuaranteeMethodCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-371] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PaymentMethodCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 8), func(n1556 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1556, 300) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-371", Flag: "warning", Message: "[CII-SR-371] - PaymentMethodCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-443] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 8), func(n1557 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1557, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-443", Flag: "warning", Message: "[CII-SR-443] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-372] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:MicrochipIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1558 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1558, 5) }), func(n1559 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1559, 301) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-372", Flag: "warning", Message: "[CII-SR-372] - MicrochipIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-373] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1560 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1560, 5) }), func(n1561 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1561, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-373", Flag: "warning", Message: "[CII-SR-373] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-375] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:ExpiryDate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1562 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1562, 5) }), func(n1563 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1563, 302) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-375", Flag: "warning", Message: "[CII-SR-375] - ExpiryDate should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-376] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:VerificationNumeric)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1564 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1564, 5) }), func(n1565 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1565, 303) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-376", Flag: "warning", Message: "[CII-SR-376] - VerificationNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-377] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:ValidFromDateTime)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1566 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1566, 5) }), func(n1567 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1567, 304) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-377", Flag: "warning", Message: "[CII-SR-377] - ValidFromDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-378] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:CreditLimitAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1568 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1568, 5) }), func(n1569 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1569, 305) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-378", Flag: "warning", Message: "[CII-SR-378] - CreditLimitAmountshould not be present", Location: d.Location(c0)})
	}
	// [CII-SR-379] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:CreditAvailableAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1570 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1570, 5) }), func(n1571 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1571, 306) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-379", Flag: "warning", Message: "[CII-SR-379] - CreditAvailableAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-380] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:InterestRatePercent)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1572 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1572, 5) }), func(n1573 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1573, 307) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-380", Flag: "warning", Message: "[CII-SR-380] - InterestRatePercent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-381] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:ApplicableTradeSettlementFinancialCard/ram:Description)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1574 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1574, 5) }), func(n1575 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1575, 69) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-381", Flag: "warning", Message: "[CII-SR-381] - Description should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-382] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PayerPartyDebtorFinancialAccount/ram:AccountName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1576 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1576, 308) }), func(n1577 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1577, 309) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-382", Flag: "warning", Message: "[CII-SR-382] - AccountName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-444] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PayerPartyDebtorFinancialAccount/ram:ProprietaryID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1578 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1578, 308) }), func(n1579 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1579, 11) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-444", Flag: "warning", Message: "[CII-SR-444] - ProprietaryID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-384] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PayerSpecifiedDebtorFinancialInstitution/ram:ClearingSystemName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1580 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1580, 84) }), func(n1581 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1581, 310) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-384", Flag: "warning", Message: "[CII-SR-384] - ClearingSystemName should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-385] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PayerSpecifiedDebtorFinancialInstitution/ram:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1582 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1582, 84) }), func(n1583 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1583, 50) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-385", Flag: "warning", Message: "[CII-SR-385] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-386] not(ram:SpecifiedTradeSettlementPaymentMeans/ram:PayerSpecifiedDebtorFinancialInstitution/ram:LocationFinancialInstitutionAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 8), func(n1584 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1584, 84) }), func(n1585 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1585, 311) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-386", Flag: "warning", Message: "[CII-SR-386] - LocationFinancialInstitutionAddress should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-388] not(ram:SpecifiedTradeAllowanceCharge/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1586 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1586, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-388", Flag: "warning", Message: "[CII-SR-388] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-389] not(ram:SpecifiedTradeAllowanceCharge/ram:SequenceNumeric)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1587 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1587, 178) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-389", Flag: "warning", Message: "[CII-SR-389] - SequenceNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-390] not(ram:SpecifiedTradeAllowanceCharge/ram:BasisQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1588 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1588, 180) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-390", Flag: "warning", Message: "[CII-SR-390] - BasisQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-391] not(ram:SpecifiedTradeAllowanceCharge/ram:PrepaidIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1589 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1589, 181) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-391", Flag: "warning", Message: "[CII-SR-391] - PrepaidIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-392] not(ram:SpecifiedTradeAllowanceCharge/ram:UnitBasisAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1590 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1590, 182) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-392", Flag: "warning", Message: "[CII-SR-392] - UnitBasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-393] not(ram:SpecifiedTradeAllowanceCharge/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1591 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1591, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-393", Flag: "warning", Message: "[CII-SR-393] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-394] not(ram:SpecifiedTradeAllowanceCharge/ram:ActualTradeCurrencyExchange)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 20), func(n1592 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1592, 183) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-394", Flag: "warning", Message: "[CII-SR-394] - ActualTradeCurrencyExchange should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-395] not(ram:SubtotalCalculatedTradeTax)
	if !(!rt.Exists(ix.Children(c0, 221))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-395", Flag: "warning", Message: "[CII-SR-395] - SubtotalCalculatedTradeTax should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-396] not(ram:SpecifiedLogisticsServiceCharge)
	if !(!rt.Exists(ix.Children(c0, 222))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-396", Flag: "warning", Message: "[CII-SR-396] - SpecifiedLogisticsServiceCharge should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-397] not(ram:SpecifiedTradePaymentTerms/ram:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 223), func(n1593 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1593, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-397", Flag: "warning", Message: "[CII-SR-397] - ID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-398] not(ram:SpecifiedTradePaymentTerms/ram:FromEventCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 223), func(n1594 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1594, 312) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-398", Flag: "warning", Message: "[CII-SR-398] - FromEventCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-399] not(ram:SpecifiedTradePaymentTerms/ram:SettlementPeriodMeasure)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 223), func(n1595 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1595, 313) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-399", Flag: "warning", Message: "[CII-SR-399] - SettlementPeriodMeasure should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-400] not(ram:SpecifiedTradePaymentTerms/ram:DueDateDateTime/udt:DateTime)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 223), func(n1596 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1596, 314) }), func(n1597 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1597, 93) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-400", Flag: "warning", Message: "[CII-SR-400] - DateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-401] not(ram:SpecifiedTradePaymentTerms/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 223), func(n1598 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1598, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-401", Flag: "warning", Message: "[CII-SR-401] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-402] not(ram:SpecifiedTradePaymentTerms/ram:InstructionTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 223), func(n1599 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1599, 315) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-402", Flag: "warning", Message: "[CII-SR-402] - InstructionTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-404] not(ram:SpecifiedTradePaymentTerms/ram:PartialPaymentPercent)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 223), func(n1600 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1600, 316) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-404", Flag: "warning", Message: "[CII-SR-404] - PartialPaymentPercent should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-405] not(ram:SpecifiedTradePaymentTerms/ram:PaymentMeansID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 223), func(n1601 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1601, 317) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-405", Flag: "warning", Message: "[CII-SR-405] - PaymentMeansID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-406] not(ram:SpecifiedTradePaymentTerms/ram:PartialPaymentAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 223), func(n1602 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1602, 318) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-406", Flag: "warning", Message: "[CII-SR-406] - PartialPaymentAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-407] not(ram:SpecifiedTradePaymentTerms/ram:ApplicableTradePaymentPenaltyTerms)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 223), func(n1603 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1603, 319) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-407", Flag: "warning", Message: "[CII-SR-407] - ApplicableTradePaymentPenaltyTerms should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-408] not(ram:SpecifiedTradePaymentTerms/ram:ApplicableTradePaymentDiscountTerms)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 223), func(n1604 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1604, 320) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-408", Flag: "warning", Message: "[CII-SR-408] - ApplicableTradePaymentDiscountTerms should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-409] not(ram:SpecifiedTradePaymentTerms/ram:PayeeTradeParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 223), func(n1605 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1605, 71) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-409", Flag: "warning", Message: "[CII-SR-409] - PayeeTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-421] not(ram:SpecifiedFinancialAdjustment)
	if !(!rt.Exists(ix.Children(c0, 231))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-421", Flag: "warning", Message: "[CII-SR-421] - SpecifiedFinancialAdjustment should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-422] not(ram:InvoiceReferencedDocument/ram:LineID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 73), func(n1606 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1606, 56) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-422", Flag: "warning", Message: "[CII-SR-422] - LineID should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-423] not(ram:ProFormaInvoiceReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 321))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-423", Flag: "warning", Message: "[CII-SR-423] - ProFormaInvoiceReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-424] not(ram:LetterOfCreditReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 322))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-424", Flag: "warning", Message: "[CII-SR-424] - LetterOfCreditReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-425] not(ram:FactoringAgreementReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 323))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-425", Flag: "warning", Message: "[CII-SR-425] - FactoringAgreementReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-426] not(ram:FactoringListReferencedDocument)
	if !(!rt.Exists(ix.Children(c0, 324))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-426", Flag: "warning", Message: "[CII-SR-426] - FactoringListReferencedDocument should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-427] not(ram:PayableSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 232))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-427", Flag: "warning", Message: "[CII-SR-427] - PayableSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-428] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:SetTriggerCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 233), func(n1607 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1607, 234) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-428", Flag: "warning", Message: "[CII-SR-428] - SetTriggerCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-429] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:TypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 233), func(n1608 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1608, 9) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-429", Flag: "warning", Message: "[CII-SR-429] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-430] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:AmountTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 233), func(n1609 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1609, 235) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-430", Flag: "warning", Message: "[CII-SR-430] - AmountTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-431] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:Name)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 233), func(n1610 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1610, 50) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-431", Flag: "warning", Message: "[CII-SR-431] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-432] not(ram:ReceivableSpecifiedTradeAccountingAccount/ram:CostReferenceDimensionPattern)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 233), func(n1611 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1611, 236) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-432", Flag: "warning", Message: "[CII-SR-432] - CostReferenceDimensionPattern should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-433] not(ram:PurchaseSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 237))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-433", Flag: "warning", Message: "[CII-SR-433] - PurchaseSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-434] not(ram:SalesSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 238))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-434", Flag: "warning", Message: "[CII-SR-434] - SalesSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-435] not(ram:SpecifiedTradeSettlementFinancialCard)
	if !(!rt.Exists(ix.Children(c0, 239))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-435", Flag: "warning", Message: "[CII-SR-435] - SpecifiedTradeSettlementFinancialCard should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-436] not(ram:SpecifiedAdvancePayment)
	if !(!rt.Exists(ix.Children(c0, 325))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-436", Flag: "warning", Message: "[CII-SR-436] - SpecifiedAdvancePayment should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-437] not(ram:UltimatePayeeTradeParty)
	if !(!rt.Exists(ix.Children(c0, 326))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-437", Flag: "warning", Message: "[CII-SR-437] - UltimatePayeeTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-452] count(ram:SpecifiedTradePaymentTerms) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 223)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-452", Flag: "warning", Message: "[CII-SR-452] - Only one SpecifiedTradePaymentTerms should be present", Location: d.Location(c0)})
	}
	// [CII-SR-453] count(ram:SpecifiedTradePaymentTerms/ram:Description) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 223), func(n1612 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1612, 69) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-453", Flag: "warning", Message: "[CII-SR-453] - Only one SpecifiedTradePaymentTerms Description should be present", Location: d.Location(c0)})
	}
	// [CII-SR-461] count(ram:ApplicableTradeTax/ram:TaxPointDate) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 54), func(n1613 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1613, 82) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-461", Flag: "fatal", Message: "[CII-SR-461] - Only one TaxPointDate shall be present", Location: d.Location(c0)})
	}
	// [CII-SR-462] count(//ram:ApplicableTradeTax/ram:DueDateTypeCode) = 0 or count(distinct-values(//ram:ApplicableTradeTax/ram:DueDateTypeCode)) = 1
	if !(rt.CmpNum(rt.Count(g.h183()), rt.DecInt(0), rt.Eq) || rt.CmpNum(rt.Count(rt.Distinct(d.Strings(g.h184()))), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-462", Flag: "fatal", Message: "[CII-SR-462] - Only one DueDateTypeCode shall be present", Location: d.Location(c0)})
	}
	// [CII-SR-470] count(ram:SpecifiedTradeSettlementPaymentMeans[(normalize-space(ram:TypeCode) = '30' or normalize-space(ram:TypeCode) = '58') and not(ram:PayeePartyCreditorFinancialAccount/ram:IBANID or ram:PayeePartyCreditorFinancialAccount/ram:ProprietaryID)]) = 0
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 8), func(p1616 rt.Node) bool {
		return ((rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p1616, 9))), "30", rt.Eq) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p1616, 9))), "58", rt.Eq)) && !(rt.Exists(rt.FlatMap(ix.Children(p1616, 7), func(n1617 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1617, 10) })) || rt.Exists(rt.FlatMap(ix.Children(p1616, 7), func(n1618 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1618, 11) }))))
	})), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-470", Flag: "fatal", Message: "[CII-SR-470] - Either the IBAN or a Proprietary ID (BT-84) shall be used.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation
func m76(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && func() bool {
		p1619, ok := d.Parent(node)
		return ok && ((ix.Code(p1619) == 21) && func() bool {
			p1620, ok := d.Parent(p1619)
			return ok && ((ix.Code(p1620) == 13) && func() bool {
				p1621, ok := d.Parent(p1620)
				return ok && ((ix.Code(p1621) == 14) && func() bool { p1622, ok := d.Parent(p1621); return ok && (p1622 == 0) }())
			}())
		}())
	}())
}

func r76(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-411] not(ram:InformationAmount)
	if !(!rt.Exists(ix.Children(c0, 224))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-411", Flag: "warning", Message: "[CII-SR-411] - InformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-412] not(ram:TotalDiscountAmount)
	if !(!rt.Exists(ix.Children(c0, 327))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-412", Flag: "warning", Message: "[CII-SR-412] - TotalDiscountAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-413] not(ram:TotalAllowanceChargeAmount)
	if !(!rt.Exists(ix.Children(c0, 225))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-413", Flag: "warning", Message: "[CII-SR-413] - TotalAllowanceChargeAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-414] not(ram:RetailValueExcludingTaxInformationAmount)
	if !(!rt.Exists(ix.Children(c0, 328))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-414", Flag: "warning", Message: "[CII-SR-414] - RetailValueExcludingTaxInformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-415] not(ram:TotalDepositFeeInformationAmount)
	if !(!rt.Exists(ix.Children(c0, 329))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-415", Flag: "warning", Message: "[CII-SR-415] - TotalDepositFeeInformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-416] not(ram:ProductValueExcludingTobaccoTaxInformationAmount)
	if !(!rt.Exists(ix.Children(c0, 330))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-416", Flag: "warning", Message: "[CII-SR-416] - ProductValueExcludingTobaccoTaxInformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-417] not(ram:TotalRetailValueInformationAmount)
	if !(!rt.Exists(ix.Children(c0, 226))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-417", Flag: "warning", Message: "[CII-SR-417] - TotalRetailValueInformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-418] not(ram:GrossLineTotalAmount)
	if !(!rt.Exists(ix.Children(c0, 227))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-418", Flag: "warning", Message: "[CII-SR-418] - GrossLineTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-419] not(ram:NetLineTotalAmount)
	if !(!rt.Exists(ix.Children(c0, 228))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-419", Flag: "warning", Message: "[CII-SR-419] - NetLineTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-420] not(ram:NetIncludingTaxesLineTotalAmount)
	if !(!rt.Exists(ix.Children(c0, 229))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-420", Flag: "warning", Message: "[CII-SR-420] - NetIncludingTaxesLineTotalAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-477] count(ram:LineTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 29)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-477", Flag: "fatal", Message: "[CII-SR-477] - LineTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-478] count(ram:ChargeTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 40)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-478", Flag: "fatal", Message: "[CII-SR-478] - ChargeTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-479] count(ram:AllowanceTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 39)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-479", Flag: "fatal", Message: "[CII-SR-479] - AllowanceTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-480] count(ram:TaxBasisTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 30)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-480", Flag: "fatal", Message: "[CII-SR-480] - TaxBasisTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-481] count(ram:RoundingAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 42)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-481", Flag: "fatal", Message: "[CII-SR-481] - RoundingAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-482] count(ram:GrandTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 31)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-482", Flag: "fatal", Message: "[CII-SR-482] - GrandTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-483] count(ram:InformationAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 224)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-483", Flag: "fatal", Message: "[CII-SR-483] - InformationAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-484] count(ram:TotalPrepaidAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 41)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-484", Flag: "fatal", Message: "[CII-SR-484] - TotalPrepaidAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-485] count(ram:TotalDiscountAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 327)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-485", Flag: "fatal", Message: "[CII-SR-485] - TotalDiscountAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-486] count(ram:TotalAllowanceChargeAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 225)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-486", Flag: "fatal", Message: "[CII-SR-486] - TotalAllowanceChargeAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-487] count(ram:DuePayableAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 32)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-487", Flag: "fatal", Message: "[CII-SR-487] - DuePayableAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-488] count(ram:RetailValueExcludingTaxInformationAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 328)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-488", Flag: "fatal", Message: "[CII-SR-488] - RetailValueExcludingTaxInformationAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-489] count(ram:TotalDepositFeeInformationAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 329)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-489", Flag: "fatal", Message: "[CII-SR-489] - TotalDepositFeeInformationAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-490] count(ram:ProductValueExcludingTobaccoTaxInformationAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 330)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-490", Flag: "fatal", Message: "[CII-SR-490] - ProductValueExcludingTobaccoTaxInformationAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-491] count(ram:TotalRetailValueInformationAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 226)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-491", Flag: "fatal", Message: "[CII-SR-491] - TotalRetailValueInformationAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-492] count(ram:GrossLineTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 227)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-492", Flag: "fatal", Message: "[CII-SR-492] - GrossLineTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-493] count(ram:NetLineTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 228)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-493", Flag: "fatal", Message: "[CII-SR-493] - NetLineTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
	// [CII-SR-494] count(ram:NetIncludingTaxesLineTotalAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 229)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-494", Flag: "fatal", Message: "[CII-SR-494] - NetIncludingTaxesLineTotalAmount shall occur at most once in SpecifiedTradeSettlementHeaderMonetarySummation.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice
func m77(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool { p1623, ok := d.Parent(node); return ok && (p1623 == 0) }())
}

func r77(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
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
	if !(!rt.Exists(ix.Children(c0, 331))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-438", Flag: "warning", Message: "[CII-SR-438] - ValuationBreakdownStatement should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-467] count(//ram:SpecifiedTradeSettlementPaymentMeans/ram:TypeCode[normalize-space(.) != normalize-space((//ram:SpecifiedTradeSettlementPaymentMeans/ram:TypeCode)[1])]) = 0
	if !(rt.CmpNum(rt.Count(g.h185()), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-467", Flag: "fatal", Message: "[CII-SR-467] - All Payment means type codes (BT-81) shall have the same value across all SpecifiedTradeSettlementPaymentMeans.", Location: d.Location(c0)})
	}
	// [CII-SR-468] count(//ram:SpecifiedTradeSettlementPaymentMeans/ram:Information[normalize-space(.) != normalize-space((//ram:SpecifiedTradeSettlementPaymentMeans/ram:Information)[1])]) = 0
	if !(rt.CmpNum(rt.Count(g.h186()), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-468", Flag: "fatal", Message: "[CII-SR-468] - All Payment means texts (BT-82) shall have the same value across all SpecifiedTradeSettlementPaymentMeans.", Location: d.Location(c0)})
	}
	// [CII-SR-469] count(//ram:ApplicableHeaderTradeSettlement/ram:PaymentReference) <= 1
	if !(rt.CmpNum(rt.Count(g.h187()), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-469", Flag: "fatal", Message: "[CII-SR-469] - Payment reference (BT-83) shall occur at most once in the document.", Location: d.Location(c0)})
	}
}

// contexte : //*[ends-with(name(), 'DocumentContextParameter')]
func m78(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (d.IsElem(node) && strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "DocumentContextParameter"))
}

func r78(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-04] not(ram:Value)
	if !(!rt.Exists(ix.Children(c0, 70))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-04", Flag: "warning", Message: "[CII-SR-004] - Value should not be present", Location: d.Location(c0)})
	}
	// [CII-SR-05] not(ram:SpecifiedDocumentVersion)
	if !(!rt.Exists(ix.Children(c0, 333))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-05", Flag: "warning", Message: "[CII-SR-005] - SpecifiedDocumentVersion should not be present", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocumentContext/ram:GuidelineSpecifiedDocumentContextParameter/ram:ID |            /rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:ID |            /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:AssociatedDocumentLineDocument/ram:LineID |            /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedTradeProduct/ram:SellerAssignedID
func m79(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool {
		p1631, ok := d.Parent(node)
		return ok && ((ix.Code(p1631) == 44) && func() bool {
			p1632, ok := d.Parent(p1631)
			return ok && ((ix.Code(p1632) == 43) && func() bool {
				p1633, ok := d.Parent(p1632)
				return ok && ((ix.Code(p1633) == 14) && func() bool { p1634, ok := d.Parent(p1633); return ok && (p1634 == 0) }())
			}())
		}())
	}()) || ((ix.Code(node) == 6) && func() bool {
		p1635, ok := d.Parent(node)
		return ok && ((ix.Code(p1635) == 45) && func() bool {
			p1636, ok := d.Parent(p1635)
			return ok && ((ix.Code(p1636) == 14) && func() bool { p1637, ok := d.Parent(p1636); return ok && (p1637 == 0) }())
		}())
	}()) || ((ix.Code(node) == 56) && func() bool {
		p1638, ok := d.Parent(node)
		return ok && ((ix.Code(p1638) == 55) && func() bool {
			p1639, ok := d.Parent(p1638)
			return ok && ((ix.Code(p1639) == 36) && func() bool {
				p1640, ok := d.Parent(p1639)
				return ok && ((ix.Code(p1640) == 13) && func() bool {
					p1641, ok := d.Parent(p1640)
					return ok && ((ix.Code(p1641) == 14) && func() bool { p1642, ok := d.Parent(p1641); return ok && (p1642 == 0) }())
				}())
			}())
		}())
	}()) || ((ix.Code(node) == 334) && func() bool {
		p1643, ok := d.Parent(node)
		return ok && ((ix.Code(p1643) == 59) && func() bool {
			p1644, ok := d.Parent(p1643)
			return ok && ((ix.Code(p1644) == 36) && func() bool {
				p1645, ok := d.Parent(p1644)
				return ok && ((ix.Code(p1645) == 13) && func() bool {
					p1646, ok := d.Parent(p1645)
					return ok && ((ix.Code(p1646) == 14) && func() bool { p1647, ok := d.Parent(p1646); return ok && (p1647 == 0) }())
				}())
			}())
		}())
	}())
}

func r79(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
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
func m80(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((d.IsElem(node) && d.NS(node) == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100") && strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "ID"))
}

func r80(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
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
func m81(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 9)
}

func r81(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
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
func m82(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p1648, ok := d.Parent(node)
		return ok && ((ix.Code(p1648) == 45) && func() bool {
			p1649, ok := d.Parent(p1648)
			return ok && ((ix.Code(p1649) == 14) && func() bool { p1650, ok := d.Parent(p1649); return ok && (p1650 == 0) }())
		}())
	}())
}

func r82(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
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
func m83(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && func() bool {
		p1651, ok := d.Parent(node)
		return ok && ((ix.Code(p1651) == 54) && func() bool {
			p1652, ok := d.Parent(p1651)
			return ok && ((ix.Code(p1652) == 37) && func() bool {
				p1653, ok := d.Parent(p1652)
				return ok && ((ix.Code(p1653) == 36) && func() bool {
					p1654, ok := d.Parent(p1653)
					return ok && ((ix.Code(p1654) == 13) && func() bool {
						p1655, ok := d.Parent(p1654)
						return ok && ((ix.Code(p1655) == 14) && func() bool { p1656, ok := d.Parent(p1655); return ok && (p1656 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r83(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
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
func m84(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((d.IsElem(node) && d.NS(node) == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100") && strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "ReferencedDocument"))
}

func r84(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-015] not(ram:URIID) or (self::ram:AdditionalReferencedDocument and ram:TypeCode='916')
	if !(!rt.Exists(ix.Children(c0, 53)) || (rt.Exists(rt.Filter(rt.Once(c0), func(x1657 rt.Node) bool { return (ix.Code(x1657) == 3) })) && rt.AnyStr(d.Strings(ix.Children(c0, 9)), "916", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-015", Flag: "fatal", Message: "[CII-DT-015] - URIID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-016] not(ram:StatusCode)
	if !(!rt.Exists(ix.Children(c0, 335))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-016", Flag: "fatal", Message: "[CII-DT-016] - StatusCode should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-017] not(ram:CopyIndicator)
	if !(!rt.Exists(ix.Children(c0, 94))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-017", Flag: "fatal", Message: "[CII-DT-017] - CopyIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-018] not(ram:TypeCode) or (self::ram:AdditionalReferencedDocument) and (ram:TypeCode='50' or ram:TypeCode='130' or ram:TypeCode='916')
	if !(!rt.Exists(ix.Children(c0, 9)) || (rt.Exists(rt.Filter(rt.Once(c0), func(x1658 rt.Node) bool { return (ix.Code(x1658) == 3) })) && ((rt.AnyStr(d.Strings(ix.Children(c0, 9)), "50", rt.Eq) || rt.AnyStr(d.Strings(ix.Children(c0, 9)), "130", rt.Eq)) || rt.AnyStr(d.Strings(ix.Children(c0, 9)), "916", rt.Eq)))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-018", Flag: "fatal", Message: "[CII-DT-018] - TypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-019] not(ram:GlobalID)
	if !(!rt.Exists(ix.Children(c0, 64))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-019", Flag: "fatal", Message: "[CII-DT-019] - GlobalID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-020] not(ram:RevisionID)
	if !(!rt.Exists(ix.Children(c0, 101))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-020", Flag: "fatal", Message: "[CII-DT-020] - RevisionID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-021] not(ram:Name) or (self::ram:AdditionalReferencedDocument and ram:TypeCode='916')
	if !(!rt.Exists(ix.Children(c0, 50)) || (rt.Exists(rt.Filter(rt.Once(c0), func(x1659 rt.Node) bool { return (ix.Code(x1659) == 3) })) && rt.AnyStr(d.Strings(ix.Children(c0, 9)), "916", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-021", Flag: "fatal", Message: "[CII-DT-021] - Name should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-022] not(ram:AttachmentBinaryObject) or (self::ram:AdditionalReferencedDocument and ram:TypeCode='916')
	if !(!rt.Exists(ix.Children(c0, 275)) || (rt.Exists(rt.Filter(rt.Once(c0), func(x1660 rt.Node) bool { return (ix.Code(x1660) == 3) })) && rt.AnyStr(d.Strings(ix.Children(c0, 9)), "916", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-022", Flag: "fatal", Message: "[CII-DT-022] - AttachmentBinaryObject should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-023] not(ram:Information)
	if !(!rt.Exists(ix.Children(c0, 332))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-023", Flag: "fatal", Message: "[CII-DT-023] - Information should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-024] not(ram:ReferenceTypeCode) or (self::ram:AdditionalReferencedDocument and ram:TypeCode='130')
	if !(!rt.Exists(ix.Children(c0, 336)) || (rt.Exists(rt.Filter(rt.Once(c0), func(x1661 rt.Node) bool { return (ix.Code(x1661) == 3) })) && rt.AnyStr(d.Strings(ix.Children(c0, 9)), "130", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-024", Flag: "fatal", Message: "[CII-DT-024] - ReferenceTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-025] not(ram:SectionName)
	if !(!rt.Exists(ix.Children(c0, 337))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-025", Flag: "fatal", Message: "[CII-DT-025] - SectionName should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-026] not(ram:PreviousRevisionID)
	if !(!rt.Exists(ix.Children(c0, 102))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-026", Flag: "fatal", Message: "[CII-DT-026] - PreviousRevisionID should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-027] not(ram:FormattedIssueDateTime) or self::ram:InvoiceReferencedDocument
	if !(!rt.Exists(ix.Children(c0, 338)) || rt.Exists(rt.Filter(rt.Once(c0), func(x1662 rt.Node) bool { return (ix.Code(x1662) == 73) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-027", Flag: "fatal", Message: "[CII-DT-027] - FormattedIssueDateTime should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-028] not(ram:EffectiveSpecifiedPeriod)
	if !(!rt.Exists(ix.Children(c0, 106))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-028", Flag: "fatal", Message: "[CII-DT-028] - EffectiveSpecifiedPeriod should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-029] not(ram:IssuerTradeParty)
	if !(!rt.Exists(ix.Children(c0, 107))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-029", Flag: "fatal", Message: "[CII-DT-029] - IssuerTradeParty should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-030] not(ram:AttachedSpecifiedBinaryFile)
	if !(!rt.Exists(ix.Children(c0, 339))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-030", Flag: "fatal", Message: "[CII-DT-030] - AttachedSpecifiedBinaryFile should not be present", Location: d.Location(c0)})
	}
}

// contexte : //ram:*[ends-with(name(), 'Amount') and not (self::ram:TaxTotalAmount)]
func m85(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((d.IsElem(node) && d.NS(node) == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100") && (strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "Amount") && !rt.Exists(rt.Filter(rt.Once(node), func(x1663 rt.Node) bool { return (ix.Code(x1663) == 34) }))))
}

func r85(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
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
func m86(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((d.IsElem(node) && d.NS(node) == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100") && strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "Quantity"))
}

func r86(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-033] not(@unitCode) or (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:IncludedSupplyChainTradeLineItem/ram:SpecifiedLineTradeDelivery/ram:BilledQuantity/@unitCode)
	if !(!rt.Exists(d.AttrSeq(c0, "", "unitCode")) || rt.Exists(g.h188())) {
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
func m87(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((d.IsElem(node) && d.NS(node) == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100") && strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "TradeTax"))
}

func r87(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-037] not(ram:TypeCode) or (ram:TypeCode = 'VAT')
	if !(!rt.Exists(ix.Children(c0, 9)) || rt.AnyStr(d.Strings(ix.Children(c0, 9)), "VAT", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-037", Flag: "fatal", Message: "[CII-DT-037] - TypeCode shall be 'VAT'", Location: d.Location(c0)})
	}
	// [CII-DT-038] not(ram:CalculatedRate)
	if !(!rt.Exists(ix.Children(c0, 340))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-038", Flag: "warning", Message: "[CII-DT-038] - CalculatedRate should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-039] not(ram:CalculationSequenceNumeric)
	if !(!rt.Exists(ix.Children(c0, 341))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-039", Flag: "warning", Message: "[CII-DT-039] - CalculationSequenceNumeric should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-040] not(ram:BasisQuantity)
	if !(!rt.Exists(ix.Children(c0, 180))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-040", Flag: "warning", Message: "[CII-DT-040] - BasisQuantity should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-041] not(ram:BasisAmount) or (ancestor::ram:ApplicableHeaderTradeSettlement)
	if !(!rt.Exists(ix.Children(c0, 27)) || rt.Exists(rt.Filter(d.Ancestors(c0, false), func(x1669 rt.Node) bool { return (ix.Code(x1669) == 21) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-041", Flag: "warning", Message: "[CII-DT-041] - BasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-042] not(ram:UnitBasisAmount)
	if !(!rt.Exists(ix.Children(c0, 182))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-042", Flag: "warning", Message: "[CII-DT-042] - UnitBasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-043] not(ram:LineTotalBasisAmount)
	if !(!rt.Exists(ix.Children(c0, 342))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-043", Flag: "warning", Message: "[CII-DT-043] - LineTotalBasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-044] not(ram:AllowanceChargeBasisAmount)
	if !(!rt.Exists(ix.Children(c0, 343))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-044", Flag: "warning", Message: "[CII-DT-044] - AllowanceChargeBasisAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-049] not(ram:CurrencyCode)
	if !(!rt.Exists(ix.Children(c0, 344))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-049", Flag: "warning", Message: "[CII-DT-049] - CurrencyCode should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-050] not(ram:Jurisdiction)
	if !(!rt.Exists(ix.Children(c0, 345))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-050", Flag: "warning", Message: "[CII-DT-050] - Jurisdiction should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-051] not(ram:CustomsDutyIndicator)
	if !(!rt.Exists(ix.Children(c0, 346))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-051", Flag: "warning", Message: "[CII-DT-051] - CustomsDutyIndicator should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-052] not(ram:ExemptionReasonCode) or self::ram:ApplicableTradeTax
	if !(!rt.Exists(ix.Children(c0, 78)) || rt.Exists(rt.Filter(rt.Once(c0), func(x1670 rt.Node) bool { return (ix.Code(x1670) == 54) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-052", Flag: "warning", Message: "[CII-DT-052] - ExemptionReasonCode should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-098] not(ram:ExemptionReason) or self::ram:ApplicableTradeTax
	if !(!rt.Exists(ix.Children(c0, 77)) || rt.Exists(rt.Filter(rt.Once(c0), func(x1671 rt.Node) bool { return (ix.Code(x1671) == 54) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-098", Flag: "warning", Message: "[CII-DT-098] - ExemptionReason should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-053] not(ram:TaxBasisAllowanceRate)
	if !(!rt.Exists(ix.Children(c0, 347))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-053", Flag: "warning", Message: "[CII-DT-053] - TaxBasisAllowanceRate should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-054] not(ram:TaxPointDate)  or (ancestor::ram:ApplicableHeaderTradeSettlement)
	if !(!rt.Exists(ix.Children(c0, 82)) || rt.Exists(rt.Filter(d.Ancestors(c0, false), func(x1672 rt.Node) bool { return (ix.Code(x1672) == 21) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-054", Flag: "warning", Message: "[CII-DT-054] - TaxPointDate should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-055] not(ram:Type)
	if !(!rt.Exists(ix.Children(c0, 348))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-055", Flag: "warning", Message: "[CII-DT-055] - Type should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-056] not(ram:InformationAmount)
	if !(!rt.Exists(ix.Children(c0, 224))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-056", Flag: "warning", Message: "[CII-DT-056] - InformationAmount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-057] not(ram:CategoryName)
	if !(!rt.Exists(ix.Children(c0, 349))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-057", Flag: "warning", Message: "[CII-DT-057] - CategoryName should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-058] not(ram:DueDateTypeCode) or (ancestor::ram:ApplicableHeaderTradeSettlement)
	if !(!rt.Exists(ix.Children(c0, 83)) || rt.Exists(rt.Filter(d.Ancestors(c0, false), func(x1673 rt.Node) bool { return (ix.Code(x1673) == 21) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-058", Flag: "warning", Message: "[CII-DT-058] - DueDateTypeCode should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-059] not(ram:RateApplicablePercent/@format)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 79), func(n1674 rt.Node) iter.Seq[string] { return d.AttrSeq(n1674, "", "format") }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-059", Flag: "warning", Message: "[CII-DT-059] - @format should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-060] not(ram:SpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 350))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-060", Flag: "warning", Message: "[CII-DT-060] - SpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-061] not(ram:ServiceSupplyTradeCountry)
	if !(!rt.Exists(ix.Children(c0, 351))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-061", Flag: "warning", Message: "[CII-DT-061] - ServiceSupplyTradeCountry should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-062] not(ram:BuyerRepayableTaxSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 352))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-062", Flag: "warning", Message: "[CII-DT-062] - BuyerRepayableTaxSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-063] not(ram:SellerPayableTaxSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 353))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-063", Flag: "warning", Message: "[CII-DT-063] - SellerPayableTaxSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-064] not(ram:SellerRefundableTaxSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 354))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-064", Flag: "warning", Message: "[CII-DT-064] - SellerRefundableTaxSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-065] not(ram:BuyerDeductibleTaxSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 355))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-065", Flag: "warning", Message: "[CII-DT-065] - BuyerDeductibleTaxSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-066] not(ram:BuyerNonDeductibleTaxSpecifiedTradeAccountingAccount)
	if !(!rt.Exists(ix.Children(c0, 356))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-066", Flag: "warning", Message: "[CII-DT-066] - BuyerNonDeductibleTaxSpecifiedTradeAccountingAccount should not be present", Location: d.Location(c0)})
	}
	// [CII-DT-067] not(ram:PlaceApplicableTradeLocation)
	if !(!rt.Exists(ix.Children(c0, 357))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-067", Flag: "warning", Message: "[CII-DT-067] - PlaceApplicableTradeLocation should not be present", Location: d.Location(c0)})
	}
}

// contexte : //ram:BillingSpecifiedPeriod
func m88(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 65)
}

func r88(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-068] not(ram:StartDateTime/udt:DateTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 67), func(n1675 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1675, 93) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-068", Flag: "fatal", Message: "[CII-DT-068] - DateTime shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-069] not(ram:DurationMeasure)
	if !(!rt.Exists(ix.Children(c0, 358))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-069", Flag: "fatal", Message: "[CII-DT-069] - DurationMeasure shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-070] not(ram:InclusiveIndicator)
	if !(!rt.Exists(ix.Children(c0, 359))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-070", Flag: "fatal", Message: "[CII-DT-070] - InclusiveIndicator shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-071] not(ram:Description)
	if !(!rt.Exists(ix.Children(c0, 69))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-071", Flag: "fatal", Message: "[CII-DT-071] - Description shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-072] not(ram:EndDateTime/udt:DateTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 66), func(n1676 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1676, 93) }))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-072", Flag: "fatal", Message: "[CII-DT-072] - DateTime shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-073] not(ram:CompleteDateTime)
	if !(!rt.Exists(ix.Children(c0, 360))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-073", Flag: "fatal", Message: "[CII-DT-073] - CompleteDateTime shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-074] not(ram:OpenIndicator)
	if !(!rt.Exists(ix.Children(c0, 361))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-074", Flag: "fatal", Message: "[CII-DT-074] - OpenIndicator shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-075] not(ram:SeasonCode)
	if !(!rt.Exists(ix.Children(c0, 362))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-075", Flag: "fatal", Message: "[CII-DT-075] - SeasonCode shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-076] not(ram:ID)
	if !(!rt.Exists(ix.Children(c0, 6))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-076", Flag: "fatal", Message: "[CII-DT-076] - ID shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-077] not(ram:Name)
	if !(!rt.Exists(ix.Children(c0, 50))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-077", Flag: "fatal", Message: "[CII-DT-077] - Name shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-078] not(ram:SequenceNumeric)
	if !(!rt.Exists(ix.Children(c0, 178))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-078", Flag: "fatal", Message: "[CII-DT-078] - SequenceNumeric shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-079] not(ram:StartDateFlexibilityCode)
	if !(!rt.Exists(ix.Children(c0, 363))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-079", Flag: "fatal", Message: "[CII-DT-079] - StartDateFlexibilityCode shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-080] not(ram:ContinuousIndicator)
	if !(!rt.Exists(ix.Children(c0, 364))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-080", Flag: "fatal", Message: "[CII-DT-080] - ContinuousIndicator shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-081] not(ram:PurposeCode)
	if !(!rt.Exists(ix.Children(c0, 98))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-081", Flag: "fatal", Message: "[CII-DT-081] - PurposeCode shall not be used.", Location: d.Location(c0)})
	}
}

// contexte : //ram:PostalTradeAddress
func m89(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 16)
}

func r89(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-082] not(ram:ID)
	if !(!rt.Exists(ix.Children(c0, 6))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-082", Flag: "fatal", Message: "[CII-DT-082] - ID shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-083] not(ram:PostOfficeBox)
	if !(!rt.Exists(ix.Children(c0, 365))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-083", Flag: "fatal", Message: "[CII-DT-083] - PostOfficeBox shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-084] not(ram:BuildingName)
	if !(!rt.Exists(ix.Children(c0, 366))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-084", Flag: "fatal", Message: "[CII-DT-084] - BuildingName shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-086] not(ram:LineFour)
	if !(!rt.Exists(ix.Children(c0, 367))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-086", Flag: "fatal", Message: "[CII-DT-086] - LineFour shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-087] not(ram:LineFive)
	if !(!rt.Exists(ix.Children(c0, 368))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-087", Flag: "fatal", Message: "[CII-DT-087] - LineFive shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-088] not(ram:StreetName)
	if !(!rt.Exists(ix.Children(c0, 369))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-088", Flag: "fatal", Message: "[CII-DT-088] - StreetName shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-089] not(ram:CitySubDivisionName)
	if !(!rt.Exists(ix.Children(c0, 370))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-089", Flag: "fatal", Message: "[CII-DT-089] - CitySubDivisionName shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-090] not(ram:CountryName)
	if !(!rt.Exists(ix.Children(c0, 371))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-090", Flag: "fatal", Message: "[CII-DT-090] - CountryName shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-091] not(ram:CountrySubDivisionID)
	if !(!rt.Exists(ix.Children(c0, 372))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-091", Flag: "fatal", Message: "[CII-DT-091] - CountrySubDivisionID shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-092] not(ram:AttentionOf)
	if !(!rt.Exists(ix.Children(c0, 373))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-092", Flag: "fatal", Message: "[CII-DT-092] - AttentionOf shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-093] not(ram:CareOf)
	if !(!rt.Exists(ix.Children(c0, 374))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-093", Flag: "fatal", Message: "[CII-DT-093] - CareOf shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-094] not(ram:BuildingNumber)
	if !(!rt.Exists(ix.Children(c0, 375))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-094", Flag: "fatal", Message: "[CII-DT-094] - BuildingNumber shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-095] not(ram:DepartmentName)
	if !(!rt.Exists(ix.Children(c0, 274))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-095", Flag: "fatal", Message: "[CII-DT-095] - DepartmentName shall not be used.", Location: d.Location(c0)})
	}
	// [CII-DT-096] not(ram:AdditionalStreetName)
	if !(!rt.Exists(ix.Children(c0, 376))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-096", Flag: "fatal", Message: "[CII-DT-096] - AdditionalStreetName shall not be used.", Location: d.Location(c0)})
	}
}

// contexte : //udt:DateTimeString[@format = '102']
func m90(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.AnyStr(d.AttrSeq(node, "", "format"), "102", rt.Eq))
}

func r90(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-DT-097] matches(.,'^\s*(\d{4})(1[0-2]|0[1-9]){1}(3[01]|[12][0-9]|0[1-9]){1}\s*$')
	if !(re0.MatchString(d.StringValue(c0))) {
		*out = append(*out, rt.ValidationError{ID: "CII-DT-097", Flag: "fatal", Message: "[CII-DT-097] - Date time string with format attribute 102 shall be YYYYMMDD.", Location: d.Location(c0)})
	}
}

// contexte : rsm:ExchangedDocument/ram:TypeCode
func m91(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool { p1677, ok := d.Parent(node); return ok && (ix.Code(p1677) == 45) }())
}

func r91(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-01] ((not(contains(normalize-space(.), ' ')) and contains(' 71 80 81 82 83 84 102 130 202 203 204 211 218 219 261 262 295 296 308 325 326 331 380 381 382 383 384 385 386 387 388 389 390 393 394 395 396 420 456 457 458 471 472 473 500 501 502 503 527 532 553 575 623 633 751 780 817 870 875 876 877 935 ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 71 80 81 82 83 84 102 130 202 203 204 211 218 219 261 262 295 296 308 325 326 331 380 381 382 383 384 385 386 387 388 389 390 393 394 395 396 420 456 457 458 471 472 473 500 501 502 503 527 532 553 575 623 633 751 780 817 870 875 876 877 935 ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-01", Flag: "fatal", Message: "[BR-CL-01]-The document type code MUST be coded by the invoice and credit note related code lists of UNTDID 1001.", Location: d.Location(c0)})
	}
}

// contexte : ram:TaxTotalAmount[@currencyID]
func m92(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 34) && rt.Exists(d.AttrSeq(node, "", "currencyID")))
}

func r92(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-03] ((not(contains(normalize-space(@currencyID), ' ')) and contains(' AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STD SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ', concat(' ', normalize-space(@currencyID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "currencyID"))), " ") && strings.Contains(" AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STD SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "currencyID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-03", Flag: "fatal", Message: "[BR-CL-03]-currencyID MUST be coded using ISO code list 4217 alpha-3", Location: d.Location(c0)})
	}
}

// contexte : ram:InvoiceCurrencyCode
func m93(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 35)
}

func r93(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-04] ((not(contains(normalize-space(.), ' ')) and contains(' AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STD SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STD SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-04", Flag: "fatal", Message: "[BR-CL-04]-Invoice currency code MUST be coded using ISO code list 4217 alpha-3", Location: d.Location(c0)})
	}
}

// contexte : ram:TaxCurrencyCode
func m94(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 33)
}

func r94(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-05] ((not(contains(normalize-space(.), ' ')) and contains(' AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STD SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STD SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-05", Flag: "fatal", Message: "[BR-CL-05]-Tax currency code MUST be coded using ISO code list 4217 alpha-3", Location: d.Location(c0)})
	}
}

// contexte : ram:DueDateTypeCode
func m95(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 83)
}

func r95(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-06] ((not(contains(normalize-space(.), ' ')) and contains(' 5 29 72 ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 5 29 72 ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-06", Flag: "fatal", Message: "[BR-CL-06]-Value added tax point date code MUST be coded using a restriction of UNTDID 2475.", Location: d.Location(c0)})
	}
}

// contexte : ram:ReferenceTypeCode
func m96(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 336)
}

func r96(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-07] ((not(contains(normalize-space(.), ' ')) and contains(' AAA AAB AAC AAD AAE AAF AAG AAH AAI AAJ AAK AAL AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABQ ABR ABS ABT ABU ABV ABW ABX ABY ABZ AC ACA ACB ACC ACD ACE ACF ACG ACH ACI ACJ ACK ACL ACN ACO ACP ACQ ACR ACT ACU ACV ACW ACX ACY ACZ ADA ADB ADC ADD ADE ADF ADG ADI ADJ ADK ADL ADM ADN ADO ADP ADQ ADT ADU ADV ADW ADX ADY ADZ AE AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AF AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX AFY AFZ AGA AGB AGC AGD AGE AGF AGG AGH AGI AGJ AGK AGL AGM AGN AGO AGP AGQ AGR AGS AGT AGU AGV AGW AGX AGY AGZ AHA AHB AHC AHD AHE AHF AHG AHH AHI AHJ AHK AHL AHM AHN AHO AHP AHQ AHR AHS AHT AHU AHV AHX AHY AHZ AIA AIB AIC AID AIE AIF AIG AIH AII AIJ AIK AIL AIM AIN AIO AIP AIQ AIR AIS AIT AIU AIV AIW AIX AIY AIZ AJA AJB AJC AJD AJE AJF AJG AJH AJI AJJ AJK AJL AJM AJN AJO AJP AJQ AJR AJS AJT AJU AJV AJW AJX AJY AJZ AKA AKB AKC AKD AKE AKF AKG AKH AKI AKJ AKK AKL AKM AKN AKO AKP AKQ AKR AKS AKT AKU AKV AKW AKX AKY AKZ ALA ALB ALC ALD ALE ALF ALG ALH ALI ALJ ALK ALL ALM ALN ALO ALP ALQ ALR ALS ALT ALU ALV ALW ALX ALY ALZ AMA AMB AMC AMD AME AMF AMG AMH AMI AMJ AMK AML AMM AMN AMO AMP AMQ AMR AMS AMT AMU AMV AMW AMX AMY AMZ ANA ANB ANC AND ANE ANF ANG ANH ANI ANJ ANK ANL ANM ANN ANO ANP ANQ ANR ANS ANT ANU ANV ANW ANX ANY AOA AOD AOE AOF AOG AOH AOI AOJ AOK AOL AOM AON AOO AOP AOQ AOR AOS AOT AOU AOV AOW AOX AOY AOZ AP APA APB APC APD APE APF APG APH API APJ APK APL APM APN APO APP APQ APR APS APT APU APV APW APX APY APZ AQA AQB AQC AQD AQE AQF AQG AQH AQI AQJ AQK AQL AQM AQN AQO AQP AQQ AQR AQS AQT AQU AQV AQW AQX AQY AQZ ARA ARB ARC ARD ARE ARF ARG ARH ARI ARJ ARK ARL ARM ARN ARO ARP ARQ ARR ARS ART ARU ARV ARW ARX ARY ARZ ASA ASB ASC ASD ASE ASF ASG ASH ASI ASJ ASK ASL ASM ASN ASO ASP ASQ ASR ASS AST ASU ASV ASW ASX ASY ASZ ATA ATB ATC ATD ATE ATF ATG ATH ATI ATJ ATK ATL ATM ATN ATO ATP ATQ ATR ATS ATT ATU ATV ATW ATX ATY ATZ AU AUA AUB AUC AUD AUE AUF AUG AUH AUI AUJ AUK AUL AUM AUN AUO AUP AUQ AUR AUS AUT AUU AUV AUW AUX AUY AUZ AV AVA AVB AVC AVD AVE AVF AVG AVH AVI AVJ AVK AVL AVM AVN AVO AVP AVQ AVR AVS AVT AVU AVV AVW AVX AVY AVZ AWA AWB AWC AWD AWE AWF AWG AWH AWI AWJ AWK AWL AWM AWN AWO AWP AWQ AWR AWS AWT AWU AWV AWW AWX AWY AWZ AXA AXB AXC AXD AXE AXF AXG AXH AXI AXJ AXK AXL AXM AXN AXO AXP AXQ AXR AXS AXU BA BC BD BE BH BM BN BO BR BT BTP BW CAS CAT CAU CAV CAW CAX CAY CAZ CBA CBB CD CEC CED CFE CFF CFO CG CH CK CKN CM CMR CN CNO COF CP CR CRN CS CST CT CU CV CW CZ DA DAN DB DI DL DM DQ DR EA EB ED EE EEP EI EN EQ ER ERN ET EX FC FF FI FLW FN FO FS FT FV FX GA GC GD GDN GN HS HWB IA IB ICA ICE ICO II IL INB INN INO IP IS IT IV JB JE LA LAN LAR LB LC LI LO LRC LS MA MB MF MG MH MR MRN MS MSS MWB NA NF OH OI ON OP OR PB PC PD PE PF PI PK PL POR PP PQ PR PS PW PY RA RC RCN RE REN RF RR RT SA SB SD SE SEA SF SH SI SM SN SP SQ SRN SS STA SW SZ TB TCR TE TF TI TIN TL TN TP UAR UC UCN UN UO URI VA VC VGR VM VN VON VOR VP VR VS VT VV WE WM WN WR WS WY XA XC XP ZZZ ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AAA AAB AAC AAD AAE AAF AAG AAH AAI AAJ AAK AAL AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABQ ABR ABS ABT ABU ABV ABW ABX ABY ABZ AC ACA ACB ACC ACD ACE ACF ACG ACH ACI ACJ ACK ACL ACN ACO ACP ACQ ACR ACT ACU ACV ACW ACX ACY ACZ ADA ADB ADC ADD ADE ADF ADG ADI ADJ ADK ADL ADM ADN ADO ADP ADQ ADT ADU ADV ADW ADX ADY ADZ AE AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AF AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX AFY AFZ AGA AGB AGC AGD AGE AGF AGG AGH AGI AGJ AGK AGL AGM AGN AGO AGP AGQ AGR AGS AGT AGU AGV AGW AGX AGY AGZ AHA AHB AHC AHD AHE AHF AHG AHH AHI AHJ AHK AHL AHM AHN AHO AHP AHQ AHR AHS AHT AHU AHV AHX AHY AHZ AIA AIB AIC AID AIE AIF AIG AIH AII AIJ AIK AIL AIM AIN AIO AIP AIQ AIR AIS AIT AIU AIV AIW AIX AIY AIZ AJA AJB AJC AJD AJE AJF AJG AJH AJI AJJ AJK AJL AJM AJN AJO AJP AJQ AJR AJS AJT AJU AJV AJW AJX AJY AJZ AKA AKB AKC AKD AKE AKF AKG AKH AKI AKJ AKK AKL AKM AKN AKO AKP AKQ AKR AKS AKT AKU AKV AKW AKX AKY AKZ ALA ALB ALC ALD ALE ALF ALG ALH ALI ALJ ALK ALL ALM ALN ALO ALP ALQ ALR ALS ALT ALU ALV ALW ALX ALY ALZ AMA AMB AMC AMD AME AMF AMG AMH AMI AMJ AMK AML AMM AMN AMO AMP AMQ AMR AMS AMT AMU AMV AMW AMX AMY AMZ ANA ANB ANC AND ANE ANF ANG ANH ANI ANJ ANK ANL ANM ANN ANO ANP ANQ ANR ANS ANT ANU ANV ANW ANX ANY AOA AOD AOE AOF AOG AOH AOI AOJ AOK AOL AOM AON AOO AOP AOQ AOR AOS AOT AOU AOV AOW AOX AOY AOZ AP APA APB APC APD APE APF APG APH API APJ APK APL APM APN APO APP APQ APR APS APT APU APV APW APX APY APZ AQA AQB AQC AQD AQE AQF AQG AQH AQI AQJ AQK AQL AQM AQN AQO AQP AQQ AQR AQS AQT AQU AQV AQW AQX AQY AQZ ARA ARB ARC ARD ARE ARF ARG ARH ARI ARJ ARK ARL ARM ARN ARO ARP ARQ ARR ARS ART ARU ARV ARW ARX ARY ARZ ASA ASB ASC ASD ASE ASF ASG ASH ASI ASJ ASK ASL ASM ASN ASO ASP ASQ ASR ASS AST ASU ASV ASW ASX ASY ASZ ATA ATB ATC ATD ATE ATF ATG ATH ATI ATJ ATK ATL ATM ATN ATO ATP ATQ ATR ATS ATT ATU ATV ATW ATX ATY ATZ AU AUA AUB AUC AUD AUE AUF AUG AUH AUI AUJ AUK AUL AUM AUN AUO AUP AUQ AUR AUS AUT AUU AUV AUW AUX AUY AUZ AV AVA AVB AVC AVD AVE AVF AVG AVH AVI AVJ AVK AVL AVM AVN AVO AVP AVQ AVR AVS AVT AVU AVV AVW AVX AVY AVZ AWA AWB AWC AWD AWE AWF AWG AWH AWI AWJ AWK AWL AWM AWN AWO AWP AWQ AWR AWS AWT AWU AWV AWW AWX AWY AWZ AXA AXB AXC AXD AXE AXF AXG AXH AXI AXJ AXK AXL AXM AXN AXO AXP AXQ AXR AXS AXU BA BC BD BE BH BM BN BO BR BT BTP BW CAS CAT CAU CAV CAW CAX CAY CAZ CBA CBB CD CEC CED CFE CFF CFO CG CH CK CKN CM CMR CN CNO COF CP CR CRN CS CST CT CU CV CW CZ DA DAN DB DI DL DM DQ DR EA EB ED EE EEP EI EN EQ ER ERN ET EX FC FF FI FLW FN FO FS FT FV FX GA GC GD GDN GN HS HWB IA IB ICA ICE ICO II IL INB INN INO IP IS IT IV JB JE LA LAN LAR LB LC LI LO LRC LS MA MB MF MG MH MR MRN MS MSS MWB NA NF OH OI ON OP OR PB PC PD PE PF PI PK PL POR PP PQ PR PS PW PY RA RC RCN RE REN RF RR RT SA SB SD SE SEA SF SH SI SM SN SP SQ SRN SS STA SW SZ TB TCR TE TF TI TIN TL TN TP UAR UC UCN UN UO URI VA VC VGR VM VN VON VOR VP VR VS VT VV WE WM WN WR WS WY XA XC XP ZZZ ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-07", Flag: "fatal", Message: "[BR-CL-07]-Object identifier identification scheme identifier MUST be coded using a restriction of UNTDID 1153.", Location: d.Location(c0)})
	}
}

// contexte : ram:SubjectCode
func m97(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 114)
}

func r97(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-08] ((not(contains(normalize-space(.), ' ')) and contains(' AAA AAB AAC AAD AAE AAF AAG AAI AAJ AAK AAL AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABQ ABR ABS ABT ABU ABV ABW ABX ABZ ACA ACB ACC ACD ACE ACF ACG ACH ACI ACJ ACK ACL ACM ACN ACO ACP ACQ ACR ACS ACT ACU ACV ACW ACX ACY ACZ ADA ADB ADC ADD ADE ADF ADG ADH ADI ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADS ADT ADU ADV ADW ADX ADY ADZ AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX AFY AFZ AGA AGB AGC AGD AGE AGF AGG AGH AGI AGJ AGK AGL AGM AGN AGO AGP AGQ AGR AGS AGT AGU AGV AGW AGX AGY AGZ AHA AHB AHC AHD AHE AHF AHG AHH AHI AHJ AHK AHL AHM AHN AHO AHP AHQ AHR AHS AHT AHU AHV AHW AHX AHY AHZ AIA AIB AIC AID AIE AIF AIG AIH AII AIJ AIK AIL AIM AIN AIO AIP AIQ AIR AIS AIT AIU AIV AIW AIX AIY AIZ AJA AJB ALC ALD ALE ALF ALG ALH ALI ALJ ALK ALL ALM ALN ALO ALP ALQ ARR ARS AUT AUU AUV AUW AUX AUY AUZ AVA AVB AVC AVD AVE AVF BAG BAH BAI BAJ BAK BAL BAM BAN BAO BAP BAQ BAR BAS BAT BAU BAV BAW BAX BAY BAZ BBA BBB BLC BLD BLE BLF BLG BLH BLI BLJ BLK BLL BLM BLN BLO BLP BLQ BLR BLS BLT BLU BLV BLW BLX BLY BLZ BMA BMB BMC BMD BME BMF BMG BMH CCI CCJ CCK CCL CCM CCN CCO CEX CHG CIP CLP CLR COI CUR CUS DAR DCL DEL DIN DOC DUT EUR FBC GBL GEN GS7 HAN HAZ ICN IIN IMI IND INS INV IRP ITR ITS LAN LIN LOI MCO MDH MKS ORI OSI PAC PAI PAY PKG PKT PMD PMT PRD PRF PRI PUR QIN QQD QUT RAH REG RET REV RQR SAF SIC SIN SLR SPA SPG SPH SPP SPT SRN SSR SUR TCA TDT TRA TRR TXD WHI ZZZ ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AAA AAB AAC AAD AAE AAF AAG AAI AAJ AAK AAL AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABQ ABR ABS ABT ABU ABV ABW ABX ABZ ACA ACB ACC ACD ACE ACF ACG ACH ACI ACJ ACK ACL ACM ACN ACO ACP ACQ ACR ACS ACT ACU ACV ACW ACX ACY ACZ ADA ADB ADC ADD ADE ADF ADG ADH ADI ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADS ADT ADU ADV ADW ADX ADY ADZ AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX AFY AFZ AGA AGB AGC AGD AGE AGF AGG AGH AGI AGJ AGK AGL AGM AGN AGO AGP AGQ AGR AGS AGT AGU AGV AGW AGX AGY AGZ AHA AHB AHC AHD AHE AHF AHG AHH AHI AHJ AHK AHL AHM AHN AHO AHP AHQ AHR AHS AHT AHU AHV AHW AHX AHY AHZ AIA AIB AIC AID AIE AIF AIG AIH AII AIJ AIK AIL AIM AIN AIO AIP AIQ AIR AIS AIT AIU AIV AIW AIX AIY AIZ AJA AJB ALC ALD ALE ALF ALG ALH ALI ALJ ALK ALL ALM ALN ALO ALP ALQ ARR ARS AUT AUU AUV AUW AUX AUY AUZ AVA AVB AVC AVD AVE AVF BAG BAH BAI BAJ BAK BAL BAM BAN BAO BAP BAQ BAR BAS BAT BAU BAV BAW BAX BAY BAZ BBA BBB BLC BLD BLE BLF BLG BLH BLI BLJ BLK BLL BLM BLN BLO BLP BLQ BLR BLS BLT BLU BLV BLW BLX BLY BLZ BMA BMB BMC BMD BME BMF BMG BMH CCI CCJ CCK CCL CCM CCN CCO CEX CHG CIP CLP CLR COI CUR CUS DAR DCL DEL DIN DOC DUT EUR FBC GBL GEN GS7 HAN HAZ ICN IIN IMI IND INS INV IRP ITR ITS LAN LIN LOI MCO MDH MKS ORI OSI PAC PAI PAY PKG PKT PMD PMT PRD PRF PRI PUR QIN QQD QUT RAH REG RET REV RQR SAF SIC SIN SLR SPA SPG SPH SPP SPT SRN SSR SUR TCA TDT TRA TRR TXD WHI ZZZ ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-08", Flag: "fatal", Message: "[BR-CL-08]-Subject Code MUST be coded using a restriction of UNTDID 4451.", Location: d.Location(c0)})
	}
}

// contexte : //ram:GlobalID[@schemeID][not(ancestor::ram:SpecifiedTradeProduct) and not(ancestor::ram:ShipToTradeParty)]
func m98(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 64) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && (!rt.Exists(rt.Filter(d.Ancestors(node, false), func(x1678 rt.Node) bool { return (ix.Code(x1678) == 59) })) && !rt.Exists(rt.Filter(d.Ancestors(node, false), func(x1679 rt.Node) bool { return (ix.Code(x1679) == 15) }))))
}

func r98(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-10] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-10", Flag: "fatal", Message: "[BR-CL-10]-Any identifier identification scheme identifier MUST be coded using one of the ISO 6523 ICD list.", Location: d.Location(c0)})
	}
}

// contexte : ram:ID[@schemeID][not(ancestor::ram:SpecifiedTaxRegistration)]
func m99(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && !rt.Exists(rt.Filter(d.Ancestors(node, false), func(x1680 rt.Node) bool { return (ix.Code(x1680) == 74) })))
}

func r99(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-11] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-11", Flag: "fatal", Message: "[BR-CL-11]-Any registration identifier identification scheme identifier MUST be coded using one of the ISO 6523 ICD list.", Location: d.Location(c0)})
	}
}

// contexte : ram:ClassCode[@listID]
func m100(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && rt.Exists(d.AttrSeq(node, "", "listID")))
}

func r100(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-13] ((not(contains(normalize-space(@listID), ' ')) and contains(' AA AB AC AD AE AF AG AH AI AJ AK AL AM AN AO AP AQ AR AS AT AU AV AW AX AY AZ BA BB BC BD BE BF BG BH BI BJ BK BL BM BN BO BP BQ BR BS BT BU BV BW BX BY BZ CC CG CL CR CV DR DW EC EF EMD EN FS GB GN GMN GS HS IB IN IS IT IZ MA MF MN MP NB ON PD PL PO PPI PV QS RC RN RU RY SA SG SK SN SRS SRT SRU SRV SRW SRX SRY SRZ SS SSA SSB SSC SSD SSE SSF SSG SSH SSI SSJ SSK SSL SSM SSN SSO SSP SSQ SSR SSS SST SSU SSV SSW SSX SSY SSZ ST STA STB STC STD STE STF STG STH STI STJ STK STL STM STN STO STP STQ STR STS STT STU STV STW STX STY STZ SUA SUB SUC SUD SUE SUF SUG SUH SUI SUJ SUK SUL SUM TG TSN TSO TSP TSQ TSR TSS TST TSU UA UP VN VP VS VX ZZZ ', concat(' ', normalize-space(@listID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "listID"))), " ") && strings.Contains(" AA AB AC AD AE AF AG AH AI AJ AK AL AM AN AO AP AQ AR AS AT AU AV AW AX AY AZ BA BB BC BD BE BF BG BH BI BJ BK BL BM BN BO BP BQ BR BS BT BU BV BW BX BY BZ CC CG CL CR CV DR DW EC EF EMD EN FS GB GN GMN GS HS IB IN IS IT IZ MA MF MN MP NB ON PD PL PO PPI PV QS RC RN RU RY SA SG SK SN SRS SRT SRU SRV SRW SRX SRY SRZ SS SSA SSB SSC SSD SSE SSF SSG SSH SSI SSJ SSK SSL SSM SSN SSO SSP SSQ SSR SSS SST SSU SSV SSW SSX SSY SSZ ST STA STB STC STD STE STF STG STH STI STJ STK STL STM STN STO STP STQ STR STS STT STU STV STW STX STY STZ SUA SUB SUC SUD SUE SUF SUG SUH SUI SUJ SUK SUL SUM TG TSN TSO TSP TSQ TSR TSS TST TSU UA UP VN VP VS VX ZZZ ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "listID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-13", Flag: "fatal", Message: "[BR-CL-13]-Item classification identifier identification scheme identifier MUST be coded using one of the UNTDID 7143 list.", Location: d.Location(c0)})
	}
}

// contexte : ram:CountryID
func m101(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 17)
}

func r101(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-14] ((not(contains(normalize-space(.), ' ')) and contains(' 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-14", Flag: "fatal", Message: "[BR-CL-14]-Country codes in an invoice MUST be coded using ISO code list 3166-1", Location: d.Location(c0)})
	}
}

// contexte : ram:OriginTradeCountry/ram:ID
func m102(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool { p1681, ok := d.Parent(node); return ok && (ix.Code(p1681) == 151) }())
}

func r102(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-15] ((not(contains(normalize-space(.), ' ')) and contains(' 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-15", Flag: "fatal", Message: "[BR-CL-15]-Country codes in an invoice MUST be coded using ISO code list 3166-1", Location: d.Location(c0)})
	}
}

// contexte : ram:SpecifiedTradeSettlementPaymentMeans/ram:TypeCode
func m103(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool { p1682, ok := d.Parent(node); return ok && (ix.Code(p1682) == 8) }())
}

func r103(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-16] ((not(contains(normalize-space(.), ' ')) and contains(' 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30 31 32 33 34 35 36 37 38 39 40 41 42 43 44 45 46 47 48 49 50 51 52 53 54 55 56 57 58 59 60 61 62 63 64 65 66 67 68 69 70 74 75 76 77 78 91 92 93 94 95 96 97 98 ZZZ ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30 31 32 33 34 35 36 37 38 39 40 41 42 43 44 45 46 47 48 49 50 51 52 53 54 55 56 57 58 59 60 61 62 63 64 65 66 67 68 69 70 74 75 76 77 78 91 92 93 94 95 96 97 98 ZZZ ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-16", Flag: "fatal", Message: "[BR-CL-16]-Payment means in an invoice MUST be coded using UNTDID 4461 code list", Location: d.Location(c0)})
	}
}

// contexte : ram:CategoryTradeTax/ram:CategoryCode
func m104(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && func() bool { p1683, ok := d.Parent(node); return ok && (ix.Code(p1683) == 23) }())
}

func r104(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-17] ((not(contains(normalize-space(.), ' ')) and contains(' AE L M E S Z G O K B ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AE L M E S Z G O K B ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-17", Flag: "fatal", Message: "[BR-CL-17]-Invoice tax categories MUST be coded using UNCL 5305 code list", Location: d.Location(c0)})
	}
}

// contexte : ram:ApplicableTradeTax/ram:CategoryCode
func m105(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 24) && func() bool { p1684, ok := d.Parent(node); return ok && (ix.Code(p1684) == 54) }())
}

func r105(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-18] ((not(contains(normalize-space(.), ' ')) and contains(' AE L M E S Z G O K B ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AE L M E S Z G O K B ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-18", Flag: "fatal", Message: "[BR-CL-18]-Invoice tax categories MUST be coded using UNCL 5305 code list", Location: d.Location(c0)})
	}
}

// contexte : ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator = false()]/ram:ReasonCode
func m106(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p1685, ok := d.Parent(node)
		return ok && ((ix.Code(p1685) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1685, 18), func(n1686 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1686, 19) })), rt.BoolOpt(false), rt.Eq))
	}())
}

func r106(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-19] ((not(contains(normalize-space(.), ' ')) and contains(' 41 42 60 62 63 64 65 66 67 68 70 71 88 95 100 102 103 104 105 ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 41 42 60 62 63 64 65 66 67 68 70 71 88 95 100 102 103 104 105 ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-19", Flag: "fatal", Message: "[BR-CL-19]-Coded allowance reasons MUST belong to the UNCL 5189 code list", Location: d.Location(c0)})
	}
}

// contexte : ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator = true()]/ram:ReasonCode
func m107(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p1687, ok := d.Parent(node)
		return ok && ((ix.Code(p1687) == 20) && rt.AnyBool(d.Bools(rt.FlatMap(ix.Children(p1687, 18), func(n1688 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1688, 19) })), rt.BoolOpt(true), rt.Eq))
	}())
}

func r107(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-20] ((not(contains(normalize-space(.), ' ')) and contains(' AA AAA AAC AAD AAE AAF AAH AAI AAS AAT AAV AAY AAZ ABA ABB ABC ABD ABF ABK ABL ABN ABR ABS ABT ABU ACF ACG ACH ACI ACJ ACK ACL ACM ACS ADC ADE ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADT ADW ADY ADZ AEA AEB AEC AED AEF AEH AEI AEJ AEK AEL AEM AEN AEO AEP AES AET AEU AEV AEW AEX AEY AEZ AJ AU CA CAB CAD CAE CAF CAI CAJ CAK CAL CAM CAN CAO CAP CAQ CAR CAS CAT CAU CAV CAW CAX CAY CAZ CD CG CS CT DAB DAD DAC DAF DAG DAH DAI DAJ DAK DAL DAM DAN DAO DAP DAQ DL EG EP ER FAA FAB FAC FC FH FI GAA HAA HD HH IAA IAB ID IF IR IS KO L1 LA LAA LAB LF MAE MI ML NAA OA PA PAA PC PL PRV RAB RAC RAD RAF RE RF RH RV SA SAA SAD SAE SAI SG SH SM SU TAB TAC TT TV V1 V2 WH XAA YY ZZZ ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AA AAA AAC AAD AAE AAF AAH AAI AAS AAT AAV AAY AAZ ABA ABB ABC ABD ABF ABK ABL ABN ABR ABS ABT ABU ACF ACG ACH ACI ACJ ACK ACL ACM ACS ADC ADE ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADT ADW ADY ADZ AEA AEB AEC AED AEF AEH AEI AEJ AEK AEL AEM AEN AEO AEP AES AET AEU AEV AEW AEX AEY AEZ AJ AU CA CAB CAD CAE CAF CAI CAJ CAK CAL CAM CAN CAO CAP CAQ CAR CAS CAT CAU CAV CAW CAX CAY CAZ CD CG CS CT DAB DAD DAC DAF DAG DAH DAI DAJ DAK DAL DAM DAN DAO DAP DAQ DL EG EP ER FAA FAB FAC FC FH FI GAA HAA HD HH IAA IAB ID IF IR IS KO L1 LA LAA LAB LF MAE MI ML NAA OA PA PAA PC PL PRV RAB RAC RAD RAF RE RF RH RV SA SAA SAD SAE SAI SG SH SM SU TAB TAC TT TV V1 V2 WH XAA YY ZZZ ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-20", Flag: "fatal", Message: "[BR-CL-20]-Coded charge reasons MUST belong to the UNCL 7161 code list", Location: d.Location(c0)})
	}
}

// contexte : ram:SpecifiedTradeProduct/ram:GlobalID[@schemeID]
func m108(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 64) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && func() bool { p1689, ok := d.Parent(node); return ok && (ix.Code(p1689) == 59) }())
}

func r108(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-21] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-21", Flag: "fatal", Message: "[BR-CL-21]-Item standard identifier scheme identifier MUST belong to the ISO 6523 ICD code list", Location: d.Location(c0)})
	}
}

// contexte : ram:ExemptionReasonCode
func m109(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 78)
}

func r109(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-22] ((not(contains(normalize-space(.), ' ')) and contains(' VATEX-EU-79-C VATEX-EU-132 VATEX-EU-132-1A VATEX-EU-132-1B VATEX-EU-132-1C VATEX-EU-132-1D VATEX-EU-132-1E VATEX-EU-132-1F VATEX-EU-132-1G VATEX-EU-132-1H VATEX-EU-132-1I VATEX-EU-132-1J VATEX-EU-132-1K VATEX-EU-132-1L VATEX-EU-132-1M VATEX-EU-132-1N VATEX-EU-132-1O VATEX-EU-132-1P VATEX-EU-132-1Q VATEX-EU-135-1 VATEX-EU-143 VATEX-EU-143-1A VATEX-EU-143-1B VATEX-EU-143-1C VATEX-EU-143-1D VATEX-EU-143-1E VATEX-EU-143-1F VATEX-EU-143-1FA VATEX-EU-143-1G VATEX-EU-143-1H VATEX-EU-143-1I VATEX-EU-143-1J VATEX-EU-143-1K VATEX-EU-143-1L VATEX-EU-144 VATEX-EU-146-1E VATEX-EU-159 VATEX-EU-309 VATEX-EU-148 VATEX-EU-148-A VATEX-EU-148-B VATEX-EU-148-C VATEX-EU-148-D VATEX-EU-148-E VATEX-EU-148-F VATEX-EU-148-G VATEX-EU-151 VATEX-EU-151-1A VATEX-EU-151-1AA VATEX-EU-151-1B VATEX-EU-151-1C VATEX-EU-151-1D VATEX-EU-151-1E VATEX-EU-G VATEX-EU-O VATEX-EU-IC VATEX-EU-AE VATEX-EU-D VATEX-EU-F VATEX-EU-I VATEX-EU-J VATEX-FR-FRANCHISE VATEX-FR-CNWVAT VATEX-EU-153 VATEX-FR-CGI261-1 VATEX-FR-CGI261-2 VATEX-FR-CGI261-3 VATEX-FR-CGI261-4 VATEX-FR-CGI261-5 VATEX-FR-CGI261-7 VATEX-FR-CGI261-8 VATEX-FR-CGI261A VATEX-FR-CGI261B VATEX-FR-CGI261C-1 VATEX-FR-CGI261C-2 VATEX-FR-CGI261C-3 VATEX-FR-CGI261D-1 VATEX-FR-CGI261D-1BIS VATEX-FR-CGI261D-2 VATEX-FR-CGI261D-3 VATEX-FR-CGI261D-4 VATEX-FR-CGI261E-1 VATEX-FR-CGI261E-2 VATEX-FR-CGI277A VATEX-FR-CGI275 VATEX-FR-298SEXDECIESA VATEX-FR-CGI295 VATEX-FR-AE ', concat(' ', normalize-space(upper-case(.)), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" VATEX-EU-79-C VATEX-EU-132 VATEX-EU-132-1A VATEX-EU-132-1B VATEX-EU-132-1C VATEX-EU-132-1D VATEX-EU-132-1E VATEX-EU-132-1F VATEX-EU-132-1G VATEX-EU-132-1H VATEX-EU-132-1I VATEX-EU-132-1J VATEX-EU-132-1K VATEX-EU-132-1L VATEX-EU-132-1M VATEX-EU-132-1N VATEX-EU-132-1O VATEX-EU-132-1P VATEX-EU-132-1Q VATEX-EU-135-1 VATEX-EU-143 VATEX-EU-143-1A VATEX-EU-143-1B VATEX-EU-143-1C VATEX-EU-143-1D VATEX-EU-143-1E VATEX-EU-143-1F VATEX-EU-143-1FA VATEX-EU-143-1G VATEX-EU-143-1H VATEX-EU-143-1I VATEX-EU-143-1J VATEX-EU-143-1K VATEX-EU-143-1L VATEX-EU-144 VATEX-EU-146-1E VATEX-EU-159 VATEX-EU-309 VATEX-EU-148 VATEX-EU-148-A VATEX-EU-148-B VATEX-EU-148-C VATEX-EU-148-D VATEX-EU-148-E VATEX-EU-148-F VATEX-EU-148-G VATEX-EU-151 VATEX-EU-151-1A VATEX-EU-151-1AA VATEX-EU-151-1B VATEX-EU-151-1C VATEX-EU-151-1D VATEX-EU-151-1E VATEX-EU-G VATEX-EU-O VATEX-EU-IC VATEX-EU-AE VATEX-EU-D VATEX-EU-F VATEX-EU-I VATEX-EU-J VATEX-FR-FRANCHISE VATEX-FR-CNWVAT VATEX-EU-153 VATEX-FR-CGI261-1 VATEX-FR-CGI261-2 VATEX-FR-CGI261-3 VATEX-FR-CGI261-4 VATEX-FR-CGI261-5 VATEX-FR-CGI261-7 VATEX-FR-CGI261-8 VATEX-FR-CGI261A VATEX-FR-CGI261B VATEX-FR-CGI261C-1 VATEX-FR-CGI261C-2 VATEX-FR-CGI261C-3 VATEX-FR-CGI261D-1 VATEX-FR-CGI261D-1BIS VATEX-FR-CGI261D-2 VATEX-FR-CGI261D-3 VATEX-FR-CGI261D-4 VATEX-FR-CGI261E-1 VATEX-FR-CGI261E-2 VATEX-FR-CGI277A VATEX-FR-CGI275 VATEX-FR-298SEXDECIESA VATEX-FR-CGI295 VATEX-FR-AE ", (" "+rt.NormalizeSpace(rt.UpperCase(d.StringValue(c0)))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-22", Flag: "fatal", Message: "[BR-CL-22]-Tax exemption reason code identifier scheme identifier MUST belong to the CEF VATEX code list", Location: d.Location(c0)})
	}
}

// contexte : ram:BasisQuantity[@unitCode] | ram:BilledQuantity[@unitCode]
func m110(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 180) && rt.Exists(d.AttrSeq(node, "", "unitCode"))) || ((ix.Code(node) == 58) && rt.Exists(d.AttrSeq(node, "", "unitCode")))
}

func r110(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-23] ((not(contains(normalize-space(@unitCode), ' ')) and contains(' 10 11 13 14 15 20 21 22 23 24 25 27 28 33 34 35 37 38 40 41 56 57 58 59 60 61 74 77 80 81 85 87 89 91 1I 2A 2B 2C 2G 2H 2I 2J 2K 2L 2M 2N 2P 2Q 2R 2U 2X 2Y 2Z 3B 3C 4C 4G 4H 4K 4L 4M 4N 4O 4P 4Q 4R 4T 4U 4W 4X 5A 5B 5E 5J A10 A11 A12 A13 A14 A15 A16 A17 A18 A19 A2 A20 A21 A22 A23 A24 A26 A27 A28 A29 A3 A30 A31 A32 A33 A34 A35 A36 A37 A38 A39 A4 A40 A41 A42 A43 A44 A45 A47 A48 A49 A5 A53 A54 A55 A56 A59 A6 A68 A69 A7 A70 A71 A73 A74 A75 A76 A8 A84 A85 A86 A87 A88 A89 A9 A90 A91 A93 A94 A95 A96 A97 A98 A99 AA AB ACR ACT AD AE AH AI AK AL AMH AMP ANN APZ AQ AS ASM ASU ATM AWG AY AZ B1 B10 B11 B12 B13 B14 B15 B16 B17 B18 B19 B20 B21 B22 B23 B24 B25 B26 B27 B28 B29 B3 B30 B31 B32 B33 B34 B35 B4 B41 B42 B43 B44 B45 B46 B47 B48 B49 B50 B52 B53 B54 B55 B56 B57 B58 B59 B60 B61 B62 B63 B64 B66 B67 B68 B69 B7 B70 B71 B72 B73 B74 B75 B76 B77 B78 B79 B8 B80 B81 B82 B83 B84 B85 B86 B87 B88 B89 B90 B91 B92 B93 B94 B95 B96 B97 B98 B99 BAR BB BFT BHP BIL BLD BLL BP BPM BQL BTU BUA BUI C0 C10 C11 C12 C13 C14 C15 C16 C17 C18 C19 C20 C21 C22 C23 C24 C25 C26 C27 C28 C29 C3 C30 C31 C32 C33 C34 C35 C36 C37 C38 C39 C40 C41 C42 C43 C44 C45 C46 C47 C48 C49 C50 C51 C52 C53 C54 C55 C56 C57 C58 C59 C60 C61 C62 C63 C64 C65 C66 C67 C68 C69 C7 C70 C71 C72 C73 C74 C75 C76 C78 C79 C8 C80 C81 C82 C83 C84 C85 C86 C87 C88 C89 C9 C90 C91 C92 C93 C94 C95 C96 C97 C99 CCT CDL CEL CEN CG CGM CKG CLF CLT CMK CMQ CMT CNP CNT COU CTG CTM CTN CUR CWA CWI D03 D04 D1 D10 D11 D12 D13 D15 D16 D17 D18 D19 D2 D20 D21 D22 D23 D24 D25 D26 D27 D29 D30 D31 D32 D33 D34 D36 D41 D42 D43 D44 D45 D46 D47 D48 D49 D5 D50 D51 D52 D53 D54 D55 D56 D57 D58 D59 D6 D60 D61 D62 D63 D65 D68 D69 D73 D74 D77 D78 D80 D81 D82 D83 D85 D86 D87 D88 D89 D91 D93 D94 D95 DAA DAD DAY DB DBM DBW DD DEC DG DJ DLT DMA DMK DMO DMQ DMT DN DPC DPR DPT DRA DRI DRL DT DTN DWT DZN DZP E01 E07 E08 E09 E10 E12 E14 E15 E16 E17 E18 E19 E20 E21 E22 E23 E25 E27 E28 E30 E31 E32 E33 E34 E35 E36 E37 E38 E39 E4 E40 E41 E42 E43 E44 E45 E46 E47 E48 E49 E50 E51 E52 E53 E54 E55 E56 E57 E58 E59 E60 E61 E62 E63 E64 E65 E66 E67 E68 E69 E70 E71 E72 E73 E74 E75 E76 E77 E78 E79 E80 E81 E82 E83 E84 E85 E86 E87 E88 E89 E90 E91 E92 E93 E94 E95 E96 E97 E98 E99 EA EB EQ F01 F02 F03 F04 F05 F06 F07 F08 F10 F11 F12 F13 F14 F15 F16 F17 F18 F19 F20 F21 F22 F23 F24 F25 F26 F27 F28 F29 F30 F31 F32 F33 F34 F35 F36 F37 F38 F39 F40 F41 F42 F43 F44 F45 F46 F47 F48 F49 F50 F51 F52 F53 F54 F55 F56 F57 F58 F59 F60 F61 F62 F63 F64 F65 F66 F67 F68 F69 F70 F71 F72 F73 F74 F75 F76 F77 F78 F79 F80 F81 F82 F83 F84 F85 F86 F87 F88 F89 F90 F91 F92 F93 F94 F95 F96 F97 F98 F99 FAH FAR FBM FC FF FH FIT FL FNU FOT FP FR FS FTK FTQ G01 G04 G05 G06 G08 G09 G10 G11 G12 G13 G14 G15 G16 G17 G18 G19 G2 G20 G21 G23 G24 G25 G26 G27 G28 G29 G3 G30 G31 G32 G33 G34 G35 G36 G37 G38 G39 G40 G41 G42 G43 G44 G45 G46 G47 G48 G49 G50 G51 G52 G53 G54 G55 G56 G57 G58 G59 G60 G61 G62 G63 G64 G65 G66 G67 G68 G69 G70 G71 G72 G73 G74 G75 G76 G77 G78 G79 G80 G81 G82 G83 G84 G85 G86 G87 G88 G89 G90 G91 G92 G93 G94 G95 G96 G97 G98 G99 GB GBQ GDW GE GF GFI GGR GIA GIC GII GIP GJ GL GLD GLI GLL GM GO GP GQ GRM GRN GRO GV GWH H03 H04 H05 H06 H07 H08 H09 H10 H11 H12 H13 H14 H15 H16 H18 H19 H20 H21 H22 H23 H24 H25 H26 H27 H28 H29 H30 H31 H32 H33 H34 H35 H36 H37 H38 H39 H40 H41 H42 H43 H44 H45 H46 H47 H48 H49 H50 H51 H52 H53 H54 H55 H56 H57 H58 H59 H60 H61 H62 H63 H64 H65 H66 H67 H68 H69 H70 H71 H72 H73 H74 H75 H76 H77 H79 H80 H81 H82 H83 H84 H85 H87 H88 H89 H90 H91 H92 H93 H94 H95 H96 H98 H99 HA HAD HBA HBX HC HDW HEA HGM HH HIU HKM HLT HM HMO HMQ HMT HPA HTZ HUR HWE IA IE INH INK INQ ISD IU IUG IV J10 J12 J13 J14 J15 J16 J17 J18 J19 J2 J20 J21 J22 J23 J24 J25 J26 J27 J28 J29 J30 J31 J32 J33 J34 J35 J36 J38 J39 J40 J41 J42 J43 J44 J45 J46 J47 J48 J49 J50 J51 J52 J53 J54 J55 J56 J57 J58 J59 J60 J61 J62 J63 J64 J65 J66 J67 J68 J69 J70 J71 J72 J73 J74 J75 J76 J78 J79 J81 J82 J83 J84 J85 J87 J90 J91 J92 J93 J95 J96 J97 J98 J99 JE JK JM JNT JOU JPS JWL K1 K10 K11 K12 K13 K14 K15 K16 K17 K18 K19 K2 K20 K21 K22 K23 K26 K27 K28 K3 K30 K31 K32 K33 K34 K35 K36 K37 K38 K39 K40 K41 K42 K43 K45 K46 K47 K48 K49 K50 K51 K52 K53 K54 K55 K58 K59 K6 K60 K61 K62 K63 K64 K65 K66 K67 K68 K69 K70 K71 K73 K74 K75 K76 K77 K78 K79 K80 K81 K82 K83 K84 K85 K86 K87 K88 K89 K90 K91 K92 K93 K94 K95 K96 K97 K98 K99 KA KAT KB KBA KCC KDW KEL KGM KGS KHY KHZ KI KIC KIP KJ KJO KL KLK KLX KMA KMH KMK KMQ KMT KNI KNM KNS KNT KO KPA KPH KPO KPP KR KSD KSH KT KTN KUR KVA KVR KVT KW KWH KWN KWO KWS KWT KWY KX L10 L11 L12 L13 L14 L15 L16 L17 L18 L19 L2 L20 L21 L23 L24 L25 L26 L27 L28 L29 L30 L31 L32 L33 L34 L35 L36 L37 L38 L39 L40 L41 L42 L43 L44 L45 L46 L47 L48 L49 L50 L51 L52 L53 L54 L55 L56 L57 L58 L59 L60 L63 L64 L65 L66 L67 L68 L69 L70 L71 L72 L73 L74 L75 L76 L77 L78 L79 L80 L81 L82 L83 L84 L85 L86 L87 L88 L89 L90 L91 L92 L93 L94 L95 L96 L98 L99 LA LAC LBR LBT LD LEF LF LH LK LM LN LO LP LPA LR LS LTN LTR LUB LUM LUX LY M1 M10 M11 M12 M13 M14 M15 M16 M17 M18 M19 M20 M21 M22 M23 M24 M25 M26 M27 M29 M30 M31 M32 M33 M34 M35 M36 M37 M38 M39 M4 M40 M41 M42 M43 M44 M45 M46 M47 M48 M49 M5 M50 M51 M52 M53 M55 M56 M57 M58 M59 M60 M61 M62 M63 M64 M65 M66 M67 M68 M69 M7 M70 M71 M72 M73 M74 M75 M76 M77 M78 M79 M80 M81 M82 M83 M84 M85 M86 M87 M88 M89 M9 M90 M91 M92 M93 M94 M95 M96 M97 M98 M99 MAH MAL MAM MAR MAW MBE MBF MBR MC MCU MD MGM MHZ MIK MIL MIN MIO MIU MKD MKM MKW MLD MLT MMK MMQ MMT MND MNJ MON MPA MQD MQH MQM MQS MQW MRD MRM MRW MSK MTK MTQ MTR MTS MTZ MVA MWH N1 N10 N11 N12 N13 N14 N15 N16 N17 N18 N19 N20 N21 N22 N23 N24 N25 N26 N27 N28 N29 N3 N30 N31 N32 N33 N34 N35 N36 N37 N38 N39 N40 N41 N42 N43 N44 N45 N46 N47 N48 N49 N50 N51 N52 N53 N54 N55 N56 N57 N58 N59 N60 N61 N62 N63 N64 N65 N66 N67 N68 N69 N70 N71 N72 N73 N74 N75 N76 N77 N78 N79 N80 N81 N82 N83 N84 N85 N86 N87 N88 N89 N90 N91 N92 N93 N94 N95 N96 N97 N98 N99 NA NAR NCL NEW NF NIL NIU NL NM3 NMI NMP NPT NT NTU NU NX OA ODE ODG ODK ODM OHM ON ONZ OPM OT OZA OZI P1 P10 P11 P12 P13 P14 P15 P16 P17 P18 P19 P2 P20 P21 P22 P23 P24 P25 P26 P27 P28 P29 P30 P31 P32 P33 P34 P35 P36 P37 P38 P39 P40 P41 P42 P43 P44 P45 P46 P47 P48 P49 P5 P50 P51 P52 P53 P54 P55 P56 P57 P58 P59 P60 P61 P62 P63 P64 P65 P66 P67 P68 P69 P70 P71 P72 P73 P74 P75 P76 P77 P78 P79 P80 P81 P82 P83 P84 P85 P86 P87 P88 P89 P90 P91 P92 P93 P94 P95 P96 P97 P98 P99 PAL PD PFL PGL PI PLA PO PQ PR PS PTD PTI PTL PTN Q10 Q11 Q12 Q13 Q14 Q15 Q16 Q17 Q18 Q19 Q20 Q21 Q22 Q23 Q24 Q25 Q26 Q27 Q28 Q29 Q3 Q30 Q31 Q32 Q33 Q34 Q35 Q36 Q37 Q38 Q39 Q40 Q41 Q42 QA QAN QB QR QTD QTI QTL QTR R1 R9 RH RM ROM RP RPM RPS RT S3 S4 SAN SCO SCR SEC SET SG SIE SM3 SMI SQ SQR SR STC STI STK STL STN STW SW SX SYR T0 T3 TAH TAN TI TIC TIP TKM TMS TNE TP TPI TPR TQD TRL TST TTS U1 U2 UB UC VA VLT VP W2 WA WB WCD WE WEB WEE WG WHR WM WSD WTT X1 YDK YDQ YRD Z11 Z9 ZP ZZ X1A X1B X1D X1F X1G X1W X2C X3A X3H X43 X44 X4A X4B X4C X4D X4F X4G X4H X5H X5L X5M X6H X6P X7A X7B X8A X8B X8C XAA XAB XAC XAD XAE XAF XAG XAH XAI XAJ XAL XAM XAP XAT XAV XB4 XBA XBB XBC XBD XBE XBF XBG XBH XBI XBJ XBK XBL XBM XBN XBO XBP XBQ XBR XBS XBT XBU XBV XBW XBX XBY XBZ XCA XCB XCC XCD XCE XCF XCG XCH XCI XCJ XCK XCL XCM XCN XCO XCP XCQ XCR XCS XCT XCU XCV XCW XCX XCY XCZ XDA XDB XDC XDG XDH XDI XDJ XDK XDL XDM XDN XDP XDR XDS XDT XDU XDV XDW XDX XDY XEC XED XEE XEF XEG XEH XEI XEN XFB XFC XFD XFE XFI XFL XFO XFP XFR XFT XFW XFX XGB XGI XGL XGR XGU XGY XGZ XHA XHB XHC XHG XHN XHR XIA XIB XIC XID XIE XIF XIG XIH XIK XIL XIN XIZ XJB XJC XJG XJR XJT XJY XKG XKI XLE XLG XLT XLU XLV XLZ XMA XMB XMC XME XMR XMS XMT XMW XMX XNA XNE XNF XNG XNS XNT XNU XNV XO1 XO2 XO3 XO4 XO5 XO6 XO7 XO8 XO9 XOA XOB XOC XOD XOE XOF XOG XOH XOI XOJ XOK XOL XOM XON XOP XOQ XOR XOS XOT XOU XOV XOW XOX XOY XOZ XP1 XP2 XP3 XP4 XPA XPB XPC XPD XPE XPF XPG XPH XPI XPJ XPK XPL XPN XPO XPP XPR XPT XPU XPV XPX XPY XPZ XQA XQB XQC XQD XQF XQG XQH XQJ XQK XQL XQM XQN XQP XQQ XQR XQS XRD XRG XRJ XRK XRL XRO XRT XRZ XSA XSB XSC XSD XSE XSH XSI XSK XSL XSM XSO XSP XSS XST XSU XSV XSW XSX XSY XSZ XT1 XTB XTC XTD XTE XTG XTI XTK XTL XTN XTO XTR XTS XTT XTU XTV XTW XTY XTZ XUC XUN XVA XVG XVI XVK XVL XVN XVO XVP XVQ XVR XVS XVY XWA XWB XWC XWD XWF XWG XWH XWJ XWK XWL XWM XWN XWP XWQ XWR XWS XWT XWU XWV XWW XWX XWY XWZ XXA XXB XXC XXD XXF XXG XXH XXJ XXK XYA XYB XYC XYD XYF XYG XYH XYJ XYK XYL XYM XYN XYP XYQ XYR XYS XYT XYV XYW XYX XYY XYZ XZA XZB XZC XZD XZF XZG XZH XZJ XZK XZL XZM XZN XZP XZQ XZR XZS XZT XZU XZV XZW XZX XZY XZZ ', concat(' ', normalize-space(@unitCode), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "unitCode"))), " ") && strings.Contains(" 10 11 13 14 15 20 21 22 23 24 25 27 28 33 34 35 37 38 40 41 56 57 58 59 60 61 74 77 80 81 85 87 89 91 1I 2A 2B 2C 2G 2H 2I 2J 2K 2L 2M 2N 2P 2Q 2R 2U 2X 2Y 2Z 3B 3C 4C 4G 4H 4K 4L 4M 4N 4O 4P 4Q 4R 4T 4U 4W 4X 5A 5B 5E 5J A10 A11 A12 A13 A14 A15 A16 A17 A18 A19 A2 A20 A21 A22 A23 A24 A26 A27 A28 A29 A3 A30 A31 A32 A33 A34 A35 A36 A37 A38 A39 A4 A40 A41 A42 A43 A44 A45 A47 A48 A49 A5 A53 A54 A55 A56 A59 A6 A68 A69 A7 A70 A71 A73 A74 A75 A76 A8 A84 A85 A86 A87 A88 A89 A9 A90 A91 A93 A94 A95 A96 A97 A98 A99 AA AB ACR ACT AD AE AH AI AK AL AMH AMP ANN APZ AQ AS ASM ASU ATM AWG AY AZ B1 B10 B11 B12 B13 B14 B15 B16 B17 B18 B19 B20 B21 B22 B23 B24 B25 B26 B27 B28 B29 B3 B30 B31 B32 B33 B34 B35 B4 B41 B42 B43 B44 B45 B46 B47 B48 B49 B50 B52 B53 B54 B55 B56 B57 B58 B59 B60 B61 B62 B63 B64 B66 B67 B68 B69 B7 B70 B71 B72 B73 B74 B75 B76 B77 B78 B79 B8 B80 B81 B82 B83 B84 B85 B86 B87 B88 B89 B90 B91 B92 B93 B94 B95 B96 B97 B98 B99 BAR BB BFT BHP BIL BLD BLL BP BPM BQL BTU BUA BUI C0 C10 C11 C12 C13 C14 C15 C16 C17 C18 C19 C20 C21 C22 C23 C24 C25 C26 C27 C28 C29 C3 C30 C31 C32 C33 C34 C35 C36 C37 C38 C39 C40 C41 C42 C43 C44 C45 C46 C47 C48 C49 C50 C51 C52 C53 C54 C55 C56 C57 C58 C59 C60 C61 C62 C63 C64 C65 C66 C67 C68 C69 C7 C70 C71 C72 C73 C74 C75 C76 C78 C79 C8 C80 C81 C82 C83 C84 C85 C86 C87 C88 C89 C9 C90 C91 C92 C93 C94 C95 C96 C97 C99 CCT CDL CEL CEN CG CGM CKG CLF CLT CMK CMQ CMT CNP CNT COU CTG CTM CTN CUR CWA CWI D03 D04 D1 D10 D11 D12 D13 D15 D16 D17 D18 D19 D2 D20 D21 D22 D23 D24 D25 D26 D27 D29 D30 D31 D32 D33 D34 D36 D41 D42 D43 D44 D45 D46 D47 D48 D49 D5 D50 D51 D52 D53 D54 D55 D56 D57 D58 D59 D6 D60 D61 D62 D63 D65 D68 D69 D73 D74 D77 D78 D80 D81 D82 D83 D85 D86 D87 D88 D89 D91 D93 D94 D95 DAA DAD DAY DB DBM DBW DD DEC DG DJ DLT DMA DMK DMO DMQ DMT DN DPC DPR DPT DRA DRI DRL DT DTN DWT DZN DZP E01 E07 E08 E09 E10 E12 E14 E15 E16 E17 E18 E19 E20 E21 E22 E23 E25 E27 E28 E30 E31 E32 E33 E34 E35 E36 E37 E38 E39 E4 E40 E41 E42 E43 E44 E45 E46 E47 E48 E49 E50 E51 E52 E53 E54 E55 E56 E57 E58 E59 E60 E61 E62 E63 E64 E65 E66 E67 E68 E69 E70 E71 E72 E73 E74 E75 E76 E77 E78 E79 E80 E81 E82 E83 E84 E85 E86 E87 E88 E89 E90 E91 E92 E93 E94 E95 E96 E97 E98 E99 EA EB EQ F01 F02 F03 F04 F05 F06 F07 F08 F10 F11 F12 F13 F14 F15 F16 F17 F18 F19 F20 F21 F22 F23 F24 F25 F26 F27 F28 F29 F30 F31 F32 F33 F34 F35 F36 F37 F38 F39 F40 F41 F42 F43 F44 F45 F46 F47 F48 F49 F50 F51 F52 F53 F54 F55 F56 F57 F58 F59 F60 F61 F62 F63 F64 F65 F66 F67 F68 F69 F70 F71 F72 F73 F74 F75 F76 F77 F78 F79 F80 F81 F82 F83 F84 F85 F86 F87 F88 F89 F90 F91 F92 F93 F94 F95 F96 F97 F98 F99 FAH FAR FBM FC FF FH FIT FL FNU FOT FP FR FS FTK FTQ G01 G04 G05 G06 G08 G09 G10 G11 G12 G13 G14 G15 G16 G17 G18 G19 G2 G20 G21 G23 G24 G25 G26 G27 G28 G29 G3 G30 G31 G32 G33 G34 G35 G36 G37 G38 G39 G40 G41 G42 G43 G44 G45 G46 G47 G48 G49 G50 G51 G52 G53 G54 G55 G56 G57 G58 G59 G60 G61 G62 G63 G64 G65 G66 G67 G68 G69 G70 G71 G72 G73 G74 G75 G76 G77 G78 G79 G80 G81 G82 G83 G84 G85 G86 G87 G88 G89 G90 G91 G92 G93 G94 G95 G96 G97 G98 G99 GB GBQ GDW GE GF GFI GGR GIA GIC GII GIP GJ GL GLD GLI GLL GM GO GP GQ GRM GRN GRO GV GWH H03 H04 H05 H06 H07 H08 H09 H10 H11 H12 H13 H14 H15 H16 H18 H19 H20 H21 H22 H23 H24 H25 H26 H27 H28 H29 H30 H31 H32 H33 H34 H35 H36 H37 H38 H39 H40 H41 H42 H43 H44 H45 H46 H47 H48 H49 H50 H51 H52 H53 H54 H55 H56 H57 H58 H59 H60 H61 H62 H63 H64 H65 H66 H67 H68 H69 H70 H71 H72 H73 H74 H75 H76 H77 H79 H80 H81 H82 H83 H84 H85 H87 H88 H89 H90 H91 H92 H93 H94 H95 H96 H98 H99 HA HAD HBA HBX HC HDW HEA HGM HH HIU HKM HLT HM HMO HMQ HMT HPA HTZ HUR HWE IA IE INH INK INQ ISD IU IUG IV J10 J12 J13 J14 J15 J16 J17 J18 J19 J2 J20 J21 J22 J23 J24 J25 J26 J27 J28 J29 J30 J31 J32 J33 J34 J35 J36 J38 J39 J40 J41 J42 J43 J44 J45 J46 J47 J48 J49 J50 J51 J52 J53 J54 J55 J56 J57 J58 J59 J60 J61 J62 J63 J64 J65 J66 J67 J68 J69 J70 J71 J72 J73 J74 J75 J76 J78 J79 J81 J82 J83 J84 J85 J87 J90 J91 J92 J93 J95 J96 J97 J98 J99 JE JK JM JNT JOU JPS JWL K1 K10 K11 K12 K13 K14 K15 K16 K17 K18 K19 K2 K20 K21 K22 K23 K26 K27 K28 K3 K30 K31 K32 K33 K34 K35 K36 K37 K38 K39 K40 K41 K42 K43 K45 K46 K47 K48 K49 K50 K51 K52 K53 K54 K55 K58 K59 K6 K60 K61 K62 K63 K64 K65 K66 K67 K68 K69 K70 K71 K73 K74 K75 K76 K77 K78 K79 K80 K81 K82 K83 K84 K85 K86 K87 K88 K89 K90 K91 K92 K93 K94 K95 K96 K97 K98 K99 KA KAT KB KBA KCC KDW KEL KGM KGS KHY KHZ KI KIC KIP KJ KJO KL KLK KLX KMA KMH KMK KMQ KMT KNI KNM KNS KNT KO KPA KPH KPO KPP KR KSD KSH KT KTN KUR KVA KVR KVT KW KWH KWN KWO KWS KWT KWY KX L10 L11 L12 L13 L14 L15 L16 L17 L18 L19 L2 L20 L21 L23 L24 L25 L26 L27 L28 L29 L30 L31 L32 L33 L34 L35 L36 L37 L38 L39 L40 L41 L42 L43 L44 L45 L46 L47 L48 L49 L50 L51 L52 L53 L54 L55 L56 L57 L58 L59 L60 L63 L64 L65 L66 L67 L68 L69 L70 L71 L72 L73 L74 L75 L76 L77 L78 L79 L80 L81 L82 L83 L84 L85 L86 L87 L88 L89 L90 L91 L92 L93 L94 L95 L96 L98 L99 LA LAC LBR LBT LD LEF LF LH LK LM LN LO LP LPA LR LS LTN LTR LUB LUM LUX LY M1 M10 M11 M12 M13 M14 M15 M16 M17 M18 M19 M20 M21 M22 M23 M24 M25 M26 M27 M29 M30 M31 M32 M33 M34 M35 M36 M37 M38 M39 M4 M40 M41 M42 M43 M44 M45 M46 M47 M48 M49 M5 M50 M51 M52 M53 M55 M56 M57 M58 M59 M60 M61 M62 M63 M64 M65 M66 M67 M68 M69 M7 M70 M71 M72 M73 M74 M75 M76 M77 M78 M79 M80 M81 M82 M83 M84 M85 M86 M87 M88 M89 M9 M90 M91 M92 M93 M94 M95 M96 M97 M98 M99 MAH MAL MAM MAR MAW MBE MBF MBR MC MCU MD MGM MHZ MIK MIL MIN MIO MIU MKD MKM MKW MLD MLT MMK MMQ MMT MND MNJ MON MPA MQD MQH MQM MQS MQW MRD MRM MRW MSK MTK MTQ MTR MTS MTZ MVA MWH N1 N10 N11 N12 N13 N14 N15 N16 N17 N18 N19 N20 N21 N22 N23 N24 N25 N26 N27 N28 N29 N3 N30 N31 N32 N33 N34 N35 N36 N37 N38 N39 N40 N41 N42 N43 N44 N45 N46 N47 N48 N49 N50 N51 N52 N53 N54 N55 N56 N57 N58 N59 N60 N61 N62 N63 N64 N65 N66 N67 N68 N69 N70 N71 N72 N73 N74 N75 N76 N77 N78 N79 N80 N81 N82 N83 N84 N85 N86 N87 N88 N89 N90 N91 N92 N93 N94 N95 N96 N97 N98 N99 NA NAR NCL NEW NF NIL NIU NL NM3 NMI NMP NPT NT NTU NU NX OA ODE ODG ODK ODM OHM ON ONZ OPM OT OZA OZI P1 P10 P11 P12 P13 P14 P15 P16 P17 P18 P19 P2 P20 P21 P22 P23 P24 P25 P26 P27 P28 P29 P30 P31 P32 P33 P34 P35 P36 P37 P38 P39 P40 P41 P42 P43 P44 P45 P46 P47 P48 P49 P5 P50 P51 P52 P53 P54 P55 P56 P57 P58 P59 P60 P61 P62 P63 P64 P65 P66 P67 P68 P69 P70 P71 P72 P73 P74 P75 P76 P77 P78 P79 P80 P81 P82 P83 P84 P85 P86 P87 P88 P89 P90 P91 P92 P93 P94 P95 P96 P97 P98 P99 PAL PD PFL PGL PI PLA PO PQ PR PS PTD PTI PTL PTN Q10 Q11 Q12 Q13 Q14 Q15 Q16 Q17 Q18 Q19 Q20 Q21 Q22 Q23 Q24 Q25 Q26 Q27 Q28 Q29 Q3 Q30 Q31 Q32 Q33 Q34 Q35 Q36 Q37 Q38 Q39 Q40 Q41 Q42 QA QAN QB QR QTD QTI QTL QTR R1 R9 RH RM ROM RP RPM RPS RT S3 S4 SAN SCO SCR SEC SET SG SIE SM3 SMI SQ SQR SR STC STI STK STL STN STW SW SX SYR T0 T3 TAH TAN TI TIC TIP TKM TMS TNE TP TPI TPR TQD TRL TST TTS U1 U2 UB UC VA VLT VP W2 WA WB WCD WE WEB WEE WG WHR WM WSD WTT X1 YDK YDQ YRD Z11 Z9 ZP ZZ X1A X1B X1D X1F X1G X1W X2C X3A X3H X43 X44 X4A X4B X4C X4D X4F X4G X4H X5H X5L X5M X6H X6P X7A X7B X8A X8B X8C XAA XAB XAC XAD XAE XAF XAG XAH XAI XAJ XAL XAM XAP XAT XAV XB4 XBA XBB XBC XBD XBE XBF XBG XBH XBI XBJ XBK XBL XBM XBN XBO XBP XBQ XBR XBS XBT XBU XBV XBW XBX XBY XBZ XCA XCB XCC XCD XCE XCF XCG XCH XCI XCJ XCK XCL XCM XCN XCO XCP XCQ XCR XCS XCT XCU XCV XCW XCX XCY XCZ XDA XDB XDC XDG XDH XDI XDJ XDK XDL XDM XDN XDP XDR XDS XDT XDU XDV XDW XDX XDY XEC XED XEE XEF XEG XEH XEI XEN XFB XFC XFD XFE XFI XFL XFO XFP XFR XFT XFW XFX XGB XGI XGL XGR XGU XGY XGZ XHA XHB XHC XHG XHN XHR XIA XIB XIC XID XIE XIF XIG XIH XIK XIL XIN XIZ XJB XJC XJG XJR XJT XJY XKG XKI XLE XLG XLT XLU XLV XLZ XMA XMB XMC XME XMR XMS XMT XMW XMX XNA XNE XNF XNG XNS XNT XNU XNV XO1 XO2 XO3 XO4 XO5 XO6 XO7 XO8 XO9 XOA XOB XOC XOD XOE XOF XOG XOH XOI XOJ XOK XOL XOM XON XOP XOQ XOR XOS XOT XOU XOV XOW XOX XOY XOZ XP1 XP2 XP3 XP4 XPA XPB XPC XPD XPE XPF XPG XPH XPI XPJ XPK XPL XPN XPO XPP XPR XPT XPU XPV XPX XPY XPZ XQA XQB XQC XQD XQF XQG XQH XQJ XQK XQL XQM XQN XQP XQQ XQR XQS XRD XRG XRJ XRK XRL XRO XRT XRZ XSA XSB XSC XSD XSE XSH XSI XSK XSL XSM XSO XSP XSS XST XSU XSV XSW XSX XSY XSZ XT1 XTB XTC XTD XTE XTG XTI XTK XTL XTN XTO XTR XTS XTT XTU XTV XTW XTY XTZ XUC XUN XVA XVG XVI XVK XVL XVN XVO XVP XVQ XVR XVS XVY XWA XWB XWC XWD XWF XWG XWH XWJ XWK XWL XWM XWN XWP XWQ XWR XWS XWT XWU XWV XWW XWX XWY XWZ XXA XXB XXC XXD XXF XXG XXH XXJ XXK XYA XYB XYC XYD XYF XYG XYH XYJ XYK XYL XYM XYN XYP XYQ XYR XYS XYT XYV XYW XYX XYY XYZ XZA XZB XZC XZD XZF XZG XZH XZJ XZK XZL XZM XZN XZP XZQ XZR XZS XZT XZU XZV XZW XZX XZY XZZ ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "unitCode")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-23", Flag: "fatal", Message: "[BR-CL-23]-Unit code MUST be coded according to the UN/ECE Recommendation 20 with Rec 21 extension", Location: d.Location(c0)})
	}
}

// contexte : ram:AttachmentBinaryObject[@mimeCode]
func m111(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 275) && rt.Exists(d.AttrSeq(node, "", "mimeCode")))
}

func r111(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-24] ((@mimeCode = 'application/pdf' or @mimeCode  = 'image/png' or @mimeCode  = 'image/jpeg' or @mimeCode  = 'text/csv' or @mimeCode  = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' or @mimeCode  = 'application/vnd.oasis.opendocument.spreadsheet'))
	if !(((((rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "application/pdf", rt.Eq) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "image/png", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "image/jpeg", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "text/csv", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "application/vnd.oasis.opendocument.spreadsheet", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-24", Flag: "fatal", Message: "[BR-CL-24]-For Mime code in attribute use MIMEMediaType.", Location: d.Location(c0)})
	}
}

// contexte : ram:URIUniversalCommunication/ram:URIID[@schemeID]
func m112(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 53) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && func() bool { p1690, ok := d.Parent(node); return ok && (ix.Code(p1690) == 52) }())
}

func r112(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-25] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0007 0009 0037 0060 0088 0096 0097 0106 0130 0135 0142 0147 0151 0154 0158 0170 0177 0183 0184 0188 0190 0191 0192 0193 0194 0195 0196 0198 0199 0200 0201 0202 0203 0204 0205 0208 0209 0210 0211 0212 0213 0215 0216 0217 0218 0219 0220 0221 0225 0230 0235 0240 0244 0242 0245 0246 0248 9910 9913 9914 9915 9918 9919 9920 9922 9923 9924 9925 9926 9927 9928 9929 9930 9931 9932 9933 9934 9935 9936 9937 9938 9939 9940 9941 9942 9943 9944 9945 9946 9947 9948 9949 9950 9951 9952 9953 9957 9959 AN AQ AS AU EM ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0007 0009 0037 0060 0088 0096 0097 0106 0130 0135 0142 0147 0151 0154 0158 0170 0177 0183 0184 0188 0190 0191 0192 0193 0194 0195 0196 0198 0199 0200 0201 0202 0203 0204 0205 0208 0209 0210 0211 0212 0213 0215 0216 0217 0218 0219 0220 0221 0225 0230 0235 0240 0244 0242 0245 0246 0248 9910 9913 9914 9915 9918 9919 9920 9922 9923 9924 9925 9926 9927 9928 9929 9930 9931 9932 9933 9934 9935 9936 9937 9938 9939 9940 9941 9942 9943 9944 9945 9946 9947 9948 9949 9950 9951 9952 9953 9957 9959 AN AQ AS AU EM ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-25", Flag: "fatal", Message: "[BR-CL-25]-Endpoint identifier scheme identifier MUST belong to the CEF EAS code list", Location: d.Location(c0)})
	}
}

// contexte : ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty/ram:GlobalID[@schemeID]
func m113(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 64) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && func() bool {
		p1691, ok := d.Parent(node)
		return ok && ((ix.Code(p1691) == 15) && func() bool { p1692, ok := d.Parent(p1691); return ok && (ix.Code(p1692) == 12) }())
	}())
}

func r113(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-26] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-26", Flag: "fatal", Message: "[BR-CL-26]-Delivery location identifier scheme identifier MUST belong to the ISO 6523 ICD code list", Location: d.Location(c0)})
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
		if m22(d, ix, g, n) {
			r22(d, ix, g, n, out)
		}
	case 7:
		if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		}
	case 8:
		if m17(d, ix, g, n) {
			r17(d, ix, g, n, out)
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
		} else if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		} else if m12(d, ix, g, n) {
			r12(d, ix, g, n, out)
		}
	case 23:
		if m24(d, ix, g, n) {
			r24(d, ix, g, n, out)
		} else if m25(d, ix, g, n) {
			r25(d, ix, g, n, out)
		} else if m29(d, ix, g, n) {
			r29(d, ix, g, n, out)
		} else if m30(d, ix, g, n) {
			r30(d, ix, g, n, out)
		} else if m33(d, ix, g, n) {
			r33(d, ix, g, n, out)
		} else if m34(d, ix, g, n) {
			r34(d, ix, g, n, out)
		} else if m36(d, ix, g, n) {
			r36(d, ix, g, n, out)
		} else if m37(d, ix, g, n) {
			r37(d, ix, g, n, out)
		} else if m40(d, ix, g, n) {
			r40(d, ix, g, n, out)
		} else if m41(d, ix, g, n) {
			r41(d, ix, g, n, out)
		} else if m44(d, ix, g, n) {
			r44(d, ix, g, n, out)
		} else if m45(d, ix, g, n) {
			r45(d, ix, g, n, out)
		} else if m48(d, ix, g, n) {
			r48(d, ix, g, n, out)
		} else if m49(d, ix, g, n) {
			r49(d, ix, g, n, out)
		} else if m53(d, ix, g, n) {
			r53(d, ix, g, n, out)
		} else if m54(d, ix, g, n) {
			r54(d, ix, g, n, out)
		} else if m56(d, ix, g, n) {
			r56(d, ix, g, n, out)
		} else if m57(d, ix, g, n) {
			r57(d, ix, g, n, out)
		}
	case 24:
		if m23(d, ix, g, n) {
			r23(d, ix, g, n, out)
		} else if m35(d, ix, g, n) {
			r35(d, ix, g, n, out)
		} else if m39(d, ix, g, n) {
			r39(d, ix, g, n, out)
		} else if m43(d, ix, g, n) {
			r43(d, ix, g, n, out)
		} else if m51(d, ix, g, n) {
			r51(d, ix, g, n, out)
		} else if m55(d, ix, g, n) {
			r55(d, ix, g, n, out)
		}
	case 28:
		if m8(d, ix, g, n) {
			r8(d, ix, g, n, out)
		}
	case 34:
		if m21(d, ix, g, n) {
			r21(d, ix, g, n, out)
		}
	case 36:
		if m10(d, ix, g, n) {
			r10(d, ix, g, n, out)
		}
	case 49:
		if m19(d, ix, g, n) {
			r19(d, ix, g, n, out)
		}
	case 54:
		if m26(d, ix, g, n) {
			r26(d, ix, g, n, out)
		} else if m27(d, ix, g, n) {
			r27(d, ix, g, n, out)
		} else if m28(d, ix, g, n) {
			r28(d, ix, g, n, out)
		} else if m31(d, ix, g, n) {
			r31(d, ix, g, n, out)
		} else if m32(d, ix, g, n) {
			r32(d, ix, g, n, out)
		} else if m38(d, ix, g, n) {
			r38(d, ix, g, n, out)
		} else if m42(d, ix, g, n) {
			r42(d, ix, g, n, out)
		} else if m46(d, ix, g, n) {
			r46(d, ix, g, n, out)
		} else if m47(d, ix, g, n) {
			r47(d, ix, g, n, out)
		} else if m50(d, ix, g, n) {
			r50(d, ix, g, n, out)
		} else if m52(d, ix, g, n) {
			r52(d, ix, g, n, out)
		} else if m58(d, ix, g, n) {
			r58(d, ix, g, n, out)
		} else if m59(d, ix, g, n) {
			r59(d, ix, g, n, out)
		}
	case 65:
		if m13(d, ix, g, n) {
			r13(d, ix, g, n, out)
		} else if m14(d, ix, g, n) {
			r14(d, ix, g, n, out)
		}
	case 68:
		if m15(d, ix, g, n) {
			r15(d, ix, g, n, out)
		}
	case 71:
		if m16(d, ix, g, n) {
			r16(d, ix, g, n, out)
		}
	case 73:
		if m18(d, ix, g, n) {
			r18(d, ix, g, n, out)
		}
	case 75:
		if m20(d, ix, g, n) {
			r20(d, ix, g, n, out)
		}
	}
	// pattern "EN16931-CII-Syntax"
	switch code {
	case 6:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m79(d, ix, g, n) {
			r79(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 8:
		if m60(d, ix, g, n) {
			r60(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 9:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m81(d, ix, g, n) {
			r81(d, ix, g, n, out)
		} else if m82(d, ix, g, n) {
			r82(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 12:
		if m74(d, ix, g, n) {
			r74(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 14:
		if m77(d, ix, g, n) {
			r77(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 16:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		} else if m89(d, ix, g, n) {
			r89(d, ix, g, n, out)
		}
	case 20:
		if m69(d, ix, g, n) {
			r69(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 21:
		if m75(d, ix, g, n) {
			r75(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 24:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m83(d, ix, g, n) {
			r83(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 28:
		if m76(d, ix, g, n) {
			r76(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 36:
		if m64(d, ix, g, n) {
			r64(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 37:
		if m72(d, ix, g, n) {
			r72(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 43:
		if m61(d, ix, g, n) {
			r61(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 45:
		if m62(d, ix, g, n) {
			r62(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 47:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		} else if m90(d, ix, g, n) {
			r90(d, ix, g, n, out)
		}
	case 48:
		if m73(d, ix, g, n) {
			r73(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 55:
		if m65(d, ix, g, n) {
			r65(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 56:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m79(d, ix, g, n) {
			r79(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 57:
		if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 59:
		if m66(d, ix, g, n) {
			r66(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 60:
		if m68(d, ix, g, n) {
			r68(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 65:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		}
	case 68:
		if m67(d, ix, g, n) {
			r67(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 103:
		if m63(d, ix, g, n) {
			r63(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 177:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 334:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m79(d, ix, g, n) {
			r79(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	default:
		if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	}
	// pattern "EN16931-Codes"
	switch code {
	case 2:
		if m100(d, ix, g, n) {
			r100(d, ix, g, n, out)
		}
	case 6:
		if m99(d, ix, g, n) {
			r99(d, ix, g, n, out)
		} else if m102(d, ix, g, n) {
			r102(d, ix, g, n, out)
		}
	case 9:
		if m91(d, ix, g, n) {
			r91(d, ix, g, n, out)
		} else if m103(d, ix, g, n) {
			r103(d, ix, g, n, out)
		}
	case 17:
		if m101(d, ix, g, n) {
			r101(d, ix, g, n, out)
		}
	case 24:
		if m104(d, ix, g, n) {
			r104(d, ix, g, n, out)
		} else if m105(d, ix, g, n) {
			r105(d, ix, g, n, out)
		}
	case 26:
		if m106(d, ix, g, n) {
			r106(d, ix, g, n, out)
		} else if m107(d, ix, g, n) {
			r107(d, ix, g, n, out)
		}
	case 33:
		if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		}
	case 34:
		if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		}
	case 35:
		if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 53:
		if m112(d, ix, g, n) {
			r112(d, ix, g, n, out)
		}
	case 58:
		if m110(d, ix, g, n) {
			r110(d, ix, g, n, out)
		}
	case 64:
		if m98(d, ix, g, n) {
			r98(d, ix, g, n, out)
		} else if m108(d, ix, g, n) {
			r108(d, ix, g, n, out)
		} else if m113(d, ix, g, n) {
			r113(d, ix, g, n, out)
		}
	case 78:
		if m109(d, ix, g, n) {
			r109(d, ix, g, n, out)
		}
	case 83:
		if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		}
	case 114:
		if m97(d, ix, g, n) {
			r97(d, ix, g, n, out)
		}
	case 180:
		if m110(d, ix, g, n) {
			r110(d, ix, g, n, out)
		}
	case 275:
		if m111(d, ix, g, n) {
			r111(d, ix, g, n, out)
		}
	case 336:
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
