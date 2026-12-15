// Code généré par sch2go — NE PAS MODIFIER.

package en16931ubl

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
	AssertsTotal    = 982
	AssertsCompiled = 982
)

// Unsupported liste ce que le générateur n'a pas pu traduire.
var Unsupported = []rt.Unsupported{}

// nameCode : code entier de chaque nom qualifié utilisé par les règles.
func nameCode(ns, local string) uint16 {
	switch local {
	case "AccountFormatCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 236
		}
	case "AccountTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 235
		}
	case "AccountingContact":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 193
		}
	case "AccountingCost":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 269
		}
	case "AccountingCostCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 94
		}
	case "AccountingCustomerParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 5
		}
	case "AccountingSupplierParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 41
		}
	case "ActualDeliveryDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 55
		}
	case "ActualDeliveryTime":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 204
		}
	case "AdditionalAccountID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 139
		}
	case "AdditionalDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 1
		}
	case "AdditionalInformation":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 298
		}
	case "AdditionalItemIdentification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 310
		}
	case "AdditionalItemProperty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 64
		}
	case "Address":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 12
		}
	case "AddressFormatCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 148
		}
	case "AddressLine":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 81
		}
	case "AddressTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 147
		}
	case "AgentParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 188
		}
	case "AliasName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 234
		}
	case "AllowanceCharge":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 15
		}
	case "AllowanceChargeReason":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 22
		}
	case "AllowanceChargeReasonCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 23
		}
	case "AllowanceTotalAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 32
		}
	case "AlternativeDeliveryLocation":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 214
		}
	case "Amount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 19
		}
	case "Attachment":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 110
		}
	case "BarcodeSymbologyID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 304
		}
	case "BaseAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 24
		}
	case "BaseQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 351
		}
	case "BaseUnitMeasure":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 271
		}
	case "BillingReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 75
		}
	case "BillingReferenceLine":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 119
		}
	case "BlockName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 152
		}
	case "BrandName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 300
		}
	case "BuildingName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 153
		}
	case "BuildingNumber":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 154
		}
	case "BuyerContact":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 198
		}
	case "BuyerCustomerParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 199
		}
	case "BuyersItemIdentification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 302
		}
	case "CV2ID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 231
		}
	case "CalculationSequenceNumeric":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 281
		}
	case "CardAccount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 10
		}
	case "CardChipCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 232
		}
	case "CardTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 227
		}
	case "CargoTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 315
		}
	case "CarrierParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 217
		}
	case "CatalogueDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 311
		}
	case "CatalogueIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 296
		}
	case "CatalogueItemIdentification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 309
		}
	case "Certificate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 333
		}
	case "CharacterSetCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 133
		}
	case "ChargeIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 16
		}
	case "ChargeTotalAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 33
		}
	case "ChipApplicationID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 233
		}
	case "CitySubdivisionName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 160
		}
	case "ClassifiedTaxCategory":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 47
		}
	case "Clause":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 249
		}
	case "CommodityClassification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 67
		}
	case "CommodityCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 316
		}
	case "CompanyID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 50
		}
	case "CompanyLegalForm":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 196
		}
	case "CompanyLegalFormCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 176
		}
	case "CompanyLiquidationStatusCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 178
		}
	case "Conditions":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 209
		}
	case "Contact":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 184
		}
	case "ContractDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 124
		}
	case "CopyIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 88
		}
	case "CorporateRegistrationScheme":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 181
		}
	case "CorporateStockAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 179
		}
	case "Country":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 7
		}
	case "CountrySubentity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 210
		}
	case "CountrySubentityCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 161
		}
	case "CreditAccount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 240
		}
	case "CreditNote":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2" {
			return 18
		}
	case "CreditNoteDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 115
		}
	case "CreditNoteLine":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 31
		}
	case "CreditNoteTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 39
		}
	case "CreditedQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 57
		}
	case "CurrencyCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 172
		}
	case "CustomerAssignedAccountID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 138
		}
	case "CustomerReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 101
		}
	case "CustomizationID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 36
		}
	case "DataSendingCapability":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 140
		}
	case "DebitNoteDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 117
		}
	case "Delivery":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 14
		}
	case "DeliveryAddress":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 349
		}
	case "DeliveryContact":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 197
		}
	case "DeliveryLocation":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 13
		}
	case "DeliveryParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 84
		}
	case "DeliveryTerms":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 220
		}
	case "Department":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 156
		}
	case "Description":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 99
		}
	case "DescriptionCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 54
		}
	case "Despatch":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 219
		}
	case "DespatchContact":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 192
		}
	case "DespatchDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 120
		}
	case "DespatchLineReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 290
		}
	case "Dimension":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 334
		}
	case "District":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 163
		}
	case "DocumentCurrencyCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 40
		}
	case "DocumentDescription":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 82
		}
	case "DocumentHash":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 126
		}
	case "DocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 103
		}
	case "DocumentStatusCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 109
		}
	case "DocumentType":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 104
		}
	case "DocumentTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 83
		}
	case "DurationMeasure":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 98
		}
	case "EmbeddedDocumentBinaryObject":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 352
		}
	case "EncodingCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 132
		}
	case "EndDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 62
		}
	case "EndTime":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 97
		}
	case "EndpointID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 3
		}
	case "EstimatedDeliveryPeriod":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 216
		}
	case "ExchangeRate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 265
		}
	case "ExemptionReason":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 169
		}
	case "ExemptionReasonCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 168
		}
	case "ExpiryDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 128
		}
	case "ExpiryTime":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 129
		}
	case "ExtendedID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 303
		}
	case "ExternalReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 125
		}
	case "FileName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 134
		}
	case "FinancialAccount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 191
		}
	case "FinancialInstitution":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 239
		}
	case "FinancialInstitutionBranch":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 238
		}
	case "Floor":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 150
		}
	case "FormatCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 131
		}
	case "FreeOfChargeIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 286
		}
	case "FullyPaidSharesIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 180
		}
	case "HashAlgorithmMethod":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 127
		}
	case "HazardousItem":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 318
		}
	case "HazardousRiskIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 297
		}
	case "HeadOfficeParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 182
		}
	case "ID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 2
		}
	case "IdentificationCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 8
		}
	case "ImportanceCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 323
		}
	case "IndustryClassificationCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 145
		}
	case "InformationContentProviderParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 330
		}
	case "InformationURI":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 212
		}
	case "InhouseMail":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 155
		}
	case "InstallmentDueDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 261
		}
	case "InstructionID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 226
		}
	case "InstructionNote":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 348
		}
	case "Invoice":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2" {
			return 17
		}
	case "InvoiceDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 76
		}
	case "InvoiceLine":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 30
		}
	case "InvoicePeriod":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 53
		}
	case "InvoiceTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 38
		}
	case "InvoicedQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 56
		}
	case "InvoicingPartyReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 262
		}
	case "IssueDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 37
		}
	case "IssueNumberID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 230
		}
	case "IssueTime":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 90
		}
	case "IssuerID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 229
		}
	case "IssuerParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 112
		}
	case "Item":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 58
		}
	case "ItemClassificationCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 66
		}
	case "ItemInstance":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 332
		}
	case "ItemPriceExtension":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 343
		}
	case "ItemPropertyGroup":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 326
		}
	case "ItemPropertyRange":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 328
		}
	case "ItemSpecificationDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 312
		}
	case "JurisdictionRegionAddress":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 173
		}
	case "Keyword":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 299
		}
	case "Language":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 146
		}
	case "LanguageID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 106
		}
	case "LatestDeliveryDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 205
		}
	case "LatestDeliveryTime":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 206
		}
	case "LegalMonetaryTotal":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 25
		}
	case "LineCountNumeric":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 95
		}
	case "LineExtensionAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 26
		}
	case "LineID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 350
		}
	case "LineStatusCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 289
		}
	case "ListValue":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 324
		}
	case "LocaleCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 107
		}
	case "LocationCoordinate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 165
		}
	case "LocationTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 211
		}
	case "LogoReferenceID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 144
		}
	case "MandateTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 242
		}
	case "ManufacturerParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 329
		}
	case "ManufacturersItemIdentification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 308
		}
	case "MarkAttention":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 157
		}
	case "MarkAttentionIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 142
		}
	case "MarkCare":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 158
		}
	case "MarkCareIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 141
		}
	case "MaximumDeliveryUnit":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 222
		}
	case "MaximumPaidAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 244
		}
	case "MaximumPaymentInstructionsNumeric":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 243
		}
	case "MaximumQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 203
		}
	case "MeasurementDimension":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 306
		}
	case "MimeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 130
		}
	case "MinimumDeliveryUnit":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 221
		}
	case "MinimumQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 202
		}
	case "ModelName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 301
		}
	case "MultiplierFactorNumeric":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 341
		}
	case "Name":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 59
		}
	case "NameCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 319
		}
	case "NatureCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 314
		}
	case "NetworkID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 347
		}
	case "Note":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 69
		}
	case "NotifyParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 218
		}
	case "OrderLineReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 287
		}
	case "OrderReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 100
		}
	case "OrderTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 102
		}
	case "OrderableUnitFactorRate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 338
		}
	case "OriginAddress":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 331
		}
	case "OriginCountry":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 313
		}
	case "OriginatorDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 123
		}
	case "OriginatorParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 293
		}
	case "OtherCommunication":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 186
		}
	case "PackQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 294
		}
	case "PackSizeNumeric":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 295
		}
	case "Party":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 4
		}
	case "PartyIdentification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 72
		}
	case "PartyLegalEntity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 42
		}
	case "PartyName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 71
		}
	case "PartyTaxScheme":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 49
		}
	case "PayableAlternativeAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 284
		}
	case "PayableAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 29
		}
	case "PayableRoundingAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 35
		}
	case "PayeeFinancialAccount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 73
		}
	case "PayeeParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 70
		}
	case "PayerFinancialAccount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 247
		}
	case "PayerParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 246
		}
	case "PaymentAlternativeCurrencyCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 93
		}
	case "PaymentAlternativeExchangeRate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 277
		}
	case "PaymentChannelCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 225
		}
	case "PaymentCurrencyCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 92
		}
	case "PaymentDueDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 224
		}
	case "PaymentExchangeRate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 276
		}
	case "PaymentID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 346
		}
	case "PaymentMandate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 241
		}
	case "PaymentMeans":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 11
		}
	case "PaymentMeansCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 74
		}
	case "PaymentMeansID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 252
		}
	case "PaymentNote":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 237
		}
	case "PaymentPercent":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 257
		}
	case "PaymentPurposeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 285
		}
	case "PaymentReversalPeriod":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 248
		}
	case "PaymentTerms":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 251
		}
	case "PaymentTermsDetailsURI":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 260
		}
	case "PenaltyAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 259
		}
	case "PenaltyPeriod":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 264
		}
	case "PenaltySurchargePercent":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 256
		}
	case "PerUnitAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 270
		}
	case "Percent":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 78
		}
	case "Person":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 187
		}
	case "PhysicalAttribute":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 305
		}
	case "PhysicalLocation":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 166
		}
	case "PlotIdentification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 159
		}
	case "PostalAddress":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 6
		}
	case "Postbox":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 149
		}
	case "PowerOfAttorney":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 190
		}
	case "PrepaidAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 34
		}
	case "PrepaidIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 267
		}
	case "PrepaidPayment":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 266
		}
	case "PrepaidPaymentReferenceID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 253
		}
	case "Price":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 60
		}
	case "PriceAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 61
		}
	case "PriceChangeReason":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 335
		}
	case "PriceList":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 340
		}
	case "PriceType":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 337
		}
	case "PriceTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 336
		}
	case "PricingCurrencyCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 91
		}
	case "PricingExchangeRate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 275
		}
	case "PricingReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 292
		}
	case "PrimaryAccountNumberID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 9
		}
	case "ProfileExecutionID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 87
		}
	case "ProfileID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 344
		}
	case "ProjectReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 135
		}
	case "Quantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 201
		}
	case "RangeDimension":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 327
		}
	case "ReceiptDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 121
		}
	case "ReceiptLineReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 291
		}
	case "ReferenceEventCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 254
		}
	case "Region":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 162
		}
	case "RegistrationAddress":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 170
		}
	case "RegistrationDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 174
		}
	case "RegistrationExpirationDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 175
		}
	case "RegistrationName":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 43
		}
	case "ReleaseID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 207
		}
	case "ReminderDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 118
		}
	case "RequestedDeliveryPeriod":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 215
		}
	case "ResultOfVerification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 113
		}
	case "Room":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 151
		}
	case "RoundingAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 278
		}
	case "SalesOrderID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 345
		}
	case "SalesOrderLineID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 288
		}
	case "SelfBilledCreditNoteDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 116
		}
	case "SelfBilledInvoiceDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 114
		}
	case "SellerContact":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 194
		}
	case "SellerSupplierParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 200
		}
	case "SellersItemIdentification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 307
		}
	case "SequenceNumeric":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 268
		}
	case "ServiceProviderParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 189
		}
	case "SettlementDiscountAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 258
		}
	case "SettlementDiscountPercent":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 255
		}
	case "SettlementPeriod":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 263
		}
	case "ShareholderParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 183
		}
	case "Shipment":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 223
		}
	case "Signature":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 137
		}
	case "SignatureID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 245
		}
	case "SoleProprietorshipIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 177
		}
	case "StandardItemIdentification":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 68
		}
	case "StartDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 63
		}
	case "StartTime":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 96
		}
	case "StatementDocumentReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 122
		}
	case "SubInvoiceLine":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 342
		}
	case "SubsidiaryLocation":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 213
		}
	case "SupplierAssignedAccountID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 195
		}
	case "TaxAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 46
		}
	case "TaxCategory":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 20
		}
	case "TaxCurrencyCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 44
		}
	case "TaxEvidenceIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 279
		}
	case "TaxExchangeRate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 274
		}
	case "TaxExclusiveAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 27
		}
	case "TaxExemptionReason":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 79
		}
	case "TaxExemptionReasonCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 80
		}
	case "TaxIncludedIndicator":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 280
		}
	case "TaxInclusiveAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 28
		}
	case "TaxLevelCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 167
		}
	case "TaxPointDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 52
		}
	case "TaxRepresentativeParty":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 51
		}
	case "TaxScheme":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 21
		}
	case "TaxSubtotal":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 48
		}
	case "TaxTotal":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 45
		}
	case "TaxTypeCode":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 171
		}
	case "TaxableAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 77
		}
	case "Telefax":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 185
		}
	case "TestMethod":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 320
		}
	case "TierRange":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 272
		}
	case "TierRatePercent":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 273
		}
	case "TimezoneOffset":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 164
		}
	case "TrackingID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 208
		}
	case "TradeFinancing":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 250
		}
	case "TransactionConditions":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 317
		}
	case "TransactionCurrencyTaxAmount":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 282
		}
	case "UBLExtensions":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonExtensionComponents-2" {
			return 85
		}
	case "UBLVersionID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 86
		}
	case "UUID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 89
		}
	case "UsabilityPeriod":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 325
		}
	case "ValidityPeriod":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 111
		}
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 339
		}
	case "ValidityStartDate":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 228
		}
	case "Value":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 65
		}
	case "ValueQualifier":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 322
		}
	case "ValueQuantity":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 321
		}
	case "VersionID":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 108
		}
	case "WebsiteURI":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 143
		}
	case "WithholdingTaxTotal":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 283
		}
	case "WorkPhaseReference":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2" {
			return 136
		}
	case "XPath":
		if ns == "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2" {
			return 105
		}
	}
	return 0
}

type globals struct {
	d      *rt.Doc
	ix     *rt.Index
	h0v    []rt.Dec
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
	h127v  []rt.Node
	h127ok bool
	h128v  []rt.Node
	h128ok bool
	h129v  []rt.Node
	h129ok bool
	h130v  []rt.Node
	h130ok bool
	h131v  []rt.Node
	h131ok bool
	h132v  []rt.Node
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
	h169v  []rt.Node
	h169ok bool
	h170v  []rt.Node
	h170ok bool
	h171v  []rt.Node
	h171ok bool
	h172v  []rt.Node
	h172ok bool
	h173v  []rt.Node
	h173ok bool
	h174v  []rt.Node
	h174ok bool
	h175v  []string
	h175ok bool
	h176v  []string
	h176ok bool
	h177v  []string
	h177ok bool
	h178v  []string
	h178ok bool
	h179v  []rt.Node
	h179ok bool
	h180v  []string
	h180ok bool
	h181v  []rt.Node
	h181ok bool
	h182v  []string
	h182ok bool
	h183v  []string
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
	h189v  []string
	h189ok bool
	h190v  []string
	h190ok bool
	h191v  []string
	h191ok bool
	h192v  []string
	h192ok bool
	h193v  []string
	h193ok bool
	h194v  []rt.Node
	h194ok bool
	h195v  []string
	h195ok bool
	h196v  []string
	h196ok bool
	h197v  []string
	h197ok bool
	h198v  []string
	h198ok bool
	h199v  []string
	h199ok bool
	h200v  []string
	h200ok bool
	h201v  []string
	h201ok bool
	h202v  []string
	h202ok bool
	h203v  []string
	h203ok bool
	h204v  []string
	h204ok bool
	h205v  []string
	h205ok bool
	h206v  []string
	h206ok bool
	h207v  []string
	h207ok bool
	h208v  []string
	h208ok bool
	h209v  []string
	h209ok bool
	h210v  []string
	h210ok bool
	h211v  []string
	h211ok bool
	h212v  []string
	h212ok bool
	h213v  []string
	h213ok bool
	h214v  []string
	h214ok bool
	h215v  []string
	h215ok bool
	h216v  []string
	h216ok bool
	h217v  []rt.Node
	h217ok bool
	h218v  []rt.Node
	h218ok bool
	h219v  []rt.Node
	h219ok bool
}

func newGlobals(d *rt.Doc, ix *rt.Index) *globals {
	g := &globals{d: d, ix: ix}
	return g
}

func (g *globals) h0() iter.Seq[rt.Dec] {
	if !g.h0ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h0v = rt.Collect(rt.MapDec(rt.FlatMap(d.Descendants(rt.Node(0), true), func(m25 rt.Node) iter.Seq[rt.Node] { return rt.Chain(ix.Children(m25, 30), ix.Children(m25, 31)) }), func(m26 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m26, 26)) }))
		g.h0ok = true
	}
	return rt.SliceSeq(g.h0v)
}

func (g *globals) h1() iter.Seq[rt.Node] {
	if !g.h1ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h1v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p54 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p54, 21), func(m55 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m55, 2)))) }), "VAT", rt.Eq)
		}), func(n56 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n56, 2), func(p57 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p57)), "AE", rt.Eq) })
		}))
		g.h1ok = true
	}
	return rt.SliceSeq(g.h1v)
}

func (g *globals) h2() iter.Seq[rt.Node] {
	if !g.h2ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h2v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p58 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p58, 21), func(m59 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m59, 2)))) }), "VAT", rt.Eq)
		}), func(n60 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n60, 2), func(p61 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p61)), "AE", rt.Eq) })
		}))
		g.h2ok = true
	}
	return rt.SliceSeq(g.h2v)
}

func (g *globals) h3() iter.Seq[rt.Node] {
	if !g.h3ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h3v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p68 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p68, 21), func(m69 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m69, 2)))) }), "VAT", rt.Eq)
		}), func(n70 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n70, 2), func(p71 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p71)), "AE", rt.Eq) })
		}))
		g.h3ok = true
	}
	return rt.SliceSeq(g.h3v)
}

func (g *globals) h4() iter.Seq[rt.Node] {
	if !g.h4ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h4v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p72 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p72, 21), func(m73 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m73, 2)))) }), "VAT", rt.Eq)
		}), func(n74 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n74, 2), func(p75 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p75)), "AE", rt.Eq) })
		}))
		g.h4ok = true
	}
	return rt.SliceSeq(g.h4v)
}

func (g *globals) h5() iter.Seq[rt.Node] {
	if !g.h5ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h5v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p76 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p76, 2))), "AE", rt.Eq)
		}), func(p77 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p77, 21), func(m78 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m78, 2)))) }), "VAT", rt.Eq)
		}))
		g.h5ok = true
	}
	return rt.SliceSeq(g.h5v)
}

func (g *globals) h6() iter.Seq[rt.Node] {
	if !g.h6ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h6v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n79 rt.Node) iter.Seq[rt.Node] { return ix.Children(n79, 4) }), func(n80 rt.Node) iter.Seq[rt.Node] { return ix.Children(n80, 49) }), func(n81 rt.Node) iter.Seq[rt.Node] { return ix.Children(n81, 50) }))
		g.h6ok = true
	}
	return rt.SliceSeq(g.h6v)
}

func (g *globals) h7() iter.Seq[rt.Node] {
	if !g.h7ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h7v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n82 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n82, 49), func(p83 rt.Node) bool {
				return rt.Any(ix.Children(p83, 21), func(m84 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m84, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n85 rt.Node) iter.Seq[rt.Node] { return ix.Children(n85, 50) }))
		g.h7ok = true
	}
	return rt.SliceSeq(g.h7v)
}

func (g *globals) h8() iter.Seq[rt.Node] {
	if !g.h8ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h8v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 5), func(n86 rt.Node) iter.Seq[rt.Node] { return ix.Children(n86, 4) }), func(n87 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n87, 49), func(p88 rt.Node) bool {
				return rt.Any(ix.Children(p88, 21), func(m89 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m89, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n90 rt.Node) iter.Seq[rt.Node] { return ix.Children(n90, 50) }))
		g.h8ok = true
	}
	return rt.SliceSeq(g.h8v)
}

func (g *globals) h9() iter.Seq[rt.Node] {
	if !g.h9ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h9v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 5), func(n91 rt.Node) iter.Seq[rt.Node] { return ix.Children(n91, 4) }), func(n92 rt.Node) iter.Seq[rt.Node] { return ix.Children(n92, 42) }), func(n93 rt.Node) iter.Seq[rt.Node] { return ix.Children(n93, 50) }))
		g.h9ok = true
	}
	return rt.SliceSeq(g.h9v)
}

func (g *globals) h10() iter.Seq[rt.Node] {
	if !g.h10ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h10v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p94 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p94, 2))), "AE", rt.Eq)
		}), func(p95 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p95, 21), func(m96 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m96, 2)))) }), "VAT", rt.Eq)
		}))
		g.h10ok = true
	}
	return rt.SliceSeq(g.h10v)
}

func (g *globals) h11() iter.Seq[rt.Node] {
	if !g.h11ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h11v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p97 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p97, 16)), rt.BoolOpt(false), rt.Eq) }), func(n98 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n98, 20), func(p99 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p99, 2))), "AE", rt.Eq)
			}), func(p100 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p100, 21), func(m101 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m101, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h11ok = true
	}
	return rt.SliceSeq(g.h11v)
}

func (g *globals) h12() iter.Seq[rt.Node] {
	if !g.h12ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h12v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n102 rt.Node) iter.Seq[rt.Node] { return ix.Children(n102, 4) }), func(n103 rt.Node) iter.Seq[rt.Node] { return ix.Children(n103, 49) }), func(n104 rt.Node) iter.Seq[rt.Node] { return ix.Children(n104, 50) }))
		g.h12ok = true
	}
	return rt.SliceSeq(g.h12v)
}

func (g *globals) h13() iter.Seq[rt.Node] {
	if !g.h13ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h13v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n105 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n105, 49), func(p106 rt.Node) bool {
				return rt.Any(ix.Children(p106, 21), func(m107 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m107, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n108 rt.Node) iter.Seq[rt.Node] { return ix.Children(n108, 50) }))
		g.h13ok = true
	}
	return rt.SliceSeq(g.h13v)
}

func (g *globals) h14() iter.Seq[rt.Node] {
	if !g.h14ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h14v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 5), func(n109 rt.Node) iter.Seq[rt.Node] { return ix.Children(n109, 4) }), func(n110 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n110, 49), func(p111 rt.Node) bool {
				return rt.Any(ix.Children(p111, 21), func(m112 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m112, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n113 rt.Node) iter.Seq[rt.Node] { return ix.Children(n113, 50) }))
		g.h14ok = true
	}
	return rt.SliceSeq(g.h14v)
}

func (g *globals) h15() iter.Seq[rt.Node] {
	if !g.h15ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h15v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 5), func(n114 rt.Node) iter.Seq[rt.Node] { return ix.Children(n114, 4) }), func(n115 rt.Node) iter.Seq[rt.Node] { return ix.Children(n115, 42) }), func(n116 rt.Node) iter.Seq[rt.Node] { return ix.Children(n116, 50) }))
		g.h15ok = true
	}
	return rt.SliceSeq(g.h15v)
}

func (g *globals) h16() iter.Seq[rt.Node] {
	if !g.h16ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h16v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p117 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p117, 16)), rt.BoolOpt(false), rt.Eq) }), func(n118 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n118, 20), func(p119 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p119, 2))), "AE", rt.Eq)
			}), func(p120 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p120, 21), func(m121 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m121, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h16ok = true
	}
	return rt.SliceSeq(g.h16v)
}

func (g *globals) h17() iter.Seq[rt.Node] {
	if !g.h17ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h17v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p122 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p122, 16)), rt.BoolOpt(true), rt.Eq) }), func(n123 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n123, 20), func(p124 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p124, 2))), "AE", rt.Eq)
			}), func(p125 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p125, 21), func(m126 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m126, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h17ok = true
	}
	return rt.SliceSeq(g.h17v)
}

func (g *globals) h18() iter.Seq[rt.Node] {
	if !g.h18ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h18v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n127 rt.Node) iter.Seq[rt.Node] { return ix.Children(n127, 4) }), func(n128 rt.Node) iter.Seq[rt.Node] { return ix.Children(n128, 49) }), func(n129 rt.Node) iter.Seq[rt.Node] { return ix.Children(n129, 50) }))
		g.h18ok = true
	}
	return rt.SliceSeq(g.h18v)
}

func (g *globals) h19() iter.Seq[rt.Node] {
	if !g.h19ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h19v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n130 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n130, 49), func(p131 rt.Node) bool {
				return rt.Any(ix.Children(p131, 21), func(m132 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m132, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n133 rt.Node) iter.Seq[rt.Node] { return ix.Children(n133, 50) }))
		g.h19ok = true
	}
	return rt.SliceSeq(g.h19v)
}

func (g *globals) h20() iter.Seq[rt.Node] {
	if !g.h20ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h20v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 5), func(n134 rt.Node) iter.Seq[rt.Node] { return ix.Children(n134, 4) }), func(n135 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n135, 49), func(p136 rt.Node) bool {
				return rt.Any(ix.Children(p136, 21), func(m137 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m137, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n138 rt.Node) iter.Seq[rt.Node] { return ix.Children(n138, 50) }))
		g.h20ok = true
	}
	return rt.SliceSeq(g.h20v)
}

func (g *globals) h21() iter.Seq[rt.Node] {
	if !g.h21ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h21v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 5), func(n139 rt.Node) iter.Seq[rt.Node] { return ix.Children(n139, 4) }), func(n140 rt.Node) iter.Seq[rt.Node] { return ix.Children(n140, 42) }), func(n141 rt.Node) iter.Seq[rt.Node] { return ix.Children(n141, 50) }))
		g.h21ok = true
	}
	return rt.SliceSeq(g.h21v)
}

func (g *globals) h22() iter.Seq[rt.Node] {
	if !g.h22ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h22v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p142 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p142, 16)), rt.BoolOpt(true), rt.Eq) }), func(n143 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n143, 20), func(p144 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p144, 2))), "AE", rt.Eq)
			}), func(p145 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p145, 21), func(m146 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m146, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h22ok = true
	}
	return rt.SliceSeq(g.h22v)
}

func (g *globals) h23() iter.Seq[rt.Node] {
	if !g.h23ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h23v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 45), func(n158 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n158, 46), func(p159 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p159, "", "currencyID"), d.Strings(ix.Children(p159, 40)), rt.Eq)
			})
		}))
		g.h23ok = true
	}
	return rt.SliceSeq(g.h23v)
}

func (g *globals) h24() iter.Seq[rt.Node] {
	if !g.h24ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h24v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 45), func(n160 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n160, 46), func(p161 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p161, "", "currencyID"), d.Strings(ix.Children(p161, 40)), rt.Eq)
			})
		}))
		g.h24ok = true
	}
	return rt.SliceSeq(g.h24v)
}

func (g *globals) h25() iter.Seq[rt.Node] {
	if !g.h25ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h25v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 45), func(n162 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n162, 46), func(p163 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p163, "", "currencyID"), d.Strings(ix.Children(p163, 40)), rt.Eq)
			})
		}))
		g.h25ok = true
	}
	return rt.SliceSeq(g.h25v)
}

func (g *globals) h26() iter.Seq[rt.Node] {
	if !g.h26ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h26v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 45), func(n164 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n164, 46), func(p165 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p165, "", "currencyID"), d.Strings(ix.Children(p165, 44)), rt.Eq)
			})
		}))
		g.h26ok = true
	}
	return rt.SliceSeq(g.h26v)
}

func (g *globals) h27() iter.Seq[rt.Node] {
	if !g.h27ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h27v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 45), func(n166 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n166, 46), func(p167 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p167, "", "currencyID"), d.Strings(ix.Children(p167, 44)), rt.Eq)
			})
		}))
		g.h27ok = true
	}
	return rt.SliceSeq(g.h27v)
}

func (g *globals) h28() iter.Seq[rt.Node] {
	if !g.h28ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h28v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 45), func(n168 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n168, 46), func(p169 rt.Node) bool {
				return rt.AnyStr2(d.AttrSeq(p169, "", "currencyID"), d.Strings(ix.Children(p169, 44)), rt.Eq)
			})
		}))
		g.h28ok = true
	}
	return rt.SliceSeq(g.h28v)
}

func (g *globals) h29() iter.Seq[rt.Node] {
	if !g.h29ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h29v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p170 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p170, 21), func(m171 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m171, 2)))) }), "VAT", rt.Eq)
		}), func(n172 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n172, 2), func(p173 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p173)), "E", rt.Eq) })
		}))
		g.h29ok = true
	}
	return rt.SliceSeq(g.h29v)
}

func (g *globals) h30() iter.Seq[rt.Node] {
	if !g.h30ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h30v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p174 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p174, 21), func(m175 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m175, 2)))) }), "VAT", rt.Eq)
		}), func(n176 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n176, 2), func(p177 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p177)), "E", rt.Eq) })
		}))
		g.h30ok = true
	}
	return rt.SliceSeq(g.h30v)
}

func (g *globals) h31() iter.Seq[rt.Node] {
	if !g.h31ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h31v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p184 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p184, 21), func(m185 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m185, 2)))) }), "VAT", rt.Eq)
		}), func(n186 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n186, 2), func(p187 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p187)), "E", rt.Eq) })
		}))
		g.h31ok = true
	}
	return rt.SliceSeq(g.h31v)
}

func (g *globals) h32() iter.Seq[rt.Node] {
	if !g.h32ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h32v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p188 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p188, 21), func(m189 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m189, 2)))) }), "VAT", rt.Eq)
		}), func(n190 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n190, 2), func(p191 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p191)), "E", rt.Eq) })
		}))
		g.h32ok = true
	}
	return rt.SliceSeq(g.h32v)
}

func (g *globals) h33() iter.Seq[rt.Node] {
	if !g.h33ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h33v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p192 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p192, 2))), "E", rt.Eq)
		}), func(p193 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p193, 21), func(m194 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m194, 2)))) }), "VAT", rt.Eq)
		}))
		g.h33ok = true
	}
	return rt.SliceSeq(g.h33v)
}

func (g *globals) h34() iter.Seq[rt.Node] {
	if !g.h34ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h34v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n195 rt.Node) iter.Seq[rt.Node] { return ix.Children(n195, 4) }), func(n196 rt.Node) iter.Seq[rt.Node] { return ix.Children(n196, 49) }), func(n197 rt.Node) iter.Seq[rt.Node] { return ix.Children(n197, 50) }))
		g.h34ok = true
	}
	return rt.SliceSeq(g.h34v)
}

func (g *globals) h35() iter.Seq[rt.Node] {
	if !g.h35ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h35v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n198 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n198, 49), func(p199 rt.Node) bool {
				return rt.Any(ix.Children(p199, 21), func(m200 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m200, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n201 rt.Node) iter.Seq[rt.Node] { return ix.Children(n201, 50) }))
		g.h35ok = true
	}
	return rt.SliceSeq(g.h35v)
}

func (g *globals) h36() iter.Seq[rt.Node] {
	if !g.h36ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h36v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p202 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p202, 2))), "E", rt.Eq)
		}), func(p203 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p203, 21), func(m204 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m204, 2)))) }), "VAT", rt.Eq)
		}))
		g.h36ok = true
	}
	return rt.SliceSeq(g.h36v)
}

func (g *globals) h37() iter.Seq[rt.Node] {
	if !g.h37ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h37v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p205 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p205, 16)), rt.BoolOpt(false), rt.Eq) }), func(n206 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n206, 20), func(p207 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p207, 2))), "E", rt.Eq)
			}), func(p208 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p208, 21), func(m209 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m209, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h37ok = true
	}
	return rt.SliceSeq(g.h37v)
}

func (g *globals) h38() iter.Seq[rt.Node] {
	if !g.h38ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h38v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n210 rt.Node) iter.Seq[rt.Node] { return ix.Children(n210, 4) }), func(n211 rt.Node) iter.Seq[rt.Node] { return ix.Children(n211, 49) }), func(n212 rt.Node) iter.Seq[rt.Node] { return ix.Children(n212, 50) }))
		g.h38ok = true
	}
	return rt.SliceSeq(g.h38v)
}

func (g *globals) h39() iter.Seq[rt.Node] {
	if !g.h39ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h39v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n213 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n213, 49), func(p214 rt.Node) bool {
				return rt.Any(ix.Children(p214, 21), func(m215 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m215, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n216 rt.Node) iter.Seq[rt.Node] { return ix.Children(n216, 50) }))
		g.h39ok = true
	}
	return rt.SliceSeq(g.h39v)
}

func (g *globals) h40() iter.Seq[rt.Node] {
	if !g.h40ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h40v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p217 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p217, 16)), rt.BoolOpt(false), rt.Eq) }), func(n218 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n218, 20), func(p219 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p219, 2))), "E", rt.Eq)
			}), func(p220 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p220, 21), func(m221 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m221, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h40ok = true
	}
	return rt.SliceSeq(g.h40v)
}

func (g *globals) h41() iter.Seq[rt.Node] {
	if !g.h41ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h41v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p222 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p222, 16)), rt.BoolOpt(true), rt.Eq) }), func(n223 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n223, 20), func(p224 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p224, 2))), "E", rt.Eq)
			}), func(p225 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p225, 21), func(m226 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m226, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h41ok = true
	}
	return rt.SliceSeq(g.h41v)
}

func (g *globals) h42() iter.Seq[rt.Node] {
	if !g.h42ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h42v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n227 rt.Node) iter.Seq[rt.Node] { return ix.Children(n227, 4) }), func(n228 rt.Node) iter.Seq[rt.Node] { return ix.Children(n228, 49) }), func(n229 rt.Node) iter.Seq[rt.Node] { return ix.Children(n229, 50) }))
		g.h42ok = true
	}
	return rt.SliceSeq(g.h42v)
}

func (g *globals) h43() iter.Seq[rt.Node] {
	if !g.h43ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h43v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n230 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n230, 49), func(p231 rt.Node) bool {
				return rt.Any(ix.Children(p231, 21), func(m232 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m232, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n233 rt.Node) iter.Seq[rt.Node] { return ix.Children(n233, 50) }))
		g.h43ok = true
	}
	return rt.SliceSeq(g.h43v)
}

func (g *globals) h44() iter.Seq[rt.Node] {
	if !g.h44ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h44v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p234 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p234, 16)), rt.BoolOpt(true), rt.Eq) }), func(n235 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n235, 20), func(p236 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p236, 2))), "E", rt.Eq)
			}), func(p237 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p237, 21), func(m238 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m238, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h44ok = true
	}
	return rt.SliceSeq(g.h44v)
}

func (g *globals) h45() iter.Seq[rt.Node] {
	if !g.h45ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h45v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p239 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p239, 21), func(m240 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m240, 2)))) }), "VAT", rt.Eq)
		}), func(n241 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n241, 2), func(p242 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p242)), "G", rt.Eq) })
		}))
		g.h45ok = true
	}
	return rt.SliceSeq(g.h45v)
}

func (g *globals) h46() iter.Seq[rt.Node] {
	if !g.h46ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h46v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p243 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p243, 21), func(m244 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m244, 2)))) }), "VAT", rt.Eq)
		}), func(n245 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n245, 2), func(p246 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p246)), "G", rt.Eq) })
		}))
		g.h46ok = true
	}
	return rt.SliceSeq(g.h46v)
}

func (g *globals) h47() iter.Seq[rt.Node] {
	if !g.h47ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h47v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p253 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p253, 21), func(m254 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m254, 2)))) }), "VAT", rt.Eq)
		}), func(n255 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n255, 2), func(p256 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p256)), "G", rt.Eq) })
		}))
		g.h47ok = true
	}
	return rt.SliceSeq(g.h47v)
}

func (g *globals) h48() iter.Seq[rt.Node] {
	if !g.h48ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h48v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p257 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p257, 21), func(m258 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m258, 2)))) }), "VAT", rt.Eq)
		}), func(n259 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n259, 2), func(p260 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p260)), "G", rt.Eq) })
		}))
		g.h48ok = true
	}
	return rt.SliceSeq(g.h48v)
}

func (g *globals) h49() iter.Seq[rt.Node] {
	if !g.h49ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h49v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p261 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p261, 2))), "G", rt.Eq)
		}), func(p262 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p262, 21), func(m263 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m263, 2)))) }), "VAT", rt.Eq)
		}))
		g.h49ok = true
	}
	return rt.SliceSeq(g.h49v)
}

func (g *globals) h50() iter.Seq[rt.Node] {
	if !g.h50ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h50v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n264 rt.Node) iter.Seq[rt.Node] { return ix.Children(n264, 4) }), func(n265 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n265, 49), func(p266 rt.Node) bool {
				return rt.Any(ix.Children(p266, 21), func(m267 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m267, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n268 rt.Node) iter.Seq[rt.Node] { return ix.Children(n268, 50) }))
		g.h50ok = true
	}
	return rt.SliceSeq(g.h50v)
}

func (g *globals) h51() iter.Seq[rt.Node] {
	if !g.h51ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h51v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n269 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n269, 49), func(p270 rt.Node) bool {
				return rt.Any(ix.Children(p270, 21), func(m271 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m271, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n272 rt.Node) iter.Seq[rt.Node] { return ix.Children(n272, 50) }))
		g.h51ok = true
	}
	return rt.SliceSeq(g.h51v)
}

func (g *globals) h52() iter.Seq[rt.Node] {
	if !g.h52ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h52v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p273 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p273, 2))), "G", rt.Eq)
		}), func(p274 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p274, 21), func(m275 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m275, 2)))) }), "VAT", rt.Eq)
		}))
		g.h52ok = true
	}
	return rt.SliceSeq(g.h52v)
}

func (g *globals) h53() iter.Seq[rt.Node] {
	if !g.h53ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h53v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p276 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p276, 16)), rt.BoolOpt(false), rt.Eq) }), func(n277 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n277, 20), func(p278 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p278, 2))), "G", rt.Eq)
			})
		}))
		g.h53ok = true
	}
	return rt.SliceSeq(g.h53v)
}

func (g *globals) h54() iter.Seq[rt.Node] {
	if !g.h54ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h54v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n279 rt.Node) iter.Seq[rt.Node] { return ix.Children(n279, 4) }), func(n280 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n280, 49), func(p281 rt.Node) bool {
				return rt.Any(ix.Children(p281, 21), func(m282 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m282, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n283 rt.Node) iter.Seq[rt.Node] { return ix.Children(n283, 50) }))
		g.h54ok = true
	}
	return rt.SliceSeq(g.h54v)
}

func (g *globals) h55() iter.Seq[rt.Node] {
	if !g.h55ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h55v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n284 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n284, 49), func(p285 rt.Node) bool {
				return rt.Any(ix.Children(p285, 21), func(m286 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m286, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n287 rt.Node) iter.Seq[rt.Node] { return ix.Children(n287, 50) }))
		g.h55ok = true
	}
	return rt.SliceSeq(g.h55v)
}

func (g *globals) h56() iter.Seq[rt.Node] {
	if !g.h56ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h56v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p288 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p288, 16)), rt.BoolOpt(false), rt.Eq) }), func(n289 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n289, 20), func(p290 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p290, 2))), "G", rt.Eq)
			}), func(p291 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p291, 21), func(m292 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m292, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h56ok = true
	}
	return rt.SliceSeq(g.h56v)
}

func (g *globals) h57() iter.Seq[rt.Node] {
	if !g.h57ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h57v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p293 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p293, 16)), rt.BoolOpt(true), rt.Eq) }), func(n294 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n294, 20), func(p295 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p295, 2))), "G", rt.Eq)
			})
		}))
		g.h57ok = true
	}
	return rt.SliceSeq(g.h57v)
}

func (g *globals) h58() iter.Seq[rt.Node] {
	if !g.h58ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h58v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n296 rt.Node) iter.Seq[rt.Node] { return ix.Children(n296, 4) }), func(n297 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n297, 49), func(p298 rt.Node) bool {
				return rt.Any(ix.Children(p298, 21), func(m299 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m299, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n300 rt.Node) iter.Seq[rt.Node] { return ix.Children(n300, 50) }))
		g.h58ok = true
	}
	return rt.SliceSeq(g.h58v)
}

func (g *globals) h59() iter.Seq[rt.Node] {
	if !g.h59ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h59v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n301 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n301, 49), func(p302 rt.Node) bool {
				return rt.Any(ix.Children(p302, 21), func(m303 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m303, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n304 rt.Node) iter.Seq[rt.Node] { return ix.Children(n304, 50) }))
		g.h59ok = true
	}
	return rt.SliceSeq(g.h59v)
}

func (g *globals) h60() iter.Seq[rt.Node] {
	if !g.h60ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h60v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p305 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p305, 16)), rt.BoolOpt(true), rt.Eq) }), func(n306 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n306, 20), func(p307 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p307, 2))), "G", rt.Eq)
			}), func(p308 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p308, 21), func(m309 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m309, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h60ok = true
	}
	return rt.SliceSeq(g.h60v)
}

func (g *globals) h61() iter.Seq[rt.Node] {
	if !g.h61ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h61v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p310 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p310, 21), func(m311 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m311, 2)))) }), "VAT", rt.Eq)
		}), func(n312 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n312, 2), func(p313 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p313)), "K", rt.Eq) })
		}))
		g.h61ok = true
	}
	return rt.SliceSeq(g.h61v)
}

func (g *globals) h62() iter.Seq[rt.Node] {
	if !g.h62ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h62v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p314 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p314, 21), func(m315 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m315, 2)))) }), "VAT", rt.Eq)
		}), func(n316 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n316, 2), func(p317 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p317)), "K", rt.Eq) })
		}))
		g.h62ok = true
	}
	return rt.SliceSeq(g.h62v)
}

func (g *globals) h63() iter.Seq[rt.Node] {
	if !g.h63ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h63v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p324 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p324, 21), func(m325 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m325, 2)))) }), "VAT", rt.Eq)
		}), func(n326 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n326, 2), func(p327 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p327)), "K", rt.Eq) })
		}))
		g.h63ok = true
	}
	return rt.SliceSeq(g.h63v)
}

func (g *globals) h64() iter.Seq[rt.Node] {
	if !g.h64ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h64v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p328 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p328, 21), func(m329 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m329, 2)))) }), "VAT", rt.Eq)
		}), func(n330 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n330, 2), func(p331 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p331)), "K", rt.Eq) })
		}))
		g.h64ok = true
	}
	return rt.SliceSeq(g.h64v)
}

func (g *globals) h65() iter.Seq[rt.Node] {
	if !g.h65ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h65v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p332 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p332, 2))), "K", rt.Eq)
		}), func(p333 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p333, 21), func(m334 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m334, 2)))) }), "VAT", rt.Eq)
		}))
		g.h65ok = true
	}
	return rt.SliceSeq(g.h65v)
}

func (g *globals) h66() iter.Seq[rt.Node] {
	if !g.h66ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h66v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n335 rt.Node) iter.Seq[rt.Node] { return ix.Children(n335, 4) }), func(n336 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n336, 49), func(p337 rt.Node) bool {
				return rt.Any(ix.Children(p337, 21), func(m338 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m338, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n339 rt.Node) iter.Seq[rt.Node] { return ix.Children(n339, 50) }))
		g.h66ok = true
	}
	return rt.SliceSeq(g.h66v)
}

func (g *globals) h67() iter.Seq[rt.Node] {
	if !g.h67ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h67v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n340 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n340, 49), func(p341 rt.Node) bool {
				return rt.Any(ix.Children(p341, 21), func(m342 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m342, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n343 rt.Node) iter.Seq[rt.Node] { return ix.Children(n343, 50) }))
		g.h67ok = true
	}
	return rt.SliceSeq(g.h67v)
}

func (g *globals) h68() iter.Seq[rt.Node] {
	if !g.h68ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h68v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 5), func(n344 rt.Node) iter.Seq[rt.Node] { return ix.Children(n344, 4) }), func(n345 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n345, 49), func(p346 rt.Node) bool {
				return rt.Any(ix.Children(p346, 21), func(m347 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m347, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n348 rt.Node) iter.Seq[rt.Node] { return ix.Children(n348, 50) }))
		g.h68ok = true
	}
	return rt.SliceSeq(g.h68v)
}

func (g *globals) h69() iter.Seq[rt.Node] {
	if !g.h69ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h69v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p349 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p349, 2))), "K", rt.Eq)
		}), func(p350 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p350, 21), func(m351 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m351, 2)))) }), "VAT", rt.Eq)
		}))
		g.h69ok = true
	}
	return rt.SliceSeq(g.h69v)
}

func (g *globals) h70() iter.Seq[rt.Node] {
	if !g.h70ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h70v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p352 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p352, 16)), rt.BoolOpt(false), rt.Eq) }), func(n353 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n353, 20), func(p354 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p354, 2))), "K", rt.Eq)
			}), func(p355 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p355, 21), func(m356 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m356, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h70ok = true
	}
	return rt.SliceSeq(g.h70v)
}

func (g *globals) h71() iter.Seq[rt.Node] {
	if !g.h71ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h71v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n357 rt.Node) iter.Seq[rt.Node] { return ix.Children(n357, 4) }), func(n358 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n358, 49), func(p359 rt.Node) bool {
				return rt.Any(ix.Children(p359, 21), func(m360 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m360, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n361 rt.Node) iter.Seq[rt.Node] { return ix.Children(n361, 50) }))
		g.h71ok = true
	}
	return rt.SliceSeq(g.h71v)
}

func (g *globals) h72() iter.Seq[rt.Node] {
	if !g.h72ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h72v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n362 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n362, 49), func(p363 rt.Node) bool {
				return rt.Any(ix.Children(p363, 21), func(m364 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m364, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n365 rt.Node) iter.Seq[rt.Node] { return ix.Children(n365, 50) }))
		g.h72ok = true
	}
	return rt.SliceSeq(g.h72v)
}

func (g *globals) h73() iter.Seq[rt.Node] {
	if !g.h73ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h73v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 5), func(n366 rt.Node) iter.Seq[rt.Node] { return ix.Children(n366, 4) }), func(n367 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n367, 49), func(p368 rt.Node) bool {
				return rt.Any(ix.Children(p368, 21), func(m369 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m369, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n370 rt.Node) iter.Seq[rt.Node] { return ix.Children(n370, 50) }))
		g.h73ok = true
	}
	return rt.SliceSeq(g.h73v)
}

func (g *globals) h74() iter.Seq[rt.Node] {
	if !g.h74ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h74v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p371 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p371, 16)), rt.BoolOpt(false), rt.Eq) }), func(n372 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n372, 20), func(p373 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p373, 2))), "K", rt.Eq)
			}), func(p374 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p374, 21), func(m375 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m375, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h74ok = true
	}
	return rt.SliceSeq(g.h74v)
}

func (g *globals) h75() iter.Seq[rt.Node] {
	if !g.h75ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h75v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p376 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p376, 16)), rt.BoolOpt(true), rt.Eq) }), func(n377 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n377, 20), func(p378 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p378, 2))), "K", rt.Eq)
			}), func(p379 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p379, 21), func(m380 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m380, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h75ok = true
	}
	return rt.SliceSeq(g.h75v)
}

func (g *globals) h76() iter.Seq[rt.Node] {
	if !g.h76ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h76v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n381 rt.Node) iter.Seq[rt.Node] { return ix.Children(n381, 4) }), func(n382 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n382, 49), func(p383 rt.Node) bool {
				return rt.Any(ix.Children(p383, 21), func(m384 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m384, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n385 rt.Node) iter.Seq[rt.Node] { return ix.Children(n385, 50) }))
		g.h76ok = true
	}
	return rt.SliceSeq(g.h76v)
}

func (g *globals) h77() iter.Seq[rt.Node] {
	if !g.h77ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h77v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n386 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n386, 49), func(p387 rt.Node) bool {
				return rt.Any(ix.Children(p387, 21), func(m388 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m388, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n389 rt.Node) iter.Seq[rt.Node] { return ix.Children(n389, 50) }))
		g.h77ok = true
	}
	return rt.SliceSeq(g.h77v)
}

func (g *globals) h78() iter.Seq[rt.Node] {
	if !g.h78ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h78v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 5), func(n390 rt.Node) iter.Seq[rt.Node] { return ix.Children(n390, 4) }), func(n391 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n391, 49), func(p392 rt.Node) bool {
				return rt.Any(ix.Children(p392, 21), func(m393 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m393, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n394 rt.Node) iter.Seq[rt.Node] { return ix.Children(n394, 50) }))
		g.h78ok = true
	}
	return rt.SliceSeq(g.h78v)
}

func (g *globals) h79() iter.Seq[rt.Node] {
	if !g.h79ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h79v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p395 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p395, 16)), rt.BoolOpt(true), rt.Eq) }), func(n396 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n396, 20), func(p397 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p397, 2))), "K", rt.Eq)
			}), func(p398 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p398, 21), func(m399 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m399, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h79ok = true
	}
	return rt.SliceSeq(g.h79v)
}

func (g *globals) h80() iter.Seq[rt.Node] {
	if !g.h80ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h80v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 15), func(n431 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n431, 20), func(p432 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p432, 2))), "L", rt.Eq)
			}), func(p433 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p433, 21), func(m434 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m434, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h80ok = true
	}
	return rt.SliceSeq(g.h80v)
}

func (g *globals) h81() iter.Seq[rt.Node] {
	if !g.h81ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h81v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p435 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p435, 2))), "L", rt.Eq)
		}), func(p436 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p436, 21), func(m437 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m437, 2)))) }), "VAT", rt.Eq)
		}))
		g.h81ok = true
	}
	return rt.SliceSeq(g.h81v)
}

func (g *globals) h82() iter.Seq[rt.Node] {
	if !g.h82ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h82v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 15), func(n441 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n441, 20), func(p442 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p442, 2))), "L", rt.Eq)
			}), func(p443 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p443, 21), func(m444 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m444, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h82ok = true
	}
	return rt.SliceSeq(g.h82v)
}

func (g *globals) h83() iter.Seq[rt.Node] {
	if !g.h83ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h83v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p445 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p445, 2))), "L", rt.Eq)
		}), func(p446 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p446, 21), func(m447 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m447, 2)))) }), "VAT", rt.Eq)
		}))
		g.h83ok = true
	}
	return rt.SliceSeq(g.h83v)
}

func (g *globals) h84() iter.Seq[rt.Node] {
	if !g.h84ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h84v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p453 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p453, 2))), "L", rt.Eq)
		}), func(p454 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p454, 21), func(m455 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m455, 2)))) }), "VAT", rt.Eq)
		}))
		g.h84ok = true
	}
	return rt.SliceSeq(g.h84v)
}

func (g *globals) h85() iter.Seq[rt.Node] {
	if !g.h85ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h85v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n456 rt.Node) iter.Seq[rt.Node] { return ix.Children(n456, 4) }), func(n457 rt.Node) iter.Seq[rt.Node] { return ix.Children(n457, 49) }), func(n458 rt.Node) iter.Seq[rt.Node] { return ix.Children(n458, 50) }))
		g.h85ok = true
	}
	return rt.SliceSeq(g.h85v)
}

func (g *globals) h86() iter.Seq[rt.Node] {
	if !g.h86ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h86v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n459 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n459, 49), func(p460 rt.Node) bool {
				return rt.Any(ix.Children(p460, 21), func(m461 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m461, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n462 rt.Node) iter.Seq[rt.Node] { return ix.Children(n462, 50) }))
		g.h86ok = true
	}
	return rt.SliceSeq(g.h86v)
}

func (g *globals) h87() iter.Seq[rt.Node] {
	if !g.h87ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h87v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p463 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p463, 2))), "L", rt.Eq)
		}), func(p464 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p464, 21), func(m465 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m465, 2)))) }), "VAT", rt.Eq)
		}))
		g.h87ok = true
	}
	return rt.SliceSeq(g.h87v)
}

func (g *globals) h88() iter.Seq[rt.Node] {
	if !g.h88ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h88v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p466 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p466, 16)), rt.BoolOpt(false), rt.Eq) }), func(n467 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n467, 20), func(p468 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p468, 2))), "L", rt.Eq)
			}), func(p469 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p469, 21), func(m470 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m470, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h88ok = true
	}
	return rt.SliceSeq(g.h88v)
}

func (g *globals) h89() iter.Seq[rt.Node] {
	if !g.h89ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h89v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n471 rt.Node) iter.Seq[rt.Node] { return ix.Children(n471, 4) }), func(n472 rt.Node) iter.Seq[rt.Node] { return ix.Children(n472, 49) }), func(n473 rt.Node) iter.Seq[rt.Node] { return ix.Children(n473, 50) }))
		g.h89ok = true
	}
	return rt.SliceSeq(g.h89v)
}

func (g *globals) h90() iter.Seq[rt.Node] {
	if !g.h90ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h90v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n474 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n474, 49), func(p475 rt.Node) bool {
				return rt.Any(ix.Children(p475, 21), func(m476 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m476, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n477 rt.Node) iter.Seq[rt.Node] { return ix.Children(n477, 50) }))
		g.h90ok = true
	}
	return rt.SliceSeq(g.h90v)
}

func (g *globals) h91() iter.Seq[rt.Node] {
	if !g.h91ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h91v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p478 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p478, 16)), rt.BoolOpt(false), rt.Eq) }), func(n479 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n479, 20), func(p480 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p480, 2))), "L", rt.Eq)
			}), func(p481 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p481, 21), func(m482 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m482, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h91ok = true
	}
	return rt.SliceSeq(g.h91v)
}

func (g *globals) h92() iter.Seq[rt.Node] {
	if !g.h92ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h92v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p483 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p483, 16)), rt.BoolOpt(true), rt.Eq) }), func(n484 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n484, 20), func(p485 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p485, 2))), "L", rt.Eq)
			}), func(p486 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p486, 21), func(m487 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m487, 2)))) }), "VAT", rt.Eq)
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
		g.h93v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n488 rt.Node) iter.Seq[rt.Node] { return ix.Children(n488, 4) }), func(n489 rt.Node) iter.Seq[rt.Node] { return ix.Children(n489, 49) }), func(n490 rt.Node) iter.Seq[rt.Node] { return ix.Children(n490, 50) }))
		g.h93ok = true
	}
	return rt.SliceSeq(g.h93v)
}

func (g *globals) h94() iter.Seq[rt.Node] {
	if !g.h94ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h94v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n491 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n491, 49), func(p492 rt.Node) bool {
				return rt.Any(ix.Children(p492, 21), func(m493 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m493, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n494 rt.Node) iter.Seq[rt.Node] { return ix.Children(n494, 50) }))
		g.h94ok = true
	}
	return rt.SliceSeq(g.h94v)
}

func (g *globals) h95() iter.Seq[rt.Node] {
	if !g.h95ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h95v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p495 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p495, 16)), rt.BoolOpt(true), rt.Eq) }), func(n496 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n496, 20), func(p497 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p497, 2)), "L", rt.Eq) }), func(p498 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p498, 21), func(m499 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m499, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h95ok = true
	}
	return rt.SliceSeq(g.h95v)
}

func (g *globals) h96() iter.Seq[rt.Node] {
	if !g.h96ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h96v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 15), func(n500 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n500, 20), func(p501 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p501, 2))), "M", rt.Eq)
			}), func(p502 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p502, 21), func(m503 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m503, 2)))) }), "VAT", rt.Eq)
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
		g.h97v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p504 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p504, 2))), "M", rt.Eq)
		}), func(p505 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p505, 21), func(m506 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m506, 2)))) }), "VAT", rt.Eq)
		}))
		g.h97ok = true
	}
	return rt.SliceSeq(g.h97v)
}

func (g *globals) h98() iter.Seq[rt.Node] {
	if !g.h98ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h98v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 15), func(n512 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n512, 20), func(p513 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p513, 2))), "M", rt.Eq)
			}), func(p514 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p514, 21), func(m515 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m515, 2)))) }), "VAT", rt.Eq)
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
		g.h99v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p516 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p516, 2))), "M", rt.Eq)
		}), func(p517 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p517, 21), func(m518 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m518, 2)))) }), "VAT", rt.Eq)
		}))
		g.h99ok = true
	}
	return rt.SliceSeq(g.h99v)
}

func (g *globals) h100() iter.Seq[rt.Node] {
	if !g.h100ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h100v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p524 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p524, 2))), "M", rt.Eq)
		}), func(p525 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p525, 21), func(m526 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m526, 2)))) }), "VAT", rt.Eq)
		}))
		g.h100ok = true
	}
	return rt.SliceSeq(g.h100v)
}

func (g *globals) h101() iter.Seq[rt.Node] {
	if !g.h101ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h101v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n527 rt.Node) iter.Seq[rt.Node] { return ix.Children(n527, 4) }), func(n528 rt.Node) iter.Seq[rt.Node] { return ix.Children(n528, 49) }), func(n529 rt.Node) iter.Seq[rt.Node] { return ix.Children(n529, 50) }))
		g.h101ok = true
	}
	return rt.SliceSeq(g.h101v)
}

func (g *globals) h102() iter.Seq[rt.Node] {
	if !g.h102ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h102v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n530 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n530, 49), func(p531 rt.Node) bool {
				return rt.Any(ix.Children(p531, 21), func(m532 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m532, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n533 rt.Node) iter.Seq[rt.Node] { return ix.Children(n533, 50) }))
		g.h102ok = true
	}
	return rt.SliceSeq(g.h102v)
}

func (g *globals) h103() iter.Seq[rt.Node] {
	if !g.h103ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h103v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p534 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p534, 2))), "M", rt.Eq)
		}), func(p535 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p535, 21), func(m536 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m536, 2)))) }), "VAT", rt.Eq)
		}))
		g.h103ok = true
	}
	return rt.SliceSeq(g.h103v)
}

func (g *globals) h104() iter.Seq[rt.Node] {
	if !g.h104ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h104v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p537 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p537, 16)), rt.BoolOpt(false), rt.Eq) }), func(n538 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n538, 20), func(p539 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p539, 2))), "M", rt.Eq)
			}), func(p540 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p540, 21), func(m541 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m541, 2)))) }), "VAT", rt.Eq)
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
		g.h105v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n542 rt.Node) iter.Seq[rt.Node] { return ix.Children(n542, 4) }), func(n543 rt.Node) iter.Seq[rt.Node] { return ix.Children(n543, 49) }), func(n544 rt.Node) iter.Seq[rt.Node] { return ix.Children(n544, 50) }))
		g.h105ok = true
	}
	return rt.SliceSeq(g.h105v)
}

func (g *globals) h106() iter.Seq[rt.Node] {
	if !g.h106ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h106v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n545 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n545, 49), func(p546 rt.Node) bool {
				return rt.Any(ix.Children(p546, 21), func(m547 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m547, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n548 rt.Node) iter.Seq[rt.Node] { return ix.Children(n548, 50) }))
		g.h106ok = true
	}
	return rt.SliceSeq(g.h106v)
}

func (g *globals) h107() iter.Seq[rt.Node] {
	if !g.h107ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h107v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p549 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p549, 16)), rt.BoolOpt(false), rt.Eq) }), func(n550 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n550, 20), func(p551 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p551, 2))), "M", rt.Eq)
			}), func(p552 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p552, 21), func(m553 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m553, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h107ok = true
	}
	return rt.SliceSeq(g.h107v)
}

func (g *globals) h108() iter.Seq[rt.Node] {
	if !g.h108ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h108v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p554 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p554, 16)), rt.BoolOpt(true), rt.Eq) }), func(n555 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n555, 20), func(p556 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p556, 2))), "M", rt.Eq)
			}), func(p557 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p557, 21), func(m558 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m558, 2)))) }), "VAT", rt.Eq)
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
		g.h109v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n559 rt.Node) iter.Seq[rt.Node] { return ix.Children(n559, 4) }), func(n560 rt.Node) iter.Seq[rt.Node] { return ix.Children(n560, 49) }), func(n561 rt.Node) iter.Seq[rt.Node] { return ix.Children(n561, 50) }))
		g.h109ok = true
	}
	return rt.SliceSeq(g.h109v)
}

func (g *globals) h110() iter.Seq[rt.Node] {
	if !g.h110ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h110v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n562 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n562, 49), func(p563 rt.Node) bool {
				return rt.Any(ix.Children(p563, 21), func(m564 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m564, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n565 rt.Node) iter.Seq[rt.Node] { return ix.Children(n565, 50) }))
		g.h110ok = true
	}
	return rt.SliceSeq(g.h110v)
}

func (g *globals) h111() iter.Seq[rt.Node] {
	if !g.h111ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h111v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p566 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p566, 16)), rt.BoolOpt(true), rt.Eq) }), func(n567 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n567, 20), func(p568 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p568, 2))), "M", rt.Eq)
			}), func(p569 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p569, 21), func(m570 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m570, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h111ok = true
	}
	return rt.SliceSeq(g.h111v)
}

func (g *globals) h112() iter.Seq[rt.Node] {
	if !g.h112ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h112v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p571 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p571, 21), func(m572 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m572, 2)))) }), "VAT", rt.Eq)
		}), func(n573 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n573, 2), func(p574 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p574)), "O", rt.Eq) })
		}))
		g.h112ok = true
	}
	return rt.SliceSeq(g.h112v)
}

func (g *globals) h113() iter.Seq[rt.Node] {
	if !g.h113ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h113v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p575 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p575, 21), func(m576 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m576, 2)))) }), "VAT", rt.Eq)
		}), func(n577 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n577, 2), func(p578 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p578)), "O", rt.Eq) })
		}))
		g.h113ok = true
	}
	return rt.SliceSeq(g.h113v)
}

func (g *globals) h114() iter.Seq[rt.Node] {
	if !g.h114ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h114v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p585 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p585, 21), func(m586 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m586, 2)))) }), "VAT", rt.Eq)
		}), func(n587 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n587, 2), func(p588 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p588)), "O", rt.Eq) })
		}))
		g.h114ok = true
	}
	return rt.SliceSeq(g.h114v)
}

func (g *globals) h115() iter.Seq[rt.Node] {
	if !g.h115ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h115v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p589 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p589, 21), func(m590 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m590, 2)))) }), "VAT", rt.Eq)
		}), func(n591 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n591, 2), func(p592 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p592)), "O", rt.Eq) })
		}))
		g.h115ok = true
	}
	return rt.SliceSeq(g.h115v)
}

func (g *globals) h116() iter.Seq[rt.Node] {
	if !g.h116ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h116v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p593 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p593, 2))), "O", rt.Eq)
		}), func(p594 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p594, 21), func(m595 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m595, 2)))) }), "VAT", rt.Eq)
		}))
		g.h116ok = true
	}
	return rt.SliceSeq(g.h116v)
}

func (g *globals) h117() iter.Seq[rt.Node] {
	if !g.h117ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h117v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n596 rt.Node) iter.Seq[rt.Node] { return ix.Children(n596, 4) }), func(n597 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n597, 49), func(p598 rt.Node) bool {
				return rt.Any(ix.Children(p598, 21), func(m599 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m599, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n600 rt.Node) iter.Seq[rt.Node] { return ix.Children(n600, 50) }))
		g.h117ok = true
	}
	return rt.SliceSeq(g.h117v)
}

func (g *globals) h118() iter.Seq[rt.Node] {
	if !g.h118ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h118v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n601 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n601, 49), func(p602 rt.Node) bool {
				return rt.Any(ix.Children(p602, 21), func(m603 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m603, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n604 rt.Node) iter.Seq[rt.Node] { return ix.Children(n604, 50) }))
		g.h118ok = true
	}
	return rt.SliceSeq(g.h118v)
}

func (g *globals) h119() iter.Seq[rt.Node] {
	if !g.h119ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h119v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 5), func(n605 rt.Node) iter.Seq[rt.Node] { return ix.Children(n605, 4) }), func(n606 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n606, 49), func(p607 rt.Node) bool {
				return rt.Any(ix.Children(p607, 21), func(m608 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m608, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n609 rt.Node) iter.Seq[rt.Node] { return ix.Children(n609, 50) }))
		g.h119ok = true
	}
	return rt.SliceSeq(g.h119v)
}

func (g *globals) h120() iter.Seq[rt.Node] {
	if !g.h120ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h120v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p610 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p610, 2))), "O", rt.Eq)
		}), func(p611 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p611, 21), func(m612 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m612, 2)))) }), "VAT", rt.Eq)
		}))
		g.h120ok = true
	}
	return rt.SliceSeq(g.h120v)
}

func (g *globals) h121() iter.Seq[rt.Node] {
	if !g.h121ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h121v = rt.Collect(ix.Children(rt.Node(0), 17))
		g.h121ok = true
	}
	return rt.SliceSeq(g.h121v)
}

func (g *globals) h122() iter.Seq[rt.Node] {
	if !g.h122ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h122v = rt.Collect(ix.Children(rt.Node(0), 18))
		g.h122ok = true
	}
	return rt.SliceSeq(g.h122v)
}

func (g *globals) h123() iter.Seq[rt.Node] {
	if !g.h123ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h123v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n619 rt.Node) iter.Seq[rt.Node] { return ix.Children(n619, 4) }), func(n620 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n620, 49), func(p621 rt.Node) bool {
				return rt.Any(ix.Children(p621, 21), func(m622 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m622, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n623 rt.Node) iter.Seq[rt.Node] { return ix.Children(n623, 50) }))
		g.h123ok = true
	}
	return rt.SliceSeq(g.h123v)
}

func (g *globals) h124() iter.Seq[rt.Node] {
	if !g.h124ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h124v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n624 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n624, 49), func(p625 rt.Node) bool {
				return rt.Any(ix.Children(p625, 21), func(m626 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m626, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n627 rt.Node) iter.Seq[rt.Node] { return ix.Children(n627, 50) }))
		g.h124ok = true
	}
	return rt.SliceSeq(g.h124v)
}

func (g *globals) h125() iter.Seq[rt.Node] {
	if !g.h125ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h125v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 5), func(n628 rt.Node) iter.Seq[rt.Node] { return ix.Children(n628, 4) }), func(n629 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n629, 49), func(p630 rt.Node) bool {
				return rt.Any(ix.Children(p630, 21), func(m631 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m631, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n632 rt.Node) iter.Seq[rt.Node] { return ix.Children(n632, 50) }))
		g.h125ok = true
	}
	return rt.SliceSeq(g.h125v)
}

func (g *globals) h126() iter.Seq[rt.Node] {
	if !g.h126ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h126v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n645 rt.Node) iter.Seq[rt.Node] { return ix.Children(n645, 4) }), func(n646 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n646, 49), func(p647 rt.Node) bool {
				return rt.Any(ix.Children(p647, 21), func(m648 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m648, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n649 rt.Node) iter.Seq[rt.Node] { return ix.Children(n649, 50) }))
		g.h126ok = true
	}
	return rt.SliceSeq(g.h126v)
}

func (g *globals) h127() iter.Seq[rt.Node] {
	if !g.h127ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h127v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n650 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n650, 49), func(p651 rt.Node) bool {
				return rt.Any(ix.Children(p651, 21), func(m652 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m652, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n653 rt.Node) iter.Seq[rt.Node] { return ix.Children(n653, 50) }))
		g.h127ok = true
	}
	return rt.SliceSeq(g.h127v)
}

func (g *globals) h128() iter.Seq[rt.Node] {
	if !g.h128ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h128v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 5), func(n654 rt.Node) iter.Seq[rt.Node] { return ix.Children(n654, 4) }), func(n655 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n655, 49), func(p656 rt.Node) bool {
				return rt.Any(ix.Children(p656, 21), func(m657 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m657, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n658 rt.Node) iter.Seq[rt.Node] { return ix.Children(n658, 50) }))
		g.h128ok = true
	}
	return rt.SliceSeq(g.h128v)
}

func (g *globals) h129() iter.Seq[rt.Node] {
	if !g.h129ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h129v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p688 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p688, 2))), "O", rt.Ne)
		}), func(p689 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p689, 21), func(m690 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m690, 2)))) }), "VAT", rt.Eq)
		}))
		g.h129ok = true
	}
	return rt.SliceSeq(g.h129v)
}

func (g *globals) h130() iter.Seq[rt.Node] {
	if !g.h130ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h130v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p703 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p703, 16)), rt.BoolOpt(false), rt.Eq) }), func(n704 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n704, 20), func(p705 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p705, 2))), "O", rt.Ne)
			}), func(p706 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p706, 21), func(m707 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m707, 2)))) }), "VAT", rt.Eq)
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
		g.h131v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p720 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p720, 16)), rt.BoolOpt(true), rt.Eq) }), func(n721 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n721, 20), func(p722 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p722, 2))), "O", rt.Ne)
			}), func(p723 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p723, 21), func(m724 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m724, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h131ok = true
	}
	return rt.SliceSeq(g.h131v)
}

func (g *globals) h132() iter.Seq[rt.Node] {
	if !g.h132ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h132v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 15), func(n731 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n731, 20), func(p732 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p732, 2))), "S", rt.Eq)
			})
		}))
		g.h132ok = true
	}
	return rt.SliceSeq(g.h132v)
}

func (g *globals) h133() iter.Seq[rt.Node] {
	if !g.h133ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h133v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p733 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p733, 2))), "S", rt.Eq)
		}))
		g.h133ok = true
	}
	return rt.SliceSeq(g.h133v)
}

func (g *globals) h134() iter.Seq[rt.Node] {
	if !g.h134ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h134v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 15), func(n737 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n737, 20), func(p738 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p738, 2))), "S", rt.Eq)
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
		g.h135v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p739 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p739, 2))), "S", rt.Eq)
		}))
		g.h135ok = true
	}
	return rt.SliceSeq(g.h135v)
}

func (g *globals) h136() iter.Seq[rt.Node] {
	if !g.h136ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h136v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p743 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p743, 2))), "S", rt.Eq)
		}), func(p744 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p744, 21), func(m745 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m745, 2)))) }), "VAT", rt.Eq)
		}))
		g.h136ok = true
	}
	return rt.SliceSeq(g.h136v)
}

func (g *globals) h137() iter.Seq[rt.Node] {
	if !g.h137ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h137v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n746 rt.Node) iter.Seq[rt.Node] { return ix.Children(n746, 4) }), func(n747 rt.Node) iter.Seq[rt.Node] { return ix.Children(n747, 49) }), func(n748 rt.Node) iter.Seq[rt.Node] { return ix.Children(n748, 50) }))
		g.h137ok = true
	}
	return rt.SliceSeq(g.h137v)
}

func (g *globals) h138() iter.Seq[rt.Node] {
	if !g.h138ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h138v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n749 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n749, 49), func(p750 rt.Node) bool {
				return rt.Any(ix.Children(p750, 21), func(m751 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m751, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n752 rt.Node) iter.Seq[rt.Node] { return ix.Children(n752, 50) }))
		g.h138ok = true
	}
	return rt.SliceSeq(g.h138v)
}

func (g *globals) h139() iter.Seq[rt.Node] {
	if !g.h139ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h139v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p753 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p753, 2))), "S", rt.Eq)
		}))
		g.h139ok = true
	}
	return rt.SliceSeq(g.h139v)
}

func (g *globals) h140() iter.Seq[rt.Node] {
	if !g.h140ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h140v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p754 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p754, 16)), rt.BoolOpt(false), rt.Eq) }), func(n755 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n755, 20), func(p756 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p756, 2))), "S", rt.Eq)
			}), func(p757 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p757, 21), func(m758 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m758, 2)))) }), "VAT", rt.Eq)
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
		g.h141v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n759 rt.Node) iter.Seq[rt.Node] { return ix.Children(n759, 4) }), func(n760 rt.Node) iter.Seq[rt.Node] { return ix.Children(n760, 49) }), func(n761 rt.Node) iter.Seq[rt.Node] { return ix.Children(n761, 50) }))
		g.h141ok = true
	}
	return rt.SliceSeq(g.h141v)
}

func (g *globals) h142() iter.Seq[rt.Node] {
	if !g.h142ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h142v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n762 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n762, 49), func(p763 rt.Node) bool {
				return rt.Any(ix.Children(p763, 21), func(m764 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m764, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n765 rt.Node) iter.Seq[rt.Node] { return ix.Children(n765, 50) }))
		g.h142ok = true
	}
	return rt.SliceSeq(g.h142v)
}

func (g *globals) h143() iter.Seq[rt.Node] {
	if !g.h143ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h143v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p766 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p766, 16)), rt.BoolOpt(false), rt.Eq) }), func(n767 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n767, 20), func(p768 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p768, 2))), "S", rt.Eq)
			}), func(p769 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p769, 21), func(m770 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m770, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h143ok = true
	}
	return rt.SliceSeq(g.h143v)
}

func (g *globals) h144() iter.Seq[rt.Node] {
	if !g.h144ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h144v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p771 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p771, 16)), rt.BoolOpt(true), rt.Eq) }), func(n772 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n772, 20), func(p773 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p773, 2))), "S", rt.Eq)
			}), func(p774 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p774, 21), func(m775 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m775, 2)))) }), "VAT", rt.Eq)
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
		g.h145v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n776 rt.Node) iter.Seq[rt.Node] { return ix.Children(n776, 4) }), func(n777 rt.Node) iter.Seq[rt.Node] { return ix.Children(n777, 49) }), func(n778 rt.Node) iter.Seq[rt.Node] { return ix.Children(n778, 50) }))
		g.h145ok = true
	}
	return rt.SliceSeq(g.h145v)
}

func (g *globals) h146() iter.Seq[rt.Node] {
	if !g.h146ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h146v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n779 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n779, 49), func(p780 rt.Node) bool {
				return rt.Any(ix.Children(p780, 21), func(m781 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m781, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n782 rt.Node) iter.Seq[rt.Node] { return ix.Children(n782, 50) }))
		g.h146ok = true
	}
	return rt.SliceSeq(g.h146v)
}

func (g *globals) h147() iter.Seq[rt.Node] {
	if !g.h147ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h147v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p783 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p783, 16)), rt.BoolOpt(true), rt.Eq) }), func(n784 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n784, 20), func(p785 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p785, 2))), "S", rt.Eq)
			}), func(p786 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p786, 21), func(m787 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m787, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h147ok = true
	}
	return rt.SliceSeq(g.h147v)
}

func (g *globals) h148() iter.Seq[rt.Node] {
	if !g.h148ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h148v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p788 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p788, 21), func(m789 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m789, 2)))) }), "VAT", rt.Eq)
		}), func(n790 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n790, 2), func(p791 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p791)), "Z", rt.Eq) })
		}))
		g.h148ok = true
	}
	return rt.SliceSeq(g.h148v)
}

func (g *globals) h149() iter.Seq[rt.Node] {
	if !g.h149ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h149v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p792 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p792, 21), func(m793 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m793, 2)))) }), "VAT", rt.Eq)
		}), func(n794 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n794, 2), func(p795 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p795)), "Z", rt.Eq) })
		}))
		g.h149ok = true
	}
	return rt.SliceSeq(g.h149v)
}

func (g *globals) h150() iter.Seq[rt.Node] {
	if !g.h150ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h150v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p802 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p802, 21), func(m803 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m803, 2)))) }), "VAT", rt.Eq)
		}), func(n804 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n804, 2), func(p805 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p805)), "Z", rt.Eq) })
		}))
		g.h150ok = true
	}
	return rt.SliceSeq(g.h150v)
}

func (g *globals) h151() iter.Seq[rt.Node] {
	if !g.h151ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h151v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p806 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p806, 21), func(m807 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m807, 2)))) }), "VAT", rt.Eq)
		}), func(n808 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n808, 2), func(p809 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p809)), "Z", rt.Eq) })
		}))
		g.h151ok = true
	}
	return rt.SliceSeq(g.h151v)
}

func (g *globals) h152() iter.Seq[rt.Node] {
	if !g.h152ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h152v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p810 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p810, 2))), "Z", rt.Eq)
		}), func(p811 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p811, 21), func(m812 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m812, 2)))) }), "VAT", rt.Eq)
		}))
		g.h152ok = true
	}
	return rt.SliceSeq(g.h152v)
}

func (g *globals) h153() iter.Seq[rt.Node] {
	if !g.h153ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h153v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n813 rt.Node) iter.Seq[rt.Node] { return ix.Children(n813, 4) }), func(n814 rt.Node) iter.Seq[rt.Node] { return ix.Children(n814, 49) }), func(n815 rt.Node) iter.Seq[rt.Node] { return ix.Children(n815, 50) }))
		g.h153ok = true
	}
	return rt.SliceSeq(g.h153v)
}

func (g *globals) h154() iter.Seq[rt.Node] {
	if !g.h154ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h154v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n816 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n816, 49), func(p817 rt.Node) bool {
				return rt.Any(ix.Children(p817, 21), func(m818 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m818, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n819 rt.Node) iter.Seq[rt.Node] { return ix.Children(n819, 50) }))
		g.h154ok = true
	}
	return rt.SliceSeq(g.h154v)
}

func (g *globals) h155() iter.Seq[rt.Node] {
	if !g.h155ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h155v = rt.Collect(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 47), func(p820 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p820, 2))), "Z", rt.Eq)
		}), func(p821 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p821, 21), func(m822 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m822, 2)))) }), "VAT", rt.Eq)
		}))
		g.h155ok = true
	}
	return rt.SliceSeq(g.h155v)
}

func (g *globals) h156() iter.Seq[rt.Node] {
	if !g.h156ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h156v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p823 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p823, 16)), rt.BoolOpt(false), rt.Eq) }), func(n824 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n824, 20), func(p825 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p825, 2))), "Z", rt.Eq)
			}), func(p826 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p826, 21), func(m827 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m827, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h156ok = true
	}
	return rt.SliceSeq(g.h156v)
}

func (g *globals) h157() iter.Seq[rt.Node] {
	if !g.h157ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h157v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n828 rt.Node) iter.Seq[rt.Node] { return ix.Children(n828, 4) }), func(n829 rt.Node) iter.Seq[rt.Node] { return ix.Children(n829, 49) }), func(n830 rt.Node) iter.Seq[rt.Node] { return ix.Children(n830, 50) }))
		g.h157ok = true
	}
	return rt.SliceSeq(g.h157v)
}

func (g *globals) h158() iter.Seq[rt.Node] {
	if !g.h158ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h158v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n831 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n831, 49), func(p832 rt.Node) bool {
				return rt.Any(ix.Children(p832, 21), func(m833 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m833, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n834 rt.Node) iter.Seq[rt.Node] { return ix.Children(n834, 50) }))
		g.h158ok = true
	}
	return rt.SliceSeq(g.h158v)
}

func (g *globals) h159() iter.Seq[rt.Node] {
	if !g.h159ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h159v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p835 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p835, 16)), rt.BoolOpt(false), rt.Eq) }), func(n836 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n836, 20), func(p837 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p837, 2))), "Z", rt.Eq)
			}), func(p838 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p838, 21), func(m839 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m839, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h159ok = true
	}
	return rt.SliceSeq(g.h159v)
}

func (g *globals) h160() iter.Seq[rt.Node] {
	if !g.h160ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h160v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p840 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p840, 16)), rt.BoolOpt(true), rt.Eq) }), func(n841 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n841, 20), func(p842 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p842, 2))), "Z", rt.Eq)
			}), func(p843 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p843, 21), func(m844 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m844, 2)))) }), "VAT", rt.Eq)
			})
		}))
		g.h160ok = true
	}
	return rt.SliceSeq(g.h160v)
}

func (g *globals) h161() iter.Seq[rt.Node] {
	if !g.h161ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h161v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 41), func(n845 rt.Node) iter.Seq[rt.Node] { return ix.Children(n845, 4) }), func(n846 rt.Node) iter.Seq[rt.Node] { return ix.Children(n846, 49) }), func(n847 rt.Node) iter.Seq[rt.Node] { return ix.Children(n847, 50) }))
		g.h161ok = true
	}
	return rt.SliceSeq(g.h161v)
}

func (g *globals) h162() iter.Seq[rt.Node] {
	if !g.h162ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h162v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n848 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n848, 49), func(p849 rt.Node) bool {
				return rt.Any(ix.Children(p849, 21), func(m850 rt.Node) bool {
					return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m850, 2)))), "VAT", rt.Eq)
				})
			})
		}), func(n851 rt.Node) iter.Seq[rt.Node] { return ix.Children(n851, 50) }))
		g.h162ok = true
	}
	return rt.SliceSeq(g.h162v)
}

func (g *globals) h163() iter.Seq[rt.Node] {
	if !g.h163ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h163v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p852 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p852, 16)), rt.BoolOpt(true), rt.Eq) }), func(n853 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n853, 20), func(p854 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p854, 2))), "Z", rt.Eq)
			}), func(p855 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p855, 21), func(m856 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m856, 2)))) }), "VAT", rt.Eq)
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
		g.h164v = rt.Collect(ix.Descendants(rt.Node(0), 8))
		g.h164ok = true
	}
	return rt.SliceSeq(g.h164v)
}

func (g *globals) h165() iter.Seq[rt.Node] {
	if !g.h165ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h165v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 20), func(n857 rt.Node) iter.Seq[rt.Node] { return ix.Children(n857, 2) }))
		g.h165ok = true
	}
	return rt.SliceSeq(g.h165v)
}

func (g *globals) h166() iter.Seq[rt.Node] {
	if !g.h166ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h166v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 47), func(n858 rt.Node) iter.Seq[rt.Node] { return ix.Children(n858, 2) }))
		g.h166ok = true
	}
	return rt.SliceSeq(g.h166v)
}

func (g *globals) h167() iter.Seq[rt.Node] {
	if !g.h167ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h167v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 20), func(n859 rt.Node) iter.Seq[rt.Node] { return ix.Children(n859, 2) }))
		g.h167ok = true
	}
	return rt.SliceSeq(g.h167v)
}

func (g *globals) h168() iter.Seq[rt.Node] {
	if !g.h168ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h168v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 47), func(n860 rt.Node) iter.Seq[rt.Node] { return ix.Children(n860, 2) }))
		g.h168ok = true
	}
	return rt.SliceSeq(g.h168v)
}

func (g *globals) h169() iter.Seq[rt.Node] {
	if !g.h169ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h169v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 47), func(n866 rt.Node) iter.Seq[rt.Node] { return ix.Children(n866, 2) }))
		g.h169ok = true
	}
	return rt.SliceSeq(g.h169v)
}

func (g *globals) h170() iter.Seq[rt.Node] {
	if !g.h170ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h170v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 47), func(n872 rt.Node) iter.Seq[rt.Node] { return ix.Children(n872, 2) }))
		g.h170ok = true
	}
	return rt.SliceSeq(g.h170v)
}

func (g *globals) h171() iter.Seq[rt.Node] {
	if !g.h171ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h171v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 47), func(n878 rt.Node) iter.Seq[rt.Node] { return ix.Children(n878, 2) }))
		g.h171ok = true
	}
	return rt.SliceSeq(g.h171v)
}

func (g *globals) h172() iter.Seq[rt.Node] {
	if !g.h172ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h172v = rt.Collect(ix.Descendants(rt.Node(0), 30))
		g.h172ok = true
	}
	return rt.SliceSeq(g.h172v)
}

func (g *globals) h173() iter.Seq[rt.Node] {
	if !g.h173ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h173v = rt.Collect(ix.Descendants(rt.Node(0), 31))
		g.h173ok = true
	}
	return rt.SliceSeq(g.h173v)
}

func (g *globals) h174() iter.Seq[rt.Node] {
	if !g.h174ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h174v = rt.Collect(rt.Filter(d.Children(rt.Node(0)), func(x1788 rt.Node) bool { return d.IsElem(x1788) }))
		g.h174ok = true
	}
	return rt.SliceSeq(g.h174v)
}

func (g *globals) h175() iter.Seq[string] {
	if !g.h175ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h175v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 49), func(n3056 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3056, 50) }), func(n3057 rt.Node) iter.Seq[string] { return d.AttrSeq(n3057, "", "schemeID") }))
		g.h175ok = true
	}
	return rt.SliceSeq(g.h175v)
}

func (g *globals) h176() iter.Seq[string] {
	if !g.h176ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h176v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 7), func(n3072 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3072, 8) }), func(n3073 rt.Node) iter.Seq[string] { return d.AttrSeq(n3073, "", "listID") }))
		g.h176ok = true
	}
	return rt.SliceSeq(g.h176v)
}

func (g *globals) h177() iter.Seq[string] {
	if !g.h177ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h177v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 23), func(n3076 rt.Node) iter.Seq[string] { return d.AttrSeq(n3076, "", "listID") }))
		g.h177ok = true
	}
	return rt.SliceSeq(g.h177v)
}

func (g *globals) h178() iter.Seq[string] {
	if !g.h178ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h178v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3077 rt.Node) iter.Seq[string] { return d.AttrSeq(n3077, "", "unitCodeListID") }))
		g.h178ok = true
	}
	return rt.SliceSeq(g.h178v)
}

func (g *globals) h179() iter.Seq[rt.Node] {
	if !g.h179ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h179v = rt.Collect(ix.Descendants(rt.Node(0), 239))
		g.h179ok = true
	}
	return rt.SliceSeq(g.h179v)
}

func (g *globals) h180() iter.Seq[string] {
	if !g.h180ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h180v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 1), func(p3078 rt.Node) bool {
			return (rt.AnyStr(d.Strings(ix.Children(p3078, 83)), "130", rt.Ne) || !rt.Exists(ix.Children(p3078, 83)))
		}), func(n3079 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3079, 2) }), func(n3080 rt.Node) iter.Seq[string] { return d.AttrSeq(n3080, "", "schemeID") }))
		g.h180ok = true
	}
	return rt.SliceSeq(g.h180v)
}

func (g *globals) h181() iter.Seq[rt.Node] {
	if !g.h181ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h181v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 1), func(p3081 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p3081, 83)), "130", rt.Eq) }), func(n3082 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3082, 110) }))
		g.h181ok = true
	}
	return rt.SliceSeq(g.h181v)
}

func (g *globals) h182() iter.Seq[string] {
	if !g.h182ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h182v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 302), func(n3083 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3083, 2) }), func(n3084 rt.Node) iter.Seq[string] { return d.AttrSeq(n3084, "", "schemeID") }))
		g.h182ok = true
	}
	return rt.SliceSeq(g.h182v)
}

func (g *globals) h183() iter.Seq[string] {
	if !g.h183ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h183v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 307), func(n3085 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3085, 2) }), func(n3086 rt.Node) iter.Seq[string] { return d.AttrSeq(n3086, "", "schemeID") }))
		g.h183ok = true
	}
	return rt.SliceSeq(g.h183v)
}

func (g *globals) h184() iter.Seq[rt.Node] {
	if !g.h184ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h184v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 60), func(n3087 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3087, 15) }), func(n3088 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3088, 23) }))
		g.h184ok = true
	}
	return rt.SliceSeq(g.h184v)
}

func (g *globals) h185() iter.Seq[rt.Node] {
	if !g.h185ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h185v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 60), func(n3089 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3089, 15) }), func(n3090 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3090, 22) }))
		g.h185ok = true
	}
	return rt.SliceSeq(g.h185v)
}

func (g *globals) h186() iter.Seq[rt.Node] {
	if !g.h186ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h186v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 60), func(n3091 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3091, 15) }), func(n3092 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3092, 341) }))
		g.h186ok = true
	}
	return rt.SliceSeq(g.h186v)
}

func (g *globals) h187() iter.Seq[rt.Node] {
	if !g.h187ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h187v = rt.Collect(rt.FlatMap(rt.Filter(ix.Descendants(rt.Node(0), 1), func(p3094 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p3094, 83)), "130", rt.Eq) }), func(n3095 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3095, 82) }))
		g.h187ok = true
	}
	return rt.SliceSeq(g.h187v)
}

func (g *globals) h188() iter.Seq[string] {
	if !g.h188ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h188v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 9), func(n3096 rt.Node) iter.Seq[string] { return d.AttrSeq(n3096, "", "schemeID") }))
		g.h188ok = true
	}
	return rt.SliceSeq(g.h188v)
}

func (g *globals) h189() iter.Seq[string] {
	if !g.h189ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h189v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 10), func(n3097 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3097, 347) }), func(n3098 rt.Node) iter.Seq[string] { return d.AttrSeq(n3098, "", "schemeID") }))
		g.h189ok = true
	}
	return rt.SliceSeq(g.h189v)
}

func (g *globals) h190() iter.Seq[string] {
	if !g.h190ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h190v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 241), func(n3099 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3099, 2) }), func(n3100 rt.Node) iter.Seq[string] { return d.AttrSeq(n3100, "", "schemeID") }))
		g.h190ok = true
	}
	return rt.SliceSeq(g.h190v)
}

func (g *globals) h191() iter.Seq[string] {
	if !g.h191ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h191v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 241), func(n3101 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3101, 247) }), func(n3102 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3102, 2) }), func(n3103 rt.Node) iter.Seq[string] { return d.AttrSeq(n3103, "", "schemeID") }))
		g.h191ok = true
	}
	return rt.SliceSeq(g.h191v)
}

func (g *globals) h192() iter.Seq[string] {
	if !g.h192ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h192v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 20), func(n3104 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3104, 2) }), func(n3105 rt.Node) iter.Seq[string] { return d.AttrSeq(n3105, "", "schemeID") }))
		g.h192ok = true
	}
	return rt.SliceSeq(g.h192v)
}

func (g *globals) h193() iter.Seq[string] {
	if !g.h193ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h193v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 47), func(n3106 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3106, 2) }), func(n3107 rt.Node) iter.Seq[string] { return d.AttrSeq(n3107, "", "schemeID") }))
		g.h193ok = true
	}
	return rt.SliceSeq(g.h193v)
}

func (g *globals) h194() iter.Seq[rt.Node] {
	if !g.h194ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h194v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 11), func(n3108 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3108, 247) }))
		g.h194ok = true
	}
	return rt.SliceSeq(g.h194v)
}

func (g *globals) h195() iter.Seq[string] {
	if !g.h195ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h195v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3111 rt.Node) iter.Seq[string] { return d.AttrSeq(n3111, "", "schemeName") }))
		g.h195ok = true
	}
	return rt.SliceSeq(g.h195v)
}

func (g *globals) h196() iter.Seq[string] {
	if !g.h196ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h196v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3112 rt.Node) iter.Seq[string] { return d.AttrSeq(n3112, "", "schemeAgencyName") }))
		g.h196ok = true
	}
	return rt.SliceSeq(g.h196v)
}

func (g *globals) h197() iter.Seq[string] {
	if !g.h197ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h197v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3113 rt.Node) iter.Seq[string] { return d.AttrSeq(n3113, "", "schemeDataURI") }))
		g.h197ok = true
	}
	return rt.SliceSeq(g.h197v)
}

func (g *globals) h198() iter.Seq[string] {
	if !g.h198ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h198v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3114 rt.Node) iter.Seq[string] { return d.AttrSeq(n3114, "", "schemeURI") }))
		g.h198ok = true
	}
	return rt.SliceSeq(g.h198v)
}

func (g *globals) h199() iter.Seq[string] {
	if !g.h199ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h199v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3115 rt.Node) iter.Seq[string] { return d.AttrSeq(n3115, "", "format") }))
		g.h199ok = true
	}
	return rt.SliceSeq(g.h199v)
}

func (g *globals) h200() iter.Seq[string] {
	if !g.h200ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h200v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3116 rt.Node) iter.Seq[string] { return d.AttrSeq(n3116, "", "unitCodeListIdentifier") }))
		g.h200ok = true
	}
	return rt.SliceSeq(g.h200v)
}

func (g *globals) h201() iter.Seq[string] {
	if !g.h201ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h201v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3117 rt.Node) iter.Seq[string] { return d.AttrSeq(n3117, "", "unitCodeListAgencyIdentifier") }))
		g.h201ok = true
	}
	return rt.SliceSeq(g.h201v)
}

func (g *globals) h202() iter.Seq[string] {
	if !g.h202ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h202v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3118 rt.Node) iter.Seq[string] { return d.AttrSeq(n3118, "", "unitCodeListAgencyName") }))
		g.h202ok = true
	}
	return rt.SliceSeq(g.h202v)
}

func (g *globals) h203() iter.Seq[string] {
	if !g.h203ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h203v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3119 rt.Node) iter.Seq[string] { return d.AttrSeq(n3119, "", "listAgencyName") }))
		g.h203ok = true
	}
	return rt.SliceSeq(g.h203v)
}

func (g *globals) h204() iter.Seq[string] {
	if !g.h204ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h204v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3120 rt.Node) iter.Seq[string] { return d.AttrSeq(n3120, "", "listName") }))
		g.h204ok = true
	}
	return rt.SliceSeq(g.h204v)
}

func (g *globals) h205() iter.Seq[string] {
	if !g.h205ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h205v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3121 rt.Node) iter.Seq[string] { return d.AttrSeq(n3121, "", "name") }))
		g.h205ok = true
	}
	return rt.SliceSeq(g.h205v)
}

func (g *globals) h206() iter.Seq[string] {
	if !g.h206ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h206v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 74), func(n3122 rt.Node) iter.Seq[string] { return d.AttrSeq(n3122, "", "name") }))
		g.h206ok = true
	}
	return rt.SliceSeq(g.h206v)
}

func (g *globals) h207() iter.Seq[string] {
	if !g.h207ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h207v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3123 rt.Node) iter.Seq[string] { return d.AttrSeq(n3123, "", "languageID") }))
		g.h207ok = true
	}
	return rt.SliceSeq(g.h207v)
}

func (g *globals) h208() iter.Seq[string] {
	if !g.h208ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h208v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3124 rt.Node) iter.Seq[string] { return d.AttrSeq(n3124, "", "listURI") }))
		g.h208ok = true
	}
	return rt.SliceSeq(g.h208v)
}

func (g *globals) h209() iter.Seq[string] {
	if !g.h209ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h209v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3125 rt.Node) iter.Seq[string] { return d.AttrSeq(n3125, "", "listSchemeURI") }))
		g.h209ok = true
	}
	return rt.SliceSeq(g.h209v)
}

func (g *globals) h210() iter.Seq[string] {
	if !g.h210ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h210v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3126 rt.Node) iter.Seq[string] { return d.AttrSeq(n3126, "", "languageLocaleID") }))
		g.h210ok = true
	}
	return rt.SliceSeq(g.h210v)
}

func (g *globals) h211() iter.Seq[string] {
	if !g.h211ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h211v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3127 rt.Node) iter.Seq[string] { return d.AttrSeq(n3127, "", "uri") }))
		g.h211ok = true
	}
	return rt.SliceSeq(g.h211v)
}

func (g *globals) h212() iter.Seq[string] {
	if !g.h212ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h212v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3128 rt.Node) iter.Seq[string] { return d.AttrSeq(n3128, "", "currencyCodeListVersionID") }))
		g.h212ok = true
	}
	return rt.SliceSeq(g.h212v)
}

func (g *globals) h213() iter.Seq[string] {
	if !g.h213ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h213v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3129 rt.Node) iter.Seq[string] { return d.AttrSeq(n3129, "", "characterSetCode") }))
		g.h213ok = true
	}
	return rt.SliceSeq(g.h213v)
}

func (g *globals) h214() iter.Seq[string] {
	if !g.h214ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h214v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3130 rt.Node) iter.Seq[string] { return d.AttrSeq(n3130, "", "encodingCode") }))
		g.h214ok = true
	}
	return rt.SliceSeq(g.h214v)
}

func (g *globals) h215() iter.Seq[string] {
	if !g.h215ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h215v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3131 rt.Node) iter.Seq[string] { return d.AttrSeq(n3131, "", "schemeAgencyID") }))
		g.h215ok = true
	}
	return rt.SliceSeq(g.h215v)
}

func (g *globals) h216() iter.Seq[string] {
	if !g.h216ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h216v = rt.Collect(rt.FlatMap(d.Descendants(rt.Node(0), true), func(n3132 rt.Node) iter.Seq[string] { return d.AttrSeq(n3132, "", "listAgencyID") }))
		g.h216ok = true
	}
	return rt.SliceSeq(g.h216v)
}

func (g *globals) h217() iter.Seq[rt.Node] {
	if !g.h217ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h217v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 72), func(n3175 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n3175, 2), func(p3176 rt.Node) bool {
				return rt.CmpStr(rt.UpperCase(rt.FirstStr(d.AttrSeq(p3176, "", "schemeID"))), "SEPA", rt.Eq)
			})
		}))
		g.h217ok = true
	}
	return rt.SliceSeq(g.h217v)
}

func (g *globals) h218() iter.Seq[rt.Node] {
	if !g.h218ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h218v = rt.Collect(ix.Descendants(rt.Node(0), 346))
		g.h218ok = true
	}
	return rt.SliceSeq(g.h218v)
}

func (g *globals) h219() iter.Seq[rt.Node] {
	if !g.h219ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h219v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 74), func(p3184 rt.Node) bool {
			return !rt.AnyStr(d.Strings(rt.Map(rt.Filter(d.Preceding(p3184), func(x3185 rt.Node) bool { return (ix.Code(x3185) == 74) }), func(m3186 rt.Node) rt.Node { return m3186 })), d.StringValue(p3184), rt.Eq)
		}))
		g.h219ok = true
	}
	return rt.SliceSeq(g.h219v)
}

// contexte : cac:AdditionalDocumentReference
func m1(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r1(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-52] normalize-space(cbc:ID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 2))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-52", Flag: "fatal", Message: "[BR-52]-Each Additional supporting document (BG-24) shall contain a Supporting document reference (BT-122).", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingCustomerParty/cac:Party/cbc:EndpointID
func m2(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p1, ok := d.Parent(node)
		return ok && ((ix.Code(p1) == 4) && func() bool { p2, ok := d.Parent(p1); return ok && (ix.Code(p2) == 5) }())
	}())
}

func r2(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-63] exists(@schemeID)
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "BR-63", Flag: "fatal", Message: "[BR-63]-The Buyer electronic address (BT-49) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingCustomerParty/cac:Party/cac:PostalAddress
func m3(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool {
		p3, ok := d.Parent(node)
		return ok && ((ix.Code(p3) == 4) && func() bool { p4, ok := d.Parent(p3); return ok && (ix.Code(p4) == 5) }())
	}())
}

func r3(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-11] normalize-space(cac:Country/cbc:IdentificationCode) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 7), func(n5 rt.Node) iter.Seq[rt.Node] { return ix.Children(n5, 8) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-11", Flag: "fatal", Message: "[BR-11]-The Buyer postal address shall contain a Buyer country code (BT-55).", Location: d.Location(c0)})
	}
}

// contexte : cac:PaymentMeans/cac:CardAccount/cbc:PrimaryAccountNumberID
func m4(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p6, ok := d.Parent(node)
		return ok && ((ix.Code(p6) == 10) && func() bool { p7, ok := d.Parent(p6); return ok && (ix.Code(p7) == 11) }())
	}())
}

func r4(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-51] string-length(normalize-space(.))<=10
	if !(rt.CmpNum(rt.StringLength(rt.NormalizeSpace(d.StringValue(c0))), rt.DecInt(10), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-51", Flag: "warning", Message: "[BR-51]-In accordance with card payments security standards an invoice should never include a full card primary account number (BT-87). At the moment PCI Security Standards Council has defined that the first 6 digits and last 4 digits are the maximum number of digits to be shown.", Location: d.Location(c0)})
	}
}

// contexte : cac:Delivery/cac:DeliveryLocation/cac:Address
func m5(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool {
		p8, ok := d.Parent(node)
		return ok && ((ix.Code(p8) == 13) && func() bool { p9, ok := d.Parent(p8); return ok && (ix.Code(p9) == 14) }())
	}())
}

func r5(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-57] exists(cac:Country/cbc:IdentificationCode)
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 7), func(n10 rt.Node) iter.Seq[rt.Node] { return ix.Children(n10, 8) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-57", Flag: "fatal", Message: "[BR-57]-Each Deliver to address (BG-15) shall contain a Deliver to country code (BT-80).", Location: d.Location(c0)})
	}
}

// contexte : /ubl:Invoice/cac:AllowanceCharge[cbc:ChargeIndicator = false()] | /cn:CreditNote/cac:AllowanceCharge[cbc:ChargeIndicator = false()]
func m6(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyBool(d.Bools(ix.Children(node, 16)), rt.BoolOpt(false), rt.Eq) && func() bool {
		p11, ok := d.Parent(node)
		return ok && ((ix.Code(p11) == 17) && func() bool { p12, ok := d.Parent(p11); return ok && (p12 == 0) }())
	}()) || ((ix.Code(node) == 15) && rt.AnyBool(d.Bools(ix.Children(node, 16)), rt.BoolOpt(false), rt.Eq) && func() bool {
		p13, ok := d.Parent(node)
		return ok && ((ix.Code(p13) == 18) && func() bool { p14, ok := d.Parent(p13); return ok && (p14 == 0) }())
	}())
}

func r6(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-31] exists(cbc:Amount)
	if !(rt.Exists(ix.Children(c0, 19))) {
		*out = append(*out, rt.ValidationError{ID: "BR-31", Flag: "fatal", Message: "[BR-31]-Each Document level allowance (BG-20) shall have a Document level allowance amount (BT-92).", Location: d.Location(c0)})
	}
	// [BR-32] exists(cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID)
	if !(rt.Exists(rt.FlatMap(rt.Filter(ix.Children(c0, 20), func(p15 rt.Node) bool {
		return rt.AnyStr(rt.Map(ix.Children(p15, 21), func(m16 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m16, 2)))) }), "VAT", rt.Eq)
	}), func(n17 rt.Node) iter.Seq[rt.Node] { return ix.Children(n17, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-32", Flag: "fatal", Message: "[BR-32]-Each Document level allowance (BG-20) shall have a Document level allowance VAT category code (BT-95).", Location: d.Location(c0)})
	}
	// [BR-33] exists(cbc:AllowanceChargeReason) or exists(cbc:AllowanceChargeReasonCode)
	if !(rt.Exists(ix.Children(c0, 22)) || rt.Exists(ix.Children(c0, 23))) {
		*out = append(*out, rt.ValidationError{ID: "BR-33", Flag: "fatal", Message: "[BR-33]-Each Document level allowance (BG-20) shall have a Document level allowance reason (BT-97) or a Document level allowance reason code (BT-98).", Location: d.Location(c0)})
	}
	// [BR-CO-05] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-05", Flag: "fatal", Message: "[BR-CO-05]-Document level allowance reason code (BT-98) and Document level allowance reason (BT-97) shall indicate the same type of allowance.", Location: d.Location(c0)})
	}
	// [BR-CO-21] exists(cbc:AllowanceChargeReason) or exists(cbc:AllowanceChargeReasonCode)
	if !(rt.Exists(ix.Children(c0, 22)) || rt.Exists(ix.Children(c0, 23))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-21", Flag: "fatal", Message: "[BR-CO-21]-Each Document level allowance (BG-20) shall contain a Document level allowance reason (BT-97) or a Document level allowance reason code (BT-98), or both.", Location: d.Location(c0)})
	}
	// [BR-DEC-01] string-length(substring-after(cbc:Amount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 19)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-01", Flag: "fatal", Message: "[BR-DEC-01]-The allowed maximum number of decimals for the Document level allowance amount (BT-92) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-02] string-length(substring-after(cbc:BaseAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 24)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-02", Flag: "fatal", Message: "[BR-DEC-02]-The allowed maximum number of decimals for the Document level allowance base amount (BT-93) is 2.", Location: d.Location(c0)})
	}
}

// contexte : /ubl:Invoice/cac:AllowanceCharge[cbc:ChargeIndicator = true()] | /cn:CreditNote/cac:AllowanceCharge[cbc:ChargeIndicator = true()]
func m7(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyBool(d.Bools(ix.Children(node, 16)), rt.BoolOpt(true), rt.Eq) && func() bool {
		p18, ok := d.Parent(node)
		return ok && ((ix.Code(p18) == 17) && func() bool { p19, ok := d.Parent(p18); return ok && (p19 == 0) }())
	}()) || ((ix.Code(node) == 15) && rt.AnyBool(d.Bools(ix.Children(node, 16)), rt.BoolOpt(true), rt.Eq) && func() bool {
		p20, ok := d.Parent(node)
		return ok && ((ix.Code(p20) == 18) && func() bool { p21, ok := d.Parent(p20); return ok && (p21 == 0) }())
	}())
}

func r7(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-36] exists(cbc:Amount)
	if !(rt.Exists(ix.Children(c0, 19))) {
		*out = append(*out, rt.ValidationError{ID: "BR-36", Flag: "fatal", Message: "[BR-36]-Each Document level charge (BG-21) shall have a Document level charge amount (BT-99).", Location: d.Location(c0)})
	}
	// [BR-37] exists(cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID)
	if !(rt.Exists(rt.FlatMap(rt.Filter(ix.Children(c0, 20), func(p22 rt.Node) bool {
		return rt.AnyStr(rt.Map(ix.Children(p22, 21), func(m23 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m23, 2)))) }), "VAT", rt.Eq)
	}), func(n24 rt.Node) iter.Seq[rt.Node] { return ix.Children(n24, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-37", Flag: "fatal", Message: "[BR-37]-Each Document level charge (BG-21) shall have a Document level charge VAT category code (BT-102).", Location: d.Location(c0)})
	}
	// [BR-38] exists(cbc:AllowanceChargeReason) or exists(cbc:AllowanceChargeReasonCode)
	if !(rt.Exists(ix.Children(c0, 22)) || rt.Exists(ix.Children(c0, 23))) {
		*out = append(*out, rt.ValidationError{ID: "BR-38", Flag: "fatal", Message: "[BR-38]-Each Document level charge (BG-21) shall have a Document level charge reason (BT-104) or a Document level charge reason code (BT-105).", Location: d.Location(c0)})
	}
	// [BR-CO-06] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-06", Flag: "fatal", Message: "[BR-CO-06]-Document level charge reason code (BT-105) and Document level charge reason (BT-104) shall indicate the same type of charge.", Location: d.Location(c0)})
	}
	// [BR-CO-22] exists(cbc:AllowanceChargeReason) or exists(cbc:AllowanceChargeReasonCode)
	if !(rt.Exists(ix.Children(c0, 22)) || rt.Exists(ix.Children(c0, 23))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-22", Flag: "fatal", Message: "[BR-CO-22]-Each Document level charge (BG-21) shall contain a Document level charge reason (BT-104) or a Document level charge reason code (BT-105), or both.", Location: d.Location(c0)})
	}
	// [BR-DEC-05] string-length(substring-after(cbc:Amount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 19)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-05", Flag: "fatal", Message: "[BR-DEC-05]-The allowed maximum number of decimals for the Document level charge amount (BT-99) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-06] string-length(substring-after(cbc:BaseAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 24)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-06", Flag: "fatal", Message: "[BR-DEC-06]-The allowed maximum number of decimals for the Document level charge base amount (BT-100) is 2.", Location: d.Location(c0)})
	}
}

// contexte : cac:LegalMonetaryTotal
func m8(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 25)
}

func r8(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-12] exists(cbc:LineExtensionAmount)
	if !(rt.Exists(ix.Children(c0, 26))) {
		*out = append(*out, rt.ValidationError{ID: "BR-12", Flag: "fatal", Message: "[BR-12]-An Invoice shall have the Sum of Invoice line net amount (BT-106).", Location: d.Location(c0)})
	}
	// [BR-13] exists(cbc:TaxExclusiveAmount)
	if !(rt.Exists(ix.Children(c0, 27))) {
		*out = append(*out, rt.ValidationError{ID: "BR-13", Flag: "fatal", Message: "[BR-13]-An Invoice shall have the Invoice total amount without VAT (BT-109).", Location: d.Location(c0)})
	}
	// [BR-14] exists(cbc:TaxInclusiveAmount)
	if !(rt.Exists(ix.Children(c0, 28))) {
		*out = append(*out, rt.ValidationError{ID: "BR-14", Flag: "fatal", Message: "[BR-14]-An Invoice shall have the Invoice total amount with VAT (BT-112).", Location: d.Location(c0)})
	}
	// [BR-15] exists(cbc:PayableAmount)
	if !(rt.Exists(ix.Children(c0, 29))) {
		*out = append(*out, rt.ValidationError{ID: "BR-15", Flag: "fatal", Message: "[BR-15]-An Invoice shall have the Amount due for payment (BT-115).", Location: d.Location(c0)})
	}
	// [BR-CO-10] (xs:decimal(cbc:LineExtensionAmount) = xs:decimal(round(sum(//(cac:InvoiceLine|cac:CreditNoteLine)/xs:decimal(cbc:LineExtensionAmount)) * 10 * 10) div 100))
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 26)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(g.h0()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-10", Flag: "fatal", Message: "[BR-CO-10]-Sum of Invoice line net amount (BT-106) = Σ Invoice line net amount (BT-131).", Location: d.Location(c0)})
	}
	// [BR-CO-11] xs:decimal(cbc:AllowanceTotalAmount) = (round(sum(../cac:AllowanceCharge[cbc:ChargeIndicator=false()]/xs:decimal(cbc:Amount)) * 10 * 10) div 100) or  (not(cbc:AllowanceTotalAmount) and not(../cac:AllowanceCharge[cbc:ChargeIndicator=false()]))
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 32)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(d.ParentSeq(c0), func(n27 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n27, 15), func(p28 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p28, 16)), rt.BoolOpt(false), rt.Eq) })
	}), func(m29 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m29, 19)) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq) || (!rt.Exists(ix.Children(c0, 32)) && !rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n30 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n30, 15), func(p31 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p31, 16)), rt.BoolOpt(false), rt.Eq) })
	})))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-11", Flag: "fatal", Message: "[BR-CO-11]-Sum of allowances on document level (BT-107) = Σ Document level allowance amount (BT-92).", Location: d.Location(c0)})
	}
	// [BR-CO-12] xs:decimal(cbc:ChargeTotalAmount) = (round(sum(../cac:AllowanceCharge[cbc:ChargeIndicator=true()]/xs:decimal(cbc:Amount)) * 10 * 10) div 100) or (not(cbc:ChargeTotalAmount) and not(../cac:AllowanceCharge[cbc:ChargeIndicator=true()]))
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 33)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(rt.FlatMap(d.ParentSeq(c0), func(n32 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n32, 15), func(p33 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p33, 16)), rt.BoolOpt(true), rt.Eq) })
	}), func(m34 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m34, 19)) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq) || (!rt.Exists(ix.Children(c0, 33)) && !rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n35 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n35, 15), func(p36 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p36, 16)), rt.BoolOpt(true), rt.Eq) })
	})))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-12", Flag: "fatal", Message: "[BR-CO-12]-Sum of charges on document level (BT-108) = Σ Document level charge amount (BT-99).", Location: d.Location(c0)})
	}
	// [BR-CO-13] ((cbc:ChargeTotalAmount) and (cbc:AllowanceTotalAmount) and (xs:decimal(cbc:TaxExclusiveAmount) = round((xs:decimal(cbc:LineExtensionAmount) + xs:decimal(cbc:ChargeTotalAmount) - xs:decimal(cbc:AllowanceTotalAmount)) * 10 * 10) div 100 ))  or (not(cbc:ChargeTotalAmount) and (cbc:AllowanceTotalAmount) and (xs:decimal(cbc:TaxExclusiveAmount) = round((xs:decimal(cbc:LineExtensionAmount) - xs:decimal(cbc:AllowanceTotalAmount)) * 10 * 10 ) div 100)) or ((cbc:ChargeTotalAmount) and not(cbc:AllowanceTotalAmount) and (xs:decimal(cbc:TaxExclusiveAmount) = round((xs:decimal(cbc:LineExtensionAmount) + xs:decimal(cbc:ChargeTotalAmount)) * 10 * 10 ) div 100)) or (not(cbc:ChargeTotalAmount) and not(cbc:AllowanceTotalAmount) and (xs:decimal(cbc:TaxExclusiveAmount) = xs:decimal(cbc:LineExtensionAmount)))
	if !(((((rt.Exists(ix.Children(c0, 33)) && rt.Exists(ix.Children(c0, 32))) && rt.CmpNum(d.FirstDec(ix.Children(c0, 27)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Sub(rt.Add(d.FirstDec(ix.Children(c0, 26)), d.FirstDec(ix.Children(c0, 33))), d.FirstDec(ix.Children(c0, 32))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq)) || ((!rt.Exists(ix.Children(c0, 33)) && rt.Exists(ix.Children(c0, 32))) && rt.CmpNum(d.FirstDec(ix.Children(c0, 27)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Sub(d.FirstDec(ix.Children(c0, 26)), d.FirstDec(ix.Children(c0, 32))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq))) || ((rt.Exists(ix.Children(c0, 33)) && !rt.Exists(ix.Children(c0, 32))) && rt.CmpNum(d.FirstDec(ix.Children(c0, 27)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Add(d.FirstDec(ix.Children(c0, 26)), d.FirstDec(ix.Children(c0, 33))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq))) || ((!rt.Exists(ix.Children(c0, 33)) && !rt.Exists(ix.Children(c0, 32))) && rt.CmpNum(d.FirstDec(ix.Children(c0, 27)), d.FirstDec(ix.Children(c0, 26)), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-13", Flag: "fatal", Message: "[BR-CO-13]-Invoice total amount without VAT (BT-109) = Σ Invoice line net amount (BT-131) - Sum of allowances on document level (BT-107) + Sum of charges on document level (BT-108).", Location: d.Location(c0)})
	}
	// [BR-CO-16] (exists(cbc:PrepaidAmount) and not(exists(cbc:PayableRoundingAmount)) and (xs:decimal(cbc:PayableAmount) = (round((xs:decimal(cbc:TaxInclusiveAmount) - xs:decimal(cbc:PrepaidAmount)) * 10 * 10) div 100))) or (not(exists(cbc:PrepaidAmount)) and not(exists(cbc:PayableRoundingAmount)) and xs:decimal(cbc:PayableAmount) = xs:decimal(cbc:TaxInclusiveAmount)) or (exists(cbc:PrepaidAmount) and exists(cbc:PayableRoundingAmount) and ((round((xs:decimal(cbc:PayableAmount) - xs:decimal(cbc:PayableRoundingAmount)) * 10 * 10) div 100) = (round((xs:decimal(cbc:TaxInclusiveAmount) - xs:decimal(cbc:PrepaidAmount)) * 10 * 10) div 100))) or  (not(exists(cbc:PrepaidAmount)) and exists(cbc:PayableRoundingAmount) and ((round((xs:decimal(cbc:PayableAmount) - xs:decimal(cbc:PayableRoundingAmount)) * 10 * 10) div 100) = xs:decimal(cbc:TaxInclusiveAmount)))
	if !(((((rt.Exists(ix.Children(c0, 34)) && !rt.Exists(ix.Children(c0, 35))) && rt.CmpNum(d.FirstDec(ix.Children(c0, 29)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Sub(d.FirstDec(ix.Children(c0, 28)), d.FirstDec(ix.Children(c0, 34))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq)) || ((!rt.Exists(ix.Children(c0, 34)) && !rt.Exists(ix.Children(c0, 35))) && rt.CmpNum(d.FirstDec(ix.Children(c0, 29)), d.FirstDec(ix.Children(c0, 28)), rt.Eq))) || ((rt.Exists(ix.Children(c0, 34)) && rt.Exists(ix.Children(c0, 35))) && rt.CmpNum(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Sub(d.FirstDec(ix.Children(c0, 29)), d.FirstDec(ix.Children(c0, 35))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Sub(d.FirstDec(ix.Children(c0, 28)), d.FirstDec(ix.Children(c0, 34))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq))) || ((!rt.Exists(ix.Children(c0, 34)) && rt.Exists(ix.Children(c0, 35))) && rt.CmpNum(rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Sub(d.FirstDec(ix.Children(c0, 29)), d.FirstDec(ix.Children(c0, 35))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), d.FirstDec(ix.Children(c0, 28)), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-16", Flag: "fatal", Message: "[BR-CO-16]-Amount due for payment (BT-115) = Invoice total amount with VAT (BT-112) -Paid amount (BT-113) +Rounding amount (BT-114).", Location: d.Location(c0)})
	}
	// [BR-DEC-09] string-length(substring-after(cbc:LineExtensionAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 26)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-09", Flag: "fatal", Message: "[BR-DEC-09]-The allowed maximum number of decimals for the Sum of Invoice line net amount (BT-106) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-10] string-length(substring-after(cbc:AllowanceTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 32)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-10", Flag: "fatal", Message: "[BR-DEC-10]-The allowed maximum number of decimals for the Sum of allowanced on document level (BT-107) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-11] string-length(substring-after(cbc:ChargeTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 33)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-11", Flag: "fatal", Message: "[BR-DEC-11]-The allowed maximum number of decimals for the Sum of charges on document level (BT-108) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-12] string-length(substring-after(cbc:TaxExclusiveAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 27)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-12", Flag: "fatal", Message: "[BR-DEC-12]-The allowed maximum number of decimals for the Invoice total amount without VAT (BT-109) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-14] string-length(substring-after(cbc:TaxInclusiveAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 28)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-14", Flag: "fatal", Message: "[BR-DEC-14]-The allowed maximum number of decimals for the Invoice total amount with VAT (BT-112) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-16] string-length(substring-after(cbc:PrepaidAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 34)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-16", Flag: "fatal", Message: "[BR-DEC-16]-The allowed maximum number of decimals for the Paid amount (BT-113) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-17] string-length(substring-after(cbc:PayableRoundingAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 35)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-17", Flag: "fatal", Message: "[BR-DEC-17]-The allowed maximum number of decimals for the Rounding amount (BT-114) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-18] string-length(substring-after(cbc:PayableAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 29)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-18", Flag: "fatal", Message: "[BR-DEC-18]-The allowed maximum number of decimals for the Amount due for payment (BT-115) is 2.", Location: d.Location(c0)})
	}
}

// contexte : /ubl:Invoice | /cn:CreditNote
func m9(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 17) && func() bool { p37, ok := d.Parent(node); return ok && (p37 == 0) }()) || ((ix.Code(node) == 18) && func() bool { p38, ok := d.Parent(node); return ok && (p38 == 0) }())
}

func r9(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-01] normalize-space(cbc:CustomizationID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 36))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-01", Flag: "fatal", Message: "[BR-01]-An Invoice shall have a Specification identifier (BT-24).", Location: d.Location(c0)})
	}
	// [BR-02] normalize-space(cbc:ID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 2))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-02", Flag: "fatal", Message: "[BR-02]-An Invoice shall have an Invoice number (BT-1).", Location: d.Location(c0)})
	}
	// [BR-03] normalize-space(cbc:IssueDate) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 37))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-03", Flag: "fatal", Message: "[BR-03]-An Invoice shall have an Invoice issue date (BT-2).", Location: d.Location(c0)})
	}
	// [BR-04] normalize-space(cbc:InvoiceTypeCode) != '' or normalize-space(cbc:CreditNoteTypeCode) !=''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 38))), "", rt.Ne) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 39))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-04", Flag: "fatal", Message: "[BR-04]-An Invoice shall have an Invoice type code (BT-3).", Location: d.Location(c0)})
	}
	// [BR-05] normalize-space(cbc:DocumentCurrencyCode) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 40))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-05", Flag: "fatal", Message: "[BR-05]-An Invoice shall have an Invoice currency code (BT-5).", Location: d.Location(c0)})
	}
	// [BR-06] normalize-space(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:RegistrationName) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n39 rt.Node) iter.Seq[rt.Node] { return ix.Children(n39, 4) }), func(n40 rt.Node) iter.Seq[rt.Node] { return ix.Children(n40, 42) }), func(n41 rt.Node) iter.Seq[rt.Node] { return ix.Children(n41, 43) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-06", Flag: "fatal", Message: "[BR-06]-An Invoice shall contain the Seller name (BT-27).", Location: d.Location(c0)})
	}
	// [BR-07] normalize-space(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:RegistrationName) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n42 rt.Node) iter.Seq[rt.Node] { return ix.Children(n42, 4) }), func(n43 rt.Node) iter.Seq[rt.Node] { return ix.Children(n43, 42) }), func(n44 rt.Node) iter.Seq[rt.Node] { return ix.Children(n44, 43) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-07", Flag: "fatal", Message: "[BR-07]-An Invoice shall contain the Buyer name (BT-44).", Location: d.Location(c0)})
	}
	// [BR-08] exists(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n45 rt.Node) iter.Seq[rt.Node] { return ix.Children(n45, 4) }), func(n46 rt.Node) iter.Seq[rt.Node] { return ix.Children(n46, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-08", Flag: "fatal", Message: "[BR-08]-An Invoice shall contain the Seller postal address.", Location: d.Location(c0)})
	}
	// [BR-10] exists(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n47 rt.Node) iter.Seq[rt.Node] { return ix.Children(n47, 4) }), func(n48 rt.Node) iter.Seq[rt.Node] { return ix.Children(n48, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-10", Flag: "fatal", Message: "[BR-10]-An Invoice shall contain the Buyer postal address (BG-8).", Location: d.Location(c0)})
	}
	// [BR-16] exists(cac:InvoiceLine) or exists(cac:CreditNoteLine)
	if !(rt.Exists(ix.Children(c0, 30)) || rt.Exists(ix.Children(c0, 31))) {
		*out = append(*out, rt.ValidationError{ID: "BR-16", Flag: "fatal", Message: "[BR-16]-An Invoice shall have at least one Invoice line (BG-25)", Location: d.Location(c0)})
	}
	// [BR-53] every $taxcurrency in cbc:TaxCurrencyCode satisfies exists(//cac:TaxTotal/cbc:TaxAmount[@currencyID=$taxcurrency])
	if !(rt.All(ix.Children(c0, 44), func(v49 rt.Node) bool {
		return rt.Exists(rt.FlatMap(ix.Descendants(rt.Node(0), 45), func(n52 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n52, 46), func(p53 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p53, "", "currencyID"), d.StringValue(v49), rt.Eq) })
		}))
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-53", Flag: "fatal", Message: "[BR-53]-If the VAT accounting currency code (BT-6) is present, then the Invoice total VAT amount in accounting currency (BT-111) shall be provided.", Location: d.Location(c0)})
	}
	// [BR-AE-01] ((exists(//cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'AE']) or exists(//cac:ClassifiedTaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'AE'])) and (count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'AE']) = 1)) or (not(//cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'AE']) and not(//cac:ClassifiedTaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'AE']))
	if !(((rt.Exists(g.h1()) || rt.Exists(g.h2())) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n62 rt.Node) iter.Seq[rt.Node] { return ix.Children(n62, 48) }), func(n63 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n63, 20), func(p64 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p64, 21), func(m65 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m65, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n66 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n66, 2), func(p67 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p67)), "AE", rt.Eq) })
	})), rt.DecInt(1), rt.Eq)) || (!rt.Exists(g.h3()) && !rt.Exists(g.h4()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-01", Flag: "fatal", Message: "[BR-AE-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Reverse charge\" shall contain in the VAT Breakdown (BG-23) exactly one VAT category code (BT-118) equal with \"VAT reverse charge\".", Location: d.Location(c0)})
	}
	// [BR-AE-02] (exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'AE'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID)) and (exists(//cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) or exists(//cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID))) or not(exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'AE'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !(((rt.Exists(g.h5()) && (rt.Exists(g.h6()) || rt.Exists(g.h7()))) && (rt.Exists(g.h8()) || rt.Exists(g.h9()))) || !rt.Exists(g.h10())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-02", Flag: "fatal", Message: "[BR-AE-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Reverse charge\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) and/or the Buyer legal registration identifier (BT-47).", Location: d.Location(c0)})
	}
	// [BR-AE-03] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID) = 'AE'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID)) and (exists(//cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) or exists(//cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID) = 'AE'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !(((rt.Exists(g.h11()) && (rt.Exists(g.h12()) || rt.Exists(g.h13()))) && (rt.Exists(g.h14()) || rt.Exists(g.h15()))) || !rt.Exists(g.h16())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-03", Flag: "fatal", Message: "[BR-AE-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Reverse charge\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) and/or the Buyer legal registration identifier (BT-47).", Location: d.Location(c0)})
	}
	// [BR-AE-04] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID) = 'AE'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID)) and (exists(//cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) or exists(//cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID) = 'AE'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !(((rt.Exists(g.h17()) && (rt.Exists(g.h18()) || rt.Exists(g.h19()))) && (rt.Exists(g.h20()) || rt.Exists(g.h21()))) || !rt.Exists(g.h22())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-04", Flag: "fatal", Message: "[BR-AE-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Reverse charge\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) and/or the Buyer legal registration identifier (BT-47).", Location: d.Location(c0)})
	}
	// [BR-CO-03] (exists(cbc:TaxPointDate) and not(cac:InvoicePeriod/cbc:DescriptionCode)) or (not(cbc:TaxPointDate) and exists(cac:InvoicePeriod/cbc:DescriptionCode)) or (not(cbc:TaxPointDate) and not(cac:InvoicePeriod/cbc:DescriptionCode))
	if !(((rt.Exists(ix.Children(c0, 52)) && !rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n147 rt.Node) iter.Seq[rt.Node] { return ix.Children(n147, 54) }))) || (!rt.Exists(ix.Children(c0, 52)) && rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n148 rt.Node) iter.Seq[rt.Node] { return ix.Children(n148, 54) })))) || (!rt.Exists(ix.Children(c0, 52)) && !rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n149 rt.Node) iter.Seq[rt.Node] { return ix.Children(n149, 54) })))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-03", Flag: "fatal", Message: "[BR-CO-03]-Value added tax point date (BT-7) and Value added tax point date code (BT-8) are mutually exclusive.", Location: d.Location(c0)})
	}
	// [BR-CO-15] every $Currency in cbc:DocumentCurrencyCode satisfies (count(cac:TaxTotal/xs:decimal(cbc:TaxAmount[@currencyID=$Currency])) eq 1) and (cac:LegalMonetaryTotal/xs:decimal(cbc:TaxInclusiveAmount) = round( (cac:LegalMonetaryTotal/xs:decimal(cbc:TaxExclusiveAmount) + cac:TaxTotal/xs:decimal(cbc:TaxAmount[@currencyID=$Currency])) * 10 * 10) div 100)
	if !(rt.All(ix.Children(c0, 40), func(v150 rt.Node) bool {
		return (rt.CmpNum(rt.Count(rt.MapDec(ix.Children(c0, 45), func(m151 rt.Node) rt.Dec {
			return d.FirstDec(rt.Filter(ix.Children(m151, 46), func(p152 rt.Node) bool {
				return rt.AnyStr(d.AttrSeq(p152, "", "currencyID"), d.StringValue(v150), rt.Eq)
			}))
		})), rt.DecInt(1), rt.Eq) && rt.AnyNum(rt.MapDec(ix.Children(c0, 25), func(m153 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m153, 28)) }), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Add(rt.FirstNum(rt.MapDec(ix.Children(c0, 25), func(m154 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m154, 27)) })), rt.FirstNum(rt.MapDec(ix.Children(c0, 45), func(m155 rt.Node) rt.Dec {
			return d.FirstDec(rt.Filter(ix.Children(m155, 46), func(p156 rt.Node) bool {
				return rt.AnyStr(d.AttrSeq(p156, "", "currencyID"), d.StringValue(v150), rt.Eq)
			}))
		}))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq))
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-15", Flag: "fatal", Message: "[BR-CO-15]-Invoice total amount with VAT (BT-112) = Invoice total amount without VAT (BT-109) + Invoice total VAT amount (BT-110).", Location: d.Location(c0)})
	}
	// [BR-CO-18] exists(cac:TaxTotal/cac:TaxSubtotal)
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 45), func(n157 rt.Node) iter.Seq[rt.Node] { return ix.Children(n157, 48) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-18", Flag: "fatal", Message: "[BR-CO-18]-An Invoice shall at least have one VAT breakdown group (BG-23).", Location: d.Location(c0)})
	}
	// [BR-DEC-13] (//cac:TaxTotal/cbc:TaxAmount[@currencyID = cbc:DocumentCurrencyCode] and (string-length(substring-after(//cac:TaxTotal/cbc:TaxAmount[@currencyID = cbc:DocumentCurrencyCode],'.'))<=2)) or (not(//cac:TaxTotal/cbc:TaxAmount[@currencyID = cbc:DocumentCurrencyCode]))
	if !((rt.Exists(g.h23()) && rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(g.h24()), ".")), rt.DecInt(2), rt.Le)) || !rt.Exists(g.h25())) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-13", Flag: "fatal", Message: "[BR-DEC-13]-The allowed maximum number of decimals for the Invoice total VAT amount (BT-110) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-15] (//cac:TaxTotal/cbc:TaxAmount[@currencyID = cbc:TaxCurrencyCode] and (string-length(substring-after(//cac:TaxTotal/cbc:TaxAmount[@currencyID = cbc:TaxCurrencyCode],'.'))<=2)) or (not(//cac:TaxTotal/cbc:TaxAmount[@currencyID = cbc:TaxCurrencyCode]))
	if !((rt.Exists(g.h26()) && rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(g.h27()), ".")), rt.DecInt(2), rt.Le)) || !rt.Exists(g.h28())) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-15", Flag: "fatal", Message: "[BR-DEC-15]-The allowed maximum number of decimals for the Invoice total VAT amount in accounting currency (BT-111) is 2.", Location: d.Location(c0)})
	}
	// [BR-E-01] ((exists(//cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'E']) or exists(//cac:ClassifiedTaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'E'])) and (count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'E']) = 1)) or (not(//cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'E']) and not(//cac:ClassifiedTaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'E']))
	if !(((rt.Exists(g.h29()) || rt.Exists(g.h30())) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n178 rt.Node) iter.Seq[rt.Node] { return ix.Children(n178, 48) }), func(n179 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n179, 20), func(p180 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p180, 21), func(m181 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m181, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n182 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n182, 2), func(p183 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p183)), "E", rt.Eq) })
	})), rt.DecInt(1), rt.Eq)) || (!rt.Exists(g.h31()) && !rt.Exists(g.h32()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-01", Flag: "fatal", Message: "[BR-E-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Exempt from VAT\" shall contain exactly one VAT breakdown (BG-23) with the VAT category code (BT-118) equal to \"Exempt from VAT\".", Location: d.Location(c0)})
	}
	// [BR-E-02] (exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'E'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'E'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h33()) && (rt.Exists(g.h34()) || rt.Exists(g.h35()))) || !rt.Exists(g.h36())) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-02", Flag: "fatal", Message: "[BR-E-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Exempt from VAT\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-E-03] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='E'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='E'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h37()) && (rt.Exists(g.h38()) || rt.Exists(g.h39()))) || !rt.Exists(g.h40())) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-03", Flag: "fatal", Message: "[BR-E-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Exempt from VAT\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-E-04] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='E'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='E'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h41()) && (rt.Exists(g.h42()) || rt.Exists(g.h43()))) || !rt.Exists(g.h44())) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-04", Flag: "fatal", Message: "[BR-E-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Exempt from VAT\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-G-01] ((exists(//cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'G']) or exists(//cac:ClassifiedTaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'G'])) and (count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'G']) = 1)) or (not(//cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'G']) and not(//cac:ClassifiedTaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'G']))
	if !(((rt.Exists(g.h45()) || rt.Exists(g.h46())) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n247 rt.Node) iter.Seq[rt.Node] { return ix.Children(n247, 48) }), func(n248 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n248, 20), func(p249 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p249, 21), func(m250 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m250, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n251 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n251, 2), func(p252 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p252)), "G", rt.Eq) })
	})), rt.DecInt(1), rt.Eq)) || (!rt.Exists(g.h47()) && !rt.Exists(g.h48()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-01", Flag: "fatal", Message: "[BR-G-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Export outside the EU\" shall contain in the VAT breakdown (BG-23) exactly one VAT category code (BT-118) equal with \"Export outside the EU\".", Location: d.Location(c0)})
	}
	// [BR-G-02] (exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'G'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'G'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h49()) && (rt.Exists(g.h50()) || rt.Exists(g.h51()))) || !rt.Exists(g.h52())) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-02", Flag: "fatal", Message: "[BR-G-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Export outside the EU\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-G-03] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='G']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='G'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h53()) && (rt.Exists(g.h54()) || rt.Exists(g.h55()))) || !rt.Exists(g.h56())) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-03", Flag: "fatal", Message: "[BR-G-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Export outside the EU\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-G-04] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='G']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='G'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h57()) && (rt.Exists(g.h58()) || rt.Exists(g.h59()))) || !rt.Exists(g.h60())) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-04", Flag: "fatal", Message: "[BR-G-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Export outside the EU\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-IC-01] ((exists(//cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'K']) or exists(//cac:ClassifiedTaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'K'])) and (count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'K']) = 1)) or (not(//cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'K']) and not(//cac:ClassifiedTaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'K']))
	if !(((rt.Exists(g.h61()) || rt.Exists(g.h62())) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n318 rt.Node) iter.Seq[rt.Node] { return ix.Children(n318, 48) }), func(n319 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n319, 20), func(p320 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p320, 21), func(m321 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m321, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n322 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n322, 2), func(p323 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p323)), "K", rt.Eq) })
	})), rt.DecInt(1), rt.Eq)) || (!rt.Exists(g.h63()) && !rt.Exists(g.h64()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-01", Flag: "fatal", Message: "[BR-IC-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Intra-community supply\" shall contain in the VAT breakdown (BG-23) exactly one VAT category code (BT-118) equal with \"Intra-community supply\".", Location: d.Location(c0)})
	}
	// [BR-IC-02] (exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'K'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID)) and (exists(//cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'K'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'])
	if !(((rt.Exists(g.h65()) && (rt.Exists(g.h66()) || rt.Exists(g.h67()))) && rt.Exists(g.h68())) || !rt.Exists(g.h69())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-02", Flag: "fatal", Message: "[BR-IC-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Intra-community supply\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-IC-03] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID) = 'K'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID)) and (exists(//cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID) = 'K'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !(((rt.Exists(g.h70()) && (rt.Exists(g.h71()) || rt.Exists(g.h72()))) && rt.Exists(g.h73())) || !rt.Exists(g.h74())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-03", Flag: "fatal", Message: "[BR-IC-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Intra-community supply\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-IC-04] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID) = 'K'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID)) and (exists(//cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID) = 'K'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !(((rt.Exists(g.h75()) && (rt.Exists(g.h76()) || rt.Exists(g.h77()))) && rt.Exists(g.h78())) || !rt.Exists(g.h79())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-04", Flag: "fatal", Message: "[BR-IC-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Intra-community supply\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-IC-11] (exists(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'K'])  and (string-length(cac:Delivery/cbc:ActualDeliveryDate) > 1 or (cac:InvoicePeriod/*))) or (not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'K']))
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n400 rt.Node) iter.Seq[rt.Node] { return ix.Children(n400, 48) }), func(n401 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n401, 20), func(p402 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p402, 21), func(m403 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m403, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n404 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n404, 2), func(p405 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p405)), "K", rt.Eq) })
	})) && (rt.CmpNum(rt.StringLength(d.FirstString(rt.FlatMap(ix.Children(c0, 14), func(n406 rt.Node) iter.Seq[rt.Node] { return ix.Children(n406, 55) }))), rt.DecInt(1), rt.Gt) || rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n407 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(d.Children(n407), func(x408 rt.Node) bool { return d.IsElem(x408) })
	})))) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n409 rt.Node) iter.Seq[rt.Node] { return ix.Children(n409, 48) }), func(n410 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n410, 20), func(p411 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p411, 21), func(m412 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m412, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n413 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n413, 2), func(p414 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p414)), "K", rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-11", Flag: "fatal", Message: "[BR-IC-11]-In an Invoice with a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" the Actual delivery date (BT-72) or the Invoicing period (BG-14) shall not be blank.", Location: d.Location(c0)})
	}
	// [BR-IC-12] (exists(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'K']) and (string-length(cac:Delivery/cac:DeliveryLocation/cac:Address/cac:Country/cbc:IdentificationCode) >1)) or (not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'K']))
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n415 rt.Node) iter.Seq[rt.Node] { return ix.Children(n415, 48) }), func(n416 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n416, 20), func(p417 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p417, 21), func(m418 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m418, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n419 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n419, 2), func(p420 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p420)), "K", rt.Eq) })
	})) && rt.CmpNum(rt.StringLength(d.FirstString(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n421 rt.Node) iter.Seq[rt.Node] { return ix.Children(n421, 13) }), func(n422 rt.Node) iter.Seq[rt.Node] { return ix.Children(n422, 12) }), func(n423 rt.Node) iter.Seq[rt.Node] { return ix.Children(n423, 7) }), func(n424 rt.Node) iter.Seq[rt.Node] { return ix.Children(n424, 8) }))), rt.DecInt(1), rt.Gt)) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n425 rt.Node) iter.Seq[rt.Node] { return ix.Children(n425, 48) }), func(n426 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n426, 20), func(p427 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p427, 21), func(m428 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m428, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n429 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n429, 2), func(p430 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p430)), "K", rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-12", Flag: "fatal", Message: "[BR-IC-12]-In an Invoice with a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" the Deliver to country code (BT-80) shall not be blank.", Location: d.Location(c0)})
	}
	// [BR-IG-01] ((count(//cac:AllowanceCharge/cac:TaxCategory[normalize-space(cbc:ID) = 'L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) + count(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'])) > 0 and count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cbc:ID = 'L']) > 0) or ((count(//cac:AllowanceCharge/cac:TaxCategory[normalize-space(cbc:ID) = 'L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) + count(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'])) = 0 and count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) = 0)
	if !((rt.CmpNum(rt.Add(rt.Count(g.h80()), rt.Count(g.h81())), rt.DecInt(0), rt.Gt) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n438 rt.Node) iter.Seq[rt.Node] { return ix.Children(n438, 48) }), func(n439 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n439, 20), func(p440 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p440, 2)), "L", rt.Eq) })
	})), rt.DecInt(0), rt.Gt)) || (rt.CmpNum(rt.Add(rt.Count(g.h82()), rt.Count(g.h83())), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n448 rt.Node) iter.Seq[rt.Node] { return ix.Children(n448, 48) }), func(n449 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n449, 20), func(p450 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p450, 2))), "L", rt.Eq)
		}), func(p451 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p451, 21), func(m452 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m452, 2)))) }), "VAT", rt.Eq)
		})
	})), rt.DecInt(0), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IG-01", Flag: "fatal", Message: "[BR-IG-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"IGIC\" shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with \"IGIC\".", Location: d.Location(c0)})
	}
	// [BR-IG-02] (exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h84()) && (rt.Exists(g.h85()) || rt.Exists(g.h86()))) || !rt.Exists(g.h87())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IG-02", Flag: "fatal", Message: "[BR-IG-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"IGIC\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-IG-03] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h88()) && (rt.Exists(g.h89()) || rt.Exists(g.h90()))) || !rt.Exists(g.h91())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IG-03", Flag: "fatal", Message: "[BR-IG-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IGIC\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-IG-04] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[cbc:ID='L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h92()) && (rt.Exists(g.h93()) || rt.Exists(g.h94()))) || !rt.Exists(g.h95())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IG-04", Flag: "fatal", Message: "[BR-IG-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IGIC\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-IP-01] ((count(//cac:AllowanceCharge/cac:TaxCategory[normalize-space(cbc:ID) = 'M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) + count(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'])) > 0 and count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cbc:ID = 'M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) > 0) or ((count(//cac:AllowanceCharge/cac:TaxCategory[normalize-space(cbc:ID) = 'M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) + count(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'])) = 0 and count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) = 0)
	if !((rt.CmpNum(rt.Add(rt.Count(g.h96()), rt.Count(g.h97())), rt.DecInt(0), rt.Gt) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n507 rt.Node) iter.Seq[rt.Node] { return ix.Children(n507, 48) }), func(n508 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n508, 20), func(p509 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p509, 2)), "M", rt.Eq) }), func(p510 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p510, 21), func(m511 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m511, 2)))) }), "VAT", rt.Eq)
		})
	})), rt.DecInt(0), rt.Gt)) || (rt.CmpNum(rt.Add(rt.Count(g.h98()), rt.Count(g.h99())), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n519 rt.Node) iter.Seq[rt.Node] { return ix.Children(n519, 48) }), func(n520 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n520, 20), func(p521 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p521, 2))), "M", rt.Eq)
		}), func(p522 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p522, 21), func(m523 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m523, 2)))) }), "VAT", rt.Eq)
		})
	})), rt.DecInt(0), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IP-01", Flag: "fatal", Message: "[BR-IP-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"IPSI\" shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with \"IPSI\".", Location: d.Location(c0)})
	}
	// [BR-IP-02] (exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h100()) && (rt.Exists(g.h101()) || rt.Exists(g.h102()))) || !rt.Exists(g.h103())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IP-02", Flag: "fatal", Message: "[BR-IP-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"IPSI\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-IP-03] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h104()) && (rt.Exists(g.h105()) || rt.Exists(g.h106()))) || !rt.Exists(g.h107())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IP-03", Flag: "fatal", Message: "[BR-IP-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IPSI\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-IP-04] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h108()) && (rt.Exists(g.h109()) || rt.Exists(g.h110()))) || !rt.Exists(g.h111())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IP-04", Flag: "fatal", Message: "[BR-IP-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IPSI\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-O-01] ((exists(//cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O']) or exists(//cac:ClassifiedTaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O'])) and (count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O']) = 1)) or (not(//cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O']) and not(//cac:ClassifiedTaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O']))
	if !(((rt.Exists(g.h112()) || rt.Exists(g.h113())) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n579 rt.Node) iter.Seq[rt.Node] { return ix.Children(n579, 48) }), func(n580 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n580, 20), func(p581 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p581, 21), func(m582 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m582, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n583 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n583, 2), func(p584 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p584)), "O", rt.Eq) })
	})), rt.DecInt(1), rt.Eq)) || (!rt.Exists(g.h114()) && !rt.Exists(g.h115()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-01", Flag: "fatal", Message: "[BR-O-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Not subject to VAT\" shall contain exactly one VAT breakdown group (BG-23) with the VAT category code (BT-118) equal to \"Not subject to VAT\".", Location: d.Location(c0)})
	}
	// [BR-O-02] (exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (not(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) and not(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) and not(//cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'])
	if !((rt.Exists(g.h116()) && ((!rt.Exists(g.h117()) && !rt.Exists(g.h118())) && !rt.Exists(g.h119()))) || !rt.Exists(g.h120())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-02", Flag: "fatal", Message: "[BR-O-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Not subject to VAT\" shall not contain the Seller VAT identifier (BT-31), the Seller tax representative VAT identifier (BT-63) or the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-O-03] (exists((/ubl:Invoice|/cn:CreditNote)/cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID) = 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (not(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) and not(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) and not(//cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists((/ubl:Invoice|/cn:CreditNote)/cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID) = 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(g.h121(), g.h122()), func(n613 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n613, 15), func(p614 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p614, 16)), rt.BoolOpt(false), rt.Eq) })
	}), func(n615 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n615, 20), func(p616 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p616, 2))), "O", rt.Eq)
		}), func(p617 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p617, 21), func(m618 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m618, 2)))) }), "VAT", rt.Eq)
		})
	})) && ((!rt.Exists(g.h123()) && !rt.Exists(g.h124())) && !rt.Exists(g.h125()))) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(g.h121(), g.h122()), func(n633 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n633, 15), func(p634 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p634, 16)), rt.BoolOpt(false), rt.Eq) })
	}), func(n635 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n635, 20), func(p636 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p636, 2))), "O", rt.Eq)
		}), func(p637 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p637, 21), func(m638 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m638, 2)))) }), "VAT", rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-03", Flag: "fatal", Message: "[BR-O-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Not subject to VAT\" shall not contain the Seller VAT identifier (BT-31), the Seller tax representative VAT identifier (BT-63) or the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-O-04] (exists((/ubl:Invoice|/cn:CreditNote)/cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID) = 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (not(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) and not(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID) and not(//cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists((/ubl:Invoice|/cn:CreditNote)/cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID) = 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(g.h121(), g.h122()), func(n639 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n639, 15), func(p640 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p640, 16)), rt.BoolOpt(true), rt.Eq) })
	}), func(n641 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n641, 20), func(p642 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p642, 2))), "O", rt.Eq)
		}), func(p643 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p643, 21), func(m644 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m644, 2)))) }), "VAT", rt.Eq)
		})
	})) && ((!rt.Exists(g.h126()) && !rt.Exists(g.h127())) && !rt.Exists(g.h128()))) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(g.h121(), g.h122()), func(n659 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n659, 15), func(p660 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p660, 16)), rt.BoolOpt(true), rt.Eq) })
	}), func(n661 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n661, 20), func(p662 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p662, 2))), "O", rt.Eq)
		}), func(p663 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p663, 21), func(m664 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m664, 2)))) }), "VAT", rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-04", Flag: "fatal", Message: "[BR-O-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Not subject to VAT\" shall not contain the Seller VAT identifier (BT-31), the Seller tax representative VAT identifier (BT-63) or the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-O-11] (exists(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O']) and count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) != 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) = 0) or not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O'])
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n665 rt.Node) iter.Seq[rt.Node] { return ix.Children(n665, 48) }), func(n666 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n666, 20), func(p667 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p667, 21), func(m668 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m668, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n669 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n669, 2), func(p670 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p670)), "O", rt.Eq) })
	})) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n671 rt.Node) iter.Seq[rt.Node] { return ix.Children(n671, 48) }), func(n672 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n672, 20), func(p673 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p673, 2))), "O", rt.Ne)
		}), func(p674 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p674, 21), func(m675 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m675, 2)))) }), "VAT", rt.Eq)
		})
	})), rt.DecInt(0), rt.Eq)) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n676 rt.Node) iter.Seq[rt.Node] { return ix.Children(n676, 48) }), func(n677 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n677, 20), func(p678 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p678, 21), func(m679 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m679, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n680 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n680, 2), func(p681 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p681)), "O", rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-11", Flag: "fatal", Message: "[BR-O-11]-An Invoice that contains a VAT breakdown group (BG-23) with a VAT category code (BT-118) \"Not subject to VAT\" shall not contain other VAT breakdown groups (BG-23).", Location: d.Location(c0)})
	}
	// [BR-O-12] (exists(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O']) and count(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) != 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) = 0) or not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O'])
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n682 rt.Node) iter.Seq[rt.Node] { return ix.Children(n682, 48) }), func(n683 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n683, 20), func(p684 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p684, 21), func(m685 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m685, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n686 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n686, 2), func(p687 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p687)), "O", rt.Eq) })
	})) && rt.CmpNum(rt.Count(g.h129()), rt.DecInt(0), rt.Eq)) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n691 rt.Node) iter.Seq[rt.Node] { return ix.Children(n691, 48) }), func(n692 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n692, 20), func(p693 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p693, 21), func(m694 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m694, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n695 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n695, 2), func(p696 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p696)), "O", rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-12", Flag: "fatal", Message: "[BR-O-12]-An Invoice that contains a VAT breakdown group (BG-23) with a VAT category code (BT-118) \"Not subject to VAT\" shall not contain an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is not \"Not subject to VAT\".", Location: d.Location(c0)})
	}
	// [BR-O-13] (exists(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O']) and count(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID) != 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) = 0) or not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O'])
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n697 rt.Node) iter.Seq[rt.Node] { return ix.Children(n697, 48) }), func(n698 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n698, 20), func(p699 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p699, 21), func(m700 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m700, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n701 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n701, 2), func(p702 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p702)), "O", rt.Eq) })
	})) && rt.CmpNum(rt.Count(g.h130()), rt.DecInt(0), rt.Eq)) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n708 rt.Node) iter.Seq[rt.Node] { return ix.Children(n708, 48) }), func(n709 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n709, 20), func(p710 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p710, 21), func(m711 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m711, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n712 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n712, 2), func(p713 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p713)), "O", rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-13", Flag: "fatal", Message: "[BR-O-13]-An Invoice that contains a VAT breakdown group (BG-23) with a VAT category code (BT-118) \"Not subject to VAT\" shall not contain Document level allowances (BG-20) where Document level allowance VAT category code (BT-95) is not \"Not subject to VAT\".", Location: d.Location(c0)})
	}
	// [BR-O-14] (exists(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O']) and count(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID) != 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) = 0) or not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'O'])
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n714 rt.Node) iter.Seq[rt.Node] { return ix.Children(n714, 48) }), func(n715 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n715, 20), func(p716 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p716, 21), func(m717 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m717, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n718 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n718, 2), func(p719 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p719)), "O", rt.Eq) })
	})) && rt.CmpNum(rt.Count(g.h131()), rt.DecInt(0), rt.Eq)) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n725 rt.Node) iter.Seq[rt.Node] { return ix.Children(n725, 48) }), func(n726 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n726, 20), func(p727 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p727, 21), func(m728 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m728, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n729 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n729, 2), func(p730 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p730)), "O", rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-14", Flag: "fatal", Message: "[BR-O-14]-An Invoice that contains a VAT breakdown group (BG-23) with a VAT category code (BT-118) \"Not subject to VAT\" shall not contain Document level charges (BG-21) where Document level charge VAT category code (BT-102) is not \"Not subject to VAT\".", Location: d.Location(c0)})
	}
	// [BR-S-01] ((count(//cac:AllowanceCharge/cac:TaxCategory[normalize-space(cbc:ID) = 'S']) + count(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'S'])) > 0 and count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'S']) > 0) or ((count(//cac:AllowanceCharge/cac:TaxCategory[normalize-space(cbc:ID) = 'S']) + count(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'S'])) = 0 and count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'S']) = 0)
	if !((rt.CmpNum(rt.Add(rt.Count(g.h132()), rt.Count(g.h133())), rt.DecInt(0), rt.Gt) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n734 rt.Node) iter.Seq[rt.Node] { return ix.Children(n734, 48) }), func(n735 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n735, 20), func(p736 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p736, 2))), "S", rt.Eq)
		})
	})), rt.DecInt(0), rt.Gt)) || (rt.CmpNum(rt.Add(rt.Count(g.h134()), rt.Count(g.h135())), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n740 rt.Node) iter.Seq[rt.Node] { return ix.Children(n740, 48) }), func(n741 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n741, 20), func(p742 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(p742, 2))), "S", rt.Eq)
		})
	})), rt.DecInt(0), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-01", Flag: "fatal", Message: "[BR-S-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Standard rated\" shall contain in the VAT breakdown (BG-23) at least one VAT category code (BT-118) equal with \"Standard rated\".", Location: d.Location(c0)})
	}
	// [BR-S-02] (exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'S'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'S']))
	if !((rt.Exists(g.h136()) && (rt.Exists(g.h137()) || rt.Exists(g.h138()))) || !rt.Exists(g.h139())) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-02", Flag: "fatal", Message: "[BR-S-02]-An Invoice that contains an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Standard rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-S-03] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='S'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='S'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h140()) && (rt.Exists(g.h141()) || rt.Exists(g.h142()))) || !rt.Exists(g.h143())) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-03", Flag: "fatal", Message: "[BR-S-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Standard rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-S-04] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='S'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='S'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h144()) && (rt.Exists(g.h145()) || rt.Exists(g.h146()))) || !rt.Exists(g.h147())) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-04", Flag: "fatal", Message: "[BR-S-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Standard rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-Z-01] ((exists(//cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'Z']) or exists(//cac:ClassifiedTaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'Z'])) and (count(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'Z']) = 1)) or (not(//cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'Z']) and not(//cac:ClassifiedTaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID[normalize-space(.) = 'Z']))
	if !(((rt.Exists(g.h148()) || rt.Exists(g.h149())) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n796 rt.Node) iter.Seq[rt.Node] { return ix.Children(n796, 48) }), func(n797 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n797, 20), func(p798 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p798, 21), func(m799 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m799, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n800 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n800, 2), func(p801 rt.Node) bool { return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p801)), "Z", rt.Eq) })
	})), rt.DecInt(1), rt.Eq)) || (!rt.Exists(g.h150()) && !rt.Exists(g.h151()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-01", Flag: "fatal", Message: "[BR-Z-01]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95 or BT-102) is \"Zero rated\" shall contain in the VAT breakdown (BG-23) exactly one VAT category code (BT-118) equal with \"Zero rated\".", Location: d.Location(c0)})
	}
	// [BR-Z-02] (exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'Z'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'Z'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h152()) && (rt.Exists(g.h153()) || rt.Exists(g.h154()))) || !rt.Exists(g.h155())) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-02", Flag: "fatal", Message: "[BR-Z-02]-An Invoice that contains an Invoice line where the Invoiced item VAT category code (BT-151) is \"Zero rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-Z-03] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='Z'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID) or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID) = 'Z'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h156()) && (rt.Exists(g.h157()) || rt.Exists(g.h158()))) || !rt.Exists(g.h159())) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-03", Flag: "fatal", Message: "[BR-Z-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Zero rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-Z-04] (exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='Z'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']) and (exists(//cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:CompanyID)or exists(//cac:TaxRepresentativeParty/cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID))) or not(exists(//cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID) = 'Z'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']))
	if !((rt.Exists(g.h160()) && (rt.Exists(g.h161()) || rt.Exists(g.h162()))) || !rt.Exists(g.h163())) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-04", Flag: "fatal", Message: "[BR-Z-04]-An Invoice that contains a Document level charge where the Document level charge VAT category code (BT-102) is \"Zero rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-B-01] (not(//cbc:IdentificationCode != 'IT') and (//cac:TaxCategory/cbc:ID ='B' or //cac:ClassifiedTaxCategory/cbc:ID = 'B')) or (not(//cac:TaxCategory/cbc:ID ='B' or //cac:ClassifiedTaxCategory/cbc:ID = 'B'))
	if !((!rt.AnyStr(d.Strings(g.h164()), "IT", rt.Ne) && (rt.AnyStr(d.Strings(g.h165()), "B", rt.Eq) || rt.AnyStr(d.Strings(g.h166()), "B", rt.Eq))) || !(rt.AnyStr(d.Strings(g.h167()), "B", rt.Eq) || rt.AnyStr(d.Strings(g.h168()), "B", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-B-01", Flag: "fatal", Message: "[BR-B-01]-An Invoice where the VAT category code (BT-151, BT-95 or BT-102) is “Split payment” shall be a domestic Italian invoice.", Location: d.Location(c0)})
	}
	// [BR-B-02] ((cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cbc:ID ='B' or cac:AllowanceCharge/cac:TaxCategory/cbc:ID ='B' or //cac:ClassifiedTaxCategory/cbc:ID = 'B') and (not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cbc:ID ='S' or cac:AllowanceCharge/cac:TaxCategory/cbc:ID ='S' or //cac:ClassifiedTaxCategory/cbc:ID = 'S'))) or (not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cbc:ID ='B' or cac:AllowanceCharge/cac:TaxCategory/cbc:ID ='B' or //cac:ClassifiedTaxCategory/cbc:ID = 'B'))
	if !((((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n861 rt.Node) iter.Seq[rt.Node] { return ix.Children(n861, 48) }), func(n862 rt.Node) iter.Seq[rt.Node] { return ix.Children(n862, 20) }), func(n863 rt.Node) iter.Seq[rt.Node] { return ix.Children(n863, 2) })), "B", rt.Eq) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n864 rt.Node) iter.Seq[rt.Node] { return ix.Children(n864, 20) }), func(n865 rt.Node) iter.Seq[rt.Node] { return ix.Children(n865, 2) })), "B", rt.Eq)) || rt.AnyStr(d.Strings(g.h169()), "B", rt.Eq)) && !((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n867 rt.Node) iter.Seq[rt.Node] { return ix.Children(n867, 48) }), func(n868 rt.Node) iter.Seq[rt.Node] { return ix.Children(n868, 20) }), func(n869 rt.Node) iter.Seq[rt.Node] { return ix.Children(n869, 2) })), "S", rt.Eq) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n870 rt.Node) iter.Seq[rt.Node] { return ix.Children(n870, 20) }), func(n871 rt.Node) iter.Seq[rt.Node] { return ix.Children(n871, 2) })), "S", rt.Eq)) || rt.AnyStr(d.Strings(g.h170()), "S", rt.Eq))) || !((rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n873 rt.Node) iter.Seq[rt.Node] { return ix.Children(n873, 48) }), func(n874 rt.Node) iter.Seq[rt.Node] { return ix.Children(n874, 20) }), func(n875 rt.Node) iter.Seq[rt.Node] { return ix.Children(n875, 2) })), "B", rt.Eq) || rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n876 rt.Node) iter.Seq[rt.Node] { return ix.Children(n876, 20) }), func(n877 rt.Node) iter.Seq[rt.Node] { return ix.Children(n877, 2) })), "B", rt.Eq)) || rt.AnyStr(d.Strings(g.h171()), "B", rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-B-02", Flag: "fatal", Message: "[BR-B-02]-An Invoice that contains an Invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95, BT-118 or BT-102) is “Split payment\" shall not contain an invoice line (BG-25), a Document level allowance (BG-20) or a Document level charge (BG-21) where the VAT category code (BT-151, BT-95, BT-118 or BT-102) is “Standard rated”.", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine | cac:CreditNoteLine
func m10(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 30) || (ix.Code(node) == 31)
}

func r10(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-21] normalize-space(cbc:ID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 2))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-21", Flag: "fatal", Message: "[BR-21]-Each Invoice line (BG-25) shall have an Invoice line identifier (BT-126).", Location: d.Location(c0)})
	}
	// [BR-22] exists(cbc:InvoicedQuantity) or exists(cbc:CreditedQuantity)
	if !(rt.Exists(ix.Children(c0, 56)) || rt.Exists(ix.Children(c0, 57))) {
		*out = append(*out, rt.ValidationError{ID: "BR-22", Flag: "fatal", Message: "[BR-22]-Each Invoice line (BG-25) shall have an Invoiced quantity (BT-129).", Location: d.Location(c0)})
	}
	// [BR-23] exists(cbc:InvoicedQuantity/@unitCode) or exists(cbc:CreditedQuantity/@unitCode)
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 56), func(n879 rt.Node) iter.Seq[string] { return d.AttrSeq(n879, "", "unitCode") })) || rt.Exists(rt.FlatMap(ix.Children(c0, 57), func(n880 rt.Node) iter.Seq[string] { return d.AttrSeq(n880, "", "unitCode") }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-23", Flag: "fatal", Message: "[BR-23]-An Invoice line (BG-25) shall have an Invoiced quantity unit of measure code (BT-130).", Location: d.Location(c0)})
	}
	// [BR-24] exists(cbc:LineExtensionAmount)
	if !(rt.Exists(ix.Children(c0, 26))) {
		*out = append(*out, rt.ValidationError{ID: "BR-24", Flag: "fatal", Message: "[BR-24]-Each Invoice line (BG-25) shall have an Invoice line net amount (BT-131).", Location: d.Location(c0)})
	}
	// [BR-25] normalize-space(cac:Item/cbc:Name) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 58), func(n881 rt.Node) iter.Seq[rt.Node] { return ix.Children(n881, 59) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-25", Flag: "fatal", Message: "[BR-25]-Each Invoice line (BG-25) shall contain the Item name (BT-153).", Location: d.Location(c0)})
	}
	// [BR-26] exists(cac:Price/cbc:PriceAmount)
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 60), func(n882 rt.Node) iter.Seq[rt.Node] { return ix.Children(n882, 61) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-26", Flag: "fatal", Message: "[BR-26]-Each Invoice line (BG-25) shall contain the Item net price (BT-146).", Location: d.Location(c0)})
	}
	// [BR-27] (cac:Price/cbc:PriceAmount) >= 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(ix.Children(c0, 60), func(n883 rt.Node) iter.Seq[rt.Node] { return ix.Children(n883, 61) })), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-27", Flag: "fatal", Message: "[BR-27]-The Item net price (BT-146) shall NOT be negative.", Location: d.Location(c0)})
	}
	// [BR-28] (cac:Price/cac:AllowanceCharge/cbc:BaseAmount) >= 0 or not(exists(cac:Price/cac:AllowanceCharge/cbc:BaseAmount))
	if !(rt.AnyNum(d.Decs(rt.FlatMap(rt.FlatMap(ix.Children(c0, 60), func(n884 rt.Node) iter.Seq[rt.Node] { return ix.Children(n884, 15) }), func(n885 rt.Node) iter.Seq[rt.Node] { return ix.Children(n885, 24) })), rt.DecInt(0), rt.Ge) || !rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 60), func(n886 rt.Node) iter.Seq[rt.Node] { return ix.Children(n886, 15) }), func(n887 rt.Node) iter.Seq[rt.Node] { return ix.Children(n887, 24) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-28", Flag: "fatal", Message: "[BR-28]-The Item gross price (BT-148) shall NOT be negative.", Location: d.Location(c0)})
	}
	// [BR-CO-04] (cac:Item/cac:ClassifiedTaxCategory[cac:TaxScheme/(normalize-space(upper-case(cbc:ID))='VAT')]/cbc:ID)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 58), func(n888 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n888, 47), func(p889 rt.Node) bool {
			return rt.Any(ix.Children(p889, 21), func(m890 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m890, 2)))), "VAT", rt.Eq)
			})
		})
	}), func(n891 rt.Node) iter.Seq[rt.Node] { return ix.Children(n891, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-04", Flag: "fatal", Message: "[BR-CO-04]-Each Invoice line (BG-25) shall be categorized with an Invoiced item VAT category code (BT-151).", Location: d.Location(c0)})
	}
	// [BR-DEC-23] string-length(substring-after(cbc:LineExtensionAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 26)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-23", Flag: "fatal", Message: "[BR-DEC-23]-The allowed maximum number of decimals for the Invoice line net amount (BT-131) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //cac:InvoiceLine/cac:AllowanceCharge[cbc:ChargeIndicator = false()] | //cac:CreditNoteLine/cac:AllowanceCharge[cbc:ChargeIndicator = false()]
func m11(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyBool(d.Bools(ix.Children(node, 16)), rt.BoolOpt(false), rt.Eq) && func() bool { p892, ok := d.Parent(node); return ok && (ix.Code(p892) == 30) }()) || ((ix.Code(node) == 15) && rt.AnyBool(d.Bools(ix.Children(node, 16)), rt.BoolOpt(false), rt.Eq) && func() bool { p893, ok := d.Parent(node); return ok && (ix.Code(p893) == 31) }())
}

func r11(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-41] exists(cbc:Amount)
	if !(rt.Exists(ix.Children(c0, 19))) {
		*out = append(*out, rt.ValidationError{ID: "BR-41", Flag: "fatal", Message: "[BR-41]-Each Invoice line allowance (BG-27) shall have an Invoice line allowance amount (BT-136).", Location: d.Location(c0)})
	}
	// [BR-42] exists(cbc:AllowanceChargeReason) or exists(cbc:AllowanceChargeReasonCode)
	if !(rt.Exists(ix.Children(c0, 22)) || rt.Exists(ix.Children(c0, 23))) {
		*out = append(*out, rt.ValidationError{ID: "BR-42", Flag: "fatal", Message: "[BR-42]-Each Invoice line allowance (BG-27) shall have an Invoice line allowance reason (BT-139) or an Invoice line allowance reason code (BT-140).", Location: d.Location(c0)})
	}
	// [BR-CO-07] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-07", Flag: "fatal", Message: "[BR-CO-07]-Invoice line allowance reason code (BT-140) and Invoice line allowance reason (BT-139) shall indicate the same type of allowance reason.", Location: d.Location(c0)})
	}
	// [BR-CO-23] exists(cbc:AllowanceChargeReason) or exists(cbc:AllowanceChargeReasonCode)
	if !(rt.Exists(ix.Children(c0, 22)) || rt.Exists(ix.Children(c0, 23))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-23", Flag: "fatal", Message: "[BR-CO-23]-Each Invoice line allowance (BG-27) shall contain an Invoice line allowance reason (BT-139) or an Invoice line allowance reason code (BT-140), or both.", Location: d.Location(c0)})
	}
	// [BR-DEC-24] string-length(substring-after(cbc:Amount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 19)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-24", Flag: "fatal", Message: "[BR-DEC-24]-The allowed maximum number of decimals for the Invoice line allowance amount (BT-136) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-25] string-length(substring-after(cbc:BaseAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 24)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-25", Flag: "fatal", Message: "[BR-DEC-25]-The allowed maximum number of decimals for the Invoice line allowance base amount (BT-137) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //cac:InvoiceLine/cac:AllowanceCharge[cbc:ChargeIndicator = true()] | //cac:CreditNoteLine/cac:AllowanceCharge[cbc:ChargeIndicator = true()]
func m12(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyBool(d.Bools(ix.Children(node, 16)), rt.BoolOpt(true), rt.Eq) && func() bool { p894, ok := d.Parent(node); return ok && (ix.Code(p894) == 30) }()) || ((ix.Code(node) == 15) && rt.AnyBool(d.Bools(ix.Children(node, 16)), rt.BoolOpt(true), rt.Eq) && func() bool { p895, ok := d.Parent(node); return ok && (ix.Code(p895) == 31) }())
}

func r12(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-43] exists(cbc:Amount)
	if !(rt.Exists(ix.Children(c0, 19))) {
		*out = append(*out, rt.ValidationError{ID: "BR-43", Flag: "fatal", Message: "[BR-43]-Each Invoice line charge (BG-28) shall have an Invoice line charge amount (BT-141).", Location: d.Location(c0)})
	}
	// [BR-44] exists(cbc:AllowanceChargeReason) or exists(cbc:AllowanceChargeReasonCode)
	if !(rt.Exists(ix.Children(c0, 22)) || rt.Exists(ix.Children(c0, 23))) {
		*out = append(*out, rt.ValidationError{ID: "BR-44", Flag: "fatal", Message: "[BR-44]-Each Invoice line charge shall have an Invoice line charge reason or an invoice line allowance reason code.", Location: d.Location(c0)})
	}
	// [BR-CO-08] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-08", Flag: "fatal", Message: "[BR-CO-08]-Invoice line charge reason code (BT-145) and Invoice line charge reason (BT-144) shall indicate the same type of charge reason.", Location: d.Location(c0)})
	}
	// [BR-CO-24] exists(cbc:AllowanceChargeReason) or exists(cbc:AllowanceChargeReasonCode)
	if !(rt.Exists(ix.Children(c0, 22)) || rt.Exists(ix.Children(c0, 23))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-24", Flag: "fatal", Message: "[BR-CO-24]-Each Invoice line charge (BG-28) shall contain an Invoice line charge reason (BT-144) or an Invoice line charge reason code (BT-145), or both.", Location: d.Location(c0)})
	}
	// [BR-DEC-27] string-length(substring-after(cbc:Amount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 19)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-27", Flag: "fatal", Message: "[BR-DEC-27]-The allowed maximum number of decimals for the Invoice line charge amount (BT-141) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-28] string-length(substring-after(cbc:BaseAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 24)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-28", Flag: "fatal", Message: "[BR-DEC-28]-The allowed maximum number of decimals for the Invoice line charge base amount (BT-142) is 2.", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:InvoicePeriod | cac:CreditNoteLine/cac:InvoicePeriod
func m13(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 53) && func() bool { p896, ok := d.Parent(node); return ok && (ix.Code(p896) == 30) }()) || ((ix.Code(node) == 53) && func() bool { p897, ok := d.Parent(node); return ok && (ix.Code(p897) == 31) }())
}

func r13(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-30] (exists(cbc:EndDate) and exists(cbc:StartDate) and xs:date(cbc:EndDate) >= xs:date(cbc:StartDate)) or not(exists(cbc:StartDate)) or not(exists(cbc:EndDate))
	if !((((rt.Exists(ix.Children(c0, 62)) && rt.Exists(ix.Children(c0, 63))) && rt.AnyStr2(rt.Map(d.Strings(ix.Children(c0, 62)), rt.ToDate), rt.Map(d.Strings(ix.Children(c0, 63)), rt.ToDate), rt.Ge)) || !rt.Exists(ix.Children(c0, 63))) || !rt.Exists(ix.Children(c0, 62))) {
		*out = append(*out, rt.ValidationError{ID: "BR-30", Flag: "fatal", Message: "[BR-30]-If both Invoice line period start date (BT-134) and Invoice line period end date (BT-135) are given then the Invoice line period end date (BT-135) shall be later or equal to the Invoice line period start date (BT-134).", Location: d.Location(c0)})
	}
	// [BR-CO-20] exists(cbc:StartDate) or exists(cbc:EndDate)
	if !(rt.Exists(ix.Children(c0, 63)) || rt.Exists(ix.Children(c0, 62))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-20", Flag: "fatal", Message: "[BR-CO-20]-If Invoice line period (BG-26) is used, the Invoice line period start date (BT-134) or the Invoice line period end date (BT-135) shall be filled, or both.", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoicePeriod
func m14(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 53)
}

func r14(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-29] (exists(cbc:EndDate) and exists(cbc:StartDate) and xs:date(cbc:EndDate) >= xs:date(cbc:StartDate)) or not(exists(cbc:StartDate)) or not(exists(cbc:EndDate))
	if !((((rt.Exists(ix.Children(c0, 62)) && rt.Exists(ix.Children(c0, 63))) && rt.AnyStr2(rt.Map(d.Strings(ix.Children(c0, 62)), rt.ToDate), rt.Map(d.Strings(ix.Children(c0, 63)), rt.ToDate), rt.Ge)) || !rt.Exists(ix.Children(c0, 63))) || !rt.Exists(ix.Children(c0, 62))) {
		*out = append(*out, rt.ValidationError{ID: "BR-29", Flag: "fatal", Message: "[BR-29]-If both Invoicing period start date (BT-73) and Invoicing period end date (BT-74) are given then the Invoicing period end date (BT-74) shall be later or equal to the Invoicing period start date (BT-73).", Location: d.Location(c0)})
	}
	// [BR-CO-19] exists(cbc:StartDate) or exists(cbc:EndDate) or (exists(cbc:DescriptionCode) and not(exists(cbc:StartDate)) and not(exists(cbc:EndDate)))
	if !((rt.Exists(ix.Children(c0, 63)) || rt.Exists(ix.Children(c0, 62))) || ((rt.Exists(ix.Children(c0, 54)) && !rt.Exists(ix.Children(c0, 63))) && !rt.Exists(ix.Children(c0, 62)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-19", Flag: "fatal", Message: "[BR-CO-19]-If Invoicing period (BG-14) is used, the Invoicing period start date (BT-73) or the Invoicing period end date (BT-74) shall be filled, or both.", Location: d.Location(c0)})
	}
}

// contexte : //cac:AdditionalItemProperty
func m15(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 64)
}

func r15(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-54] exists(cbc:Name) and exists(cbc:Value)
	if !(rt.Exists(ix.Children(c0, 59)) && rt.Exists(ix.Children(c0, 65))) {
		*out = append(*out, rt.ValidationError{ID: "BR-54", Flag: "fatal", Message: "[BR-54]-Each Item attribute (BG-32) shall contain an Item attribute name (BT-160) and an Item attribute value (BT-161).", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:Item/cac:CommodityClassification/cbc:ItemClassificationCode | cac:CreditNoteLine/cac:Item/cac:CommodityClassification/cbc:ItemClassificationCode
func m16(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 66) && func() bool {
		p898, ok := d.Parent(node)
		return ok && ((ix.Code(p898) == 67) && func() bool {
			p899, ok := d.Parent(p898)
			return ok && ((ix.Code(p899) == 58) && func() bool { p900, ok := d.Parent(p899); return ok && (ix.Code(p900) == 30) }())
		}())
	}()) || ((ix.Code(node) == 66) && func() bool {
		p901, ok := d.Parent(node)
		return ok && ((ix.Code(p901) == 67) && func() bool {
			p902, ok := d.Parent(p901)
			return ok && ((ix.Code(p902) == 58) && func() bool { p903, ok := d.Parent(p902); return ok && (ix.Code(p903) == 31) }())
		}())
	}())
}

func r16(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-65] exists(@listID)
	if !(rt.Exists(d.AttrSeq(c0, "", "listID"))) {
		*out = append(*out, rt.ValidationError{ID: "BR-65", Flag: "fatal", Message: "[BR-65]-The Item classification identifier (BT-158) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:Item/cac:StandardItemIdentification/cbc:ID | cac:CreditNoteLine/cac:Item/cac:StandardItemIdentification/cbc:ID
func m17(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool {
		p904, ok := d.Parent(node)
		return ok && ((ix.Code(p904) == 68) && func() bool {
			p905, ok := d.Parent(p904)
			return ok && ((ix.Code(p905) == 58) && func() bool { p906, ok := d.Parent(p905); return ok && (ix.Code(p906) == 30) }())
		}())
	}()) || ((ix.Code(node) == 2) && func() bool {
		p907, ok := d.Parent(node)
		return ok && ((ix.Code(p907) == 68) && func() bool {
			p908, ok := d.Parent(p907)
			return ok && ((ix.Code(p908) == 58) && func() bool { p909, ok := d.Parent(p908); return ok && (ix.Code(p909) == 31) }())
		}())
	}())
}

func r17(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-64] exists(@schemeID)
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "BR-64", Flag: "fatal", Message: "[BR-64]-The Item standard identifier (BT-157) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
}

// contexte : /ubl:Invoice/cbc:Note | /cn:CreditNote/cbc:Note
func m18(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 69) && func() bool {
		p910, ok := d.Parent(node)
		return ok && ((ix.Code(p910) == 17) && func() bool { p911, ok := d.Parent(p910); return ok && (p911 == 0) }())
	}()) || ((ix.Code(node) == 69) && func() bool {
		p912, ok := d.Parent(node)
		return ok && ((ix.Code(p912) == 18) && func() bool { p913, ok := d.Parent(p912); return ok && (p913 == 0) }())
	}())
}

func r18(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-08] (contains(.,'#') and string-length(substring-before(substring-after(.,'#'),'#'))=3 and ( ( contains(' AAA AAB AAC AAD AAE AAF AAG AAI AAJ AAK AAL AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABQ ABR ABS ABT ABU ABV ABW ABX ABZ ACA ACB ACC ACD ACE ACF ACG ACH ACI ACJ ACK ACL ACM ACN ACO ACP ACQ ACR ACS ACT ACU ACV ACW ACX ACY ACZ ADA ADB ADC ADD ADE ADF ADG ADH ADI ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADS ADT ADU ADV ADW ADX ADY ADZ AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX AFY AFZ AGA AGB AGC AGD AGE AGF AGG AGH AGI AGJ AGK AGL AGM AGN AGO AGP AGQ AGR AGS AGT AGU AGV AGW AGX AGY AGZ AHA AHB AHC AHD AHE AHF AHG AHH AHI AHJ AHK AHL AHM AHN AHO AHP AHQ AHR AHS AHT AHU AHV AHW AHX AHY AHZ AIA AIB AIC AID AIE AIF AIG AIH AII AIJ AIK AIL AIM AIN AIO AIP AIQ AIR AIS AIT AIU AIV AIW AIX AIY AIZ AJA AJB ALC ALD ALE ALF ALG ALH ALI ALJ ALK ALL ALM ALN ALO ALP ALQ ARR ARS AUT AUU AUV AUW AUX AUY AUZ AVA AVB AVC AVD AVE AVF BAG BAH BAI BAJ BAK BAL BAM BAN BAO BAP BAQ BAR BAS BAT BAU BAV BAW BAX BAY BAZ BBA BBB BLC BLD BLE BLF BLG BLH BLI BLJ BLK BLL BLM BLN BLO BLP BLQ BLR BLS BLT BLU BLV BLW BLX BLY BLZ BMA BMB BMC BMD BME BMF BMG BMH CCJ CCK CCL CCM CCN CCO CCI CEX CHG CIP CLP CLR COI CUR CUS DAR DCL DEL DIN DOC DUT EUR FBC GBL GEN GS7 HAN HAZ ICN IIN IMI IND INS INV IRP ITR ITS LAN LIN LOI MCO MDH MKS ORI OSI PAC PAI PAY PKG PKT PMD PMT PRD PRF PRI PUR QIN QQD QUT RAH REG RET REV RQR SAF SIC SIN SLR SPA SPG SPH SPP SPT SRN SSR SUR TCA TDT TRA TRR TXD WHI ZZZ ',substring-before(substring-after(.,'#'),'#') ) ) )) or not(contains(.,'#')) or not(string-length(substring-before(substring-after(.,'#'),'#'))=3)
	if !((((strings.Contains(d.StringValue(c0), "#") && rt.CmpNum(rt.StringLength(rt.SubstringBefore(rt.SubstringAfter(d.StringValue(c0), "#"), "#")), rt.DecInt(3), rt.Eq)) && strings.Contains(" AAA AAB AAC AAD AAE AAF AAG AAI AAJ AAK AAL AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABQ ABR ABS ABT ABU ABV ABW ABX ABZ ACA ACB ACC ACD ACE ACF ACG ACH ACI ACJ ACK ACL ACM ACN ACO ACP ACQ ACR ACS ACT ACU ACV ACW ACX ACY ACZ ADA ADB ADC ADD ADE ADF ADG ADH ADI ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADS ADT ADU ADV ADW ADX ADY ADZ AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX AFY AFZ AGA AGB AGC AGD AGE AGF AGG AGH AGI AGJ AGK AGL AGM AGN AGO AGP AGQ AGR AGS AGT AGU AGV AGW AGX AGY AGZ AHA AHB AHC AHD AHE AHF AHG AHH AHI AHJ AHK AHL AHM AHN AHO AHP AHQ AHR AHS AHT AHU AHV AHW AHX AHY AHZ AIA AIB AIC AID AIE AIF AIG AIH AII AIJ AIK AIL AIM AIN AIO AIP AIQ AIR AIS AIT AIU AIV AIW AIX AIY AIZ AJA AJB ALC ALD ALE ALF ALG ALH ALI ALJ ALK ALL ALM ALN ALO ALP ALQ ARR ARS AUT AUU AUV AUW AUX AUY AUZ AVA AVB AVC AVD AVE AVF BAG BAH BAI BAJ BAK BAL BAM BAN BAO BAP BAQ BAR BAS BAT BAU BAV BAW BAX BAY BAZ BBA BBB BLC BLD BLE BLF BLG BLH BLI BLJ BLK BLL BLM BLN BLO BLP BLQ BLR BLS BLT BLU BLV BLW BLX BLY BLZ BMA BMB BMC BMD BME BMF BMG BMH CCJ CCK CCL CCM CCN CCO CCI CEX CHG CIP CLP CLR COI CUR CUS DAR DCL DEL DIN DOC DUT EUR FBC GBL GEN GS7 HAN HAZ ICN IIN IMI IND INS INV IRP ITR ITS LAN LIN LOI MCO MDH MKS ORI OSI PAC PAI PAY PKG PKT PMD PMT PRD PRF PRI PUR QIN QQD QUT RAH REG RET REV RQR SAF SIC SIN SLR SPA SPG SPH SPP SPT SRN SSR SUR TCA TDT TRA TRR TXD WHI ZZZ ", rt.SubstringBefore(rt.SubstringAfter(d.StringValue(c0), "#"), "#"))) || !strings.Contains(d.StringValue(c0), "#")) || !rt.CmpNum(rt.StringLength(rt.SubstringBefore(rt.SubstringAfter(d.StringValue(c0), "#"), "#")), rt.DecInt(3), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-08", Flag: "fatal", Message: "[BR-CL-08]-Invoiced note subject code shall be coded using UNCL4451", Location: d.Location(c0)})
	}
}

// contexte : cac:PayeeParty
func m19(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 70)
}

func r19(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-17] exists(cac:PartyName/cbc:Name) and (not(cac:PartyName/cbc:Name = ../cac:AccountingSupplierParty/cac:Party/cac:PartyName/cbc:Name) and not(cac:PartyIdentification/cbc:ID = ../cac:AccountingSupplierParty/cac:Party/cac:PartyIdentification/cbc:ID) )
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 71), func(n914 rt.Node) iter.Seq[rt.Node] { return ix.Children(n914, 59) })) && (!rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 71), func(n915 rt.Node) iter.Seq[rt.Node] { return ix.Children(n915, 59) })), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n916 rt.Node) iter.Seq[rt.Node] { return ix.Children(n916, 41) }), func(n917 rt.Node) iter.Seq[rt.Node] { return ix.Children(n917, 4) }), func(n918 rt.Node) iter.Seq[rt.Node] { return ix.Children(n918, 71) }), func(n919 rt.Node) iter.Seq[rt.Node] { return ix.Children(n919, 59) })), rt.Eq) && !rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 72), func(n920 rt.Node) iter.Seq[rt.Node] { return ix.Children(n920, 2) })), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n921 rt.Node) iter.Seq[rt.Node] { return ix.Children(n921, 41) }), func(n922 rt.Node) iter.Seq[rt.Node] { return ix.Children(n922, 4) }), func(n923 rt.Node) iter.Seq[rt.Node] { return ix.Children(n923, 72) }), func(n924 rt.Node) iter.Seq[rt.Node] { return ix.Children(n924, 2) })), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-17", Flag: "fatal", Message: "[BR-17]-The Payee name (BT-59) shall be provided in the Invoice, if the Payee (BG-10) is different from the Seller (BG-4)", Location: d.Location(c0)})
	}
}

// contexte : cac:PaymentMeans[cbc:PaymentMeansCode='30' or cbc:PaymentMeansCode='58']/cac:PayeeFinancialAccount
func m20(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 73) && func() bool {
		p925, ok := d.Parent(node)
		return ok && ((ix.Code(p925) == 11) && (rt.AnyStr(d.Strings(ix.Children(p925, 74)), "30", rt.Eq) || rt.AnyStr(d.Strings(ix.Children(p925, 74)), "58", rt.Eq)))
	}())
}

func r20(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-50] normalize-space(cbc:ID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 2))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-50", Flag: "fatal", Message: "[BR-50]-A Payment account identifier (BT-84) shall be present if Credit transfer (BG-17) information is provided in the Invoice.", Location: d.Location(c0)})
	}
}

// contexte : cac:PaymentMeans
func m21(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 11)
}

func r21(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-49] exists(cbc:PaymentMeansCode)
	if !(rt.Exists(ix.Children(c0, 74))) {
		*out = append(*out, rt.ValidationError{ID: "BR-49", Flag: "fatal", Message: "[BR-49]-A Payment instruction (BG-16) shall specify the Payment means type code (BT-81).", Location: d.Location(c0)})
	}
	// [BR-61] (exists(cac:PayeeFinancialAccount/cbc:ID) and ((normalize-space(cbc:PaymentMeansCode) = '30') or (normalize-space(cbc:PaymentMeansCode) = '58') )) or ((normalize-space(cbc:PaymentMeansCode) != '30') and (normalize-space(cbc:PaymentMeansCode) != '58'))
	if !((rt.Exists(rt.FlatMap(ix.Children(c0, 73), func(n926 rt.Node) iter.Seq[rt.Node] { return ix.Children(n926, 2) })) && (rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 74))), "30", rt.Eq) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 74))), "58", rt.Eq))) || (rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 74))), "30", rt.Ne) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 74))), "58", rt.Ne))) {
		*out = append(*out, rt.ValidationError{ID: "BR-61", Flag: "fatal", Message: "[BR-61]-If the Payment means type code (BT-81) means SEPA credit transfer, Local credit transfer or Non-SEPA international credit transfer, the Payment account identifier (BT-84) shall be present.", Location: d.Location(c0)})
	}
}

// contexte : cac:BillingReference
func m22(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 75)
}

func r22(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-55] exists(cac:InvoiceDocumentReference/cbc:ID)
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 76), func(n927 rt.Node) iter.Seq[rt.Node] { return ix.Children(n927, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-55", Flag: "fatal", Message: "[BR-55]-Each Preceding Invoice reference (BG-3) shall contain a Preceding Invoice reference (BT-25).", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty
func m23(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 41)
}

func r23(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-26] exists(cac:Party/cac:PartyTaxScheme[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:CompanyID) or exists(cac:Party/cac:PartyIdentification/cbc:ID[not(@schemeID = 'SEPA')]) or exists(cac:Party/cac:PartyLegalEntity/cbc:CompanyID)
	if !((rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 4), func(n928 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n928, 49), func(p929 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p929, 21), func(m930 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m930, 2)))) }), "VAT", rt.Eq)
		})
	}), func(n931 rt.Node) iter.Seq[rt.Node] { return ix.Children(n931, 50) })) || rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 4), func(n932 rt.Node) iter.Seq[rt.Node] { return ix.Children(n932, 72) }), func(n933 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n933, 2), func(p934 rt.Node) bool { return !rt.AnyStr(d.AttrSeq(p934, "", "schemeID"), "SEPA", rt.Eq) })
	}))) || rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 4), func(n935 rt.Node) iter.Seq[rt.Node] { return ix.Children(n935, 42) }), func(n936 rt.Node) iter.Seq[rt.Node] { return ix.Children(n936, 50) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-26", Flag: "fatal", Message: "[BR-CO-26]-In order for the buyer to automatically identify a supplier, the Seller identifier (BT-29), the Seller legal registration identifier (BT-30) and/or the Seller VAT identifier (BT-31) shall be present.", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party/cbc:EndpointID
func m24(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p937, ok := d.Parent(node)
		return ok && ((ix.Code(p937) == 4) && func() bool { p938, ok := d.Parent(p937); return ok && (ix.Code(p938) == 41) }())
	}())
}

func r24(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-62] exists(@schemeID)
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "BR-62", Flag: "fatal", Message: "[BR-62]-The Seller electronic address (BT-34) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party/cac:PostalAddress
func m25(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool {
		p939, ok := d.Parent(node)
		return ok && ((ix.Code(p939) == 4) && func() bool { p940, ok := d.Parent(p939); return ok && (ix.Code(p940) == 41) }())
	}())
}

func r25(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-09] normalize-space(cac:Country/cbc:IdentificationCode) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 7), func(n941 rt.Node) iter.Seq[rt.Node] { return ix.Children(n941, 8) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-09", Flag: "fatal", Message: "[BR-09]-The Seller postal address (BG-5) shall contain a Seller country code (BT-40).", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxRepresentativeParty
func m26(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 51)
}

func r26(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-18] normalize-space(cac:PartyName/cbc:Name) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 71), func(n942 rt.Node) iter.Seq[rt.Node] { return ix.Children(n942, 59) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-18", Flag: "fatal", Message: "[BR-18]-The Seller tax representative name (BT-62) shall be provided in the Invoice, if the Seller (BG-4) has a Seller tax representative party (BG-11)", Location: d.Location(c0)})
	}
	// [BR-19] exists(cac:PostalAddress)
	if !(rt.Exists(ix.Children(c0, 6))) {
		*out = append(*out, rt.ValidationError{ID: "BR-19", Flag: "fatal", Message: "[BR-19]-The Seller tax representative postal address (BG-12) shall be provided in the Invoice, if the Seller (BG-4) has a Seller tax representative party (BG-11).", Location: d.Location(c0)})
	}
	// [BR-56] exists(cac:PartyTaxScheme[cac:TaxScheme/(normalize-space(upper-case(cbc:ID)) = 'VAT')]/cbc:CompanyID)
	if !(rt.Exists(rt.FlatMap(rt.Filter(ix.Children(c0, 49), func(p943 rt.Node) bool {
		return rt.Any(ix.Children(p943, 21), func(m944 rt.Node) bool {
			return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m944, 2)))), "VAT", rt.Eq)
		})
	}), func(n945 rt.Node) iter.Seq[rt.Node] { return ix.Children(n945, 50) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-56", Flag: "fatal", Message: "[BR-56]-Each Seller tax representative party (BG-11) shall have a Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxRepresentativeParty/cac:PostalAddress
func m27(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 6) && func() bool { p946, ok := d.Parent(node); return ok && (ix.Code(p946) == 51) }())
}

func r27(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-20] normalize-space(cac:Country/cbc:IdentificationCode) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 7), func(n947 rt.Node) iter.Seq[rt.Node] { return ix.Children(n947, 8) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-20", Flag: "fatal", Message: "[BR-20]-The Seller tax representative postal address (BG-12) shall contain a Tax representative country code (BT-69), if the Seller (BG-4) has a Seller tax representative party (BG-11).", Location: d.Location(c0)})
	}
}

// contexte : /ubl:Invoice/cac:TaxTotal | /cn:CreditNote/cac:TaxTotal
func m28(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 45) && func() bool {
		p948, ok := d.Parent(node)
		return ok && ((ix.Code(p948) == 17) && func() bool { p949, ok := d.Parent(p948); return ok && (p949 == 0) }())
	}()) || ((ix.Code(node) == 45) && func() bool {
		p950, ok := d.Parent(node)
		return ok && ((ix.Code(p950) == 18) && func() bool { p951, ok := d.Parent(p950); return ok && (p951 == 0) }())
	}())
}

func r28(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-14] (xs:decimal(child::cbc:TaxAmount)= round((sum(cac:TaxSubtotal/xs:decimal(cbc:TaxAmount)) * 10 * 10)) div 100) or not(cac:TaxSubtotal)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 46)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.SumDecs(rt.MapDec(ix.Children(c0, 48), func(m952 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m952, 46)) })), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq) || !rt.Exists(ix.Children(c0, 48))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-14", Flag: "fatal", Message: "[BR-CO-14]-Invoice total VAT amount (BT-110) = Σ VAT category tax amount (BT-117).", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxTotal/cac:TaxSubtotal
func m29(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 48) && func() bool { p953, ok := d.Parent(node); return ok && (ix.Code(p953) == 45) }())
}

func r29(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-45] exists(cbc:TaxableAmount)
	if !(rt.Exists(ix.Children(c0, 77))) {
		*out = append(*out, rt.ValidationError{ID: "BR-45", Flag: "fatal", Message: "[BR-45]-Each VAT breakdown (BG-23) shall have a VAT category taxable amount (BT-116).", Location: d.Location(c0)})
	}
	// [BR-46] exists(cbc:TaxAmount)
	if !(rt.Exists(ix.Children(c0, 46))) {
		*out = append(*out, rt.ValidationError{ID: "BR-46", Flag: "fatal", Message: "[BR-46]-Each VAT breakdown (BG-23) shall have a VAT category tax amount (BT-117).", Location: d.Location(c0)})
	}
	// [BR-47] exists(cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:ID)
	if !(rt.Exists(rt.FlatMap(rt.Filter(ix.Children(c0, 20), func(p954 rt.Node) bool {
		return rt.AnyStr(rt.Map(ix.Children(p954, 21), func(m955 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m955, 2)))) }), "VAT", rt.Eq)
	}), func(n956 rt.Node) iter.Seq[rt.Node] { return ix.Children(n956, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-47", Flag: "fatal", Message: "[BR-47]-Each VAT breakdown (BG-23) shall be defined through a VAT category code (BT-118).", Location: d.Location(c0)})
	}
	// [BR-48] exists(cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/cbc:Percent) or (cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/normalize-space(cbc:ID)='O')
	if !(rt.Exists(rt.FlatMap(rt.Filter(ix.Children(c0, 20), func(p957 rt.Node) bool {
		return rt.AnyStr(rt.Map(ix.Children(p957, 21), func(m958 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m958, 2)))) }), "VAT", rt.Eq)
	}), func(n959 rt.Node) iter.Seq[rt.Node] { return ix.Children(n959, 78) })) || rt.AnyStr(rt.Map(rt.Filter(ix.Children(c0, 20), func(p960 rt.Node) bool {
		return rt.AnyStr(rt.Map(ix.Children(p960, 21), func(m961 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m961, 2)))) }), "VAT", rt.Eq)
	}), func(m962 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m962, 2))) }), "O", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-48", Flag: "fatal", Message: "[BR-48]-Each VAT breakdown (BG-23) shall have a VAT category rate (BT-119), except if the Invoice is not subject to VAT.", Location: d.Location(c0)})
	}
	// [BR-CO-17] (round(cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/xs:decimal(cbc:Percent)) = 0 and (round(xs:decimal(cbc:TaxAmount)) = 0)) or (round(cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/xs:decimal(cbc:Percent)) != 0 and ((abs(xs:decimal(cbc:TaxAmount)) - 1 < round(abs(xs:decimal(cbc:TaxableAmount)) * (cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/xs:decimal(cbc:Percent) div 100) * 10 * 10) div 100 ) and (abs(xs:decimal(cbc:TaxAmount)) + 1 > round(abs(xs:decimal(cbc:TaxableAmount)) * (cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/xs:decimal(cbc:Percent) div 100) * 10 * 10) div 100 )))  or (not(exists(cac:TaxCategory[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']/xs:decimal(cbc:Percent))) and (round(xs:decimal(cbc:TaxAmount)) = 0))
	if !(((rt.CmpNum(rt.Round(rt.FirstNum(rt.MapDec(rt.Filter(ix.Children(c0, 20), func(p963 rt.Node) bool {
		return rt.AnyStr(rt.Map(ix.Children(p963, 21), func(m964 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m964, 2)))) }), "VAT", rt.Eq)
	}), func(m965 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m965, 78)) }))), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Round(d.FirstDec(ix.Children(c0, 46))), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Round(rt.FirstNum(rt.MapDec(rt.Filter(ix.Children(c0, 20), func(p966 rt.Node) bool {
		return rt.AnyStr(rt.Map(ix.Children(p966, 21), func(m967 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m967, 2)))) }), "VAT", rt.Eq)
	}), func(m968 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m968, 78)) }))), rt.DecInt(0), rt.Ne) && (rt.CmpNum(rt.Sub(rt.Abs(d.FirstDec(ix.Children(c0, 46))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Mul(rt.Abs(d.FirstDec(ix.Children(c0, 77))), rt.Div(rt.FirstNum(rt.MapDec(rt.Filter(ix.Children(c0, 20), func(p969 rt.Node) bool {
		return rt.AnyStr(rt.Map(ix.Children(p969, 21), func(m970 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m970, 2)))) }), "VAT", rt.Eq)
	}), func(m971 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m971, 78)) })), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Lt) && rt.CmpNum(rt.Add(rt.Abs(d.FirstDec(ix.Children(c0, 46))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Mul(rt.Abs(d.FirstDec(ix.Children(c0, 77))), rt.Div(rt.FirstNum(rt.MapDec(rt.Filter(ix.Children(c0, 20), func(p972 rt.Node) bool {
		return rt.AnyStr(rt.Map(ix.Children(p972, 21), func(m973 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m973, 2)))) }), "VAT", rt.Eq)
	}), func(m974 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m974, 78)) })), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Gt)))) || (!rt.Exists(rt.MapDec(rt.Filter(ix.Children(c0, 20), func(p975 rt.Node) bool {
		return rt.AnyStr(rt.Map(ix.Children(p975, 21), func(m976 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m976, 2)))) }), "VAT", rt.Eq)
	}), func(m977 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m977, 78)) })) && rt.CmpNum(rt.Round(d.FirstDec(ix.Children(c0, 46))), rt.DecInt(0), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-17", Flag: "fatal", Message: "[BR-CO-17]-VAT category tax amount (BT-117) = VAT category taxable amount (BT-116) x (VAT category rate (BT-119) / 100), rounded to two decimals.", Location: d.Location(c0)})
	}
	// [BR-DEC-19] string-length(substring-after(cbc:TaxableAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 77)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-19", Flag: "fatal", Message: "[BR-DEC-19]-The allowed maximum number of decimals for the VAT category taxable amount (BT-116) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-20] string-length(substring-after(cbc:TaxAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 46)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-20", Flag: "fatal", Message: "[BR-DEC-20]-The allowed maximum number of decimals for the VAT category tax amount (BT-117) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //cac:PartyTaxScheme[cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m30(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 49) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m978 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m978, 2)))) }), "VAT", rt.Eq))
}

func r30(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-09] ( contains( ' 1A AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ', concat(' ', substring(cbc:CompanyID,1,2), ' ')) )
	if !(strings.Contains(" 1A AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ", (" " + rt.Substring(d.FirstString(ix.Children(c0, 50)), rt.DecInt(1), true, rt.DecInt(2)) + " "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-09", Flag: "fatal", Message: "[BR-CO-09]-The Seller VAT identifier (BT-31), the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) shall have a prefix in accordance with ISO code ISO 3166-1 alpha-2 by which the country of issue may be identified. Nevertheless, Greece may use the prefix ‘EL’.", Location: d.Location(c0)})
	}
}

// contexte : /*/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'AE'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m31(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "AE", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m979 rt.Node) string { return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m979, 2)))) }), "VAT", rt.Eq) && func() bool {
		p980, ok := d.Parent(node)
		return ok && ((ix.Code(p980) == 48) && func() bool {
			p981, ok := d.Parent(p980)
			return ok && ((ix.Code(p981) == 45) && func() bool {
				p982, ok := d.Parent(p981)
				return ok && (d.IsElem(p982) && func() bool { p983, ok := d.Parent(p982); return ok && (p983 == 0) }())
			}())
		}())
	}())
}

func r31(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-08] (exists(//cac:InvoiceLine) and (xs:decimal(../cbc:TaxableAmount) = (sum(../../../cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='AE']/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='AE']/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='AE']/xs:decimal(cbc:Amount))))) or (exists(//cac:CreditNoteLine) and (xs:decimal(../cbc:TaxableAmount) = (sum(../../../cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='AE']/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='AE']/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='AE']/xs:decimal(cbc:Amount)))))
	if !((rt.Exists(g.h172()) && rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n984 rt.Node) iter.Seq[rt.Node] { return ix.Children(n984, 77) })), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n985 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n985) }), func(n986 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n986) }), func(n987 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n987, 30), func(p988 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p988, 58), func(n989 rt.Node) iter.Seq[rt.Node] { return ix.Children(n989, 47) }), func(m990 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m990, 2))) }), "AE", rt.Eq)
		})
	}), func(m991 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m991, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n992 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n992) }), func(n993 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n993) }), func(n994 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n994, 15), func(p995 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p995, 16)), rt.BoolOpt(true), rt.Eq) }), func(p996 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p996, 20), func(m997 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m997, 2))) }), "AE", rt.Eq)
		})
	}), func(m998 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m998, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n999 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n999) }), func(n1000 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1000) }), func(n1001 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1001, 15), func(p1002 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1002, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1003 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1003, 20), func(m1004 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1004, 2))) }), "AE", rt.Eq)
		})
	}), func(m1005 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1005, 19)) }))), rt.Eq)) || (rt.Exists(g.h173()) && rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1006 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1006, 77) })), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1007 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1007) }), func(n1008 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1008) }), func(n1009 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1009, 31), func(p1010 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1010, 58), func(n1011 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1011, 47) }), func(m1012 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1012, 2))) }), "AE", rt.Eq)
		})
	}), func(m1013 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1013, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1014 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1014) }), func(n1015 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1015) }), func(n1016 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1016, 15), func(p1017 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1017, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1018 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1018, 20), func(m1019 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1019, 2))) }), "AE", rt.Eq)
		})
	}), func(m1020 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1020, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1021 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1021) }), func(n1022 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1022) }), func(n1023 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1023, 15), func(p1024 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1024, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1025 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1025, 20), func(m1026 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1026, 2))) }), "AE", rt.Eq)
		})
	}), func(m1027 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1027, 19)) }))), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-08", Flag: "fatal", Message: "[BR-AE-08]-In a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Reverse charge\" the VAT category taxable amount (BT-116) shall equal the sum of Invoice line net amounts (BT-131) minus the sum of Document level allowance amounts (BT-92) plus the sum of Document level charge amounts (BT-99) where the VAT category codes (BT-151, BT-95, BT-102) are \"Reverse charge\".", Location: d.Location(c0)})
	}
	// [BR-AE-09] xs:decimal(../cbc:TaxAmount) = 0
	if !(rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1028 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1028, 46) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-09", Flag: "fatal", Message: "[BR-AE-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Reverse charge\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-AE-10] exists(cbc:TaxExemptionReason) or (exists(cbc:TaxExemptionReasonCode) )
	if !(rt.Exists(ix.Children(c0, 79)) || rt.Exists(ix.Children(c0, 80))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-10", Flag: "fatal", Message: "[BR-AE-10]-A VAT breakdown (BG-23) with VAT Category code (BT-118) \"Reverse charge\" shall have a VAT exemption reason code (BT-121), meaning \"Reverse charge\" or the VAT exemption reason text (BT-120) \"Reverse charge\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='AE'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m32(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "AE", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1029 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1029, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1030, ok := d.Parent(node)
		return ok && ((ix.Code(p1030) == 15) && rt.AnyBool(d.Bools(ix.Children(p1030, 16)), rt.BoolOpt(false), rt.Eq))
	}())
}

func r32(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-06] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-06", Flag: "fatal", Message: "[BR-AE-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Reverse charge\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='AE'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m33(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "AE", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1031 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1031, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1032, ok := d.Parent(node)
		return ok && ((ix.Code(p1032) == 15) && rt.AnyBool(d.Bools(ix.Children(p1032, 16)), rt.BoolOpt(true), rt.Eq))
	}())
}

func r33(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-07] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-07", Flag: "fatal", Message: "[BR-AE-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Reverse charge\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'AE'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'] | cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'AE'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m34(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "AE", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1033 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1033, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1034, ok := d.Parent(node)
		return ok && ((ix.Code(p1034) == 58) && func() bool { p1035, ok := d.Parent(p1034); return ok && (ix.Code(p1035) == 30) }())
	}()) || ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "AE", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1036 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1036, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1037, ok := d.Parent(node)
		return ok && ((ix.Code(p1037) == 58) && func() bool { p1038, ok := d.Parent(p1037); return ok && (ix.Code(p1038) == 31) }())
	}())
}

func r34(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-05] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-05", Flag: "fatal", Message: "[BR-AE-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Reverse charge\" the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : /*/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'E'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m35(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "E", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1039 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1039, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1040, ok := d.Parent(node)
		return ok && ((ix.Code(p1040) == 48) && func() bool {
			p1041, ok := d.Parent(p1040)
			return ok && ((ix.Code(p1041) == 45) && func() bool {
				p1042, ok := d.Parent(p1041)
				return ok && (d.IsElem(p1042) && func() bool { p1043, ok := d.Parent(p1042); return ok && (p1043 == 0) }())
			}())
		}())
	}())
}

func r35(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-08] (exists(//cac:InvoiceLine) and (xs:decimal(../cbc:TaxableAmount) = (sum(../../../cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='E']/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='E']/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='E']/xs:decimal(cbc:Amount))))) or (exists(//cac:CreditNoteLine) and (xs:decimal(../cbc:TaxableAmount) = (sum(../../../cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='E']/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='E']/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='E']/xs:decimal(cbc:Amount)))))
	if !((rt.Exists(g.h172()) && rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1044 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1044, 77) })), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1045 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1045) }), func(n1046 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1046) }), func(n1047 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1047, 30), func(p1048 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1048, 58), func(n1049 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1049, 47) }), func(m1050 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1050, 2))) }), "E", rt.Eq)
		})
	}), func(m1051 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1051, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1052 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1052) }), func(n1053 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1053) }), func(n1054 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1054, 15), func(p1055 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1055, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1056 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1056, 20), func(m1057 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1057, 2))) }), "E", rt.Eq)
		})
	}), func(m1058 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1058, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1059 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1059) }), func(n1060 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1060) }), func(n1061 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1061, 15), func(p1062 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1062, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1063 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1063, 20), func(m1064 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1064, 2))) }), "E", rt.Eq)
		})
	}), func(m1065 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1065, 19)) }))), rt.Eq)) || (rt.Exists(g.h173()) && rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1066 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1066, 77) })), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1067 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1067) }), func(n1068 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1068) }), func(n1069 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1069, 31), func(p1070 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1070, 58), func(n1071 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1071, 47) }), func(m1072 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1072, 2))) }), "E", rt.Eq)
		})
	}), func(m1073 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1073, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1074 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1074) }), func(n1075 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1075) }), func(n1076 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1076, 15), func(p1077 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1077, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1078 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1078, 20), func(m1079 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1079, 2))) }), "E", rt.Eq)
		})
	}), func(m1080 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1080, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1081 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1081) }), func(n1082 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1082) }), func(n1083 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1083, 15), func(p1084 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1084, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1085 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1085, 20), func(m1086 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1086, 2))) }), "E", rt.Eq)
		})
	}), func(m1087 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1087, 19)) }))), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-08", Flag: "fatal", Message: "[BR-E-08]-In a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Exempt from VAT\" the VAT category taxable amount (BT-116) shall equal the sum of Invoice line net amounts (BT-131) minus the sum of Document level allowance amounts (BT-92) plus the sum of Document level charge amounts (BT-99) where the VAT category codes (BT-151, BT-95, BT-102) are \"Exempt from VAT\".", Location: d.Location(c0)})
	}
	// [BR-E-09] xs:decimal(../cbc:TaxAmount) = 0
	if !(rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1088 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1088, 46) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-09", Flag: "fatal", Message: "[BR-E-09]-The VAT category tax amount (BT-117) In a VAT breakdown (BG-23) where the VAT category code (BT-118) equals \"Exempt from VAT\" shall equal 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-E-10] exists(cbc:TaxExemptionReason) or exists(cbc:TaxExemptionReasonCode)
	if !(rt.Exists(ix.Children(c0, 79)) || rt.Exists(ix.Children(c0, 80))) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-10", Flag: "fatal", Message: "[BR-E-10]-A VAT breakdown (BG-23) with VAT Category code (BT-118) \"Exempt from VAT\" shall have a VAT exemption reason code (BT-121) or a VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='E'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m36(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "E", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1089 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1089, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1090, ok := d.Parent(node)
		return ok && ((ix.Code(p1090) == 15) && rt.AnyBool(d.Bools(ix.Children(p1090, 16)), rt.BoolOpt(false), rt.Eq))
	}())
}

func r36(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-06] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-06", Flag: "fatal", Message: "[BR-E-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Exempt from VAT\", the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='E'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m37(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "E", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1091 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1091, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1092, ok := d.Parent(node)
		return ok && ((ix.Code(p1092) == 15) && rt.AnyBool(d.Bools(ix.Children(p1092, 16)), rt.BoolOpt(true), rt.Eq))
	}())
}

func r37(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-07] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-07", Flag: "fatal", Message: "[BR-E-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Exempt from VAT\", the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'E'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'] | cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'E'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m38(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "E", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1093 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1093, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1094, ok := d.Parent(node)
		return ok && ((ix.Code(p1094) == 58) && func() bool { p1095, ok := d.Parent(p1094); return ok && (ix.Code(p1095) == 30) }())
	}()) || ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "E", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1096 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1096, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1097, ok := d.Parent(node)
		return ok && ((ix.Code(p1097) == 58) && func() bool { p1098, ok := d.Parent(p1097); return ok && (ix.Code(p1098) == 31) }())
	}())
}

func r38(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-05] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-05", Flag: "fatal", Message: "[BR-E-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Exempt from VAT\", the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : /*/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'G'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m39(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "G", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1099 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1099, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1100, ok := d.Parent(node)
		return ok && ((ix.Code(p1100) == 48) && func() bool {
			p1101, ok := d.Parent(p1100)
			return ok && ((ix.Code(p1101) == 45) && func() bool {
				p1102, ok := d.Parent(p1101)
				return ok && (d.IsElem(p1102) && func() bool { p1103, ok := d.Parent(p1102); return ok && (p1103 == 0) }())
			}())
		}())
	}())
}

func r39(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-08] (exists(//cac:InvoiceLine) and (xs:decimal(../cbc:TaxableAmount) = (sum(../../../cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='G']/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='G']/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='G']/xs:decimal(cbc:Amount))))) or (exists(//cac:CreditNoteLine) and (xs:decimal(../cbc:TaxableAmount) = (sum(../../../cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='G']/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='G']/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='G']/xs:decimal(cbc:Amount)))))
	if !((rt.Exists(g.h172()) && rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1104 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1104, 77) })), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1105 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1105) }), func(n1106 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1106) }), func(n1107 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1107, 30), func(p1108 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1108, 58), func(n1109 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1109, 47) }), func(m1110 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1110, 2))) }), "G", rt.Eq)
		})
	}), func(m1111 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1111, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1112 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1112) }), func(n1113 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1113) }), func(n1114 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1114, 15), func(p1115 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1115, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1116 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1116, 20), func(m1117 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1117, 2))) }), "G", rt.Eq)
		})
	}), func(m1118 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1118, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1119 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1119) }), func(n1120 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1120) }), func(n1121 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1121, 15), func(p1122 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1122, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1123 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1123, 20), func(m1124 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1124, 2))) }), "G", rt.Eq)
		})
	}), func(m1125 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1125, 19)) }))), rt.Eq)) || (rt.Exists(g.h173()) && rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1126 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1126, 77) })), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1127 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1127) }), func(n1128 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1128) }), func(n1129 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1129, 31), func(p1130 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1130, 58), func(n1131 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1131, 47) }), func(m1132 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1132, 2))) }), "G", rt.Eq)
		})
	}), func(m1133 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1133, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1134 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1134) }), func(n1135 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1135) }), func(n1136 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1136, 15), func(p1137 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1137, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1138 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1138, 20), func(m1139 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1139, 2))) }), "G", rt.Eq)
		})
	}), func(m1140 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1140, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1141 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1141) }), func(n1142 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1142) }), func(n1143 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1143, 15), func(p1144 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1144, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1145 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1145, 20), func(m1146 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1146, 2))) }), "G", rt.Eq)
		})
	}), func(m1147 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1147, 19)) }))), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-08", Flag: "fatal", Message: "[BR-G-08]-In a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Export outside the EU\" the VAT category taxable amount (BT-116) shall equal the sum of Invoice line net amounts (BT-131) minus the sum of Document level allowance amounts (BT-92) plus the sum of Document level charge amounts (BT-99) where the VAT category codes (BT-151, BT-95, BT-102) are \"Export outside the EU\".", Location: d.Location(c0)})
	}
	// [BR-G-09] xs:decimal(../cbc:TaxAmount) = 0
	if !(rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1148 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1148, 46) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-09", Flag: "fatal", Message: "[BR-G-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Export outside the EU\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-G-10] exists(cbc:TaxExemptionReason) or (exists(cbc:TaxExemptionReasonCode) )
	if !(rt.Exists(ix.Children(c0, 79)) || rt.Exists(ix.Children(c0, 80))) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-10", Flag: "fatal", Message: "[BR-G-10]-A VAT breakdown (BG-23) with the VAT Category code (BT-118) \"Export outside the EU\" shall have a VAT exemption reason code (BT-121), meaning \"Export outside the EU\" or the VAT exemption reason text (BT-120) \"Export outside the EU\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='G'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m40(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "G", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1149 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1149, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1150, ok := d.Parent(node)
		return ok && ((ix.Code(p1150) == 15) && rt.AnyBool(d.Bools(ix.Children(p1150, 16)), rt.BoolOpt(false), rt.Eq))
	}())
}

func r40(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-06] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-06", Flag: "fatal", Message: "[BR-G-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Export outside the EU\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='G'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m41(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "G", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1151 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1151, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1152, ok := d.Parent(node)
		return ok && ((ix.Code(p1152) == 15) && rt.AnyBool(d.Bools(ix.Children(p1152, 16)), rt.BoolOpt(true), rt.Eq))
	}())
}

func r41(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-07] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-07", Flag: "fatal", Message: "[BR-G-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Export outside the EU\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'G'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'] | cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'G'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m42(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "G", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1153 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1153, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1154, ok := d.Parent(node)
		return ok && ((ix.Code(p1154) == 58) && func() bool { p1155, ok := d.Parent(p1154); return ok && (ix.Code(p1155) == 30) }())
	}()) || ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "G", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1156 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1156, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1157, ok := d.Parent(node)
		return ok && ((ix.Code(p1157) == 58) && func() bool { p1158, ok := d.Parent(p1157); return ok && (ix.Code(p1158) == 31) }())
	}())
}

func r42(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-05] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-05", Flag: "fatal", Message: "[BR-G-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Export outside the EU\" the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : /*/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'K'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m43(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "K", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1159 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1159, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1160, ok := d.Parent(node)
		return ok && ((ix.Code(p1160) == 48) && func() bool {
			p1161, ok := d.Parent(p1160)
			return ok && ((ix.Code(p1161) == 45) && func() bool {
				p1162, ok := d.Parent(p1161)
				return ok && (d.IsElem(p1162) && func() bool { p1163, ok := d.Parent(p1162); return ok && (p1163 == 0) }())
			}())
		}())
	}())
}

func r43(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-08] (exists(//cac:InvoiceLine) and (xs:decimal(../cbc:TaxableAmount) = (sum(../../../cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='K']/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='K']/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='K']/xs:decimal(cbc:Amount))))) or (exists(//cac:CreditNoteLine) and (xs:decimal(../cbc:TaxableAmount) = (sum(../../../cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='K']/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='K']/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='K']/xs:decimal(cbc:Amount)))))
	if !((rt.Exists(g.h172()) && rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1164 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1164, 77) })), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1165 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1165) }), func(n1166 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1166) }), func(n1167 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1167, 30), func(p1168 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1168, 58), func(n1169 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1169, 47) }), func(m1170 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1170, 2))) }), "K", rt.Eq)
		})
	}), func(m1171 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1171, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1172 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1172) }), func(n1173 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1173) }), func(n1174 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1174, 15), func(p1175 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1175, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1176 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1176, 20), func(m1177 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1177, 2))) }), "K", rt.Eq)
		})
	}), func(m1178 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1178, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1179 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1179) }), func(n1180 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1180) }), func(n1181 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1181, 15), func(p1182 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1182, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1183 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1183, 20), func(m1184 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1184, 2))) }), "K", rt.Eq)
		})
	}), func(m1185 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1185, 19)) }))), rt.Eq)) || (rt.Exists(g.h173()) && rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1186 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1186, 77) })), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1187 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1187) }), func(n1188 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1188) }), func(n1189 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1189, 31), func(p1190 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1190, 58), func(n1191 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1191, 47) }), func(m1192 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1192, 2))) }), "K", rt.Eq)
		})
	}), func(m1193 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1193, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1194 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1194) }), func(n1195 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1195) }), func(n1196 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1196, 15), func(p1197 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1197, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1198 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1198, 20), func(m1199 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1199, 2))) }), "K", rt.Eq)
		})
	}), func(m1200 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1200, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1201 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1201) }), func(n1202 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1202) }), func(n1203 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1203, 15), func(p1204 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1204, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1205 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1205, 20), func(m1206 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1206, 2))) }), "K", rt.Eq)
		})
	}), func(m1207 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1207, 19)) }))), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-08", Flag: "fatal", Message: "[BR-IC-08]-In a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" the VAT category taxable amount (BT-116) shall equal the sum of Invoice line net amounts (BT-131) minus the sum of Document level allowance amounts (BT-92) plus the sum of Document level charge amounts (BT-99) where the VAT category codes (BT-151, BT-95, BT-102) are \"Intra-community supply\".", Location: d.Location(c0)})
	}
	// [BR-IC-09] xs:decimal(../cbc:TaxAmount) = 0
	if !(rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1208 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1208, 46) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-09", Flag: "fatal", Message: "[BR-IC-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-IC-10] exists(cbc:TaxExemptionReason) or (exists(cbc:TaxExemptionReasonCode) )
	if !(rt.Exists(ix.Children(c0, 79)) || rt.Exists(ix.Children(c0, 80))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-10", Flag: "fatal", Message: "[BR-IC-10]-A VAT breakdown (BG-23) with the VAT Category code (BT-118) \"Intra-community supply\" shall have a VAT exemption reason code (BT-121), meaning \"Intra-community supply\" or the VAT exemption reason text (BT-120) \"Intra-community supply\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='K'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m44(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "K", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1209 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1209, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1210, ok := d.Parent(node)
		return ok && ((ix.Code(p1210) == 15) && rt.AnyBool(d.Bools(ix.Children(p1210, 16)), rt.BoolOpt(false), rt.Eq))
	}())
}

func r44(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-06] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-06", Flag: "fatal", Message: "[BR-IC-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Intra-community supply\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='K'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m45(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "K", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1211 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1211, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1212, ok := d.Parent(node)
		return ok && ((ix.Code(p1212) == 15) && rt.AnyBool(d.Bools(ix.Children(p1212, 16)), rt.BoolOpt(true), rt.Eq))
	}())
}

func r45(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-07] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-07", Flag: "fatal", Message: "[BR-IC-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Intra-community supply\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'K'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'] | cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'K'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m46(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "K", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1213 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1213, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1214, ok := d.Parent(node)
		return ok && ((ix.Code(p1214) == 58) && func() bool { p1215, ok := d.Parent(p1214); return ok && (ix.Code(p1215) == 30) }())
	}()) || ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "K", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1216 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1216, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1217, ok := d.Parent(node)
		return ok && ((ix.Code(p1217) == 58) && func() bool { p1218, ok := d.Parent(p1217); return ok && (ix.Code(p1218) == 31) }())
	}())
}

func r46(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-05] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-05", Flag: "fatal", Message: "[BR-IC-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Intracommunity supply\" the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : /*/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m47(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "L", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1219 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1219, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1220, ok := d.Parent(node)
		return ok && ((ix.Code(p1220) == 48) && func() bool {
			p1221, ok := d.Parent(p1220)
			return ok && ((ix.Code(p1221) == 45) && func() bool {
				p1222, ok := d.Parent(p1221)
				return ok && (d.IsElem(p1222) && func() bool { p1223, ok := d.Parent(p1222); return ok && (p1223 == 0) }())
			}())
		}())
	}())
}

func r47(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IG-08] every $rate in xs:decimal(cbc:Percent) satisfies ((exists(//cac:InvoiceLine) and ((../xs:decimal(cbc:TaxableAmount - 1) < (sum(../../../cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='L'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='L'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='L'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)))) and (../xs:decimal(cbc:TaxableAmount + 1) > (sum(../../../cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='L'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='L'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='L'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)))))) or (exists(//cac:CreditNoteLine) and ((../xs:decimal(cbc:TaxableAmount - 1) < (sum(../../../cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='L'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='L'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='L'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)))) and (../xs:decimal(cbc:TaxableAmount + 1) > (sum(../../../cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='L'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='L'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='L'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)))))))
	if !(rt.All(rt.NumSeq(d.FirstDec(ix.Children(c0, 78))), func(v1224 rt.Dec) bool {
		return ((rt.Exists(g.h172()) && (rt.AnyNum(rt.MapDec(d.ParentSeq(c0), func(m1225 rt.Node) rt.Dec { return rt.Sub(d.FirstDec(ix.Children(m1225, 77)), rt.DecInt(1)) }), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1226 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1226) }), func(n1227 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1227) }), func(n1228 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n1228, 30), func(p1229 rt.Node) bool {
				return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1229, 58), func(n1230 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1230, 47) }), func(m1231 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1231, 2))) }), "L", rt.Eq)
			}), func(p1232 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1232, 58), func(n1233 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1233, 47) }), func(m1234 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1234, 78)) }), v1224, rt.Eq)
			})
		}), func(m1235 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1235, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1236 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1236) }), func(n1237 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1237) }), func(n1238 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1238, 15), func(p1239 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1239, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1240 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1240, 20), func(m1241 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1241, 2))) }), "L", rt.Eq)
			}), func(p1242 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1242, 20), func(m1243 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1243, 78)) }), v1224, rt.Eq)
			})
		}), func(m1244 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1244, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1245 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1245) }), func(n1246 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1246) }), func(n1247 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1247, 15), func(p1248 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1248, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1249 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1249, 20), func(m1250 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1250, 2))) }), "L", rt.Eq)
			}), func(p1251 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1251, 20), func(m1252 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1252, 78)) }), v1224, rt.Eq)
			})
		}), func(m1253 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1253, 19)) }))), rt.Lt) && rt.AnyNum(rt.MapDec(d.ParentSeq(c0), func(m1254 rt.Node) rt.Dec { return rt.Add(d.FirstDec(ix.Children(m1254, 77)), rt.DecInt(1)) }), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1255 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1255) }), func(n1256 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1256) }), func(n1257 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n1257, 30), func(p1258 rt.Node) bool {
				return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1258, 58), func(n1259 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1259, 47) }), func(m1260 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1260, 2))) }), "L", rt.Eq)
			}), func(p1261 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1261, 58), func(n1262 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1262, 47) }), func(m1263 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1263, 78)) }), v1224, rt.Eq)
			})
		}), func(m1264 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1264, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1265 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1265) }), func(n1266 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1266) }), func(n1267 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1267, 15), func(p1268 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1268, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1269 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1269, 20), func(m1270 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1270, 2))) }), "L", rt.Eq)
			}), func(p1271 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1271, 20), func(m1272 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1272, 78)) }), v1224, rt.Eq)
			})
		}), func(m1273 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1273, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1274 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1274) }), func(n1275 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1275) }), func(n1276 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1276, 15), func(p1277 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1277, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1278 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1278, 20), func(m1279 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1279, 2))) }), "L", rt.Eq)
			}), func(p1280 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1280, 20), func(m1281 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1281, 78)) }), v1224, rt.Eq)
			})
		}), func(m1282 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1282, 19)) }))), rt.Gt))) || (rt.Exists(g.h173()) && (rt.AnyNum(rt.MapDec(d.ParentSeq(c0), func(m1283 rt.Node) rt.Dec { return rt.Sub(d.FirstDec(ix.Children(m1283, 77)), rt.DecInt(1)) }), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1284 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1284) }), func(n1285 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1285) }), func(n1286 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n1286, 31), func(p1287 rt.Node) bool {
				return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1287, 58), func(n1288 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1288, 47) }), func(m1289 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1289, 2))) }), "L", rt.Eq)
			}), func(p1290 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1290, 58), func(n1291 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1291, 47) }), func(m1292 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1292, 78)) }), v1224, rt.Eq)
			})
		}), func(m1293 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1293, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1294 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1294) }), func(n1295 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1295) }), func(n1296 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1296, 15), func(p1297 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1297, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1298 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1298, 20), func(m1299 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1299, 2))) }), "L", rt.Eq)
			}), func(p1300 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1300, 20), func(m1301 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1301, 78)) }), v1224, rt.Eq)
			})
		}), func(m1302 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1302, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1303 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1303) }), func(n1304 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1304) }), func(n1305 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1305, 15), func(p1306 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1306, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1307 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1307, 20), func(m1308 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1308, 2))) }), "L", rt.Eq)
			}), func(p1309 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1309, 20), func(m1310 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1310, 78)) }), v1224, rt.Eq)
			})
		}), func(m1311 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1311, 19)) }))), rt.Lt) && rt.AnyNum(rt.MapDec(d.ParentSeq(c0), func(m1312 rt.Node) rt.Dec { return rt.Add(d.FirstDec(ix.Children(m1312, 77)), rt.DecInt(1)) }), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1313 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1313) }), func(n1314 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1314) }), func(n1315 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n1315, 31), func(p1316 rt.Node) bool {
				return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1316, 58), func(n1317 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1317, 47) }), func(m1318 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1318, 2))) }), "L", rt.Eq)
			}), func(p1319 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1319, 58), func(n1320 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1320, 47) }), func(m1321 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1321, 78)) }), v1224, rt.Eq)
			})
		}), func(m1322 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1322, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1323 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1323) }), func(n1324 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1324) }), func(n1325 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1325, 15), func(p1326 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1326, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1327 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1327, 20), func(m1328 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1328, 2))) }), "L", rt.Eq)
			}), func(p1329 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1329, 20), func(m1330 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1330, 78)) }), v1224, rt.Eq)
			})
		}), func(m1331 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1331, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1332 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1332) }), func(n1333 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1333) }), func(n1334 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1334, 15), func(p1335 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1335, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1336 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1336, 20), func(m1337 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1337, 2))) }), "L", rt.Eq)
			}), func(p1338 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1338, 20), func(m1339 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1339, 78)) }), v1224, rt.Eq)
			})
		}), func(m1340 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1340, 19)) }))), rt.Gt))))
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-IG-08", Flag: "fatal", Message: "[BR-IG-08]-For each different value of VAT category rate (BT-119) where the VAT category code (BT-118) is \"IGIC\", the VAT category taxable amount (BT-116) in a VAT breakdown (BG-23) shall equal the sum of Invoice line net amounts (BT-131) plus the sum of document level charge amounts (BT-99) minus the sum of document level allowance amounts (BT-92) where the VAT category code (BT-151, BT-102, BT-95) is \"IGIC\" and the VAT rate (BT-152, BT-103, BT-96) equals the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-IG-09] (abs(xs:decimal(../cbc:TaxAmount)) - 1 <  round((abs(xs:decimal(../cbc:TaxableAmount)) * (xs:decimal(cbc:Percent) div 100)) * 10 * 10) div 100 ) and (abs(xs:decimal(../cbc:TaxAmount)) + 1 >  round((abs(xs:decimal(../cbc:TaxableAmount)) * (xs:decimal(cbc:Percent) div 100)) * 10 * 10) div 100 )
	if !(rt.CmpNum(rt.Sub(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1341 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1341, 46) }))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Mul(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1342 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1342, 77) }))), rt.Div(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Lt) && rt.CmpNum(rt.Add(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1343 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1343, 46) }))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Mul(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1344 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1344, 77) }))), rt.Div(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IG-09", Flag: "fatal", Message: "[BR-IG-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"IGIC\" shall equal the VAT category taxable amount (BT-116) multiplied by the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-IG-10] not(cbc:TaxExemptionReason) and not(cbc:TaxExemptionReasonCode)
	if !(!rt.Exists(ix.Children(c0, 79)) && !rt.Exists(ix.Children(c0, 80))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IG-10", Flag: "fatal", Message: "[BR-IG-10]-A VAT breakdown (BG-23) with VAT Category code (BT-118) \"IGIC\" shall not have a VAT exemption reason code (BT-121) or VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m48(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "L", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1345 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1345, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1346, ok := d.Parent(node)
		return ok && ((ix.Code(p1346) == 15) && rt.AnyBool(d.Bools(ix.Children(p1346, 16)), rt.BoolOpt(false), rt.Eq))
	}())
}

func r48(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IG-06] (cbc:Percent) >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 78)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IG-06", Flag: "fatal", Message: "[BR-IG-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IGIC\" the Document level allowance VAT rate (BT-96) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m49(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "L", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1347 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1347, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1348, ok := d.Parent(node)
		return ok && ((ix.Code(p1348) == 15) && rt.AnyBool(d.Bools(ix.Children(p1348, 16)), rt.BoolOpt(true), rt.Eq))
	}())
}

func r49(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IG-07] (cbc:Percent) >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 78)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IG-07", Flag: "fatal", Message: "[BR-IG-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IGIC\" the Document level charge VAT rate (BT-103) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']| cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'L'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m50(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "L", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1349 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1349, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1350, ok := d.Parent(node)
		return ok && ((ix.Code(p1350) == 58) && func() bool { p1351, ok := d.Parent(p1350); return ok && (ix.Code(p1351) == 30) }())
	}()) || ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "L", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1352 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1352, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1353, ok := d.Parent(node)
		return ok && ((ix.Code(p1353) == 58) && func() bool { p1354, ok := d.Parent(p1353); return ok && (ix.Code(p1354) == 31) }())
	}())
}

func r50(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IG-05] (cbc:Percent) >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 78)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IG-05", Flag: "fatal", Message: "[BR-IG-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"IGIC\" the invoiced item VAT rate (BT-152) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : /*/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m51(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "M", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1355 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1355, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1356, ok := d.Parent(node)
		return ok && ((ix.Code(p1356) == 48) && func() bool {
			p1357, ok := d.Parent(p1356)
			return ok && ((ix.Code(p1357) == 45) && func() bool {
				p1358, ok := d.Parent(p1357)
				return ok && (d.IsElem(p1358) && func() bool { p1359, ok := d.Parent(p1358); return ok && (p1359 == 0) }())
			}())
		}())
	}())
}

func r51(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IP-08] every $rate in xs:decimal(cbc:Percent) satisfies ((exists(//cac:InvoiceLine) and ((../xs:decimal(cbc:TaxableAmount - 1) < (sum(../../../cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='M'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='M'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='M'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)))) and (../xs:decimal(cbc:TaxableAmount + 1) > (sum(../../../cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='M'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='M'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='M'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)))))) or (exists(//cac:CreditNoteLine) and ((../xs:decimal(cbc:TaxableAmount - 1) < (sum(../../../cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='M'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='M'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='M'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)))) and (../xs:decimal(cbc:TaxableAmount + 1) > (sum(../../../cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='M'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='M'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='M'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)))))))
	if !(rt.All(rt.NumSeq(d.FirstDec(ix.Children(c0, 78))), func(v1360 rt.Dec) bool {
		return ((rt.Exists(g.h172()) && (rt.AnyNum(rt.MapDec(d.ParentSeq(c0), func(m1361 rt.Node) rt.Dec { return rt.Sub(d.FirstDec(ix.Children(m1361, 77)), rt.DecInt(1)) }), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1362 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1362) }), func(n1363 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1363) }), func(n1364 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n1364, 30), func(p1365 rt.Node) bool {
				return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1365, 58), func(n1366 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1366, 47) }), func(m1367 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1367, 2))) }), "M", rt.Eq)
			}), func(p1368 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1368, 58), func(n1369 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1369, 47) }), func(m1370 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1370, 78)) }), v1360, rt.Eq)
			})
		}), func(m1371 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1371, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1372 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1372) }), func(n1373 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1373) }), func(n1374 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1374, 15), func(p1375 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1375, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1376 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1376, 20), func(m1377 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1377, 2))) }), "M", rt.Eq)
			}), func(p1378 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1378, 20), func(m1379 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1379, 78)) }), v1360, rt.Eq)
			})
		}), func(m1380 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1380, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1381 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1381) }), func(n1382 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1382) }), func(n1383 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1383, 15), func(p1384 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1384, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1385 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1385, 20), func(m1386 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1386, 2))) }), "M", rt.Eq)
			}), func(p1387 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1387, 20), func(m1388 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1388, 78)) }), v1360, rt.Eq)
			})
		}), func(m1389 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1389, 19)) }))), rt.Lt) && rt.AnyNum(rt.MapDec(d.ParentSeq(c0), func(m1390 rt.Node) rt.Dec { return rt.Add(d.FirstDec(ix.Children(m1390, 77)), rt.DecInt(1)) }), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1391 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1391) }), func(n1392 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1392) }), func(n1393 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n1393, 30), func(p1394 rt.Node) bool {
				return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1394, 58), func(n1395 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1395, 47) }), func(m1396 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1396, 2))) }), "M", rt.Eq)
			}), func(p1397 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1397, 58), func(n1398 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1398, 47) }), func(m1399 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1399, 78)) }), v1360, rt.Eq)
			})
		}), func(m1400 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1400, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1401 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1401) }), func(n1402 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1402) }), func(n1403 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1403, 15), func(p1404 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1404, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1405 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1405, 20), func(m1406 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1406, 2))) }), "M", rt.Eq)
			}), func(p1407 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1407, 20), func(m1408 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1408, 78)) }), v1360, rt.Eq)
			})
		}), func(m1409 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1409, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1410 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1410) }), func(n1411 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1411) }), func(n1412 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1412, 15), func(p1413 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1413, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1414 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1414, 20), func(m1415 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1415, 2))) }), "M", rt.Eq)
			}), func(p1416 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1416, 20), func(m1417 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1417, 78)) }), v1360, rt.Eq)
			})
		}), func(m1418 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1418, 19)) }))), rt.Gt))) || (rt.Exists(g.h173()) && (rt.AnyNum(rt.MapDec(d.ParentSeq(c0), func(m1419 rt.Node) rt.Dec { return rt.Sub(d.FirstDec(ix.Children(m1419, 77)), rt.DecInt(1)) }), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1420 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1420) }), func(n1421 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1421) }), func(n1422 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n1422, 31), func(p1423 rt.Node) bool {
				return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1423, 58), func(n1424 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1424, 47) }), func(m1425 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1425, 2))) }), "M", rt.Eq)
			}), func(p1426 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1426, 58), func(n1427 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1427, 47) }), func(m1428 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1428, 78)) }), v1360, rt.Eq)
			})
		}), func(m1429 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1429, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1430 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1430) }), func(n1431 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1431) }), func(n1432 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1432, 15), func(p1433 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1433, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1434 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1434, 20), func(m1435 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1435, 2))) }), "M", rt.Eq)
			}), func(p1436 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1436, 20), func(m1437 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1437, 78)) }), v1360, rt.Eq)
			})
		}), func(m1438 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1438, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1439 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1439) }), func(n1440 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1440) }), func(n1441 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1441, 15), func(p1442 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1442, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1443 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1443, 20), func(m1444 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1444, 2))) }), "M", rt.Eq)
			}), func(p1445 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1445, 20), func(m1446 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1446, 78)) }), v1360, rt.Eq)
			})
		}), func(m1447 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1447, 19)) }))), rt.Lt) && rt.AnyNum(rt.MapDec(d.ParentSeq(c0), func(m1448 rt.Node) rt.Dec { return rt.Add(d.FirstDec(ix.Children(m1448, 77)), rt.DecInt(1)) }), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1449 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1449) }), func(n1450 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1450) }), func(n1451 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n1451, 31), func(p1452 rt.Node) bool {
				return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1452, 58), func(n1453 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1453, 47) }), func(m1454 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1454, 2))) }), "M", rt.Eq)
			}), func(p1455 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1455, 58), func(n1456 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1456, 47) }), func(m1457 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1457, 78)) }), v1360, rt.Eq)
			})
		}), func(m1458 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1458, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1459 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1459) }), func(n1460 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1460) }), func(n1461 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1461, 15), func(p1462 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1462, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1463 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1463, 20), func(m1464 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1464, 2))) }), "M", rt.Eq)
			}), func(p1465 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1465, 20), func(m1466 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1466, 78)) }), v1360, rt.Eq)
			})
		}), func(m1467 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1467, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1468 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1468) }), func(n1469 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1469) }), func(n1470 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1470, 15), func(p1471 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1471, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1472 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1472, 20), func(m1473 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1473, 2))) }), "M", rt.Eq)
			}), func(p1474 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1474, 20), func(m1475 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1475, 78)) }), v1360, rt.Eq)
			})
		}), func(m1476 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1476, 19)) }))), rt.Gt))))
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-IP-08", Flag: "fatal", Message: "[BR-IP-08]-For each different value of VAT category rate (BT-119) where the VAT category code (BT-118) is \"IPSI\", the VAT category taxable amount (BT-116) in a VAT breakdown (BG-23) shall equal the sum of Invoice line net amounts (BT-131) plus the sum of document level charge amounts (BT-99) minus the sum of document level allowance amounts (BT-92) where the VAT category code (BT-151, BT-102, BT-95) is \"IPSI\" and the VAT rate (BT-152, BT-103, BT-96) equals the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-IP-09] (abs(xs:decimal(../cbc:TaxAmount)) - 1 <  round((abs(xs:decimal(../cbc:TaxableAmount)) * (xs:decimal(cbc:Percent) div 100)) * 10 * 10) div 100 ) and (abs(xs:decimal(../cbc:TaxAmount)) + 1 >  round((abs(xs:decimal(../cbc:TaxableAmount)) * (xs:decimal(cbc:Percent) div 100)) * 10 * 10) div 100 )
	if !(rt.CmpNum(rt.Sub(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1477 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1477, 46) }))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Mul(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1478 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1478, 77) }))), rt.Div(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Lt) && rt.CmpNum(rt.Add(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1479 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1479, 46) }))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Mul(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1480 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1480, 77) }))), rt.Div(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IP-09", Flag: "fatal", Message: "[BR-IP-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"IPSI\" shall equal the VAT category taxable amount (BT-116) multiplied by the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-IP-10] not(cbc:TaxExemptionReason) and not(cbc:TaxExemptionReasonCode)
	if !(!rt.Exists(ix.Children(c0, 79)) && !rt.Exists(ix.Children(c0, 80))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IP-10", Flag: "fatal", Message: "[BR-IP-10]-A VAT breakdown (BG-23) with VAT Category code (BT-118) \"IPSI\" shall not have a VAT exemption reason code (BT-121) or VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m52(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "M", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1481 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1481, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1482, ok := d.Parent(node)
		return ok && ((ix.Code(p1482) == 15) && rt.AnyBool(d.Bools(ix.Children(p1482, 16)), rt.BoolOpt(false), rt.Eq))
	}())
}

func r52(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IP-06] (cbc:Percent) >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 78)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IP-06", Flag: "fatal", Message: "[BR-IP-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IPSI\" the Document level allowance VAT rate (BT-96) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m53(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "M", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1483 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1483, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1484, ok := d.Parent(node)
		return ok && ((ix.Code(p1484) == 15) && rt.AnyBool(d.Bools(ix.Children(p1484, 16)), rt.BoolOpt(true), rt.Eq))
	}())
}

func r53(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IP-07] (cbc:Percent) >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 78)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IP-07", Flag: "fatal", Message: "[BR-IP-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IPSI\" the Document level charge VAT rate (BT-103) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']| cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'M'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m54(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "M", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1485 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1485, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1486, ok := d.Parent(node)
		return ok && ((ix.Code(p1486) == 58) && func() bool { p1487, ok := d.Parent(p1486); return ok && (ix.Code(p1487) == 30) }())
	}()) || ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "M", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1488 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1488, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1489, ok := d.Parent(node)
		return ok && ((ix.Code(p1489) == 58) && func() bool { p1490, ok := d.Parent(p1489); return ok && (ix.Code(p1490) == 31) }())
	}())
}

func r54(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IP-05] (cbc:Percent) >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 78)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IP-05", Flag: "fatal", Message: "[BR-IP-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"IPSI\" the Invoiced item VAT rate (BT-152) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : /*/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m55(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "O", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1491 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1491, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1492, ok := d.Parent(node)
		return ok && ((ix.Code(p1492) == 48) && func() bool {
			p1493, ok := d.Parent(p1492)
			return ok && ((ix.Code(p1493) == 45) && func() bool {
				p1494, ok := d.Parent(p1493)
				return ok && (d.IsElem(p1494) && func() bool { p1495, ok := d.Parent(p1494); return ok && (p1495 == 0) }())
			}())
		}())
	}())
}

func r55(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-08] (exists(//cac:InvoiceLine) and (xs:decimal(../cbc:TaxableAmount) = (sum(../../../cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='O']/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='O']/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='O']/xs:decimal(cbc:Amount))))) or (exists(//cac:CreditNoteLine) and (xs:decimal(../cbc:TaxableAmount) = (sum(../../../cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='O']/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='O']/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='O']/xs:decimal(cbc:Amount)))))
	if !((rt.Exists(g.h172()) && rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1496 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1496, 77) })), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1497 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1497) }), func(n1498 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1498) }), func(n1499 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1499, 30), func(p1500 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1500, 58), func(n1501 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1501, 47) }), func(m1502 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1502, 2))) }), "O", rt.Eq)
		})
	}), func(m1503 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1503, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1504 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1504) }), func(n1505 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1505) }), func(n1506 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1506, 15), func(p1507 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1507, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1508 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1508, 20), func(m1509 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1509, 2))) }), "O", rt.Eq)
		})
	}), func(m1510 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1510, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1511 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1511) }), func(n1512 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1512) }), func(n1513 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1513, 15), func(p1514 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1514, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1515 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1515, 20), func(m1516 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1516, 2))) }), "O", rt.Eq)
		})
	}), func(m1517 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1517, 19)) }))), rt.Eq)) || (rt.Exists(g.h173()) && rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1518 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1518, 77) })), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1519 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1519) }), func(n1520 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1520) }), func(n1521 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1521, 31), func(p1522 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1522, 58), func(n1523 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1523, 47) }), func(m1524 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1524, 2))) }), "O", rt.Eq)
		})
	}), func(m1525 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1525, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1526 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1526) }), func(n1527 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1527) }), func(n1528 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1528, 15), func(p1529 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1529, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1530 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1530, 20), func(m1531 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1531, 2))) }), "O", rt.Eq)
		})
	}), func(m1532 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1532, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1533 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1533) }), func(n1534 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1534) }), func(n1535 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1535, 15), func(p1536 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1536, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1537 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1537, 20), func(m1538 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1538, 2))) }), "O", rt.Eq)
		})
	}), func(m1539 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1539, 19)) }))), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-08", Flag: "fatal", Message: "[BR-O-08]-In a VAT breakdown (BG-23) where the VAT category code (BT-118) is \" Not subject to VAT\" the VAT category taxable amount (BT-116) shall equal the sum of Invoice line net amounts (BT-131) minus the sum of Document level allowance amounts (BT-92) plus the sum of Document level charge amounts (BT-99) where the VAT category codes (BT-151, BT-95, BT-102) are \"Not subject to VAT\".", Location: d.Location(c0)})
	}
	// [BR-O-09] xs:decimal(../cbc:TaxAmount) = 0
	if !(rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1540 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1540, 46) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-09", Flag: "fatal", Message: "[BR-O-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Not subject to VAT\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-O-10] exists(cbc:TaxExemptionReason) or (exists(cbc:TaxExemptionReasonCode) )
	if !(rt.Exists(ix.Children(c0, 79)) || rt.Exists(ix.Children(c0, 80))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-10", Flag: "fatal", Message: "[BR-O-10]-A VAT breakdown (BG-23) with VAT Category code (BT-118) \" Not subject to VAT\" shall have a VAT exemption reason code (BT-121), meaning \" Not subject to VAT\" or a VAT exemption reason text (BT-120) \" Not subject to VAT\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m56(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "O", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1541 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1541, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1542, ok := d.Parent(node)
		return ok && ((ix.Code(p1542) == 15) && rt.AnyBool(d.Bools(ix.Children(p1542, 16)), rt.BoolOpt(false), rt.Eq))
	}())
}

func r56(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-06] not(cbc:Percent)
	if !(!rt.Exists(ix.Children(c0, 78))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-06", Flag: "fatal", Message: "[BR-O-06]-A Document level allowance (BG-20) where VAT category code (BT-95) is \"Not subject to VAT\" shall not contain a Document level allowance VAT rate (BT-96).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m57(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "O", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1543 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1543, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1544, ok := d.Parent(node)
		return ok && ((ix.Code(p1544) == 15) && rt.AnyBool(d.Bools(ix.Children(p1544, 16)), rt.BoolOpt(true), rt.Eq))
	}())
}

func r57(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-07] not(cbc:Percent)
	if !(!rt.Exists(ix.Children(c0, 78))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-07", Flag: "fatal", Message: "[BR-O-07]-A Document level charge (BG-21) where the VAT category code (BT-102) is \"Not subject to VAT\" shall not contain a Document level charge VAT rate (BT-103).", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'] | cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'O'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m58(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "O", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1545 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1545, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1546, ok := d.Parent(node)
		return ok && ((ix.Code(p1546) == 58) && func() bool { p1547, ok := d.Parent(p1546); return ok && (ix.Code(p1547) == 30) }())
	}()) || ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "O", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1548 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1548, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1549, ok := d.Parent(node)
		return ok && ((ix.Code(p1549) == 58) && func() bool { p1550, ok := d.Parent(p1549); return ok && (ix.Code(p1550) == 31) }())
	}())
}

func r58(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-05] not(cbc:Percent)
	if !(!rt.Exists(ix.Children(c0, 78))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-05", Flag: "fatal", Message: "[BR-O-05]-An Invoice line (BG-25) where the VAT category code (BT-151) is \"Not subject to VAT\" shall not contain an Invoiced item VAT rate (BT-152).", Location: d.Location(c0)})
	}
}

// contexte : /*/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'S'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m59(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "S", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1551 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1551, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1552, ok := d.Parent(node)
		return ok && ((ix.Code(p1552) == 48) && func() bool {
			p1553, ok := d.Parent(p1552)
			return ok && ((ix.Code(p1553) == 45) && func() bool {
				p1554, ok := d.Parent(p1553)
				return ok && (d.IsElem(p1554) && func() bool { p1555, ok := d.Parent(p1554); return ok && (p1555 == 0) }())
			}())
		}())
	}())
}

func r59(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-08] every $rate in xs:decimal(cbc:Percent) satisfies (((exists(//cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID) = 'S'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]) or exists(//cac:AllowanceCharge[cac:TaxCategory/normalize-space(cbc:ID)='S'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate])) and ((../xs:decimal(cbc:TaxableAmount - 1) < (sum(../../../cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='S'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='S'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='S'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)))) and (../xs:decimal(cbc:TaxableAmount + 1) > (sum(../../../cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='S'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='S'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='S'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)))))) or (exists(//cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID) = 'S'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]) or exists(//cac:AllowanceCharge[cac:TaxCategory/normalize-space(cbc:ID)='S'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate])) and ((../xs:decimal(cbc:TaxableAmount - 1) < (sum(../../../cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='S'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='S'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='S'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)))) and (../xs:decimal(cbc:TaxableAmount + 1) > (sum(../../../cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='S'][cac:Item/cac:ClassifiedTaxCategory/xs:decimal(cbc:Percent) =$rate]/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='S'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='S'][cac:TaxCategory/xs:decimal(cbc:Percent) = $rate]/xs:decimal(cbc:Amount))))))
	if !(rt.All(rt.NumSeq(d.FirstDec(ix.Children(c0, 78))), func(v1556 rt.Dec) bool {
		return (((rt.Exists(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 30), func(p1563 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1563, 58), func(n1564 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1564, 47) }), func(m1565 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1565, 2))) }), "S", rt.Eq)
		}), func(p1566 rt.Node) bool {
			return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1566, 58), func(n1567 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1567, 47) }), func(m1568 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1568, 78)) }), v1556, rt.Eq)
		})) || rt.Exists(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p1573 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1573, 20), func(m1574 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1574, 2))) }), "S", rt.Eq)
		}), func(p1575 rt.Node) bool {
			return rt.AnyNum(rt.MapDec(ix.Children(p1575, 20), func(m1576 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1576, 78)) }), v1556, rt.Eq)
		}))) && (rt.AnyNum(rt.MapDec(d.ParentSeq(c0), func(m1577 rt.Node) rt.Dec { return rt.Sub(d.FirstDec(ix.Children(m1577, 77)), rt.DecInt(1)) }), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1578 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1578) }), func(n1579 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1579) }), func(n1580 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n1580, 30), func(p1581 rt.Node) bool {
				return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1581, 58), func(n1582 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1582, 47) }), func(m1583 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1583, 2))) }), "S", rt.Eq)
			}), func(p1584 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1584, 58), func(n1585 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1585, 47) }), func(m1586 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1586, 78)) }), v1556, rt.Eq)
			})
		}), func(m1587 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1587, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1588 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1588) }), func(n1589 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1589) }), func(n1590 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1590, 15), func(p1591 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1591, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1592 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1592, 20), func(m1593 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1593, 2))) }), "S", rt.Eq)
			}), func(p1594 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1594, 20), func(m1595 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1595, 78)) }), v1556, rt.Eq)
			})
		}), func(m1596 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1596, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1597 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1597) }), func(n1598 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1598) }), func(n1599 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1599, 15), func(p1600 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1600, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1601 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1601, 20), func(m1602 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1602, 2))) }), "S", rt.Eq)
			}), func(p1603 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1603, 20), func(m1604 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1604, 78)) }), v1556, rt.Eq)
			})
		}), func(m1605 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1605, 19)) }))), rt.Lt) && rt.AnyNum(rt.MapDec(d.ParentSeq(c0), func(m1606 rt.Node) rt.Dec { return rt.Add(d.FirstDec(ix.Children(m1606, 77)), rt.DecInt(1)) }), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1607 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1607) }), func(n1608 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1608) }), func(n1609 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n1609, 30), func(p1610 rt.Node) bool {
				return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1610, 58), func(n1611 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1611, 47) }), func(m1612 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1612, 2))) }), "S", rt.Eq)
			}), func(p1613 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1613, 58), func(n1614 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1614, 47) }), func(m1615 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1615, 78)) }), v1556, rt.Eq)
			})
		}), func(m1616 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1616, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1617 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1617) }), func(n1618 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1618) }), func(n1619 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1619, 15), func(p1620 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1620, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1621 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1621, 20), func(m1622 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1622, 2))) }), "S", rt.Eq)
			}), func(p1623 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1623, 20), func(m1624 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1624, 78)) }), v1556, rt.Eq)
			})
		}), func(m1625 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1625, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1626 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1626) }), func(n1627 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1627) }), func(n1628 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1628, 15), func(p1629 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1629, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1630 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1630, 20), func(m1631 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1631, 2))) }), "S", rt.Eq)
			}), func(p1632 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1632, 20), func(m1633 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1633, 78)) }), v1556, rt.Eq)
			})
		}), func(m1634 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1634, 19)) }))), rt.Gt))) || ((rt.Exists(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 31), func(p1641 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1641, 58), func(n1642 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1642, 47) }), func(m1643 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1643, 2))) }), "S", rt.Eq)
		}), func(p1644 rt.Node) bool {
			return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1644, 58), func(n1645 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1645, 47) }), func(m1646 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1646, 78)) }), v1556, rt.Eq)
		})) || rt.Exists(rt.Filter(rt.Filter(ix.Descendants(rt.Node(0), 15), func(p1651 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1651, 20), func(m1652 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1652, 2))) }), "S", rt.Eq)
		}), func(p1653 rt.Node) bool {
			return rt.AnyNum(rt.MapDec(ix.Children(p1653, 20), func(m1654 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1654, 78)) }), v1556, rt.Eq)
		}))) && (rt.AnyNum(rt.MapDec(d.ParentSeq(c0), func(m1655 rt.Node) rt.Dec { return rt.Sub(d.FirstDec(ix.Children(m1655, 77)), rt.DecInt(1)) }), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1656 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1656) }), func(n1657 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1657) }), func(n1658 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n1658, 31), func(p1659 rt.Node) bool {
				return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1659, 58), func(n1660 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1660, 47) }), func(m1661 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1661, 2))) }), "S", rt.Eq)
			}), func(p1662 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1662, 58), func(n1663 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1663, 47) }), func(m1664 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1664, 78)) }), v1556, rt.Eq)
			})
		}), func(m1665 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1665, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1666 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1666) }), func(n1667 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1667) }), func(n1668 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1668, 15), func(p1669 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1669, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1670 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1670, 20), func(m1671 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1671, 2))) }), "S", rt.Eq)
			}), func(p1672 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1672, 20), func(m1673 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1673, 78)) }), v1556, rt.Eq)
			})
		}), func(m1674 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1674, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1675 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1675) }), func(n1676 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1676) }), func(n1677 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1677, 15), func(p1678 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1678, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1679 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1679, 20), func(m1680 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1680, 2))) }), "S", rt.Eq)
			}), func(p1681 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1681, 20), func(m1682 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1682, 78)) }), v1556, rt.Eq)
			})
		}), func(m1683 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1683, 19)) }))), rt.Lt) && rt.AnyNum(rt.MapDec(d.ParentSeq(c0), func(m1684 rt.Node) rt.Dec { return rt.Add(d.FirstDec(ix.Children(m1684, 77)), rt.DecInt(1)) }), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1685 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1685) }), func(n1686 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1686) }), func(n1687 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(ix.Children(n1687, 31), func(p1688 rt.Node) bool {
				return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1688, 58), func(n1689 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1689, 47) }), func(m1690 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1690, 2))) }), "S", rt.Eq)
			}), func(p1691 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(rt.FlatMap(ix.Children(p1691, 58), func(n1692 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1692, 47) }), func(m1693 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1693, 78)) }), v1556, rt.Eq)
			})
		}), func(m1694 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1694, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1695 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1695) }), func(n1696 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1696) }), func(n1697 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1697, 15), func(p1698 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1698, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1699 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1699, 20), func(m1700 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1700, 2))) }), "S", rt.Eq)
			}), func(p1701 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1701, 20), func(m1702 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1702, 78)) }), v1556, rt.Eq)
			})
		}), func(m1703 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1703, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1704 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1704) }), func(n1705 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1705) }), func(n1706 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(rt.Filter(rt.Filter(ix.Children(n1706, 15), func(p1707 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1707, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1708 rt.Node) bool {
				return rt.AnyStr(rt.Map(ix.Children(p1708, 20), func(m1709 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1709, 2))) }), "S", rt.Eq)
			}), func(p1710 rt.Node) bool {
				return rt.AnyNum(rt.MapDec(ix.Children(p1710, 20), func(m1711 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1711, 78)) }), v1556, rt.Eq)
			})
		}), func(m1712 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1712, 19)) }))), rt.Gt))))
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-08", Flag: "fatal", Message: "[BR-S-08]-For each different value of VAT category rate (BT-119) where the VAT category code (BT-118) is \"Standard rated\", the VAT category taxable amount (BT-116) in a VAT breakdown (BG-23) shall equal the sum of Invoice line net amounts (BT-131) plus the sum of document level charge amounts (BT-99) minus the sum of document level allowance amounts (BT-92) where the VAT category code (BT-151, BT-102, BT-95) is \"Standard rated\" and the VAT rate (BT-152, BT-103, BT-96) equals the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-S-09] (abs(xs:decimal(../cbc:TaxAmount)) - 1 <  round((abs(xs:decimal(../cbc:TaxableAmount)) * (xs:decimal(cbc:Percent) div 100)) * 10 * 10) div 100 ) and (abs(xs:decimal(../cbc:TaxAmount)) + 1 >  round((abs(xs:decimal(../cbc:TaxableAmount)) * (xs:decimal(cbc:Percent) div 100)) * 10 * 10) div 100 )
	if !(rt.CmpNum(rt.Sub(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1713 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1713, 46) }))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Mul(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1714 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1714, 77) }))), rt.Div(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Lt) && rt.CmpNum(rt.Add(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1715 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1715, 46) }))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Mul(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1716 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1716, 77) }))), rt.Div(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-09", Flag: "fatal", Message: "[BR-S-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"Standard rated\" shall equal the VAT category taxable amount (BT-116) multiplied by the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-S-10] not(cbc:TaxExemptionReason) and not(cbc:TaxExemptionReasonCode)
	if !(!rt.Exists(ix.Children(c0, 79)) && !rt.Exists(ix.Children(c0, 80))) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-10", Flag: "fatal", Message: "[BR-S-10]-A VAT breakdown (BG-23) with VAT Category code (BT-118) \"Standard rate\" shall not have a VAT exemption reason code (BT-121) or VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='S'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m60(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "S", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1717 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1717, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1718, ok := d.Parent(node)
		return ok && ((ix.Code(p1718) == 15) && rt.AnyBool(d.Bools(ix.Children(p1718, 16)), rt.BoolOpt(false), rt.Eq))
	}())
}

func r60(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-06] (cbc:Percent) > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 78)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-06", Flag: "fatal", Message: "[BR-S-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Standard rated\" the Document level allowance VAT rate (BT-96) shall be greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='S'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m61(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "S", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1719 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1719, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1720, ok := d.Parent(node)
		return ok && ((ix.Code(p1720) == 15) && rt.AnyBool(d.Bools(ix.Children(p1720, 16)), rt.BoolOpt(true), rt.Eq))
	}())
}

func r61(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-07] (cbc:Percent) > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 78)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-07", Flag: "fatal", Message: "[BR-S-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Standard rated\" the Document level charge VAT rate (BT-103) shall be greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'S'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'] | cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'S'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m62(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "S", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1721 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1721, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1722, ok := d.Parent(node)
		return ok && ((ix.Code(p1722) == 58) && func() bool { p1723, ok := d.Parent(p1722); return ok && (ix.Code(p1723) == 30) }())
	}()) || ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "S", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1724 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1724, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1725, ok := d.Parent(node)
		return ok && ((ix.Code(p1725) == 58) && func() bool { p1726, ok := d.Parent(p1725); return ok && (ix.Code(p1726) == 31) }())
	}())
}

func r62(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-05] (cbc:Percent) > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 78)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-05", Flag: "fatal", Message: "[BR-S-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Standard rated\" the Invoiced item VAT rate (BT-152) shall be greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : /*/cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory[normalize-space(cbc:ID) = 'Z'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m63(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "Z", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1727 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1727, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1728, ok := d.Parent(node)
		return ok && ((ix.Code(p1728) == 48) && func() bool {
			p1729, ok := d.Parent(p1728)
			return ok && ((ix.Code(p1729) == 45) && func() bool {
				p1730, ok := d.Parent(p1729)
				return ok && (d.IsElem(p1730) && func() bool { p1731, ok := d.Parent(p1730); return ok && (p1731 == 0) }())
			}())
		}())
	}())
}

func r63(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-08] (exists(//cac:InvoiceLine) and (xs:decimal(../cbc:TaxableAmount) = (sum(../../../cac:InvoiceLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='Z']/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='Z']/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='Z']/xs:decimal(cbc:Amount))))) or (exists(//cac:CreditNoteLine) and (xs:decimal(../cbc:TaxableAmount) = (sum(../../../cac:CreditNoteLine[cac:Item/cac:ClassifiedTaxCategory/normalize-space(cbc:ID)='Z']/xs:decimal(cbc:LineExtensionAmount)) + sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=true()][cac:TaxCategory/normalize-space(cbc:ID)='Z']/xs:decimal(cbc:Amount)) - sum(../../../cac:AllowanceCharge[cbc:ChargeIndicator=false()][cac:TaxCategory/normalize-space(cbc:ID)='Z']/xs:decimal(cbc:Amount)))))
	if !((rt.Exists(g.h172()) && rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1732 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1732, 77) })), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1733 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1733) }), func(n1734 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1734) }), func(n1735 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1735, 30), func(p1736 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1736, 58), func(n1737 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1737, 47) }), func(m1738 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1738, 2))) }), "Z", rt.Eq)
		})
	}), func(m1739 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1739, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1740 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1740) }), func(n1741 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1741) }), func(n1742 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1742, 15), func(p1743 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1743, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1744 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1744, 20), func(m1745 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1745, 2))) }), "Z", rt.Eq)
		})
	}), func(m1746 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1746, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1747 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1747) }), func(n1748 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1748) }), func(n1749 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1749, 15), func(p1750 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1750, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1751 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1751, 20), func(m1752 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1752, 2))) }), "Z", rt.Eq)
		})
	}), func(m1753 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1753, 19)) }))), rt.Eq)) || (rt.Exists(g.h173()) && rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1754 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1754, 77) })), rt.Sub(rt.Add(rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1755 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1755) }), func(n1756 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1756) }), func(n1757 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n1757, 31), func(p1758 rt.Node) bool {
			return rt.AnyStr(rt.Map(rt.FlatMap(ix.Children(p1758, 58), func(n1759 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1759, 47) }), func(m1760 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1760, 2))) }), "Z", rt.Eq)
		})
	}), func(m1761 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1761, 26)) })), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1762 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1762) }), func(n1763 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1763) }), func(n1764 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1764, 15), func(p1765 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1765, 16)), rt.BoolOpt(true), rt.Eq) }), func(p1766 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1766, 20), func(m1767 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1767, 2))) }), "Z", rt.Eq)
		})
	}), func(m1768 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1768, 19)) }))), rt.SumDecs(rt.MapDec(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n1769 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1769) }), func(n1770 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1770) }), func(n1771 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(ix.Children(n1771, 15), func(p1772 rt.Node) bool { return rt.AnyBool(d.Bools(ix.Children(p1772, 16)), rt.BoolOpt(false), rt.Eq) }), func(p1773 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p1773, 20), func(m1774 rt.Node) string { return rt.NormalizeSpace(d.FirstString(ix.Children(m1774, 2))) }), "Z", rt.Eq)
		})
	}), func(m1775 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m1775, 19)) }))), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-08", Flag: "fatal", Message: "[BR-Z-08]-In a VAT breakdown (BG-23) where VAT category code (BT-118) is \"Zero rated\" the VAT category taxable amount (BT-116) shall equal the sum of Invoice line net amount (BT-131) minus the sum of Document level allowance amounts (BT-92) plus the sum of Document level charge amounts (BT-99) where the VAT category codes (BT-151, BT-95, BT-102) are \"Zero rated\".", Location: d.Location(c0)})
	}
	// [BR-Z-09] xs:decimal(../cbc:TaxAmount) = 0
	if !(rt.CmpNum(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n1776 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1776, 46) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-09", Flag: "fatal", Message: "[BR-Z-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"Zero rated\" shall equal 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-Z-10] not((cbc:TaxExemptionReason) or (cbc:TaxExemptionReasonCode))
	if !(!(rt.Exists(ix.Children(c0, 79)) || rt.Exists(ix.Children(c0, 80)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-10", Flag: "fatal", Message: "[BR-Z-10]-A VAT breakdown (BG-23) with VAT Category code (BT-118) \"Zero rated\" shall not have a VAT exemption reason code (BT-121) or VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=false()]/cac:TaxCategory[normalize-space(cbc:ID)='Z'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m64(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "Z", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1777 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1777, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1778, ok := d.Parent(node)
		return ok && ((ix.Code(p1778) == 15) && rt.AnyBool(d.Bools(ix.Children(p1778, 16)), rt.BoolOpt(false), rt.Eq))
	}())
}

func r64(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-06] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-06", Flag: "fatal", Message: "[BR-Z-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Zero rated\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator=true()]/cac:TaxCategory[normalize-space(cbc:ID)='Z'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m65(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "Z", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1779 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1779, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1780, ok := d.Parent(node)
		return ok && ((ix.Code(p1780) == 15) && rt.AnyBool(d.Bools(ix.Children(p1780, 16)), rt.BoolOpt(true), rt.Eq))
	}())
}

func r65(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-07] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-07", Flag: "fatal", Message: "[BR-Z-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Zero rated\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'Z'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT'] | cac:CreditNoteLine/cac:Item/cac:ClassifiedTaxCategory[normalize-space(cbc:ID) = 'Z'][cac:TaxScheme/normalize-space(upper-case(cbc:ID))='VAT']
func m66(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "Z", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1781 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1781, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1782, ok := d.Parent(node)
		return ok && ((ix.Code(p1782) == 58) && func() bool { p1783, ok := d.Parent(p1782); return ok && (ix.Code(p1783) == 30) }())
	}()) || ((ix.Code(node) == 47) && rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 2))), "Z", rt.Eq) && rt.AnyStr(rt.Map(ix.Children(node, 21), func(m1784 rt.Node) string {
		return rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(m1784, 2))))
	}), "VAT", rt.Eq) && func() bool {
		p1785, ok := d.Parent(node)
		return ok && ((ix.Code(p1785) == 58) && func() bool { p1786, ok := d.Parent(p1785); return ok && (ix.Code(p1786) == 31) }())
	}())
}

func r66(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-05] (xs:decimal(cbc:Percent) = 0)
	if !(rt.CmpNum(d.FirstDec(ix.Children(c0, 78)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-05", Flag: "fatal", Message: "[BR-Z-05]-In an Invoice line (BG-25) where the Invoiced item VAT category code (BT-151) is \"Zero rated\" the Invoiced item VAT rate (BT-152) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //cac:PostalAddress | //cac:Address
func m67(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 6) || (ix.Code(node) == 12)
}

func r67(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-51] not(cac:AddressLine) or count(cac:AddressLine) = 1
	if !(!rt.Exists(ix.Children(c0, 81)) || rt.CmpNum(rt.Count(ix.Children(c0, 81)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-51", Flag: "fatal", Message: "[UBL-SR-51]-An address can only have one third line.", Location: d.Location(c0)})
	}
}

// contexte : cac:AccountingSupplierParty/cac:Party
func m68(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool { p1787, ok := d.Parent(node); return ok && (ix.Code(p1787) == 41) }())
}

func r68(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-42] (count(cac:PartyTaxScheme) <= 2)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 49)), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-42", Flag: "fatal", Message: "[UBL-SR-42]-Party tax scheme shall occur maximum twice in accounting supplier party", Location: d.Location(c0)})
	}
}

// contexte : cac:AdditionalDocumentReference
func m69(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 1)
}

func r69(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-33] (count(cbc:DocumentDescription) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 82)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-33", Flag: "fatal", Message: "[UBL-SR-33]-Supporting document description shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-43] ((cbc:DocumentTypeCode='130') or ((local-name(/*) = 'CreditNote') and (cbc:DocumentTypeCode='50')) or (not(cbc:ID/@schemeID) and not(cbc:DocumentTypeCode)))
	if !((rt.AnyStr(d.Strings(ix.Children(c0, 83)), "130", rt.Eq) || (rt.CmpStr(func() string {
		if n, ok := rt.First(g.h174()); ok {
			return d.LocalName(n)
		}
		return ""
	}(), "CreditNote", rt.Eq) && rt.AnyStr(d.Strings(ix.Children(c0, 83)), "50", rt.Eq))) || (!rt.Exists(rt.FlatMap(ix.Children(c0, 2), func(n1789 rt.Node) iter.Seq[string] { return d.AttrSeq(n1789, "", "schemeID") })) && !rt.Exists(ix.Children(c0, 83)))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-43", Flag: "fatal", Message: "[UBL-SR-43]-Scheme identifier shall only be used for invoiced object (document type code with value 130 or 50)", Location: d.Location(c0)})
	}
}

// contexte : //*[ends-with(name(), 'Amount') and not(ends-with(name(),'PriceAmount')) and not(ancestor::cac:Price/cac:AllowanceCharge)]
func m70(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (d.IsElem(node) && ((strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "Amount") && !strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "PriceAmount")) && !rt.Exists(rt.FlatMap(rt.Filter(d.Ancestors(node, false), func(x1790 rt.Node) bool { return (ix.Code(x1790) == 60) }), func(n1791 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1791, 15) }))))
}

func r70(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-DT-01] string-length(substring-after(.,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.StringValue(c0), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-01", Flag: "fatal", Message: "[UBL-DT-01]-Amounts shall be decimal up to two fraction digits", Location: d.Location(c0)})
	}
}

// contexte : //*[ends-with(name(), 'BinaryObject')]
func m71(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (d.IsElem(node) && strings.HasSuffix(func() string {
		if n, ok := rt.First(rt.Once(node)); ok {
			return d.Name(n)
		}
		return ""
	}(), "BinaryObject"))
}

func r71(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-DT-06] (@mimeCode)
	if !(rt.Exists(d.AttrSeq(c0, "", "mimeCode"))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-06", Flag: "fatal", Message: "[UBL-DT-06]-Binary object elements shall contain the mime code attribute", Location: d.Location(c0)})
	}
	// [UBL-DT-07] (@filename)
	if !(rt.Exists(d.AttrSeq(c0, "", "filename"))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-07", Flag: "fatal", Message: "[UBL-DT-07]-Binary object elements shall contain the file name attribute", Location: d.Location(c0)})
	}
}

// contexte : cac:Delivery
func m72(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 14)
}

func r72(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-25] not(cac:DeliveryParty) or count(cac:DeliveryParty/cac:PartyName/cbc:Name) = 1
	if !(!rt.Exists(ix.Children(c0, 84)) || rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 84), func(n1792 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1792, 71) }), func(n1793 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1793, 59) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-25", Flag: "fatal", Message: "[UBL-SR-25]-Deliver to party name shall occur exactly once when a deliver to party is present", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator = false()]
func m73(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyBool(d.Bools(ix.Children(node, 16)), rt.BoolOpt(false), rt.Eq))
}

func r73(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-30] (count(cbc:AllowanceChargeReason) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 22)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-30", Flag: "fatal", Message: "[UBL-SR-30]-Document level allowance reason shall occur maximum once", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator = true()]
func m74(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 15) && rt.AnyBool(d.Bools(ix.Children(node, 16)), rt.BoolOpt(true), rt.Eq))
}

func r74(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-31] (count(cbc:AllowanceChargeReason) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 22)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-31", Flag: "fatal", Message: "[UBL-SR-31]-Document level charge reason shall occur maximum once", Location: d.Location(c0)})
	}
}

// contexte : cac:PartyTaxScheme
func m75(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 49)
}

func r75(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-53] exists(cac:TaxScheme/cbc:ID) and exists(cbc:CompanyID)
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 21), func(n1794 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1794, 2) })) && rt.Exists(ix.Children(c0, 50))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-53", Flag: "fatal", Message: "[UBL-SR-53]- CompanyID (VAT Identifier) must be stated when providing the PartyTaxScheme/TaxScheme/ID.", Location: d.Location(c0)})
	}
}

// contexte : /ubl:Invoice | /cn:CreditNote
func m76(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 17) && func() bool { p1795, ok := d.Parent(node); return ok && (p1795 == 0) }()) || ((ix.Code(node) == 18) && func() bool { p1796, ok := d.Parent(node); return ok && (p1796 == 0) }())
}

func r76(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-CR-001] not(ext:UBLExtensions)
	if !(!rt.Exists(ix.Children(c0, 85))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-001", Flag: "warning", Message: "[UBL-CR-001]-A UBL invoice should not include extensions", Location: d.Location(c0)})
	}
	// [UBL-CR-002] not(cbc:UBLVersionID) or cbc:UBLVersionID = '2.1'
	if !(!rt.Exists(ix.Children(c0, 86)) || rt.AnyStr(d.Strings(ix.Children(c0, 86)), "2.1", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-002", Flag: "warning", Message: "[UBL-CR-002]-A UBL invoice should not include the UBLVersionID or it should be 2.1", Location: d.Location(c0)})
	}
	// [UBL-CR-003] not(cbc:ProfileExecutionID)
	if !(!rt.Exists(ix.Children(c0, 87))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-003", Flag: "warning", Message: "[UBL-CR-003]-A UBL invoice should not include the ProfileExecutionID", Location: d.Location(c0)})
	}
	// [UBL-CR-004] not(cbc:CopyIndicator)
	if !(!rt.Exists(ix.Children(c0, 88))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-004", Flag: "warning", Message: "[UBL-CR-004]-A UBL invoice should not include the CopyIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-005] not(cbc:UUID)
	if !(!rt.Exists(ix.Children(c0, 89))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-005", Flag: "warning", Message: "[UBL-CR-005]-A UBL invoice should not include the UUID", Location: d.Location(c0)})
	}
	// [UBL-CR-006] not(cbc:IssueTime)
	if !(!rt.Exists(ix.Children(c0, 90))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-006", Flag: "warning", Message: "[UBL-CR-006]-A UBL invoice should not include the IssueTime", Location: d.Location(c0)})
	}
	// [UBL-CR-007] not(cbc:PricingCurrencyCode)
	if !(!rt.Exists(ix.Children(c0, 91))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-007", Flag: "warning", Message: "[UBL-CR-007]-A UBL invoice should not include the PricingCurrencyCode", Location: d.Location(c0)})
	}
	// [UBL-CR-008] not(cbc:PaymentCurrencyCode)
	if !(!rt.Exists(ix.Children(c0, 92))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-008", Flag: "warning", Message: "[UBL-CR-008]-A UBL invoice should not include the PaymentCurrencyCode", Location: d.Location(c0)})
	}
	// [UBL-CR-009] not(cbc:PaymentAlternativeCurrencyCode)
	if !(!rt.Exists(ix.Children(c0, 93))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-009", Flag: "warning", Message: "[UBL-CR-009]-A UBL invoice should not include the PaymentAlternativeCurrencyCode", Location: d.Location(c0)})
	}
	// [UBL-CR-010] not(cbc:AccountingCostCode)
	if !(!rt.Exists(ix.Children(c0, 94))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-010", Flag: "warning", Message: "[UBL-CR-010]-A UBL invoice should not include the AccountingCostCode", Location: d.Location(c0)})
	}
	// [UBL-CR-011] not(cbc:LineCountNumeric)
	if !(!rt.Exists(ix.Children(c0, 95))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-011", Flag: "warning", Message: "[UBL-CR-011]-A UBL invoice should not include the LineCountNumeric", Location: d.Location(c0)})
	}
	// [UBL-CR-012] not(cac:InvoicePeriod/cbc:StartTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n1797 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1797, 96) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-012", Flag: "warning", Message: "[UBL-CR-012]-A UBL invoice should not include the InvoicePeriod StartTime", Location: d.Location(c0)})
	}
	// [UBL-CR-013] not(cac:InvoicePeriod/cbc:EndTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n1798 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1798, 97) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-013", Flag: "warning", Message: "[UBL-CR-013]-A UBL invoice should not include the InvoicePeriod EndTime", Location: d.Location(c0)})
	}
	// [UBL-CR-014] not(cac:InvoicePeriod/cbc:DurationMeasure)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n1799 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1799, 98) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-014", Flag: "warning", Message: "[UBL-CR-014]-A UBL invoice should not include the InvoicePeriod DurationMeasure", Location: d.Location(c0)})
	}
	// [UBL-CR-015] not(cac:InvoicePeriod/cbc:Description)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 53), func(n1800 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1800, 99) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-015", Flag: "warning", Message: "[UBL-CR-015]-A UBL invoice should not include the InvoicePeriod Description", Location: d.Location(c0)})
	}
	// [UBL-CR-016] not(cac:OrderReference/cbc:CopyIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 100), func(n1801 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1801, 88) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-016", Flag: "warning", Message: "[UBL-CR-016]-A UBL invoice should not include the OrderReference CopyIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-017] not(cac:OrderReference/cbc:UUID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 100), func(n1802 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1802, 89) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-017", Flag: "warning", Message: "[UBL-CR-017]-A UBL invoice should not include the OrderReference UUID", Location: d.Location(c0)})
	}
	// [UBL-CR-018] not(cac:OrderReference/cbc:IssueDate)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 100), func(n1803 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1803, 37) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-018", Flag: "warning", Message: "[UBL-CR-018]-A UBL invoice should not include the OrderReference IssueDate", Location: d.Location(c0)})
	}
	// [UBL-CR-019] not(cac:OrderReference/cbc:IssueTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 100), func(n1804 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1804, 90) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-019", Flag: "warning", Message: "[UBL-CR-019]-A UBL invoice should not include the OrderReference IssueTime", Location: d.Location(c0)})
	}
	// [UBL-CR-020] not(cac:OrderReference/cbc:CustomerReference)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 100), func(n1805 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1805, 101) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-020", Flag: "warning", Message: "[UBL-CR-020]-A UBL invoice should not include the OrderReference CustomerReference", Location: d.Location(c0)})
	}
	// [UBL-CR-021] not(cac:OrderReference/cbc:OrderTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 100), func(n1806 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1806, 102) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-021", Flag: "warning", Message: "[UBL-CR-021]-A UBL invoice should not include the OrderReference OrderTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-022] not(cac:OrderReference/cac:DocumentReference)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 100), func(n1807 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1807, 103) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-022", Flag: "warning", Message: "[UBL-CR-022]-A UBL invoice should not include the OrderReference DocumentReference", Location: d.Location(c0)})
	}
	// [UBL-CR-023] not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:CopyIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1808 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1808, 76) }), func(n1809 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1809, 88) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-023", Flag: "warning", Message: "[UBL-CR-023]-A UBL invoice should not include the BillingReference CopyIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-024] not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:UUID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1810 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1810, 76) }), func(n1811 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1811, 89) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-024", Flag: "warning", Message: "[UBL-CR-024]-A UBL invoice should not include the BillingReference UUID", Location: d.Location(c0)})
	}
	// [UBL-CR-025] not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:IssueTime)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1812 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1812, 76) }), func(n1813 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1813, 90) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-025", Flag: "warning", Message: "[UBL-CR-025]-A UBL invoice should not include the BillingReference IssueTime", Location: d.Location(c0)})
	}
	// [UBL-CR-026] not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:DocumentTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1814 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1814, 76) }), func(n1815 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1815, 83) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-026", Flag: "warning", Message: "[UBL-CR-026]-A UBL invoice should not include the BillingReference DocumentTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-027] not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:DocumentType)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1816 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1816, 76) }), func(n1817 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1817, 104) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-027", Flag: "warning", Message: "[UBL-CR-027]-A UBL invoice should not include the BillingReference DocumentType", Location: d.Location(c0)})
	}
	// [UBL-CR-028] not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:XPath)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1818 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1818, 76) }), func(n1819 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1819, 105) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-028", Flag: "warning", Message: "[UBL-CR-028]-A UBL invoice should not include the BillingReference Xpath", Location: d.Location(c0)})
	}
	// [UBL-CR-029] not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:LanguageID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1820 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1820, 76) }), func(n1821 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1821, 106) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-029", Flag: "warning", Message: "[UBL-CR-029]-A UBL invoice should not include the BillingReference LanguageID", Location: d.Location(c0)})
	}
	// [UBL-CR-030] not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:LocaleCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1822 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1822, 76) }), func(n1823 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1823, 107) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-030", Flag: "warning", Message: "[UBL-CR-030]-A UBL invoice should not include the BillingReference LocaleCode", Location: d.Location(c0)})
	}
	// [UBL-CR-031] not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:VersionID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1824 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1824, 76) }), func(n1825 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1825, 108) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-031", Flag: "warning", Message: "[UBL-CR-031]-A UBL invoice should not include the BillingReference VersionID", Location: d.Location(c0)})
	}
	// [UBL-CR-032] not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:DocumentStatusCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1826 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1826, 76) }), func(n1827 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1827, 109) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-032", Flag: "warning", Message: "[UBL-CR-032]-A UBL invoice should not include the BillingReference DocumentStatusCode", Location: d.Location(c0)})
	}
	// [UBL-CR-033] not(cac:BillingReference/cac:InvoiceDocumentReference/cbc:DocumentDescription)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1828 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1828, 76) }), func(n1829 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1829, 82) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-033", Flag: "warning", Message: "[UBL-CR-033]-A UBL invoice should not include the BillingReference DocumenDescription", Location: d.Location(c0)})
	}
	// [UBL-CR-034] not(cac:BillingReference/cac:InvoiceDocumentReference/cac:Attachment)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1830 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1830, 76) }), func(n1831 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1831, 110) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-034", Flag: "warning", Message: "[UBL-CR-034]-A UBL invoice should not include the BillingReference Attachment", Location: d.Location(c0)})
	}
	// [UBL-CR-035] not(cac:BillingReference/cac:InvoiceDocumentReference/cac:ValidityPeriod)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1832 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1832, 76) }), func(n1833 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1833, 111) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-035", Flag: "warning", Message: "[UBL-CR-035]-A UBL invoice should not include the BillingReference ValidityPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-036] not(cac:BillingReference/cac:InvoiceDocumentReference/cac:IssuerParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1834 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1834, 76) }), func(n1835 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1835, 112) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-036", Flag: "warning", Message: "[UBL-CR-036]-A UBL invoice should not include the BillingReference IssuerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-037] not(cac:BillingReference/cac:InvoiceDocumentReference/cac:ResultOfVerification)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 75), func(n1836 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1836, 76) }), func(n1837 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1837, 113) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-037", Flag: "warning", Message: "[UBL-CR-037]-A UBL invoice should not include the BillingReference ResultOfVerification", Location: d.Location(c0)})
	}
	// [UBL-CR-038] not(cac:BillingReference/cac:SelfBilledInvoiceDocumentReference)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1838 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1838, 114) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-038", Flag: "warning", Message: "[UBL-CR-038]-A UBL invoice should not include the BillingReference SelfBilledInvoiceDocumentReference", Location: d.Location(c0)})
	}
	// [UBL-CR-039] not(cac:BillingReference/cac:CreditNoteDocumentReference)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1839 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1839, 115) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-039", Flag: "warning", Message: "[UBL-CR-039]-A UBL invoice should not include the BillingReference CreditNoteDocumentReference", Location: d.Location(c0)})
	}
	// [UBL-CR-040] not(cac:BillingReference/cac:SelfBilledCreditNoteDocumentReference)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1840 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1840, 116) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-040", Flag: "warning", Message: "[UBL-CR-040]-A UBL invoice should not include the BillingReference SelfBilledCreditNoteDocumentReference", Location: d.Location(c0)})
	}
	// [UBL-CR-041] not(cac:BillingReference/cac:DebitNoteDocumentReference)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1841 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1841, 117) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-041", Flag: "warning", Message: "[UBL-CR-041]-A UBL invoice should not include the BillingReference DebitNoteDocumentReference", Location: d.Location(c0)})
	}
	// [UBL-CR-042] not(cac:BillingReference/cac:ReminderDocumentReference)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1842 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1842, 118) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-042", Flag: "warning", Message: "[UBL-CR-042]-A UBL invoice should not include the BillingReference ReminderDocumentReference", Location: d.Location(c0)})
	}
	// [UBL-CR-043] not(cac:BillingReference/cac:AdditionalDocumentReference)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1843 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1843, 1) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-043", Flag: "warning", Message: "[UBL-CR-043]-A UBL invoice should not include the BillingReference AdditionalDocumentReference", Location: d.Location(c0)})
	}
	// [UBL-CR-044] not(cac:BillingReference/cac:BillingReferenceLine)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 75), func(n1844 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1844, 119) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-044", Flag: "warning", Message: "[UBL-CR-044]-A UBL invoice should not include the BillingReference BillingReferenceLine", Location: d.Location(c0)})
	}
	// [UBL-CR-045] not(cac:DespatchDocumentReference/cbc:CopyIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1845 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1845, 88) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-045", Flag: "warning", Message: "[UBL-CR-045]-A UBL invoice should not include the DespatchDocumentReference CopyIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-046] not(cac:DespatchDocumentReference/cbc:UUID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1846 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1846, 89) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-046", Flag: "warning", Message: "[UBL-CR-046]-A UBL invoice should not include the DespatchDocumentReference UUID", Location: d.Location(c0)})
	}
	// [UBL-CR-047] not(cac:DespatchDocumentReference/cbc:IssueDate)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1847 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1847, 37) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-047", Flag: "warning", Message: "[UBL-CR-047]-A UBL invoice should not include the DespatchDocumentReference IssueDate", Location: d.Location(c0)})
	}
	// [UBL-CR-048] not(cac:DespatchDocumentReference/cbc:IssueTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1848 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1848, 90) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-048", Flag: "warning", Message: "[UBL-CR-048]-A UBL invoice should not include the DespatchDocumentReference IssueTime", Location: d.Location(c0)})
	}
	// [UBL-CR-049] not(cac:DespatchDocumentReference/cbc:DocumentTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1849 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1849, 83) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-049", Flag: "warning", Message: "[UBL-CR-049]-A UBL invoice should not include the DespatchDocumentReference DocumentTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-050] not(cac:DespatchDocumentReference/cbc:DocumentType)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1850 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1850, 104) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-050", Flag: "warning", Message: "[UBL-CR-050]-A UBL invoice should not include the DespatchDocumentReference DocumentType", Location: d.Location(c0)})
	}
	// [UBL-CR-051] not(cac:DespatchDocumentReference/cbc:XPath)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1851 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1851, 105) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-051", Flag: "warning", Message: "[UBL-CR-051]-A UBL invoice should not include the DespatchDocumentReference Xpath", Location: d.Location(c0)})
	}
	// [UBL-CR-052] not(cac:DespatchDocumentReference/cbc:LanguageID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1852 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1852, 106) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-052", Flag: "warning", Message: "[UBL-CR-052]-A UBL invoice should not include the DespatchDocumentReference LanguageID", Location: d.Location(c0)})
	}
	// [UBL-CR-053] not(cac:DespatchDocumentReference/cbc:LocaleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1853 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1853, 107) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-053", Flag: "warning", Message: "[UBL-CR-053]-A UBL invoice should not include the DespatchDocumentReference LocaleCode", Location: d.Location(c0)})
	}
	// [UBL-CR-054] not(cac:DespatchDocumentReference/cbc:VersionID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1854 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1854, 108) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-054", Flag: "warning", Message: "[UBL-CR-054]-A UBL invoice should not include the DespatchDocumentReference VersionID", Location: d.Location(c0)})
	}
	// [UBL-CR-055] not(cac:DespatchDocumentReference/cbc:DocumentStatusCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1855 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1855, 109) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-055", Flag: "warning", Message: "[UBL-CR-055]-A UBL invoice should not include the DespatchDocumentReference DocumentStatusCode", Location: d.Location(c0)})
	}
	// [UBL-CR-056] not(cac:DespatchDocumentReference/cbc:DocumentDescription)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1856 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1856, 82) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-056", Flag: "warning", Message: "[UBL-CR-056]-A UBL invoice should not include the DespatchDocumentReference DocumentDescription", Location: d.Location(c0)})
	}
	// [UBL-CR-057] not(cac:DespatchDocumentReference/cac:Attachment)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1857 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1857, 110) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-057", Flag: "warning", Message: "[UBL-CR-057]-A UBL invoice should not include the DespatchDocumentReference Attachment", Location: d.Location(c0)})
	}
	// [UBL-CR-058] not(cac:DespatchDocumentReference/cac:ValidityPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1858 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1858, 111) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-058", Flag: "warning", Message: "[UBL-CR-058]-A UBL invoice should not include the DespatchDocumentReference ValidityPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-059] not(cac:DespatchDocumentReference/cac:IssuerParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1859 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1859, 112) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-059", Flag: "warning", Message: "[UBL-CR-059]-A UBL invoice should not include the DespatchDocumentReference IssuerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-060] not(cac:DespatchDocumentReference/cac:ResultOfVerification)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 120), func(n1860 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1860, 113) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-060", Flag: "warning", Message: "[UBL-CR-060]-A UBL invoice should not include the DespatchDocumentReference ResultOfVerification", Location: d.Location(c0)})
	}
	// [UBL-CR-061] not(cac:ReceiptDocumentReference/cbc:CopyIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1861 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1861, 88) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-061", Flag: "warning", Message: "[UBL-CR-061]-A UBL invoice should not include the ReceiptDocumentReference CopyIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-062] not(cac:ReceiptDocumentReference/cbc:UUID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1862 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1862, 89) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-062", Flag: "warning", Message: "[UBL-CR-062]-A UBL invoice should not include the ReceiptDocumentReference UUID", Location: d.Location(c0)})
	}
	// [UBL-CR-063] not(cac:ReceiptDocumentReference/cbc:IssueDate)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1863 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1863, 37) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-063", Flag: "warning", Message: "[UBL-CR-063]-A UBL invoice should not include the ReceiptDocumentReference IssueDate", Location: d.Location(c0)})
	}
	// [UBL-CR-064] not(cac:ReceiptDocumentReference/cbc:IssueTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1864 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1864, 90) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-064", Flag: "warning", Message: "[UBL-CR-064]-A UBL invoice should not include the ReceiptDocumentReference IssueTime", Location: d.Location(c0)})
	}
	// [UBL-CR-065] not(cac:ReceiptDocumentReference/cbc:DocumentTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1865 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1865, 83) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-065", Flag: "warning", Message: "[UBL-CR-065]-A UBL invoice should not include the ReceiptDocumentReference DocumentTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-066] not(cac:ReceiptDocumentReference/cbc:DocumentType)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1866 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1866, 104) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-066", Flag: "warning", Message: "[UBL-CR-066]-A UBL invoice should not include the ReceiptDocumentReference DocumentType", Location: d.Location(c0)})
	}
	// [UBL-CR-067] not(cac:ReceiptDocumentReference/cbc:XPath)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1867 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1867, 105) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-067", Flag: "warning", Message: "[UBL-CR-067]-A UBL invoice should not include the ReceiptDocumentReference Xpath", Location: d.Location(c0)})
	}
	// [UBL-CR-068] not(cac:ReceiptDocumentReference/cbc:LanguageID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1868 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1868, 106) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-068", Flag: "warning", Message: "[UBL-CR-068]-A UBL invoice should not include the ReceiptDocumentReference LanguageID", Location: d.Location(c0)})
	}
	// [UBL-CR-069] not(cac:ReceiptDocumentReference/cbc:LocaleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1869 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1869, 107) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-069", Flag: "warning", Message: "[UBL-CR-069]-A UBL invoice should not include the ReceiptDocumentReference LocaleCode", Location: d.Location(c0)})
	}
	// [UBL-CR-070] not(cac:ReceiptDocumentReference/cbc:VersionID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1870 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1870, 108) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-070", Flag: "warning", Message: "[UBL-CR-070]-A UBL invoice should not include the ReceiptDocumentReference VersionID", Location: d.Location(c0)})
	}
	// [UBL-CR-071] not(cac:ReceiptDocumentReference/cbc:DocumentStatusCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1871 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1871, 109) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-071", Flag: "warning", Message: "[UBL-CR-071]-A UBL invoice should not include the ReceiptDocumentReference DocumentStatusCode", Location: d.Location(c0)})
	}
	// [UBL-CR-072] not(cac:ReceiptDocumentReference/cbc:DocumentDescription)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1872 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1872, 82) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-072", Flag: "warning", Message: "[UBL-CR-072]-A UBL invoice should not include the ReceiptDocumentReference DocumentDescription", Location: d.Location(c0)})
	}
	// [UBL-CR-073] not(cac:ReceiptDocumentReference/cac:Attachment)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1873 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1873, 110) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-073", Flag: "warning", Message: "[UBL-CR-073]-A UBL invoice should not include the ReceiptDocumentReference Attachment", Location: d.Location(c0)})
	}
	// [UBL-CR-074] not(cac:ReceiptDocumentReference/cac:ValidityPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1874 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1874, 111) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-074", Flag: "warning", Message: "[UBL-CR-074]-A UBL invoice should not include the ReceiptDocumentReference ValidityPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-075] not(cac:ReceiptDocumentReference/cac:IssuerParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1875 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1875, 112) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-075", Flag: "warning", Message: "[UBL-CR-075]-A UBL invoice should not include the ReceiptDocumentReference IssuerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-076] not(cac:ReceiptDocumentReference/cac:ResultOfVerification)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 121), func(n1876 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1876, 113) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-076", Flag: "warning", Message: "[UBL-CR-076]-A UBL invoice should not include the ReceiptDocumentReference ResultOfVerification", Location: d.Location(c0)})
	}
	// [UBL-CR-077] not(cac:StatementDocumentReference)
	if !(!rt.Exists(ix.Children(c0, 122))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-077", Flag: "warning", Message: "[UBL-CR-077]-A UBL invoice should not include the StatementDocumentReference", Location: d.Location(c0)})
	}
	// [UBL-CR-078] not(cac:OriginatorDocumentReference/cbc:CopyIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1877 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1877, 88) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-078", Flag: "warning", Message: "[UBL-CR-078]-A UBL invoice should not include the OriginatorDocumentReference CopyIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-079] not(cac:OriginatorDocumentReference/cbc:UUID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1878 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1878, 89) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-079", Flag: "warning", Message: "[UBL-CR-079]-A UBL invoice should not include the OriginatorDocumentReference UUID", Location: d.Location(c0)})
	}
	// [UBL-CR-080] not(cac:OriginatorDocumentReference/cbc:IssueDate)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1879 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1879, 37) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-080", Flag: "warning", Message: "[UBL-CR-080]-A UBL invoice should not include the OriginatorDocumentReference IssueDate", Location: d.Location(c0)})
	}
	// [UBL-CR-081] not(cac:OriginatorDocumentReference/cbc:IssueTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1880 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1880, 90) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-081", Flag: "warning", Message: "[UBL-CR-081]-A UBL invoice should not include the OriginatorDocumentReference IssueTime", Location: d.Location(c0)})
	}
	// [UBL-CR-082] not(cac:OriginatorDocumentReference/cbc:DocumentTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1881 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1881, 83) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-082", Flag: "warning", Message: "[UBL-CR-082]-A UBL invoice should not include the OriginatorDocumentReference DocumentTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-083] not(cac:OriginatorDocumentReference/cbc:DocumentType)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1882 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1882, 104) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-083", Flag: "warning", Message: "[UBL-CR-083]-A UBL invoice should not include the OriginatorDocumentReference DocumentType", Location: d.Location(c0)})
	}
	// [UBL-CR-084] not(cac:OriginatorDocumentReference/cbc:XPath)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1883 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1883, 105) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-084", Flag: "warning", Message: "[UBL-CR-084]-A UBL invoice should not include the OriginatorDocumentReference Xpath", Location: d.Location(c0)})
	}
	// [UBL-CR-085] not(cac:OriginatorDocumentReference/cbc:LanguageID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1884 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1884, 106) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-085", Flag: "warning", Message: "[UBL-CR-085]-A UBL invoice should not include the OriginatorDocumentReference LanguageID", Location: d.Location(c0)})
	}
	// [UBL-CR-086] not(cac:OriginatorDocumentReference/cbc:LocaleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1885 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1885, 107) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-086", Flag: "warning", Message: "[UBL-CR-086]-A UBL invoice should not include the OriginatorDocumentReference LocaleCode", Location: d.Location(c0)})
	}
	// [UBL-CR-087] not(cac:OriginatorDocumentReference/cbc:VersionID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1886 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1886, 108) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-087", Flag: "warning", Message: "[UBL-CR-087]-A UBL invoice should not include the OriginatorDocumentReference VersionID", Location: d.Location(c0)})
	}
	// [UBL-CR-088] not(cac:OriginatorDocumentReference/cbc:DocumentStatusCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1887 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1887, 109) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-088", Flag: "warning", Message: "[UBL-CR-088]-A UBL invoice should not include the OriginatorDocumentReference DocumentStatusCode", Location: d.Location(c0)})
	}
	// [UBL-CR-089] not(cac:OriginatorDocumentReference/cbc:DocumentDescription)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1888 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1888, 82) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-089", Flag: "warning", Message: "[UBL-CR-089]-A UBL invoice should not include the OriginatorDocumentReference DocumentDescription", Location: d.Location(c0)})
	}
	// [UBL-CR-090] not(cac:OriginatorDocumentReference/cac:Attachment)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1889 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1889, 110) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-090", Flag: "warning", Message: "[UBL-CR-090]-A UBL invoice should not include the OriginatorDocumentReference Attachment", Location: d.Location(c0)})
	}
	// [UBL-CR-091] not(cac:OriginatorDocumentReference/cac:ValidityPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1890 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1890, 111) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-091", Flag: "warning", Message: "[UBL-CR-091]-A UBL invoice should not include the OriginatorDocumentReference ValidityPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-092] not(cac:OriginatorDocumentReference/cac:IssuerParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1891 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1891, 112) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-092", Flag: "warning", Message: "[UBL-CR-092]-A UBL invoice should not include the OriginatorDocumentReference IssuerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-093] not(cac:OriginatorDocumentReference/cac:ResultOfVerification)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 123), func(n1892 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1892, 113) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-093", Flag: "warning", Message: "[UBL-CR-093]-A UBL invoice should not include the OriginatorDocumentReference ResultOfVerification", Location: d.Location(c0)})
	}
	// [UBL-CR-094] not(cac:ContractDocumentReference/cbc:CopyIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1893 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1893, 88) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-094", Flag: "warning", Message: "[UBL-CR-094]-A UBL invoice should not include the ContractDocumentReference CopyIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-095] not(cac:ContractDocumentReference/cbc:UUID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1894 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1894, 89) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-095", Flag: "warning", Message: "[UBL-CR-095]-A UBL invoice should not include the ContractDocumentReference UUID", Location: d.Location(c0)})
	}
	// [UBL-CR-096] not(cac:ContractDocumentReference/cbc:IssueDate)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1895 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1895, 37) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-096", Flag: "warning", Message: "[UBL-CR-096]-A UBL invoice should not include the ContractDocumentReference IssueDate", Location: d.Location(c0)})
	}
	// [UBL-CR-097] not(cac:ContractDocumentReference/cbc:IssueTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1896 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1896, 90) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-097", Flag: "warning", Message: "[UBL-CR-097]-A UBL invoice should not include the ContractDocumentReference IssueTime", Location: d.Location(c0)})
	}
	// [UBL-CR-098] not(cac:ContractDocumentReference/cbc:DocumentTypeCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1897 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1897, 83) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-098", Flag: "warning", Message: "[UBL-CR-098]-A UBL invoice should not include the ContractDocumentReference DocumentTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-099] not(cac:ContractDocumentReference/cbc:DocumentType)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1898 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1898, 104) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-099", Flag: "warning", Message: "[UBL-CR-099]-A UBL invoice should not include the ContractDocumentReference DocumentType", Location: d.Location(c0)})
	}
	// [UBL-CR-100] not(cac:ContractDocumentReference/cbc:XPath)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1899 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1899, 105) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-100", Flag: "warning", Message: "[UBL-CR-100]-A UBL invoice should not include the ContractDocumentReference Xpath", Location: d.Location(c0)})
	}
	// [UBL-CR-101] not(cac:ContractDocumentReference/cbc:LanguageID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1900 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1900, 106) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-101", Flag: "warning", Message: "[UBL-CR-101]-A UBL invoice should not include the ContractDocumentReference LanguageID", Location: d.Location(c0)})
	}
	// [UBL-CR-102] not(cac:ContractDocumentReference/cbc:LocaleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1901 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1901, 107) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-102", Flag: "warning", Message: "[UBL-CR-102]-A UBL invoice should not include the ContractDocumentReference LocaleCode", Location: d.Location(c0)})
	}
	// [UBL-CR-103] not(cac:ContractDocumentReference/cbc:VersionID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1902 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1902, 108) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-103", Flag: "warning", Message: "[UBL-CR-103]-A UBL invoice should not include the ContractDocumentReference VersionID", Location: d.Location(c0)})
	}
	// [UBL-CR-104] not(cac:ContractDocumentReference/cbc:DocumentStatusCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1903 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1903, 109) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-104", Flag: "warning", Message: "[UBL-CR-104]-A UBL invoice should not include the ContractDocumentReference DocumentStatusCode", Location: d.Location(c0)})
	}
	// [UBL-CR-105] not(cac:ContractDocumentReference/cbc:DocumentDescription)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1904 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1904, 82) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-105", Flag: "warning", Message: "[UBL-CR-105]-A UBL invoice should not include the ContractDocumentReference DocumentDescription", Location: d.Location(c0)})
	}
	// [UBL-CR-106] not(cac:ContractDocumentReference/cac:Attachment)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1905 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1905, 110) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-106", Flag: "warning", Message: "[UBL-CR-106]-A UBL invoice should not include the ContractDocumentReference Attachment", Location: d.Location(c0)})
	}
	// [UBL-CR-107] not(cac:ContractDocumentReference/cac:ValidityPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1906 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1906, 111) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-107", Flag: "warning", Message: "[UBL-CR-107]-A UBL invoice should not include the ContractDocumentReference ValidityPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-108] not(cac:ContractDocumentReference/cac:IssuerParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1907 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1907, 112) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-108", Flag: "warning", Message: "[UBL-CR-108]-A UBL invoice should not include the ContractDocumentReference IssuerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-109] not(cac:ContractDocumentReference/cac:ResultOfVerification)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 124), func(n1908 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1908, 113) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-109", Flag: "warning", Message: "[UBL-CR-109]-A UBL invoice should not include the ContractDocumentReference ResultOfVerification", Location: d.Location(c0)})
	}
	// [UBL-CR-110] not(cac:AdditionalDocumentReference/cbc:CopyIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1909 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1909, 88) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-110", Flag: "warning", Message: "[UBL-CR-110]-A UBL invoice should not include the AdditionalDocumentReference CopyIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-111] not(cac:AdditionalDocumentReference/cbc:UUID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1910 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1910, 89) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-111", Flag: "warning", Message: "[UBL-CR-111]-A UBL invoice should not include the AdditionalDocumentReference UUID", Location: d.Location(c0)})
	}
	// [UBL-CR-112] not(cac:AdditionalDocumentReference/cbc:IssueDate)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1911 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1911, 37) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-112", Flag: "warning", Message: "[UBL-CR-112]-A UBL invoice should not include the AdditionalDocumentReference IssueDate", Location: d.Location(c0)})
	}
	// [UBL-CR-113] not(cac:AdditionalDocumentReference/cbc:IssueTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1912 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1912, 90) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-113", Flag: "warning", Message: "[UBL-CR-113]-A UBL invoice should not include the AdditionalDocumentReference IssueTime", Location: d.Location(c0)})
	}
	// [UBL-CR-114] not(cac:AdditionalDocumentReference/cbc:DocumentType)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1913 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1913, 104) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-114", Flag: "warning", Message: "[UBL-CR-114]-A UBL invoice should not include the AdditionalDocumentReference DocumentType", Location: d.Location(c0)})
	}
	// [UBL-CR-115] not(cac:AdditionalDocumentReference/cbc:XPath)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1914 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1914, 105) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-115", Flag: "warning", Message: "[UBL-CR-115]-A UBL invoice should not include the AdditionalDocumentReference Xpath", Location: d.Location(c0)})
	}
	// [UBL-CR-116] not(cac:AdditionalDocumentReference/cbc:LanguageID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1915 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1915, 106) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-116", Flag: "warning", Message: "[UBL-CR-116]-A UBL invoice should not include the AdditionalDocumentReference LanguageID", Location: d.Location(c0)})
	}
	// [UBL-CR-117] not(cac:AdditionalDocumentReference/cbc:LocaleCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1916 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1916, 107) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-117", Flag: "warning", Message: "[UBL-CR-117]-A UBL invoice should not include the AdditionalDocumentReference LocaleCode", Location: d.Location(c0)})
	}
	// [UBL-CR-118] not(cac:AdditionalDocumentReference/cbc:VersionID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1917 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1917, 108) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-118", Flag: "warning", Message: "[UBL-CR-118]-A UBL invoice should not include the AdditionalDocumentReference VersionID", Location: d.Location(c0)})
	}
	// [UBL-CR-119] not(cac:AdditionalDocumentReference/cbc:DocumentStatusCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1918 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1918, 109) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-119", Flag: "warning", Message: "[UBL-CR-119]-A UBL invoice should not include the AdditionalDocumentReference DocumentStatusCode", Location: d.Location(c0)})
	}
	// [UBL-CR-121] not(cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference/cbc:DocumentHash)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 1), func(n1919 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1919, 110) }), func(n1920 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1920, 125) }), func(n1921 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1921, 126) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-121", Flag: "warning", Message: "[UBL-CR-121]-A UBL invoice should not include the AdditionalDocumentReference Attachment External DocumentHash", Location: d.Location(c0)})
	}
	// [UBL-CR-122] not(cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference/cbc:HashAlgorithmMethod)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 1), func(n1922 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1922, 110) }), func(n1923 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1923, 125) }), func(n1924 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1924, 127) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-122", Flag: "warning", Message: "[UBL-CR-122]-A UBL invoice should not include the AdditionalDocumentReference Attachment External HashAlgorithmMethod", Location: d.Location(c0)})
	}
	// [UBL-CR-123] not(cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference/cbc:ExpiryDate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 1), func(n1925 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1925, 110) }), func(n1926 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1926, 125) }), func(n1927 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1927, 128) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-123", Flag: "warning", Message: "[UBL-CR-123]-A UBL invoice should not include the AdditionalDocumentReference Attachment External ExpiryDate", Location: d.Location(c0)})
	}
	// [UBL-CR-124] not(cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference/cbc:ExpiryTime)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 1), func(n1928 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1928, 110) }), func(n1929 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1929, 125) }), func(n1930 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1930, 129) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-124", Flag: "warning", Message: "[UBL-CR-124]-A UBL invoice should not include the AdditionalDocumentReference Attachment External ExpiryTime", Location: d.Location(c0)})
	}
	// [UBL-CR-125] not(cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference/cbc:MimeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 1), func(n1931 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1931, 110) }), func(n1932 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1932, 125) }), func(n1933 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1933, 130) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-125", Flag: "warning", Message: "[UBL-CR-125]-A UBL invoice should not include the AdditionalDocumentReference Attachment External MimeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-126] not(cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference/cbc:FormatCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 1), func(n1934 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1934, 110) }), func(n1935 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1935, 125) }), func(n1936 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1936, 131) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-126", Flag: "warning", Message: "[UBL-CR-126]-A UBL invoice should not include the AdditionalDocumentReference Attachment External FormatCode", Location: d.Location(c0)})
	}
	// [UBL-CR-127] not(cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference/cbc:EncodingCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 1), func(n1937 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1937, 110) }), func(n1938 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1938, 125) }), func(n1939 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1939, 132) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-127", Flag: "warning", Message: "[UBL-CR-127]-A UBL invoice should not include the AdditionalDocumentReference Attachment External EncodingCode", Location: d.Location(c0)})
	}
	// [UBL-CR-128] not(cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference/cbc:CharacterSetCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 1), func(n1940 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1940, 110) }), func(n1941 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1941, 125) }), func(n1942 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1942, 133) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-128", Flag: "warning", Message: "[UBL-CR-128]-A UBL invoice should not include the AdditionalDocumentReference Attachment External CharacterSetCode", Location: d.Location(c0)})
	}
	// [UBL-CR-129] not(cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference/cbc:FileName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 1), func(n1943 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1943, 110) }), func(n1944 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1944, 125) }), func(n1945 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1945, 134) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-129", Flag: "warning", Message: "[UBL-CR-129]-A UBL invoice should not include the AdditionalDocumentReference Attachment External FileName", Location: d.Location(c0)})
	}
	// [UBL-CR-130] not(cac:AdditionalDocumentReference/cac:Attachment/cac:ExternalReference/cbc:Description)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 1), func(n1946 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1946, 110) }), func(n1947 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1947, 125) }), func(n1948 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1948, 99) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-130", Flag: "warning", Message: "[UBL-CR-130]-A UBL invoice should not include the AdditionalDocumentReference Attachment External Descriprion", Location: d.Location(c0)})
	}
	// [UBL-CR-131] not(cac:AdditionalDocumentReference/cac:ValidityPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1949 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1949, 111) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-131", Flag: "warning", Message: "[UBL-CR-131]-A UBL invoice should not include the AdditionalDocumentReference ValidityPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-132] not(cac:AdditionalDocumentReference/cac:IssuerParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1950 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1950, 112) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-132", Flag: "warning", Message: "[UBL-CR-132]-A UBL invoice should not include the AdditionalDocumentReference IssuerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-133] not(cac:AdditionalDocumentReference/cac:ResultOfVerification)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 1), func(n1951 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1951, 113) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-133", Flag: "warning", Message: "[UBL-CR-133]-A UBL invoice should not include the AdditionalDocumentReference ResultOfVerification", Location: d.Location(c0)})
	}
	// [UBL-CR-134] not(cac:ProjectReference/cbc:UUID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 135), func(n1952 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1952, 89) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-134", Flag: "warning", Message: "[UBL-CR-134]-A UBL invoice should not include the ProjectReference UUID", Location: d.Location(c0)})
	}
	// [UBL-CR-135] not(cac:ProjectReference/cbc:IssueDate)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 135), func(n1953 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1953, 37) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-135", Flag: "warning", Message: "[UBL-CR-135]-A UBL invoice should not include the ProjectReference IssueDate", Location: d.Location(c0)})
	}
	// [UBL-CR-136] not(cac:ProjectReference/cac:WorkPhaseReference)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 135), func(n1954 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1954, 136) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-136", Flag: "warning", Message: "[UBL-CR-136]-A UBL invoice should not include the ProjectReference WorkPhaseReference", Location: d.Location(c0)})
	}
	// [UBL-CR-137] not(cac:Signature)
	if !(!rt.Exists(ix.Children(c0, 137))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-137", Flag: "warning", Message: "[UBL-CR-137]-A UBL invoice should not include the Signature", Location: d.Location(c0)})
	}
	// [UBL-CR-138] not(cac:AccountingSupplierParty/cbc:CustomerAssignedAccountID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 41), func(n1955 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1955, 138) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-138", Flag: "warning", Message: "[UBL-CR-138]-A UBL invoice should not include the AccountingSupplierParty CustomerAssignedAccountID", Location: d.Location(c0)})
	}
	// [UBL-CR-139] not(cac:AccountingSupplierParty/cbc:AdditionalAccountID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 41), func(n1956 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1956, 139) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-139", Flag: "warning", Message: "[UBL-CR-139]-A UBL invoice should not include the AccountingSupplierParty AdditionalAccountID", Location: d.Location(c0)})
	}
	// [UBL-CR-140] not(cac:AccountingSupplierParty/cbc:DataSendingCapability)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 41), func(n1957 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1957, 140) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-140", Flag: "warning", Message: "[UBL-CR-140]-A UBL invoice should not include the AccountingSupplierParty DataSendingCapability", Location: d.Location(c0)})
	}
	// [UBL-CR-141] not(cac:AccountingSupplierParty/cac:Party/cbc:MarkCareIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1958 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1958, 4) }), func(n1959 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1959, 141) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-141", Flag: "warning", Message: "[UBL-CR-141]-A UBL invoice should not include the AccountingSupplierParty Party MarkCareIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-142] not(cac:AccountingSupplierParty/cac:Party/cbc:MarkAttentionIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1960 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1960, 4) }), func(n1961 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1961, 142) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-142", Flag: "warning", Message: "[UBL-CR-142]-A UBL invoice should not include the AccountingSupplierParty Party MarkAttentionIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-143] not(cac:AccountingSupplierParty/cac:Party/cbc:WebsiteURI)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1962 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1962, 4) }), func(n1963 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1963, 143) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-143", Flag: "warning", Message: "[UBL-CR-143]-A UBL invoice should not include the AccountingSupplierParty Party WebsiteURI", Location: d.Location(c0)})
	}
	// [UBL-CR-144] not(cac:AccountingSupplierParty/cac:Party/cbc:LogoReferenceID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1964 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1964, 4) }), func(n1965 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1965, 144) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-144", Flag: "warning", Message: "[UBL-CR-144]-A UBL invoice should not include the AccountingSupplierParty Party LogoReferenceID", Location: d.Location(c0)})
	}
	// [UBL-CR-145] not(cac:AccountingSupplierParty/cac:Party/cbc:IndustryClassificationCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1966 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1966, 4) }), func(n1967 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1967, 145) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-145", Flag: "warning", Message: "[UBL-CR-145]-A UBL invoice should not include the AccountingSupplierParty Party IndustryClassificationCode", Location: d.Location(c0)})
	}
	// [UBL-CR-146] not(cac:AccountingSupplierParty/cac:Party/cac:Language)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1968 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1968, 4) }), func(n1969 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1969, 146) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-146", Flag: "warning", Message: "[UBL-CR-146]-A UBL invoice should not include the AccountingSupplierParty Party Language", Location: d.Location(c0)})
	}
	// [UBL-CR-147] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1970 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1970, 4) }), func(n1971 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1971, 6) }), func(n1972 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1972, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-147", Flag: "warning", Message: "[UBL-CR-147]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress ID", Location: d.Location(c0)})
	}
	// [UBL-CR-148] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:AddressTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1973 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1973, 4) }), func(n1974 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1974, 6) }), func(n1975 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1975, 147) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-148", Flag: "warning", Message: "[UBL-CR-148]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress AddressTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-149] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:AddressFormatCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1976 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1976, 4) }), func(n1977 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1977, 6) }), func(n1978 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1978, 148) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-149", Flag: "warning", Message: "[UBL-CR-149]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress AddressFormatCode", Location: d.Location(c0)})
	}
	// [UBL-CR-150] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:Postbox)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1979 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1979, 4) }), func(n1980 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1980, 6) }), func(n1981 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1981, 149) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-150", Flag: "warning", Message: "[UBL-CR-150]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress Postbox", Location: d.Location(c0)})
	}
	// [UBL-CR-151] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:Floor)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1982 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1982, 4) }), func(n1983 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1983, 6) }), func(n1984 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1984, 150) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-151", Flag: "warning", Message: "[UBL-CR-151]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress Floor", Location: d.Location(c0)})
	}
	// [UBL-CR-152] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:Room)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1985 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1985, 4) }), func(n1986 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1986, 6) }), func(n1987 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1987, 151) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-152", Flag: "warning", Message: "[UBL-CR-152]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress Room", Location: d.Location(c0)})
	}
	// [UBL-CR-153] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:BlockName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1988 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1988, 4) }), func(n1989 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1989, 6) }), func(n1990 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1990, 152) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-153", Flag: "warning", Message: "[UBL-CR-153]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress BlockName", Location: d.Location(c0)})
	}
	// [UBL-CR-154] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:BuildingName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1991 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1991, 4) }), func(n1992 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1992, 6) }), func(n1993 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1993, 153) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-154", Flag: "warning", Message: "[UBL-CR-154]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress BuildingName", Location: d.Location(c0)})
	}
	// [UBL-CR-155] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:BuildingNumber)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1994 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1994, 4) }), func(n1995 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1995, 6) }), func(n1996 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1996, 154) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-155", Flag: "warning", Message: "[UBL-CR-155]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress BuildingNumber", Location: d.Location(c0)})
	}
	// [UBL-CR-156] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:InhouseMail)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n1997 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1997, 4) }), func(n1998 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1998, 6) }), func(n1999 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1999, 155) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-156", Flag: "warning", Message: "[UBL-CR-156]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress InhouseMail", Location: d.Location(c0)})
	}
	// [UBL-CR-157] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:Department)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2000 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2000, 4) }), func(n2001 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2001, 6) }), func(n2002 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2002, 156) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-157", Flag: "warning", Message: "[UBL-CR-157]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress Department", Location: d.Location(c0)})
	}
	// [UBL-CR-158] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:MarkAttention)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2003 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2003, 4) }), func(n2004 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2004, 6) }), func(n2005 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2005, 157) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-158", Flag: "warning", Message: "[UBL-CR-158]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress MarkAttention", Location: d.Location(c0)})
	}
	// [UBL-CR-159] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:MarkCare)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2006 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2006, 4) }), func(n2007 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2007, 6) }), func(n2008 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2008, 158) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-159", Flag: "warning", Message: "[UBL-CR-159]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress MarkCare", Location: d.Location(c0)})
	}
	// [UBL-CR-160] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:PlotIdentification)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2009 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2009, 4) }), func(n2010 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2010, 6) }), func(n2011 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2011, 159) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-160", Flag: "warning", Message: "[UBL-CR-160]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress PlotIdentification", Location: d.Location(c0)})
	}
	// [UBL-CR-161] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:CitySubdivisionName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2012 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2012, 4) }), func(n2013 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2013, 6) }), func(n2014 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2014, 160) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-161", Flag: "warning", Message: "[UBL-CR-161]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress CitySubdivisionName", Location: d.Location(c0)})
	}
	// [UBL-CR-162] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:CountrySubentityCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2015 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2015, 4) }), func(n2016 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2016, 6) }), func(n2017 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2017, 161) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-162", Flag: "warning", Message: "[UBL-CR-162]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress CountrySubentityCode", Location: d.Location(c0)})
	}
	// [UBL-CR-163] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:Region)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2018 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2018, 4) }), func(n2019 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2019, 6) }), func(n2020 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2020, 162) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-163", Flag: "warning", Message: "[UBL-CR-163]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress Region", Location: d.Location(c0)})
	}
	// [UBL-CR-164] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:District)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2021 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2021, 4) }), func(n2022 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2022, 6) }), func(n2023 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2023, 163) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-164", Flag: "warning", Message: "[UBL-CR-164]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress District", Location: d.Location(c0)})
	}
	// [UBL-CR-165] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cbc:TimezoneOffset)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2024 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2024, 4) }), func(n2025 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2025, 6) }), func(n2026 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2026, 164) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-165", Flag: "warning", Message: "[UBL-CR-165]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress TimezoneOffset", Location: d.Location(c0)})
	}
	// [UBL-CR-166] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:Country/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2027 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2027, 4) }), func(n2028 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2028, 6) }), func(n2029 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2029, 7) }), func(n2030 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2030, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-166", Flag: "warning", Message: "[UBL-CR-166]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress Country Name", Location: d.Location(c0)})
	}
	// [UBL-CR-167] not(cac:AccountingSupplierParty/cac:Party/cac:PostalAddress/cac:LocationCoordinate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2031 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2031, 4) }), func(n2032 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2032, 6) }), func(n2033 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2033, 165) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-167", Flag: "warning", Message: "[UBL-CR-167]-A UBL invoice should not include the AccountingSupplierParty Party PostalAddress LocationCoordinate", Location: d.Location(c0)})
	}
	// [UBL-CR-168] not(cac:AccountingSupplierParty/cac:Party/cac:PhysicalLocation)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2034 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2034, 4) }), func(n2035 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2035, 166) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-168", Flag: "warning", Message: "[UBL-CR-168]-A UBL invoice should not include the AccountingSupplierParty Party PhysicalLocation", Location: d.Location(c0)})
	}
	// [UBL-CR-169] not(cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:RegistrationName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2036 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2036, 4) }), func(n2037 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2037, 49) }), func(n2038 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2038, 43) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-169", Flag: "warning", Message: "[UBL-CR-169]-A UBL invoice should not include the AccountingSupplierParty Party PartyTaxScheme RegistrationName", Location: d.Location(c0)})
	}
	// [UBL-CR-170] not(cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:TaxLevelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2039 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2039, 4) }), func(n2040 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2040, 49) }), func(n2041 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2041, 167) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-170", Flag: "warning", Message: "[UBL-CR-170]-A UBL invoice should not include the AccountingSupplierParty Party PartyTaxScheme TaxLevelCode", Location: d.Location(c0)})
	}
	// [UBL-CR-171] not(cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:ExemptionReasonCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2042 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2042, 4) }), func(n2043 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2043, 49) }), func(n2044 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2044, 168) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-171", Flag: "warning", Message: "[UBL-CR-171]-A UBL invoice should not include the AccountingSupplierParty Party PartyTaxScheme ExemptionReasonCode", Location: d.Location(c0)})
	}
	// [UBL-CR-172] not(cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cbc:ExemptionReason)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2045 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2045, 4) }), func(n2046 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2046, 49) }), func(n2047 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2047, 169) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-172", Flag: "warning", Message: "[UBL-CR-172]-A UBL invoice should not include the AccountingSupplierParty Party PartyTaxScheme ExemptionReason", Location: d.Location(c0)})
	}
	// [UBL-CR-173] not(cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cac:RegistrationAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2048 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2048, 4) }), func(n2049 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2049, 49) }), func(n2050 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2050, 170) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-173", Flag: "warning", Message: "[UBL-CR-173]-A UBL invoice should not include the AccountingSupplierParty Party PartyTaxScheme RegistrationAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-174] not(cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2051 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2051, 4) }), func(n2052 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2052, 49) }), func(n2053 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2053, 21) }), func(n2054 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2054, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-174", Flag: "warning", Message: "[UBL-CR-174]-A UBL invoice should not include the AccountingSupplierParty Party PartyTaxScheme TaxScheme Name", Location: d.Location(c0)})
	}
	// [UBL-CR-175] not(cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme/cbc:TaxTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2055 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2055, 4) }), func(n2056 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2056, 49) }), func(n2057 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2057, 21) }), func(n2058 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2058, 171) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-175", Flag: "warning", Message: "[UBL-CR-175]-A UBL invoice should not include the AccountingSupplierParty Party PartyTaxScheme TaxScheme TaxTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-176] not(cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme/cbc:CurrencyCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2059 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2059, 4) }), func(n2060 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2060, 49) }), func(n2061 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2061, 21) }), func(n2062 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2062, 172) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-176", Flag: "warning", Message: "[UBL-CR-176]-A UBL invoice should not include the AccountingSupplierParty Party PartyTaxScheme TaxScheme CurrencyCode", Location: d.Location(c0)})
	}
	// [UBL-CR-177] not(cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme/cac:JurisdictionRegionAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2063 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2063, 4) }), func(n2064 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2064, 49) }), func(n2065 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2065, 21) }), func(n2066 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2066, 173) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-177", Flag: "warning", Message: "[UBL-CR-177]-A UBL invoice should not include the AccountingSupplierParty Party PartyTaxScheme TaxScheme JurisdictionRegionAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-178] not(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:RegistrationDate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2067 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2067, 4) }), func(n2068 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2068, 42) }), func(n2069 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2069, 174) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-178", Flag: "warning", Message: "[UBL-CR-178]-A UBL invoice should not include the AccountingSupplierParty Party PartyLegalEntity RegistrationDate", Location: d.Location(c0)})
	}
	// [UBL-CR-179] not(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:RegistrationExpirationDate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2070 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2070, 4) }), func(n2071 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2071, 42) }), func(n2072 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2072, 175) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-179", Flag: "warning", Message: "[UBL-CR-179]-A UBL invoice should not include the AccountingSupplierParty Party PartyLegalEntity RegistrationExpirationDate", Location: d.Location(c0)})
	}
	// [UBL-CR-180] not(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyLegalFormCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2073 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2073, 4) }), func(n2074 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2074, 42) }), func(n2075 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2075, 176) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-180", Flag: "warning", Message: "[UBL-CR-180]-A UBL invoice should not include the AccountingSupplierParty Party PartyLegalEntity CompanyLegalFormCode", Location: d.Location(c0)})
	}
	// [UBL-CR-181] not(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:SoleProprietorshipIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2076 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2076, 4) }), func(n2077 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2077, 42) }), func(n2078 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2078, 177) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-181", Flag: "warning", Message: "[UBL-CR-181]-A UBL invoice should not include the AccountingSupplierParty Party PartyLegalEntity SoleProprietorshipIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-182] not(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyLiquidationStatusCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2079 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2079, 4) }), func(n2080 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2080, 42) }), func(n2081 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2081, 178) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-182", Flag: "warning", Message: "[UBL-CR-182]-A UBL invoice should not include the AccountingSupplierParty Party PartyLegalEntity CompanyLiquidationStatusCode", Location: d.Location(c0)})
	}
	// [UBL-CR-183] not(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CorporateStockAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2082 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2082, 4) }), func(n2083 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2083, 42) }), func(n2084 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2084, 179) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-183", Flag: "warning", Message: "[UBL-CR-183]-A UBL invoice should not include the AccountingSupplierParty Party PartyLegalEntity CorporateStockAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-184] not(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:FullyPaidSharesIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2085 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2085, 4) }), func(n2086 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2086, 42) }), func(n2087 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2087, 180) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-184", Flag: "warning", Message: "[UBL-CR-184]-A UBL invoice should not include the AccountingSupplierParty Party PartyLegalEntity FullyPaidSharesIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-185] not(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cac:RegistrationAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2088 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2088, 4) }), func(n2089 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2089, 42) }), func(n2090 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2090, 170) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-185", Flag: "warning", Message: "[UBL-CR-185]-A UBL invoice should not include the AccountingSupplierParty Party PartyLegalEntity RegistrationAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-186] not(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cac:CorporateRegistrationScheme)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2091 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2091, 4) }), func(n2092 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2092, 42) }), func(n2093 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2093, 181) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-186", Flag: "warning", Message: "[UBL-CR-186]-A UBL invoice should not include the AccountingSupplierParty Party PartyLegalEntity CorporateRegistrationScheme", Location: d.Location(c0)})
	}
	// [UBL-CR-187] not(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cac:HeadOfficeParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2094 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2094, 4) }), func(n2095 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2095, 42) }), func(n2096 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2096, 182) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-187", Flag: "warning", Message: "[UBL-CR-187]-A UBL invoice should not include the AccountingSupplierParty Party PartyLegalEntity HeadOfficeParty", Location: d.Location(c0)})
	}
	// [UBL-CR-188] not(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cac:ShareholderParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2097 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2097, 4) }), func(n2098 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2098, 42) }), func(n2099 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2099, 183) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-188", Flag: "warning", Message: "[UBL-CR-188]-A UBL invoice should not include the AccountingSupplierParty Party PartyLegalEntity ShareholderParty", Location: d.Location(c0)})
	}
	// [UBL-CR-189] not(cac:AccountingSupplierParty/cac:Party/cac:Contact/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2100 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2100, 4) }), func(n2101 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2101, 184) }), func(n2102 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2102, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-189", Flag: "warning", Message: "[UBL-CR-189]-A UBL invoice should not include the AccountingSupplierParty Party Contact ID", Location: d.Location(c0)})
	}
	// [UBL-CR-190] not(cac:AccountingSupplierParty/cac:Party/cac:Contact/cbc:Telefax)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2103 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2103, 4) }), func(n2104 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2104, 184) }), func(n2105 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2105, 185) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-190", Flag: "warning", Message: "[UBL-CR-190]-A UBL invoice should not include the AccountingSupplierParty Party Contact Telefax", Location: d.Location(c0)})
	}
	// [UBL-CR-191] not(cac:AccountingSupplierParty/cac:Party/cac:Contact/cbc:Note)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2106 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2106, 4) }), func(n2107 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2107, 184) }), func(n2108 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2108, 69) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-191", Flag: "warning", Message: "[UBL-CR-191]-A UBL invoice should not include the AccountingSupplierParty Party Contact Note", Location: d.Location(c0)})
	}
	// [UBL-CR-192] not(cac:AccountingSupplierParty/cac:Party/cac:Contact/cac:OtherCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2109 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2109, 4) }), func(n2110 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2110, 184) }), func(n2111 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2111, 186) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-192", Flag: "warning", Message: "[UBL-CR-192]-A UBL invoice should not include the AccountingSupplierParty Party Contact OtherCommunication", Location: d.Location(c0)})
	}
	// [UBL-CR-193] not(cac:AccountingSupplierParty/cac:Party/cac:Person)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2112 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2112, 4) }), func(n2113 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2113, 187) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-193", Flag: "warning", Message: "[UBL-CR-193]-A UBL invoice should not include the AccountingSupplierParty Party Person", Location: d.Location(c0)})
	}
	// [UBL-CR-194] not(cac:AccountingSupplierParty/cac:Party/cac:AgentParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2114 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2114, 4) }), func(n2115 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2115, 188) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-194", Flag: "warning", Message: "[UBL-CR-194]-A UBL invoice should not include the AccountingSupplierParty Party AgentParty", Location: d.Location(c0)})
	}
	// [UBL-CR-195] not(cac:AccountingSupplierParty/cac:Party/cac:ServiceProviderParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2116 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2116, 4) }), func(n2117 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2117, 189) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-195", Flag: "warning", Message: "[UBL-CR-195]-A UBL invoice should not include the AccountingSupplierParty Party ServiceProviderParty", Location: d.Location(c0)})
	}
	// [UBL-CR-196] not(cac:AccountingSupplierParty/cac:Party/cac:PowerOfAttorney)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2118 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2118, 4) }), func(n2119 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2119, 190) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-196", Flag: "warning", Message: "[UBL-CR-196]-A UBL invoice should not include the AccountingSupplierParty Party PowerOfAttorney", Location: d.Location(c0)})
	}
	// [UBL-CR-197] not(cac:AccountingSupplierParty/cac:Party/cac:FinancialAccount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n2120 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2120, 4) }), func(n2121 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2121, 191) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-197", Flag: "warning", Message: "[UBL-CR-197]-A UBL invoice should not include the AccountingSupplierParty Party FinancialAccount", Location: d.Location(c0)})
	}
	// [UBL-CR-198] not(cac:AccountingSupplierParty/cac:DespatchContact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 41), func(n2122 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2122, 192) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-198", Flag: "warning", Message: "[UBL-CR-198]-A UBL invoice should not include the AccountingSupplierParty DespatchContact", Location: d.Location(c0)})
	}
	// [UBL-CR-199] not(cac:AccountingSupplierParty/cac:AccountingContact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 41), func(n2123 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2123, 193) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-199", Flag: "warning", Message: "[UBL-CR-199]-A UBL invoice should not include the AccountingSupplierParty AccountingContact", Location: d.Location(c0)})
	}
	// [UBL-CR-200] not(cac:AccountingSupplierParty/cac:SellerContact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 41), func(n2124 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2124, 194) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-200", Flag: "warning", Message: "[UBL-CR-200]-A UBL invoice should not include the AccountingSupplierParty SellerContact", Location: d.Location(c0)})
	}
	// [UBL-CR-201] not(cac:AccountingCustomerParty/cbc:CustomerAssignedAccountID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 5), func(n2125 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2125, 138) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-201", Flag: "warning", Message: "[UBL-CR-201]-A UBL invoice should not include the AccountingCustomerParty CustomerAssignedAccountID", Location: d.Location(c0)})
	}
	// [UBL-CR-202] not(cac:AccountingCustomerParty/cbc:SupplierAssignedAccountID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 5), func(n2126 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2126, 195) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-202", Flag: "warning", Message: "[UBL-CR-202]-A UBL invoice should not include the AccountingCustomerParty SupplierAssignedAccountID", Location: d.Location(c0)})
	}
	// [UBL-CR-203] not(cac:AccountingCustomerParty/cbc:AdditionalAccountID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 5), func(n2127 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2127, 139) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-203", Flag: "warning", Message: "[UBL-CR-203]-A UBL invoice should not include the AccountingCustomerParty AdditionalAccountID", Location: d.Location(c0)})
	}
	// [UBL-CR-204] not(cac:AccountingCustomerParty/cac:Party/cbc:MarkCareIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2128 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2128, 4) }), func(n2129 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2129, 141) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-204", Flag: "warning", Message: "[UBL-CR-204]-A UBL invoice should not include the AccountingCustomerParty Party MarkCareIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-205] not(cac:AccountingCustomerParty/cac:Party/cbc:MarkAttentionIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2130 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2130, 4) }), func(n2131 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2131, 142) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-205", Flag: "warning", Message: "[UBL-CR-205]-A UBL invoice should not include the AccountingCustomerParty Party MarkAttentionIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-206] not(cac:AccountingCustomerParty/cac:Party/cbc:WebsiteURI)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2132 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2132, 4) }), func(n2133 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2133, 143) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-206", Flag: "warning", Message: "[UBL-CR-206]-A UBL invoice should not include the AccountingCustomerParty Party WebsiteURI", Location: d.Location(c0)})
	}
	// [UBL-CR-207] not(cac:AccountingCustomerParty/cac:Party/cbc:LogoReferenceID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2134 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2134, 4) }), func(n2135 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2135, 144) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-207", Flag: "warning", Message: "[UBL-CR-207]-A UBL invoice should not include the AccountingCustomerParty Party LogoReferenceID", Location: d.Location(c0)})
	}
	// [UBL-CR-208] not(cac:AccountingCustomerParty/cac:Party/cbc:IndustryClassificationCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2136 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2136, 4) }), func(n2137 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2137, 145) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-208", Flag: "warning", Message: "[UBL-CR-208]-A UBL invoice should not include the AccountingCustomerParty Party IndustryClassificationCode", Location: d.Location(c0)})
	}
	// [UBL-CR-209] not(cac:AccountingCustomerParty/cac:Party/cac:Language)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2138 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2138, 4) }), func(n2139 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2139, 146) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-209", Flag: "warning", Message: "[UBL-CR-209]-A UBL invoice should not include the AccountingCustomerParty Party Language", Location: d.Location(c0)})
	}
	// [UBL-CR-210] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2140 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2140, 4) }), func(n2141 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2141, 6) }), func(n2142 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2142, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-210", Flag: "warning", Message: "[UBL-CR-210]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress ID", Location: d.Location(c0)})
	}
	// [UBL-CR-211] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:AddressTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2143 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2143, 4) }), func(n2144 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2144, 6) }), func(n2145 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2145, 147) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-211", Flag: "warning", Message: "[UBL-CR-211]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress AddressTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-212] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:AddressFormatCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2146 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2146, 4) }), func(n2147 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2147, 6) }), func(n2148 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2148, 148) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-212", Flag: "warning", Message: "[UBL-CR-212]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress AddressFormatCode", Location: d.Location(c0)})
	}
	// [UBL-CR-213] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:Postbox)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2149 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2149, 4) }), func(n2150 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2150, 6) }), func(n2151 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2151, 149) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-213", Flag: "warning", Message: "[UBL-CR-213]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress Postbox", Location: d.Location(c0)})
	}
	// [UBL-CR-214] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:Floor)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2152 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2152, 4) }), func(n2153 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2153, 6) }), func(n2154 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2154, 150) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-214", Flag: "warning", Message: "[UBL-CR-214]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress Floor", Location: d.Location(c0)})
	}
	// [UBL-CR-215] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:Room)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2155 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2155, 4) }), func(n2156 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2156, 6) }), func(n2157 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2157, 151) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-215", Flag: "warning", Message: "[UBL-CR-215]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress Room", Location: d.Location(c0)})
	}
	// [UBL-CR-216] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:BlockName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2158 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2158, 4) }), func(n2159 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2159, 6) }), func(n2160 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2160, 152) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-216", Flag: "warning", Message: "[UBL-CR-216]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress BlockName", Location: d.Location(c0)})
	}
	// [UBL-CR-217] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:BuildingName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2161 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2161, 4) }), func(n2162 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2162, 6) }), func(n2163 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2163, 153) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-217", Flag: "warning", Message: "[UBL-CR-217]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress BuildingName", Location: d.Location(c0)})
	}
	// [UBL-CR-218] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:BuildingNumber)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2164 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2164, 4) }), func(n2165 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2165, 6) }), func(n2166 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2166, 154) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-218", Flag: "warning", Message: "[UBL-CR-218]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress BuildingNumber", Location: d.Location(c0)})
	}
	// [UBL-CR-219] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:InhouseMail)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2167 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2167, 4) }), func(n2168 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2168, 6) }), func(n2169 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2169, 155) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-219", Flag: "warning", Message: "[UBL-CR-219]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress InhouseMail", Location: d.Location(c0)})
	}
	// [UBL-CR-220] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:Department)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2170 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2170, 4) }), func(n2171 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2171, 6) }), func(n2172 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2172, 156) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-220", Flag: "warning", Message: "[UBL-CR-220]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress Department", Location: d.Location(c0)})
	}
	// [UBL-CR-221] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:MarkAttention)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2173 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2173, 4) }), func(n2174 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2174, 6) }), func(n2175 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2175, 157) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-221", Flag: "warning", Message: "[UBL-CR-221]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress MarkAttention", Location: d.Location(c0)})
	}
	// [UBL-CR-222] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:MarkCare)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2176 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2176, 4) }), func(n2177 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2177, 6) }), func(n2178 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2178, 158) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-222", Flag: "warning", Message: "[UBL-CR-222]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress MarkCare", Location: d.Location(c0)})
	}
	// [UBL-CR-223] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:PlotIdentification)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2179 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2179, 4) }), func(n2180 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2180, 6) }), func(n2181 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2181, 159) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-223", Flag: "warning", Message: "[UBL-CR-223]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress PlotIdentification", Location: d.Location(c0)})
	}
	// [UBL-CR-224] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:CitySubdivisionName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2182 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2182, 4) }), func(n2183 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2183, 6) }), func(n2184 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2184, 160) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-224", Flag: "warning", Message: "[UBL-CR-224]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress CitySubdivisionName", Location: d.Location(c0)})
	}
	// [UBL-CR-225] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:CountrySubentityCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2185 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2185, 4) }), func(n2186 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2186, 6) }), func(n2187 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2187, 161) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-225", Flag: "warning", Message: "[UBL-CR-225]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress CountrySubentityCode", Location: d.Location(c0)})
	}
	// [UBL-CR-226] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:Region)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2188 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2188, 4) }), func(n2189 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2189, 6) }), func(n2190 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2190, 162) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-226", Flag: "warning", Message: "[UBL-CR-226]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress Region", Location: d.Location(c0)})
	}
	// [UBL-CR-227] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:District)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2191 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2191, 4) }), func(n2192 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2192, 6) }), func(n2193 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2193, 163) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-227", Flag: "warning", Message: "[UBL-CR-227]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress District", Location: d.Location(c0)})
	}
	// [UBL-CR-228] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cbc:TimezoneOffset)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2194 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2194, 4) }), func(n2195 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2195, 6) }), func(n2196 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2196, 164) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-228", Flag: "warning", Message: "[UBL-CR-228]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress TimezoneOffset", Location: d.Location(c0)})
	}
	// [UBL-CR-229] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:Country/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2197 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2197, 4) }), func(n2198 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2198, 6) }), func(n2199 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2199, 7) }), func(n2200 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2200, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-229", Flag: "warning", Message: "[UBL-CR-229]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress Country Name", Location: d.Location(c0)})
	}
	// [UBL-CR-230] not(cac:AccountingCustomerParty/cac:Party/cac:PostalAddress/cac:LocationCoordinate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2201 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2201, 4) }), func(n2202 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2202, 6) }), func(n2203 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2203, 165) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-230", Flag: "warning", Message: "[UBL-CR-230]-A UBL invoice should not include the AccountingCustomerParty Party PostalAddress LocationCoordinate", Location: d.Location(c0)})
	}
	// [UBL-CR-231] not(cac:AccountingCustomerParty/cac:Party/cac:PhysicalLocation)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2204 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2204, 4) }), func(n2205 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2205, 166) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-231", Flag: "warning", Message: "[UBL-CR-231]-A UBL invoice should not include the AccountingCustomerParty Party PhysicalLocation", Location: d.Location(c0)})
	}
	// [UBL-CR-232] not(cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cbc:RegistrationName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2206 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2206, 4) }), func(n2207 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2207, 49) }), func(n2208 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2208, 43) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-232", Flag: "warning", Message: "[UBL-CR-232]-A UBL invoice should not include the AccountingCustomerParty Party PartyTaxScheme RegistrationName", Location: d.Location(c0)})
	}
	// [UBL-CR-233] not(cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cbc:TaxLevelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2209 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2209, 4) }), func(n2210 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2210, 49) }), func(n2211 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2211, 167) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-233", Flag: "warning", Message: "[UBL-CR-233]-A UBL invoice should not include the AccountingCustomerParty Party PartyTaxScheme TaxLevelCode", Location: d.Location(c0)})
	}
	// [UBL-CR-234] not(cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cbc:ExemptionReasonCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2212 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2212, 4) }), func(n2213 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2213, 49) }), func(n2214 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2214, 168) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-234", Flag: "warning", Message: "[UBL-CR-234]-A UBL invoice should not include the AccountingCustomerParty Party PartyTaxScheme ExemptionReasonCode", Location: d.Location(c0)})
	}
	// [UBL-CR-235] not(cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cbc:ExemptionReason)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2215 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2215, 4) }), func(n2216 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2216, 49) }), func(n2217 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2217, 169) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-235", Flag: "warning", Message: "[UBL-CR-235]-A UBL invoice should not include the AccountingCustomerParty Party PartyTaxScheme ExemptionReason", Location: d.Location(c0)})
	}
	// [UBL-CR-236] not(cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cac:RegistrationAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2218 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2218, 4) }), func(n2219 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2219, 49) }), func(n2220 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2220, 170) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-236", Flag: "warning", Message: "[UBL-CR-236]-A UBL invoice should not include the AccountingCustomerParty Party PartyTaxScheme RegistrationAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-237] not(cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2221 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2221, 4) }), func(n2222 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2222, 49) }), func(n2223 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2223, 21) }), func(n2224 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2224, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-237", Flag: "warning", Message: "[UBL-CR-237]-A UBL invoice should not include the AccountingCustomerParty Party PartyTaxScheme TaxScheme Name", Location: d.Location(c0)})
	}
	// [UBL-CR-238] not(cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme/cbc:TaxTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2225 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2225, 4) }), func(n2226 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2226, 49) }), func(n2227 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2227, 21) }), func(n2228 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2228, 171) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-238", Flag: "warning", Message: "[UBL-CR-238]-A UBL invoice should not include the AccountingCustomerParty Party PartyTaxScheme TaxScheme TaxTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-239] not(cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme/cbc:CurrencyCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2229 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2229, 4) }), func(n2230 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2230, 49) }), func(n2231 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2231, 21) }), func(n2232 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2232, 172) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-239", Flag: "warning", Message: "[UBL-CR-239]-A UBL invoice should not include the AccountingCustomerParty Party PartyTaxScheme TaxScheme CurrencyCode", Location: d.Location(c0)})
	}
	// [UBL-CR-240] not(cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme/cac:TaxScheme/cac:JurisdictionRegionAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2233 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2233, 4) }), func(n2234 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2234, 49) }), func(n2235 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2235, 21) }), func(n2236 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2236, 173) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-240", Flag: "warning", Message: "[UBL-CR-240]-A UBL invoice should not include the AccountingCustomerParty Party PartyTaxScheme TaxScheme JurisdictionRegionAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-241] not(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:RegistrationDate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2237 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2237, 4) }), func(n2238 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2238, 42) }), func(n2239 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2239, 174) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-241", Flag: "warning", Message: "[UBL-CR-241]-A UBL invoice should not include the AccountingCustomerParty Party PartyLegalEntity RegistrationDate", Location: d.Location(c0)})
	}
	// [UBL-CR-242] not(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:RegistrationExpirationDate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2240 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2240, 4) }), func(n2241 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2241, 42) }), func(n2242 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2242, 175) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-242", Flag: "warning", Message: "[UBL-CR-242]-A UBL invoice should not include the AccountingCustomerParty Party PartyLegalEntity RegistrationExpirationDate", Location: d.Location(c0)})
	}
	// [UBL-CR-243] not(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyLegalFormCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2243 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2243, 4) }), func(n2244 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2244, 42) }), func(n2245 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2245, 176) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-243", Flag: "warning", Message: "[UBL-CR-243]-A UBL invoice should not include the AccountingCustomerParty Party PartyLegalEntity CompanyLegalFormCode", Location: d.Location(c0)})
	}
	// [UBL-CR-244] not(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyLegalForm)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2246 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2246, 4) }), func(n2247 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2247, 42) }), func(n2248 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2248, 196) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-244", Flag: "warning", Message: "[UBL-CR-244]-A UBL invoice should not include the AccountingCustomerParty Party PartyLegalEntity CompanyLegalForm", Location: d.Location(c0)})
	}
	// [UBL-CR-245] not(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:SoleProprietorshipIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2249 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2249, 4) }), func(n2250 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2250, 42) }), func(n2251 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2251, 177) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-245", Flag: "warning", Message: "[UBL-CR-245]-A UBL invoice should not include the AccountingCustomerParty Party PartyLegalEntity SoleProprietorshipIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-246] not(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyLiquidationStatusCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2252 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2252, 4) }), func(n2253 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2253, 42) }), func(n2254 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2254, 178) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-246", Flag: "warning", Message: "[UBL-CR-246]-A UBL invoice should not include the AccountingCustomerParty Party PartyLegalEntity CompanyLiquidationStatusCode", Location: d.Location(c0)})
	}
	// [UBL-CR-247] not(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:CorporateStockAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2255 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2255, 4) }), func(n2256 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2256, 42) }), func(n2257 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2257, 179) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-247", Flag: "warning", Message: "[UBL-CR-247]-A UBL invoice should not include the AccountingCustomerParty Party PartyLegalEntity CorporateStockAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-248] not(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:FullyPaidSharesIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2258 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2258, 4) }), func(n2259 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2259, 42) }), func(n2260 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2260, 180) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-248", Flag: "warning", Message: "[UBL-CR-248]-A UBL invoice should not include the AccountingCustomerParty Party PartyLegalEntity FullyPaidSharesIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-249] not(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cac:RegistrationAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2261 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2261, 4) }), func(n2262 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2262, 42) }), func(n2263 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2263, 170) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-249", Flag: "warning", Message: "[UBL-CR-249]-A UBL invoice should not include the AccountingCustomerParty Party PartyLegalEntity RegistrationAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-250] not(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cac:CorporateRegistrationScheme)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2264 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2264, 4) }), func(n2265 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2265, 42) }), func(n2266 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2266, 181) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-250", Flag: "warning", Message: "[UBL-CR-250]-A UBL invoice should not include the AccountingCustomerParty Party PartyLegalEntity CorporateRegistrationScheme", Location: d.Location(c0)})
	}
	// [UBL-CR-251] not(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cac:HeadOfficeParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2267 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2267, 4) }), func(n2268 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2268, 42) }), func(n2269 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2269, 182) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-251", Flag: "warning", Message: "[UBL-CR-251]-A UBL invoice should not include the AccountingCustomerParty Party PartyLegalEntity HeadOfficeParty", Location: d.Location(c0)})
	}
	// [UBL-CR-252] not(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cac:ShareholderParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2270 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2270, 4) }), func(n2271 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2271, 42) }), func(n2272 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2272, 183) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-252", Flag: "warning", Message: "[UBL-CR-252]-A UBL invoice should not include the AccountingCustomerParty Party PartyLegalEntity ShareholderParty", Location: d.Location(c0)})
	}
	// [UBL-CR-253] not(cac:AccountingCustomerParty/cac:Party/cac:Contact/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2273 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2273, 4) }), func(n2274 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2274, 184) }), func(n2275 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2275, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-253", Flag: "warning", Message: "[UBL-CR-253]-A UBL invoice should not include the AccountingCustomerParty Party Contact ID", Location: d.Location(c0)})
	}
	// [UBL-CR-254] not(cac:AccountingCustomerParty/cac:Party/cac:Contact/cbc:Telefax)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2276 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2276, 4) }), func(n2277 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2277, 184) }), func(n2278 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2278, 185) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-254", Flag: "warning", Message: "[UBL-CR-254]-A UBL invoice should not include the AccountingCustomerParty Party Contact Telefax", Location: d.Location(c0)})
	}
	// [UBL-CR-255] not(cac:AccountingCustomerParty/cac:Party/cac:Contact/cbc:Note)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2279 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2279, 4) }), func(n2280 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2280, 184) }), func(n2281 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2281, 69) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-255", Flag: "warning", Message: "[UBL-CR-255]-A UBL invoice should not include the AccountingCustomerParty Party Contact Note", Location: d.Location(c0)})
	}
	// [UBL-CR-256] not(cac:AccountingCustomerParty/cac:Party/cac:Contact/cac:OtherCommunication)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2282 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2282, 4) }), func(n2283 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2283, 184) }), func(n2284 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2284, 186) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-256", Flag: "warning", Message: "[UBL-CR-256]-A UBL invoice should not include the AccountingCustomerParty Party Contact OtherCommunication", Location: d.Location(c0)})
	}
	// [UBL-CR-257] not(cac:AccountingCustomerParty/cac:Party/cac:Person)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2285 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2285, 4) }), func(n2286 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2286, 187) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-257", Flag: "warning", Message: "[UBL-CR-257]-A UBL invoice should not include the AccountingCustomerParty Party Person", Location: d.Location(c0)})
	}
	// [UBL-CR-258] not(cac:AccountingCustomerParty/cac:Party/cac:AgentParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2287 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2287, 4) }), func(n2288 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2288, 188) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-258", Flag: "warning", Message: "[UBL-CR-258]-A UBL invoice should not include the AccountingCustomerParty Party AgentParty", Location: d.Location(c0)})
	}
	// [UBL-CR-259] not(cac:AccountingCustomerParty/cac:Party/cac:ServiceProviderParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2289 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2289, 4) }), func(n2290 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2290, 189) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-259", Flag: "warning", Message: "[UBL-CR-259]-A UBL invoice should not include the AccountingCustomerParty Party ServiceProviderParty", Location: d.Location(c0)})
	}
	// [UBL-CR-260] not(cac:AccountingCustomerParty/cac:Party/cac:PowerOfAttorney)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2291 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2291, 4) }), func(n2292 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2292, 190) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-260", Flag: "warning", Message: "[UBL-CR-260]-A UBL invoice should not include the AccountingCustomerParty Party PowerOfAttorney", Location: d.Location(c0)})
	}
	// [UBL-CR-261] not(cac:AccountingCustomerParty/cac:Party/cac:FinancialAccount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n2293 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2293, 4) }), func(n2294 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2294, 191) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-261", Flag: "warning", Message: "[UBL-CR-261]-A UBL invoice should not include the AccountingCustomerParty Party FinancialAccount", Location: d.Location(c0)})
	}
	// [UBL-CR-262] not(cac:AccountingCustomerParty/cac:DeliveryContact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 5), func(n2295 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2295, 197) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-262", Flag: "warning", Message: "[UBL-CR-262]-A UBL invoice should not include the AccountingCustomerParty DeliveryContact", Location: d.Location(c0)})
	}
	// [UBL-CR-263] not(cac:AccountingCustomerParty/cac:AccountingContact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 5), func(n2296 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2296, 193) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-263", Flag: "warning", Message: "[UBL-CR-263]-A UBL invoice should not include the AccountingCustomerParty AccountingContact", Location: d.Location(c0)})
	}
	// [UBL-CR-264] not(cac:AccountingCustomerParty/cac:BuyerContact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 5), func(n2297 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2297, 198) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-264", Flag: "warning", Message: "[UBL-CR-264]-A UBL invoice should not include the AccountingCustomerParty BuyerContact", Location: d.Location(c0)})
	}
	// [UBL-CR-265] not(cac:PayeeParty/cbc:MarkCareIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2298 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2298, 141) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-265", Flag: "warning", Message: "[UBL-CR-265]-A UBL invoice should not include the PayeeParty MarkCareIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-266] not(cac:PayeeParty/cbc:MarkAttentionIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2299 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2299, 142) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-266", Flag: "warning", Message: "[UBL-CR-266]-A UBL invoice should not include the PayeeParty MarkAttentionIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-267] not(cac:PayeeParty/cbc:WebsiteURI)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2300 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2300, 143) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-267", Flag: "warning", Message: "[UBL-CR-267]-A UBL invoice should not include the PayeeParty WebsiteURI", Location: d.Location(c0)})
	}
	// [UBL-CR-268] not(cac:PayeeParty/cbc:LogoReferenceID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2301 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2301, 144) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-268", Flag: "warning", Message: "[UBL-CR-268]-A UBL invoice should not include the PayeeParty LogoReferenceID", Location: d.Location(c0)})
	}
	// [UBL-CR-269] not(cac:PayeeParty/cbc:EndpointID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2302 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2302, 3) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-269", Flag: "warning", Message: "[UBL-CR-269]-A UBL invoice should not include the PayeeParty EndpointID", Location: d.Location(c0)})
	}
	// [UBL-CR-270] not(cac:PayeeParty/cbc:IndustryClassificationCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2303 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2303, 145) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-270", Flag: "warning", Message: "[UBL-CR-270]-A UBL invoice should not include the PayeeParty IndustryClassificationCode", Location: d.Location(c0)})
	}
	// [UBL-CR-271] not(cac:PayeeParty/cac:Language)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2304 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2304, 146) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-271", Flag: "warning", Message: "[UBL-CR-271]-A UBL invoice should not include the PayeeParty Language", Location: d.Location(c0)})
	}
	// [UBL-CR-272] not(cac:PayeeParty/cac:PostalAddress)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2305 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2305, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-272", Flag: "warning", Message: "[UBL-CR-272]-A UBL invoice should not include the PayeeParty PostalAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-273] not(cac:PayeeParty/cac:PhysicalLocation)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2306 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2306, 166) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-273", Flag: "warning", Message: "[UBL-CR-273]-A UBL invoice should not include the PayeeParty PhysicalLocation", Location: d.Location(c0)})
	}
	// [UBL-CR-274] not(cac:PayeeParty/cac:PartyTaxScheme)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2307 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2307, 49) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-274", Flag: "warning", Message: "[UBL-CR-274]-A UBL invoice should not include the PayeeParty PartyTaxScheme", Location: d.Location(c0)})
	}
	// [UBL-CR-275] not(cac:PayeeParty/cac:PartyLegalEntity/cbc:RegistrationName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2308 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2308, 42) }), func(n2309 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2309, 43) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-275", Flag: "warning", Message: "[UBL-CR-275]-A UBL invoice should not include the PayeeParty PartyLegalEntity RegistrationName", Location: d.Location(c0)})
	}
	// [UBL-CR-276] not(cac:PayeeParty/cac:PartyLegalEntity/cbc:RegistrationDate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2310 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2310, 42) }), func(n2311 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2311, 174) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-276", Flag: "warning", Message: "[UBL-CR-276]-A UBL invoice should not include the PayeeParty PartyLegalEntity RegistrationDate", Location: d.Location(c0)})
	}
	// [UBL-CR-277] not(cac:PayeeParty/cac:PartyLegalEntity/cbc:RegistrationExpirationDate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2312 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2312, 42) }), func(n2313 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2313, 175) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-277", Flag: "warning", Message: "[UBL-CR-277]-A UBL invoice should not include the PayeeParty PartyLegalEntity RegistrationExpirationDate", Location: d.Location(c0)})
	}
	// [UBL-CR-278] not(cac:PayeeParty/cac:PartyLegalEntity/cbc:CompanyLegalFormCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2314 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2314, 42) }), func(n2315 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2315, 176) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-278", Flag: "warning", Message: "[UBL-CR-278]-A UBL invoice should not include the PayeeParty PartyLegalEntity CompanyLegalFormCode", Location: d.Location(c0)})
	}
	// [UBL-CR-279] not(cac:PayeeParty/cac:PartyLegalEntity/cbc:CompanyLegalForm)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2316 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2316, 42) }), func(n2317 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2317, 196) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-279", Flag: "warning", Message: "[UBL-CR-279]-A UBL invoice should not include the PayeeParty PartyLegalEntity CompanyLegalForm", Location: d.Location(c0)})
	}
	// [UBL-CR-280] not(cac:PayeeParty/cac:PartyLegalEntity/cbc:SoleProprietorshipIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2318 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2318, 42) }), func(n2319 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2319, 177) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-280", Flag: "warning", Message: "[UBL-CR-280]-A UBL invoice should not include the PayeeParty PartyLegalEntity SoleProprietorshipIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-281] not(cac:PayeeParty/cac:PartyLegalEntity/cbc:CompanyLiquidationStatusCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2320 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2320, 42) }), func(n2321 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2321, 178) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-281", Flag: "warning", Message: "[UBL-CR-281]-A UBL invoice should not include the PayeeParty PartyLegalEntity CompanyLiquidationStatusCode", Location: d.Location(c0)})
	}
	// [UBL-CR-282] not(cac:PayeeParty/cac:PartyLegalEntity/cbc:CorporateStockAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2322 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2322, 42) }), func(n2323 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2323, 179) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-282", Flag: "warning", Message: "[UBL-CR-282]-A UBL invoice should not include the PayeeParty PartyLegalEntity CorporateStockAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-283] not(cac:PayeeParty/cac:PartyLegalEntity/cbc:FullyPaidSharesIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2324 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2324, 42) }), func(n2325 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2325, 180) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-283", Flag: "warning", Message: "[UBL-CR-283]-A UBL invoice should not include the PayeeParty PartyLegalEntity FullyPaidSharesIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-284] not(cac:PayeeParty/cac:PartyLegalEntity/cac:RegistrationAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2326 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2326, 42) }), func(n2327 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2327, 170) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-284", Flag: "warning", Message: "[UBL-CR-284]-A UBL invoice should not include the PayeeParty PartyLegalEntity RegistrationAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-285] not(cac:PayeeParty/cac:PartyLegalEntity/cac:CorporateRegistrationScheme)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2328 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2328, 42) }), func(n2329 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2329, 181) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-285", Flag: "warning", Message: "[UBL-CR-285]-A UBL invoice should not include the PayeeParty PartyLegalEntity CorporateRegistrationScheme", Location: d.Location(c0)})
	}
	// [UBL-CR-286] not(cac:PayeeParty/cac:PartyLegalEntity/cac:HeadOfficeParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2330 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2330, 42) }), func(n2331 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2331, 182) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-286", Flag: "warning", Message: "[UBL-CR-286]-A UBL invoice should not include the PayeeParty PartyLegalEntity HeadOfficeParty", Location: d.Location(c0)})
	}
	// [UBL-CR-287] not(cac:PayeeParty/cac:PartyLegalEntity/cac:ShareholderParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 70), func(n2332 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2332, 42) }), func(n2333 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2333, 183) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-287", Flag: "warning", Message: "[UBL-CR-287]-A UBL invoice should not include the PayeeParty PartyLegalEntity ShareholderParty", Location: d.Location(c0)})
	}
	// [UBL-CR-288] not(cac:PayeeParty/cac:Contact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2334 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2334, 184) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-288", Flag: "warning", Message: "[UBL-CR-288]-A UBL invoice should not include the PayeeParty Contact", Location: d.Location(c0)})
	}
	// [UBL-CR-289] not(cac:PayeeParty/cac:Person)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2335 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2335, 187) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-289", Flag: "warning", Message: "[UBL-CR-289]-A UBL invoice should not include the PayeeParty Person", Location: d.Location(c0)})
	}
	// [UBL-CR-290] not(cac:PayeeParty/cac:AgentParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2336 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2336, 188) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-290", Flag: "warning", Message: "[UBL-CR-290]-A UBL invoice should not include the PayeeParty AgentParty", Location: d.Location(c0)})
	}
	// [UBL-CR-291] not(cac:PayeeParty/cac:ServiceProviderParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2337 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2337, 189) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-291", Flag: "warning", Message: "[UBL-CR-291]-A UBL invoice should not include the PayeeParty ServiceProviderParty", Location: d.Location(c0)})
	}
	// [UBL-CR-292] not(cac:PayeeParty/cac:PowerOfAttorney)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2338 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2338, 190) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-292", Flag: "warning", Message: "[UBL-CR-292]-A UBL invoice should not include the PayeeParty PowerOfAttorney", Location: d.Location(c0)})
	}
	// [UBL-CR-293] not(cac:PayeeParty/cac:FinancialAccount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 70), func(n2339 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2339, 191) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-293", Flag: "warning", Message: "[UBL-CR-293]-A UBL invoice should not include the PayeeParty FinancialAccount", Location: d.Location(c0)})
	}
	// [UBL-CR-294] not(cac:BuyerCustomerParty)
	if !(!rt.Exists(ix.Children(c0, 199))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-294", Flag: "warning", Message: "[UBL-CR-294]-A UBL invoice should not include the BuyerCustomerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-295] not(cac:SellerSupplierParty)
	if !(!rt.Exists(ix.Children(c0, 200))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-295", Flag: "warning", Message: "[UBL-CR-295]-A UBL invoice should not include the SellerSupplierParty", Location: d.Location(c0)})
	}
	// [UBL-CR-296] not(cac:TaxRepresentativeParty/cbc:MarkCareIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2340 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2340, 141) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-296", Flag: "warning", Message: "[UBL-CR-296]-A UBL invoice should not include the TaxRepresentativeParty MarkCareIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-297] not(cac:TaxRepresentativeParty/cbc:MarkAttentionIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2341 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2341, 142) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-297", Flag: "warning", Message: "[UBL-CR-297]-A UBL invoice should not include the TaxRepresentativeParty MarkAttentionIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-298] not(cac:TaxRepresentativeParty/cbc:WebsiteURI)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2342 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2342, 143) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-298", Flag: "warning", Message: "[UBL-CR-298]-A UBL invoice should not include the TaxRepresentativeParty WebsiteURI", Location: d.Location(c0)})
	}
	// [UBL-CR-299] not(cac:TaxRepresentativeParty/cbc:LogoReferenceID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2343 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2343, 144) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-299", Flag: "warning", Message: "[UBL-CR-299]-A UBL invoice should not include the TaxRepresentativeParty LogoReferenceID", Location: d.Location(c0)})
	}
	// [UBL-CR-300] not(cac:TaxRepresentativeParty/cbc:EndpointID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2344 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2344, 3) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-300", Flag: "warning", Message: "[UBL-CR-300]-A UBL invoice should not include the TaxRepresentativeParty EndpointID", Location: d.Location(c0)})
	}
	// [UBL-CR-301] not(cac:TaxRepresentativeParty/cbc:IndustryClassificationCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2345 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2345, 145) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-301", Flag: "warning", Message: "[UBL-CR-301]-A UBL invoice should not include the TaxRepresentativeParty IndustryClassificationCode", Location: d.Location(c0)})
	}
	// [UBL-CR-302] not(cac:TaxRepresentativeParty/cac:PartyIdentification)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2346 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2346, 72) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-302", Flag: "warning", Message: "[UBL-CR-302]-A UBL invoice should not include the TaxRepresentativeParty PartyIdentification", Location: d.Location(c0)})
	}
	// [UBL-CR-303] not(cac:TaxRepresentativeParty/cac:Language)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2347 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2347, 146) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-303", Flag: "warning", Message: "[UBL-CR-303]-A UBL invoice should not include the TaxRepresentativeParty Language", Location: d.Location(c0)})
	}
	// [UBL-CR-304] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2348 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2348, 6) }), func(n2349 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2349, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-304", Flag: "warning", Message: "[UBL-CR-304]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress ID", Location: d.Location(c0)})
	}
	// [UBL-CR-305] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:AddressTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2350 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2350, 6) }), func(n2351 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2351, 147) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-305", Flag: "warning", Message: "[UBL-CR-305]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress AddressTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-306] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:AddressFormatCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2352 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2352, 6) }), func(n2353 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2353, 148) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-306", Flag: "warning", Message: "[UBL-CR-306]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress AddressFormatCode", Location: d.Location(c0)})
	}
	// [UBL-CR-307] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:Postbox)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2354 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2354, 6) }), func(n2355 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2355, 149) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-307", Flag: "warning", Message: "[UBL-CR-307]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress Postbox", Location: d.Location(c0)})
	}
	// [UBL-CR-308] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:Floor)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2356 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2356, 6) }), func(n2357 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2357, 150) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-308", Flag: "warning", Message: "[UBL-CR-308]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress Floor", Location: d.Location(c0)})
	}
	// [UBL-CR-309] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:Room)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2358 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2358, 6) }), func(n2359 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2359, 151) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-309", Flag: "warning", Message: "[UBL-CR-309]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress Room", Location: d.Location(c0)})
	}
	// [UBL-CR-310] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:BlockName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2360 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2360, 6) }), func(n2361 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2361, 152) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-310", Flag: "warning", Message: "[UBL-CR-310]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress BlockName", Location: d.Location(c0)})
	}
	// [UBL-CR-311] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:BuildingName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2362 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2362, 6) }), func(n2363 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2363, 153) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-311", Flag: "warning", Message: "[UBL-CR-311]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress BuildingName", Location: d.Location(c0)})
	}
	// [UBL-CR-312] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:BuildingNumber)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2364 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2364, 6) }), func(n2365 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2365, 154) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-312", Flag: "warning", Message: "[UBL-CR-312]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress BuildingNumber", Location: d.Location(c0)})
	}
	// [UBL-CR-313] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:InhouseMail)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2366 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2366, 6) }), func(n2367 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2367, 155) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-313", Flag: "warning", Message: "[UBL-CR-313]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress InhouseMail", Location: d.Location(c0)})
	}
	// [UBL-CR-314] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:Department)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2368 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2368, 6) }), func(n2369 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2369, 156) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-314", Flag: "warning", Message: "[UBL-CR-314]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress Department", Location: d.Location(c0)})
	}
	// [UBL-CR-315] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:MarkAttention)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2370 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2370, 6) }), func(n2371 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2371, 157) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-315", Flag: "warning", Message: "[UBL-CR-315]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress MarkAttention", Location: d.Location(c0)})
	}
	// [UBL-CR-316] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:MarkCare)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2372 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2372, 6) }), func(n2373 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2373, 158) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-316", Flag: "warning", Message: "[UBL-CR-316]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress MarkCare", Location: d.Location(c0)})
	}
	// [UBL-CR-317] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:PlotIdentification)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2374 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2374, 6) }), func(n2375 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2375, 159) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-317", Flag: "warning", Message: "[UBL-CR-317]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress PlotIdentification", Location: d.Location(c0)})
	}
	// [UBL-CR-318] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:CitySubdivisionName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2376 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2376, 6) }), func(n2377 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2377, 160) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-318", Flag: "warning", Message: "[UBL-CR-318]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress CitySubdivisionName", Location: d.Location(c0)})
	}
	// [UBL-CR-319] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:CountrySubentityCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2378 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2378, 6) }), func(n2379 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2379, 161) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-319", Flag: "warning", Message: "[UBL-CR-319]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress CountrySubentityCode", Location: d.Location(c0)})
	}
	// [UBL-CR-320] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:Region)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2380 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2380, 6) }), func(n2381 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2381, 162) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-320", Flag: "warning", Message: "[UBL-CR-320]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress Region", Location: d.Location(c0)})
	}
	// [UBL-CR-321] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:District)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2382 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2382, 6) }), func(n2383 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2383, 163) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-321", Flag: "warning", Message: "[UBL-CR-321]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress District", Location: d.Location(c0)})
	}
	// [UBL-CR-322] not(cac:TaxRepresentativeParty/cac:PostalAddress/cbc:TimezoneOffset)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2384 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2384, 6) }), func(n2385 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2385, 164) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-322", Flag: "warning", Message: "[UBL-CR-322]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress TimezoneOffset", Location: d.Location(c0)})
	}
	// [UBL-CR-323] not(cac:TaxRepresentativeParty/cac:PostalAddress/cac:Country/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2386 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2386, 6) }), func(n2387 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2387, 7) }), func(n2388 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2388, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-323", Flag: "warning", Message: "[UBL-CR-323]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress Country Name", Location: d.Location(c0)})
	}
	// [UBL-CR-324] not(cac:TaxRepresentativeParty/cac:PostalAddress/cac:LocationCoordinate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2389 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2389, 6) }), func(n2390 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2390, 165) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-324", Flag: "warning", Message: "[UBL-CR-324]-A UBL invoice should not include the TaxRepresentativeParty PostalAddress LocationCoordinate", Location: d.Location(c0)})
	}
	// [UBL-CR-325] not(cac:TaxRepresentativeParty/cac:PhysicalLocation)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2391 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2391, 166) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-325", Flag: "warning", Message: "[UBL-CR-325]-A UBL invoice should not include the TaxRepresentativeParty PhysicalLocation", Location: d.Location(c0)})
	}
	// [UBL-CR-326] not(cac:TaxRepresentativeParty/cac:PartyTaxScheme/cbc:RegistrationName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2392 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2392, 49) }), func(n2393 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2393, 43) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-326", Flag: "warning", Message: "[UBL-CR-326]-A UBL invoice should not include the TaxRepresentativeParty PartyTaxScheme RegistrationName", Location: d.Location(c0)})
	}
	// [UBL-CR-327] not(cac:TaxRepresentativeParty/cac:PartyTaxScheme/cbc:TaxLevelCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2394 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2394, 49) }), func(n2395 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2395, 167) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-327", Flag: "warning", Message: "[UBL-CR-327]-A UBL invoice should not include the TaxRepresentativeParty PartyTaxScheme TaxLevelCode", Location: d.Location(c0)})
	}
	// [UBL-CR-328] not(cac:TaxRepresentativeParty/cac:PartyTaxScheme/cbc:ExemptionReasonCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2396 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2396, 49) }), func(n2397 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2397, 168) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-328", Flag: "warning", Message: "[UBL-CR-328]-A UBL invoice should not include the TaxRepresentativeParty PartyTaxScheme ExemptionReasonCode", Location: d.Location(c0)})
	}
	// [UBL-CR-329] not(cac:TaxRepresentativeParty/cac:PartyTaxScheme/cbc:ExemptionReason)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2398 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2398, 49) }), func(n2399 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2399, 169) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-329", Flag: "warning", Message: "[UBL-CR-329]-A UBL invoice should not include the TaxRepresentativeParty PartyTaxScheme ExemptionReason", Location: d.Location(c0)})
	}
	// [UBL-CR-330] not(cac:TaxRepresentativeParty/cac:PartyTaxScheme/cac:RegistrationAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2400 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2400, 49) }), func(n2401 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2401, 170) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-330", Flag: "warning", Message: "[UBL-CR-330]-A UBL invoice should not include the TaxRepresentativeParty PartyTaxScheme RegistrationAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-331] not(cac:TaxRepresentativeParty/cac:PartyTaxScheme/cac:TaxScheme/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2402 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2402, 49) }), func(n2403 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2403, 21) }), func(n2404 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2404, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-331", Flag: "warning", Message: "[UBL-CR-331]-A UBL invoice should not include the TaxRepresentativeParty PartyTaxScheme TaxScheme Name", Location: d.Location(c0)})
	}
	// [UBL-CR-332] not(cac:TaxRepresentativeParty/cac:PartyTaxScheme/cac:TaxScheme/cbc:TaxTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2405 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2405, 49) }), func(n2406 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2406, 21) }), func(n2407 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2407, 171) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-332", Flag: "warning", Message: "[UBL-CR-332]-A UBL invoice should not include the TaxRepresentativeParty PartyTaxScheme TaxScheme TaxTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-333] not(cac:TaxRepresentativeParty/cac:PartyTaxScheme/cac:TaxScheme/cbc:CurrencyCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2408 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2408, 49) }), func(n2409 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2409, 21) }), func(n2410 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2410, 172) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-333", Flag: "warning", Message: "[UBL-CR-333]-A UBL invoice should not include the TaxRepresentativeParty PartyTaxScheme TaxScheme CurrencyCode", Location: d.Location(c0)})
	}
	// [UBL-CR-334] not(cac:TaxRepresentativeParty/cac:PartyTaxScheme/cac:TaxScheme/cac:JurisdictionRegionAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 51), func(n2411 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2411, 49) }), func(n2412 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2412, 21) }), func(n2413 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2413, 173) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-334", Flag: "warning", Message: "[UBL-CR-334]-A UBL invoice should not include the TaxRepresentativeParty PartyTaxScheme TaxScheme JurisdictionRegionAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-335] not(cac:TaxRepresentativeParty/cac:PartyLegalEntity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2414 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2414, 42) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-335", Flag: "warning", Message: "[UBL-CR-335]-A UBL invoice should not include the TaxRepresentativeParty PartyLegalEntity", Location: d.Location(c0)})
	}
	// [UBL-CR-336] not(cac:TaxRepresentativeParty/cac:Contact)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2415 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2415, 184) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-336", Flag: "warning", Message: "[UBL-CR-336]-A UBL invoice should not include the TaxRepresentativeParty Contact", Location: d.Location(c0)})
	}
	// [UBL-CR-337] not(cac:TaxRepresentativeParty/cac:Person)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2416 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2416, 187) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-337", Flag: "warning", Message: "[UBL-CR-337]-A UBL invoice should not include the TaxRepresentativeParty Person", Location: d.Location(c0)})
	}
	// [UBL-CR-338] not(cac:TaxRepresentativeParty/cac:AgentParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2417 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2417, 188) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-338", Flag: "warning", Message: "[UBL-CR-338]-A UBL invoice should not include the TaxRepresentativeParty AgentParty", Location: d.Location(c0)})
	}
	// [UBL-CR-339] not(cac:TaxRepresentativeParty/cac:ServiceProviderParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2418 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2418, 189) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-339", Flag: "warning", Message: "[UBL-CR-339]-A UBL invoice should not include the TaxRepresentativeParty ServiceProviderParty", Location: d.Location(c0)})
	}
	// [UBL-CR-340] not(cac:TaxRepresentativeParty/cac:PowerOfAttorney)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2419 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2419, 190) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-340", Flag: "warning", Message: "[UBL-CR-340]-A UBL invoice should not include the TaxRepresentativeParty PowerOfAttorney", Location: d.Location(c0)})
	}
	// [UBL-CR-341] not(cac:TaxRepresentativeParty/cac:FinancialAccount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 51), func(n2420 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2420, 191) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-341", Flag: "warning", Message: "[UBL-CR-341]-A UBL invoice should not include the TaxRepresentativeParty FinancialAccount", Location: d.Location(c0)})
	}
	// [UBL-CR-342] not(cac:Delivery/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2421 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2421, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-342", Flag: "warning", Message: "[UBL-CR-342]-A UBL invoice should not include the Delivery ID", Location: d.Location(c0)})
	}
	// [UBL-CR-343] not(cac:Delivery/cbc:Quantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2422 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2422, 201) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-343", Flag: "warning", Message: "[UBL-CR-343]-A UBL invoice should not include the Delivery Quantity", Location: d.Location(c0)})
	}
	// [UBL-CR-344] not(cac:Delivery/cbc:MinimumQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2423 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2423, 202) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-344", Flag: "warning", Message: "[UBL-CR-344]-A UBL invoice should not include the Delivery MinimumQuantity", Location: d.Location(c0)})
	}
	// [UBL-CR-345] not(cac:Delivery/cbc:MaximumQuantity)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2424 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2424, 203) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-345", Flag: "warning", Message: "[UBL-CR-345]-A UBL invoice should not include the Delivery MaximumQuantity", Location: d.Location(c0)})
	}
	// [UBL-CR-346] not(cac:Delivery/cbc:ActualDeliveryTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2425 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2425, 204) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-346", Flag: "warning", Message: "[UBL-CR-346]-A UBL invoice should not include the Delivery ActualDeliveryTime", Location: d.Location(c0)})
	}
	// [UBL-CR-347] not(cac:Delivery/cbc:LatestDeliveryDate)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2426 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2426, 205) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-347", Flag: "warning", Message: "[UBL-CR-347]-A UBL invoice should not include the Delivery LatestDeliveryDate", Location: d.Location(c0)})
	}
	// [UBL-CR-348] not(cac:Delivery/cbc:LatestDeliveryTime)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2427 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2427, 206) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-348", Flag: "warning", Message: "[UBL-CR-348]-A UBL invoice should not include the Delivery LatestDeliveryTime", Location: d.Location(c0)})
	}
	// [UBL-CR-349] not(cac:Delivery/cbc:ReleaseID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2428 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2428, 207) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-349", Flag: "warning", Message: "[UBL-CR-349]-A UBL invoice should not include the Delivery ReleaseID", Location: d.Location(c0)})
	}
	// [UBL-CR-350] not(cac:Delivery/cbc:TrackingID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2429 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2429, 208) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-350", Flag: "warning", Message: "[UBL-CR-350]-A UBL invoice should not include the Delivery TrackingID", Location: d.Location(c0)})
	}
	// [UBL-CR-351] not(cac:Delivery/cac:DeliveryLocation/cbc:Description)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2430 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2430, 13) }), func(n2431 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2431, 99) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-351", Flag: "warning", Message: "[UBL-CR-351]-A UBL invoice should not include the Delivery DeliveryLocation Description", Location: d.Location(c0)})
	}
	// [UBL-CR-352] not(cac:Delivery/cac:DeliveryLocation/cbc:Conditions)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2432 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2432, 13) }), func(n2433 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2433, 209) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-352", Flag: "warning", Message: "[UBL-CR-352]-A UBL invoice should not include the Delivery DeliveryLocation Conditions", Location: d.Location(c0)})
	}
	// [UBL-CR-353] not(cac:Delivery/cac:DeliveryLocation/cbc:CountrySubentity)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2434 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2434, 13) }), func(n2435 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2435, 210) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-353", Flag: "warning", Message: "[UBL-CR-353]-A UBL invoice should not include the Delivery DeliveryLocation CountrySubentity", Location: d.Location(c0)})
	}
	// [UBL-CR-354] not(cac:Delivery/cac:DeliveryLocation/cbc:CountrySubentityCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2436 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2436, 13) }), func(n2437 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2437, 161) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-354", Flag: "warning", Message: "[UBL-CR-354]-A UBL invoice should not include the Delivery DeliveryLocation CountrySubentityCode", Location: d.Location(c0)})
	}
	// [UBL-CR-355] not(cac:Delivery/cac:DeliveryLocation/cbc:LocationTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2438 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2438, 13) }), func(n2439 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2439, 211) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-355", Flag: "warning", Message: "[UBL-CR-355]-A UBL invoice should not include the Delivery DeliveryLocation LocationTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-356] not(cac:Delivery/cac:DeliveryLocation/cbc:InformationURI)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2440 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2440, 13) }), func(n2441 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2441, 212) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-356", Flag: "warning", Message: "[UBL-CR-356]-A UBL invoice should not include the Delivery DeliveryLocation InformationURI", Location: d.Location(c0)})
	}
	// [UBL-CR-357] not(cac:Delivery/cac:DeliveryLocation/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2442 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2442, 13) }), func(n2443 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2443, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-357", Flag: "warning", Message: "[UBL-CR-357]-A UBL invoice should not include the Delivery DeliveryLocation Name", Location: d.Location(c0)})
	}
	// [UBL-CR-358] not(cac:Delivery/cac:DeliveryLocation/cac:ValidityPeriod)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2444 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2444, 13) }), func(n2445 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2445, 111) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-358", Flag: "warning", Message: "[UBL-CR-358]-A UBL invoice should not include the Delivery DeliveryLocation ValidityPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-359] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2446 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2446, 13) }), func(n2447 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2447, 12) }), func(n2448 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2448, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-359", Flag: "warning", Message: "[UBL-CR-359]-A UBL invoice should not include the Delivery DeliveryLocation Address ID", Location: d.Location(c0)})
	}
	// [UBL-CR-360] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:AddressTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2449 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2449, 13) }), func(n2450 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2450, 12) }), func(n2451 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2451, 147) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-360", Flag: "warning", Message: "[UBL-CR-360]-A UBL invoice should not include the Delivery DeliveryLocation Address AddressTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-361] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:AddressFormatCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2452 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2452, 13) }), func(n2453 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2453, 12) }), func(n2454 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2454, 148) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-361", Flag: "warning", Message: "[UBL-CR-361]-A UBL invoice should not include the Delivery DeliveryLocation Address AddressFormatCode", Location: d.Location(c0)})
	}
	// [UBL-CR-362] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:Postbox)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2455 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2455, 13) }), func(n2456 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2456, 12) }), func(n2457 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2457, 149) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-362", Flag: "warning", Message: "[UBL-CR-362]-A UBL invoice should not include the Delivery DeliveryLocation Address Postbox", Location: d.Location(c0)})
	}
	// [UBL-CR-363] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:Floor)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2458 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2458, 13) }), func(n2459 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2459, 12) }), func(n2460 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2460, 150) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-363", Flag: "warning", Message: "[UBL-CR-363]-A UBL invoice should not include the Delivery DeliveryLocation Address Floor", Location: d.Location(c0)})
	}
	// [UBL-CR-364] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:Room)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2461 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2461, 13) }), func(n2462 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2462, 12) }), func(n2463 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2463, 151) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-364", Flag: "warning", Message: "[UBL-CR-364]-A UBL invoice should not include the Delivery DeliveryLocation Address Room", Location: d.Location(c0)})
	}
	// [UBL-CR-365] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:BlockName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2464 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2464, 13) }), func(n2465 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2465, 12) }), func(n2466 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2466, 152) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-365", Flag: "warning", Message: "[UBL-CR-365]-A UBL invoice should not include the Delivery DeliveryLocation Address BlockName", Location: d.Location(c0)})
	}
	// [UBL-CR-366] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:BuildingName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2467 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2467, 13) }), func(n2468 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2468, 12) }), func(n2469 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2469, 153) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-366", Flag: "warning", Message: "[UBL-CR-366]-A UBL invoice should not include the Delivery DeliveryLocation Address BuildingName", Location: d.Location(c0)})
	}
	// [UBL-CR-367] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:BuildingNumber)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2470 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2470, 13) }), func(n2471 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2471, 12) }), func(n2472 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2472, 154) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-367", Flag: "warning", Message: "[UBL-CR-367]-A UBL invoice should not include the Delivery DeliveryLocation Address BuildingNumber", Location: d.Location(c0)})
	}
	// [UBL-CR-368] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:InhouseMail)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2473 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2473, 13) }), func(n2474 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2474, 12) }), func(n2475 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2475, 155) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-368", Flag: "warning", Message: "[UBL-CR-368]-A UBL invoice should not include the Delivery DeliveryLocation Address InhouseMail", Location: d.Location(c0)})
	}
	// [UBL-CR-369] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:Department)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2476 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2476, 13) }), func(n2477 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2477, 12) }), func(n2478 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2478, 156) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-369", Flag: "warning", Message: "[UBL-CR-369]-A UBL invoice should not include the Delivery DeliveryLocation Address Department", Location: d.Location(c0)})
	}
	// [UBL-CR-370] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:MarkAttention)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2479 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2479, 13) }), func(n2480 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2480, 12) }), func(n2481 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2481, 157) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-370", Flag: "warning", Message: "[UBL-CR-370]-A UBL invoice should not include the Delivery DeliveryLocation Address MarkAttention", Location: d.Location(c0)})
	}
	// [UBL-CR-371] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:MarkCare)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2482 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2482, 13) }), func(n2483 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2483, 12) }), func(n2484 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2484, 158) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-371", Flag: "warning", Message: "[UBL-CR-371]-A UBL invoice should not include the Delivery DeliveryLocation Address MarkCare", Location: d.Location(c0)})
	}
	// [UBL-CR-372] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:PlotIdentification)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2485 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2485, 13) }), func(n2486 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2486, 12) }), func(n2487 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2487, 159) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-372", Flag: "warning", Message: "[UBL-CR-372]-A UBL invoice should not include the Delivery DeliveryLocation Address PlotIdentification", Location: d.Location(c0)})
	}
	// [UBL-CR-373] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:CitySubdivisionName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2488 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2488, 13) }), func(n2489 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2489, 12) }), func(n2490 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2490, 160) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-373", Flag: "warning", Message: "[UBL-CR-373]-A UBL invoice should not include the Delivery DeliveryLocation Address CitySubdivisionName", Location: d.Location(c0)})
	}
	// [UBL-CR-374] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:CountrySubentityCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2491 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2491, 13) }), func(n2492 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2492, 12) }), func(n2493 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2493, 161) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-374", Flag: "warning", Message: "[UBL-CR-374]-A UBL invoice should not include the Delivery DeliveryLocation Address CountrySubentityCode", Location: d.Location(c0)})
	}
	// [UBL-CR-375] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:Region)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2494 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2494, 13) }), func(n2495 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2495, 12) }), func(n2496 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2496, 162) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-375", Flag: "warning", Message: "[UBL-CR-375]-A UBL invoice should not include the Delivery DeliveryLocation Address Region", Location: d.Location(c0)})
	}
	// [UBL-CR-376] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:District)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2497 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2497, 13) }), func(n2498 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2498, 12) }), func(n2499 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2499, 163) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-376", Flag: "warning", Message: "[UBL-CR-376]-A UBL invoice should not include the Delivery DeliveryLocation Address District", Location: d.Location(c0)})
	}
	// [UBL-CR-377] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cbc:TimezoneOffset)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2500 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2500, 13) }), func(n2501 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2501, 12) }), func(n2502 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2502, 164) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-377", Flag: "warning", Message: "[UBL-CR-377]-A UBL invoice should not include the Delivery DeliveryLocation Address TimezoneOffset", Location: d.Location(c0)})
	}
	// [UBL-CR-378] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cac:Country/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2503 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2503, 13) }), func(n2504 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2504, 12) }), func(n2505 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2505, 7) }), func(n2506 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2506, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-378", Flag: "warning", Message: "[UBL-CR-378]-A UBL invoice should not include the Delivery DeliveryLocation Address Country Name", Location: d.Location(c0)})
	}
	// [UBL-CR-379] not(cac:Delivery/cac:DeliveryLocation/cac:Address/cac:LocationCoordinate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2507 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2507, 13) }), func(n2508 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2508, 12) }), func(n2509 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2509, 165) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-379", Flag: "warning", Message: "[UBL-CR-379]-A UBL invoice should not include the Delivery DeliveryLocation Address LocationCoordinate", Location: d.Location(c0)})
	}
	// [UBL-CR-380] not(cac:Delivery/cac:DeliveryLocation/cac:SubsidiaryLocation)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2510 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2510, 13) }), func(n2511 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2511, 213) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-380", Flag: "warning", Message: "[UBL-CR-380]-A UBL invoice should not include the Delivery DeliveryLocation SubsidiaryLocation", Location: d.Location(c0)})
	}
	// [UBL-CR-381] not(cac:Delivery/cac:DeliveryLocation/cac:LocationCoordinate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2512 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2512, 13) }), func(n2513 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2513, 165) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-381", Flag: "warning", Message: "[UBL-CR-381]-A UBL invoice should not include the Delivery DeliveryLocation LocationCoordinate", Location: d.Location(c0)})
	}
	// [UBL-CR-382] not(cac:Delivery/cac:AlternativeDeliveryLocation)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2514 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2514, 214) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-382", Flag: "warning", Message: "[UBL-CR-382]-A UBL invoice should not include the Delivery AlternativeDeliveryLocation", Location: d.Location(c0)})
	}
	// [UBL-CR-383] not(cac:Delivery/cac:RequestedDeliveryPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2515 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2515, 215) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-383", Flag: "warning", Message: "[UBL-CR-383]-A UBL invoice should not include the Delivery RequestedDeliveryPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-384] not(cac:Delivery/cac:EstimatedDeliveryPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2516 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2516, 216) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-384", Flag: "warning", Message: "[UBL-CR-384]-A UBL invoice should not include the Delivery EstimatedDeliveryPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-385] not(cac:Delivery/cac:CarrierParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2517 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2517, 217) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-385", Flag: "warning", Message: "[UBL-CR-385]-A UBL invoice should not include the Delivery CarrierParty", Location: d.Location(c0)})
	}
	// [UBL-CR-386] not(cac:Delivery/cac:DeliveryParty/cbc:MarkCareIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2518 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2518, 84) }), func(n2519 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2519, 141) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-386", Flag: "warning", Message: "[UBL-CR-386]-A UBL invoice should not include the DeliveryParty MarkCareIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-387] not(cac:Delivery/cac:DeliveryParty/cbc:MarkAttentionIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2520 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2520, 84) }), func(n2521 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2521, 142) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-387", Flag: "warning", Message: "[UBL-CR-387]-A UBL invoice should not include the DeliveryParty MarkAttentionIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-388] not(cac:Delivery/cac:DeliveryParty/cbc:WebsiteURI)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2522 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2522, 84) }), func(n2523 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2523, 143) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-388", Flag: "warning", Message: "[UBL-CR-388]-A UBL invoice should not include the DeliveryParty WebsiteURI", Location: d.Location(c0)})
	}
	// [UBL-CR-389] not(cac:Delivery/cac:DeliveryParty/cbc:LogoReferenceID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2524 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2524, 84) }), func(n2525 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2525, 144) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-389", Flag: "warning", Message: "[UBL-CR-389]-A UBL invoice should not include the DeliveryParty LogoReferenceID", Location: d.Location(c0)})
	}
	// [UBL-CR-390] not(cac:Delivery/cac:DeliveryParty/cbc:EndpointID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2526 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2526, 84) }), func(n2527 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2527, 3) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-390", Flag: "warning", Message: "[UBL-CR-390]-A UBL invoice should not include the DeliveryParty EndpointID", Location: d.Location(c0)})
	}
	// [UBL-CR-391] not(cac:Delivery/cac:DeliveryParty/cbc:IndustryClassificationCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2528 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2528, 84) }), func(n2529 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2529, 145) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-391", Flag: "warning", Message: "[UBL-CR-391]-A UBL invoice should not include the DeliveryParty IndustryClassificationCode", Location: d.Location(c0)})
	}
	// [UBL-CR-392] not(cac:Delivery/cac:DeliveryParty/cac:PartyIdentification)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2530 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2530, 84) }), func(n2531 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2531, 72) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-392", Flag: "warning", Message: "[UBL-CR-392]-A UBL invoice should not include the DeliveryParty PartyIdentification", Location: d.Location(c0)})
	}
	// [UBL-CR-393] not(cac:Delivery/cac:DeliveryParty/cac:Language)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2532 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2532, 84) }), func(n2533 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2533, 146) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-393", Flag: "warning", Message: "[UBL-CR-393]-A UBL invoice should not include the DeliveryParty Language", Location: d.Location(c0)})
	}
	// [UBL-CR-394] not(cac:Delivery/cac:DeliveryParty/cac:PostalAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2534 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2534, 84) }), func(n2535 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2535, 6) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-394", Flag: "warning", Message: "[UBL-CR-394]-A UBL invoice should not include the DeliveryParty PostalAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-395] not(cac:Delivery/cac:DeliveryParty/cac:PhysicalLocation)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2536 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2536, 84) }), func(n2537 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2537, 166) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-395", Flag: "warning", Message: "[UBL-CR-395]-A UBL invoice should not include the DeliveryParty PhysicalLocation", Location: d.Location(c0)})
	}
	// [UBL-CR-396] not(cac:Delivery/cac:DeliveryParty/cac:PartyTaxScheme)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2538 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2538, 84) }), func(n2539 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2539, 49) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-396", Flag: "warning", Message: "[UBL-CR-396]-A UBL invoice should not include the DeliveryParty PartyTaxScheme", Location: d.Location(c0)})
	}
	// [UBL-CR-397] not(cac:Delivery/cac:DeliveryParty/cac:PartyLegalEntity)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2540 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2540, 84) }), func(n2541 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2541, 42) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-397", Flag: "warning", Message: "[UBL-CR-397]-A UBL invoice should not include the DeliveryParty PartyLegalEntity", Location: d.Location(c0)})
	}
	// [UBL-CR-398] not(cac:Delivery/cac:DeliveryParty/cac:Contact)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2542 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2542, 84) }), func(n2543 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2543, 184) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-398", Flag: "warning", Message: "[UBL-CR-398]-A UBL invoice should not include the DeliveryParty Contact", Location: d.Location(c0)})
	}
	// [UBL-CR-399] not(cac:Delivery/cac:DeliveryParty/cac:Person)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2544 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2544, 84) }), func(n2545 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2545, 187) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-399", Flag: "warning", Message: "[UBL-CR-399]-A UBL invoice should not include the DeliveryParty Person", Location: d.Location(c0)})
	}
	// [UBL-CR-400] not(cac:Delivery/cac:DeliveryParty/cac:AgentParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2546 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2546, 84) }), func(n2547 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2547, 188) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-400", Flag: "warning", Message: "[UBL-CR-400]-A UBL invoice should not include the DeliveryParty AgentParty", Location: d.Location(c0)})
	}
	// [UBL-CR-401] not(cac:Delivery/cac:DeliveryParty/cac:ServiceProviderParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2548 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2548, 84) }), func(n2549 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2549, 189) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-401", Flag: "warning", Message: "[UBL-CR-401]-A UBL invoice should not include the DeliveryParty ServiceProviderParty", Location: d.Location(c0)})
	}
	// [UBL-CR-402] not(cac:Delivery/cac:DeliveryParty/cac:PowerOfAttorney)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2550 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2550, 84) }), func(n2551 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2551, 190) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-402", Flag: "warning", Message: "[UBL-CR-402]-A UBL invoice should not include the DeliveryParty PowerOfAttorney", Location: d.Location(c0)})
	}
	// [UBL-CR-403] not(cac:Delivery/cac:DeliveryParty/cac:FinancialAccount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 14), func(n2552 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2552, 84) }), func(n2553 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2553, 191) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-403", Flag: "warning", Message: "[UBL-CR-403]-A UBL invoice should not include the DeliveryParty FinancialAccount", Location: d.Location(c0)})
	}
	// [UBL-CR-404] not(cac:Delivery/cac:NotifyParty)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2554 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2554, 218) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-404", Flag: "warning", Message: "[UBL-CR-404]-A UBL invoice should not include the Delivery NotifyParty", Location: d.Location(c0)})
	}
	// [UBL-CR-405] not(cac:Delivery/cac:Despatch)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2555 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2555, 219) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-405", Flag: "warning", Message: "[UBL-CR-405]-A UBL invoice should not include the Delivery Despatch", Location: d.Location(c0)})
	}
	// [UBL-CR-406] not(cac:Delivery/cac:DeliveryTerms)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2556 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2556, 220) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-406", Flag: "warning", Message: "[UBL-CR-406]-A UBL invoice should not include the Delivery DeliveryTerms", Location: d.Location(c0)})
	}
	// [UBL-CR-407] not(cac:Delivery/cac:MinimumDeliveryUnit)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2557 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2557, 221) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-407", Flag: "warning", Message: "[UBL-CR-407]-A UBL invoice should not include the Delivery MinimumDeliveryUnit", Location: d.Location(c0)})
	}
	// [UBL-CR-408] not(cac:Delivery/cac:MaximumDeliveryUnit)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2558 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2558, 222) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-408", Flag: "warning", Message: "[UBL-CR-408]-A UBL invoice should not include the Delivery MaximumDeliveryUnit", Location: d.Location(c0)})
	}
	// [UBL-CR-409] not(cac:Delivery/cac:Shipment)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n2559 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2559, 223) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-409", Flag: "warning", Message: "[UBL-CR-409]-A UBL invoice should not include the Delivery Shipment", Location: d.Location(c0)})
	}
	// [UBL-CR-410] not(cac:DeliveryTerms)
	if !(!rt.Exists(ix.Children(c0, 220))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-410", Flag: "warning", Message: "[UBL-CR-410]-A UBL invoice should not include the DeliveryTerms", Location: d.Location(c0)})
	}
	// [UBL-CR-411] not(cac:PaymentMeans/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 11), func(n2560 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2560, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-411", Flag: "warning", Message: "[UBL-CR-411]-A UBL invoice should not include the PaymentMeans ID", Location: d.Location(c0)})
	}
	// [UBL-CR-412] not(cac:PaymentMeans/cbc:PaymentDueDate) or ../cn:CreditNote
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 11), func(n2561 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2561, 224) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n2562 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2562, 18) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-412", Flag: "warning", Message: "[UBL-CR-412]-A UBL invoice should not include the PaymentMeans PaymentDueDate", Location: d.Location(c0)})
	}
	// [UBL-CR-413] not(cac:PaymentMeans/cbc:PaymentChannelCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 11), func(n2563 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2563, 225) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-413", Flag: "warning", Message: "[UBL-CR-413]-A UBL invoice should not include the PaymentMeans PaymentChannelCode", Location: d.Location(c0)})
	}
	// [UBL-CR-414] not(cac:PaymentMeans/cbc:InstructionID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 11), func(n2564 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2564, 226) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-414", Flag: "warning", Message: "[UBL-CR-414]-A UBL invoice should not include the PaymentMeans InstructionID", Location: d.Location(c0)})
	}
	// [UBL-CR-415] not(cac:PaymentMeans/cac:CardAccount/cbc:CardTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2565 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2565, 10) }), func(n2566 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2566, 227) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-415", Flag: "warning", Message: "[UBL-CR-415]-A UBL invoice should not include the PaymentMeans CardAccount CardTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-416] not(cac:PaymentMeans/cac:CardAccount/cbc:ValidityStartDate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2567 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2567, 10) }), func(n2568 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2568, 228) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-416", Flag: "warning", Message: "[UBL-CR-416]-A UBL invoice should not include the PaymentMeans CardAccount ValidityStartDate", Location: d.Location(c0)})
	}
	// [UBL-CR-417] not(cac:PaymentMeans/cac:CardAccount/cbc:ExpiryDate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2569 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2569, 10) }), func(n2570 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2570, 128) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-417", Flag: "warning", Message: "[UBL-CR-417]-A UBL invoice should not include the PaymentMeans CardAccount ExpiryDate", Location: d.Location(c0)})
	}
	// [UBL-CR-418] not(cac:PaymentMeans/cac:CardAccount/cbc:IssuerID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2571 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2571, 10) }), func(n2572 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2572, 229) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-418", Flag: "warning", Message: "[UBL-CR-418]-A UBL invoice should not include the PaymentMeans CardAccount IssuerID", Location: d.Location(c0)})
	}
	// [UBL-CR-419] not(cac:PaymentMeans/cac:CardAccount/cbc:IssueNumberID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2573 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2573, 10) }), func(n2574 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2574, 230) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-419", Flag: "warning", Message: "[UBL-CR-419]-A UBL invoice should not include the PaymentMeans CardAccount IssueNumberID", Location: d.Location(c0)})
	}
	// [UBL-CR-420] not(cac:PaymentMeans/cac:CardAccount/cbc:CV2ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2575 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2575, 10) }), func(n2576 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2576, 231) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-420", Flag: "warning", Message: "[UBL-CR-420]-A UBL invoice should not include the PaymentMeans CardAccount CV2ID", Location: d.Location(c0)})
	}
	// [UBL-CR-421] not(cac:PaymentMeans/cac:CardAccount/cbc:CardChipCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2577 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2577, 10) }), func(n2578 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2578, 232) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-421", Flag: "warning", Message: "[UBL-CR-421]-A UBL invoice should not include the PaymentMeans CardAccount CardChipCode", Location: d.Location(c0)})
	}
	// [UBL-CR-422] not(cac:PaymentMeans/cac:CardAccount/cbc:ChipApplicationID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2579 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2579, 10) }), func(n2580 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2580, 233) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-422", Flag: "warning", Message: "[UBL-CR-422]-A UBL invoice should not include the PaymentMeans CardAccount ChipApplicationID", Location: d.Location(c0)})
	}
	// [UBL-CR-424] not(cac:PaymentMeans/cac:PayeeFinancialAccount/cbc:AliasName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2581 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2581, 73) }), func(n2582 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2582, 234) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-424", Flag: "warning", Message: "[UBL-CR-424]-A UBL invoice should not include the PaymentMeans PayeeFinancialAccount AliasName", Location: d.Location(c0)})
	}
	// [UBL-CR-425] not(cac:PaymentMeans/cac:PayeeFinancialAccount/cbc:AccountTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2583 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2583, 73) }), func(n2584 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2584, 235) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-425", Flag: "warning", Message: "[UBL-CR-425]-A UBL invoice should not include the PaymentMeans PayeeFinancialAccount AccountTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-426] not(cac:PaymentMeans/cac:PayeeFinancialAccount/cbc:AccountFormatCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2585 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2585, 73) }), func(n2586 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2586, 236) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-426", Flag: "warning", Message: "[UBL-CR-426]-A UBL invoice should not include the PaymentMeans PayeeFinancialAccount AccountFormatCode", Location: d.Location(c0)})
	}
	// [UBL-CR-427] not(cac:PaymentMeans/cac:PayeeFinancialAccount/cbc:CurrencyCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2587 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2587, 73) }), func(n2588 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2588, 172) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-427", Flag: "warning", Message: "[UBL-CR-427]-A UBL invoice should not include the PaymentMeans PayeeFinancialAccount CurrencyCode", Location: d.Location(c0)})
	}
	// [UBL-CR-428] not(cac:PaymentMeans/cac:PayeeFinancialAccount/cbc:PaymentNote)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2589 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2589, 73) }), func(n2590 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2590, 237) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-428", Flag: "warning", Message: "[UBL-CR-428]-A UBL invoice should not include the PaymentMeans PayeeFinancialAccount PaymentNote", Location: d.Location(c0)})
	}
	// [UBL-CR-429] not(cac:PaymentMeans/cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2591 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2591, 73) }), func(n2592 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2592, 238) }), func(n2593 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2593, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-429", Flag: "warning", Message: "[UBL-CR-429]-A UBL invoice should not include the PaymentMeans PayeeFinancialAccount FinancialInstitutionBranch Name", Location: d.Location(c0)})
	}
	// [UBL-CR-430] not(cac:PaymentMeans/cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch/cac:FinancialInstitution/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2594 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2594, 73) }), func(n2595 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2595, 238) }), func(n2596 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2596, 239) }), func(n2597 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2597, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-430", Flag: "warning", Message: "[UBL-CR-430]-A UBL invoice should not include the PaymentMeans PayeeFinancialAccount FinancialInstitutionBranch FinancialInstitution Name", Location: d.Location(c0)})
	}
	// [UBL-CR-431] not(cac:PaymentMeans/cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch/cac:FinancialInstitution/cac:Address)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2598 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2598, 73) }), func(n2599 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2599, 238) }), func(n2600 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2600, 239) }), func(n2601 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2601, 12) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-431", Flag: "warning", Message: "[UBL-CR-431]-A UBL invoice should not include the PaymentMeans PayeeFinancialAccount FinancialInstitutionBranch FinancialInstitution Address", Location: d.Location(c0)})
	}
	// [UBL-CR-432] not(cac:PaymentMeans/cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch/cac:Address)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2602 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2602, 73) }), func(n2603 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2603, 238) }), func(n2604 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2604, 12) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-432", Flag: "warning", Message: "[UBL-CR-432]-A UBL invoice should not include the PaymentMeans PayeeFinancialAccount FinancialInstitutionBranch Address", Location: d.Location(c0)})
	}
	// [UBL-CR-433] not(cac:PaymentMeans/cac:PayeeFinancialAccount/cac:Country)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2605 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2605, 73) }), func(n2606 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2606, 7) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-433", Flag: "warning", Message: "[UBL-CR-433]-A UBL invoice should not include the PaymentMeans PayeeFinancialAccount Country", Location: d.Location(c0)})
	}
	// [UBL-CR-434] not(cac:PaymentMeans/cac:CreditAccount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 11), func(n2607 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2607, 240) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-434", Flag: "warning", Message: "[UBL-CR-434]-A UBL invoice should not include the PaymentMeans CreditAccount", Location: d.Location(c0)})
	}
	// [UBL-CR-435] not(cac:PaymentMeans/cac:PaymentMandate/cbc:MandateTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2608 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2608, 241) }), func(n2609 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2609, 242) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-435", Flag: "warning", Message: "[UBL-CR-435]-A UBL invoice should not include the PaymentMeans PaymentMandate MandateTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-436] not(cac:PaymentMeans/cac:PaymentMandate/cbc:MaximumPaymentInstructionsNumeric)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2610 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2610, 241) }), func(n2611 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2611, 243) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-436", Flag: "warning", Message: "[UBL-CR-436]-A UBL invoice should not include the PaymentMeans PaymentMandate MaximumPaymentInstructionsNumeric", Location: d.Location(c0)})
	}
	// [UBL-CR-437] not(cac:PaymentMeans/cac:PaymentMandate/cbc:MaximumPaidAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2612 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2612, 241) }), func(n2613 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2613, 244) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-437", Flag: "warning", Message: "[UBL-CR-437]-A UBL invoice should not include the PaymentMeans PaymentMandate MaximumPaidAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-438] not(cac:PaymentMeans/cac:PaymentMandate/cbc:SignatureID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2614 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2614, 241) }), func(n2615 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2615, 245) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-438", Flag: "warning", Message: "[UBL-CR-438]-A UBL invoice should not include the PaymentMeans PaymentMandate SignatureID", Location: d.Location(c0)})
	}
	// [UBL-CR-439] not(cac:PaymentMeans/cac:PaymentMandate/cac:PayerParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2616 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2616, 241) }), func(n2617 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2617, 246) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-439", Flag: "warning", Message: "[UBL-CR-439]-A UBL invoice should not include the PaymentMeans PaymentMandate PayerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-440] not(cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2618 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2618, 241) }), func(n2619 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2619, 247) }), func(n2620 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2620, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-440", Flag: "warning", Message: "[UBL-CR-440]-A UBL invoice should not include the PaymentMeans PaymentMandate PayerFinancialAccount Name", Location: d.Location(c0)})
	}
	// [UBL-CR-441] not(cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount/cbc:AliasName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2621 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2621, 241) }), func(n2622 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2622, 247) }), func(n2623 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2623, 234) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-441", Flag: "warning", Message: "[UBL-CR-441]-A UBL invoice should not include the PaymentMeans PaymentMandate PayerFinancialAccount AliasName", Location: d.Location(c0)})
	}
	// [UBL-CR-442] not(cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount/cbc:AccountTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2624 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2624, 241) }), func(n2625 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2625, 247) }), func(n2626 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2626, 235) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-442", Flag: "warning", Message: "[UBL-CR-442]-A UBL invoice should not include the PaymentMeans PaymentMandate PayerFinancialAccount AccountTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-443] not(cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount/cbc:AccountFormatCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2627 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2627, 241) }), func(n2628 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2628, 247) }), func(n2629 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2629, 236) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-443", Flag: "warning", Message: "[UBL-CR-443]-A UBL invoice should not include the PaymentMeans PaymentMandate PayerFinancialAccount AccountFormatCode", Location: d.Location(c0)})
	}
	// [UBL-CR-444] not(cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount/cbc:CurrencyCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2630 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2630, 241) }), func(n2631 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2631, 247) }), func(n2632 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2632, 172) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-444", Flag: "warning", Message: "[UBL-CR-444]-A UBL invoice should not include the PaymentMeans PaymentMandate PayerFinancialAccount CurrencyCode", Location: d.Location(c0)})
	}
	// [UBL-CR-445] not(cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount/cbc:PaymentNote)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2633 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2633, 241) }), func(n2634 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2634, 247) }), func(n2635 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2635, 237) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-445", Flag: "warning", Message: "[UBL-CR-445]-A UBL invoice should not include the PaymentMeans PaymentMandate PayerFinancialAccount PaymentNote", Location: d.Location(c0)})
	}
	// [UBL-CR-446] not(cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount/cac:FinancialInstitutionBranch)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2636 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2636, 241) }), func(n2637 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2637, 247) }), func(n2638 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2638, 238) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-446", Flag: "warning", Message: "[UBL-CR-446]-A UBL invoice should not include the PaymentMeans PaymentMandate PayerFinancialAccount FinancialInstitutionBranch", Location: d.Location(c0)})
	}
	// [UBL-CR-447] not(cac:PaymentMeans/cac:PaymentMandate/cac:PayerFinancialAccount/cac:Country)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2639 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2639, 241) }), func(n2640 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2640, 247) }), func(n2641 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2641, 7) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-447", Flag: "warning", Message: "[UBL-CR-447]-A UBL invoice should not include the PaymentMeans PaymentMandate PayerFinancialAccount Country", Location: d.Location(c0)})
	}
	// [UBL-CR-448] not(cac:PaymentMeans/cac:PaymentMandate/cac:ValidityPeriod)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2642 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2642, 241) }), func(n2643 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2643, 111) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-448", Flag: "warning", Message: "[UBL-CR-448]-A UBL invoice should not include the PaymentMeans PaymentMandate ValidityPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-449] not(cac:PaymentMeans/cac:PaymentMandate/cac:PaymentReversalPeriod)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2644 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2644, 241) }), func(n2645 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2645, 248) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-449", Flag: "warning", Message: "[UBL-CR-449]-A UBL invoice should not include the PaymentMeans PaymentMandate PaymentReversalPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-450] not(cac:PaymentMeans/cac:PaymentMandate/cac:Clause)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n2646 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2646, 241) }), func(n2647 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2647, 249) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-450", Flag: "warning", Message: "[UBL-CR-450]-A UBL invoice should not include the PaymentMeans PaymentMandate Clause", Location: d.Location(c0)})
	}
	// [UBL-CR-451] not(cac:PaymentMeans/cac:TradeFinancing)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 11), func(n2648 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2648, 250) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-451", Flag: "warning", Message: "[UBL-CR-451]-A UBL invoice should not include the PaymentMeans TradeFinancing", Location: d.Location(c0)})
	}
	// [UBL-CR-452] not(cac:PaymentTerms/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2649 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2649, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-452", Flag: "warning", Message: "[UBL-CR-452]-A UBL invoice should not include the PaymentTerms ID", Location: d.Location(c0)})
	}
	// [UBL-CR-453] not(cac:PaymentTerms/cbc:PaymentMeansID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2650 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2650, 252) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-453", Flag: "warning", Message: "[UBL-CR-453]-A UBL invoice should not include the PaymentTerms PaymentMeansID", Location: d.Location(c0)})
	}
	// [UBL-CR-454] not(cac:PaymentTerms/cbc:PrepaidPaymentReferenceID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2651 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2651, 253) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-454", Flag: "warning", Message: "[UBL-CR-454]-A UBL invoice should not include the PaymentTerms PrepaidPaymentReferenceID", Location: d.Location(c0)})
	}
	// [UBL-CR-455] not(cac:PaymentTerms/cbc:ReferenceEventCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2652 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2652, 254) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-455", Flag: "warning", Message: "[UBL-CR-455]-A UBL invoice should not include the PaymentTerms ReferenceEventCode", Location: d.Location(c0)})
	}
	// [UBL-CR-456] not(cac:PaymentTerms/cbc:SettlementDiscountPercent)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2653 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2653, 255) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-456", Flag: "warning", Message: "[UBL-CR-456]-A UBL invoice should not include the PaymentTerms SettlementDiscountPercent", Location: d.Location(c0)})
	}
	// [UBL-CR-457] not(cac:PaymentTerms/cbc:PenaltySurchargePercent)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2654 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2654, 256) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-457", Flag: "warning", Message: "[UBL-CR-457]-A UBL invoice should not include the PaymentTerms PenaltySurchargePercent", Location: d.Location(c0)})
	}
	// [UBL-CR-458] not(cac:PaymentTerms/cbc:PaymentPercent)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2655 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2655, 257) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-458", Flag: "warning", Message: "[UBL-CR-458]-A UBL invoice should not include the PaymentTerms PaymentPercent", Location: d.Location(c0)})
	}
	// [UBL-CR-459] not(cac:PaymentTerms/cbc:Amount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2656 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2656, 19) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-459", Flag: "warning", Message: "[UBL-CR-459]-A UBL invoice should not include the PaymentTerms Amount", Location: d.Location(c0)})
	}
	// [UBL-CR-460] not(cac:PaymentTerms/cbc:SettlementDiscountAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2657 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2657, 258) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-460", Flag: "warning", Message: "[UBL-CR-460]-A UBL invoice should not include the PaymentTerms SettlementDiscountAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-461] not(cac:PaymentTerms/cbc:PenaltyAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2658 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2658, 259) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-461", Flag: "warning", Message: "[UBL-CR-461]-A UBL invoice should not include the PaymentTerms PenaltyAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-462] not(cac:PaymentTerms/cbc:PaymentTermsDetailsURI)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2659 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2659, 260) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-462", Flag: "warning", Message: "[UBL-CR-462]-A UBL invoice should not include the PaymentTerms PaymentTermsDetailsURI", Location: d.Location(c0)})
	}
	// [UBL-CR-463] not(cac:PaymentTerms/cbc:PaymentDueDate)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2660 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2660, 224) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-463", Flag: "warning", Message: "[UBL-CR-463]-A UBL invoice should not include the PaymentTerms PaymentDueDate", Location: d.Location(c0)})
	}
	// [UBL-CR-464] not(cac:PaymentTerms/cbc:InstallmentDueDate)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2661 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2661, 261) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-464", Flag: "warning", Message: "[UBL-CR-464]-A UBL invoice should not include the PaymentTerms InstallmentDueDate", Location: d.Location(c0)})
	}
	// [UBL-CR-465] not(cac:PaymentTerms/cbc:InvoicingPartyReference)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2662 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2662, 262) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-465", Flag: "warning", Message: "[UBL-CR-465]-A UBL invoice should not include the PaymentTerms InvoicingPartyReference", Location: d.Location(c0)})
	}
	// [UBL-CR-466] not(cac:PaymentTerms/cac:SettlementPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2663 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2663, 263) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-466", Flag: "warning", Message: "[UBL-CR-466]-A UBL invoice should not include the PaymentTerms SettlementPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-467] not(cac:PaymentTerms/cac:PenaltyPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2664 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2664, 264) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-467", Flag: "warning", Message: "[UBL-CR-467]-A UBL invoice should not include the PaymentTerms PenaltyPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-468] not(cac:PaymentTerms/cac:ExchangeRate)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2665 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2665, 265) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-468", Flag: "warning", Message: "[UBL-CR-468]-A UBL invoice should not include the PaymentTerms ExchangeRate", Location: d.Location(c0)})
	}
	// [UBL-CR-469] not(cac:PaymentTerms/cac:ValidityPeriod)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 251), func(n2666 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2666, 111) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-469", Flag: "warning", Message: "[UBL-CR-469]-A UBL invoice should not include the PaymentTerms ValidityPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-470] not(cac:PrepaidPayment)
	if !(!rt.Exists(ix.Children(c0, 266))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-470", Flag: "warning", Message: "[UBL-CR-470]-A UBL invoice should not include the PrepaidPayment", Location: d.Location(c0)})
	}
	// [UBL-CR-471] not(cac:AllowanceCharge/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n2667 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2667, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-471", Flag: "warning", Message: "[UBL-CR-471]-A UBL invoice should not include the AllowanceCharge ID", Location: d.Location(c0)})
	}
	// [UBL-CR-472] not(cac:AllowanceCharge/cbc:PrepaidIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n2668 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2668, 267) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-472", Flag: "warning", Message: "[UBL-CR-472]-A UBL invoice should not include the AllowanceCharge PrepaidIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-473] not(cac:AllowanceCharge/cbc:SequenceNumeric)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n2669 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2669, 268) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-473", Flag: "warning", Message: "[UBL-CR-473]-A UBL invoice should not include the AllowanceCharge SequenceNumeric", Location: d.Location(c0)})
	}
	// [UBL-CR-474] not(cac:AllowanceCharge/cbc:AccountingCostCode)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n2670 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2670, 94) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-474", Flag: "warning", Message: "[UBL-CR-474]-A UBL invoice should not include the AllowanceCharge AccountingCostCode", Location: d.Location(c0)})
	}
	// [UBL-CR-475] not(cac:AllowanceCharge/cbc:AccountingCost)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n2671 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2671, 269) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-475", Flag: "warning", Message: "[UBL-CR-475]-A UBL invoice should not include the AllowanceCharge AccountingCost", Location: d.Location(c0)})
	}
	// [UBL-CR-476] not(cac:AllowanceCharge/cbc:PerUnitAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n2672 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2672, 270) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-476", Flag: "warning", Message: "[UBL-CR-476]-A UBL invoice should not include the AllowanceCharge PerUnitAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-477] not(cac:AllowanceCharge/cac:TaxCategory/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n2673 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2673, 20) }), func(n2674 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2674, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-477", Flag: "warning", Message: "[UBL-CR-477]-A UBL invoice should not include the AllowanceCharge TaxCategory Name", Location: d.Location(c0)})
	}
	// [UBL-CR-478] not(cac:AllowanceCharge/cac:TaxCategory/cbc:BaseUnitMeasure)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n2675 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2675, 20) }), func(n2676 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2676, 271) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-478", Flag: "warning", Message: "[UBL-CR-478]-A UBL invoice should not include the AllowanceCharge TaxCategory BaseUnitMeasure", Location: d.Location(c0)})
	}
	// [UBL-CR-479] not(cac:AllowanceCharge/cac:TaxCategory/cbc:PerUnitAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n2677 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2677, 20) }), func(n2678 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2678, 270) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-479", Flag: "warning", Message: "[UBL-CR-479]-A UBL invoice should not include the AllowanceCharge TaxCategory PerUnitAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-480] not(cac:AllowanceCharge/cac:TaxCategory/cbc:TaxExemptionReasonCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n2679 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2679, 20) }), func(n2680 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2680, 80) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-480", Flag: "warning", Message: "[UBL-CR-480]-A UBL invoice should not include the AllowanceCharge TaxCategory TaxExemptionReasonCode", Location: d.Location(c0)})
	}
	// [UBL-CR-481] not(cac:AllowanceCharge/cac:TaxCategory/cbc:TaxExemptionReason)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n2681 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2681, 20) }), func(n2682 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2682, 79) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-481", Flag: "warning", Message: "[UBL-CR-481]-A UBL invoice should not include the AllowanceCharge TaxCategory TaxExemptionReason", Location: d.Location(c0)})
	}
	// [UBL-CR-482] not(cac:AllowanceCharge/cac:TaxCategory/cbc:TierRange)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n2683 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2683, 20) }), func(n2684 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2684, 272) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-482", Flag: "warning", Message: "[UBL-CR-482]-A UBL invoice should not include the AllowanceCharge TaxCategory TierRange", Location: d.Location(c0)})
	}
	// [UBL-CR-483] not(cac:AllowanceCharge/cac:TaxCategory/cbc:TierRatePercent)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n2685 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2685, 20) }), func(n2686 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2686, 273) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-483", Flag: "warning", Message: "[UBL-CR-483]-A UBL invoice should not include the AllowanceCharge TaxCategory TierRatePercent", Location: d.Location(c0)})
	}
	// [UBL-CR-484] not(cac:AllowanceCharge/cac:TaxCategory/cac:TaxScheme/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n2687 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2687, 20) }), func(n2688 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2688, 21) }), func(n2689 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2689, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-484", Flag: "warning", Message: "[UBL-CR-484]-A UBL invoice should not include the AllowanceCharge TaxCategory TaxScheme Name", Location: d.Location(c0)})
	}
	// [UBL-CR-485] not(cac:AllowanceCharge/cac:TaxCategory/cac:TaxScheme/cbc:TaxTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n2690 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2690, 20) }), func(n2691 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2691, 21) }), func(n2692 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2692, 171) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-485", Flag: "warning", Message: "[UBL-CR-485]-A UBL invoice should not include the AllowanceCharge TaxCategory TaxScheme TaxTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-486] not(cac:AllowanceCharge/cac:TaxCategory/cac:TaxScheme/cbc:CurrencyCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n2693 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2693, 20) }), func(n2694 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2694, 21) }), func(n2695 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2695, 172) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-486", Flag: "warning", Message: "[UBL-CR-486]-A UBL invoice should not include the AllowanceCharge TaxCategory TaxScheme CurrencyCode", Location: d.Location(c0)})
	}
	// [UBL-CR-487] not(cac:AllowanceCharge/cac:TaxCategory/cac:TaxScheme/cac:JurisdictionRegionAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 15), func(n2696 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2696, 20) }), func(n2697 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2697, 21) }), func(n2698 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2698, 173) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-487", Flag: "warning", Message: "[UBL-CR-487]-A UBL invoice should not include the AllowanceCharge TaxCategory TaxScheme JurisdictionRegionAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-488] not(cac:AllowanceCharge/cac:TaxTotal)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n2699 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2699, 45) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-488", Flag: "warning", Message: "[UBL-CR-488]-A UBL invoice should not include the AllowanceCharge TaxTotal", Location: d.Location(c0)})
	}
	// [UBL-CR-489] not(cac:AllowanceCharge/cac:PaymentMeans)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 15), func(n2700 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2700, 11) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-489", Flag: "warning", Message: "[UBL-CR-489]-A UBL invoice should not include the AllowanceCharge PaymentMeans", Location: d.Location(c0)})
	}
	// [UBL-CR-490] not(cac:TaxExchangeRate)
	if !(!rt.Exists(ix.Children(c0, 274))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-490", Flag: "warning", Message: "[UBL-CR-490]-A UBL invoice should not include the TaxExchangeRate", Location: d.Location(c0)})
	}
	// [UBL-CR-491] not(cac:PricingExchangeRate)
	if !(!rt.Exists(ix.Children(c0, 275))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-491", Flag: "warning", Message: "[UBL-CR-491]-A UBL invoice should not include the PricingExchangeRate", Location: d.Location(c0)})
	}
	// [UBL-CR-492] not(cac:PaymentExchangeRate)
	if !(!rt.Exists(ix.Children(c0, 276))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-492", Flag: "warning", Message: "[UBL-CR-492]-A UBL invoice should not include the PaymentExchangeRate", Location: d.Location(c0)})
	}
	// [UBL-CR-493] not(cac:PaymentAlternativeExchangeRate)
	if !(!rt.Exists(ix.Children(c0, 277))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-493", Flag: "warning", Message: "[UBL-CR-493]-A UBL invoice should not include the PaymentAlternativeExchangeRate", Location: d.Location(c0)})
	}
	// [UBL-CR-494] not(cac:TaxTotal/cbc:RoundingAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 45), func(n2701 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2701, 278) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-494", Flag: "warning", Message: "[UBL-CR-494]-A UBL invoice should not include the TaxTotal RoundingAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-495] not(cac:TaxTotal/cbc:TaxEvidenceIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 45), func(n2702 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2702, 279) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-495", Flag: "warning", Message: "[UBL-CR-495]-A UBL invoice should not include the TaxTotal TaxEvidenceIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-496] not(cac:TaxTotal/cbc:TaxIncludedIndicator)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 45), func(n2703 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2703, 280) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-496", Flag: "warning", Message: "[UBL-CR-496]-A UBL invoice should not include the TaxTotal TaxIncludedIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-497] not(cac:TaxTotal/cac:TaxSubtotal/cbc:CalculationSequenceNumeric)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2704 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2704, 48) }), func(n2705 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2705, 281) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-497", Flag: "warning", Message: "[UBL-CR-497]-A UBL invoice should not include the TaxTotal TaxSubtotal CalulationSequenceNumeric", Location: d.Location(c0)})
	}
	// [UBL-CR-498] not(cac:TaxTotal/cac:TaxSubtotal/cbc:TransactionCurrencyTaxAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2706 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2706, 48) }), func(n2707 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2707, 282) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-498", Flag: "warning", Message: "[UBL-CR-498]-A UBL invoice should not include the TaxTotal TaxSubtotal TransactionCurrencyTaxAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-499] not(cac:TaxTotal/cac:TaxSubtotal/cbc:Percent)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2708 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2708, 48) }), func(n2709 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2709, 78) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-499", Flag: "warning", Message: "[UBL-CR-499]-A UBL invoice should not include the TaxTotal TaxSubtotal Percent", Location: d.Location(c0)})
	}
	// [UBL-CR-500] not(cac:TaxTotal/cac:TaxSubtotal/cbc:BaseUnitMeasure)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2710 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2710, 48) }), func(n2711 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2711, 271) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-500", Flag: "warning", Message: "[UBL-CR-500]-A UBL invoice should not include the TaxTotal TaxSubtotal BaseUnitMeasure", Location: d.Location(c0)})
	}
	// [UBL-CR-501] not(cac:TaxTotal/cac:TaxSubtotal/cbc:PerUnitAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2712 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2712, 48) }), func(n2713 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2713, 270) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-501", Flag: "warning", Message: "[UBL-CR-501]-A UBL invoice should not include the TaxTotal TaxSubtotal PerUnitAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-502] not(cac:TaxTotal/cac:TaxSubtotal/cbc:TierRange)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2714 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2714, 48) }), func(n2715 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2715, 272) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-502", Flag: "warning", Message: "[UBL-CR-502]-A UBL invoice should not include the TaxTotal TaxSubtotal TierRange", Location: d.Location(c0)})
	}
	// [UBL-CR-503] not(cac:TaxTotal/cac:TaxSubtotal/cbc:TierRatePercent)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2716 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2716, 48) }), func(n2717 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2717, 273) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-503", Flag: "warning", Message: "[UBL-CR-503]-A UBL invoice should not include the TaxTotal TaxSubtotal TierRatePercent", Location: d.Location(c0)})
	}
	// [UBL-CR-504] not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2718 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2718, 48) }), func(n2719 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2719, 20) }), func(n2720 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2720, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-504", Flag: "warning", Message: "[UBL-CR-504]-A UBL invoice should not include the TaxTotal TaxSubtotal TaxCategory Name", Location: d.Location(c0)})
	}
	// [UBL-CR-505] not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cbc:BaseUnitMeasure)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2721 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2721, 48) }), func(n2722 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2722, 20) }), func(n2723 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2723, 271) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-505", Flag: "warning", Message: "[UBL-CR-505]-A UBL invoice should not include the TaxTotal TaxSubtotal TaxCategory BaseUnitMeasure", Location: d.Location(c0)})
	}
	// [UBL-CR-506] not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cbc:PerUnitAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2724 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2724, 48) }), func(n2725 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2725, 20) }), func(n2726 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2726, 270) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-506", Flag: "warning", Message: "[UBL-CR-506]-A UBL invoice should not include the TaxTotal TaxSubtotal TaxCategory PerUnitAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-507] not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cbc:TierRange)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2727 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2727, 48) }), func(n2728 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2728, 20) }), func(n2729 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2729, 272) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-507", Flag: "warning", Message: "[UBL-CR-507]-A UBL invoice should not include the TaxTotal TaxSubtotal TaxCategory TierRange", Location: d.Location(c0)})
	}
	// [UBL-CR-508] not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cbc:TierRatePercent)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2730 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2730, 48) }), func(n2731 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2731, 20) }), func(n2732 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2732, 273) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-508", Flag: "warning", Message: "[UBL-CR-508]-A UBL invoice should not include the TaxTotal TaxSubtotal TaxCategory TierRatePercent", Location: d.Location(c0)})
	}
	// [UBL-CR-509] not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cac:TaxScheme/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2733 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2733, 48) }), func(n2734 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2734, 20) }), func(n2735 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2735, 21) }), func(n2736 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2736, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-509", Flag: "warning", Message: "[UBL-CR-509]-A UBL invoice should not include the TaxTotal TaxSubtotal TaxCategory TaxScheme Name", Location: d.Location(c0)})
	}
	// [UBL-CR-510] not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cac:TaxScheme/cbc:TaxTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2737 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2737, 48) }), func(n2738 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2738, 20) }), func(n2739 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2739, 21) }), func(n2740 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2740, 171) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-510", Flag: "warning", Message: "[UBL-CR-510]-A UBL invoice should not include the TaxTotal TaxSubtotal TaxCategory TaxScheme TaxTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-511] not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cac:TaxScheme/cbc:CurrencyCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2741 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2741, 48) }), func(n2742 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2742, 20) }), func(n2743 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2743, 21) }), func(n2744 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2744, 172) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-511", Flag: "warning", Message: "[UBL-CR-511]-A UBL invoice should not include the TaxTotal TaxSubtotal TaxCategory TaxScheme CurrencyCode", Location: d.Location(c0)})
	}
	// [UBL-CR-512] not(cac:TaxTotal/cac:TaxSubtotal/cac:TaxCategory/cac:TaxScheme/cac:JurisdictionRegionAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 45), func(n2745 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2745, 48) }), func(n2746 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2746, 20) }), func(n2747 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2747, 21) }), func(n2748 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2748, 173) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-512", Flag: "warning", Message: "[UBL-CR-512]-A UBL invoice should not include the TaxTotal TaxSubtotal TaxCategory TaxScheme JurisdictionRegionAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-513] not(cac:WithholdingTaxTotal)
	if !(!rt.Exists(ix.Children(c0, 283))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-513", Flag: "warning", Message: "[UBL-CR-513]-A UBL invoice should not include the WithholdingTaxTotal", Location: d.Location(c0)})
	}
	// [UBL-CR-514] not(cac:LegalMonetaryTotal/cbc:PayableAlternativeAmount)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 25), func(n2749 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2749, 284) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-514", Flag: "warning", Message: "[UBL-CR-514]-A UBL invoice should not include the LegalMonetaryTotal PayableAlternativeAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-515] not((cac:InvoiceLine|cac:CreditNoteLine)/cbc:UUID)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2750 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2750, 89) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-515", Flag: "warning", Message: "[UBL-CR-515]-A UBL invoice should not include the InvoiceLine UUID", Location: d.Location(c0)})
	}
	// [UBL-CR-516] not((cac:InvoiceLine|cac:CreditNoteLine)/cbc:TaxPointDate)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2751 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2751, 52) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-516", Flag: "warning", Message: "[UBL-CR-516]-A UBL invoice should not include the InvoiceLine TaxPointDate", Location: d.Location(c0)})
	}
	// [UBL-CR-517] not((cac:InvoiceLine|cac:CreditNoteLine)/cbc:AccountingCostCode)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2752 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2752, 94) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-517", Flag: "warning", Message: "[UBL-CR-517]-A UBL invoice should not include the InvoiceLine AccountingCostCode", Location: d.Location(c0)})
	}
	// [UBL-CR-518] not((cac:InvoiceLine|cac:CreditNoteLine)/cbc:PaymentPurposeCode)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2753 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2753, 285) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-518", Flag: "warning", Message: "[UBL-CR-518]-A UBL invoice should not include the InvoiceLine PaymentPurposeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-519] not((cac:InvoiceLine|cac:CreditNoteLine)/cbc:FreeOfChargeIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2754 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2754, 286) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-519", Flag: "warning", Message: "[UBL-CR-519]-A UBL invoice should not include the InvoiceLine FreeOfChargeIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-520] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:InvoicePeriod/cbc:StartTime)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2755 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2755, 53) }), func(n2756 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2756, 96) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-520", Flag: "warning", Message: "[UBL-CR-520]-A UBL invoice should not include the InvoiceLine InvoicePeriod StartTime", Location: d.Location(c0)})
	}
	// [UBL-CR-521] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:InvoicePeriod/cbc:EndTime)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2757 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2757, 53) }), func(n2758 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2758, 97) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-521", Flag: "warning", Message: "[UBL-CR-521]-A UBL invoice should not include the InvoiceLine InvoicePeriod EndTime", Location: d.Location(c0)})
	}
	// [UBL-CR-522] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:InvoicePeriod/cbc:DurationMeasure)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2759 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2759, 53) }), func(n2760 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2760, 98) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-522", Flag: "warning", Message: "[UBL-CR-522]-A UBL invoice should not include the InvoiceLine InvoicePeriod DurationMeasure", Location: d.Location(c0)})
	}
	// [UBL-CR-523] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:InvoicePeriod/cbc:DescriptionCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2761 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2761, 53) }), func(n2762 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2762, 54) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-523", Flag: "warning", Message: "[UBL-CR-523]-A UBL invoice should not include the InvoiceLine InvoicePeriod DescriptionCode", Location: d.Location(c0)})
	}
	// [UBL-CR-524] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:InvoicePeriod/cbc:Description)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2763 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2763, 53) }), func(n2764 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2764, 99) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-524", Flag: "warning", Message: "[UBL-CR-524]-A UBL invoice should not include the InvoiceLine InvoicePeriod Description", Location: d.Location(c0)})
	}
	// [UBL-CR-525] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:OrderLineReference/cbc:SalesOrderLineID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2765 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2765, 287) }), func(n2766 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2766, 288) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-525", Flag: "warning", Message: "[UBL-CR-525]-A UBL invoice should not include the InvoiceLine OrderLineReference SalesOrderLineID", Location: d.Location(c0)})
	}
	// [UBL-CR-526] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:OrderLineReference/cbc:UUID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2767 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2767, 287) }), func(n2768 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2768, 89) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-526", Flag: "warning", Message: "[UBL-CR-526]-A UBL invoice should not include the InvoiceLine OrderLineReference UUID", Location: d.Location(c0)})
	}
	// [UBL-CR-527] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:OrderLineReference/cbc:LineStatusCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2769 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2769, 287) }), func(n2770 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2770, 289) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-527", Flag: "warning", Message: "[UBL-CR-527]-A UBL invoice should not include the InvoiceLine OrderLineReference LineStatusCode", Location: d.Location(c0)})
	}
	// [UBL-CR-528] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:OrderLineReference/cac:OrderReference)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2771 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2771, 287) }), func(n2772 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2772, 100) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-528", Flag: "warning", Message: "[UBL-CR-528]-A UBL invoice should not include the InvoiceLine OrderLineReference OrderReference", Location: d.Location(c0)})
	}
	// [UBL-CR-529] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DespatchLineReference)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2773 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2773, 290) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-529", Flag: "warning", Message: "[UBL-CR-529]-A UBL invoice should not include the InvoiceLine DespatchLineReference", Location: d.Location(c0)})
	}
	// [UBL-CR-530] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:ReceiptLineReference)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2774 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2774, 291) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-530", Flag: "warning", Message: "[UBL-CR-530]-A UBL invoice should not include the InvoiceLine ReceiptLineReference", Location: d.Location(c0)})
	}
	// [UBL-CR-531] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:BillingReference)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2775 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2775, 75) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-531", Flag: "warning", Message: "[UBL-CR-531]-A UBL invoice should not include the InvoiceLine BillingReference", Location: d.Location(c0)})
	}
	// [UBL-CR-532] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cbc:CopyIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2776 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2776, 103) }), func(n2777 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2777, 88) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-532", Flag: "warning", Message: "[UBL-CR-532]-A UBL invoice should not include the InvoiceLine DocumentReference CopyIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-533] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cbc:UUID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2778 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2778, 103) }), func(n2779 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2779, 89) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-533", Flag: "warning", Message: "[UBL-CR-533]-A UBL invoice should not include the InvoiceLine DocumentReference UUID", Location: d.Location(c0)})
	}
	// [UBL-CR-534] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cbc:IssueDate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2780 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2780, 103) }), func(n2781 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2781, 37) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-534", Flag: "warning", Message: "[UBL-CR-534]-A UBL invoice should not include the InvoiceLine DocumentReference IssueDate", Location: d.Location(c0)})
	}
	// [UBL-CR-535] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cbc:IssueTime)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2782 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2782, 103) }), func(n2783 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2783, 90) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-535", Flag: "warning", Message: "[UBL-CR-535]-A UBL invoice should not include the InvoiceLine DocumentReference IssueTime", Location: d.Location(c0)})
	}
	// [UBL-CR-537] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cbc:DocumentType)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2784 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2784, 103) }), func(n2785 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2785, 104) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-537", Flag: "warning", Message: "[UBL-CR-537]-A UBL invoice should not include the InvoiceLine DocumentReference DocumentType", Location: d.Location(c0)})
	}
	// [UBL-CR-538] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cbc:XPath)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2786 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2786, 103) }), func(n2787 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2787, 105) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-538", Flag: "warning", Message: "[UBL-CR-538]-A UBL invoice should not include the InvoiceLine DocumentReference Xpath", Location: d.Location(c0)})
	}
	// [UBL-CR-539] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cbc:LanguageID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2788 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2788, 103) }), func(n2789 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2789, 106) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-539", Flag: "warning", Message: "[UBL-CR-539]-A UBL invoice should not include the InvoiceLine DocumentReference LanguageID", Location: d.Location(c0)})
	}
	// [UBL-CR-540] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cbc:LocaleCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2790 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2790, 103) }), func(n2791 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2791, 107) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-540", Flag: "warning", Message: "[UBL-CR-540]-A UBL invoice should not include the InvoiceLine DocumentReference LocaleCode", Location: d.Location(c0)})
	}
	// [UBL-CR-541] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cbc:VersionID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2792 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2792, 103) }), func(n2793 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2793, 108) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-541", Flag: "warning", Message: "[UBL-CR-541]-A UBL invoice should not include the InvoiceLine DocumentReference VersionID", Location: d.Location(c0)})
	}
	// [UBL-CR-542] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cbc:DocumentStatusCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2794 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2794, 103) }), func(n2795 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2795, 109) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-542", Flag: "warning", Message: "[UBL-CR-542]-A UBL invoice should not include the InvoiceLine DocumentReference DocumentStatusCode", Location: d.Location(c0)})
	}
	// [UBL-CR-543] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cbc:DocumentDescription)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2796 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2796, 103) }), func(n2797 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2797, 82) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-543", Flag: "warning", Message: "[UBL-CR-543]-A UBL invoice should not include the InvoiceLine DocumentReference DocumentDescription", Location: d.Location(c0)})
	}
	// [UBL-CR-544] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cac:Attachment)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2798 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2798, 103) }), func(n2799 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2799, 110) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-544", Flag: "warning", Message: "[UBL-CR-544]-A UBL invoice should not include the InvoiceLine DocumentReference Attachment", Location: d.Location(c0)})
	}
	// [UBL-CR-545] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cac:ValidityPeriod)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2800 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2800, 103) }), func(n2801 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2801, 111) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-545", Flag: "warning", Message: "[UBL-CR-545]-A UBL invoice should not include the InvoiceLine DocumentReference ValidityPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-546] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cac:IssuerParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2802 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2802, 103) }), func(n2803 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2803, 112) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-546", Flag: "warning", Message: "[UBL-CR-546]-A UBL invoice should not include the InvoiceLine DocumentReference IssuerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-547] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DocumentReference/cac:ResultOfVerification)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2804 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2804, 103) }), func(n2805 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2805, 113) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-547", Flag: "warning", Message: "[UBL-CR-547]-A UBL invoice should not include the InvoiceLine DocumentReference ResultOfVerification", Location: d.Location(c0)})
	}
	// [UBL-CR-548] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:PricingReference)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2806 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2806, 292) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-548", Flag: "warning", Message: "[UBL-CR-548]-A UBL invoice should not include the InvoiceLine PricingReference", Location: d.Location(c0)})
	}
	// [UBL-CR-549] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:OriginatorParty)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2807 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2807, 293) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-549", Flag: "warning", Message: "[UBL-CR-549]-A UBL invoice should not include the InvoiceLine OriginatorParty", Location: d.Location(c0)})
	}
	// [UBL-CR-550] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Delivery)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2808 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2808, 14) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-550", Flag: "warning", Message: "[UBL-CR-550]-A UBL invoice should not include the InvoiceLine Delivery", Location: d.Location(c0)})
	}
	// [UBL-CR-551] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:PaymentTerms)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2809 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2809, 251) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-551", Flag: "warning", Message: "[UBL-CR-551]-A UBL invoice should not include the InvoiceLine PaymentTerms", Location: d.Location(c0)})
	}
	// [UBL-CR-552] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:AllowanceCharge/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2810 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2810, 15) }), func(n2811 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2811, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-552", Flag: "warning", Message: "[UBL-CR-552]-A UBL invoice should not include the InvoiceLine AllowanceCharge ID", Location: d.Location(c0)})
	}
	// [UBL-CR-553] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:AllowanceCharge/cbc:PrepaidIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2812 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2812, 15) }), func(n2813 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2813, 267) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-553", Flag: "warning", Message: "[UBL-CR-553]-A UBL invoice should not include the InvoiceLine AllowanceCharge PrepaidIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-554] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:AllowanceCharge/cbc:SequenceNumeric)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2814 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2814, 15) }), func(n2815 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2815, 268) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-554", Flag: "warning", Message: "[UBL-CR-554]-A UBL invoice should not include the InvoiceLine AllowanceCharge SequenceNumeric", Location: d.Location(c0)})
	}
	// [UBL-CR-555] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:AllowanceCharge/cbc:AccountingCostCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2816 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2816, 15) }), func(n2817 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2817, 94) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-555", Flag: "warning", Message: "[UBL-CR-555]-A UBL invoice should not include the InvoiceLine AllowanceCharge AccountingCostCode", Location: d.Location(c0)})
	}
	// [UBL-CR-556] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:AllowanceCharge/cbc:AccountingCost)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2818 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2818, 15) }), func(n2819 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2819, 269) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-556", Flag: "warning", Message: "[UBL-CR-556]-A UBL invoice should not include the InvoiceLine AllowanceCharge AccountingCost", Location: d.Location(c0)})
	}
	// [UBL-CR-557] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:AllowanceCharge/cbc:PerUnitAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2820 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2820, 15) }), func(n2821 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2821, 270) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-557", Flag: "warning", Message: "[UBL-CR-557]-A UBL invoice should not include the InvoiceLine AllowanceCharge PerUnitAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-558] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:AllowanceCharge/cac:TaxCategory)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2822 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2822, 15) }), func(n2823 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2823, 20) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-558", Flag: "warning", Message: "[UBL-CR-558]-A UBL invoice should not include the InvoiceLine AllowanceCharge TaxCategory", Location: d.Location(c0)})
	}
	// [UBL-CR-559] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:AllowanceCharge/cac:TaxTotal)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2824 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2824, 15) }), func(n2825 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2825, 45) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-559", Flag: "warning", Message: "[UBL-CR-559]-A UBL invoice should not include the InvoiceLine AllowanceCharge TaxTotal", Location: d.Location(c0)})
	}
	// [UBL-CR-560] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:AllowanceCharge/cac:PaymentMeans)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2826 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2826, 15) }), func(n2827 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2827, 11) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-560", Flag: "warning", Message: "[UBL-CR-560]-A UBL invoice should not include the InvoiceLine AllowanceCharge PaymentMeans", Location: d.Location(c0)})
	}
	// [UBL-CR-561] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:TaxTotal)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2828 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2828, 45) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-561", Flag: "warning", Message: "[UBL-CR-561]-A UBL invoice should not include the InvoiceLine TaxTotal", Location: d.Location(c0)})
	}
	// [UBL-CR-562] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:WithholdingTaxTotal)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2829 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2829, 283) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-562", Flag: "warning", Message: "[UBL-CR-562]-A UBL invoice should not include the InvoiceLine WithholdingTaxTotal", Location: d.Location(c0)})
	}
	// [UBL-CR-563] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cbc:PackQuantity)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2830 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2830, 58) }), func(n2831 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2831, 294) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-563", Flag: "warning", Message: "[UBL-CR-563]-A UBL invoice should not include the InvoiceLine Item PackQuantity", Location: d.Location(c0)})
	}
	// [UBL-CR-564] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cbc:PackSizeNumeric)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2832 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2832, 58) }), func(n2833 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2833, 295) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-564", Flag: "warning", Message: "[UBL-CR-564]-A UBL invoice should not include the InvoiceLine Item PackSizeNumeric", Location: d.Location(c0)})
	}
	// [UBL-CR-565] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cbc:CatalogueIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2834 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2834, 58) }), func(n2835 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2835, 296) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-565", Flag: "warning", Message: "[UBL-CR-565]-A UBL invoice should not include the InvoiceLine Item CatalogueIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-566] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cbc:HazardousRiskIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2836 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2836, 58) }), func(n2837 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2837, 297) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-566", Flag: "warning", Message: "[UBL-CR-566]-A UBL invoice should not include the InvoiceLine Item HazardousRiskIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-567] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cbc:AdditionalInformation)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2838 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2838, 58) }), func(n2839 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2839, 298) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-567", Flag: "warning", Message: "[UBL-CR-567]-A UBL invoice should not include the InvoiceLine Item AdditionalInformation", Location: d.Location(c0)})
	}
	// [UBL-CR-568] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cbc:Keyword)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2840 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2840, 58) }), func(n2841 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2841, 299) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-568", Flag: "warning", Message: "[UBL-CR-568]-A UBL invoice should not include the InvoiceLine Item Keyword", Location: d.Location(c0)})
	}
	// [UBL-CR-569] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cbc:BrandName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2842 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2842, 58) }), func(n2843 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2843, 300) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-569", Flag: "warning", Message: "[UBL-CR-569]-A UBL invoice should not include the InvoiceLine Item BrandName", Location: d.Location(c0)})
	}
	// [UBL-CR-570] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cbc:ModelName)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2844 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2844, 58) }), func(n2845 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2845, 301) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-570", Flag: "warning", Message: "[UBL-CR-570]-A UBL invoice should not include the InvoiceLine Item ModelName", Location: d.Location(c0)})
	}
	// [UBL-CR-571] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:BuyersItemIdentification/cbc:ExtendedID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2846 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2846, 58) }), func(n2847 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2847, 302) }), func(n2848 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2848, 303) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-571", Flag: "warning", Message: "[UBL-CR-571]-A UBL invoice should not include the InvoiceLine Item BuyersItemIdentification ExtendedID", Location: d.Location(c0)})
	}
	// [UBL-CR-572] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:BuyersItemIdentification/cbc:BarcodeSymbologyID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2849 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2849, 58) }), func(n2850 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2850, 302) }), func(n2851 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2851, 304) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-572", Flag: "warning", Message: "[UBL-CR-572]-A UBL invoice should not include the InvoiceLine Item BuyersItemIdentification BarcodeSymbologyID", Location: d.Location(c0)})
	}
	// [UBL-CR-573] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:BuyersItemIdentification/cac:PhysicalAttribute)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2852 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2852, 58) }), func(n2853 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2853, 302) }), func(n2854 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2854, 305) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-573", Flag: "warning", Message: "[UBL-CR-573]-A UBL invoice should not include the InvoiceLine Item BuyersItemIdentification PhysicalAttribute", Location: d.Location(c0)})
	}
	// [UBL-CR-574] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:BuyersItemIdentification/cac:MeasurementDimension)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2855 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2855, 58) }), func(n2856 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2856, 302) }), func(n2857 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2857, 306) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-574", Flag: "warning", Message: "[UBL-CR-574]-A UBL invoice should not include the InvoiceLine Item BuyersItemIdentification MeasurementDimension", Location: d.Location(c0)})
	}
	// [UBL-CR-575] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:BuyersItemIdentification/cac:IssuerParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2858 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2858, 58) }), func(n2859 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2859, 302) }), func(n2860 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2860, 112) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-575", Flag: "warning", Message: "[UBL-CR-575]-A UBL invoice should not include the InvoiceLine Item BuyersItemIdentification IssuerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-576] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:SellersItemIdentification/cbc:ExtendedID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2861 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2861, 58) }), func(n2862 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2862, 307) }), func(n2863 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2863, 303) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-576", Flag: "warning", Message: "[UBL-CR-576]-A UBL invoice should not include the InvoiceLine Item SellersItemIdentification ExtendedID", Location: d.Location(c0)})
	}
	// [UBL-CR-577] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:SellersItemIdentification/cbc:BarcodeSymbologyID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2864 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2864, 58) }), func(n2865 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2865, 307) }), func(n2866 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2866, 304) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-577", Flag: "warning", Message: "[UBL-CR-577]-A UBL invoice should not include the InvoiceLine Item SellersItemIdentification BarcodeSymbologyID", Location: d.Location(c0)})
	}
	// [UBL-CR-578] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:SellersItemIdentification/cac:PhysicalAttribute)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2867 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2867, 58) }), func(n2868 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2868, 307) }), func(n2869 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2869, 305) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-578", Flag: "warning", Message: "[UBL-CR-578]-A UBL invoice should not include the InvoiceLine Item SellersItemIdentification PhysicalAttribute", Location: d.Location(c0)})
	}
	// [UBL-CR-579] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:SellersItemIdentification/cac:MeasurementDimension)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2870 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2870, 58) }), func(n2871 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2871, 307) }), func(n2872 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2872, 306) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-579", Flag: "warning", Message: "[UBL-CR-579]-A UBL invoice should not include the InvoiceLine Item SellersItemIdentification MeasurementDimension", Location: d.Location(c0)})
	}
	// [UBL-CR-580] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:SellersItemIdentification/cac:IssuerParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2873 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2873, 58) }), func(n2874 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2874, 307) }), func(n2875 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2875, 112) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-580", Flag: "warning", Message: "[UBL-CR-580]-A UBL invoice should not include the InvoiceLine Item SellersItemIdentification IssuerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-581] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ManufacturersItemIdentification)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2876 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2876, 58) }), func(n2877 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2877, 308) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-581", Flag: "warning", Message: "[UBL-CR-581]-A UBL invoice should not include the InvoiceLine Item ManufacturersItemIdentification", Location: d.Location(c0)})
	}
	// [UBL-CR-582] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:StandardItemIdentification/cbc:ExtendedID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2878 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2878, 58) }), func(n2879 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2879, 68) }), func(n2880 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2880, 303) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-582", Flag: "warning", Message: "[UBL-CR-582]-A UBL invoice should not include the InvoiceLine Item StandardItemIdentification ExtendedID", Location: d.Location(c0)})
	}
	// [UBL-CR-583] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:StandardItemIdentification/cbc:BarcodeSymbologyID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2881 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2881, 58) }), func(n2882 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2882, 68) }), func(n2883 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2883, 304) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-583", Flag: "warning", Message: "[UBL-CR-583]-A UBL invoice should not include the InvoiceLine Item StandardItemIdentification BarcodeSymbologyID", Location: d.Location(c0)})
	}
	// [UBL-CR-584] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:StandardItemIdentification/cac:PhysicalAttribute)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2884 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2884, 58) }), func(n2885 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2885, 68) }), func(n2886 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2886, 305) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-584", Flag: "warning", Message: "[UBL-CR-584]-A UBL invoice should not include the InvoiceLine Item StandardItemIdentification PhysicalAttribute", Location: d.Location(c0)})
	}
	// [UBL-CR-585] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:StandardItemIdentification/cac:MeasurementDimension)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2887 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2887, 58) }), func(n2888 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2888, 68) }), func(n2889 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2889, 306) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-585", Flag: "warning", Message: "[UBL-CR-585]-A UBL invoice should not include the InvoiceLine Item StandardItemIdentification MeasurementDimension", Location: d.Location(c0)})
	}
	// [UBL-CR-586] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:StandardItemIdentification/cac:IssuerParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2890 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2890, 58) }), func(n2891 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2891, 68) }), func(n2892 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2892, 112) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-586", Flag: "warning", Message: "[UBL-CR-586]-A UBL invoice should not include the InvoiceLine Item StandardItemIdentification IssuerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-587] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:CatalogueItemIdentification)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2893 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2893, 58) }), func(n2894 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2894, 309) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-587", Flag: "warning", Message: "[UBL-CR-587]-A UBL invoice should not include the InvoiceLine Item CatalogueItemIdentification", Location: d.Location(c0)})
	}
	// [UBL-CR-588] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:AdditionalItemIdentification)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2895 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2895, 58) }), func(n2896 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2896, 310) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-588", Flag: "warning", Message: "[UBL-CR-588]-A UBL invoice should not include the InvoiceLine Item AdditionalItemIdentification", Location: d.Location(c0)})
	}
	// [UBL-CR-589] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:CatalogueDocumentReference)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2897 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2897, 58) }), func(n2898 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2898, 311) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-589", Flag: "warning", Message: "[UBL-CR-589]-A UBL invoice should not include the InvoiceLine Item CatalogueDocumentReference", Location: d.Location(c0)})
	}
	// [UBL-CR-590] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ItemSpecificationDocumentReference)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2899 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2899, 58) }), func(n2900 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2900, 312) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-590", Flag: "warning", Message: "[UBL-CR-590]-A UBL invoice should not include the InvoiceLine Item ItemSpecificationDocumentReference", Location: d.Location(c0)})
	}
	// [UBL-CR-591] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:OriginCountry/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2901 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2901, 58) }), func(n2902 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2902, 313) }), func(n2903 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2903, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-591", Flag: "warning", Message: "[UBL-CR-591]-A UBL invoice should not include the InvoiceLine Item OriginCountry Name", Location: d.Location(c0)})
	}
	// [UBL-CR-592] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:CommodityClassification/cbc:NatureCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2904 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2904, 58) }), func(n2905 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2905, 67) }), func(n2906 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2906, 314) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-592", Flag: "warning", Message: "[UBL-CR-592]-A UBL invoice should not include the InvoiceLine Item CommodityClassification NatureCode", Location: d.Location(c0)})
	}
	// [UBL-CR-593] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:CommodityClassification/cbc:CargoTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2907 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2907, 58) }), func(n2908 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2908, 67) }), func(n2909 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2909, 315) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-593", Flag: "warning", Message: "[UBL-CR-593]-A UBL invoice should not include the InvoiceLine Item CommodityClassification CargoTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-594] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:CommodityClassification/cbc:CommodityCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2910 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2910, 58) }), func(n2911 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2911, 67) }), func(n2912 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2912, 316) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-594", Flag: "warning", Message: "[UBL-CR-594]-A UBL invoice should not include the InvoiceLine Item CommodityClassification CommodityCode", Location: d.Location(c0)})
	}
	// [UBL-CR-595] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:TransactionConditions)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2913 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2913, 58) }), func(n2914 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2914, 317) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-595", Flag: "warning", Message: "[UBL-CR-595]-A UBL invoice should not include the InvoiceLine Item TransactionConditions", Location: d.Location(c0)})
	}
	// [UBL-CR-596] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:HazardousItem)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2915 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2915, 58) }), func(n2916 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2916, 318) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-596", Flag: "warning", Message: "[UBL-CR-596]-A UBL invoice should not include the InvoiceLine Item HazardousItem", Location: d.Location(c0)})
	}
	// [UBL-CR-597] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ClassifiedTaxCategory/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2917 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2917, 58) }), func(n2918 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2918, 47) }), func(n2919 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2919, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-597", Flag: "warning", Message: "[UBL-CR-597]-A UBL invoice should not include the InvoiceLine Item ClassifiedTaxCategory Name", Location: d.Location(c0)})
	}
	// [UBL-CR-598] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ClassifiedTaxCategory/cbc:BaseUnitMeasure)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2920 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2920, 58) }), func(n2921 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2921, 47) }), func(n2922 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2922, 271) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-598", Flag: "warning", Message: "[UBL-CR-598]-A UBL invoice should not include the InvoiceLine Item ClassifiedTaxCategory BaseUnitMeasure", Location: d.Location(c0)})
	}
	// [UBL-CR-599] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ClassifiedTaxCategory/cbc:PerUnitAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2923 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2923, 58) }), func(n2924 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2924, 47) }), func(n2925 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2925, 270) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-599", Flag: "warning", Message: "[UBL-CR-599]-A UBL invoice should not include the InvoiceLine Item ClassifiedTaxCategory PerUnitAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-600] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ClassifiedTaxCategory/cbc:TaxExemptionReasonCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2926 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2926, 58) }), func(n2927 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2927, 47) }), func(n2928 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2928, 80) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-600", Flag: "warning", Message: "[UBL-CR-600]-A UBL invoice should not include the InvoiceLine Item ClassifiedTaxCategory TaxExemptionReasonCode", Location: d.Location(c0)})
	}
	// [UBL-CR-601] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ClassifiedTaxCategory/cbc:TaxExemptionReason)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2929 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2929, 58) }), func(n2930 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2930, 47) }), func(n2931 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2931, 79) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-601", Flag: "warning", Message: "[UBL-CR-601]-A UBL invoice should not include the InvoiceLine Item ClassifiedTaxCategory TaxExemptionReason", Location: d.Location(c0)})
	}
	// [UBL-CR-602] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ClassifiedTaxCategory/cbc:TierRange)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2932 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2932, 58) }), func(n2933 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2933, 47) }), func(n2934 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2934, 272) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-602", Flag: "warning", Message: "[UBL-CR-602]-A UBL invoice should not include the InvoiceLine Item ClassifiedTaxCategory TierRange", Location: d.Location(c0)})
	}
	// [UBL-CR-603] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ClassifiedTaxCategory/cbc:TierRatePercent)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2935 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2935, 58) }), func(n2936 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2936, 47) }), func(n2937 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2937, 273) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-603", Flag: "warning", Message: "[UBL-CR-603]-A UBL invoice should not include the InvoiceLine Item ClassifiedTaxCategory TierRatePercent", Location: d.Location(c0)})
	}
	// [UBL-CR-604] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ClassifiedTaxCategory/cac:TaxScheme/cbc:Name)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2938 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2938, 58) }), func(n2939 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2939, 47) }), func(n2940 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2940, 21) }), func(n2941 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2941, 59) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-604", Flag: "warning", Message: "[UBL-CR-604]-A UBL invoice should not include the InvoiceLine Item ClassifiedTaxCategory TaxScheme Name", Location: d.Location(c0)})
	}
	// [UBL-CR-605] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ClassifiedTaxCategory/cac:TaxScheme/cbc:TaxTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2942 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2942, 58) }), func(n2943 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2943, 47) }), func(n2944 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2944, 21) }), func(n2945 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2945, 171) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-605", Flag: "warning", Message: "[UBL-CR-605]-A UBL invoice should not include the InvoiceLine Item ClassifiedTaxCategory TaxScheme TaxTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-606] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ClassifiedTaxCategory/cac:TaxScheme/cbc:CurrencyCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2946 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2946, 58) }), func(n2947 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2947, 47) }), func(n2948 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2948, 21) }), func(n2949 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2949, 172) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-606", Flag: "warning", Message: "[UBL-CR-606]-A UBL invoice should not include the InvoiceLine Item ClassifiedTaxCategory TaxScheme CurrencyCode", Location: d.Location(c0)})
	}
	// [UBL-CR-607] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ClassifiedTaxCategory/cac:TaxScheme/cac:JurisdictionRegionAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2950 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2950, 58) }), func(n2951 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2951, 47) }), func(n2952 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2952, 21) }), func(n2953 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2953, 173) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-607", Flag: "warning", Message: "[UBL-CR-607]-A UBL invoice should not include the InvoiceLine Item ClassifiedTaxCategory TaxScheme JurisdictionRegionAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-608] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:AdditionalItemProperty/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2954 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2954, 58) }), func(n2955 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2955, 64) }), func(n2956 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2956, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-608", Flag: "warning", Message: "[UBL-CR-608]-A UBL invoice should not include the InvoiceLine Item AdditionalItemProperty ID", Location: d.Location(c0)})
	}
	// [UBL-CR-609] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:AdditionalItemProperty/cbc:NameCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2957 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2957, 58) }), func(n2958 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2958, 64) }), func(n2959 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2959, 319) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-609", Flag: "warning", Message: "[UBL-CR-609]-A UBL invoice should not include the InvoiceLine Item AdditionalItemProperty NameCode", Location: d.Location(c0)})
	}
	// [UBL-CR-610] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:AdditionalItemProperty/cbc:TestMethod)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2960 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2960, 58) }), func(n2961 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2961, 64) }), func(n2962 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2962, 320) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-610", Flag: "warning", Message: "[UBL-CR-610]-A UBL invoice should not include the InvoiceLine Item AdditionalItemProperty TestMethod", Location: d.Location(c0)})
	}
	// [UBL-CR-611] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:AdditionalItemProperty/cbc:ValueQuantity)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2963 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2963, 58) }), func(n2964 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2964, 64) }), func(n2965 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2965, 321) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-611", Flag: "warning", Message: "[UBL-CR-611]-A UBL invoice should not include the InvoiceLine Item AdditionalItemProperty ValueQuantity", Location: d.Location(c0)})
	}
	// [UBL-CR-612] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:AdditionalItemProperty/cbc:ValueQualifier)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2966 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2966, 58) }), func(n2967 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2967, 64) }), func(n2968 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2968, 322) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-612", Flag: "warning", Message: "[UBL-CR-612]-A UBL invoice should not include the InvoiceLine Item AdditionalItemProperty ValueQualifier", Location: d.Location(c0)})
	}
	// [UBL-CR-613] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:AdditionalItemProperty/cbc:ImportanceCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2969 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2969, 58) }), func(n2970 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2970, 64) }), func(n2971 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2971, 323) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-613", Flag: "warning", Message: "[UBL-CR-613]-A UBL invoice should not include the InvoiceLine Item AdditionalItemProperty ImportanceCode", Location: d.Location(c0)})
	}
	// [UBL-CR-614] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:AdditionalItemProperty/cbc:ListValue)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2972 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2972, 58) }), func(n2973 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2973, 64) }), func(n2974 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2974, 324) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-614", Flag: "warning", Message: "[UBL-CR-614]-A UBL invoice should not include the InvoiceLine Item AdditionalItemProperty ListValue", Location: d.Location(c0)})
	}
	// [UBL-CR-615] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:AdditionalItemProperty/cac:UsabilityPeriod)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2975 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2975, 58) }), func(n2976 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2976, 64) }), func(n2977 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2977, 325) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-615", Flag: "warning", Message: "[UBL-CR-615]-A UBL invoice should not include the InvoiceLine Item AdditionalItemProperty UsabilityPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-616] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:AdditionalItemProperty/cac:ItemPropertyGroup)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2978 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2978, 58) }), func(n2979 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2979, 64) }), func(n2980 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2980, 326) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-616", Flag: "warning", Message: "[UBL-CR-616]-A UBL invoice should not include the InvoiceLine Item AdditionalItemProperty ItemPropertyGroup", Location: d.Location(c0)})
	}
	// [UBL-CR-617] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:AdditionalItemProperty/cac:RangeDimension)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2981 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2981, 58) }), func(n2982 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2982, 64) }), func(n2983 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2983, 327) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-617", Flag: "warning", Message: "[UBL-CR-617]-A UBL invoice should not include the InvoiceLine Item AdditionalItemProperty RangeDimension", Location: d.Location(c0)})
	}
	// [UBL-CR-618] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:AdditionalItemProperty/cac:ItemPropertyRange)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2984 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2984, 58) }), func(n2985 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2985, 64) }), func(n2986 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2986, 328) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-618", Flag: "warning", Message: "[UBL-CR-618]-A UBL invoice should not include the InvoiceLine Item AdditionalItemProperty ItemPropertyRange", Location: d.Location(c0)})
	}
	// [UBL-CR-619] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ManufacturerParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2987 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2987, 58) }), func(n2988 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2988, 329) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-619", Flag: "warning", Message: "[UBL-CR-619]-A UBL invoice should not include the InvoiceLine Item ManufacturerParty", Location: d.Location(c0)})
	}
	// [UBL-CR-620] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:InformationContentProviderParty)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2989 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2989, 58) }), func(n2990 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2990, 330) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-620", Flag: "warning", Message: "[UBL-CR-620]-A UBL invoice should not include the InvoiceLine Item InformationContentProviderParty", Location: d.Location(c0)})
	}
	// [UBL-CR-621] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:OriginAddress)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2991 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2991, 58) }), func(n2992 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2992, 331) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-621", Flag: "warning", Message: "[UBL-CR-621]-A UBL invoice should not include the InvoiceLine Item OriginAddress", Location: d.Location(c0)})
	}
	// [UBL-CR-622] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:ItemInstance)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2993 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2993, 58) }), func(n2994 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2994, 332) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-622", Flag: "warning", Message: "[UBL-CR-622]-A UBL invoice should not include the InvoiceLine Item ItemInstance", Location: d.Location(c0)})
	}
	// [UBL-CR-623] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:Certificate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2995 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2995, 58) }), func(n2996 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2996, 333) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-623", Flag: "warning", Message: "[UBL-CR-623]-A UBL invoice should not include the InvoiceLine Item Certificate", Location: d.Location(c0)})
	}
	// [UBL-CR-624] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Item/cac:Dimension)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2997 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2997, 58) }), func(n2998 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2998, 334) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-624", Flag: "warning", Message: "[UBL-CR-624]-A UBL invoice should not include the InvoiceLine Item Dimension", Location: d.Location(c0)})
	}
	// [UBL-CR-625] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cbc:PriceChangeReason)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n2999 rt.Node) iter.Seq[rt.Node] { return ix.Children(n2999, 60) }), func(n3000 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3000, 335) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-625", Flag: "warning", Message: "[UBL-CR-625]-A UBL invoice should not include the InvoiceLine Item Price PriceChangeReason", Location: d.Location(c0)})
	}
	// [UBL-CR-626] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cbc:PriceTypeCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3001 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3001, 60) }), func(n3002 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3002, 336) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-626", Flag: "warning", Message: "[UBL-CR-626]-A UBL invoice should not include the InvoiceLine Item Price PriceTypeCode", Location: d.Location(c0)})
	}
	// [UBL-CR-627] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cbc:PriceType)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3003 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3003, 60) }), func(n3004 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3004, 337) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-627", Flag: "warning", Message: "[UBL-CR-627]-A UBL invoice should not include the InvoiceLine Item Price PriceType", Location: d.Location(c0)})
	}
	// [UBL-CR-628] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cbc:OrderableUnitFactorRate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3005 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3005, 60) }), func(n3006 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3006, 338) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-628", Flag: "warning", Message: "[UBL-CR-628]-A UBL invoice should not include the InvoiceLine Item Price OrderableUnitFactorRate", Location: d.Location(c0)})
	}
	// [UBL-CR-629] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cbc:ValidityPeriod)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3007 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3007, 60) }), func(n3008 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3008, 339) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-629", Flag: "warning", Message: "[UBL-CR-629]-A UBL invoice should not include the InvoiceLine Item Price ValidityPeriod", Location: d.Location(c0)})
	}
	// [UBL-CR-630] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cbc:PriceList)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3009 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3009, 60) }), func(n3010 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3010, 340) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-630", Flag: "warning", Message: "[UBL-CR-630]-A UBL invoice should not include the InvoiceLine Item Price PriceList", Location: d.Location(c0)})
	}
	// [UBL-CR-632] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:AllowanceCharge/cbc:ID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3011 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3011, 60) }), func(n3012 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3012, 15) }), func(n3013 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3013, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-632", Flag: "warning", Message: "[UBL-CR-632]-A UBL invoice should not include the InvoiceLine Item Price AllowanceCharge ID", Location: d.Location(c0)})
	}
	// [UBL-CR-633] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:AllowanceCharge/cbc:AllowanceChargeReasonCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3014 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3014, 60) }), func(n3015 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3015, 15) }), func(n3016 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3016, 23) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-633", Flag: "warning", Message: "[UBL-CR-633]-A UBL invoice should not include the InvoiceLine Item Price AllowanceCharge AllowanceChargeReasonCode", Location: d.Location(c0)})
	}
	// [UBL-CR-634] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:AllowanceCharge/cbc:AllowanceChargeReason)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3017 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3017, 60) }), func(n3018 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3018, 15) }), func(n3019 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3019, 22) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-634", Flag: "warning", Message: "[UBL-CR-634]-A UBL invoice should not include the InvoiceLine Item Price AllowanceCharge AllowanceChargeReason", Location: d.Location(c0)})
	}
	// [UBL-CR-635] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:AllowanceCharge/cbc:MultiplierFactorNumeric)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3020 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3020, 60) }), func(n3021 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3021, 15) }), func(n3022 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3022, 341) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-635", Flag: "warning", Message: "[UBL-CR-635]-A UBL invoice should not include the InvoiceLine Item Price AllowanceCharge MultiplierFactorNumeric", Location: d.Location(c0)})
	}
	// [UBL-CR-636] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:AllowanceCharge/cbc:PrepaidIndicator)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3023 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3023, 60) }), func(n3024 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3024, 15) }), func(n3025 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3025, 267) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-636", Flag: "warning", Message: "[UBL-CR-636]-A UBL invoice should not include the InvoiceLine Item Price AllowanceCharge PrepaidIndicator", Location: d.Location(c0)})
	}
	// [UBL-CR-637] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:AllowanceCharge/cbc:SequenceNumeric)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3026 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3026, 60) }), func(n3027 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3027, 15) }), func(n3028 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3028, 268) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-637", Flag: "warning", Message: "[UBL-CR-637]-A UBL invoice should not include the InvoiceLine Item Price AllowanceCharge SequenceNumeric", Location: d.Location(c0)})
	}
	// [UBL-CR-638] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:AllowanceCharge/cbc:AccountingCostCode)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3029 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3029, 60) }), func(n3030 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3030, 15) }), func(n3031 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3031, 94) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-638", Flag: "warning", Message: "[UBL-CR-638]-A UBL invoice should not include the InvoiceLine Item Price AllowanceCharge AccountingCostCode", Location: d.Location(c0)})
	}
	// [UBL-CR-639] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:AllowanceCharge/cbc:AccountingCost)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3032 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3032, 60) }), func(n3033 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3033, 15) }), func(n3034 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3034, 269) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-639", Flag: "warning", Message: "[UBL-CR-639]-A UBL invoice should not include the InvoiceLine Item Price AllowanceCharge AccountingCost", Location: d.Location(c0)})
	}
	// [UBL-CR-640] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:AllowanceCharge/cbc:PerUnitAmount)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3035 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3035, 60) }), func(n3036 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3036, 15) }), func(n3037 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3037, 270) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-640", Flag: "warning", Message: "[UBL-CR-640]-A UBL invoice should not include the InvoiceLine Item Price AllowanceCharge PerUnitAmount", Location: d.Location(c0)})
	}
	// [UBL-CR-641] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:AllowanceCharge/cac:TaxCategory)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3038 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3038, 60) }), func(n3039 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3039, 15) }), func(n3040 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3040, 20) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-641", Flag: "warning", Message: "[UBL-CR-641]-A UBL invoice should not include the InvoiceLine Item Price AllowanceCharge TaxCategory", Location: d.Location(c0)})
	}
	// [UBL-CR-642] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:AllowanceCharge/cac:TaxTotal)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3041 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3041, 60) }), func(n3042 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3042, 15) }), func(n3043 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3043, 45) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-642", Flag: "warning", Message: "[UBL-CR-642]-A UBL invoice should not include the InvoiceLine Item Price AllowanceCharge TaxTotal", Location: d.Location(c0)})
	}
	// [UBL-CR-643] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:AllowanceCharge/cac:PaymentMeans)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3044 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3044, 60) }), func(n3045 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3045, 15) }), func(n3046 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3046, 11) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-643", Flag: "warning", Message: "[UBL-CR-643]-A UBL invoice should not include the InvoiceLine Item Price AllowanceCharge PaymentMeans", Location: d.Location(c0)})
	}
	// [UBL-CR-644] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:Price/cac:PricingExchangeRate)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3047 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3047, 60) }), func(n3048 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3048, 275) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-644", Flag: "warning", Message: "[UBL-CR-644]-A UBL invoice should not include the InvoiceLine Item Price PricingExchangeRate", Location: d.Location(c0)})
	}
	// [UBL-CR-645] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:DeliveryTerms)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3049 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3049, 220) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-645", Flag: "warning", Message: "[UBL-CR-645]-A UBL invoice should not include the InvoiceLine DeliveryTerms", Location: d.Location(c0)})
	}
	// [UBL-CR-646] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:SubInvoiceLine)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3050 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3050, 342) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-646", Flag: "warning", Message: "[UBL-CR-646]-A UBL invoice should not include the InvoiceLine SubInvoiceLine", Location: d.Location(c0)})
	}
	// [UBL-CR-647] not((cac:InvoiceLine|cac:CreditNoteLine)/cac:ItemPriceExtension)
	if !(!rt.Exists(rt.FlatMap(rt.Chain(ix.Children(c0, 30), ix.Children(c0, 31)), func(n3051 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3051, 343) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-647", Flag: "warning", Message: "[UBL-CR-647]-A UBL invoice should not include the InvoiceLine ItemPriceExtension", Location: d.Location(c0)})
	}
	// [UBL-CR-648] not(cbc:CustomizationID/@schemeID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 36), func(n3052 rt.Node) iter.Seq[string] { return d.AttrSeq(n3052, "", "schemeID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-648", Flag: "warning", Message: "[UBL-CR-648]-A UBL invoice should not include the CustomizationID scheme identifier", Location: d.Location(c0)})
	}
	// [UBL-CR-649] not(cbc:ProfileID/@schemeID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 344), func(n3053 rt.Node) iter.Seq[string] { return d.AttrSeq(n3053, "", "schemeID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-649", Flag: "warning", Message: "[UBL-CR-649]-A UBL invoice should not include the ProfileID scheme identifier", Location: d.Location(c0)})
	}
	// [UBL-CR-650] not(cbc:ID/@schemeID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 2), func(n3054 rt.Node) iter.Seq[string] { return d.AttrSeq(n3054, "", "schemeID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-650", Flag: "warning", Message: "[UBL-CR-650]-A UBL invoice shall not include the Invoice ID scheme identifier", Location: d.Location(c0)})
	}
	// [UBL-CR-651] not(cbc:SalesOrderID/@schemeID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 345), func(n3055 rt.Node) iter.Seq[string] { return d.AttrSeq(n3055, "", "schemeID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-651", Flag: "warning", Message: "[UBL-CR-651]-A UBL invoice should not include the SalesOrderID scheme identifier", Location: d.Location(c0)})
	}
	// [UBL-CR-652] not(//cac:PartyTaxScheme/cbc:CompanyID/@schemeID)
	if !(!rt.Exists(g.h175())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-652", Flag: "warning", Message: "[UBL-CR-652]-A UBL invoice should not include the PartyTaxScheme CompanyID scheme identifier", Location: d.Location(c0)})
	}
	// [UBL-CR-653] not(cac:PaymentMeans/cbc:PaymentID/@schemeID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n3058 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3058, 346) }), func(n3059 rt.Node) iter.Seq[string] { return d.AttrSeq(n3059, "", "schemeID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-653", Flag: "warning", Message: "[UBL-CR-653]-A UBL invoice should not include the PaymentID scheme identifier", Location: d.Location(c0)})
	}
	// [UBL-CR-654] not(cac:PaymentMeans/cac:PayeeFinancialAccount/cbc:ID/@schemeID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n3060 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3060, 73) }), func(n3061 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3061, 2) }), func(n3062 rt.Node) iter.Seq[string] { return d.AttrSeq(n3062, "", "schemeID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-654", Flag: "warning", Message: "[UBL-CR-654]-A UBL invoice should not include the PayeeFinancialAccount scheme identifier", Location: d.Location(c0)})
	}
	// [UBL-CR-655] not(cac:PaymentMeans/cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch/cbc:ID/@schemeID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n3063 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3063, 73) }), func(n3064 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3064, 238) }), func(n3065 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3065, 2) }), func(n3066 rt.Node) iter.Seq[string] { return d.AttrSeq(n3066, "", "schemeID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-655", Flag: "warning", Message: "[UBL-CR-655]-A UBL invoice shall not include the FinancialInstitutionBranch ID scheme identifier", Location: d.Location(c0)})
	}
	// [UBL-CR-656] not(cbc:InvoiceTypeCode/@listID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 38), func(n3067 rt.Node) iter.Seq[string] { return d.AttrSeq(n3067, "", "listID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-656", Flag: "warning", Message: "[UBL-CR-656]-A UBL invoice should not include the InvoiceTypeCode listID", Location: d.Location(c0)})
	}
	// [UBL-CR-657] not(cbc:DocumentCurrencyCode/@listID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 40), func(n3068 rt.Node) iter.Seq[string] { return d.AttrSeq(n3068, "", "listID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-657", Flag: "warning", Message: "[UBL-CR-657]-A UBL invoice should not include the DocumentCurrencyCode listID", Location: d.Location(c0)})
	}
	// [UBL-CR-658] not(cbc:TaxCurrencyCode/@listID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 44), func(n3069 rt.Node) iter.Seq[string] { return d.AttrSeq(n3069, "", "listID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-658", Flag: "warning", Message: "[UBL-CR-658]-A UBL invoice should not include the TaxCurrencyCode listID", Location: d.Location(c0)})
	}
	// [UBL-CR-659] not(cac:AdditionalDocumentReference/cbc:DocumentTypeCode/@listID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 1), func(n3070 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3070, 83) }), func(n3071 rt.Node) iter.Seq[string] { return d.AttrSeq(n3071, "", "listID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-659", Flag: "warning", Message: "[UBL-CR-659]-A UBL invoice shall not include the AdditionalDocumentReference DocumentTypeCode listID", Location: d.Location(c0)})
	}
	// [UBL-CR-660] not(//cac:Country/cbc:IdentificationCode/@listID)
	if !(!rt.Exists(g.h176())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-660", Flag: "warning", Message: "[UBL-CR-660]-A UBL invoice should not include the Country Identification code listID", Location: d.Location(c0)})
	}
	// [UBL-CR-661] not(cac:PaymentMeans/cbc:PaymentMeansCode/@listID)
	if !(!rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n3074 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3074, 74) }), func(n3075 rt.Node) iter.Seq[string] { return d.AttrSeq(n3075, "", "listID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-661", Flag: "warning", Message: "[UBL-CR-661]-A UBL invoice should not include the PaymentMeansCode listID", Location: d.Location(c0)})
	}
	// [UBL-CR-662] not(//cbc:AllowanceChargeReasonCode/@listID)
	if !(!rt.Exists(g.h177())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-662", Flag: "warning", Message: "[UBL-CR-662]-A UBL invoice should not include the AllowanceChargeReasonCode listID", Location: d.Location(c0)})
	}
	// [UBL-CR-663] not(//@unitCodeListID)
	if !(!rt.Exists(g.h178())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-663", Flag: "warning", Message: "[UBL-CR-663]-A UBL invoice should not include the unitCodeListID", Location: d.Location(c0)})
	}
	// [UBL-CR-664] not(//cac:FinancialInstitution)
	if !(!rt.Exists(g.h179())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-664", Flag: "warning", Message: "[UBL-CR-664]-A UBL invoice should not include the FinancialInstitutionBranch FinancialInstitution", Location: d.Location(c0)})
	}
	// [UBL-CR-665] not(//cac:AdditionalDocumentReference[cbc:DocumentTypeCode != '130' or not(cbc:DocumentTypeCode)]/cbc:ID/@schemeID)
	if !(!rt.Exists(g.h180())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-665", Flag: "warning", Message: "[UBL-CR-665]-A UBL invoice should not include the AdditionalDocumentReference ID schemeID unless the DocumentTypeCode equals '130'", Location: d.Location(c0)})
	}
	// [UBL-CR-666] not(//cac:AdditionalDocumentReference[cbc:DocumentTypeCode = '130']/cac:Attachment)
	if !(!rt.Exists(g.h181())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-666", Flag: "fatal", Message: "[UBL-CR-666]-A UBL invoice shall not include an AdditionalDocumentReference simultaneously referring an Invoice Object Identifier and an Attachment", Location: d.Location(c0)})
	}
	// [UBL-CR-667] not(//cac:BuyersItemIdentification/cbc:ID/@schemeID)
	if !(!rt.Exists(g.h182())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-667", Flag: "warning", Message: "[UBL-CR-667]-A UBL invoice should not include a Buyer Item Identification schemeID", Location: d.Location(c0)})
	}
	// [UBL-CR-668] not(//cac:SellersItemIdentification/cbc:ID/@schemeID)
	if !(!rt.Exists(g.h183())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-668", Flag: "warning", Message: "[UBL-CR-668]-A UBL invoice should not include a Sellers Item Identification schemeID", Location: d.Location(c0)})
	}
	// [UBL-CR-669] not(//cac:Price/cac:AllowanceCharge/cbc:AllowanceChargeReasonCode)
	if !(!rt.Exists(g.h184())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-669", Flag: "warning", Message: "[UBL-CR-669]-A UBL invoice should not include a Price Allowance Reason Code", Location: d.Location(c0)})
	}
	// [UBL-CR-670] not(//cac:Price/cac:AllowanceCharge/cbc:AllowanceChargeReason)
	if !(!rt.Exists(g.h185())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-670", Flag: "warning", Message: "[UBL-CR-670]-A UBL invoice should not include a Price Allowance Reason", Location: d.Location(c0)})
	}
	// [UBL-CR-671] not(//cac:Price/cac:AllowanceCharge/cbc:MultiplierFactorNumeric)
	if !(!rt.Exists(g.h186())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-671", Flag: "warning", Message: "[UBL-CR-671]-A UBL invoice should not include a Price Allowance Multiplier Factor", Location: d.Location(c0)})
	}
	// [UBL-CR-672] not(cbc:CreditNoteTypeCode/@listID)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 39), func(n3093 rt.Node) iter.Seq[string] { return d.AttrSeq(n3093, "", "listID") }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-672", Flag: "warning", Message: "[UBL-CR-672]-A UBL credit note should not include the CreditNoteTypeCode listID", Location: d.Location(c0)})
	}
	// [UBL-CR-673] not(//cac:AdditionalDocumentReference[cbc:DocumentTypeCode  = '130']/cbc:DocumentDescription)
	if !(!rt.Exists(g.h187())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-673", Flag: "fatal", Message: "[UBL-CR-673]-A UBL invoice shall not include an AdditionalDocumentReference simultaneously referring an Invoice Object Identifier and an Document Description", Location: d.Location(c0)})
	}
	// [UBL-CR-674] not(//cbc:PrimaryAccountNumberID/@schemeID)
	if !(!rt.Exists(g.h188())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-674", Flag: "warning", Message: "[UBL-CR-674]-A UBL invoice should not include the PrimaryAccountNumberID schemeID", Location: d.Location(c0)})
	}
	// [UBL-CR-675] not(//cac:CardAccount/cbc:NetworkID/@schemeID)
	if !(!rt.Exists(g.h189())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-675", Flag: "warning", Message: "[UBL-CR-675]-A UBL invoice should not include the NetworkID schemeID", Location: d.Location(c0)})
	}
	// [UBL-CR-676] not(//cac:PaymentMandate/cbc:ID/@schemeID)
	if !(!rt.Exists(g.h190())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-676", Flag: "warning", Message: "[UBL-CR-676]-A UBL invoice should not include the PaymentMandate/ID schemeID", Location: d.Location(c0)})
	}
	// [UBL-CR-677] not(//cac:PaymentMandate/cac:PayerFinancialAccount/cbc:ID/@schemeID)
	if !(!rt.Exists(g.h191())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-677", Flag: "warning", Message: "[UBL-CR-677]-A UBL invoice should not include the PayerFinancialAccount/ID schemeID", Location: d.Location(c0)})
	}
	// [UBL-CR-678] not(//cac:TaxCategory/cbc:ID/@schemeID)
	if !(!rt.Exists(g.h192())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-678", Flag: "warning", Message: "[UBL-CR-678]-A UBL invoice should not include the TaxCategory/ID schemeID", Location: d.Location(c0)})
	}
	// [UBL-CR-679] not(//cac:ClassifiedTaxCategory/cbc:ID/@schemeID)
	if !(!rt.Exists(g.h193())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-679", Flag: "warning", Message: "[UBL-CR-679]-A UBL invoice should not include the ClassifiedTaxCategory/ID schemeID", Location: d.Location(c0)})
	}
	// [UBL-CR-680] not(//cac:PaymentMeans/cac:PayerFinancialAccount)
	if !(!rt.Exists(g.h194())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-680", Flag: "warning", Message: "[UBL-CR-680]-A UBL invoice should not include the PaymentMeans/PayerFinancialAccount", Location: d.Location(c0)})
	}
	// [UBL-CR-681] not(cac:PaymentMeans/cbc:InstructionNote)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 11), func(n3109 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3109, 348) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-681", Flag: "warning", Message: "[UBL-CR-681]-A UBL invoice should not include the PaymentMeans InstructionNote", Location: d.Location(c0)})
	}
	// [UBL-CR-682] not(cac:Delivery/cac:DeliveryAddress)
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 14), func(n3110 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3110, 349) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-CR-682", Flag: "warning", Message: "[UBL-CR-682]-A UBL invoice should not include the Delivery DeliveryAddress", Location: d.Location(c0)})
	}
	// [UBL-DT-08] not(//@schemeName)
	if !(!rt.Exists(g.h195())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-08", Flag: "warning", Message: "[UBL-DT-08]-Scheme name attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-09] not(//@schemeAgencyName)
	if !(!rt.Exists(g.h196())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-09", Flag: "warning", Message: "[UBL-DT-09]-Scheme agency name attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-10] not(//@schemeDataURI)
	if !(!rt.Exists(g.h197())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-10", Flag: "warning", Message: "[UBL-DT-10]-Scheme data uri attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-11] not(//@schemeURI)
	if !(!rt.Exists(g.h198())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-11", Flag: "warning", Message: "[UBL-DT-11]-Scheme uri attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-12] not(//@format)
	if !(!rt.Exists(g.h199())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-12", Flag: "warning", Message: "[UBL-DT-12]-Format attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-13] not(//@unitCodeListIdentifier)
	if !(!rt.Exists(g.h200())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-13", Flag: "warning", Message: "[UBL-DT-13]-Unit code list identifier attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-14] not(//@unitCodeListAgencyIdentifier)
	if !(!rt.Exists(g.h201())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-14", Flag: "warning", Message: "[UBL-DT-14]-Unit code list agency identifier attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-15] not(//@unitCodeListAgencyName)
	if !(!rt.Exists(g.h202())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-15", Flag: "warning", Message: "[UBL-DT-15]-Unit code list agency name attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-16] not(//@listAgencyName)
	if !(!rt.Exists(g.h203())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-16", Flag: "warning", Message: "[UBL-DT-16]-List agency name attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-17] not(//@listName)
	if !(!rt.Exists(g.h204())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-17", Flag: "warning", Message: "[UBL-DT-17]-List name attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-18] count(//@name) - count(//cbc:PaymentMeansCode/@name) <= 0
	if !(rt.CmpNum(rt.Sub(rt.Count(g.h205()), rt.Count(g.h206())), rt.DecInt(0), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-18", Flag: "warning", Message: "[UBL-DT-18]-Name attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-19] not(//@languageID)
	if !(!rt.Exists(g.h207())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-19", Flag: "warning", Message: "[UBL-DT-19]-Language identifier attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-20] not(//@listURI)
	if !(!rt.Exists(g.h208())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-20", Flag: "warning", Message: "[UBL-DT-20]-List uri attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-21] not(//@listSchemeURI)
	if !(!rt.Exists(g.h209())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-21", Flag: "warning", Message: "[UBL-DT-21]-List scheme uri attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-22] not(//@languageLocaleID)
	if !(!rt.Exists(g.h210())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-22", Flag: "warning", Message: "[UBL-DT-22]-Language local identifier attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-23] not(//@uri)
	if !(!rt.Exists(g.h211())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-23", Flag: "warning", Message: "[UBL-DT-23]-Uri attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-24] not(//@currencyCodeListVersionID)
	if !(!rt.Exists(g.h212())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-24", Flag: "warning", Message: "[UBL-DT-24]-Currency code list version id should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-25] not(//@characterSetCode)
	if !(!rt.Exists(g.h213())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-25", Flag: "warning", Message: "[UBL-DT-25]-CharacterSetCode attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-26] not(//@encodingCode)
	if !(!rt.Exists(g.h214())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-26", Flag: "warning", Message: "[UBL-DT-26]-EncodingCode attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-27] not(//@schemeAgencyID)
	if !(!rt.Exists(g.h215())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-27", Flag: "warning", Message: "[UBL-DT-27]-Scheme Agency ID attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-DT-28] not(//@listAgencyID)
	if !(!rt.Exists(g.h216())) {
		*out = append(*out, rt.ValidationError{ID: "UBL-DT-28", Flag: "warning", Message: "[UBL-DT-28]-List Agency ID attribute should not be present", Location: d.Location(c0)})
	}
	// [UBL-SR-01] (count(cac:ContractDocumentReference/cbc:ID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 124), func(n3133 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3133, 2) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-01", Flag: "fatal", Message: "[UBL-SR-01]-Contract identifier shall occur maximum once.", Location: d.Location(c0)})
	}
	// [UBL-SR-02] (count(cac:ReceiptDocumentReference/cbc:ID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 121), func(n3134 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3134, 2) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-02", Flag: "fatal", Message: "[UBL-SR-02]-Receive advice identifier shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-03] (count(cac:DespatchDocumentReference/cbc:ID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 120), func(n3135 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3135, 2) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-03", Flag: "fatal", Message: "[UBL-SR-03]-Despatch advice identifier shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-04] (count(cac:AdditionalDocumentReference[cbc:DocumentTypeCode='130']/cbc:ID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.Filter(ix.Children(c0, 1), func(p3136 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p3136, 83)), "130", rt.Eq) }), func(n3137 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3137, 2) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-04", Flag: "fatal", Message: "[UBL-SR-04]-Invoice object identifier shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-05] (count(cac:PaymentTerms/cbc:Note) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 251), func(n3138 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3138, 69) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-05", Flag: "fatal", Message: "[UBL-SR-05]-Payment terms shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-08] (count(cac:InvoicePeriod) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 53)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-08", Flag: "fatal", Message: "[UBL-SR-08]-Invoice period shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-09] (count(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:RegistrationName) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n3139 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3139, 4) }), func(n3140 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3140, 42) }), func(n3141 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3141, 43) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-09", Flag: "fatal", Message: "[UBL-SR-09]-Seller name shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-10] (count(cac:AccountingSupplierParty/cac:Party/cac:PartyName/cbc:Name) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n3142 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3142, 4) }), func(n3143 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3143, 71) }), func(n3144 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3144, 59) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-10", Flag: "fatal", Message: "[UBL-SR-10]-Seller trader name shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-11] (count(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n3145 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3145, 4) }), func(n3146 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3146, 42) }), func(n3147 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3147, 50) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-11", Flag: "fatal", Message: "[UBL-SR-11]-Seller legal registration identifier shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-12] (count(cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/upper-case(cbc:ID)='VAT']/cbc:CompanyID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n3148 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3148, 4) }), func(n3149 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n3149, 49), func(p3150 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p3150, 21), func(m3151 rt.Node) string { return rt.UpperCase(d.FirstString(ix.Children(m3151, 2))) }), "VAT", rt.Eq)
		})
	}), func(n3152 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3152, 50) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-12", Flag: "fatal", Message: "[UBL-SR-12]-Seller VAT identifier shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-13] (count(cac:AccountingSupplierParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/upper-case(cbc:ID)!='VAT']/cbc:CompanyID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n3153 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3153, 4) }), func(n3154 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n3154, 49), func(p3155 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p3155, 21), func(m3156 rt.Node) string { return rt.UpperCase(d.FirstString(ix.Children(m3156, 2))) }), "VAT", rt.Ne)
		})
	}), func(n3157 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3157, 50) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-13", Flag: "fatal", Message: "[UBL-SR-13]-Seller tax registration shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-14] (count(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyLegalForm) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n3158 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3158, 4) }), func(n3159 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3159, 42) }), func(n3160 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3160, 196) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-14", Flag: "fatal", Message: "[UBL-SR-14]-Seller additional legal information shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-15] (count(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:RegistrationName) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n3161 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3161, 4) }), func(n3162 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3162, 42) }), func(n3163 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3163, 43) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-15", Flag: "fatal", Message: "[UBL-SR-15]-Buyer name shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-16] (count(cac:AccountingCustomerParty/cac:Party/cac:PartyIdentification/cbc:ID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n3164 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3164, 4) }), func(n3165 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3165, 72) }), func(n3166 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3166, 2) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-16", Flag: "fatal", Message: "[UBL-SR-16]-Buyer identifier shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-17] (count(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity/cbc:CompanyID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n3167 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3167, 4) }), func(n3168 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3168, 42) }), func(n3169 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3169, 50) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-17", Flag: "fatal", Message: "[UBL-SR-17]-Buyer legal registration identifier shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-18] (count(cac:AccountingCustomerParty/cac:Party/cac:PartyTaxScheme[cac:TaxScheme/upper-case(cbc:ID)='VAT']/cbc:CompanyID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n3170 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3170, 4) }), func(n3171 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n3171, 49), func(p3172 rt.Node) bool {
			return rt.AnyStr(rt.Map(ix.Children(p3172, 21), func(m3173 rt.Node) string { return rt.UpperCase(d.FirstString(ix.Children(m3173, 2))) }), "VAT", rt.Eq)
		})
	}), func(n3174 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3174, 50) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-18", Flag: "fatal", Message: "[UBL-SR-18]-Buyer VAT identifier shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-24] (count(cac:Delivery) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 14)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-24", Flag: "fatal", Message: "[UBL-SR-24]-Deliver to information shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-29] (count(//cac:PartyIdentification/cbc:ID[upper-case(@schemeID) = 'SEPA']) <= 1)
	if !(rt.CmpNum(rt.Count(g.h217()), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-29", Flag: "fatal", Message: "[UBL-SR-29]-Bank creditor reference shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-39] (count(cac:ProjectReference/cbc:ID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 135), func(n3177 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3177, 2) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-39", Flag: "fatal", Message: "[UBL-SR-39]-Project reference shall occur maximum once.", Location: d.Location(c0)})
	}
	// [UBL-SR-40] (count(cac:AccountingCustomerParty/cac:Party/cac:PartyName/cbc:Name) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n3178 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3178, 4) }), func(n3179 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3179, 71) }), func(n3180 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3180, 59) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-40", Flag: "fatal", Message: "[UBL-SR-40]-Buyer trade name shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-44] count(distinct-values(//cbc:PaymentID)) <= 1
	if !(rt.CmpNum(rt.Count(rt.Distinct(d.Strings(g.h218()))), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-44", Flag: "fatal", Message: "[UBL-SR-44]-An Invoice may only have one unique PaymentID, but the PaymentID may be used for multiple PaymentMeans", Location: d.Location(c0)})
	}
	// [UBL-SR-45] (count(cac:PaymentMeans/cbc:PaymentDueDate) <=1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 11), func(n3181 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3181, 224) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-45", Flag: "fatal", Message: "[UBL-SR-45]-Due Date shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-46] (count(cac:PaymentMeans/cbc:PaymentMeansCode/@name) <=1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 11), func(n3182 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3182, 74) }), func(n3183 rt.Node) iter.Seq[string] { return d.AttrSeq(n3183, "", "name") })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-46", Flag: "fatal", Message: "[UBL-SR-46]-Payment means text shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-47] count(//cbc:PaymentMeansCode[not(preceding::cbc:PaymentMeansCode/. = .)]) <= 1
	if !(rt.CmpNum(rt.Count(g.h219()), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-47", Flag: "fatal", Message: "[UBL-SR-47]-When there are more than one payment means code, they shall be equal", Location: d.Location(c0)})
	}
	// [UBL-SR-49] (count(cac:InvoicePeriod/cbc:DescriptionCode) <=1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 53), func(n3187 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3187, 54) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-49", Flag: "fatal", Message: "[UBL-SR-49]-Value tax point date shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-54] count(cac:PaymentMeans/cac:CardAccount) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 11), func(n3188 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3188, 10) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-54", Flag: "fatal", Message: "[UBL-SR-54]-An Invoice shall contain maximum one Payment Card account (BG-18).", Location: d.Location(c0)})
	}
	// [UBL-SR-55] count(cac:PaymentMeans/cac:PaymentMandate) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 11), func(n3189 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3189, 241) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-55", Flag: "fatal", Message: "[UBL-SR-55]-An Invoice shall contain maximum one Payment Mandate (BG-19).", Location: d.Location(c0)})
	}
	// [UBL-SR-56] count(cac:OriginatorDocumentReference/cbc:ID) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 123), func(n3190 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3190, 2) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-56", Flag: "fatal", Message: "[UBL-SR-56]-An Invoice shall contain maximum one Originator document reference identifier (BT-17).", Location: d.Location(c0)})
	}
	// [UBL-SR-57] count(cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity) <= 1 and count(cac:AccountingCustomerParty/cac:Party/cac:PartyLegalEntity) <= 1 and count(cac:PayeeParty/cac:PartyLegalEntity) <= 1 and count(cac:TaxRepresentativeParty/cac:PartyLegalEntity) <= 1
	if !(((rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 41), func(n3191 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3191, 4) }), func(n3192 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3192, 42) })), rt.DecInt(1), rt.Le) && rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 5), func(n3193 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3193, 4) }), func(n3194 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3194, 42) })), rt.DecInt(1), rt.Le)) && rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 70), func(n3195 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3195, 42) })), rt.DecInt(1), rt.Le)) && rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 51), func(n3196 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3196, 42) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-57", Flag: "fatal", Message: "[UBL-SR-57]-PartyLegalEntity shall occur maximum once within a Party.", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoiceLine | cac:CreditNoteLine
func m77(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 30) || (ix.Code(node) == 31)
}

func r77(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-34] (count(cbc:Note) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 69)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-34", Flag: "fatal", Message: "[UBL-SR-34]-Invoice line note shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-35] (count(cac:OrderLineReference/cbc:LineID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 287), func(n3197 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3197, 350) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-35", Flag: "fatal", Message: "[UBL-SR-35]-Referenced purchase order line identifier shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-36] (count(cac:InvoicePeriod) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 53)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-36", Flag: "fatal", Message: "[UBL-SR-36]-Invoice line period shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-37] (count(cac:Price/cac:AllowanceCharge/cbc:Amount) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 60), func(n3198 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3198, 15) }), func(n3199 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3199, 19) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-37", Flag: "fatal", Message: "[UBL-SR-37]-Item price discount shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-48] count(cac:Item/cac:ClassifiedTaxCategory) = 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 58), func(n3200 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3200, 47) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-48", Flag: "fatal", Message: "[UBL-SR-48]-Invoice lines shall have one and only one classified tax category.", Location: d.Location(c0)})
	}
	// [UBL-SR-50] count(cac:Item/cbc:Description) <= 1
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 58), func(n3201 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3201, 99) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-50", Flag: "fatal", Message: "[UBL-SR-50]-Item description shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-52] count(cac:DocumentReference) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 103)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-52", Flag: "fatal", Message: "[UBL-SR-52]-Document reference shall occur maximum once", Location: d.Location(c0)})
	}
}

// contexte : cac:PayeeParty
func m78(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 70)
}

func r78(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-19] (count(cac:PartyName/cbc:Name) <= 1) and ((cac:PartyName/cbc:Name) != (../cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:RegistrationName))
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 71), func(n3202 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3202, 59) })), rt.DecInt(1), rt.Le) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 71), func(n3203 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3203, 59) })), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n3204 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3204, 41) }), func(n3205 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3205, 4) }), func(n3206 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3206, 42) }), func(n3207 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3207, 43) })), rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-19", Flag: "fatal", Message: "[UBL-SR-19]-Payee name shall occur maximum once, if the Payee is different from the Seller", Location: d.Location(c0)})
	}
	// [UBL-SR-20] (count(cac:PartyIdentification/cbc:ID[upper-case(@schemeID) != 'SEPA']) <= 1) and ((cac:PartyName/cbc:Name) != (../cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:RegistrationName))
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 72), func(n3208 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n3208, 2), func(p3209 rt.Node) bool {
			return rt.CmpStr(rt.UpperCase(rt.FirstStr(d.AttrSeq(p3209, "", "schemeID"))), "SEPA", rt.Ne)
		})
	})), rt.DecInt(1), rt.Le) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 71), func(n3210 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3210, 59) })), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n3211 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3211, 41) }), func(n3212 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3212, 4) }), func(n3213 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3213, 42) }), func(n3214 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3214, 43) })), rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-20", Flag: "fatal", Message: "[UBL-SR-20]-Payee identifier shall occur maximum once, if the Payee is different from the Seller", Location: d.Location(c0)})
	}
	// [UBL-SR-21] (count(cac:PartyLegalEntity/cbc:CompanyID) <= 1) and ((cac:PartyName/cbc:Name) != (../cac:AccountingSupplierParty/cac:Party/cac:PartyLegalEntity/cbc:RegistrationName))
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 42), func(n3215 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3215, 50) })), rt.DecInt(1), rt.Le) && rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 71), func(n3216 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3216, 59) })), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n3217 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3217, 41) }), func(n3218 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3218, 4) }), func(n3219 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3219, 42) }), func(n3220 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3220, 43) })), rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-21", Flag: "fatal", Message: "[UBL-SR-21]-Payee legal registration identifier shall occur maximum once, if the Payee is different from the Seller", Location: d.Location(c0)})
	}
}

// contexte : cac:PaymentMeans
func m79(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 11)
}

func r79(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-26] (count(cbc:PaymentID) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 346)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-26", Flag: "fatal", Message: "[UBL-SR-26]-Payment reference shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-27] (count(cbc:PaymentMeansCode) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 74)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-27", Flag: "fatal", Message: "[UBL-SR-27]-Payment means text shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-28] (count(cac:PaymentMandate/cbc:ID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 241), func(n3221 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3221, 2) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-28", Flag: "fatal", Message: "[UBL-SR-28]-Mandate reference identifier shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-58] not(cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch) or count(cac:PayeeFinancialAccount/cac:FinancialInstitutionBranch/cbc:ID) = 1
	if !(!rt.Exists(rt.FlatMap(ix.Children(c0, 73), func(n3222 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3222, 238) })) || rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(ix.Children(c0, 73), func(n3223 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3223, 238) }), func(n3224 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3224, 2) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-58", Flag: "fatal", Message: "[UBL-SR-58]-A Financial Institution Branch shall contain exactly one Payment service provider identifier (BT-86).", Location: d.Location(c0)})
	}
	// [UBL-SR-59] not(cac:PayeeFinancialAccount) or count(cac:PayeeFinancialAccount/cbc:ID) = 1
	if !(!rt.Exists(ix.Children(c0, 73)) || rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 73), func(n3225 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3225, 2) })), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-59", Flag: "fatal", Message: "[UBL-SR-59]-A payee financial account shall contain exactly one Payment account identifier (BT-84).", Location: d.Location(c0)})
	}
}

// contexte : cac:BillingReference
func m80(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 75)
}

func r80(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-06] (count(cac:InvoiceDocumentReference) <= 1)
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 76)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-06", Flag: "fatal", Message: "[UBL-SR-06]-Preceding invoice reference shall occur maximum once", Location: d.Location(c0)})
	}
	// [UBL-SR-07] (cac:InvoiceDocumentReference/cbc:ID)
	if !(rt.Exists(rt.FlatMap(ix.Children(c0, 76), func(n3226 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3226, 2) }))) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-07", Flag: "fatal", Message: "[UBL-SR-07]-If there is a preceding invoice reference, the preceding invoice number shall be present", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxRepresentativeParty
func m81(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 51)
}

func r81(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-22] (count(cac:PartyName/cbc:Name) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 71), func(n3227 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3227, 59) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-22", Flag: "fatal", Message: "[UBL-SR-22]-Seller tax representative name shall occur maximum once, if the Seller has a tax representative", Location: d.Location(c0)})
	}
	// [UBL-SR-23] (count(cac:PartyTaxScheme/cbc:CompanyID) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 49), func(n3228 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3228, 50) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-23", Flag: "fatal", Message: "[UBL-SR-23]-Seller tax representative VAT identifier shall occur maximum once, if the Seller has a tax representative", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxSubtotal
func m82(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 48)
}

func r82(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [UBL-SR-32] (count(cac:TaxCategory/cbc:TaxExemptionReason) <= 1)
	if !(rt.CmpNum(rt.Count(rt.FlatMap(ix.Children(c0, 20), func(n3229 rt.Node) iter.Seq[rt.Node] { return ix.Children(n3229, 79) })), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "UBL-SR-32", Flag: "fatal", Message: "[UBL-SR-32]-VAT exemption reason text shall occur maximum once", Location: d.Location(c0)})
	}
}

// contexte : cbc:InvoiceTypeCode | cbc:CreditNoteTypeCode
func m83(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 38) || (ix.Code(node) == 39)
}

func r83(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-01] (self::cbc:InvoiceTypeCode and ((not(contains(normalize-space(.), ' ')) and contains(' 71 80 81 82 84 102 130 202 203 204 211 218 219 295 325 326 331 380 382 383 384 385 386 387 388 389 390 393 394 395 456 457 471 472 473 500 501 527 553 575 623 633 751 780 817 870 875 876 877 935 ', concat(' ', normalize-space(.), ' '))))) or (self::cbc:CreditNoteTypeCode and ((not(contains(normalize-space(.), ' ')) and contains(' 81 83 261 262 296 308 381 396 420 458 502 503 532 ', concat(' ', normalize-space(.), ' ')))))
	if !((rt.Exists(rt.Filter(rt.Once(c0), func(x3230 rt.Node) bool { return (ix.Code(x3230) == 38) })) && (!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 71 80 81 82 84 102 130 202 203 204 211 218 219 295 325 326 331 380 382 383 384 385 386 387 388 389 390 393 394 395 456 457 471 472 473 500 501 527 553 575 623 633 751 780 817 870 875 876 877 935 ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" ")))) || (rt.Exists(rt.Filter(rt.Once(c0), func(x3231 rt.Node) bool { return (ix.Code(x3231) == 39) })) && (!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 81 83 261 262 296 308 381 396 420 458 502 503 532 ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-01", Flag: "fatal", Message: "[BR-CL-01]-The document type code MUST be coded by the invoice and credit note related code lists of UNTDID 1001.", Location: d.Location(c0)})
	}
}

// contexte : cbc:Amount | cbc:BaseAmount | cbc:PriceAmount | cbc:TaxAmount | cbc:TaxableAmount | cbc:LineExtensionAmount | cbc:TaxExclusiveAmount | cbc:TaxInclusiveAmount | cbc:AllowanceTotalAmount | cbc:ChargeTotalAmount | cbc:PrepaidAmount | cbc:PayableRoundingAmount | cbc:PayableAmount
func m84(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 19) || (ix.Code(node) == 24) || (ix.Code(node) == 61) || (ix.Code(node) == 46) || (ix.Code(node) == 77) || (ix.Code(node) == 26) || (ix.Code(node) == 27) || (ix.Code(node) == 28) || (ix.Code(node) == 32) || (ix.Code(node) == 33) || (ix.Code(node) == 34) || (ix.Code(node) == 35) || (ix.Code(node) == 29)
}

func r84(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-03] ((not(contains(normalize-space(@currencyID), ' ')) and contains(' AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STN SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ', concat(' ', normalize-space(@currencyID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "currencyID"))), " ") && strings.Contains(" AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STN SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "currencyID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-03", Flag: "fatal", Message: "[BR-CL-03]-currencyID MUST be coded using ISO code list 4217 alpha-3", Location: d.Location(c0)})
	}
}

// contexte : cbc:DocumentCurrencyCode
func m85(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 40)
}

func r85(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-04] ((not(contains(normalize-space(.), ' ')) and contains(' AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STN SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STN SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-04", Flag: "fatal", Message: "[BR-CL-04]-Invoice currency code MUST be coded using ISO code list 4217 alpha-3", Location: d.Location(c0)})
	}
}

// contexte : cbc:TaxCurrencyCode
func m86(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 44)
}

func r86(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-05] ((not(contains(normalize-space(.), ' ')) and contains(' AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STN SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AED AFN ALL AMD AOA ARS AUD AWG AZN BAM BBD BDT BHD BIF BMD BND BOB BOV BRL BSD BTN BWP BYN BZD CAD CDF CHE CHF CHW CLF CLP CNH CNY COP COU CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD JOD JPY KES KGS KHR KMF KPW KRW KWD KYD KZT LAK LBP LKR LRD LSL LYD MAD MDL MGA MKD MMK MNT MOP MRU MUR MVR MWK MXN MXV MYR MZN NAD NGN NIO NOK NPR NZD OMR PAB PEN PGK PHP PKR PLN PYG QAR RON RSD RUB RWF SAR SBD SCR SDG SEK SGD SHP SLE SOS SRD SSP STN SVC SYP SZL THB TJS TMT TND TOP TRY TTD TWD TZS UAH UGX USD USN UYI UYU UYW UZS VES VED VND VUV WST XAF XAG XAU XBA XBB XBC XBD XCD XCG XDR XOF XPD XPF XPT XSU XTS XUA XXX YER ZAR ZMW ZWG ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-05", Flag: "fatal", Message: "[BR-CL-05]-Tax currency code MUST be coded using ISO code list 4217 alpha-3", Location: d.Location(c0)})
	}
}

// contexte : cac:InvoicePeriod/cbc:DescriptionCode
func m87(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && func() bool { p3232, ok := d.Parent(node); return ok && (ix.Code(p3232) == 53) }())
}

func r87(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-06] ((not(contains(normalize-space(.), ' ')) and contains(' 3 35 432 ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 3 35 432 ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-06", Flag: "fatal", Message: "[BR-CL-06]-Value added tax point date code MUST be coded using a restriction of UNTDID 2005.", Location: d.Location(c0)})
	}
}

// contexte : cac:AdditionalDocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID] | cac:DocumentReference[cbc:DocumentTypeCode = '130']/cbc:ID[@schemeID]
func m88(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && func() bool {
		p3233, ok := d.Parent(node)
		return ok && ((ix.Code(p3233) == 1) && rt.AnyStr(d.Strings(ix.Children(p3233, 83)), "130", rt.Eq))
	}()) || ((ix.Code(node) == 2) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && func() bool {
		p3234, ok := d.Parent(node)
		return ok && ((ix.Code(p3234) == 103) && rt.AnyStr(d.Strings(ix.Children(p3234, 83)), "130", rt.Eq))
	}())
}

func r88(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-07] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' AAA AAB AAC AAD AAE AAF AAG AAH AAI AAJ AAK AAL AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABQ ABR ABS ABT ABU ABV ABW ABX ABY ABZ AC ACA ACB ACC ACD ACE ACF ACG ACH ACI ACJ ACK ACL ACN ACO ACP ACQ ACR ACT ACU ACV ACW ACX ACY ACZ ADA ADB ADC ADD ADE ADF ADG ADI ADJ ADK ADL ADM ADN ADO ADP ADQ ADT ADU ADV ADW ADX ADY ADZ AE AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AF AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX AFY AFZ AGA AGB AGC AGD AGE AGF AGG AGH AGI AGJ AGK AGL AGM AGN AGO AGP AGQ AGR AGS AGT AGU AGV AGW AGX AGY AGZ AHA AHB AHC AHD AHE AHF AHG AHH AHI AHJ AHK AHL AHM AHN AHO AHP AHQ AHR AHS AHT AHU AHV AHX AHY AHZ AIA AIB AIC AID AIE AIF AIG AIH AII AIJ AIK AIL AIM AIN AIO AIP AIQ AIR AIS AIT AIU AIV AIW AIX AIY AIZ AJA AJB AJC AJD AJE AJF AJG AJH AJI AJJ AJK AJL AJM AJN AJO AJP AJQ AJR AJS AJT AJU AJV AJW AJX AJY AJZ AKA AKB AKC AKD AKE AKF AKG AKH AKI AKJ AKK AKL AKM AKN AKO AKP AKQ AKR AKS AKT AKU AKV AKW AKX AKY AKZ ALA ALB ALC ALD ALE ALF ALG ALH ALI ALJ ALK ALL ALM ALN ALO ALP ALQ ALR ALS ALT ALU ALV ALW ALX ALY ALZ AMA AMB AMC AMD AME AMF AMG AMH AMI AMJ AMK AML AMM AMN AMO AMP AMQ AMR AMS AMT AMU AMV AMW AMX AMY AMZ ANA ANB ANC AND ANE ANF ANG ANH ANI ANJ ANK ANL ANM ANN ANO ANP ANQ ANR ANS ANT ANU ANV ANW ANX ANY AOA AOD AOE AOF AOG AOH AOI AOJ AOK AOL AOM AON AOO AOP AOQ AOR AOS AOT AOU AOV AOW AOX AOY AOZ AP APA APB APC APD APE APF APG APH API APJ APK APL APM APN APO APP APQ APR APS APT APU APV APW APX APY APZ AQA AQB AQC AQD AQE AQF AQG AQH AQI AQJ AQK AQL AQM AQN AQO AQP AQQ AQR AQS AQT AQU AQV AQW AQX AQY AQZ ARA ARB ARC ARD ARE ARF ARG ARH ARI ARJ ARK ARL ARM ARN ARO ARP ARQ ARR ARS ART ARU ARV ARW ARX ARY ARZ ASA ASB ASC ASD ASE ASF ASG ASH ASI ASJ ASK ASL ASM ASN ASO ASP ASQ ASR ASS AST ASU ASV ASW ASX ASY ASZ ATA ATB ATC ATD ATE ATF ATG ATH ATI ATJ ATK ATL ATM ATN ATO ATP ATQ ATR ATS ATT ATU ATV ATW ATX ATY ATZ AU AUA AUB AUC AUD AUE AUF AUG AUH AUI AUJ AUK AUL AUM AUN AUO AUP AUQ AUR AUS AUT AUU AUV AUW AUX AUY AUZ AV AVA AVB AVC AVD AVE AVF AVG AVH AVI AVJ AVK AVL AVM AVN AVO AVP AVQ AVR AVS AVT AVU AVV AVW AVX AVY AVZ AWA AWB AWC AWD AWE AWF AWG AWH AWI AWJ AWK AWL AWM AWN AWO AWP AWQ AWR AWS AWT AWU AWV AWW AWX AWY AWZ AXA AXB AXC AXD AXE AXF AXG AXH AXI AXJ AXK AXL AXM AXN AXO AXP AXQ AXR AXS AXU BA BC BD BE BH BM BN BO BR BT BTP BW CAS CAT CAU CAV CAW CAX CAY CAZ CBA CBB CD CEC CED CFE CFF CFO CG CH CK CKN CM CMR CN CNO COF CP CR CRN CS CST CT CU CV CW CZ DA DAN DB DI DL DM DQ DR EA EB ED EE EEP EI EN EQ ER ERN ET EX FC FF FI FLW FN FO FS FT FV FX GA GC GD GDN GN HS HWB IA IB ICA ICE ICO II IL INB INN INO IP IS IT IV JB JE LA LAN LAR LB LC LI LO LRC LS MA MB MF MG MH MR MRN MS MSS MWB NA NF OH OI ON OP OR PB PC PD PE PF PI PK PL POR PP PQ PR PS PW PY RA RC RCN RE REN RF RR RT SA SB SD SE SEA SF SH SI SM SN SP SQ SRN SS STA SW SZ TB TCR TE TF TI TIN TL TN TP UAR UC UCN UN UO URI VA VC VGR VM VN VON VOR VP VR VS VT VV WE WM WN WR WS WY XA XC XP ZZZ ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" AAA AAB AAC AAD AAE AAF AAG AAH AAI AAJ AAK AAL AAM AAN AAO AAP AAQ AAR AAS AAT AAU AAV AAW AAX AAY AAZ ABA ABB ABC ABD ABE ABF ABG ABH ABI ABJ ABK ABL ABM ABN ABO ABP ABQ ABR ABS ABT ABU ABV ABW ABX ABY ABZ AC ACA ACB ACC ACD ACE ACF ACG ACH ACI ACJ ACK ACL ACN ACO ACP ACQ ACR ACT ACU ACV ACW ACX ACY ACZ ADA ADB ADC ADD ADE ADF ADG ADI ADJ ADK ADL ADM ADN ADO ADP ADQ ADT ADU ADV ADW ADX ADY ADZ AE AEA AEB AEC AED AEE AEF AEG AEH AEI AEJ AEK AEL AEM AEN AEO AEP AEQ AER AES AET AEU AEV AEW AEX AEY AEZ AF AFA AFB AFC AFD AFE AFF AFG AFH AFI AFJ AFK AFL AFM AFN AFO AFP AFQ AFR AFS AFT AFU AFV AFW AFX AFY AFZ AGA AGB AGC AGD AGE AGF AGG AGH AGI AGJ AGK AGL AGM AGN AGO AGP AGQ AGR AGS AGT AGU AGV AGW AGX AGY AGZ AHA AHB AHC AHD AHE AHF AHG AHH AHI AHJ AHK AHL AHM AHN AHO AHP AHQ AHR AHS AHT AHU AHV AHX AHY AHZ AIA AIB AIC AID AIE AIF AIG AIH AII AIJ AIK AIL AIM AIN AIO AIP AIQ AIR AIS AIT AIU AIV AIW AIX AIY AIZ AJA AJB AJC AJD AJE AJF AJG AJH AJI AJJ AJK AJL AJM AJN AJO AJP AJQ AJR AJS AJT AJU AJV AJW AJX AJY AJZ AKA AKB AKC AKD AKE AKF AKG AKH AKI AKJ AKK AKL AKM AKN AKO AKP AKQ AKR AKS AKT AKU AKV AKW AKX AKY AKZ ALA ALB ALC ALD ALE ALF ALG ALH ALI ALJ ALK ALL ALM ALN ALO ALP ALQ ALR ALS ALT ALU ALV ALW ALX ALY ALZ AMA AMB AMC AMD AME AMF AMG AMH AMI AMJ AMK AML AMM AMN AMO AMP AMQ AMR AMS AMT AMU AMV AMW AMX AMY AMZ ANA ANB ANC AND ANE ANF ANG ANH ANI ANJ ANK ANL ANM ANN ANO ANP ANQ ANR ANS ANT ANU ANV ANW ANX ANY AOA AOD AOE AOF AOG AOH AOI AOJ AOK AOL AOM AON AOO AOP AOQ AOR AOS AOT AOU AOV AOW AOX AOY AOZ AP APA APB APC APD APE APF APG APH API APJ APK APL APM APN APO APP APQ APR APS APT APU APV APW APX APY APZ AQA AQB AQC AQD AQE AQF AQG AQH AQI AQJ AQK AQL AQM AQN AQO AQP AQQ AQR AQS AQT AQU AQV AQW AQX AQY AQZ ARA ARB ARC ARD ARE ARF ARG ARH ARI ARJ ARK ARL ARM ARN ARO ARP ARQ ARR ARS ART ARU ARV ARW ARX ARY ARZ ASA ASB ASC ASD ASE ASF ASG ASH ASI ASJ ASK ASL ASM ASN ASO ASP ASQ ASR ASS AST ASU ASV ASW ASX ASY ASZ ATA ATB ATC ATD ATE ATF ATG ATH ATI ATJ ATK ATL ATM ATN ATO ATP ATQ ATR ATS ATT ATU ATV ATW ATX ATY ATZ AU AUA AUB AUC AUD AUE AUF AUG AUH AUI AUJ AUK AUL AUM AUN AUO AUP AUQ AUR AUS AUT AUU AUV AUW AUX AUY AUZ AV AVA AVB AVC AVD AVE AVF AVG AVH AVI AVJ AVK AVL AVM AVN AVO AVP AVQ AVR AVS AVT AVU AVV AVW AVX AVY AVZ AWA AWB AWC AWD AWE AWF AWG AWH AWI AWJ AWK AWL AWM AWN AWO AWP AWQ AWR AWS AWT AWU AWV AWW AWX AWY AWZ AXA AXB AXC AXD AXE AXF AXG AXH AXI AXJ AXK AXL AXM AXN AXO AXP AXQ AXR AXS AXU BA BC BD BE BH BM BN BO BR BT BTP BW CAS CAT CAU CAV CAW CAX CAY CAZ CBA CBB CD CEC CED CFE CFF CFO CG CH CK CKN CM CMR CN CNO COF CP CR CRN CS CST CT CU CV CW CZ DA DAN DB DI DL DM DQ DR EA EB ED EE EEP EI EN EQ ER ERN ET EX FC FF FI FLW FN FO FS FT FV FX GA GC GD GDN GN HS HWB IA IB ICA ICE ICO II IL INB INN INO IP IS IT IV JB JE LA LAN LAR LB LC LI LO LRC LS MA MB MF MG MH MR MRN MS MSS MWB NA NF OH OI ON OP OR PB PC PD PE PF PI PK PL POR PP PQ PR PS PW PY RA RC RCN RE REN RF RR RT SA SB SD SE SEA SF SH SI SM SN SP SQ SRN SS STA SW SZ TB TCR TE TF TI TIN TL TN TP UAR UC UCN UN UO URI VA VC VGR VM VN VON VOR VP VR VS VT VV WE WM WN WR WS WY XA XC XP ZZZ ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-07", Flag: "fatal", Message: "[BR-CL-07]-Object identifier identification scheme identifier MUST be coded using a restriction of UNTDID 1153.", Location: d.Location(c0)})
	}
}

// contexte : cac:PartyIdentification/cbc:ID[@schemeID]
func m89(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && func() bool { p3235, ok := d.Parent(node); return ok && (ix.Code(p3235) == 72) }())
}

func r89(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-10] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 0249 0250 0251 ', concat(' ', normalize-space(@schemeID), ' '))))  or ((not(contains(normalize-space(@schemeID), ' ')) and contains(' SEPA ', concat(' ', normalize-space(@schemeID), ' '))) and ((ancestor::cac:AccountingSupplierParty) or (ancestor::cac:PayeeParty)))
	if !((!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 0249 0250 0251 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) || ((!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" SEPA ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) && (rt.Exists(rt.Filter(d.Ancestors(c0, false), func(x3236 rt.Node) bool { return (ix.Code(x3236) == 41) })) || rt.Exists(rt.Filter(d.Ancestors(c0, false), func(x3237 rt.Node) bool { return (ix.Code(x3237) == 70) }))))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-10", Flag: "fatal", Message: "[BR-CL-10]-Any identifier identification scheme identifier MUST be coded using one of the ISO 6523 ICD list.", Location: d.Location(c0)})
	}
}

// contexte : cac:PartyLegalEntity/cbc:CompanyID[@schemeID]
func m90(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 50) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && func() bool { p3238, ok := d.Parent(node); return ok && (ix.Code(p3238) == 42) }())
}

func r90(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-11] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 0249 0250 0251 ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 0249 0250 0251 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-11", Flag: "fatal", Message: "[BR-CL-11]-Any registration identifier identification scheme identifier MUST be coded using one of the ISO 6523 ICD list.", Location: d.Location(c0)})
	}
}

// contexte : cac:CommodityClassification/cbc:ItemClassificationCode[@listID]
func m91(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 66) && rt.Exists(d.AttrSeq(node, "", "listID")) && func() bool { p3239, ok := d.Parent(node); return ok && (ix.Code(p3239) == 67) }())
}

func r91(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-13] ((not(contains(normalize-space(@listID), ' ')) and contains(' AA AB AC AD AE AF AG AH AI AJ AK AL AM AN AO AP AQ AR AS AT AU AV AW AX AY AZ BA BB BC BD BE BF BG BH BI BJ BK BL BM BN BO BP BQ BR BS BT BU BV BW BX BY BZ CC CG CL CR CV DR DW EC EF EMD EN FS GB GN GMN GS HS IB IN IS IT IZ MA MF MN MP NB ON PD PL PO PPI PV QS RC RN RU RY SA SG SK SN SRS SRT SRU SRV SRW SRX SRY SRZ SS SSA SSB SSC SSD SSE SSF SSG SSH SSI SSJ SSK SSL SSM SSN SSO SSP SSQ SSR SSS SST SSU SSV SSW SSX SSY SSZ ST STA STB STC STD STE STF STG STH STI STJ STK STL STM STN STO STP STQ STR STS STT STU STV STW STX STY STZ SUA SUB SUC SUD SUE SUF SUG SUH SUI SUJ SUK SUL SUM TG TSN TSO TSP TSQ TSR TSS TST TSU UA UP VN VP VS VX ZZZ ', concat(' ', normalize-space(@listID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "listID"))), " ") && strings.Contains(" AA AB AC AD AE AF AG AH AI AJ AK AL AM AN AO AP AQ AR AS AT AU AV AW AX AY AZ BA BB BC BD BE BF BG BH BI BJ BK BL BM BN BO BP BQ BR BS BT BU BV BW BX BY BZ CC CG CL CR CV DR DW EC EF EMD EN FS GB GN GMN GS HS IB IN IS IT IZ MA MF MN MP NB ON PD PL PO PPI PV QS RC RN RU RY SA SG SK SN SRS SRT SRU SRV SRW SRX SRY SRZ SS SSA SSB SSC SSD SSE SSF SSG SSH SSI SSJ SSK SSL SSM SSN SSO SSP SSQ SSR SSS SST SSU SSV SSW SSX SSY SSZ ST STA STB STC STD STE STF STG STH STI STJ STK STL STM STN STO STP STQ STR STS STT STU STV STW STX STY STZ SUA SUB SUC SUD SUE SUF SUG SUH SUI SUJ SUK SUL SUM TG TSN TSO TSP TSQ TSR TSS TST TSU UA UP VN VP VS VX ZZZ ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "listID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-13", Flag: "fatal", Message: "[BR-CL-13]-Item classification identifier identification scheme identifier MUST be coded using one of the UNTDID 7143 list.", Location: d.Location(c0)})
	}
}

// contexte : cac:Country/cbc:IdentificationCode
func m92(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool { p3240, ok := d.Parent(node); return ok && (ix.Code(p3240) == 7) }())
}

func r92(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-14] ((not(contains(normalize-space(.), ' ')) and contains(' 1A AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 1A AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-14", Flag: "fatal", Message: "[BR-CL-14]-Country codes in an invoice MUST be coded using ISO code list 3166-1", Location: d.Location(c0)})
	}
}

// contexte : cac:OriginCountry/cbc:IdentificationCode
func m93(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool { p3241, ok := d.Parent(node); return ok && (ix.Code(p3241) == 313) }())
}

func r93(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-15] ((not(contains(normalize-space(.), ' ')) and contains(' 1A AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 1A AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-15", Flag: "fatal", Message: "[BR-CL-15]-Country codes in an invoice MUST be coded using ISO code list 3166-1", Location: d.Location(c0)})
	}
}

// contexte : cac:PaymentMeans/cbc:PaymentMeansCode
func m94(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 74) && func() bool { p3242, ok := d.Parent(node); return ok && (ix.Code(p3242) == 11) }())
}

func r94(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-16] ( ( not(contains(normalize-space(.),' ')) and contains( ' 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30 31 32 33 34 35 36 37 38 39 40 41 42 43 44 45 46 47 48 49 50 51 52 53 54 55 56 57 58 59 60 61 62 63 64 65 66 67 68 69 70 74 75 76 77 78 91 92 93 94 95 96 97 98 ZZZ ',concat(' ',normalize-space(.),' ') ) ) )
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25 26 27 28 29 30 31 32 33 34 35 36 37 38 39 40 41 42 43 44 45 46 47 48 49 50 51 52 53 54 55 56 57 58 59 60 61 62 63 64 65 66 67 68 69 70 74 75 76 77 78 91 92 93 94 95 96 97 98 ZZZ ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-16", Flag: "fatal", Message: "[BR-CL-16]-Payment means in an invoice MUST be coded using UNCL4461 code list", Location: d.Location(c0)})
	}
}

// contexte : cac:TaxCategory/cbc:ID
func m95(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p3243, ok := d.Parent(node); return ok && (ix.Code(p3243) == 20) }())
}

func r95(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-17] ( ( not(contains(normalize-space(.),' ')) and contains( ' AE L M E S Z G O K B ',concat(' ',normalize-space(.),' ') ) ) )
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AE L M E S Z G O K B ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-17", Flag: "fatal", Message: "[BR-CL-17]-Invoice tax categories MUST be coded using UNCL5305 code list", Location: d.Location(c0)})
	}
}

// contexte : cac:ClassifiedTaxCategory/cbc:ID
func m96(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p3244, ok := d.Parent(node); return ok && (ix.Code(p3244) == 47) }())
}

func r96(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-18] ( ( not(contains(normalize-space(.),' ')) and contains( ' AE L M E S Z G O K B ',concat(' ',normalize-space(.),' ') ) ) )
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AE L M E S Z G O K B ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-18", Flag: "fatal", Message: "[BR-CL-18]-Invoice tax categories MUST be coded using UNCL5305 code list", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator = false()]/cbc:AllowanceChargeReasonCode
func m97(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && func() bool {
		p3245, ok := d.Parent(node)
		return ok && ((ix.Code(p3245) == 15) && rt.AnyBool(d.Bools(ix.Children(p3245, 16)), rt.BoolOpt(false), rt.Eq))
	}())
}

func r97(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-19] ((not(contains(normalize-space(.), ' ')) and contains(' 41 42 60 62 63 64 65 66 67 68 70 71 88 95 100 102 103 104 105 ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" 41 42 60 62 63 64 65 66 67 68 70 71 88 95 100 102 103 104 105 ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-19", Flag: "fatal", Message: "[BR-CL-19]-Coded allowance reasons MUST belong to the UNCL 5189 code list", Location: d.Location(c0)})
	}
}

// contexte : cac:AllowanceCharge[cbc:ChargeIndicator = true()]/cbc:AllowanceChargeReasonCode
func m98(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && func() bool {
		p3246, ok := d.Parent(node)
		return ok && ((ix.Code(p3246) == 15) && rt.AnyBool(d.Bools(ix.Children(p3246, 16)), rt.BoolOpt(true), rt.Eq))
	}())
}

func r98(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-20] ((not(contains(normalize-space(.), ' ')) and contains(' AA AAA AAC AAD AAE AAF AAH AAI AAS AAT AAV AAY AAZ ABA ABB ABC ABD ABF ABK ABL ABN ABR ABS ABT ABU ACF ACG ACH ACI ACJ ACK ACL ACM ACS ADC ADE ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADT ADW ADY ADZ AEA AEB AEC AED AEF AEH AEI AEJ AEK AEL AEM AEN AEO AEP AES AET AEU AEV AEW AEX AEY AEZ AJ AU CA CAB CAD CAE CAF CAI CAJ CAK CAL CAM CAN CAO CAP CAQ CAR CAS CAT CAU CAV CAW CAX CAY CAZ CD CG CS CT DAB DAD DAC DAF DAG DAH DAI DAJ DAK DAL DAM DAN DAO DAP DAQ DL EG EP ER FAA FAB FAC FC FH FI GAA HAA HD HH IAA IAB ID IF IR IS KO L1 LA LAA LAB LF MAE MI ML NAA OA PA PAA PC PL PRV RAB RAC RAD RAF RE RF RH RV SA SAA SAD SAE SAI SG SH SM SU TAB TAC TT TV V1 V2 WH XAA YY ZZZ ', concat(' ', normalize-space(.), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" AA AAA AAC AAD AAE AAF AAH AAI AAS AAT AAV AAY AAZ ABA ABB ABC ABD ABF ABK ABL ABN ABR ABS ABT ABU ACF ACG ACH ACI ACJ ACK ACL ACM ACS ADC ADE ADJ ADK ADL ADM ADN ADO ADP ADQ ADR ADT ADW ADY ADZ AEA AEB AEC AED AEF AEH AEI AEJ AEK AEL AEM AEN AEO AEP AES AET AEU AEV AEW AEX AEY AEZ AJ AU CA CAB CAD CAE CAF CAI CAJ CAK CAL CAM CAN CAO CAP CAQ CAR CAS CAT CAU CAV CAW CAX CAY CAZ CD CG CS CT DAB DAD DAC DAF DAG DAH DAI DAJ DAK DAL DAM DAN DAO DAP DAQ DL EG EP ER FAA FAB FAC FC FH FI GAA HAA HD HH IAA IAB ID IF IR IS KO L1 LA LAA LAB LF MAE MI ML NAA OA PA PAA PC PL PRV RAB RAC RAD RAF RE RF RH RV SA SAA SAD SAE SAI SG SH SM SU TAB TAC TT TV V1 V2 WH XAA YY ZZZ ", (" "+rt.NormalizeSpace(d.StringValue(c0))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-20", Flag: "fatal", Message: "[BR-CL-20]-Coded charge reasons MUST belong to the UNCL 7161 code list", Location: d.Location(c0)})
	}
}

// contexte : cac:StandardItemIdentification/cbc:ID[@schemeID]
func m99(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && func() bool { p3247, ok := d.Parent(node); return ok && (ix.Code(p3247) == 68) }())
}

func r99(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-21] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 0249 0250 0251 ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 0249 0250 0251 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-21", Flag: "fatal", Message: "[BR-CL-21]-Item standard identifier scheme identifier MUST belong to the ISO 6523 ICD code list", Location: d.Location(c0)})
	}
}

// contexte : cbc:TaxExemptionReasonCode
func m100(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 80)
}

func r100(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-22] ((not(contains(normalize-space(.), ' ')) and contains(' VATEX-EU-79-C VATEX-EU-132 VATEX-EU-132-1A VATEX-EU-132-1B VATEX-EU-132-1C VATEX-EU-132-1D VATEX-EU-132-1E VATEX-EU-132-1F VATEX-EU-132-1G VATEX-EU-132-1H VATEX-EU-132-1I VATEX-EU-132-1J VATEX-EU-132-1K VATEX-EU-132-1L VATEX-EU-132-1M VATEX-EU-132-1N VATEX-EU-132-1O VATEX-EU-132-1P VATEX-EU-132-1Q VATEX-EU-135-1 VATEX-EU-143 VATEX-EU-143-1A VATEX-EU-143-1B VATEX-EU-143-1C VATEX-EU-143-1D VATEX-EU-143-1E VATEX-EU-143-1F VATEX-EU-143-1FA VATEX-EU-143-1G VATEX-EU-143-1H VATEX-EU-143-1I VATEX-EU-143-1J VATEX-EU-143-1K VATEX-EU-143-1L VATEX-EU-144 VATEX-EU-146-1E VATEX-EU-159 VATEX-EU-309 VATEX-EU-148 VATEX-EU-148-A VATEX-EU-148-B VATEX-EU-148-C VATEX-EU-148-D VATEX-EU-148-E VATEX-EU-148-F VATEX-EU-148-G VATEX-EU-151 VATEX-EU-151-1A VATEX-EU-151-1AA VATEX-EU-151-1B VATEX-EU-151-1C VATEX-EU-151-1D VATEX-EU-151-1E VATEX-EU-G VATEX-EU-O VATEX-EU-IC VATEX-EU-AE VATEX-EU-D VATEX-EU-F VATEX-EU-I VATEX-EU-J VATEX-FR-FRANCHISE VATEX-FR-CNWVAT VATEX-EU-153 VATEX-FR-CGI261-1 VATEX-FR-CGI261-2 VATEX-FR-CGI261-3 VATEX-FR-CGI261-4 VATEX-FR-CGI261-5 VATEX-FR-CGI261-7 VATEX-FR-CGI261-8 VATEX-FR-CGI261A VATEX-FR-CGI261B VATEX-FR-CGI261C-1 VATEX-FR-CGI261C-2 VATEX-FR-CGI261C-3 VATEX-FR-CGI261D-1 VATEX-FR-CGI261D-1BIS VATEX-FR-CGI261D-2 VATEX-FR-CGI261D-3 VATEX-FR-CGI261D-4 VATEX-FR-CGI261E-1 VATEX-FR-CGI261E-2 VATEX-FR-CGI277A VATEX-FR-CGI275 VATEX-FR-298SEXDECIESA VATEX-FR-CGI295 VATEX-FR-AE VATEX-ES-N1 VATEX-ES-N2 VATEX-ES-IVA20 VATEX-ES-IVA21 VATEX-ES-IVA22 VATEX-ES-IVA23/24 VATEX-ES-IVA25 VATEX-ES-IVA140BIS VATEX-ES-OTROS VATEX-ES-IGIC1TR VATEX-ES-IGIC11 VATEX-ES-IGIC12 VATEX-ES-IGIC13 VATEX-ES-IGIC25 VATEX-ES-IGIC47 VATEX-ES-IGIC90 VATEX-ES-IPSI7 VATEX-ES-IPSI8 ', concat(' ', normalize-space(upper-case(.)), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(d.StringValue(c0)), " ") && strings.Contains(" VATEX-EU-79-C VATEX-EU-132 VATEX-EU-132-1A VATEX-EU-132-1B VATEX-EU-132-1C VATEX-EU-132-1D VATEX-EU-132-1E VATEX-EU-132-1F VATEX-EU-132-1G VATEX-EU-132-1H VATEX-EU-132-1I VATEX-EU-132-1J VATEX-EU-132-1K VATEX-EU-132-1L VATEX-EU-132-1M VATEX-EU-132-1N VATEX-EU-132-1O VATEX-EU-132-1P VATEX-EU-132-1Q VATEX-EU-135-1 VATEX-EU-143 VATEX-EU-143-1A VATEX-EU-143-1B VATEX-EU-143-1C VATEX-EU-143-1D VATEX-EU-143-1E VATEX-EU-143-1F VATEX-EU-143-1FA VATEX-EU-143-1G VATEX-EU-143-1H VATEX-EU-143-1I VATEX-EU-143-1J VATEX-EU-143-1K VATEX-EU-143-1L VATEX-EU-144 VATEX-EU-146-1E VATEX-EU-159 VATEX-EU-309 VATEX-EU-148 VATEX-EU-148-A VATEX-EU-148-B VATEX-EU-148-C VATEX-EU-148-D VATEX-EU-148-E VATEX-EU-148-F VATEX-EU-148-G VATEX-EU-151 VATEX-EU-151-1A VATEX-EU-151-1AA VATEX-EU-151-1B VATEX-EU-151-1C VATEX-EU-151-1D VATEX-EU-151-1E VATEX-EU-G VATEX-EU-O VATEX-EU-IC VATEX-EU-AE VATEX-EU-D VATEX-EU-F VATEX-EU-I VATEX-EU-J VATEX-FR-FRANCHISE VATEX-FR-CNWVAT VATEX-EU-153 VATEX-FR-CGI261-1 VATEX-FR-CGI261-2 VATEX-FR-CGI261-3 VATEX-FR-CGI261-4 VATEX-FR-CGI261-5 VATEX-FR-CGI261-7 VATEX-FR-CGI261-8 VATEX-FR-CGI261A VATEX-FR-CGI261B VATEX-FR-CGI261C-1 VATEX-FR-CGI261C-2 VATEX-FR-CGI261C-3 VATEX-FR-CGI261D-1 VATEX-FR-CGI261D-1BIS VATEX-FR-CGI261D-2 VATEX-FR-CGI261D-3 VATEX-FR-CGI261D-4 VATEX-FR-CGI261E-1 VATEX-FR-CGI261E-2 VATEX-FR-CGI277A VATEX-FR-CGI275 VATEX-FR-298SEXDECIESA VATEX-FR-CGI295 VATEX-FR-AE VATEX-ES-N1 VATEX-ES-N2 VATEX-ES-IVA20 VATEX-ES-IVA21 VATEX-ES-IVA22 VATEX-ES-IVA23/24 VATEX-ES-IVA25 VATEX-ES-IVA140BIS VATEX-ES-OTROS VATEX-ES-IGIC1TR VATEX-ES-IGIC11 VATEX-ES-IGIC12 VATEX-ES-IGIC13 VATEX-ES-IGIC25 VATEX-ES-IGIC47 VATEX-ES-IGIC90 VATEX-ES-IPSI7 VATEX-ES-IPSI8 ", (" "+rt.NormalizeSpace(rt.UpperCase(d.StringValue(c0)))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-22", Flag: "fatal", Message: "[BR-CL-22]-Tax exemption reason code identifier scheme identifier MUST belong to the CEF VATEX code list", Location: d.Location(c0)})
	}
}

// contexte : cbc:InvoicedQuantity[@unitCode] | cbc:BaseQuantity[@unitCode] | cbc:CreditedQuantity[@unitCode]
func m101(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 56) && rt.Exists(d.AttrSeq(node, "", "unitCode"))) || ((ix.Code(node) == 351) && rt.Exists(d.AttrSeq(node, "", "unitCode"))) || ((ix.Code(node) == 57) && rt.Exists(d.AttrSeq(node, "", "unitCode")))
}

func r101(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-23] ((not(contains(normalize-space(@unitCode), ' ')) and contains(' 10 11 13 14 15 20 21 22 23 24 25 27 28 33 34 35 37 38 40 41 56 57 58 59 60 61 74 77 80 81 85 87 89 91 1I 2A 2B 2C 2G 2H 2I 2J 2K 2L 2M 2N 2P 2Q 2R 2U 2X 2Y 2Z 3B 3C 4C 4G 4H 4K 4L 4M 4N 4O 4P 4Q 4R 4T 4U 4W 4X 5A 5B 5E 5J A10 A11 A12 A13 A14 A15 A16 A17 A18 A19 A2 A20 A21 A22 A23 A24 A26 A27 A28 A29 A3 A30 A31 A32 A33 A34 A35 A36 A37 A38 A39 A4 A40 A41 A42 A43 A44 A45 A47 A48 A49 A5 A53 A54 A55 A56 A59 A6 A68 A69 A7 A70 A71 A73 A74 A75 A76 A8 A84 A85 A86 A87 A88 A89 A9 A90 A91 A93 A94 A95 A96 A97 A98 A99 AA AB ACR ACT AD AE AH AI AK AL AMH AMP ANN APZ AQ AS ASM ASU ATM AWG AY AZ B1 B10 B11 B12 B13 B14 B15 B16 B17 B18 B19 B20 B21 B22 B23 B24 B25 B26 B27 B28 B29 B3 B30 B31 B32 B33 B34 B35 B4 B41 B42 B43 B44 B45 B46 B47 B48 B49 B50 B52 B53 B54 B55 B56 B57 B58 B59 B60 B61 B62 B63 B64 B66 B67 B68 B69 B7 B70 B71 B72 B73 B74 B75 B76 B77 B78 B79 B8 B80 B81 B82 B83 B84 B85 B86 B87 B88 B89 B90 B91 B92 B93 B94 B95 B96 B97 B98 B99 BAR BB BFT BHP BIL BLD BLL BP BPM BQL BTU BUA BUI C0 C10 C11 C12 C13 C14 C15 C16 C17 C18 C19 C20 C21 C22 C23 C24 C25 C26 C27 C28 C29 C3 C30 C31 C32 C33 C34 C35 C36 C37 C38 C39 C40 C41 C42 C43 C44 C45 C46 C47 C48 C49 C50 C51 C52 C53 C54 C55 C56 C57 C58 C59 C60 C61 C62 C63 C64 C65 C66 C67 C68 C69 C7 C70 C71 C72 C73 C74 C75 C76 C78 C79 C8 C80 C81 C82 C83 C84 C85 C86 C87 C88 C89 C9 C90 C91 C92 C93 C94 C95 C96 C97 C99 CCT CDL CEL CEN CG CGM CKG CLF CLT CMK CMQ CMT CNP CNT COU CTG CTM CTN CUR CWA CWI D03 D04 D1 D10 D11 D12 D13 D15 D16 D17 D18 D19 D2 D20 D21 D22 D23 D24 D25 D26 D27 D29 D30 D31 D32 D33 D34 D36 D41 D42 D43 D44 D45 D46 D47 D48 D49 D5 D50 D51 D52 D53 D54 D55 D56 D57 D58 D59 D6 D60 D61 D62 D63 D65 D68 D69 D73 D74 D77 D78 D80 D81 D82 D83 D85 D86 D87 D88 D89 D91 D93 D94 D95 DAA DAD DAY DB DBM DBW DD DEC DG DJ DLT DMA DMK DMO DMQ DMT DN DPC DPR DPT DRA DRI DRL DT DTN DWT DZN DZP E01 E07 E08 E09 E10 E12 E14 E15 E16 E17 E18 E19 E20 E21 E22 E23 E25 E27 E28 E30 E31 E32 E33 E34 E35 E36 E37 E38 E39 E4 E40 E41 E42 E43 E44 E45 E46 E47 E48 E49 E50 E51 E52 E53 E54 E55 E56 E57 E58 E59 E60 E61 E62 E63 E64 E65 E66 E67 E68 E69 E70 E71 E72 E73 E74 E75 E76 E77 E78 E79 E80 E81 E82 E83 E84 E85 E86 E87 E88 E89 E90 E91 E92 E93 E94 E95 E96 E97 E98 E99 EA EB EQ F01 F02 F03 F04 F05 F06 F07 F08 F10 F11 F12 F13 F14 F15 F16 F17 F18 F19 F20 F21 F22 F23 F24 F25 F26 F27 F28 F29 F30 F31 F32 F33 F34 F35 F36 F37 F38 F39 F40 F41 F42 F43 F44 F45 F46 F47 F48 F49 F50 F51 F52 F53 F54 F55 F56 F57 F58 F59 F60 F61 F62 F63 F64 F65 F66 F67 F68 F69 F70 F71 F72 F73 F74 F75 F76 F77 F78 F79 F80 F81 F82 F83 F84 F85 F86 F87 F88 F89 F90 F91 F92 F93 F94 F95 F96 F97 F98 F99 FAH FAR FBM FC FF FH FIT FL FNU FOT FP FR FS FTK FTQ G01 G04 G05 G06 G08 G09 G10 G11 G12 G13 G14 G15 G16 G17 G18 G19 G2 G20 G21 G23 G24 G25 G26 G27 G28 G29 G3 G30 G31 G32 G33 G34 G35 G36 G37 G38 G39 G40 G41 G42 G43 G44 G45 G46 G47 G48 G49 G50 G51 G52 G53 G54 G55 G56 G57 G58 G59 G60 G61 G62 G63 G64 G65 G66 G67 G68 G69 G70 G71 G72 G73 G74 G75 G76 G77 G78 G79 G80 G81 G82 G83 G84 G85 G86 G87 G88 G89 G90 G91 G92 G93 G94 G95 G96 G97 G98 G99 GB GBQ GDW GE GF GFI GGR GIA GIC GII GIP GJ GL GLD GLI GLL GM GO GP GQ GRM GRN GRO GV GWH H03 H04 H05 H06 H07 H08 H09 H10 H11 H12 H13 H14 H15 H16 H18 H19 H20 H21 H22 H23 H24 H25 H26 H27 H28 H29 H30 H31 H32 H33 H34 H35 H36 H37 H38 H39 H40 H41 H42 H43 H44 H45 H46 H47 H48 H49 H50 H51 H52 H53 H54 H55 H56 H57 H58 H59 H60 H61 H62 H63 H64 H65 H66 H67 H68 H69 H70 H71 H72 H73 H74 H75 H76 H77 H79 H80 H81 H82 H83 H84 H85 H87 H88 H89 H90 H91 H92 H93 H94 H95 H96 H98 H99 HA HAD HBA HBX HC HDW HEA HGM HH HIU HKM HLT HM HMO HMQ HMT HPA HTZ HUR HWE IA IE INH INK INQ ISD IU IUG IV J10 J12 J13 J14 J15 J16 J17 J18 J19 J2 J20 J21 J22 J23 J24 J25 J26 J27 J28 J29 J30 J31 J32 J33 J34 J35 J36 J38 J39 J40 J41 J42 J43 J44 J45 J46 J47 J48 J49 J50 J51 J52 J53 J54 J55 J56 J57 J58 J59 J60 J61 J62 J63 J64 J65 J66 J67 J68 J69 J70 J71 J72 J73 J74 J75 J76 J78 J79 J81 J82 J83 J84 J85 J87 J90 J91 J92 J93 J95 J96 J97 J98 J99 JE JK JM JNT JOU JPS JWL K1 K10 K11 K12 K13 K14 K15 K16 K17 K18 K19 K2 K20 K21 K22 K23 K26 K27 K28 K3 K30 K31 K32 K33 K34 K35 K36 K37 K38 K39 K40 K41 K42 K43 K45 K46 K47 K48 K49 K50 K51 K52 K53 K54 K55 K58 K59 K6 K60 K61 K62 K63 K64 K65 K66 K67 K68 K69 K70 K71 K73 K74 K75 K76 K77 K78 K79 K80 K81 K82 K83 K84 K85 K86 K87 K88 K89 K90 K91 K92 K93 K94 K95 K96 K97 K98 K99 KA KAT KB KBA KCC KDW KEL KGM KGS KHY KHZ KI KIC KIP KJ KJO KL KLK KLX KMA KMH KMK KMQ KMT KNI KNM KNS KNT KO KPA KPH KPO KPP KR KSD KSH KT KTN KUR KVA KVR KVT KW KWH KWN KWO KWS KWT KWY KX L10 L11 L12 L13 L14 L15 L16 L17 L18 L19 L2 L20 L21 L23 L24 L25 L26 L27 L28 L29 L30 L31 L32 L33 L34 L35 L36 L37 L38 L39 L40 L41 L42 L43 L44 L45 L46 L47 L48 L49 L50 L51 L52 L53 L54 L55 L56 L57 L58 L59 L60 L63 L64 L65 L66 L67 L68 L69 L70 L71 L72 L73 L74 L75 L76 L77 L78 L79 L80 L81 L82 L83 L84 L85 L86 L87 L88 L89 L90 L91 L92 L93 L94 L95 L96 L98 L99 LA LAC LBR LBT LD LEF LF LH LK LM LN LO LP LPA LR LS LTN LTR LUB LUM LUX LY M1 M10 M11 M12 M13 M14 M15 M16 M17 M18 M19 M20 M21 M22 M23 M24 M25 M26 M27 M29 M30 M31 M32 M33 M34 M35 M36 M37 M38 M39 M4 M40 M41 M42 M43 M44 M45 M46 M47 M48 M49 M5 M50 M51 M52 M53 M55 M56 M57 M58 M59 M60 M61 M62 M63 M64 M65 M66 M67 M68 M69 M7 M70 M71 M72 M73 M74 M75 M76 M77 M78 M79 M80 M81 M82 M83 M84 M85 M86 M87 M88 M89 M9 M90 M91 M92 M93 M94 M95 M96 M97 M98 M99 MAH MAL MAM MAR MAW MBE MBF MBR MC MCU MD MGM MHZ MIK MIL MIN MIO MIU MKD MKM MKW MLD MLT MMK MMQ MMT MND MNJ MON MPA MQD MQH MQM MQS MQW MRD MRM MRW MSK MTK MTQ MTR MTS MTZ MVA MWH N1 N10 N11 N12 N13 N14 N15 N16 N17 N18 N19 N20 N21 N22 N23 N24 N25 N26 N27 N28 N29 N3 N30 N31 N32 N33 N34 N35 N36 N37 N38 N39 N40 N41 N42 N43 N44 N45 N46 N47 N48 N49 N50 N51 N52 N53 N54 N55 N56 N57 N58 N59 N60 N61 N62 N63 N64 N65 N66 N67 N68 N69 N70 N71 N72 N73 N74 N75 N76 N77 N78 N79 N80 N81 N82 N83 N84 N85 N86 N87 N88 N89 N90 N91 N92 N93 N94 N95 N96 N97 N98 N99 NA NAR NCL NEW NF NIL NIU NL NM3 NMI NMP NPT NT NTU NU NX OA ODE ODG ODK ODM OHM ON ONZ OPM OT OZA OZI P1 P10 P11 P12 P13 P14 P15 P16 P17 P18 P19 P2 P20 P21 P22 P23 P24 P25 P26 P27 P28 P29 P30 P31 P32 P33 P34 P35 P36 P37 P38 P39 P40 P41 P42 P43 P44 P45 P46 P47 P48 P49 P5 P50 P51 P52 P53 P54 P55 P56 P57 P58 P59 P60 P61 P62 P63 P64 P65 P66 P67 P68 P69 P70 P71 P72 P73 P74 P75 P76 P77 P78 P79 P80 P81 P82 P83 P84 P85 P86 P87 P88 P89 P90 P91 P92 P93 P94 P95 P96 P97 P98 P99 PAL PD PFL PGL PI PLA PO PQ PR PS PTD PTI PTL PTN Q10 Q11 Q12 Q13 Q14 Q15 Q16 Q17 Q18 Q19 Q20 Q21 Q22 Q23 Q24 Q25 Q26 Q27 Q28 Q29 Q3 Q30 Q31 Q32 Q33 Q34 Q35 Q36 Q37 Q38 Q39 Q40 Q41 Q42 QA QAN QB QR QTD QTI QTL QTR R1 R9 RH RM ROM RP RPM RPS RT S3 S4 SAN SCO SCR SEC SET SG SIE SM3 SMI SQ SQR SR STC STI STK STL STN STW SW SX SYR T0 T3 TAH TAN TI TIC TIP TKM TMS TNE TP TPI TPR TQD TRL TST TTS U1 U2 UB UC VA VLT VP W2 WA WB WCD WE WEB WEE WG WHR WM WSD WTT X1 YDK YDQ YRD Z11 Z9 ZP ZZ X1A X1B X1D X1F X1G X1W X2C X3A X3H X43 X44 X4A X4B X4C X4D X4F X4G X4H X5H X5L X5M X6H X6P X7A X7B X8A X8B X8C XAA XAB XAC XAD XAE XAF XAG XAH XAI XAJ XAL XAM XAP XAT XAV XB4 XBA XBB XBC XBD XBE XBF XBG XBH XBI XBJ XBK XBL XBM XBN XBO XBP XBQ XBR XBS XBT XBU XBV XBW XBX XBY XBZ XCA XCB XCC XCD XCE XCF XCG XCH XCI XCJ XCK XCL XCM XCN XCO XCP XCQ XCR XCS XCT XCU XCV XCW XCX XCY XCZ XDA XDB XDC XDG XDH XDI XDJ XDK XDL XDM XDN XDP XDR XDS XDT XDU XDV XDW XDX XDY XEC XED XEE XEF XEG XEH XEI XEN XFB XFC XFD XFE XFI XFL XFO XFP XFR XFT XFW XFX XGB XGI XGL XGR XGU XGY XGZ XHA XHB XHC XHG XHN XHR XIA XIB XIC XID XIE XIF XIG XIH XIK XIL XIN XIZ XJB XJC XJG XJR XJT XJY XKG XKI XLE XLG XLT XLU XLV XLZ XMA XMB XMC XME XMR XMS XMT XMW XMX XNA XNE XNF XNG XNS XNT XNU XNV XO1 XO2 XO3 XO4 XO5 XO6 XO7 XO8 XO9 XOA XOB XOC XOD XOE XOF XOG XOH XOI XOJ XOK XOL XOM XON XOP XOQ XOR XOS XOT XOU XOV XOW XOX XOY XOZ XP1 XP2 XP3 XP4 XPA XPB XPC XPD XPE XPF XPG XPH XPI XPJ XPK XPL XPN XPO XPP XPR XPT XPU XPV XPX XPY XPZ XQA XQB XQC XQD XQF XQG XQH XQJ XQK XQL XQM XQN XQP XQQ XQR XQS XRD XRG XRJ XRK XRL XRO XRT XRZ XSA XSB XSC XSD XSE XSH XSI XSK XSL XSM XSO XSP XSS XST XSU XSV XSW XSX XSY XSZ XT1 XTB XTC XTD XTE XTG XTI XTK XTL XTN XTO XTR XTS XTT XTU XTV XTW XTY XTZ XUC XUN XVA XVG XVI XVK XVL XVN XVO XVP XVQ XVR XVS XVY XWA XWB XWC XWD XWF XWG XWH XWJ XWK XWL XWM XWN XWP XWQ XWR XWS XWT XWU XWV XWW XWX XWY XWZ XXA XXB XXC XXD XXF XXG XXH XXJ XXK XYA XYB XYC XYD XYF XYG XYH XYJ XYK XYL XYM XYN XYP XYQ XYR XYS XYT XYV XYW XYX XYY XYZ XZA XZB XZC XZD XZF XZG XZH XZJ XZK XZL XZM XZN XZP XZQ XZR XZS XZT XZU XZV XZW XZX XZY XZZ ', concat(' ', normalize-space(@unitCode), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "unitCode"))), " ") && strings.Contains(" 10 11 13 14 15 20 21 22 23 24 25 27 28 33 34 35 37 38 40 41 56 57 58 59 60 61 74 77 80 81 85 87 89 91 1I 2A 2B 2C 2G 2H 2I 2J 2K 2L 2M 2N 2P 2Q 2R 2U 2X 2Y 2Z 3B 3C 4C 4G 4H 4K 4L 4M 4N 4O 4P 4Q 4R 4T 4U 4W 4X 5A 5B 5E 5J A10 A11 A12 A13 A14 A15 A16 A17 A18 A19 A2 A20 A21 A22 A23 A24 A26 A27 A28 A29 A3 A30 A31 A32 A33 A34 A35 A36 A37 A38 A39 A4 A40 A41 A42 A43 A44 A45 A47 A48 A49 A5 A53 A54 A55 A56 A59 A6 A68 A69 A7 A70 A71 A73 A74 A75 A76 A8 A84 A85 A86 A87 A88 A89 A9 A90 A91 A93 A94 A95 A96 A97 A98 A99 AA AB ACR ACT AD AE AH AI AK AL AMH AMP ANN APZ AQ AS ASM ASU ATM AWG AY AZ B1 B10 B11 B12 B13 B14 B15 B16 B17 B18 B19 B20 B21 B22 B23 B24 B25 B26 B27 B28 B29 B3 B30 B31 B32 B33 B34 B35 B4 B41 B42 B43 B44 B45 B46 B47 B48 B49 B50 B52 B53 B54 B55 B56 B57 B58 B59 B60 B61 B62 B63 B64 B66 B67 B68 B69 B7 B70 B71 B72 B73 B74 B75 B76 B77 B78 B79 B8 B80 B81 B82 B83 B84 B85 B86 B87 B88 B89 B90 B91 B92 B93 B94 B95 B96 B97 B98 B99 BAR BB BFT BHP BIL BLD BLL BP BPM BQL BTU BUA BUI C0 C10 C11 C12 C13 C14 C15 C16 C17 C18 C19 C20 C21 C22 C23 C24 C25 C26 C27 C28 C29 C3 C30 C31 C32 C33 C34 C35 C36 C37 C38 C39 C40 C41 C42 C43 C44 C45 C46 C47 C48 C49 C50 C51 C52 C53 C54 C55 C56 C57 C58 C59 C60 C61 C62 C63 C64 C65 C66 C67 C68 C69 C7 C70 C71 C72 C73 C74 C75 C76 C78 C79 C8 C80 C81 C82 C83 C84 C85 C86 C87 C88 C89 C9 C90 C91 C92 C93 C94 C95 C96 C97 C99 CCT CDL CEL CEN CG CGM CKG CLF CLT CMK CMQ CMT CNP CNT COU CTG CTM CTN CUR CWA CWI D03 D04 D1 D10 D11 D12 D13 D15 D16 D17 D18 D19 D2 D20 D21 D22 D23 D24 D25 D26 D27 D29 D30 D31 D32 D33 D34 D36 D41 D42 D43 D44 D45 D46 D47 D48 D49 D5 D50 D51 D52 D53 D54 D55 D56 D57 D58 D59 D6 D60 D61 D62 D63 D65 D68 D69 D73 D74 D77 D78 D80 D81 D82 D83 D85 D86 D87 D88 D89 D91 D93 D94 D95 DAA DAD DAY DB DBM DBW DD DEC DG DJ DLT DMA DMK DMO DMQ DMT DN DPC DPR DPT DRA DRI DRL DT DTN DWT DZN DZP E01 E07 E08 E09 E10 E12 E14 E15 E16 E17 E18 E19 E20 E21 E22 E23 E25 E27 E28 E30 E31 E32 E33 E34 E35 E36 E37 E38 E39 E4 E40 E41 E42 E43 E44 E45 E46 E47 E48 E49 E50 E51 E52 E53 E54 E55 E56 E57 E58 E59 E60 E61 E62 E63 E64 E65 E66 E67 E68 E69 E70 E71 E72 E73 E74 E75 E76 E77 E78 E79 E80 E81 E82 E83 E84 E85 E86 E87 E88 E89 E90 E91 E92 E93 E94 E95 E96 E97 E98 E99 EA EB EQ F01 F02 F03 F04 F05 F06 F07 F08 F10 F11 F12 F13 F14 F15 F16 F17 F18 F19 F20 F21 F22 F23 F24 F25 F26 F27 F28 F29 F30 F31 F32 F33 F34 F35 F36 F37 F38 F39 F40 F41 F42 F43 F44 F45 F46 F47 F48 F49 F50 F51 F52 F53 F54 F55 F56 F57 F58 F59 F60 F61 F62 F63 F64 F65 F66 F67 F68 F69 F70 F71 F72 F73 F74 F75 F76 F77 F78 F79 F80 F81 F82 F83 F84 F85 F86 F87 F88 F89 F90 F91 F92 F93 F94 F95 F96 F97 F98 F99 FAH FAR FBM FC FF FH FIT FL FNU FOT FP FR FS FTK FTQ G01 G04 G05 G06 G08 G09 G10 G11 G12 G13 G14 G15 G16 G17 G18 G19 G2 G20 G21 G23 G24 G25 G26 G27 G28 G29 G3 G30 G31 G32 G33 G34 G35 G36 G37 G38 G39 G40 G41 G42 G43 G44 G45 G46 G47 G48 G49 G50 G51 G52 G53 G54 G55 G56 G57 G58 G59 G60 G61 G62 G63 G64 G65 G66 G67 G68 G69 G70 G71 G72 G73 G74 G75 G76 G77 G78 G79 G80 G81 G82 G83 G84 G85 G86 G87 G88 G89 G90 G91 G92 G93 G94 G95 G96 G97 G98 G99 GB GBQ GDW GE GF GFI GGR GIA GIC GII GIP GJ GL GLD GLI GLL GM GO GP GQ GRM GRN GRO GV GWH H03 H04 H05 H06 H07 H08 H09 H10 H11 H12 H13 H14 H15 H16 H18 H19 H20 H21 H22 H23 H24 H25 H26 H27 H28 H29 H30 H31 H32 H33 H34 H35 H36 H37 H38 H39 H40 H41 H42 H43 H44 H45 H46 H47 H48 H49 H50 H51 H52 H53 H54 H55 H56 H57 H58 H59 H60 H61 H62 H63 H64 H65 H66 H67 H68 H69 H70 H71 H72 H73 H74 H75 H76 H77 H79 H80 H81 H82 H83 H84 H85 H87 H88 H89 H90 H91 H92 H93 H94 H95 H96 H98 H99 HA HAD HBA HBX HC HDW HEA HGM HH HIU HKM HLT HM HMO HMQ HMT HPA HTZ HUR HWE IA IE INH INK INQ ISD IU IUG IV J10 J12 J13 J14 J15 J16 J17 J18 J19 J2 J20 J21 J22 J23 J24 J25 J26 J27 J28 J29 J30 J31 J32 J33 J34 J35 J36 J38 J39 J40 J41 J42 J43 J44 J45 J46 J47 J48 J49 J50 J51 J52 J53 J54 J55 J56 J57 J58 J59 J60 J61 J62 J63 J64 J65 J66 J67 J68 J69 J70 J71 J72 J73 J74 J75 J76 J78 J79 J81 J82 J83 J84 J85 J87 J90 J91 J92 J93 J95 J96 J97 J98 J99 JE JK JM JNT JOU JPS JWL K1 K10 K11 K12 K13 K14 K15 K16 K17 K18 K19 K2 K20 K21 K22 K23 K26 K27 K28 K3 K30 K31 K32 K33 K34 K35 K36 K37 K38 K39 K40 K41 K42 K43 K45 K46 K47 K48 K49 K50 K51 K52 K53 K54 K55 K58 K59 K6 K60 K61 K62 K63 K64 K65 K66 K67 K68 K69 K70 K71 K73 K74 K75 K76 K77 K78 K79 K80 K81 K82 K83 K84 K85 K86 K87 K88 K89 K90 K91 K92 K93 K94 K95 K96 K97 K98 K99 KA KAT KB KBA KCC KDW KEL KGM KGS KHY KHZ KI KIC KIP KJ KJO KL KLK KLX KMA KMH KMK KMQ KMT KNI KNM KNS KNT KO KPA KPH KPO KPP KR KSD KSH KT KTN KUR KVA KVR KVT KW KWH KWN KWO KWS KWT KWY KX L10 L11 L12 L13 L14 L15 L16 L17 L18 L19 L2 L20 L21 L23 L24 L25 L26 L27 L28 L29 L30 L31 L32 L33 L34 L35 L36 L37 L38 L39 L40 L41 L42 L43 L44 L45 L46 L47 L48 L49 L50 L51 L52 L53 L54 L55 L56 L57 L58 L59 L60 L63 L64 L65 L66 L67 L68 L69 L70 L71 L72 L73 L74 L75 L76 L77 L78 L79 L80 L81 L82 L83 L84 L85 L86 L87 L88 L89 L90 L91 L92 L93 L94 L95 L96 L98 L99 LA LAC LBR LBT LD LEF LF LH LK LM LN LO LP LPA LR LS LTN LTR LUB LUM LUX LY M1 M10 M11 M12 M13 M14 M15 M16 M17 M18 M19 M20 M21 M22 M23 M24 M25 M26 M27 M29 M30 M31 M32 M33 M34 M35 M36 M37 M38 M39 M4 M40 M41 M42 M43 M44 M45 M46 M47 M48 M49 M5 M50 M51 M52 M53 M55 M56 M57 M58 M59 M60 M61 M62 M63 M64 M65 M66 M67 M68 M69 M7 M70 M71 M72 M73 M74 M75 M76 M77 M78 M79 M80 M81 M82 M83 M84 M85 M86 M87 M88 M89 M9 M90 M91 M92 M93 M94 M95 M96 M97 M98 M99 MAH MAL MAM MAR MAW MBE MBF MBR MC MCU MD MGM MHZ MIK MIL MIN MIO MIU MKD MKM MKW MLD MLT MMK MMQ MMT MND MNJ MON MPA MQD MQH MQM MQS MQW MRD MRM MRW MSK MTK MTQ MTR MTS MTZ MVA MWH N1 N10 N11 N12 N13 N14 N15 N16 N17 N18 N19 N20 N21 N22 N23 N24 N25 N26 N27 N28 N29 N3 N30 N31 N32 N33 N34 N35 N36 N37 N38 N39 N40 N41 N42 N43 N44 N45 N46 N47 N48 N49 N50 N51 N52 N53 N54 N55 N56 N57 N58 N59 N60 N61 N62 N63 N64 N65 N66 N67 N68 N69 N70 N71 N72 N73 N74 N75 N76 N77 N78 N79 N80 N81 N82 N83 N84 N85 N86 N87 N88 N89 N90 N91 N92 N93 N94 N95 N96 N97 N98 N99 NA NAR NCL NEW NF NIL NIU NL NM3 NMI NMP NPT NT NTU NU NX OA ODE ODG ODK ODM OHM ON ONZ OPM OT OZA OZI P1 P10 P11 P12 P13 P14 P15 P16 P17 P18 P19 P2 P20 P21 P22 P23 P24 P25 P26 P27 P28 P29 P30 P31 P32 P33 P34 P35 P36 P37 P38 P39 P40 P41 P42 P43 P44 P45 P46 P47 P48 P49 P5 P50 P51 P52 P53 P54 P55 P56 P57 P58 P59 P60 P61 P62 P63 P64 P65 P66 P67 P68 P69 P70 P71 P72 P73 P74 P75 P76 P77 P78 P79 P80 P81 P82 P83 P84 P85 P86 P87 P88 P89 P90 P91 P92 P93 P94 P95 P96 P97 P98 P99 PAL PD PFL PGL PI PLA PO PQ PR PS PTD PTI PTL PTN Q10 Q11 Q12 Q13 Q14 Q15 Q16 Q17 Q18 Q19 Q20 Q21 Q22 Q23 Q24 Q25 Q26 Q27 Q28 Q29 Q3 Q30 Q31 Q32 Q33 Q34 Q35 Q36 Q37 Q38 Q39 Q40 Q41 Q42 QA QAN QB QR QTD QTI QTL QTR R1 R9 RH RM ROM RP RPM RPS RT S3 S4 SAN SCO SCR SEC SET SG SIE SM3 SMI SQ SQR SR STC STI STK STL STN STW SW SX SYR T0 T3 TAH TAN TI TIC TIP TKM TMS TNE TP TPI TPR TQD TRL TST TTS U1 U2 UB UC VA VLT VP W2 WA WB WCD WE WEB WEE WG WHR WM WSD WTT X1 YDK YDQ YRD Z11 Z9 ZP ZZ X1A X1B X1D X1F X1G X1W X2C X3A X3H X43 X44 X4A X4B X4C X4D X4F X4G X4H X5H X5L X5M X6H X6P X7A X7B X8A X8B X8C XAA XAB XAC XAD XAE XAF XAG XAH XAI XAJ XAL XAM XAP XAT XAV XB4 XBA XBB XBC XBD XBE XBF XBG XBH XBI XBJ XBK XBL XBM XBN XBO XBP XBQ XBR XBS XBT XBU XBV XBW XBX XBY XBZ XCA XCB XCC XCD XCE XCF XCG XCH XCI XCJ XCK XCL XCM XCN XCO XCP XCQ XCR XCS XCT XCU XCV XCW XCX XCY XCZ XDA XDB XDC XDG XDH XDI XDJ XDK XDL XDM XDN XDP XDR XDS XDT XDU XDV XDW XDX XDY XEC XED XEE XEF XEG XEH XEI XEN XFB XFC XFD XFE XFI XFL XFO XFP XFR XFT XFW XFX XGB XGI XGL XGR XGU XGY XGZ XHA XHB XHC XHG XHN XHR XIA XIB XIC XID XIE XIF XIG XIH XIK XIL XIN XIZ XJB XJC XJG XJR XJT XJY XKG XKI XLE XLG XLT XLU XLV XLZ XMA XMB XMC XME XMR XMS XMT XMW XMX XNA XNE XNF XNG XNS XNT XNU XNV XO1 XO2 XO3 XO4 XO5 XO6 XO7 XO8 XO9 XOA XOB XOC XOD XOE XOF XOG XOH XOI XOJ XOK XOL XOM XON XOP XOQ XOR XOS XOT XOU XOV XOW XOX XOY XOZ XP1 XP2 XP3 XP4 XPA XPB XPC XPD XPE XPF XPG XPH XPI XPJ XPK XPL XPN XPO XPP XPR XPT XPU XPV XPX XPY XPZ XQA XQB XQC XQD XQF XQG XQH XQJ XQK XQL XQM XQN XQP XQQ XQR XQS XRD XRG XRJ XRK XRL XRO XRT XRZ XSA XSB XSC XSD XSE XSH XSI XSK XSL XSM XSO XSP XSS XST XSU XSV XSW XSX XSY XSZ XT1 XTB XTC XTD XTE XTG XTI XTK XTL XTN XTO XTR XTS XTT XTU XTV XTW XTY XTZ XUC XUN XVA XVG XVI XVK XVL XVN XVO XVP XVQ XVR XVS XVY XWA XWB XWC XWD XWF XWG XWH XWJ XWK XWL XWM XWN XWP XWQ XWR XWS XWT XWU XWV XWW XWX XWY XWZ XXA XXB XXC XXD XXF XXG XXH XXJ XXK XYA XYB XYC XYD XYF XYG XYH XYJ XYK XYL XYM XYN XYP XYQ XYR XYS XYT XYV XYW XYX XYY XYZ XZA XZB XZC XZD XZF XZG XZH XZJ XZK XZL XZM XZN XZP XZQ XZR XZS XZT XZU XZV XZW XZX XZY XZZ ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "unitCode")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-23", Flag: "fatal", Message: "[BR-CL-23]-Unit code MUST be coded according to the UN/ECE Recommendation 20 with Rec 21 extension", Location: d.Location(c0)})
	}
}

// contexte : cbc:EmbeddedDocumentBinaryObject[@mimeCode]
func m102(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 352) && rt.Exists(d.AttrSeq(node, "", "mimeCode")))
}

func r102(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-24] ((@mimeCode = 'application/pdf' or @mimeCode = 'image/png' or @mimeCode = 'image/jpeg' or @mimeCode = 'text/csv' or @mimeCode = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' or @mimeCode = 'application/vnd.oasis.opendocument.spreadsheet'))
	if !(((((rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "application/pdf", rt.Eq) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "image/png", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "image/jpeg", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "text/csv", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", rt.Eq)) || rt.AnyStr(d.AttrSeq(c0, "", "mimeCode"), "application/vnd.oasis.opendocument.spreadsheet", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-24", Flag: "fatal", Message: "[BR-CL-24]-For Mime code in attribute use MIMEMediaType.", Location: d.Location(c0)})
	}
}

// contexte : cbc:EndpointID[@schemeID]
func m103(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && rt.Exists(d.AttrSeq(node, "", "schemeID")))
}

func r103(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-25] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0007 0009 0037 0060 0088 0096 0097 0106 0130 0135 0142 0147 0151 0154 0158 0170 0177 0183 0184 0188 0190 0191 0192 0193 0194 0195 0196 0198 0199 0200 0201 0202 0203 0204 0205 0208 0209 0210 0211 0212 0213 0215 0216 0217 0218 0221 0225 0230 0235 0240 0244 0242 0245 0246 0248 9910 9913 9914 9915 9918 9919 9920 9922 9923 9924 9925 9926 9927 9928 9929 9930 9931 9932 9933 9934 9935 9936 9937 9938 9939 9940 9941 9942 9943 9944 9945 9946 9947 9948 9949 9950 9951 9952 9953 9957 9959 9960 AN AQ AS AU EM ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0007 0009 0037 0060 0088 0096 0097 0106 0130 0135 0142 0147 0151 0154 0158 0170 0177 0183 0184 0188 0190 0191 0192 0193 0194 0195 0196 0198 0199 0200 0201 0202 0203 0204 0205 0208 0209 0210 0211 0212 0213 0215 0216 0217 0218 0221 0225 0230 0235 0240 0244 0242 0245 0246 0248 9910 9913 9914 9915 9918 9919 9920 9922 9923 9924 9925 9926 9927 9928 9929 9930 9931 9932 9933 9934 9935 9936 9937 9938 9939 9940 9941 9942 9943 9944 9945 9946 9947 9948 9949 9950 9951 9952 9953 9957 9959 9960 AN AQ AS AU EM ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-25", Flag: "fatal", Message: "[BR-CL-25]-Endpoint identifier scheme identifier MUST belong to the CEF EAS code list", Location: d.Location(c0)})
	}
}

// contexte : cac:DeliveryLocation/cbc:ID[@schemeID]
func m104(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && rt.Exists(d.AttrSeq(node, "", "schemeID")) && func() bool { p3248, ok := d.Parent(node); return ok && (ix.Code(p3248) == 13) }())
}

func r104(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CL-26] ((not(contains(normalize-space(@schemeID), ' ')) and contains(' 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 0249 0250 0251 ', concat(' ', normalize-space(@schemeID), ' '))))
	if !(!strings.Contains(rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID"))), " ") && strings.Contains(" 0002 0003 0004 0005 0006 0007 0008 0009 0010 0011 0012 0013 0014 0015 0016 0017 0018 0019 0020 0021 0022 0023 0024 0025 0026 0027 0028 0029 0030 0031 0032 0033 0034 0035 0036 0037 0038 0039 0040 0041 0042 0043 0044 0045 0046 0047 0048 0049 0050 0051 0052 0053 0054 0055 0056 0057 0058 0059 0060 0061 0062 0063 0064 0065 0066 0067 0068 0069 0070 0071 0072 0073 0074 0075 0076 0077 0078 0079 0080 0081 0082 0083 0084 0085 0086 0087 0088 0089 0090 0091 0093 0094 0095 0096 0097 0098 0099 0100 0101 0102 0104 0105 0106 0107 0108 0109 0110 0111 0112 0113 0114 0115 0116 0117 0118 0119 0120 0121 0122 0123 0124 0125 0126 0127 0128 0129 0130 0131 0132 0133 0134 0135 0136 0137 0138 0139 0140 0141 0142 0143 0144 0145 0146 0147 0148 0149 0150 0151 0152 0153 0154 0155 0156 0157 0158 0159 0160 0161 0162 0163 0164 0165 0166 0167 0168 0169 0170 0171 0172 0173 0174 0175 0176 0177 0178 0179 0180 0183 0184 0185 0186 0187 0188 0189 0190 0191 0192 0193 0194 0195 0196 0197 0198 0199 0200 0201 0202 0203 0204 0205 0206 0207 0208 0209 0210 0211 0212 0213 0214 0215 0216 0217 0218 0219 0220 0221 0222 0223 0224 0225 0226 0227 0228 0229 0230 0231 0232 0233 0234 0235 0236 0237 0238 0239 0240 0241 0242 0243 0244 0245 0246 0247 0248 0249 0250 0251 ", (" "+rt.NormalizeSpace(rt.FirstStr(d.AttrSeq(c0, "", "schemeID")))+" "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CL-26", Flag: "fatal", Message: "[BR-CL-26]-Delivery location identifier scheme identifier MUST belong to the ISO 6523 ICD code list", Location: d.Location(c0)})
	}
}

func dispatch(d *rt.Doc, ix *rt.Index, g *globals, n rt.Node, out *[]rt.ValidationError) {
	code := ix.Code(n)
	_ = code
	// pattern "UBL-model"
	switch code {
	case 1:
		if m1(d, ix, g, n) {
			r1(d, ix, g, n, out)
		}
	case 2:
		if m17(d, ix, g, n) {
			r17(d, ix, g, n, out)
		}
	case 3:
		if m2(d, ix, g, n) {
			r2(d, ix, g, n, out)
		} else if m24(d, ix, g, n) {
			r24(d, ix, g, n, out)
		}
	case 6:
		if m3(d, ix, g, n) {
			r3(d, ix, g, n, out)
		} else if m25(d, ix, g, n) {
			r25(d, ix, g, n, out)
		} else if m27(d, ix, g, n) {
			r27(d, ix, g, n, out)
		}
	case 9:
		if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		}
	case 11:
		if m21(d, ix, g, n) {
			r21(d, ix, g, n, out)
		}
	case 12:
		if m5(d, ix, g, n) {
			r5(d, ix, g, n, out)
		}
	case 15:
		if m6(d, ix, g, n) {
			r6(d, ix, g, n, out)
		} else if m7(d, ix, g, n) {
			r7(d, ix, g, n, out)
		} else if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		} else if m12(d, ix, g, n) {
			r12(d, ix, g, n, out)
		}
	case 17:
		if m9(d, ix, g, n) {
			r9(d, ix, g, n, out)
		}
	case 18:
		if m9(d, ix, g, n) {
			r9(d, ix, g, n, out)
		}
	case 20:
		if m31(d, ix, g, n) {
			r31(d, ix, g, n, out)
		} else if m32(d, ix, g, n) {
			r32(d, ix, g, n, out)
		} else if m33(d, ix, g, n) {
			r33(d, ix, g, n, out)
		} else if m35(d, ix, g, n) {
			r35(d, ix, g, n, out)
		} else if m36(d, ix, g, n) {
			r36(d, ix, g, n, out)
		} else if m37(d, ix, g, n) {
			r37(d, ix, g, n, out)
		} else if m39(d, ix, g, n) {
			r39(d, ix, g, n, out)
		} else if m40(d, ix, g, n) {
			r40(d, ix, g, n, out)
		} else if m41(d, ix, g, n) {
			r41(d, ix, g, n, out)
		} else if m43(d, ix, g, n) {
			r43(d, ix, g, n, out)
		} else if m44(d, ix, g, n) {
			r44(d, ix, g, n, out)
		} else if m45(d, ix, g, n) {
			r45(d, ix, g, n, out)
		} else if m47(d, ix, g, n) {
			r47(d, ix, g, n, out)
		} else if m48(d, ix, g, n) {
			r48(d, ix, g, n, out)
		} else if m49(d, ix, g, n) {
			r49(d, ix, g, n, out)
		} else if m51(d, ix, g, n) {
			r51(d, ix, g, n, out)
		} else if m52(d, ix, g, n) {
			r52(d, ix, g, n, out)
		} else if m53(d, ix, g, n) {
			r53(d, ix, g, n, out)
		} else if m55(d, ix, g, n) {
			r55(d, ix, g, n, out)
		} else if m56(d, ix, g, n) {
			r56(d, ix, g, n, out)
		} else if m57(d, ix, g, n) {
			r57(d, ix, g, n, out)
		} else if m59(d, ix, g, n) {
			r59(d, ix, g, n, out)
		} else if m60(d, ix, g, n) {
			r60(d, ix, g, n, out)
		} else if m61(d, ix, g, n) {
			r61(d, ix, g, n, out)
		} else if m63(d, ix, g, n) {
			r63(d, ix, g, n, out)
		} else if m64(d, ix, g, n) {
			r64(d, ix, g, n, out)
		} else if m65(d, ix, g, n) {
			r65(d, ix, g, n, out)
		}
	case 25:
		if m8(d, ix, g, n) {
			r8(d, ix, g, n, out)
		}
	case 30:
		if m10(d, ix, g, n) {
			r10(d, ix, g, n, out)
		}
	case 31:
		if m10(d, ix, g, n) {
			r10(d, ix, g, n, out)
		}
	case 41:
		if m23(d, ix, g, n) {
			r23(d, ix, g, n, out)
		}
	case 45:
		if m28(d, ix, g, n) {
			r28(d, ix, g, n, out)
		}
	case 47:
		if m34(d, ix, g, n) {
			r34(d, ix, g, n, out)
		} else if m38(d, ix, g, n) {
			r38(d, ix, g, n, out)
		} else if m42(d, ix, g, n) {
			r42(d, ix, g, n, out)
		} else if m46(d, ix, g, n) {
			r46(d, ix, g, n, out)
		} else if m50(d, ix, g, n) {
			r50(d, ix, g, n, out)
		} else if m54(d, ix, g, n) {
			r54(d, ix, g, n, out)
		} else if m58(d, ix, g, n) {
			r58(d, ix, g, n, out)
		} else if m62(d, ix, g, n) {
			r62(d, ix, g, n, out)
		} else if m66(d, ix, g, n) {
			r66(d, ix, g, n, out)
		}
	case 48:
		if m29(d, ix, g, n) {
			r29(d, ix, g, n, out)
		}
	case 49:
		if m30(d, ix, g, n) {
			r30(d, ix, g, n, out)
		}
	case 51:
		if m26(d, ix, g, n) {
			r26(d, ix, g, n, out)
		}
	case 53:
		if m13(d, ix, g, n) {
			r13(d, ix, g, n, out)
		} else if m14(d, ix, g, n) {
			r14(d, ix, g, n, out)
		}
	case 64:
		if m15(d, ix, g, n) {
			r15(d, ix, g, n, out)
		}
	case 66:
		if m16(d, ix, g, n) {
			r16(d, ix, g, n, out)
		}
	case 69:
		if m18(d, ix, g, n) {
			r18(d, ix, g, n, out)
		}
	case 70:
		if m19(d, ix, g, n) {
			r19(d, ix, g, n, out)
		}
	case 73:
		if m20(d, ix, g, n) {
			r20(d, ix, g, n, out)
		}
	case 75:
		if m22(d, ix, g, n) {
			r22(d, ix, g, n, out)
		}
	}
	// pattern "UBL-syntax"
	switch code {
	case 1:
		if m69(d, ix, g, n) {
			r69(d, ix, g, n, out)
		} else if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		}
	case 4:
		if m68(d, ix, g, n) {
			r68(d, ix, g, n, out)
		} else if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		}
	case 6:
		if m67(d, ix, g, n) {
			r67(d, ix, g, n, out)
		} else if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		}
	case 11:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m79(d, ix, g, n) {
			r79(d, ix, g, n, out)
		}
	case 12:
		if m67(d, ix, g, n) {
			r67(d, ix, g, n, out)
		} else if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		}
	case 14:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m72(d, ix, g, n) {
			r72(d, ix, g, n, out)
		}
	case 15:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m73(d, ix, g, n) {
			r73(d, ix, g, n, out)
		} else if m74(d, ix, g, n) {
			r74(d, ix, g, n, out)
		}
	case 17:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m76(d, ix, g, n) {
			r76(d, ix, g, n, out)
		}
	case 18:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m76(d, ix, g, n) {
			r76(d, ix, g, n, out)
		}
	case 30:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m77(d, ix, g, n) {
			r77(d, ix, g, n, out)
		}
	case 31:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m77(d, ix, g, n) {
			r77(d, ix, g, n, out)
		}
	case 48:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m82(d, ix, g, n) {
			r82(d, ix, g, n, out)
		}
	case 49:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m75(d, ix, g, n) {
			r75(d, ix, g, n, out)
		}
	case 51:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m81(d, ix, g, n) {
			r81(d, ix, g, n, out)
		}
	case 70:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		}
	case 75:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		}
	default:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		}
	}
	// pattern "Codesmodel"
	switch code {
	case 2:
		if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m89(d, ix, g, n) {
			r89(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		} else if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
		} else if m99(d, ix, g, n) {
			r99(d, ix, g, n, out)
		} else if m104(d, ix, g, n) {
			r104(d, ix, g, n, out)
		}
	case 3:
		if m103(d, ix, g, n) {
			r103(d, ix, g, n, out)
		}
	case 8:
		if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		}
	case 19:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 23:
		if m97(d, ix, g, n) {
			r97(d, ix, g, n, out)
		} else if m98(d, ix, g, n) {
			r98(d, ix, g, n, out)
		}
	case 24:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 26:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 27:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 28:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 29:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 32:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 33:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 34:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 35:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 38:
		if m83(d, ix, g, n) {
			r83(d, ix, g, n, out)
		}
	case 39:
		if m83(d, ix, g, n) {
			r83(d, ix, g, n, out)
		}
	case 40:
		if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		}
	case 44:
		if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		}
	case 46:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 50:
		if m90(d, ix, g, n) {
			r90(d, ix, g, n, out)
		}
	case 54:
		if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		}
	case 56:
		if m101(d, ix, g, n) {
			r101(d, ix, g, n, out)
		}
	case 57:
		if m101(d, ix, g, n) {
			r101(d, ix, g, n, out)
		}
	case 61:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 66:
		if m91(d, ix, g, n) {
			r91(d, ix, g, n, out)
		}
	case 74:
		if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		}
	case 77:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 80:
		if m100(d, ix, g, n) {
			r100(d, ix, g, n, out)
		}
	case 351:
		if m101(d, ix, g, n) {
			r101(d, ix, g, n, out)
		}
	case 352:
		if m102(d, ix, g, n) {
			r102(d, ix, g, n, out)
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
