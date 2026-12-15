// Code généré par sch2go — NE PAS MODIFIER.

package facturxbasicwlfacturxbasicwl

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
	AssertsTotal    = 337
	AssertsCompiled = 337
)

// Unsupported liste ce que le générateur n'a pas pu traduire.
var Unsupported = []rt.Unsupported{}

var re0 = regexp.MustCompile("\\s")

// document("FACTUR-X_BASIC-WL_codedb.xml") embarqué à la génération
var extDoc0 = sync.OnceValue(func() *rt.Doc {
	d, err := rt.ParseString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<!-- Factur-X release metadata\n     Version: 1.09.2\n     Release date: 2026-08-04\n     Effective date: 2026-09-01\n-->\n<codedb>\n  <cl id=\"1\">\n    <enumeration value=\"urn:factur-x.eu:1p0:basicwl\"/>\n    <enumeration value=\"urn:zugferd.de:2p0:basicwl\"/>\n  </cl>\n  <cl id=\"2\">\n    <enumeration value=\"71\"/>\n    <enumeration value=\"80\"/>\n    <enumeration value=\"81\"/>\n    <enumeration value=\"82\"/>\n    <enumeration value=\"83\"/>\n    <enumeration value=\"84\"/>\n    <enumeration value=\"102\"/>\n    <enumeration value=\"130\"/>\n    <enumeration value=\"202\"/>\n    <enumeration value=\"203\"/>\n    <enumeration value=\"204\"/>\n    <enumeration value=\"211\"/>\n    <enumeration value=\"218\"/>\n    <enumeration value=\"219\"/>\n    <enumeration value=\"261\"/>\n    <enumeration value=\"262\"/>\n    <enumeration value=\"295\"/>\n    <enumeration value=\"296\"/>\n    <enumeration value=\"308\"/>\n    <enumeration value=\"325\"/>\n    <enumeration value=\"326\"/>\n    <enumeration value=\"331\"/>\n    <enumeration value=\"380\"/>\n    <enumeration value=\"381\"/>\n    <enumeration value=\"382\"/>\n    <enumeration value=\"383\"/>\n    <enumeration value=\"384\"/>\n    <enumeration value=\"385\"/>\n    <enumeration value=\"386\"/>\n    <enumeration value=\"387\"/>\n    <enumeration value=\"388\"/>\n    <enumeration value=\"389\"/>\n    <enumeration value=\"390\"/>\n    <enumeration value=\"393\"/>\n    <enumeration value=\"394\"/>\n    <enumeration value=\"395\"/>\n    <enumeration value=\"396\"/>\n    <enumeration value=\"420\"/>\n    <enumeration value=\"456\"/>\n    <enumeration value=\"457\"/>\n    <enumeration value=\"458\"/>\n    <enumeration value=\"471\"/>\n    <enumeration value=\"472\"/>\n    <enumeration value=\"473\"/>\n    <enumeration value=\"500\"/>\n    <enumeration value=\"501\"/>\n    <enumeration value=\"502\"/>\n    <enumeration value=\"503\"/>\n    <enumeration value=\"527\"/>\n    <enumeration value=\"532\"/>\n    <enumeration value=\"553\"/>\n    <enumeration value=\"575\"/>\n    <enumeration value=\"623\"/>\n    <enumeration value=\"633\"/>\n    <enumeration value=\"751\"/>\n    <enumeration value=\"780\"/>\n    <enumeration value=\"817\"/>\n    <enumeration value=\"870\"/>\n    <enumeration value=\"875\"/>\n    <enumeration value=\"876\"/>\n    <enumeration value=\"877\"/>\n    <enumeration value=\"935\"/>\n  </cl>\n  <cl id=\"3\">\n    <enumeration value=\"102\"/>\n  </cl>\n  <cl id=\"4\">\n    <enumeration value=\"AAA\"/>\n    <enumeration value=\"AAB\"/>\n    <enumeration value=\"AAC\"/>\n    <enumeration value=\"AAD\"/>\n    <enumeration value=\"AAE\"/>\n    <enumeration value=\"AAF\"/>\n    <enumeration value=\"AAG\"/>\n    <enumeration value=\"AAI\"/>\n    <enumeration value=\"AAJ\"/>\n    <enumeration value=\"AAK\"/>\n    <enumeration value=\"AAL\"/>\n    <enumeration value=\"AAM\"/>\n    <enumeration value=\"AAN\"/>\n    <enumeration value=\"AAO\"/>\n    <enumeration value=\"AAP\"/>\n    <enumeration value=\"AAQ\"/>\n    <enumeration value=\"AAR\"/>\n    <enumeration value=\"AAS\"/>\n    <enumeration value=\"AAT\"/>\n    <enumeration value=\"AAU\"/>\n    <enumeration value=\"AAV\"/>\n    <enumeration value=\"AAW\"/>\n    <enumeration value=\"AAX\"/>\n    <enumeration value=\"AAY\"/>\n    <enumeration value=\"AAZ\"/>\n    <enumeration value=\"ABA\"/>\n    <enumeration value=\"ABB\"/>\n    <enumeration value=\"ABC\"/>\n    <enumeration value=\"ABD\"/>\n    <enumeration value=\"ABE\"/>\n    <enumeration value=\"ABF\"/>\n    <enumeration value=\"ABG\"/>\n    <enumeration value=\"ABH\"/>\n    <enumeration value=\"ABI\"/>\n    <enumeration value=\"ABJ\"/>\n    <enumeration value=\"ABK\"/>\n    <enumeration value=\"ABL\"/>\n    <enumeration value=\"ABM\"/>\n    <enumeration value=\"ABN\"/>\n    <enumeration value=\"ABO\"/>\n    <enumeration value=\"ABP\"/>\n    <enumeration value=\"ABQ\"/>\n    <enumeration value=\"ABR\"/>\n    <enumeration value=\"ABS\"/>\n    <enumeration value=\"ABT\"/>\n    <enumeration value=\"ABU\"/>\n    <enumeration value=\"ABV\"/>\n    <enumeration value=\"ABW\"/>\n    <enumeration value=\"ABX\"/>\n    <enumeration value=\"ABZ\"/>\n    <enumeration value=\"ACA\"/>\n    <enumeration value=\"ACB\"/>\n    <enumeration value=\"ACC\"/>\n    <enumeration value=\"ACD\"/>\n    <enumeration value=\"ACE\"/>\n    <enumeration value=\"ACF\"/>\n    <enumeration value=\"ACG\"/>\n    <enumeration value=\"ACH\"/>\n    <enumeration value=\"ACI\"/>\n    <enumeration value=\"ACJ\"/>\n    <enumeration value=\"ACK\"/>\n    <enumeration value=\"ACL\"/>\n    <enumeration value=\"ACM\"/>\n    <enumeration value=\"ACN\"/>\n    <enumeration value=\"ACO\"/>\n    <enumeration value=\"ACP\"/>\n    <enumeration value=\"ACQ\"/>\n    <enumeration value=\"ACR\"/>\n    <enumeration value=\"ACS\"/>\n    <enumeration value=\"ACT\"/>\n    <enumeration value=\"ACU\"/>\n    <enumeration value=\"ACV\"/>\n    <enumeration value=\"ACW\"/>\n    <enumeration value=\"ACX\"/>\n    <enumeration value=\"ACY\"/>\n    <enumeration value=\"ACZ\"/>\n    <enumeration value=\"ADA\"/>\n    <enumeration value=\"ADB\"/>\n    <enumeration value=\"ADC\"/>\n    <enumeration value=\"ADD\"/>\n    <enumeration value=\"ADE\"/>\n    <enumeration value=\"ADF\"/>\n    <enumeration value=\"ADG\"/>\n    <enumeration value=\"ADH\"/>\n    <enumeration value=\"ADI\"/>\n    <enumeration value=\"ADJ\"/>\n    <enumeration value=\"ADK\"/>\n    <enumeration value=\"ADL\"/>\n    <enumeration value=\"ADM\"/>\n    <enumeration value=\"ADN\"/>\n    <enumeration value=\"ADO\"/>\n    <enumeration value=\"ADP\"/>\n    <enumeration value=\"ADQ\"/>\n    <enumeration value=\"ADR\"/>\n    <enumeration value=\"ADS\"/>\n    <enumeration value=\"ADT\"/>\n    <enumeration value=\"ADU\"/>\n    <enumeration value=\"ADV\"/>\n    <enumeration value=\"ADW\"/>\n    <enumeration value=\"ADX\"/>\n    <enumeration value=\"ADY\"/>\n    <enumeration value=\"ADZ\"/>\n    <enumeration value=\"AEA\"/>\n    <enumeration value=\"AEB\"/>\n    <enumeration value=\"AEC\"/>\n    <enumeration value=\"AED\"/>\n    <enumeration value=\"AEE\"/>\n    <enumeration value=\"AEF\"/>\n    <enumeration value=\"AEG\"/>\n    <enumeration value=\"AEH\"/>\n    <enumeration value=\"AEI\"/>\n    <enumeration value=\"AEJ\"/>\n    <enumeration value=\"AEK\"/>\n    <enumeration value=\"AEL\"/>\n    <enumeration value=\"AEM\"/>\n    <enumeration value=\"AEN\"/>\n    <enumeration value=\"AEO\"/>\n    <enumeration value=\"AEP\"/>\n    <enumeration value=\"AEQ\"/>\n    <enumeration value=\"AER\"/>\n    <enumeration value=\"AES\"/>\n    <enumeration value=\"AET\"/>\n    <enumeration value=\"AEU\"/>\n    <enumeration value=\"AEV\"/>\n    <enumeration value=\"AEW\"/>\n    <enumeration value=\"AEX\"/>\n    <enumeration value=\"AEY\"/>\n    <enumeration value=\"AEZ\"/>\n    <enumeration value=\"AFA\"/>\n    <enumeration value=\"AFB\"/>\n    <enumeration value=\"AFC\"/>\n    <enumeration value=\"AFD\"/>\n    <enumeration value=\"AFE\"/>\n    <enumeration value=\"AFF\"/>\n    <enumeration value=\"AFG\"/>\n    <enumeration value=\"AFH\"/>\n    <enumeration value=\"AFI\"/>\n    <enumeration value=\"AFJ\"/>\n    <enumeration value=\"AFK\"/>\n    <enumeration value=\"AFL\"/>\n    <enumeration value=\"AFM\"/>\n    <enumeration value=\"AFN\"/>\n    <enumeration value=\"AFO\"/>\n    <enumeration value=\"AFP\"/>\n    <enumeration value=\"AFQ\"/>\n    <enumeration value=\"AFR\"/>\n    <enumeration value=\"AFS\"/>\n    <enumeration value=\"AFT\"/>\n    <enumeration value=\"AFU\"/>\n    <enumeration value=\"AFV\"/>\n    <enumeration value=\"AFW\"/>\n    <enumeration value=\"AFX\"/>\n    <enumeration value=\"AFY\"/>\n    <enumeration value=\"AFZ\"/>\n    <enumeration value=\"AGA\"/>\n    <enumeration value=\"AGB\"/>\n    <enumeration value=\"AGC\"/>\n    <enumeration value=\"AGD\"/>\n    <enumeration value=\"AGE\"/>\n    <enumeration value=\"AGF\"/>\n    <enumeration value=\"AGG\"/>\n    <enumeration value=\"AGH\"/>\n    <enumeration value=\"AGI\"/>\n    <enumeration value=\"AGJ\"/>\n    <enumeration value=\"AGK\"/>\n    <enumeration value=\"AGL\"/>\n    <enumeration value=\"AGM\"/>\n    <enumeration value=\"AGN\"/>\n    <enumeration value=\"AGO\"/>\n    <enumeration value=\"AGP\"/>\n    <enumeration value=\"AGQ\"/>\n    <enumeration value=\"AGR\"/>\n    <enumeration value=\"AGS\"/>\n    <enumeration value=\"AGT\"/>\n    <enumeration value=\"AGU\"/>\n    <enumeration value=\"AGV\"/>\n    <enumeration value=\"AGW\"/>\n    <enumeration value=\"AGX\"/>\n    <enumeration value=\"AGY\"/>\n    <enumeration value=\"AGZ\"/>\n    <enumeration value=\"AHA\"/>\n    <enumeration value=\"AHB\"/>\n    <enumeration value=\"AHC\"/>\n    <enumeration value=\"AHD\"/>\n    <enumeration value=\"AHE\"/>\n    <enumeration value=\"AHF\"/>\n    <enumeration value=\"AHG\"/>\n    <enumeration value=\"AHH\"/>\n    <enumeration value=\"AHI\"/>\n    <enumeration value=\"AHJ\"/>\n    <enumeration value=\"AHK\"/>\n    <enumeration value=\"AHL\"/>\n    <enumeration value=\"AHM\"/>\n    <enumeration value=\"AHN\"/>\n    <enumeration value=\"AHO\"/>\n    <enumeration value=\"AHP\"/>\n    <enumeration value=\"AHQ\"/>\n    <enumeration value=\"AHR\"/>\n    <enumeration value=\"AHS\"/>\n    <enumeration value=\"AHT\"/>\n    <enumeration value=\"AHU\"/>\n    <enumeration value=\"AHV\"/>\n    <enumeration value=\"AHW\"/>\n    <enumeration value=\"AHX\"/>\n    <enumeration value=\"AHY\"/>\n    <enumeration value=\"AHZ\"/>\n    <enumeration value=\"AIA\"/>\n    <enumeration value=\"AIB\"/>\n    <enumeration value=\"AIC\"/>\n    <enumeration value=\"AID\"/>\n    <enumeration value=\"AIE\"/>\n    <enumeration value=\"AIF\"/>\n    <enumeration value=\"AIG\"/>\n    <enumeration value=\"AIH\"/>\n    <enumeration value=\"AII\"/>\n    <enumeration value=\"AIJ\"/>\n    <enumeration value=\"AIK\"/>\n    <enumeration value=\"AIL\"/>\n    <enumeration value=\"AIM\"/>\n    <enumeration value=\"AIN\"/>\n    <enumeration value=\"AIO\"/>\n    <enumeration value=\"AIP\"/>\n    <enumeration value=\"AIQ\"/>\n    <enumeration value=\"AIR\"/>\n    <enumeration value=\"AIS\"/>\n    <enumeration value=\"AIT\"/>\n    <enumeration value=\"AIU\"/>\n    <enumeration value=\"AIV\"/>\n    <enumeration value=\"AIW\"/>\n    <enumeration value=\"AIX\"/>\n    <enumeration value=\"AIY\"/>\n    <enumeration value=\"AIZ\"/>\n    <enumeration value=\"AJA\"/>\n    <enumeration value=\"AJB\"/>\n    <enumeration value=\"ALC\"/>\n    <enumeration value=\"ALD\"/>\n    <enumeration value=\"ALE\"/>\n    <enumeration value=\"ALF\"/>\n    <enumeration value=\"ALG\"/>\n    <enumeration value=\"ALH\"/>\n    <enumeration value=\"ALI\"/>\n    <enumeration value=\"ALJ\"/>\n    <enumeration value=\"ALK\"/>\n    <enumeration value=\"ALL\"/>\n    <enumeration value=\"ALM\"/>\n    <enumeration value=\"ALN\"/>\n    <enumeration value=\"ALO\"/>\n    <enumeration value=\"ALP\"/>\n    <enumeration value=\"ALQ\"/>\n    <enumeration value=\"ARR\"/>\n    <enumeration value=\"ARS\"/>\n    <enumeration value=\"AUT\"/>\n    <enumeration value=\"AUU\"/>\n    <enumeration value=\"AUV\"/>\n    <enumeration value=\"AUW\"/>\n    <enumeration value=\"AUX\"/>\n    <enumeration value=\"AUY\"/>\n    <enumeration value=\"AUZ\"/>\n    <enumeration value=\"AVA\"/>\n    <enumeration value=\"AVB\"/>\n    <enumeration value=\"AVC\"/>\n    <enumeration value=\"AVD\"/>\n    <enumeration value=\"AVE\"/>\n    <enumeration value=\"AVF\"/>\n    <enumeration value=\"BAG\"/>\n    <enumeration value=\"BAH\"/>\n    <enumeration value=\"BAI\"/>\n    <enumeration value=\"BAJ\"/>\n    <enumeration value=\"BAK\"/>\n    <enumeration value=\"BAL\"/>\n    <enumeration value=\"BAM\"/>\n    <enumeration value=\"BAN\"/>\n    <enumeration value=\"BAO\"/>\n    <enumeration value=\"BAP\"/>\n    <enumeration value=\"BAQ\"/>\n    <enumeration value=\"BAR\"/>\n    <enumeration value=\"BAS\"/>\n    <enumeration value=\"BAT\"/>\n    <enumeration value=\"BAU\"/>\n    <enumeration value=\"BAV\"/>\n    <enumeration value=\"BAW\"/>\n    <enumeration value=\"BAX\"/>\n    <enumeration value=\"BAY\"/>\n    <enumeration value=\"BAZ\"/>\n    <enumeration value=\"BBA\"/>\n    <enumeration value=\"BBB\"/>\n    <enumeration value=\"BLC\"/>\n    <enumeration value=\"BLD\"/>\n    <enumeration value=\"BLE\"/>\n    <enumeration value=\"BLF\"/>\n    <enumeration value=\"BLG\"/>\n    <enumeration value=\"BLH\"/>\n    <enumeration value=\"BLI\"/>\n    <enumeration value=\"BLJ\"/>\n    <enumeration value=\"BLK\"/>\n    <enumeration value=\"BLL\"/>\n    <enumeration value=\"BLM\"/>\n    <enumeration value=\"BLN\"/>\n    <enumeration value=\"BLO\"/>\n    <enumeration value=\"BLP\"/>\n    <enumeration value=\"BLQ\"/>\n    <enumeration value=\"BLR\"/>\n    <enumeration value=\"BLS\"/>\n    <enumeration value=\"BLT\"/>\n    <enumeration value=\"BLU\"/>\n    <enumeration value=\"BLV\"/>\n    <enumeration value=\"BLW\"/>\n    <enumeration value=\"BLX\"/>\n    <enumeration value=\"BLY\"/>\n    <enumeration value=\"BLZ\"/>\n    <enumeration value=\"BMA\"/>\n    <enumeration value=\"BMB\"/>\n    <enumeration value=\"BMC\"/>\n    <enumeration value=\"BMD\"/>\n    <enumeration value=\"BME\"/>\n    <enumeration value=\"BMF\"/>\n    <enumeration value=\"BMG\"/>\n    <enumeration value=\"BMH\"/>\n    <enumeration value=\"CCI\"/>\n    <enumeration value=\"CCJ\"/>\n    <enumeration value=\"CCK\"/>\n    <enumeration value=\"CCL\"/>\n    <enumeration value=\"CCM\"/>\n    <enumeration value=\"CCN\"/>\n    <enumeration value=\"CCO\"/>\n    <enumeration value=\"CEX\"/>\n    <enumeration value=\"CHG\"/>\n    <enumeration value=\"CIP\"/>\n    <enumeration value=\"CLP\"/>\n    <enumeration value=\"CLR\"/>\n    <enumeration value=\"COI\"/>\n    <enumeration value=\"CUR\"/>\n    <enumeration value=\"CUS\"/>\n    <enumeration value=\"DAR\"/>\n    <enumeration value=\"DCL\"/>\n    <enumeration value=\"DEL\"/>\n    <enumeration value=\"DIN\"/>\n    <enumeration value=\"DOC\"/>\n    <enumeration value=\"DUT\"/>\n    <enumeration value=\"EUR\"/>\n    <enumeration value=\"FBC\"/>\n    <enumeration value=\"GBL\"/>\n    <enumeration value=\"GEN\"/>\n    <enumeration value=\"GS7\"/>\n    <enumeration value=\"HAN\"/>\n    <enumeration value=\"HAZ\"/>\n    <enumeration value=\"ICN\"/>\n    <enumeration value=\"IIN\"/>\n    <enumeration value=\"IMI\"/>\n    <enumeration value=\"IND\"/>\n    <enumeration value=\"INS\"/>\n    <enumeration value=\"INV\"/>\n    <enumeration value=\"IRP\"/>\n    <enumeration value=\"ITR\"/>\n    <enumeration value=\"ITS\"/>\n    <enumeration value=\"LAN\"/>\n    <enumeration value=\"LIN\"/>\n    <enumeration value=\"LOI\"/>\n    <enumeration value=\"MCO\"/>\n    <enumeration value=\"MDH\"/>\n    <enumeration value=\"MKS\"/>\n    <enumeration value=\"ORI\"/>\n    <enumeration value=\"OSI\"/>\n    <enumeration value=\"PAC\"/>\n    <enumeration value=\"PAI\"/>\n    <enumeration value=\"PAY\"/>\n    <enumeration value=\"PKG\"/>\n    <enumeration value=\"PKT\"/>\n    <enumeration value=\"PMD\"/>\n    <enumeration value=\"PMT\"/>\n    <enumeration value=\"PRD\"/>\n    <enumeration value=\"PRF\"/>\n    <enumeration value=\"PRI\"/>\n    <enumeration value=\"PUR\"/>\n    <enumeration value=\"QIN\"/>\n    <enumeration value=\"QQD\"/>\n    <enumeration value=\"QUT\"/>\n    <enumeration value=\"RAH\"/>\n    <enumeration value=\"REG\"/>\n    <enumeration value=\"RET\"/>\n    <enumeration value=\"REV\"/>\n    <enumeration value=\"RQR\"/>\n    <enumeration value=\"SAF\"/>\n    <enumeration value=\"SIC\"/>\n    <enumeration value=\"SIN\"/>\n    <enumeration value=\"SLR\"/>\n    <enumeration value=\"SPA\"/>\n    <enumeration value=\"SPG\"/>\n    <enumeration value=\"SPH\"/>\n    <enumeration value=\"SPP\"/>\n    <enumeration value=\"SPT\"/>\n    <enumeration value=\"SRN\"/>\n    <enumeration value=\"SSR\"/>\n    <enumeration value=\"SUR\"/>\n    <enumeration value=\"TCA\"/>\n    <enumeration value=\"TDT\"/>\n    <enumeration value=\"TRA\"/>\n    <enumeration value=\"TRR\"/>\n    <enumeration value=\"TXD\"/>\n    <enumeration value=\"WHI\"/>\n    <enumeration value=\"ZZZ\"/>\n  </cl>\n  <cl id=\"5\">\n    <enumeration value=\"0002\"/>\n    <enumeration value=\"0003\"/>\n    <enumeration value=\"0004\"/>\n    <enumeration value=\"0005\"/>\n    <enumeration value=\"0006\"/>\n    <enumeration value=\"0007\"/>\n    <enumeration value=\"0008\"/>\n    <enumeration value=\"0009\"/>\n    <enumeration value=\"0010\"/>\n    <enumeration value=\"0011\"/>\n    <enumeration value=\"0012\"/>\n    <enumeration value=\"0013\"/>\n    <enumeration value=\"0014\"/>\n    <enumeration value=\"0015\"/>\n    <enumeration value=\"0016\"/>\n    <enumeration value=\"0017\"/>\n    <enumeration value=\"0018\"/>\n    <enumeration value=\"0019\"/>\n    <enumeration value=\"0020\"/>\n    <enumeration value=\"0021\"/>\n    <enumeration value=\"0022\"/>\n    <enumeration value=\"0023\"/>\n    <enumeration value=\"0024\"/>\n    <enumeration value=\"0025\"/>\n    <enumeration value=\"0026\"/>\n    <enumeration value=\"0027\"/>\n    <enumeration value=\"0028\"/>\n    <enumeration value=\"0029\"/>\n    <enumeration value=\"0030\"/>\n    <enumeration value=\"0031\"/>\n    <enumeration value=\"0032\"/>\n    <enumeration value=\"0033\"/>\n    <enumeration value=\"0034\"/>\n    <enumeration value=\"0035\"/>\n    <enumeration value=\"0036\"/>\n    <enumeration value=\"0037\"/>\n    <enumeration value=\"0038\"/>\n    <enumeration value=\"0039\"/>\n    <enumeration value=\"0040\"/>\n    <enumeration value=\"0041\"/>\n    <enumeration value=\"0042\"/>\n    <enumeration value=\"0043\"/>\n    <enumeration value=\"0044\"/>\n    <enumeration value=\"0045\"/>\n    <enumeration value=\"0046\"/>\n    <enumeration value=\"0047\"/>\n    <enumeration value=\"0048\"/>\n    <enumeration value=\"0049\"/>\n    <enumeration value=\"0050\"/>\n    <enumeration value=\"0051\"/>\n    <enumeration value=\"0052\"/>\n    <enumeration value=\"0053\"/>\n    <enumeration value=\"0054\"/>\n    <enumeration value=\"0055\"/>\n    <enumeration value=\"0056\"/>\n    <enumeration value=\"0057\"/>\n    <enumeration value=\"0058\"/>\n    <enumeration value=\"0059\"/>\n    <enumeration value=\"0060\"/>\n    <enumeration value=\"0061\"/>\n    <enumeration value=\"0062\"/>\n    <enumeration value=\"0063\"/>\n    <enumeration value=\"0064\"/>\n    <enumeration value=\"0065\"/>\n    <enumeration value=\"0066\"/>\n    <enumeration value=\"0067\"/>\n    <enumeration value=\"0068\"/>\n    <enumeration value=\"0069\"/>\n    <enumeration value=\"0070\"/>\n    <enumeration value=\"0071\"/>\n    <enumeration value=\"0072\"/>\n    <enumeration value=\"0073\"/>\n    <enumeration value=\"0074\"/>\n    <enumeration value=\"0075\"/>\n    <enumeration value=\"0076\"/>\n    <enumeration value=\"0077\"/>\n    <enumeration value=\"0078\"/>\n    <enumeration value=\"0079\"/>\n    <enumeration value=\"0080\"/>\n    <enumeration value=\"0081\"/>\n    <enumeration value=\"0082\"/>\n    <enumeration value=\"0083\"/>\n    <enumeration value=\"0084\"/>\n    <enumeration value=\"0085\"/>\n    <enumeration value=\"0086\"/>\n    <enumeration value=\"0087\"/>\n    <enumeration value=\"0088\"/>\n    <enumeration value=\"0089\"/>\n    <enumeration value=\"0090\"/>\n    <enumeration value=\"0091\"/>\n    <enumeration value=\"0093\"/>\n    <enumeration value=\"0094\"/>\n    <enumeration value=\"0095\"/>\n    <enumeration value=\"0096\"/>\n    <enumeration value=\"0097\"/>\n    <enumeration value=\"0098\"/>\n    <enumeration value=\"0099\"/>\n    <enumeration value=\"0100\"/>\n    <enumeration value=\"0101\"/>\n    <enumeration value=\"0102\"/>\n    <enumeration value=\"0104\"/>\n    <enumeration value=\"0105\"/>\n    <enumeration value=\"0106\"/>\n    <enumeration value=\"0107\"/>\n    <enumeration value=\"0108\"/>\n    <enumeration value=\"0109\"/>\n    <enumeration value=\"0110\"/>\n    <enumeration value=\"0111\"/>\n    <enumeration value=\"0112\"/>\n    <enumeration value=\"0113\"/>\n    <enumeration value=\"0114\"/>\n    <enumeration value=\"0115\"/>\n    <enumeration value=\"0116\"/>\n    <enumeration value=\"0117\"/>\n    <enumeration value=\"0118\"/>\n    <enumeration value=\"0119\"/>\n    <enumeration value=\"0120\"/>\n    <enumeration value=\"0121\"/>\n    <enumeration value=\"0122\"/>\n    <enumeration value=\"0123\"/>\n    <enumeration value=\"0124\"/>\n    <enumeration value=\"0125\"/>\n    <enumeration value=\"0126\"/>\n    <enumeration value=\"0127\"/>\n    <enumeration value=\"0128\"/>\n    <enumeration value=\"0129\"/>\n    <enumeration value=\"0130\"/>\n    <enumeration value=\"0131\"/>\n    <enumeration value=\"0132\"/>\n    <enumeration value=\"0133\"/>\n    <enumeration value=\"0134\"/>\n    <enumeration value=\"0135\"/>\n    <enumeration value=\"0136\"/>\n    <enumeration value=\"0137\"/>\n    <enumeration value=\"0138\"/>\n    <enumeration value=\"0139\"/>\n    <enumeration value=\"0140\"/>\n    <enumeration value=\"0141\"/>\n    <enumeration value=\"0142\"/>\n    <enumeration value=\"0143\"/>\n    <enumeration value=\"0144\"/>\n    <enumeration value=\"0145\"/>\n    <enumeration value=\"0146\"/>\n    <enumeration value=\"0147\"/>\n    <enumeration value=\"0148\"/>\n    <enumeration value=\"0149\"/>\n    <enumeration value=\"0150\"/>\n    <enumeration value=\"0151\"/>\n    <enumeration value=\"0152\"/>\n    <enumeration value=\"0153\"/>\n    <enumeration value=\"0154\"/>\n    <enumeration value=\"0155\"/>\n    <enumeration value=\"0156\"/>\n    <enumeration value=\"0157\"/>\n    <enumeration value=\"0158\"/>\n    <enumeration value=\"0159\"/>\n    <enumeration value=\"0160\"/>\n    <enumeration value=\"0161\"/>\n    <enumeration value=\"0162\"/>\n    <enumeration value=\"0163\"/>\n    <enumeration value=\"0164\"/>\n    <enumeration value=\"0165\"/>\n    <enumeration value=\"0166\"/>\n    <enumeration value=\"0167\"/>\n    <enumeration value=\"0168\"/>\n    <enumeration value=\"0169\"/>\n    <enumeration value=\"0170\"/>\n    <enumeration value=\"0171\"/>\n    <enumeration value=\"0172\"/>\n    <enumeration value=\"0173\"/>\n    <enumeration value=\"0174\"/>\n    <enumeration value=\"0175\"/>\n    <enumeration value=\"0176\"/>\n    <enumeration value=\"0177\"/>\n    <enumeration value=\"0178\"/>\n    <enumeration value=\"0179\"/>\n    <enumeration value=\"0180\"/>\n    <enumeration value=\"0183\"/>\n    <enumeration value=\"0184\"/>\n    <enumeration value=\"0185\"/>\n    <enumeration value=\"0186\"/>\n    <enumeration value=\"0187\"/>\n    <enumeration value=\"0188\"/>\n    <enumeration value=\"0189\"/>\n    <enumeration value=\"0190\"/>\n    <enumeration value=\"0191\"/>\n    <enumeration value=\"0192\"/>\n    <enumeration value=\"0193\"/>\n    <enumeration value=\"0194\"/>\n    <enumeration value=\"0195\"/>\n    <enumeration value=\"0196\"/>\n    <enumeration value=\"0197\"/>\n    <enumeration value=\"0198\"/>\n    <enumeration value=\"0199\"/>\n    <enumeration value=\"0200\"/>\n    <enumeration value=\"0201\"/>\n    <enumeration value=\"0202\"/>\n    <enumeration value=\"0203\"/>\n    <enumeration value=\"0204\"/>\n    <enumeration value=\"0205\"/>\n    <enumeration value=\"0206\"/>\n    <enumeration value=\"0207\"/>\n    <enumeration value=\"0208\"/>\n    <enumeration value=\"0209\"/>\n    <enumeration value=\"0210\"/>\n    <enumeration value=\"0211\"/>\n    <enumeration value=\"0212\"/>\n    <enumeration value=\"0213\"/>\n    <enumeration value=\"0214\"/>\n    <enumeration value=\"0215\"/>\n    <enumeration value=\"0216\"/>\n    <enumeration value=\"0217\"/>\n    <enumeration value=\"0218\"/>\n    <enumeration value=\"0219\"/>\n    <enumeration value=\"0220\"/>\n    <enumeration value=\"0221\"/>\n    <enumeration value=\"0222\"/>\n    <enumeration value=\"0223\"/>\n    <enumeration value=\"0224\"/>\n    <enumeration value=\"0225\"/>\n    <enumeration value=\"0226\"/>\n    <enumeration value=\"0227\"/>\n    <enumeration value=\"0228\"/>\n    <enumeration value=\"0229\"/>\n    <enumeration value=\"0230\"/>\n    <enumeration value=\"0231\"/>\n    <enumeration value=\"0232\"/>\n    <enumeration value=\"0233\"/>\n    <enumeration value=\"0234\"/>\n    <enumeration value=\"0235\"/>\n    <enumeration value=\"0236\"/>\n    <enumeration value=\"0237\"/>\n    <enumeration value=\"0238\"/>\n    <enumeration value=\"0239\"/>\n    <enumeration value=\"0240\"/>\n  </cl>\n  <cl id=\"6\">\n    <enumeration value=\"0002\"/>\n    <enumeration value=\"0003\"/>\n    <enumeration value=\"0004\"/>\n    <enumeration value=\"0005\"/>\n    <enumeration value=\"0006\"/>\n    <enumeration value=\"0007\"/>\n    <enumeration value=\"0008\"/>\n    <enumeration value=\"0009\"/>\n    <enumeration value=\"0010\"/>\n    <enumeration value=\"0011\"/>\n    <enumeration value=\"0012\"/>\n    <enumeration value=\"0013\"/>\n    <enumeration value=\"0014\"/>\n    <enumeration value=\"0015\"/>\n    <enumeration value=\"0016\"/>\n    <enumeration value=\"0017\"/>\n    <enumeration value=\"0018\"/>\n    <enumeration value=\"0019\"/>\n    <enumeration value=\"0020\"/>\n    <enumeration value=\"0021\"/>\n    <enumeration value=\"0022\"/>\n    <enumeration value=\"0023\"/>\n    <enumeration value=\"0024\"/>\n    <enumeration value=\"0025\"/>\n    <enumeration value=\"0026\"/>\n    <enumeration value=\"0027\"/>\n    <enumeration value=\"0028\"/>\n    <enumeration value=\"0029\"/>\n    <enumeration value=\"0030\"/>\n    <enumeration value=\"0031\"/>\n    <enumeration value=\"0032\"/>\n    <enumeration value=\"0033\"/>\n    <enumeration value=\"0034\"/>\n    <enumeration value=\"0035\"/>\n    <enumeration value=\"0036\"/>\n    <enumeration value=\"0037\"/>\n    <enumeration value=\"0038\"/>\n    <enumeration value=\"0039\"/>\n    <enumeration value=\"0040\"/>\n    <enumeration value=\"0041\"/>\n    <enumeration value=\"0042\"/>\n    <enumeration value=\"0043\"/>\n    <enumeration value=\"0044\"/>\n    <enumeration value=\"0045\"/>\n    <enumeration value=\"0046\"/>\n    <enumeration value=\"0047\"/>\n    <enumeration value=\"0048\"/>\n    <enumeration value=\"0049\"/>\n    <enumeration value=\"0050\"/>\n    <enumeration value=\"0051\"/>\n    <enumeration value=\"0052\"/>\n    <enumeration value=\"0053\"/>\n    <enumeration value=\"0054\"/>\n    <enumeration value=\"0055\"/>\n    <enumeration value=\"0056\"/>\n    <enumeration value=\"0057\"/>\n    <enumeration value=\"0058\"/>\n    <enumeration value=\"0059\"/>\n    <enumeration value=\"0060\"/>\n    <enumeration value=\"0061\"/>\n    <enumeration value=\"0062\"/>\n    <enumeration value=\"0063\"/>\n    <enumeration value=\"0064\"/>\n    <enumeration value=\"0065\"/>\n    <enumeration value=\"0066\"/>\n    <enumeration value=\"0067\"/>\n    <enumeration value=\"0068\"/>\n    <enumeration value=\"0069\"/>\n    <enumeration value=\"0070\"/>\n    <enumeration value=\"0071\"/>\n    <enumeration value=\"0072\"/>\n    <enumeration value=\"0073\"/>\n    <enumeration value=\"0074\"/>\n    <enumeration value=\"0075\"/>\n    <enumeration value=\"0076\"/>\n    <enumeration value=\"0077\"/>\n    <enumeration value=\"0078\"/>\n    <enumeration value=\"0079\"/>\n    <enumeration value=\"0080\"/>\n    <enumeration value=\"0081\"/>\n    <enumeration value=\"0082\"/>\n    <enumeration value=\"0083\"/>\n    <enumeration value=\"0084\"/>\n    <enumeration value=\"0085\"/>\n    <enumeration value=\"0086\"/>\n    <enumeration value=\"0087\"/>\n    <enumeration value=\"0088\"/>\n    <enumeration value=\"0089\"/>\n    <enumeration value=\"0090\"/>\n    <enumeration value=\"0091\"/>\n    <enumeration value=\"0093\"/>\n    <enumeration value=\"0094\"/>\n    <enumeration value=\"0095\"/>\n    <enumeration value=\"0096\"/>\n    <enumeration value=\"0097\"/>\n    <enumeration value=\"0098\"/>\n    <enumeration value=\"0099\"/>\n    <enumeration value=\"0100\"/>\n    <enumeration value=\"0101\"/>\n    <enumeration value=\"0102\"/>\n    <enumeration value=\"0104\"/>\n    <enumeration value=\"0105\"/>\n    <enumeration value=\"0106\"/>\n    <enumeration value=\"0107\"/>\n    <enumeration value=\"0108\"/>\n    <enumeration value=\"0109\"/>\n    <enumeration value=\"0110\"/>\n    <enumeration value=\"0111\"/>\n    <enumeration value=\"0112\"/>\n    <enumeration value=\"0113\"/>\n    <enumeration value=\"0114\"/>\n    <enumeration value=\"0115\"/>\n    <enumeration value=\"0116\"/>\n    <enumeration value=\"0117\"/>\n    <enumeration value=\"0118\"/>\n    <enumeration value=\"0119\"/>\n    <enumeration value=\"0120\"/>\n    <enumeration value=\"0121\"/>\n    <enumeration value=\"0122\"/>\n    <enumeration value=\"0123\"/>\n    <enumeration value=\"0124\"/>\n    <enumeration value=\"0125\"/>\n    <enumeration value=\"0126\"/>\n    <enumeration value=\"0127\"/>\n    <enumeration value=\"0128\"/>\n    <enumeration value=\"0129\"/>\n    <enumeration value=\"0130\"/>\n    <enumeration value=\"0131\"/>\n    <enumeration value=\"0132\"/>\n    <enumeration value=\"0133\"/>\n    <enumeration value=\"0134\"/>\n    <enumeration value=\"0135\"/>\n    <enumeration value=\"0136\"/>\n    <enumeration value=\"0137\"/>\n    <enumeration value=\"0138\"/>\n    <enumeration value=\"0139\"/>\n    <enumeration value=\"0140\"/>\n    <enumeration value=\"0141\"/>\n    <enumeration value=\"0142\"/>\n    <enumeration value=\"0143\"/>\n    <enumeration value=\"0144\"/>\n    <enumeration value=\"0145\"/>\n    <enumeration value=\"0146\"/>\n    <enumeration value=\"0147\"/>\n    <enumeration value=\"0148\"/>\n    <enumeration value=\"0149\"/>\n    <enumeration value=\"0150\"/>\n    <enumeration value=\"0151\"/>\n    <enumeration value=\"0152\"/>\n    <enumeration value=\"0153\"/>\n    <enumeration value=\"0154\"/>\n    <enumeration value=\"0155\"/>\n    <enumeration value=\"0156\"/>\n    <enumeration value=\"0157\"/>\n    <enumeration value=\"0158\"/>\n    <enumeration value=\"0159\"/>\n    <enumeration value=\"0160\"/>\n    <enumeration value=\"0161\"/>\n    <enumeration value=\"0162\"/>\n    <enumeration value=\"0163\"/>\n    <enumeration value=\"0164\"/>\n    <enumeration value=\"0165\"/>\n    <enumeration value=\"0166\"/>\n    <enumeration value=\"0167\"/>\n    <enumeration value=\"0168\"/>\n    <enumeration value=\"0169\"/>\n    <enumeration value=\"0170\"/>\n    <enumeration value=\"0171\"/>\n    <enumeration value=\"0172\"/>\n    <enumeration value=\"0173\"/>\n    <enumeration value=\"0174\"/>\n    <enumeration value=\"0175\"/>\n    <enumeration value=\"0176\"/>\n    <enumeration value=\"0177\"/>\n    <enumeration value=\"0178\"/>\n    <enumeration value=\"0179\"/>\n    <enumeration value=\"0180\"/>\n    <enumeration value=\"0183\"/>\n    <enumeration value=\"0184\"/>\n    <enumeration value=\"0185\"/>\n    <enumeration value=\"0186\"/>\n    <enumeration value=\"0187\"/>\n    <enumeration value=\"0188\"/>\n    <enumeration value=\"0189\"/>\n    <enumeration value=\"0190\"/>\n    <enumeration value=\"0191\"/>\n    <enumeration value=\"0192\"/>\n    <enumeration value=\"0193\"/>\n    <enumeration value=\"0194\"/>\n    <enumeration value=\"0195\"/>\n    <enumeration value=\"0196\"/>\n    <enumeration value=\"0197\"/>\n    <enumeration value=\"0198\"/>\n    <enumeration value=\"0199\"/>\n    <enumeration value=\"0200\"/>\n    <enumeration value=\"0201\"/>\n    <enumeration value=\"0202\"/>\n    <enumeration value=\"0203\"/>\n    <enumeration value=\"0204\"/>\n    <enumeration value=\"0205\"/>\n    <enumeration value=\"0206\"/>\n    <enumeration value=\"0207\"/>\n    <enumeration value=\"0208\"/>\n    <enumeration value=\"0209\"/>\n    <enumeration value=\"0210\"/>\n    <enumeration value=\"0211\"/>\n    <enumeration value=\"0212\"/>\n    <enumeration value=\"0213\"/>\n    <enumeration value=\"0214\"/>\n    <enumeration value=\"0215\"/>\n    <enumeration value=\"0216\"/>\n    <enumeration value=\"0217\"/>\n    <enumeration value=\"0218\"/>\n    <enumeration value=\"0219\"/>\n    <enumeration value=\"0220\"/>\n    <enumeration value=\"0221\"/>\n    <enumeration value=\"0222\"/>\n    <enumeration value=\"0223\"/>\n    <enumeration value=\"0224\"/>\n    <enumeration value=\"0225\"/>\n    <enumeration value=\"0226\"/>\n    <enumeration value=\"0227\"/>\n    <enumeration value=\"0228\"/>\n    <enumeration value=\"0229\"/>\n    <enumeration value=\"0230\"/>\n    <enumeration value=\"0231\"/>\n    <enumeration value=\"0232\"/>\n    <enumeration value=\"0233\"/>\n    <enumeration value=\"0234\"/>\n    <enumeration value=\"0235\"/>\n    <enumeration value=\"0236\"/>\n    <enumeration value=\"0237\"/>\n    <enumeration value=\"0238\"/>\n    <enumeration value=\"0239\"/>\n    <enumeration value=\"0240\"/>\n    <enumeration value=\"0241\"/>\n    <enumeration value=\"0242\"/>\n    <enumeration value=\"0243\"/>\n    <enumeration value=\"0244\"/>\n    <enumeration value=\"0245\"/>\n    <enumeration value=\"0246\"/>\n    <enumeration value=\"0247\"/>\n    <enumeration value=\"0248\"/>\n  </cl>\n  <cl id=\"7\">\n    <enumeration value=\"1A\"/>\n    <enumeration value=\"AD\"/>\n    <enumeration value=\"AE\"/>\n    <enumeration value=\"AF\"/>\n    <enumeration value=\"AG\"/>\n    <enumeration value=\"AI\"/>\n    <enumeration value=\"AL\"/>\n    <enumeration value=\"AM\"/>\n    <enumeration value=\"AO\"/>\n    <enumeration value=\"AQ\"/>\n    <enumeration value=\"AR\"/>\n    <enumeration value=\"AS\"/>\n    <enumeration value=\"AT\"/>\n    <enumeration value=\"AU\"/>\n    <enumeration value=\"AW\"/>\n    <enumeration value=\"AX\"/>\n    <enumeration value=\"AZ\"/>\n    <enumeration value=\"BA\"/>\n    <enumeration value=\"BB\"/>\n    <enumeration value=\"BD\"/>\n    <enumeration value=\"BE\"/>\n    <enumeration value=\"BF\"/>\n    <enumeration value=\"BG\"/>\n    <enumeration value=\"BH\"/>\n    <enumeration value=\"BI\"/>\n    <enumeration value=\"BJ\"/>\n    <enumeration value=\"BL\"/>\n    <enumeration value=\"BM\"/>\n    <enumeration value=\"BN\"/>\n    <enumeration value=\"BO\"/>\n    <enumeration value=\"BQ\"/>\n    <enumeration value=\"BR\"/>\n    <enumeration value=\"BS\"/>\n    <enumeration value=\"BT\"/>\n    <enumeration value=\"BV\"/>\n    <enumeration value=\"BW\"/>\n    <enumeration value=\"BY\"/>\n    <enumeration value=\"BZ\"/>\n    <enumeration value=\"CA\"/>\n    <enumeration value=\"CC\"/>\n    <enumeration value=\"CD\"/>\n    <enumeration value=\"CF\"/>\n    <enumeration value=\"CG\"/>\n    <enumeration value=\"CH\"/>\n    <enumeration value=\"CI\"/>\n    <enumeration value=\"CK\"/>\n    <enumeration value=\"CL\"/>\n    <enumeration value=\"CM\"/>\n    <enumeration value=\"CN\"/>\n    <enumeration value=\"CO\"/>\n    <enumeration value=\"CR\"/>\n    <enumeration value=\"CU\"/>\n    <enumeration value=\"CV\"/>\n    <enumeration value=\"CW\"/>\n    <enumeration value=\"CX\"/>\n    <enumeration value=\"CY\"/>\n    <enumeration value=\"CZ\"/>\n    <enumeration value=\"DE\"/>\n    <enumeration value=\"DJ\"/>\n    <enumeration value=\"DK\"/>\n    <enumeration value=\"DM\"/>\n    <enumeration value=\"DO\"/>\n    <enumeration value=\"DZ\"/>\n    <enumeration value=\"EC\"/>\n    <enumeration value=\"EE\"/>\n    <enumeration value=\"EG\"/>\n    <enumeration value=\"EH\"/>\n    <enumeration value=\"ER\"/>\n    <enumeration value=\"ES\"/>\n    <enumeration value=\"ET\"/>\n    <enumeration value=\"FI\"/>\n    <enumeration value=\"FJ\"/>\n    <enumeration value=\"FK\"/>\n    <enumeration value=\"FM\"/>\n    <enumeration value=\"FO\"/>\n    <enumeration value=\"FR\"/>\n    <enumeration value=\"GA\"/>\n    <enumeration value=\"GB\"/>\n    <enumeration value=\"GD\"/>\n    <enumeration value=\"GE\"/>\n    <enumeration value=\"GF\"/>\n    <enumeration value=\"GG\"/>\n    <enumeration value=\"GH\"/>\n    <enumeration value=\"GI\"/>\n    <enumeration value=\"GL\"/>\n    <enumeration value=\"GM\"/>\n    <enumeration value=\"GN\"/>\n    <enumeration value=\"GP\"/>\n    <enumeration value=\"GQ\"/>\n    <enumeration value=\"GR\"/>\n    <enumeration value=\"GS\"/>\n    <enumeration value=\"GT\"/>\n    <enumeration value=\"GU\"/>\n    <enumeration value=\"GW\"/>\n    <enumeration value=\"GY\"/>\n    <enumeration value=\"HK\"/>\n    <enumeration value=\"HM\"/>\n    <enumeration value=\"HN\"/>\n    <enumeration value=\"HR\"/>\n    <enumeration value=\"HT\"/>\n    <enumeration value=\"HU\"/>\n    <enumeration value=\"ID\"/>\n    <enumeration value=\"IE\"/>\n    <enumeration value=\"IL\"/>\n    <enumeration value=\"IM\"/>\n    <enumeration value=\"IN\"/>\n    <enumeration value=\"IO\"/>\n    <enumeration value=\"IQ\"/>\n    <enumeration value=\"IR\"/>\n    <enumeration value=\"IS\"/>\n    <enumeration value=\"IT\"/>\n    <enumeration value=\"JE\"/>\n    <enumeration value=\"JM\"/>\n    <enumeration value=\"JO\"/>\n    <enumeration value=\"JP\"/>\n    <enumeration value=\"KE\"/>\n    <enumeration value=\"KG\"/>\n    <enumeration value=\"KH\"/>\n    <enumeration value=\"KI\"/>\n    <enumeration value=\"KM\"/>\n    <enumeration value=\"KN\"/>\n    <enumeration value=\"KP\"/>\n    <enumeration value=\"KR\"/>\n    <enumeration value=\"KW\"/>\n    <enumeration value=\"KY\"/>\n    <enumeration value=\"KZ\"/>\n    <enumeration value=\"LA\"/>\n    <enumeration value=\"LB\"/>\n    <enumeration value=\"LC\"/>\n    <enumeration value=\"LI\"/>\n    <enumeration value=\"LK\"/>\n    <enumeration value=\"LR\"/>\n    <enumeration value=\"LS\"/>\n    <enumeration value=\"LT\"/>\n    <enumeration value=\"LU\"/>\n    <enumeration value=\"LV\"/>\n    <enumeration value=\"LY\"/>\n    <enumeration value=\"MA\"/>\n    <enumeration value=\"MC\"/>\n    <enumeration value=\"MD\"/>\n    <enumeration value=\"ME\"/>\n    <enumeration value=\"MF\"/>\n    <enumeration value=\"MG\"/>\n    <enumeration value=\"MH\"/>\n    <enumeration value=\"MK\"/>\n    <enumeration value=\"ML\"/>\n    <enumeration value=\"MM\"/>\n    <enumeration value=\"MN\"/>\n    <enumeration value=\"MO\"/>\n    <enumeration value=\"MP\"/>\n    <enumeration value=\"MQ\"/>\n    <enumeration value=\"MR\"/>\n    <enumeration value=\"MS\"/>\n    <enumeration value=\"MT\"/>\n    <enumeration value=\"MU\"/>\n    <enumeration value=\"MV\"/>\n    <enumeration value=\"MW\"/>\n    <enumeration value=\"MX\"/>\n    <enumeration value=\"MY\"/>\n    <enumeration value=\"MZ\"/>\n    <enumeration value=\"NA\"/>\n    <enumeration value=\"NC\"/>\n    <enumeration value=\"NE\"/>\n    <enumeration value=\"NF\"/>\n    <enumeration value=\"NG\"/>\n    <enumeration value=\"NI\"/>\n    <enumeration value=\"NL\"/>\n    <enumeration value=\"NO\"/>\n    <enumeration value=\"NP\"/>\n    <enumeration value=\"NR\"/>\n    <enumeration value=\"NU\"/>\n    <enumeration value=\"NZ\"/>\n    <enumeration value=\"OM\"/>\n    <enumeration value=\"PA\"/>\n    <enumeration value=\"PE\"/>\n    <enumeration value=\"PF\"/>\n    <enumeration value=\"PG\"/>\n    <enumeration value=\"PH\"/>\n    <enumeration value=\"PK\"/>\n    <enumeration value=\"PL\"/>\n    <enumeration value=\"PM\"/>\n    <enumeration value=\"PN\"/>\n    <enumeration value=\"PR\"/>\n    <enumeration value=\"PS\"/>\n    <enumeration value=\"PT\"/>\n    <enumeration value=\"PW\"/>\n    <enumeration value=\"PY\"/>\n    <enumeration value=\"QA\"/>\n    <enumeration value=\"RE\"/>\n    <enumeration value=\"RO\"/>\n    <enumeration value=\"RS\"/>\n    <enumeration value=\"RU\"/>\n    <enumeration value=\"RW\"/>\n    <enumeration value=\"SA\"/>\n    <enumeration value=\"SB\"/>\n    <enumeration value=\"SC\"/>\n    <enumeration value=\"SD\"/>\n    <enumeration value=\"SE\"/>\n    <enumeration value=\"SG\"/>\n    <enumeration value=\"SH\"/>\n    <enumeration value=\"SI\"/>\n    <enumeration value=\"SJ\"/>\n    <enumeration value=\"SK\"/>\n    <enumeration value=\"SL\"/>\n    <enumeration value=\"SM\"/>\n    <enumeration value=\"SN\"/>\n    <enumeration value=\"SO\"/>\n    <enumeration value=\"SR\"/>\n    <enumeration value=\"SS\"/>\n    <enumeration value=\"ST\"/>\n    <enumeration value=\"SV\"/>\n    <enumeration value=\"SX\"/>\n    <enumeration value=\"SY\"/>\n    <enumeration value=\"SZ\"/>\n    <enumeration value=\"TC\"/>\n    <enumeration value=\"TD\"/>\n    <enumeration value=\"TF\"/>\n    <enumeration value=\"TG\"/>\n    <enumeration value=\"TH\"/>\n    <enumeration value=\"TJ\"/>\n    <enumeration value=\"TK\"/>\n    <enumeration value=\"TL\"/>\n    <enumeration value=\"TM\"/>\n    <enumeration value=\"TN\"/>\n    <enumeration value=\"TO\"/>\n    <enumeration value=\"TR\"/>\n    <enumeration value=\"TT\"/>\n    <enumeration value=\"TV\"/>\n    <enumeration value=\"TW\"/>\n    <enumeration value=\"TZ\"/>\n    <enumeration value=\"UA\"/>\n    <enumeration value=\"UG\"/>\n    <enumeration value=\"UM\"/>\n    <enumeration value=\"US\"/>\n    <enumeration value=\"UY\"/>\n    <enumeration value=\"UZ\"/>\n    <enumeration value=\"VA\"/>\n    <enumeration value=\"VC\"/>\n    <enumeration value=\"VE\"/>\n    <enumeration value=\"VG\"/>\n    <enumeration value=\"VI\"/>\n    <enumeration value=\"VN\"/>\n    <enumeration value=\"VU\"/>\n    <enumeration value=\"WF\"/>\n    <enumeration value=\"WS\"/>\n    <enumeration value=\"XI\"/>\n    <enumeration value=\"YE\"/>\n    <enumeration value=\"YT\"/>\n    <enumeration value=\"ZA\"/>\n    <enumeration value=\"ZM\"/>\n    <enumeration value=\"ZW\"/>\n    <enumeration value=\"1A\"/>\n    <enumeration value=\"XI\"/>\n  </cl>\n  <cl id=\"8\">\n    <enumeration value=\"0002\"/>\n    <enumeration value=\"0007\"/>\n    <enumeration value=\"0009\"/>\n    <enumeration value=\"0037\"/>\n    <enumeration value=\"0060\"/>\n    <enumeration value=\"0088\"/>\n    <enumeration value=\"0096\"/>\n    <enumeration value=\"0097\"/>\n    <enumeration value=\"0106\"/>\n    <enumeration value=\"0130\"/>\n    <enumeration value=\"0135\"/>\n    <enumeration value=\"0142\"/>\n    <enumeration value=\"0147\"/>\n    <enumeration value=\"0151\"/>\n    <enumeration value=\"0154\"/>\n    <enumeration value=\"0158\"/>\n    <enumeration value=\"0170\"/>\n    <enumeration value=\"0177\"/>\n    <enumeration value=\"0183\"/>\n    <enumeration value=\"0184\"/>\n    <enumeration value=\"0188\"/>\n    <enumeration value=\"0190\"/>\n    <enumeration value=\"0191\"/>\n    <enumeration value=\"0192\"/>\n    <enumeration value=\"0193\"/>\n    <enumeration value=\"0194\"/>\n    <enumeration value=\"0195\"/>\n    <enumeration value=\"0196\"/>\n    <enumeration value=\"0198\"/>\n    <enumeration value=\"0199\"/>\n    <enumeration value=\"0200\"/>\n    <enumeration value=\"0201\"/>\n    <enumeration value=\"0202\"/>\n    <enumeration value=\"0203\"/>\n    <enumeration value=\"0204\"/>\n    <enumeration value=\"0205\"/>\n    <enumeration value=\"0208\"/>\n    <enumeration value=\"0209\"/>\n    <enumeration value=\"0210\"/>\n    <enumeration value=\"0211\"/>\n    <enumeration value=\"0212\"/>\n    <enumeration value=\"0213\"/>\n    <enumeration value=\"0215\"/>\n    <enumeration value=\"0216\"/>\n    <enumeration value=\"0217\"/>\n    <enumeration value=\"0218\"/>\n    <enumeration value=\"0221\"/>\n    <enumeration value=\"0225\"/>\n    <enumeration value=\"0230\"/>\n    <enumeration value=\"0235\"/>\n    <enumeration value=\"0240\"/>\n    <enumeration value=\"0242\"/>\n    <enumeration value=\"0244\"/>\n    <enumeration value=\"0245\"/>\n    <enumeration value=\"0246\"/>\n    <enumeration value=\"0248\"/>\n    <enumeration value=\"9910\"/>\n    <enumeration value=\"9913\"/>\n    <enumeration value=\"9914\"/>\n    <enumeration value=\"9915\"/>\n    <enumeration value=\"9918\"/>\n    <enumeration value=\"9919\"/>\n    <enumeration value=\"9920\"/>\n    <enumeration value=\"9922\"/>\n    <enumeration value=\"9923\"/>\n    <enumeration value=\"9924\"/>\n    <enumeration value=\"9925\"/>\n    <enumeration value=\"9926\"/>\n    <enumeration value=\"9927\"/>\n    <enumeration value=\"9928\"/>\n    <enumeration value=\"9929\"/>\n    <enumeration value=\"9930\"/>\n    <enumeration value=\"9931\"/>\n    <enumeration value=\"9932\"/>\n    <enumeration value=\"9933\"/>\n    <enumeration value=\"9934\"/>\n    <enumeration value=\"9935\"/>\n    <enumeration value=\"9936\"/>\n    <enumeration value=\"9937\"/>\n    <enumeration value=\"9938\"/>\n    <enumeration value=\"9939\"/>\n    <enumeration value=\"9940\"/>\n    <enumeration value=\"9941\"/>\n    <enumeration value=\"9942\"/>\n    <enumeration value=\"9943\"/>\n    <enumeration value=\"9944\"/>\n    <enumeration value=\"9945\"/>\n    <enumeration value=\"9946\"/>\n    <enumeration value=\"9947\"/>\n    <enumeration value=\"9948\"/>\n    <enumeration value=\"9949\"/>\n    <enumeration value=\"9950\"/>\n    <enumeration value=\"9951\"/>\n    <enumeration value=\"9952\"/>\n    <enumeration value=\"9953\"/>\n    <enumeration value=\"9957\"/>\n    <enumeration value=\"9959\"/>\n    <enumeration value=\"AN\"/>\n    <enumeration value=\"AQ\"/>\n    <enumeration value=\"AS\"/>\n    <enumeration value=\"AU\"/>\n    <enumeration value=\"EM\"/>\n  </cl>\n  <cl id=\"9\">\n    <enumeration value=\"VA\"/>\n  </cl>\n  <cl id=\"10\">\n    <enumeration value=\"VA\"/>\n  </cl>\n  <cl id=\"11\">\n    <enumeration value=\"AED\"/>\n    <enumeration value=\"AFN\"/>\n    <enumeration value=\"ALL\"/>\n    <enumeration value=\"AMD\"/>\n    <enumeration value=\"AOA\"/>\n    <enumeration value=\"ARS\"/>\n    <enumeration value=\"AUD\"/>\n    <enumeration value=\"AWG\"/>\n    <enumeration value=\"AZN\"/>\n    <enumeration value=\"BAM\"/>\n    <enumeration value=\"BBD\"/>\n    <enumeration value=\"BDT\"/>\n    <enumeration value=\"BHD\"/>\n    <enumeration value=\"BIF\"/>\n    <enumeration value=\"BMD\"/>\n    <enumeration value=\"BND\"/>\n    <enumeration value=\"BOB\"/>\n    <enumeration value=\"BOV\"/>\n    <enumeration value=\"BRL\"/>\n    <enumeration value=\"BSD\"/>\n    <enumeration value=\"BTN\"/>\n    <enumeration value=\"BWP\"/>\n    <enumeration value=\"BYN\"/>\n    <enumeration value=\"BZD\"/>\n    <enumeration value=\"CAD\"/>\n    <enumeration value=\"CDF\"/>\n    <enumeration value=\"CHE\"/>\n    <enumeration value=\"CHF\"/>\n    <enumeration value=\"CHW\"/>\n    <enumeration value=\"CLF\"/>\n    <enumeration value=\"CLP\"/>\n    <enumeration value=\"CNH\"/>\n    <enumeration value=\"CNY\"/>\n    <enumeration value=\"COP\"/>\n    <enumeration value=\"COU\"/>\n    <enumeration value=\"CRC\"/>\n    <enumeration value=\"CUP\"/>\n    <enumeration value=\"CVE\"/>\n    <enumeration value=\"CZK\"/>\n    <enumeration value=\"DJF\"/>\n    <enumeration value=\"DKK\"/>\n    <enumeration value=\"DOP\"/>\n    <enumeration value=\"DZD\"/>\n    <enumeration value=\"EGP\"/>\n    <enumeration value=\"ERN\"/>\n    <enumeration value=\"ETB\"/>\n    <enumeration value=\"EUR\"/>\n    <enumeration value=\"FJD\"/>\n    <enumeration value=\"FKP\"/>\n    <enumeration value=\"GBP\"/>\n    <enumeration value=\"GEL\"/>\n    <enumeration value=\"GHS\"/>\n    <enumeration value=\"GIP\"/>\n    <enumeration value=\"GMD\"/>\n    <enumeration value=\"GNF\"/>\n    <enumeration value=\"GTQ\"/>\n    <enumeration value=\"GYD\"/>\n    <enumeration value=\"HKD\"/>\n    <enumeration value=\"HNL\"/>\n    <enumeration value=\"HTG\"/>\n    <enumeration value=\"HUF\"/>\n    <enumeration value=\"IDR\"/>\n    <enumeration value=\"ILS\"/>\n    <enumeration value=\"INR\"/>\n    <enumeration value=\"IQD\"/>\n    <enumeration value=\"IRR\"/>\n    <enumeration value=\"ISK\"/>\n    <enumeration value=\"JMD\"/>\n    <enumeration value=\"JOD\"/>\n    <enumeration value=\"JPY\"/>\n    <enumeration value=\"KES\"/>\n    <enumeration value=\"KGS\"/>\n    <enumeration value=\"KHR\"/>\n    <enumeration value=\"KMF\"/>\n    <enumeration value=\"KPW\"/>\n    <enumeration value=\"KRW\"/>\n    <enumeration value=\"KWD\"/>\n    <enumeration value=\"KYD\"/>\n    <enumeration value=\"KZT\"/>\n    <enumeration value=\"LAK\"/>\n    <enumeration value=\"LBP\"/>\n    <enumeration value=\"LKR\"/>\n    <enumeration value=\"LRD\"/>\n    <enumeration value=\"LSL\"/>\n    <enumeration value=\"LYD\"/>\n    <enumeration value=\"MAD\"/>\n    <enumeration value=\"MDL\"/>\n    <enumeration value=\"MGA\"/>\n    <enumeration value=\"MKD\"/>\n    <enumeration value=\"MMK\"/>\n    <enumeration value=\"MNT\"/>\n    <enumeration value=\"MOP\"/>\n    <enumeration value=\"MRU\"/>\n    <enumeration value=\"MUR\"/>\n    <enumeration value=\"MVR\"/>\n    <enumeration value=\"MWK\"/>\n    <enumeration value=\"MXN\"/>\n    <enumeration value=\"MXV\"/>\n    <enumeration value=\"MYR\"/>\n    <enumeration value=\"MZN\"/>\n    <enumeration value=\"NAD\"/>\n    <enumeration value=\"NGN\"/>\n    <enumeration value=\"NIO\"/>\n    <enumeration value=\"NOK\"/>\n    <enumeration value=\"NPR\"/>\n    <enumeration value=\"NZD\"/>\n    <enumeration value=\"OMR\"/>\n    <enumeration value=\"PAB\"/>\n    <enumeration value=\"PEN\"/>\n    <enumeration value=\"PGK\"/>\n    <enumeration value=\"PHP\"/>\n    <enumeration value=\"PKR\"/>\n    <enumeration value=\"PLN\"/>\n    <enumeration value=\"PYG\"/>\n    <enumeration value=\"QAR\"/>\n    <enumeration value=\"RON\"/>\n    <enumeration value=\"RSD\"/>\n    <enumeration value=\"RUB\"/>\n    <enumeration value=\"RWF\"/>\n    <enumeration value=\"SAR\"/>\n    <enumeration value=\"SBD\"/>\n    <enumeration value=\"SCR\"/>\n    <enumeration value=\"SDG\"/>\n    <enumeration value=\"SEK\"/>\n    <enumeration value=\"SGD\"/>\n    <enumeration value=\"SHP\"/>\n    <enumeration value=\"SLE\"/>\n    <enumeration value=\"SOS\"/>\n    <enumeration value=\"SRD\"/>\n    <enumeration value=\"SSP\"/>\n    <enumeration value=\"STN\"/>\n    <enumeration value=\"SVC\"/>\n    <enumeration value=\"SYP\"/>\n    <enumeration value=\"SZL\"/>\n    <enumeration value=\"THB\"/>\n    <enumeration value=\"TJS\"/>\n    <enumeration value=\"TMT\"/>\n    <enumeration value=\"TND\"/>\n    <enumeration value=\"TOP\"/>\n    <enumeration value=\"TRY\"/>\n    <enumeration value=\"TTD\"/>\n    <enumeration value=\"TWD\"/>\n    <enumeration value=\"TZS\"/>\n    <enumeration value=\"UAH\"/>\n    <enumeration value=\"UGX\"/>\n    <enumeration value=\"USD\"/>\n    <enumeration value=\"USN\"/>\n    <enumeration value=\"UYI\"/>\n    <enumeration value=\"UYU\"/>\n    <enumeration value=\"UYW\"/>\n    <enumeration value=\"UZS\"/>\n    <enumeration value=\"VED\"/>\n    <enumeration value=\"VES\"/>\n    <enumeration value=\"VND\"/>\n    <enumeration value=\"VUV\"/>\n    <enumeration value=\"WST\"/>\n    <enumeration value=\"XAF\"/>\n    <enumeration value=\"XAG\"/>\n    <enumeration value=\"XAU\"/>\n    <enumeration value=\"XBA\"/>\n    <enumeration value=\"XBB\"/>\n    <enumeration value=\"XBC\"/>\n    <enumeration value=\"XBD\"/>\n    <enumeration value=\"XCD\"/>\n    <enumeration value=\"XCG\"/>\n    <enumeration value=\"XDR\"/>\n    <enumeration value=\"XOF\"/>\n    <enumeration value=\"XPD\"/>\n    <enumeration value=\"XPF\"/>\n    <enumeration value=\"XPT\"/>\n    <enumeration value=\"XSU\"/>\n    <enumeration value=\"XTS\"/>\n    <enumeration value=\"XUA\"/>\n    <enumeration value=\"XXX\"/>\n    <enumeration value=\"YER\"/>\n    <enumeration value=\"ZAR\"/>\n    <enumeration value=\"ZMW\"/>\n    <enumeration value=\"ZWG\"/>\n  </cl>\n  <cl id=\"12\">\n    <enumeration value=\"1\"/>\n    <enumeration value=\"2\"/>\n    <enumeration value=\"3\"/>\n    <enumeration value=\"4\"/>\n    <enumeration value=\"5\"/>\n    <enumeration value=\"6\"/>\n    <enumeration value=\"7\"/>\n    <enumeration value=\"8\"/>\n    <enumeration value=\"9\"/>\n    <enumeration value=\"10\"/>\n    <enumeration value=\"11\"/>\n    <enumeration value=\"12\"/>\n    <enumeration value=\"13\"/>\n    <enumeration value=\"14\"/>\n    <enumeration value=\"15\"/>\n    <enumeration value=\"16\"/>\n    <enumeration value=\"17\"/>\n    <enumeration value=\"18\"/>\n    <enumeration value=\"19\"/>\n    <enumeration value=\"20\"/>\n    <enumeration value=\"21\"/>\n    <enumeration value=\"22\"/>\n    <enumeration value=\"23\"/>\n    <enumeration value=\"24\"/>\n    <enumeration value=\"25\"/>\n    <enumeration value=\"26\"/>\n    <enumeration value=\"27\"/>\n    <enumeration value=\"28\"/>\n    <enumeration value=\"29\"/>\n    <enumeration value=\"30\"/>\n    <enumeration value=\"31\"/>\n    <enumeration value=\"32\"/>\n    <enumeration value=\"33\"/>\n    <enumeration value=\"34\"/>\n    <enumeration value=\"35\"/>\n    <enumeration value=\"36\"/>\n    <enumeration value=\"37\"/>\n    <enumeration value=\"38\"/>\n    <enumeration value=\"39\"/>\n    <enumeration value=\"40\"/>\n    <enumeration value=\"41\"/>\n    <enumeration value=\"42\"/>\n    <enumeration value=\"43\"/>\n    <enumeration value=\"44\"/>\n    <enumeration value=\"45\"/>\n    <enumeration value=\"46\"/>\n    <enumeration value=\"47\"/>\n    <enumeration value=\"48\"/>\n    <enumeration value=\"49\"/>\n    <enumeration value=\"50\"/>\n    <enumeration value=\"51\"/>\n    <enumeration value=\"52\"/>\n    <enumeration value=\"53\"/>\n    <enumeration value=\"54\"/>\n    <enumeration value=\"55\"/>\n    <enumeration value=\"56\"/>\n    <enumeration value=\"57\"/>\n    <enumeration value=\"58\"/>\n    <enumeration value=\"59\"/>\n    <enumeration value=\"60\"/>\n    <enumeration value=\"61\"/>\n    <enumeration value=\"62\"/>\n    <enumeration value=\"63\"/>\n    <enumeration value=\"64\"/>\n    <enumeration value=\"65\"/>\n    <enumeration value=\"66\"/>\n    <enumeration value=\"67\"/>\n    <enumeration value=\"68\"/>\n    <enumeration value=\"69\"/>\n    <enumeration value=\"70\"/>\n    <enumeration value=\"74\"/>\n    <enumeration value=\"75\"/>\n    <enumeration value=\"76\"/>\n    <enumeration value=\"77\"/>\n    <enumeration value=\"78\"/>\n    <enumeration value=\"91\"/>\n    <enumeration value=\"92\"/>\n    <enumeration value=\"93\"/>\n    <enumeration value=\"94\"/>\n    <enumeration value=\"95\"/>\n    <enumeration value=\"96\"/>\n    <enumeration value=\"97\"/>\n    <enumeration value=\"98\"/>\n    <enumeration value=\"ZZZ\"/>\n  </cl>\n  <cl id=\"13\">\n    <enumeration value=\"VAT\"/>\n  </cl>\n  <cl id=\"14\">\n    <enumeration value=\"AE\"/>\n    <enumeration value=\"E\"/>\n    <enumeration value=\"G\"/>\n    <enumeration value=\"K\"/>\n    <enumeration value=\"L\"/>\n    <enumeration value=\"M\"/>\n    <enumeration value=\"O\"/>\n    <enumeration value=\"S\"/>\n    <enumeration value=\"Z\"/>\n  </cl>\n  <cl id=\"15\">\n    <enumeration value=\"VATEX-EU-132\"/>\n    <enumeration value=\"VATEX-EU-132-1A\"/>\n    <enumeration value=\"VATEX-EU-132-1B\"/>\n    <enumeration value=\"VATEX-EU-132-1C\"/>\n    <enumeration value=\"VATEX-EU-132-1D\"/>\n    <enumeration value=\"VATEX-EU-132-1E\"/>\n    <enumeration value=\"VATEX-EU-132-1F\"/>\n    <enumeration value=\"VATEX-EU-132-1G\"/>\n    <enumeration value=\"VATEX-EU-132-1H\"/>\n    <enumeration value=\"VATEX-EU-132-1I\"/>\n    <enumeration value=\"VATEX-EU-132-1J\"/>\n    <enumeration value=\"VATEX-EU-132-1K\"/>\n    <enumeration value=\"VATEX-EU-132-1L\"/>\n    <enumeration value=\"VATEX-EU-132-1M\"/>\n    <enumeration value=\"VATEX-EU-132-1N\"/>\n    <enumeration value=\"VATEX-EU-132-1O\"/>\n    <enumeration value=\"VATEX-EU-132-1P\"/>\n    <enumeration value=\"VATEX-EU-132-1Q\"/>\n    <enumeration value=\"VATEX-EU-135-1\"/>\n    <enumeration value=\"VATEX-EU-143\"/>\n    <enumeration value=\"VATEX-EU-143-1A\"/>\n    <enumeration value=\"VATEX-EU-143-1B\"/>\n    <enumeration value=\"VATEX-EU-143-1C\"/>\n    <enumeration value=\"VATEX-EU-143-1D\"/>\n    <enumeration value=\"VATEX-EU-143-1E\"/>\n    <enumeration value=\"VATEX-EU-143-1F\"/>\n    <enumeration value=\"VATEX-EU-143-1FA\"/>\n    <enumeration value=\"VATEX-EU-143-1G\"/>\n    <enumeration value=\"VATEX-EU-143-1H\"/>\n    <enumeration value=\"VATEX-EU-143-1I\"/>\n    <enumeration value=\"VATEX-EU-143-1J\"/>\n    <enumeration value=\"VATEX-EU-143-1K\"/>\n    <enumeration value=\"VATEX-EU-143-1L\"/>\n    <enumeration value=\"VATEX-EU-144\"/>\n    <enumeration value=\"VATEX-EU-146-1E\"/>\n    <enumeration value=\"VATEX-EU-148\"/>\n    <enumeration value=\"VATEX-EU-148-A\"/>\n    <enumeration value=\"VATEX-EU-148-B\"/>\n    <enumeration value=\"VATEX-EU-148-C\"/>\n    <enumeration value=\"VATEX-EU-148-D\"/>\n    <enumeration value=\"VATEX-EU-148-E\"/>\n    <enumeration value=\"VATEX-EU-148-F\"/>\n    <enumeration value=\"VATEX-EU-148-G\"/>\n    <enumeration value=\"VATEX-EU-151\"/>\n    <enumeration value=\"VATEX-EU-151-1A\"/>\n    <enumeration value=\"VATEX-EU-151-1AA\"/>\n    <enumeration value=\"VATEX-EU-151-1B\"/>\n    <enumeration value=\"VATEX-EU-151-1C\"/>\n    <enumeration value=\"VATEX-EU-151-1D\"/>\n    <enumeration value=\"VATEX-EU-151-1E\"/>\n    <enumeration value=\"VATEX-EU-153\"/>\n    <enumeration value=\"VATEX-EU-159\"/>\n    <enumeration value=\"VATEX-EU-309\"/>\n    <enumeration value=\"VATEX-EU-79-C\"/>\n    <enumeration value=\"VATEX-EU-AE\"/>\n    <enumeration value=\"VATEX-EU-D\"/>\n    <enumeration value=\"VATEX-EU-F\"/>\n    <enumeration value=\"VATEX-EU-G\"/>\n    <enumeration value=\"VATEX-EU-I\"/>\n    <enumeration value=\"VATEX-EU-IC\"/>\n    <enumeration value=\"VATEX-EU-J\"/>\n    <enumeration value=\"VATEX-EU-O\"/>\n    <enumeration value=\"VATEX-FR-298SEXDECIESA\"/>\n    <enumeration value=\"VATEX-FR-AE\"/>\n    <enumeration value=\"VATEX-FR-CGI261-1\"/>\n    <enumeration value=\"VATEX-FR-CGI261-2\"/>\n    <enumeration value=\"VATEX-FR-CGI261-3\"/>\n    <enumeration value=\"VATEX-FR-CGI261-4\"/>\n    <enumeration value=\"VATEX-FR-CGI261-5\"/>\n    <enumeration value=\"VATEX-FR-CGI261-7\"/>\n    <enumeration value=\"VATEX-FR-CGI261-8\"/>\n    <enumeration value=\"VATEX-FR-CGI261A\"/>\n    <enumeration value=\"VATEX-FR-CGI261B\"/>\n    <enumeration value=\"VATEX-FR-CGI261C-1\"/>\n    <enumeration value=\"VATEX-FR-CGI261C-2\"/>\n    <enumeration value=\"VATEX-FR-CGI261C-3\"/>\n    <enumeration value=\"VATEX-FR-CGI261D-1\"/>\n    <enumeration value=\"VATEX-FR-CGI261D-1BIS\"/>\n    <enumeration value=\"VATEX-FR-CGI261D-2\"/>\n    <enumeration value=\"VATEX-FR-CGI261D-3\"/>\n    <enumeration value=\"VATEX-FR-CGI261D-4\"/>\n    <enumeration value=\"VATEX-FR-CGI261E-1\"/>\n    <enumeration value=\"VATEX-FR-CGI261E-2\"/>\n    <enumeration value=\"VATEX-FR-CGI275\"/>\n    <enumeration value=\"VATEX-FR-CGI277A\"/>\n    <enumeration value=\"VATEX-FR-CGI295\"/>\n    <enumeration value=\"VATEX-FR-CNWVAT\"/>\n    <enumeration value=\"VATEX-FR-FRANCHISE\"/>\n  </cl>\n  <cl id=\"16\">\n    <enumeration value=\"5\"/>\n    <enumeration value=\"29\"/>\n    <enumeration value=\"72\"/>\n  </cl>\n  <cl id=\"17\">\n    <enumeration value=\"41\"/>\n    <enumeration value=\"42\"/>\n    <enumeration value=\"60\"/>\n    <enumeration value=\"62\"/>\n    <enumeration value=\"63\"/>\n    <enumeration value=\"64\"/>\n    <enumeration value=\"65\"/>\n    <enumeration value=\"66\"/>\n    <enumeration value=\"67\"/>\n    <enumeration value=\"68\"/>\n    <enumeration value=\"70\"/>\n    <enumeration value=\"71\"/>\n    <enumeration value=\"88\"/>\n    <enumeration value=\"95\"/>\n    <enumeration value=\"100\"/>\n    <enumeration value=\"102\"/>\n    <enumeration value=\"103\"/>\n    <enumeration value=\"104\"/>\n    <enumeration value=\"105\"/>\n  </cl>\n  <cl id=\"18\">\n    <enumeration value=\"AA\"/>\n    <enumeration value=\"AAA\"/>\n    <enumeration value=\"AAC\"/>\n    <enumeration value=\"AAD\"/>\n    <enumeration value=\"AAE\"/>\n    <enumeration value=\"AAF\"/>\n    <enumeration value=\"AAH\"/>\n    <enumeration value=\"AAI\"/>\n    <enumeration value=\"AAS\"/>\n    <enumeration value=\"AAT\"/>\n    <enumeration value=\"AAV\"/>\n    <enumeration value=\"AAY\"/>\n    <enumeration value=\"AAZ\"/>\n    <enumeration value=\"ABA\"/>\n    <enumeration value=\"ABB\"/>\n    <enumeration value=\"ABC\"/>\n    <enumeration value=\"ABD\"/>\n    <enumeration value=\"ABF\"/>\n    <enumeration value=\"ABK\"/>\n    <enumeration value=\"ABL\"/>\n    <enumeration value=\"ABN\"/>\n    <enumeration value=\"ABR\"/>\n    <enumeration value=\"ABS\"/>\n    <enumeration value=\"ABT\"/>\n    <enumeration value=\"ABU\"/>\n    <enumeration value=\"ACF\"/>\n    <enumeration value=\"ACG\"/>\n    <enumeration value=\"ACH\"/>\n    <enumeration value=\"ACI\"/>\n    <enumeration value=\"ACJ\"/>\n    <enumeration value=\"ACK\"/>\n    <enumeration value=\"ACL\"/>\n    <enumeration value=\"ACM\"/>\n    <enumeration value=\"ACS\"/>\n    <enumeration value=\"ADC\"/>\n    <enumeration value=\"ADE\"/>\n    <enumeration value=\"ADJ\"/>\n    <enumeration value=\"ADK\"/>\n    <enumeration value=\"ADL\"/>\n    <enumeration value=\"ADM\"/>\n    <enumeration value=\"ADN\"/>\n    <enumeration value=\"ADO\"/>\n    <enumeration value=\"ADP\"/>\n    <enumeration value=\"ADQ\"/>\n    <enumeration value=\"ADR\"/>\n    <enumeration value=\"ADT\"/>\n    <enumeration value=\"ADW\"/>\n    <enumeration value=\"ADY\"/>\n    <enumeration value=\"ADZ\"/>\n    <enumeration value=\"AEA\"/>\n    <enumeration value=\"AEB\"/>\n    <enumeration value=\"AEC\"/>\n    <enumeration value=\"AED\"/>\n    <enumeration value=\"AEF\"/>\n    <enumeration value=\"AEH\"/>\n    <enumeration value=\"AEI\"/>\n    <enumeration value=\"AEJ\"/>\n    <enumeration value=\"AEK\"/>\n    <enumeration value=\"AEL\"/>\n    <enumeration value=\"AEM\"/>\n    <enumeration value=\"AEN\"/>\n    <enumeration value=\"AEO\"/>\n    <enumeration value=\"AEP\"/>\n    <enumeration value=\"AES\"/>\n    <enumeration value=\"AET\"/>\n    <enumeration value=\"AEU\"/>\n    <enumeration value=\"AEV\"/>\n    <enumeration value=\"AEW\"/>\n    <enumeration value=\"AEX\"/>\n    <enumeration value=\"AEY\"/>\n    <enumeration value=\"AEZ\"/>\n    <enumeration value=\"AJ\"/>\n    <enumeration value=\"AU\"/>\n    <enumeration value=\"CA\"/>\n    <enumeration value=\"CAB\"/>\n    <enumeration value=\"CAD\"/>\n    <enumeration value=\"CAE\"/>\n    <enumeration value=\"CAF\"/>\n    <enumeration value=\"CAI\"/>\n    <enumeration value=\"CAJ\"/>\n    <enumeration value=\"CAK\"/>\n    <enumeration value=\"CAL\"/>\n    <enumeration value=\"CAM\"/>\n    <enumeration value=\"CAN\"/>\n    <enumeration value=\"CAO\"/>\n    <enumeration value=\"CAP\"/>\n    <enumeration value=\"CAQ\"/>\n    <enumeration value=\"CAR\"/>\n    <enumeration value=\"CAS\"/>\n    <enumeration value=\"CAT\"/>\n    <enumeration value=\"CAU\"/>\n    <enumeration value=\"CAV\"/>\n    <enumeration value=\"CAW\"/>\n    <enumeration value=\"CAX\"/>\n    <enumeration value=\"CAY\"/>\n    <enumeration value=\"CAZ\"/>\n    <enumeration value=\"CD\"/>\n    <enumeration value=\"CG\"/>\n    <enumeration value=\"CS\"/>\n    <enumeration value=\"CT\"/>\n    <enumeration value=\"DAB\"/>\n    <enumeration value=\"DAC\"/>\n    <enumeration value=\"DAD\"/>\n    <enumeration value=\"DAF\"/>\n    <enumeration value=\"DAG\"/>\n    <enumeration value=\"DAH\"/>\n    <enumeration value=\"DAI\"/>\n    <enumeration value=\"DAJ\"/>\n    <enumeration value=\"DAK\"/>\n    <enumeration value=\"DAL\"/>\n    <enumeration value=\"DAM\"/>\n    <enumeration value=\"DAN\"/>\n    <enumeration value=\"DAO\"/>\n    <enumeration value=\"DAP\"/>\n    <enumeration value=\"DAQ\"/>\n    <enumeration value=\"DL\"/>\n    <enumeration value=\"EG\"/>\n    <enumeration value=\"EP\"/>\n    <enumeration value=\"ER\"/>\n    <enumeration value=\"FAA\"/>\n    <enumeration value=\"FAB\"/>\n    <enumeration value=\"FAC\"/>\n    <enumeration value=\"FC\"/>\n    <enumeration value=\"FH\"/>\n    <enumeration value=\"FI\"/>\n    <enumeration value=\"GAA\"/>\n    <enumeration value=\"HAA\"/>\n    <enumeration value=\"HD\"/>\n    <enumeration value=\"HH\"/>\n    <enumeration value=\"IAA\"/>\n    <enumeration value=\"IAB\"/>\n    <enumeration value=\"ID\"/>\n    <enumeration value=\"IF\"/>\n    <enumeration value=\"IR\"/>\n    <enumeration value=\"IS\"/>\n    <enumeration value=\"KO\"/>\n    <enumeration value=\"L1\"/>\n    <enumeration value=\"LA\"/>\n    <enumeration value=\"LAA\"/>\n    <enumeration value=\"LAB\"/>\n    <enumeration value=\"LF\"/>\n    <enumeration value=\"MAE\"/>\n    <enumeration value=\"MI\"/>\n    <enumeration value=\"ML\"/>\n    <enumeration value=\"NAA\"/>\n    <enumeration value=\"OA\"/>\n    <enumeration value=\"PA\"/>\n    <enumeration value=\"PAA\"/>\n    <enumeration value=\"PC\"/>\n    <enumeration value=\"PL\"/>\n    <enumeration value=\"PRV\"/>\n    <enumeration value=\"RAB\"/>\n    <enumeration value=\"RAC\"/>\n    <enumeration value=\"RAD\"/>\n    <enumeration value=\"RAF\"/>\n    <enumeration value=\"RE\"/>\n    <enumeration value=\"RF\"/>\n    <enumeration value=\"RH\"/>\n    <enumeration value=\"RV\"/>\n    <enumeration value=\"SA\"/>\n    <enumeration value=\"SAA\"/>\n    <enumeration value=\"SAD\"/>\n    <enumeration value=\"SAE\"/>\n    <enumeration value=\"SAI\"/>\n    <enumeration value=\"SG\"/>\n    <enumeration value=\"SH\"/>\n    <enumeration value=\"SM\"/>\n    <enumeration value=\"SU\"/>\n    <enumeration value=\"TAB\"/>\n    <enumeration value=\"TAC\"/>\n    <enumeration value=\"TT\"/>\n    <enumeration value=\"TV\"/>\n    <enumeration value=\"V1\"/>\n    <enumeration value=\"V2\"/>\n    <enumeration value=\"WH\"/>\n    <enumeration value=\"XAA\"/>\n    <enumeration value=\"YY\"/>\n    <enumeration value=\"ZZZ\"/>\n  </cl>\n  <cl id=\"19\">\n    <enumeration value=\"AED\"/>\n    <enumeration value=\"AFN\"/>\n    <enumeration value=\"ALL\"/>\n    <enumeration value=\"AMD\"/>\n    <enumeration value=\"AOA\"/>\n    <enumeration value=\"ARS\"/>\n    <enumeration value=\"AUD\"/>\n    <enumeration value=\"AWG\"/>\n    <enumeration value=\"AZN\"/>\n    <enumeration value=\"BAM\"/>\n    <enumeration value=\"BBD\"/>\n    <enumeration value=\"BDT\"/>\n    <enumeration value=\"BHD\"/>\n    <enumeration value=\"BIF\"/>\n    <enumeration value=\"BMD\"/>\n    <enumeration value=\"BND\"/>\n    <enumeration value=\"BOB\"/>\n    <enumeration value=\"BOV\"/>\n    <enumeration value=\"BRL\"/>\n    <enumeration value=\"BSD\"/>\n    <enumeration value=\"BTN\"/>\n    <enumeration value=\"BWP\"/>\n    <enumeration value=\"BYN\"/>\n    <enumeration value=\"BZD\"/>\n    <enumeration value=\"CAD\"/>\n    <enumeration value=\"CDF\"/>\n    <enumeration value=\"CHE\"/>\n    <enumeration value=\"CHF\"/>\n    <enumeration value=\"CHW\"/>\n    <enumeration value=\"CLF\"/>\n    <enumeration value=\"CLP\"/>\n    <enumeration value=\"CNH\"/>\n    <enumeration value=\"CNY\"/>\n    <enumeration value=\"COP\"/>\n    <enumeration value=\"COU\"/>\n    <enumeration value=\"CRC\"/>\n    <enumeration value=\"CUP\"/>\n    <enumeration value=\"CVE\"/>\n    <enumeration value=\"CZK\"/>\n    <enumeration value=\"DJF\"/>\n    <enumeration value=\"DKK\"/>\n    <enumeration value=\"DOP\"/>\n    <enumeration value=\"DZD\"/>\n    <enumeration value=\"EGP\"/>\n    <enumeration value=\"ERN\"/>\n    <enumeration value=\"ETB\"/>\n    <enumeration value=\"EUR\"/>\n    <enumeration value=\"FJD\"/>\n    <enumeration value=\"FKP\"/>\n    <enumeration value=\"GBP\"/>\n    <enumeration value=\"GEL\"/>\n    <enumeration value=\"GHS\"/>\n    <enumeration value=\"GIP\"/>\n    <enumeration value=\"GMD\"/>\n    <enumeration value=\"GNF\"/>\n    <enumeration value=\"GTQ\"/>\n    <enumeration value=\"GYD\"/>\n    <enumeration value=\"HKD\"/>\n    <enumeration value=\"HNL\"/>\n    <enumeration value=\"HTG\"/>\n    <enumeration value=\"HUF\"/>\n    <enumeration value=\"IDR\"/>\n    <enumeration value=\"ILS\"/>\n    <enumeration value=\"INR\"/>\n    <enumeration value=\"IQD\"/>\n    <enumeration value=\"IRR\"/>\n    <enumeration value=\"ISK\"/>\n    <enumeration value=\"JMD\"/>\n    <enumeration value=\"JOD\"/>\n    <enumeration value=\"JPY\"/>\n    <enumeration value=\"KES\"/>\n    <enumeration value=\"KGS\"/>\n    <enumeration value=\"KHR\"/>\n    <enumeration value=\"KMF\"/>\n    <enumeration value=\"KPW\"/>\n    <enumeration value=\"KRW\"/>\n    <enumeration value=\"KWD\"/>\n    <enumeration value=\"KYD\"/>\n    <enumeration value=\"KZT\"/>\n    <enumeration value=\"LAK\"/>\n    <enumeration value=\"LBP\"/>\n    <enumeration value=\"LKR\"/>\n    <enumeration value=\"LRD\"/>\n    <enumeration value=\"LSL\"/>\n    <enumeration value=\"LYD\"/>\n    <enumeration value=\"MAD\"/>\n    <enumeration value=\"MDL\"/>\n    <enumeration value=\"MGA\"/>\n    <enumeration value=\"MKD\"/>\n    <enumeration value=\"MMK\"/>\n    <enumeration value=\"MNT\"/>\n    <enumeration value=\"MOP\"/>\n    <enumeration value=\"MRU\"/>\n    <enumeration value=\"MUR\"/>\n    <enumeration value=\"MVR\"/>\n    <enumeration value=\"MWK\"/>\n    <enumeration value=\"MXN\"/>\n    <enumeration value=\"MXV\"/>\n    <enumeration value=\"MYR\"/>\n    <enumeration value=\"MZN\"/>\n    <enumeration value=\"NAD\"/>\n    <enumeration value=\"NGN\"/>\n    <enumeration value=\"NIO\"/>\n    <enumeration value=\"NOK\"/>\n    <enumeration value=\"NPR\"/>\n    <enumeration value=\"NZD\"/>\n    <enumeration value=\"OMR\"/>\n    <enumeration value=\"PAB\"/>\n    <enumeration value=\"PEN\"/>\n    <enumeration value=\"PGK\"/>\n    <enumeration value=\"PHP\"/>\n    <enumeration value=\"PKR\"/>\n    <enumeration value=\"PLN\"/>\n    <enumeration value=\"PYG\"/>\n    <enumeration value=\"QAR\"/>\n    <enumeration value=\"RON\"/>\n    <enumeration value=\"RSD\"/>\n    <enumeration value=\"RUB\"/>\n    <enumeration value=\"RWF\"/>\n    <enumeration value=\"SAR\"/>\n    <enumeration value=\"SBD\"/>\n    <enumeration value=\"SCR\"/>\n    <enumeration value=\"SDG\"/>\n    <enumeration value=\"SEK\"/>\n    <enumeration value=\"SGD\"/>\n    <enumeration value=\"SHP\"/>\n    <enumeration value=\"SLE\"/>\n    <enumeration value=\"SOS\"/>\n    <enumeration value=\"SRD\"/>\n    <enumeration value=\"SSP\"/>\n    <enumeration value=\"STN\"/>\n    <enumeration value=\"SVC\"/>\n    <enumeration value=\"SYP\"/>\n    <enumeration value=\"SZL\"/>\n    <enumeration value=\"THB\"/>\n    <enumeration value=\"TJS\"/>\n    <enumeration value=\"TMT\"/>\n    <enumeration value=\"TND\"/>\n    <enumeration value=\"TOP\"/>\n    <enumeration value=\"TRY\"/>\n    <enumeration value=\"TTD\"/>\n    <enumeration value=\"TWD\"/>\n    <enumeration value=\"TZS\"/>\n    <enumeration value=\"UAH\"/>\n    <enumeration value=\"UGX\"/>\n    <enumeration value=\"USD\"/>\n    <enumeration value=\"USN\"/>\n    <enumeration value=\"UYI\"/>\n    <enumeration value=\"UYU\"/>\n    <enumeration value=\"UYW\"/>\n    <enumeration value=\"UZS\"/>\n    <enumeration value=\"VED\"/>\n    <enumeration value=\"VES\"/>\n    <enumeration value=\"VND\"/>\n    <enumeration value=\"VUV\"/>\n    <enumeration value=\"WST\"/>\n    <enumeration value=\"XAF\"/>\n    <enumeration value=\"XAG\"/>\n    <enumeration value=\"XAU\"/>\n    <enumeration value=\"XBA\"/>\n    <enumeration value=\"XBB\"/>\n    <enumeration value=\"XBC\"/>\n    <enumeration value=\"XBD\"/>\n    <enumeration value=\"XCD\"/>\n    <enumeration value=\"XCG\"/>\n    <enumeration value=\"XDR\"/>\n    <enumeration value=\"XOF\"/>\n    <enumeration value=\"XPD\"/>\n    <enumeration value=\"XPF\"/>\n    <enumeration value=\"XPT\"/>\n    <enumeration value=\"XSU\"/>\n    <enumeration value=\"XTS\"/>\n    <enumeration value=\"XUA\"/>\n    <enumeration value=\"XXX\"/>\n    <enumeration value=\"YER\"/>\n    <enumeration value=\"ZAR\"/>\n    <enumeration value=\"ZMW\"/>\n    <enumeration value=\"ZWG\"/>\n  </cl>\n  <cl id=\"20\">\n    <enumeration value=\"AED\"/>\n    <enumeration value=\"AFN\"/>\n    <enumeration value=\"ALL\"/>\n    <enumeration value=\"AMD\"/>\n    <enumeration value=\"AOA\"/>\n    <enumeration value=\"ARS\"/>\n    <enumeration value=\"AUD\"/>\n    <enumeration value=\"AWG\"/>\n    <enumeration value=\"AZN\"/>\n    <enumeration value=\"BAM\"/>\n    <enumeration value=\"BBD\"/>\n    <enumeration value=\"BDT\"/>\n    <enumeration value=\"BHD\"/>\n    <enumeration value=\"BIF\"/>\n    <enumeration value=\"BMD\"/>\n    <enumeration value=\"BND\"/>\n    <enumeration value=\"BOB\"/>\n    <enumeration value=\"BOV\"/>\n    <enumeration value=\"BRL\"/>\n    <enumeration value=\"BSD\"/>\n    <enumeration value=\"BTN\"/>\n    <enumeration value=\"BWP\"/>\n    <enumeration value=\"BYN\"/>\n    <enumeration value=\"BZD\"/>\n    <enumeration value=\"CAD\"/>\n    <enumeration value=\"CDF\"/>\n    <enumeration value=\"CHE\"/>\n    <enumeration value=\"CHF\"/>\n    <enumeration value=\"CHW\"/>\n    <enumeration value=\"CLF\"/>\n    <enumeration value=\"CLP\"/>\n    <enumeration value=\"CNH\"/>\n    <enumeration value=\"CNY\"/>\n    <enumeration value=\"COP\"/>\n    <enumeration value=\"COU\"/>\n    <enumeration value=\"CRC\"/>\n    <enumeration value=\"CUP\"/>\n    <enumeration value=\"CVE\"/>\n    <enumeration value=\"CZK\"/>\n    <enumeration value=\"DJF\"/>\n    <enumeration value=\"DKK\"/>\n    <enumeration value=\"DOP\"/>\n    <enumeration value=\"DZD\"/>\n    <enumeration value=\"EGP\"/>\n    <enumeration value=\"ERN\"/>\n    <enumeration value=\"ETB\"/>\n    <enumeration value=\"EUR\"/>\n    <enumeration value=\"FJD\"/>\n    <enumeration value=\"FKP\"/>\n    <enumeration value=\"GBP\"/>\n    <enumeration value=\"GEL\"/>\n    <enumeration value=\"GHS\"/>\n    <enumeration value=\"GIP\"/>\n    <enumeration value=\"GMD\"/>\n    <enumeration value=\"GNF\"/>\n    <enumeration value=\"GTQ\"/>\n    <enumeration value=\"GYD\"/>\n    <enumeration value=\"HKD\"/>\n    <enumeration value=\"HNL\"/>\n    <enumeration value=\"HTG\"/>\n    <enumeration value=\"HUF\"/>\n    <enumeration value=\"IDR\"/>\n    <enumeration value=\"ILS\"/>\n    <enumeration value=\"INR\"/>\n    <enumeration value=\"IQD\"/>\n    <enumeration value=\"IRR\"/>\n    <enumeration value=\"ISK\"/>\n    <enumeration value=\"JMD\"/>\n    <enumeration value=\"JOD\"/>\n    <enumeration value=\"JPY\"/>\n    <enumeration value=\"KES\"/>\n    <enumeration value=\"KGS\"/>\n    <enumeration value=\"KHR\"/>\n    <enumeration value=\"KMF\"/>\n    <enumeration value=\"KPW\"/>\n    <enumeration value=\"KRW\"/>\n    <enumeration value=\"KWD\"/>\n    <enumeration value=\"KYD\"/>\n    <enumeration value=\"KZT\"/>\n    <enumeration value=\"LAK\"/>\n    <enumeration value=\"LBP\"/>\n    <enumeration value=\"LKR\"/>\n    <enumeration value=\"LRD\"/>\n    <enumeration value=\"LSL\"/>\n    <enumeration value=\"LYD\"/>\n    <enumeration value=\"MAD\"/>\n    <enumeration value=\"MDL\"/>\n    <enumeration value=\"MGA\"/>\n    <enumeration value=\"MKD\"/>\n    <enumeration value=\"MMK\"/>\n    <enumeration value=\"MNT\"/>\n    <enumeration value=\"MOP\"/>\n    <enumeration value=\"MRU\"/>\n    <enumeration value=\"MUR\"/>\n    <enumeration value=\"MVR\"/>\n    <enumeration value=\"MWK\"/>\n    <enumeration value=\"MXN\"/>\n    <enumeration value=\"MXV\"/>\n    <enumeration value=\"MYR\"/>\n    <enumeration value=\"MZN\"/>\n    <enumeration value=\"NAD\"/>\n    <enumeration value=\"NGN\"/>\n    <enumeration value=\"NIO\"/>\n    <enumeration value=\"NOK\"/>\n    <enumeration value=\"NPR\"/>\n    <enumeration value=\"NZD\"/>\n    <enumeration value=\"OMR\"/>\n    <enumeration value=\"PAB\"/>\n    <enumeration value=\"PEN\"/>\n    <enumeration value=\"PGK\"/>\n    <enumeration value=\"PHP\"/>\n    <enumeration value=\"PKR\"/>\n    <enumeration value=\"PLN\"/>\n    <enumeration value=\"PYG\"/>\n    <enumeration value=\"QAR\"/>\n    <enumeration value=\"RON\"/>\n    <enumeration value=\"RSD\"/>\n    <enumeration value=\"RUB\"/>\n    <enumeration value=\"RWF\"/>\n    <enumeration value=\"SAR\"/>\n    <enumeration value=\"SBD\"/>\n    <enumeration value=\"SCR\"/>\n    <enumeration value=\"SDG\"/>\n    <enumeration value=\"SEK\"/>\n    <enumeration value=\"SGD\"/>\n    <enumeration value=\"SHP\"/>\n    <enumeration value=\"SLE\"/>\n    <enumeration value=\"SOS\"/>\n    <enumeration value=\"SRD\"/>\n    <enumeration value=\"SSP\"/>\n    <enumeration value=\"STN\"/>\n    <enumeration value=\"SVC\"/>\n    <enumeration value=\"SYP\"/>\n    <enumeration value=\"SZL\"/>\n    <enumeration value=\"THB\"/>\n    <enumeration value=\"TJS\"/>\n    <enumeration value=\"TMT\"/>\n    <enumeration value=\"TND\"/>\n    <enumeration value=\"TOP\"/>\n    <enumeration value=\"TRY\"/>\n    <enumeration value=\"TTD\"/>\n    <enumeration value=\"TWD\"/>\n    <enumeration value=\"TZS\"/>\n    <enumeration value=\"UAH\"/>\n    <enumeration value=\"UGX\"/>\n    <enumeration value=\"USD\"/>\n    <enumeration value=\"USN\"/>\n    <enumeration value=\"UYI\"/>\n    <enumeration value=\"UYU\"/>\n    <enumeration value=\"UYW\"/>\n    <enumeration value=\"UZS\"/>\n    <enumeration value=\"VED\"/>\n    <enumeration value=\"VES\"/>\n    <enumeration value=\"VND\"/>\n    <enumeration value=\"VUV\"/>\n    <enumeration value=\"WST\"/>\n    <enumeration value=\"XAF\"/>\n    <enumeration value=\"XAG\"/>\n    <enumeration value=\"XAU\"/>\n    <enumeration value=\"XBA\"/>\n    <enumeration value=\"XBB\"/>\n    <enumeration value=\"XBC\"/>\n    <enumeration value=\"XBD\"/>\n    <enumeration value=\"XCD\"/>\n    <enumeration value=\"XCG\"/>\n    <enumeration value=\"XDR\"/>\n    <enumeration value=\"XOF\"/>\n    <enumeration value=\"XPD\"/>\n    <enumeration value=\"XPF\"/>\n    <enumeration value=\"XPT\"/>\n    <enumeration value=\"XSU\"/>\n    <enumeration value=\"XTS\"/>\n    <enumeration value=\"XUA\"/>\n    <enumeration value=\"XXX\"/>\n    <enumeration value=\"YER\"/>\n    <enumeration value=\"ZAR\"/>\n    <enumeration value=\"ZMW\"/>\n    <enumeration value=\"ZWG\"/>\n  </cl>\n  <cl id=\"21\">\n    <enumeration value=\"102\"/>\n  </cl>\n</codedb>\n")
	if err != nil {
		panic(err)
	}
	return d
})

// nameCode : code entier de chaque nom qualifié utilisé par les règles.
func nameCode(ns, local string) uint16 {
	switch local {
	case "ActualAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 19
		}
	case "ActualDeliverySupplyChainEvent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 58
		}
	case "AllowanceTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 42
		}
	case "ApplicableHeaderTradeAgreement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 36
		}
	case "ApplicableHeaderTradeDelivery":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 57
		}
	case "ApplicableHeaderTradeSettlement":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 2
		}
	case "ApplicableTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 1
		}
	case "AppliedAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 45
		}
	case "BasisAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 3
		}
	case "BillingSpecifiedPeriod":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 12
		}
	case "BusinessProcessSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 77
		}
	case "BuyerOrderReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 78
		}
	case "BuyerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 33
		}
	case "CalculatedAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 4
		}
	case "CategoryCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 5
		}
	case "CategoryTradeTax":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 20
		}
	case "ChargeIndicator":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 16
		}
	case "ChargeTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 43
		}
	case "Content":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 75
		}
	case "ContractReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 82
		}
	case "CountryID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 30
		}
	case "CountrySubDivisionName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 80
		}
	case "CreditorReferenceID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 86
		}
	case "CrossIndustryInvoice":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 34
		}
	case "DateTimeString":
		if ns == "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100" {
			return 14
		}
		if ns == "urn:un:unece:uncefact:data:standard:QualifiedDataType:100" {
			return 87
		}
	case "DefinedTradeContact":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 69
		}
	case "DepartmentName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 71
		}
	case "Description":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 88
		}
	case "DespatchAdviceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 83
		}
	case "DirectDebitMandateID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 89
		}
	case "DueDateDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 90
		}
	case "DueDateTypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 8
		}
	case "DuePayableAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 41
		}
	case "EndDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 13
		}
	case "ExchangedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 63
		}
	case "ExchangedDocumentContext":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 61
		}
	case "ExemptionReason":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 10
		}
	case "ExemptionReasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 11
		}
	case "FormattedIssueDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 79
		}
	case "GlobalID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 32
		}
	case "GrandTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 40
		}
	case "GuidelineSpecifiedDocumentContextParameter":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 62
		}
	case "IBANID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 55
		}
	case "ID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 26
		}
	case "IncludedNote":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 74
		}
	case "Indicator":
		if ns == "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100" {
			return 17
		}
	case "Information":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 67
		}
	case "InvoiceCurrencyCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 46
		}
	case "InvoiceReferencedDocument":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 72
		}
	case "IssueDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 64
		}
	case "IssuerAssignedID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 73
		}
	case "LineTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 38
		}
	case "Name":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 24
		}
	case "OccurrenceDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 59
		}
	case "PayeePartyCreditorFinancialAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 54
		}
	case "PayeeSpecifiedCreditorFinancialInstitution":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 52
		}
	case "PayeeTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 23
		}
	case "PayerPartyDebtorFinancialAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 91
		}
	case "PayerSpecifiedDebtorFinancialInstitution":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 53
		}
	case "PaymentReference":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 68
		}
	case "PersonName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 70
		}
	case "PostalTradeAddress":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 29
		}
	case "ProprietaryID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 56
		}
	case "RateApplicablePercent":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 6
		}
	case "Reason":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 21
		}
	case "ReasonCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 22
		}
	case "ReceivableSpecifiedTradeAccountingAccount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 85
		}
	case "RoundingAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 49
		}
	case "SellerTaxRepresentativeTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 28
		}
	case "SellerTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 25
		}
	case "ShipToTradeParty":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 60
		}
	case "SpecifiedLegalOrganization":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 27
		}
	case "SpecifiedLogisticsServiceCharge":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 44
		}
	case "SpecifiedTaxRegistration":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 31
		}
	case "SpecifiedTradeAllowanceCharge":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 18
		}
	case "SpecifiedTradePaymentTerms":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 84
		}
	case "SpecifiedTradeSettlementHeaderMonetarySummation":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 37
		}
	case "SpecifiedTradeSettlementPaymentMeans":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 51
		}
	case "StartDateTime":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 15
		}
	case "SubjectCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 76
		}
	case "SupplyChainTradeTransaction":
		if ns == "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100" {
			return 35
		}
	case "TaxBasisTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 39
		}
	case "TaxCurrencyCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 50
		}
	case "TaxPointDate":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 7
		}
	case "TaxTotalAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 47
		}
	case "TotalPrepaidAmount":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 48
		}
	case "TradingBusinessName":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 81
		}
	case "TypeCode":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 9
		}
	case "URIID":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 66
		}
	case "URIUniversalCommunication":
		if ns == "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100" {
			return 65
		}
	}
	return 0
}

type globals struct {
	d     *rt.Doc
	ix    *rt.Index
	h0v   []rt.Node
	h0ok  bool
	h1v   []rt.Node
	h1ok  bool
	h2v   []rt.Node
	h2ok  bool
	h3v   []rt.Node
	h3ok  bool
	h4v   []rt.Node
	h4ok  bool
	h5v   []rt.Node
	h5ok  bool
	h6v   []rt.Node
	h6ok  bool
	h7v   []rt.Node
	h7ok  bool
	h8v   []rt.Node
	h8ok  bool
	h9v   []rt.Node
	h9ok  bool
	h10v  []rt.Node
	h10ok bool
	h11v  []rt.Node
	h11ok bool
	h12v  []rt.Node
	h12ok bool
	h13v  []rt.Node
	h13ok bool
	h14v  []rt.Node
	h14ok bool
	h15v  []rt.Node
	h15ok bool
	h16v  []rt.Node
	h16ok bool
	h17v  []rt.Node
	h17ok bool
	h18v  []rt.Node
	h18ok bool
	h19v  []rt.Node
	h19ok bool
	h20v  []rt.Node
	h20ok bool
	h21v  []rt.Node
	h21ok bool
	h22v  []rt.Node
	h22ok bool
	h23v  []rt.Node
	h23ok bool
	h24v  []rt.Node
	h24ok bool
	h25v  []rt.Node
	h25ok bool
	h26v  []rt.Node
	h26ok bool
	h27v  []rt.Node
	h27ok bool
	h28v  []rt.Node
	h28ok bool
	h29v  []rt.Node
	h29ok bool
	h30v  []rt.Node
	h30ok bool
	h31v  []rt.Node
	h31ok bool
	h32v  []rt.Node
	h32ok bool
	h33v  []rt.Node
	h33ok bool
	h34v  []rt.Node
	h34ok bool
	h35v  []rt.Node
	h35ok bool
	h36v  []rt.Node
	h36ok bool
	h37v  []rt.Node
	h37ok bool
	h38v  []rt.Node
	h38ok bool
	h39v  []rt.Node
	h39ok bool
	h40v  []rt.Node
	h40ok bool
	h41v  []rt.Node
	h41ok bool
	h42v  []rt.Node
	h42ok bool
	h43v  []rt.Node
	h43ok bool
	h44v  []rt.Node
	h44ok bool
	h45v  []rt.Node
	h45ok bool
	h46v  []rt.Node
	h46ok bool
	h47v  []rt.Node
	h47ok bool
	h48v  []rt.Node
	h48ok bool
	h49v  []rt.Node
	h49ok bool
	h50v  []rt.Node
	h50ok bool
	h51v  []rt.Node
	h51ok bool
	h52v  []rt.Node
	h52ok bool
	h53v  []rt.Node
	h53ok bool
	h54v  []rt.Node
	h54ok bool
	h55v  []rt.Node
	h55ok bool
	h56v  []rt.Node
	h56ok bool
	h57v  []rt.Node
	h57ok bool
	h58v  []rt.Node
	h58ok bool
	h59v  []rt.Node
	h59ok bool
	h60v  []rt.Node
	h60ok bool
	h61v  []rt.Node
	h61ok bool
	h62v  []rt.Node
	h62ok bool
	h63v  []rt.Node
	h63ok bool
	h64v  []rt.Node
	h64ok bool
	h65v  []rt.Node
	h65ok bool
	h66v  []rt.Node
	h66ok bool
	h67v  []rt.Node
	h67ok bool
	h68v  []rt.Node
	h68ok bool
	h69v  []rt.Node
	h69ok bool
	h70v  []rt.Node
	h70ok bool
	h71v  []rt.Node
	h71ok bool
	h72v  []rt.Node
	h72ok bool
	h73v  []rt.Node
	h73ok bool
	h74v  []rt.Node
	h74ok bool
	h75v  []rt.Node
	h75ok bool
	h76v  []rt.Node
	h76ok bool
	h77v  []rt.Node
	h77ok bool
}

func newGlobals(d *rt.Doc, ix *rt.Index) *globals {
	g := &globals{d: d, ix: ix}
	return g
}

func (g *globals) h0() iter.Seq[rt.Node] {
	if !g.h0ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h0v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 25), func(n73 rt.Node) iter.Seq[rt.Node] { return ix.Children(n73, 31) }), func(n74 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n74, 26), func(p75 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p75, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h0ok = true
	}
	return rt.SliceSeq(g.h0v)
}

func (g *globals) h1() iter.Seq[rt.Node] {
	if !g.h1ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h1v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 28), func(n76 rt.Node) iter.Seq[rt.Node] { return ix.Children(n76, 31) }), func(n77 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n77, 26), func(p78 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p78, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h1ok = true
	}
	return rt.SliceSeq(g.h1v)
}

func (g *globals) h2() iter.Seq[rt.Node] {
	if !g.h2ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h2v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 33), func(n79 rt.Node) iter.Seq[rt.Node] { return ix.Children(n79, 31) }), func(n80 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n80, 26), func(p81 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p81, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h2ok = true
	}
	return rt.SliceSeq(g.h2v)
}

func (g *globals) h3() iter.Seq[rt.Node] {
	if !g.h3ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h3v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 33), func(n82 rt.Node) iter.Seq[rt.Node] { return ix.Children(n82, 27) }), func(n83 rt.Node) iter.Seq[rt.Node] { return ix.Children(n83, 26) }))
		g.h3ok = true
	}
	return rt.SliceSeq(g.h3v)
}

func (g *globals) h4() iter.Seq[rt.Node] {
	if !g.h4ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h4v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n86 rt.Node) iter.Seq[rt.Node] { return ix.Children(n86, 35) }), func(n87 rt.Node) iter.Seq[rt.Node] { return ix.Children(n87, 36) }), func(n88 rt.Node) iter.Seq[rt.Node] { return ix.Children(n88, 25) }), func(n89 rt.Node) iter.Seq[rt.Node] { return ix.Children(n89, 31) }), func(n90 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n90, 26), func(p91 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p91, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h4ok = true
	}
	return rt.SliceSeq(g.h4v)
}

func (g *globals) h5() iter.Seq[rt.Node] {
	if !g.h5ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h5v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n92 rt.Node) iter.Seq[rt.Node] { return ix.Children(n92, 35) }), func(n93 rt.Node) iter.Seq[rt.Node] { return ix.Children(n93, 36) }), func(n94 rt.Node) iter.Seq[rt.Node] { return ix.Children(n94, 28) }), func(n95 rt.Node) iter.Seq[rt.Node] { return ix.Children(n95, 31) }), func(n96 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n96, 26), func(p97 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p97, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h5ok = true
	}
	return rt.SliceSeq(g.h5v)
}

func (g *globals) h6() iter.Seq[rt.Node] {
	if !g.h6ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h6v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 25), func(n100 rt.Node) iter.Seq[rt.Node] { return ix.Children(n100, 31) }), func(n101 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n101, 26), func(p102 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p102, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h6ok = true
	}
	return rt.SliceSeq(g.h6v)
}

func (g *globals) h7() iter.Seq[rt.Node] {
	if !g.h7ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h7v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 28), func(n103 rt.Node) iter.Seq[rt.Node] { return ix.Children(n103, 31) }), func(n104 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n104, 26), func(p105 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p105, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h7ok = true
	}
	return rt.SliceSeq(g.h7v)
}

func (g *globals) h8() iter.Seq[rt.Node] {
	if !g.h8ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h8v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 25), func(n108 rt.Node) iter.Seq[rt.Node] { return ix.Children(n108, 31) }), func(n109 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n109, 26), func(p110 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p110, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h8ok = true
	}
	return rt.SliceSeq(g.h8v)
}

func (g *globals) h9() iter.Seq[rt.Node] {
	if !g.h9ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h9v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 28), func(n111 rt.Node) iter.Seq[rt.Node] { return ix.Children(n111, 31) }), func(n112 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n112, 26), func(p113 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p113, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h9ok = true
	}
	return rt.SliceSeq(g.h9v)
}

func (g *globals) h10() iter.Seq[rt.Node] {
	if !g.h10ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h10v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 33), func(n114 rt.Node) iter.Seq[rt.Node] { return ix.Children(n114, 31) }), func(n115 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n115, 26), func(p116 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p116, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h10ok = true
	}
	return rt.SliceSeq(g.h10v)
}

func (g *globals) h11() iter.Seq[rt.Node] {
	if !g.h11ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h11v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n119 rt.Node) iter.Seq[rt.Node] { return ix.Children(n119, 35) }), func(n120 rt.Node) iter.Seq[rt.Node] { return ix.Children(n120, 36) }), func(n121 rt.Node) iter.Seq[rt.Node] { return ix.Children(n121, 25) }), func(n122 rt.Node) iter.Seq[rt.Node] { return ix.Children(n122, 31) }), func(n123 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n123, 26), func(p124 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p124, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h11ok = true
	}
	return rt.SliceSeq(g.h11v)
}

func (g *globals) h12() iter.Seq[rt.Node] {
	if !g.h12ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h12v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n125 rt.Node) iter.Seq[rt.Node] { return ix.Children(n125, 35) }), func(n126 rt.Node) iter.Seq[rt.Node] { return ix.Children(n126, 36) }), func(n127 rt.Node) iter.Seq[rt.Node] { return ix.Children(n127, 28) }), func(n128 rt.Node) iter.Seq[rt.Node] { return ix.Children(n128, 31) }), func(n129 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n129, 26), func(p130 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p130, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h12ok = true
	}
	return rt.SliceSeq(g.h12v)
}

func (g *globals) h13() iter.Seq[rt.Node] {
	if !g.h13ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h13v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n133 rt.Node) iter.Seq[rt.Node] { return ix.Children(n133, 35) }), func(n134 rt.Node) iter.Seq[rt.Node] { return ix.Children(n134, 36) }), func(n135 rt.Node) iter.Seq[rt.Node] { return ix.Children(n135, 25) }), func(n136 rt.Node) iter.Seq[rt.Node] { return ix.Children(n136, 31) }), func(n137 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n137, 26), func(p138 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p138, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h13ok = true
	}
	return rt.SliceSeq(g.h13v)
}

func (g *globals) h14() iter.Seq[rt.Node] {
	if !g.h14ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h14v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n139 rt.Node) iter.Seq[rt.Node] { return ix.Children(n139, 35) }), func(n140 rt.Node) iter.Seq[rt.Node] { return ix.Children(n140, 36) }), func(n141 rt.Node) iter.Seq[rt.Node] { return ix.Children(n141, 28) }), func(n142 rt.Node) iter.Seq[rt.Node] { return ix.Children(n142, 31) }), func(n143 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n143, 26), func(p144 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p144, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h14ok = true
	}
	return rt.SliceSeq(g.h14v)
}

func (g *globals) h15() iter.Seq[rt.Node] {
	if !g.h15ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h15v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n147 rt.Node) iter.Seq[rt.Node] { return ix.Children(n147, 35) }), func(n148 rt.Node) iter.Seq[rt.Node] { return ix.Children(n148, 36) }), func(n149 rt.Node) iter.Seq[rt.Node] { return ix.Children(n149, 25) }), func(n150 rt.Node) iter.Seq[rt.Node] { return ix.Children(n150, 31) }), func(n151 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n151, 26), func(p152 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p152, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h15ok = true
	}
	return rt.SliceSeq(g.h15v)
}

func (g *globals) h16() iter.Seq[rt.Node] {
	if !g.h16ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h16v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n153 rt.Node) iter.Seq[rt.Node] { return ix.Children(n153, 35) }), func(n154 rt.Node) iter.Seq[rt.Node] { return ix.Children(n154, 36) }), func(n155 rt.Node) iter.Seq[rt.Node] { return ix.Children(n155, 28) }), func(n156 rt.Node) iter.Seq[rt.Node] { return ix.Children(n156, 31) }), func(n157 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n157, 26), func(p158 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p158, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h16ok = true
	}
	return rt.SliceSeq(g.h16v)
}

func (g *globals) h17() iter.Seq[rt.Node] {
	if !g.h17ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h17v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 33), func(n159 rt.Node) iter.Seq[rt.Node] { return ix.Children(n159, 31) }), func(n160 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n160, 26), func(p161 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p161, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h17ok = true
	}
	return rt.SliceSeq(g.h17v)
}

func (g *globals) h18() iter.Seq[rt.Node] {
	if !g.h18ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h18v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n164 rt.Node) iter.Seq[rt.Node] { return ix.Children(n164, 35) }), func(n165 rt.Node) iter.Seq[rt.Node] { return ix.Children(n165, 36) }), func(n166 rt.Node) iter.Seq[rt.Node] { return ix.Children(n166, 25) }), func(n167 rt.Node) iter.Seq[rt.Node] { return ix.Children(n167, 31) }), func(n168 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n168, 26), func(p169 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p169, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h18ok = true
	}
	return rt.SliceSeq(g.h18v)
}

func (g *globals) h19() iter.Seq[rt.Node] {
	if !g.h19ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h19v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n170 rt.Node) iter.Seq[rt.Node] { return ix.Children(n170, 35) }), func(n171 rt.Node) iter.Seq[rt.Node] { return ix.Children(n171, 36) }), func(n172 rt.Node) iter.Seq[rt.Node] { return ix.Children(n172, 28) }), func(n173 rt.Node) iter.Seq[rt.Node] { return ix.Children(n173, 31) }), func(n174 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n174, 26), func(p175 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p175, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h19ok = true
	}
	return rt.SliceSeq(g.h19v)
}

func (g *globals) h20() iter.Seq[rt.Node] {
	if !g.h20ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h20v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n178 rt.Node) iter.Seq[rt.Node] { return ix.Children(n178, 35) }), func(n179 rt.Node) iter.Seq[rt.Node] { return ix.Children(n179, 36) }), func(n180 rt.Node) iter.Seq[rt.Node] { return ix.Children(n180, 25) }), func(n181 rt.Node) iter.Seq[rt.Node] { return ix.Children(n181, 31) }), func(n182 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n182, 26), func(p183 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p183, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h20ok = true
	}
	return rt.SliceSeq(g.h20v)
}

func (g *globals) h21() iter.Seq[rt.Node] {
	if !g.h21ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h21v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n184 rt.Node) iter.Seq[rt.Node] { return ix.Children(n184, 35) }), func(n185 rt.Node) iter.Seq[rt.Node] { return ix.Children(n185, 36) }), func(n186 rt.Node) iter.Seq[rt.Node] { return ix.Children(n186, 28) }), func(n187 rt.Node) iter.Seq[rt.Node] { return ix.Children(n187, 31) }), func(n188 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n188, 26), func(p189 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p189, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h21ok = true
	}
	return rt.SliceSeq(g.h21v)
}

func (g *globals) h22() iter.Seq[rt.Node] {
	if !g.h22ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h22v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 25), func(n192 rt.Node) iter.Seq[rt.Node] { return ix.Children(n192, 31) }), func(n193 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n193, 26), func(p194 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p194, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h22ok = true
	}
	return rt.SliceSeq(g.h22v)
}

func (g *globals) h23() iter.Seq[rt.Node] {
	if !g.h23ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h23v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 28), func(n195 rt.Node) iter.Seq[rt.Node] { return ix.Children(n195, 31) }), func(n196 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n196, 26), func(p197 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p197, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h23ok = true
	}
	return rt.SliceSeq(g.h23v)
}

func (g *globals) h24() iter.Seq[rt.Node] {
	if !g.h24ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h24v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 33), func(n198 rt.Node) iter.Seq[rt.Node] { return ix.Children(n198, 31) }), func(n199 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n199, 26), func(p200 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p200, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h24ok = true
	}
	return rt.SliceSeq(g.h24v)
}

func (g *globals) h25() iter.Seq[rt.Node] {
	if !g.h25ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h25v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 33), func(n201 rt.Node) iter.Seq[rt.Node] { return ix.Children(n201, 27) }), func(n202 rt.Node) iter.Seq[rt.Node] { return ix.Children(n202, 26) }))
		g.h25ok = true
	}
	return rt.SliceSeq(g.h25v)
}

func (g *globals) h26() iter.Seq[rt.Node] {
	if !g.h26ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h26v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n205 rt.Node) iter.Seq[rt.Node] { return ix.Children(n205, 35) }), func(n206 rt.Node) iter.Seq[rt.Node] { return ix.Children(n206, 36) }), func(n207 rt.Node) iter.Seq[rt.Node] { return ix.Children(n207, 25) }), func(n208 rt.Node) iter.Seq[rt.Node] { return ix.Children(n208, 31) }), func(n209 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n209, 26), func(p210 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p210, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h26ok = true
	}
	return rt.SliceSeq(g.h26v)
}

func (g *globals) h27() iter.Seq[rt.Node] {
	if !g.h27ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h27v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n211 rt.Node) iter.Seq[rt.Node] { return ix.Children(n211, 35) }), func(n212 rt.Node) iter.Seq[rt.Node] { return ix.Children(n212, 36) }), func(n213 rt.Node) iter.Seq[rt.Node] { return ix.Children(n213, 28) }), func(n214 rt.Node) iter.Seq[rt.Node] { return ix.Children(n214, 31) }), func(n215 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n215, 26), func(p216 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p216, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h27ok = true
	}
	return rt.SliceSeq(g.h27v)
}

func (g *globals) h28() iter.Seq[rt.Node] {
	if !g.h28ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h28v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 25), func(n219 rt.Node) iter.Seq[rt.Node] { return ix.Children(n219, 31) }), func(n220 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n220, 26), func(p221 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p221, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h28ok = true
	}
	return rt.SliceSeq(g.h28v)
}

func (g *globals) h29() iter.Seq[rt.Node] {
	if !g.h29ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h29v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 28), func(n222 rt.Node) iter.Seq[rt.Node] { return ix.Children(n222, 31) }), func(n223 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n223, 26), func(p224 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p224, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h29ok = true
	}
	return rt.SliceSeq(g.h29v)
}

func (g *globals) h30() iter.Seq[rt.Node] {
	if !g.h30ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h30v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 25), func(n227 rt.Node) iter.Seq[rt.Node] { return ix.Children(n227, 31) }), func(n228 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n228, 26), func(p229 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p229, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h30ok = true
	}
	return rt.SliceSeq(g.h30v)
}

func (g *globals) h31() iter.Seq[rt.Node] {
	if !g.h31ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h31v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 28), func(n230 rt.Node) iter.Seq[rt.Node] { return ix.Children(n230, 31) }), func(n231 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n231, 26), func(p232 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p232, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h31ok = true
	}
	return rt.SliceSeq(g.h31v)
}

func (g *globals) h32() iter.Seq[rt.Node] {
	if !g.h32ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h32v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 33), func(n233 rt.Node) iter.Seq[rt.Node] { return ix.Children(n233, 31) }), func(n234 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n234, 26), func(p235 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p235, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h32ok = true
	}
	return rt.SliceSeq(g.h32v)
}

func (g *globals) h33() iter.Seq[rt.Node] {
	if !g.h33ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h33v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n238 rt.Node) iter.Seq[rt.Node] { return ix.Children(n238, 35) }), func(n239 rt.Node) iter.Seq[rt.Node] { return ix.Children(n239, 36) }), func(n240 rt.Node) iter.Seq[rt.Node] { return ix.Children(n240, 25) }), func(n241 rt.Node) iter.Seq[rt.Node] { return ix.Children(n241, 31) }), func(n242 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n242, 26), func(p243 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p243, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h33ok = true
	}
	return rt.SliceSeq(g.h33v)
}

func (g *globals) h34() iter.Seq[rt.Node] {
	if !g.h34ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h34v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n244 rt.Node) iter.Seq[rt.Node] { return ix.Children(n244, 35) }), func(n245 rt.Node) iter.Seq[rt.Node] { return ix.Children(n245, 36) }), func(n246 rt.Node) iter.Seq[rt.Node] { return ix.Children(n246, 28) }), func(n247 rt.Node) iter.Seq[rt.Node] { return ix.Children(n247, 31) }), func(n248 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n248, 26), func(p249 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p249, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h34ok = true
	}
	return rt.SliceSeq(g.h34v)
}

func (g *globals) h35() iter.Seq[rt.Node] {
	if !g.h35ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h35v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n252 rt.Node) iter.Seq[rt.Node] { return ix.Children(n252, 35) }), func(n253 rt.Node) iter.Seq[rt.Node] { return ix.Children(n253, 36) }), func(n254 rt.Node) iter.Seq[rt.Node] { return ix.Children(n254, 25) }), func(n255 rt.Node) iter.Seq[rt.Node] { return ix.Children(n255, 31) }), func(n256 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n256, 26), func(p257 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p257, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h35ok = true
	}
	return rt.SliceSeq(g.h35v)
}

func (g *globals) h36() iter.Seq[rt.Node] {
	if !g.h36ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h36v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n258 rt.Node) iter.Seq[rt.Node] { return ix.Children(n258, 35) }), func(n259 rt.Node) iter.Seq[rt.Node] { return ix.Children(n259, 36) }), func(n260 rt.Node) iter.Seq[rt.Node] { return ix.Children(n260, 28) }), func(n261 rt.Node) iter.Seq[rt.Node] { return ix.Children(n261, 31) }), func(n262 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n262, 26), func(p263 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p263, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h36ok = true
	}
	return rt.SliceSeq(g.h36v)
}

func (g *globals) h37() iter.Seq[rt.Node] {
	if !g.h37ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h37v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n266 rt.Node) iter.Seq[rt.Node] { return ix.Children(n266, 35) }), func(n267 rt.Node) iter.Seq[rt.Node] { return ix.Children(n267, 36) }), func(n268 rt.Node) iter.Seq[rt.Node] { return ix.Children(n268, 25) }), func(n269 rt.Node) iter.Seq[rt.Node] { return ix.Children(n269, 31) }), func(n270 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n270, 26), func(p271 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p271, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h37ok = true
	}
	return rt.SliceSeq(g.h37v)
}

func (g *globals) h38() iter.Seq[rt.Node] {
	if !g.h38ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h38v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n272 rt.Node) iter.Seq[rt.Node] { return ix.Children(n272, 35) }), func(n273 rt.Node) iter.Seq[rt.Node] { return ix.Children(n273, 36) }), func(n274 rt.Node) iter.Seq[rt.Node] { return ix.Children(n274, 28) }), func(n275 rt.Node) iter.Seq[rt.Node] { return ix.Children(n275, 31) }), func(n276 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n276, 26), func(p277 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p277, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h38ok = true
	}
	return rt.SliceSeq(g.h38v)
}

func (g *globals) h39() iter.Seq[rt.Node] {
	if !g.h39ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h39v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 33), func(n278 rt.Node) iter.Seq[rt.Node] { return ix.Children(n278, 31) }), func(n279 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n279, 26), func(p280 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p280, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h39ok = true
	}
	return rt.SliceSeq(g.h39v)
}

func (g *globals) h40() iter.Seq[rt.Node] {
	if !g.h40ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h40v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n283 rt.Node) iter.Seq[rt.Node] { return ix.Children(n283, 35) }), func(n284 rt.Node) iter.Seq[rt.Node] { return ix.Children(n284, 36) }), func(n285 rt.Node) iter.Seq[rt.Node] { return ix.Children(n285, 25) }), func(n286 rt.Node) iter.Seq[rt.Node] { return ix.Children(n286, 31) }), func(n287 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n287, 26), func(p288 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p288, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h40ok = true
	}
	return rt.SliceSeq(g.h40v)
}

func (g *globals) h41() iter.Seq[rt.Node] {
	if !g.h41ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h41v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n289 rt.Node) iter.Seq[rt.Node] { return ix.Children(n289, 35) }), func(n290 rt.Node) iter.Seq[rt.Node] { return ix.Children(n290, 36) }), func(n291 rt.Node) iter.Seq[rt.Node] { return ix.Children(n291, 28) }), func(n292 rt.Node) iter.Seq[rt.Node] { return ix.Children(n292, 31) }), func(n293 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n293, 26), func(p294 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p294, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h41ok = true
	}
	return rt.SliceSeq(g.h41v)
}

func (g *globals) h42() iter.Seq[rt.Node] {
	if !g.h42ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h42v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n297 rt.Node) iter.Seq[rt.Node] { return ix.Children(n297, 35) }), func(n298 rt.Node) iter.Seq[rt.Node] { return ix.Children(n298, 36) }), func(n299 rt.Node) iter.Seq[rt.Node] { return ix.Children(n299, 25) }), func(n300 rt.Node) iter.Seq[rt.Node] { return ix.Children(n300, 31) }), func(n301 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n301, 26), func(p302 rt.Node) bool { return rt.AnyStr2(d.AttrSeq(p302, "", "schemeID"), rt.Of("VA", "FC"), rt.Eq) })
		}))
		g.h42ok = true
	}
	return rt.SliceSeq(g.h42v)
}

func (g *globals) h43() iter.Seq[rt.Node] {
	if !g.h43ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h43v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n303 rt.Node) iter.Seq[rt.Node] { return ix.Children(n303, 35) }), func(n304 rt.Node) iter.Seq[rt.Node] { return ix.Children(n304, 36) }), func(n305 rt.Node) iter.Seq[rt.Node] { return ix.Children(n305, 28) }), func(n306 rt.Node) iter.Seq[rt.Node] { return ix.Children(n306, 31) }), func(n307 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n307, 26), func(p308 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p308, "", "schemeID"), "VA", rt.Eq) })
		}))
		g.h43ok = true
	}
	return rt.SliceSeq(g.h43v)
}

func (g *globals) h44() iter.Seq[rt.Node] {
	if !g.h44ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h44v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n309 rt.Node) iter.Seq[rt.Node] { return ix.Children(n309, 35) }), func(n310 rt.Node) iter.Seq[rt.Node] { return ix.Children(n310, 2) }), func(n311 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n311, 18), func(p312 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p312, 16), func(n313 rt.Node) iter.Seq[rt.Node] { return ix.Children(n313, 17) })), "false", rt.Eq)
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
		g.h45v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n314 rt.Node) iter.Seq[rt.Node] { return ix.Children(n314, 35) }), func(n315 rt.Node) iter.Seq[rt.Node] { return ix.Children(n315, 2) }), func(n316 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n316, 18), func(p317 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p317, 16), func(n318 rt.Node) iter.Seq[rt.Node] { return ix.Children(n318, 17) })), "false", rt.Eq)
			})
		}), func(n319 rt.Node) iter.Seq[rt.Node] { return ix.Children(n319, 19) }))
		g.h45ok = true
	}
	return rt.SliceSeq(g.h45v)
}

func (g *globals) h46() iter.Seq[rt.Node] {
	if !g.h46ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h46v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n320 rt.Node) iter.Seq[rt.Node] { return ix.Children(n320, 35) }), func(n321 rt.Node) iter.Seq[rt.Node] { return ix.Children(n321, 2) }), func(n322 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n322, 18), func(p323 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p323, 16), func(n324 rt.Node) iter.Seq[rt.Node] { return ix.Children(n324, 17) })), "true", rt.Eq)
			})
		}))
		g.h46ok = true
	}
	return rt.SliceSeq(g.h46v)
}

func (g *globals) h47() iter.Seq[rt.Node] {
	if !g.h47ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h47v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n325 rt.Node) iter.Seq[rt.Node] { return ix.Children(n325, 35) }), func(n326 rt.Node) iter.Seq[rt.Node] { return ix.Children(n326, 2) }), func(n327 rt.Node) iter.Seq[rt.Node] { return ix.Children(n327, 37) }), func(n328 rt.Node) iter.Seq[rt.Node] { return ix.Children(n328, 43) }))
		g.h47ok = true
	}
	return rt.SliceSeq(g.h47v)
}

func (g *globals) h48() iter.Seq[rt.Node] {
	if !g.h48ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h48v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n329 rt.Node) iter.Seq[rt.Node] { return ix.Children(n329, 35) }), func(n330 rt.Node) iter.Seq[rt.Node] { return ix.Children(n330, 2) }), func(n331 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n331, 18), func(p332 rt.Node) bool {
				return rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p332, 16), func(n333 rt.Node) iter.Seq[rt.Node] { return ix.Children(n333, 17) })), "true", rt.Eq)
			})
		}), func(n334 rt.Node) iter.Seq[rt.Node] { return ix.Children(n334, 19) }))
		g.h48ok = true
	}
	return rt.SliceSeq(g.h48v)
}

func (g *globals) h49() iter.Seq[rt.Node] {
	if !g.h49ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h49v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n335 rt.Node) iter.Seq[rt.Node] { return ix.Children(n335, 35) }), func(n336 rt.Node) iter.Seq[rt.Node] { return ix.Children(n336, 2) }), func(n337 rt.Node) iter.Seq[rt.Node] { return ix.Children(n337, 44) }), func(n338 rt.Node) iter.Seq[rt.Node] { return ix.Children(n338, 45) }))
		g.h49ok = true
	}
	return rt.SliceSeq(g.h49v)
}

func (g *globals) h50() iter.Seq[rt.Node] {
	if !g.h50ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h50v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n339 rt.Node) iter.Seq[rt.Node] { return ix.Children(n339, 35) }), func(n340 rt.Node) iter.Seq[rt.Node] { return ix.Children(n340, 2) }), func(n341 rt.Node) iter.Seq[rt.Node] { return ix.Children(n341, 46) }))
		g.h50ok = true
	}
	return rt.SliceSeq(g.h50v)
}

func (g *globals) h51() iter.Seq[rt.Node] {
	if !g.h51ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h51v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n353 rt.Node) iter.Seq[rt.Node] { return ix.Children(n353, 35) }), func(n354 rt.Node) iter.Seq[rt.Node] { return ix.Children(n354, 2) }), func(n355 rt.Node) iter.Seq[rt.Node] { return ix.Children(n355, 37) }), func(n356 rt.Node) iter.Seq[rt.Node] { return ix.Children(n356, 40) }))
		g.h51ok = true
	}
	return rt.SliceSeq(g.h51v)
}

func (g *globals) h52() iter.Seq[rt.Node] {
	if !g.h52ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h52v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n357 rt.Node) iter.Seq[rt.Node] { return ix.Children(n357, 35) }), func(n358 rt.Node) iter.Seq[rt.Node] { return ix.Children(n358, 2) }), func(n359 rt.Node) iter.Seq[rt.Node] { return ix.Children(n359, 37) }), func(n360 rt.Node) iter.Seq[rt.Node] { return ix.Children(n360, 39) }))
		g.h52ok = true
	}
	return rt.SliceSeq(g.h52v)
}

func (g *globals) h53() iter.Seq[rt.Node] {
	if !g.h53ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h53v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n371 rt.Node) iter.Seq[rt.Node] { return ix.Children(n371, 35) }), func(n372 rt.Node) iter.Seq[rt.Node] { return ix.Children(n372, 2) }), func(n373 rt.Node) iter.Seq[rt.Node] { return ix.Children(n373, 37) }), func(n374 rt.Node) iter.Seq[rt.Node] { return ix.Children(n374, 40) }))
		g.h53ok = true
	}
	return rt.SliceSeq(g.h53v)
}

func (g *globals) h54() iter.Seq[rt.Node] {
	if !g.h54ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h54v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n375 rt.Node) iter.Seq[rt.Node] { return ix.Children(n375, 35) }), func(n376 rt.Node) iter.Seq[rt.Node] { return ix.Children(n376, 2) }), func(n377 rt.Node) iter.Seq[rt.Node] { return ix.Children(n377, 37) }), func(n378 rt.Node) iter.Seq[rt.Node] { return ix.Children(n378, 39) }))
		g.h54ok = true
	}
	return rt.SliceSeq(g.h54v)
}

func (g *globals) h55() iter.Seq[rt.Node] {
	if !g.h55ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h55v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n380 rt.Node) iter.Seq[rt.Node] { return ix.Children(n380, 35) }), func(n381 rt.Node) iter.Seq[rt.Node] { return ix.Children(n381, 2) }), func(n382 rt.Node) iter.Seq[rt.Node] { return ix.Children(n382, 46) }))
		g.h55ok = true
	}
	return rt.SliceSeq(g.h55v)
}

func (g *globals) h56() iter.Seq[rt.Node] {
	if !g.h56ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h56v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n383 rt.Node) iter.Seq[rt.Node] { return ix.Children(n383, 35) }), func(n384 rt.Node) iter.Seq[rt.Node] { return ix.Children(n384, 2) }), func(n385 rt.Node) iter.Seq[rt.Node] { return ix.Children(n385, 46) }))
		g.h56ok = true
	}
	return rt.SliceSeq(g.h56v)
}

func (g *globals) h57() iter.Seq[rt.Node] {
	if !g.h57ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h57v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n387 rt.Node) iter.Seq[rt.Node] { return ix.Children(n387, 35) }), func(n388 rt.Node) iter.Seq[rt.Node] { return ix.Children(n388, 2) }), func(n389 rt.Node) iter.Seq[rt.Node] { return ix.Children(n389, 50) }))
		g.h57ok = true
	}
	return rt.SliceSeq(g.h57v)
}

func (g *globals) h58() iter.Seq[rt.Node] {
	if !g.h58ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h58v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n390 rt.Node) iter.Seq[rt.Node] { return ix.Children(n390, 35) }), func(n391 rt.Node) iter.Seq[rt.Node] { return ix.Children(n391, 2) }), func(n392 rt.Node) iter.Seq[rt.Node] { return ix.Children(n392, 50) }))
		g.h58ok = true
	}
	return rt.SliceSeq(g.h58v)
}

func (g *globals) h59() iter.Seq[rt.Node] {
	if !g.h59ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h59v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n393 rt.Node) iter.Seq[rt.Node] { return ix.Children(n393, 35) }), func(n394 rt.Node) iter.Seq[rt.Node] { return ix.Children(n394, 2) }), func(n395 rt.Node) iter.Seq[rt.Node] { return ix.Children(n395, 50) }))
		g.h59ok = true
	}
	return rt.SliceSeq(g.h59v)
}

func (g *globals) h60() iter.Seq[rt.Node] {
	if !g.h60ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h60v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n396 rt.Node) iter.Seq[rt.Node] { return ix.Children(n396, 35) }), func(n397 rt.Node) iter.Seq[rt.Node] { return ix.Children(n397, 2) }), func(n398 rt.Node) iter.Seq[rt.Node] { return ix.Children(n398, 50) }))
		g.h60ok = true
	}
	return rt.SliceSeq(g.h60v)
}

func (g *globals) h61() iter.Seq[rt.Node] {
	if !g.h61ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h61v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n400 rt.Node) iter.Seq[rt.Node] { return ix.Children(n400, 35) }), func(n401 rt.Node) iter.Seq[rt.Node] { return ix.Children(n401, 2) }), func(n402 rt.Node) iter.Seq[rt.Node] { return ix.Children(n402, 50) }))
		g.h61ok = true
	}
	return rt.SliceSeq(g.h61v)
}

func (g *globals) h62() iter.Seq[rt.Node] {
	if !g.h62ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h62v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n403 rt.Node) iter.Seq[rt.Node] { return ix.Children(n403, 35) }), func(n404 rt.Node) iter.Seq[rt.Node] { return ix.Children(n404, 2) }), func(n405 rt.Node) iter.Seq[rt.Node] { return ix.Children(n405, 50) }))
		g.h62ok = true
	}
	return rt.SliceSeq(g.h62v)
}

func (g *globals) h63() iter.Seq[rt.Node] {
	if !g.h63ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h63v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n406 rt.Node) iter.Seq[rt.Node] { return ix.Children(n406, 35) }), func(n407 rt.Node) iter.Seq[rt.Node] { return ix.Children(n407, 2) }), func(n408 rt.Node) iter.Seq[rt.Node] { return ix.Children(n408, 46) }))
		g.h63ok = true
	}
	return rt.SliceSeq(g.h63v)
}

func (g *globals) h64() iter.Seq[rt.Node] {
	if !g.h64ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h64v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n409 rt.Node) iter.Seq[rt.Node] { return ix.Children(n409, 35) }), func(n410 rt.Node) iter.Seq[rt.Node] { return ix.Children(n410, 2) }), func(n411 rt.Node) iter.Seq[rt.Node] { return ix.Children(n411, 46) }))
		g.h64ok = true
	}
	return rt.SliceSeq(g.h64v)
}

func (g *globals) h65() iter.Seq[rt.Node] {
	if !g.h65ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h65v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n413 rt.Node) iter.Seq[rt.Node] { return ix.Children(n413, 35) }), func(n414 rt.Node) iter.Seq[rt.Node] { return ix.Children(n414, 2) }), func(n415 rt.Node) iter.Seq[rt.Node] { return ix.Children(n415, 1) }), func(n416 rt.Node) iter.Seq[rt.Node] { return ix.Children(n416, 4) }))
		g.h65ok = true
	}
	return rt.SliceSeq(g.h65v)
}

func (g *globals) h66() iter.Seq[rt.Node] {
	if !g.h66ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h66v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n448 rt.Node) iter.Seq[rt.Node] { return ix.Children(n448, 35) }), func(n449 rt.Node) iter.Seq[rt.Node] { return ix.Children(n449, 57) }), func(n450 rt.Node) iter.Seq[rt.Node] { return ix.Children(n450, 58) }), func(n451 rt.Node) iter.Seq[rt.Node] { return ix.Children(n451, 59) }), func(n452 rt.Node) iter.Seq[rt.Node] { return ix.Children(n452, 14) }))
		g.h66ok = true
	}
	return rt.SliceSeq(g.h66v)
}

func (g *globals) h67() iter.Seq[rt.Node] {
	if !g.h67ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h67v = rt.Collect(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n459 rt.Node) iter.Seq[rt.Node] { return ix.Children(n459, 35) }), func(n460 rt.Node) iter.Seq[rt.Node] { return ix.Children(n460, 57) }), func(n461 rt.Node) iter.Seq[rt.Node] { return ix.Children(n461, 60) }), func(n462 rt.Node) iter.Seq[rt.Node] { return ix.Children(n462, 29) }), func(n463 rt.Node) iter.Seq[rt.Node] { return ix.Children(n463, 30) }))
		g.h67ok = true
	}
	return rt.SliceSeq(g.h67v)
}

func (g *globals) h68() iter.Seq[rt.Node] {
	if !g.h68ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h68v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 1), func(p470 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p470, 5)), "O", rt.Ne) }))
		g.h68ok = true
	}
	return rt.SliceSeq(g.h68v)
}

func (g *globals) h69() iter.Seq[rt.Node] {
	if !g.h69ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h69v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p471 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p471, 5)), "O", rt.Ne) }))
		g.h69ok = true
	}
	return rt.SliceSeq(g.h69v)
}

func (g *globals) h70() iter.Seq[rt.Node] {
	if !g.h70ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h70v = rt.Collect(rt.Filter(ix.Descendants(rt.Node(0), 20), func(p472 rt.Node) bool { return rt.AnyStr(d.Strings(ix.Children(p472, 5)), "O", rt.Ne) }))
		g.h70ok = true
	}
	return rt.SliceSeq(g.h70v)
}

func (g *globals) h71() iter.Seq[rt.Node] {
	if !g.h71ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h71v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 25), func(n489 rt.Node) iter.Seq[rt.Node] { return ix.Children(n489, 29) }))
		g.h71ok = true
	}
	return rt.SliceSeq(g.h71v)
}

func (g *globals) h72() iter.Seq[rt.Node] {
	if !g.h72ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h72v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 25), func(n490 rt.Node) iter.Seq[rt.Node] { return ix.Children(n490, 29) }), func(n491 rt.Node) iter.Seq[rt.Node] { return ix.Children(n491, 30) }))
		g.h72ok = true
	}
	return rt.SliceSeq(g.h72v)
}

func (g *globals) h73() iter.Seq[rt.Node] {
	if !g.h73ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h73v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 33), func(n492 rt.Node) iter.Seq[rt.Node] { return ix.Children(n492, 29) }))
		g.h73ok = true
	}
	return rt.SliceSeq(g.h73v)
}

func (g *globals) h74() iter.Seq[rt.Node] {
	if !g.h74ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h74v = rt.Collect(rt.FlatMap(rt.FlatMap(ix.Descendants(rt.Node(0), 33), func(n493 rt.Node) iter.Seq[rt.Node] { return ix.Children(n493, 29) }), func(n494 rt.Node) iter.Seq[rt.Node] { return ix.Children(n494, 30) }))
		g.h74ok = true
	}
	return rt.SliceSeq(g.h74v)
}

func (g *globals) h75() iter.Seq[rt.Node] {
	if !g.h75ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h75v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n511 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n511, 9), func(p512 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p512)), rt.NormalizeSpace(d.FirstString(rt.Nth(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n513 rt.Node) iter.Seq[rt.Node] { return ix.Children(n513, 9) }), 0))), rt.Ne)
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
		g.h76v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n514 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n514, 67), func(p515 rt.Node) bool {
				return rt.CmpStr(rt.NormalizeSpace(d.StringValue(p515)), rt.NormalizeSpace(d.FirstString(rt.Nth(rt.FlatMap(ix.Descendants(rt.Node(0), 51), func(n516 rt.Node) iter.Seq[rt.Node] { return ix.Children(n516, 67) }), 0))), rt.Ne)
			})
		}))
		g.h76ok = true
	}
	return rt.SliceSeq(g.h76v)
}

func (g *globals) h77() iter.Seq[rt.Node] {
	if !g.h77ok {
		d, ix := g.d, g.ix
		_, _ = d, ix
		g.h77v = rt.Collect(rt.FlatMap(ix.Descendants(rt.Node(0), 2), func(n517 rt.Node) iter.Seq[rt.Node] { return ix.Children(n517, 68) }))
		g.h77ok = true
	}
	return rt.SliceSeq(g.h77v)
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax
func m1(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 1) && func() bool { p1, ok := d.Parent(node); return ok && (ix.Code(p1) == 2) }())
}

func r1(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-45] (ram:BasisAmount)
	if !(rt.Exists(ix.Children(c0, 3))) {
		*out = append(*out, rt.ValidationError{ID: "BR-45", Flag: "error", Message: "[BR-45]-Each VAT breakdown (BG-23) shall have a VAT category taxable amount (BT-116).", Location: d.Location(c0)})
	}
	// [BR-46] (ram:CalculatedAmount)
	if !(rt.Exists(ix.Children(c0, 4))) {
		*out = append(*out, rt.ValidationError{ID: "BR-46", Flag: "error", Message: "[BR-46]-Each VAT breakdown (BG-23) shall have a VAT category tax amount (BT-117).", Location: d.Location(c0)})
	}
	// [BR-47] (ram:CategoryCode)
	if !(rt.Exists(ix.Children(c0, 5))) {
		*out = append(*out, rt.ValidationError{ID: "BR-47", Flag: "error", Message: "[BR-47]-Each VAT breakdown (BG-23) shall be defined through a VAT category code (BT-118).", Location: d.Location(c0)})
	}
	// [BR-48] (ram:RateApplicablePercent) or (ram:CategoryCode = 'O')
	if !(rt.Exists(ix.Children(c0, 6)) || rt.AnyStr(d.Strings(ix.Children(c0, 5)), "O", rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-48", Flag: "error", Message: "[BR-48]-Each VAT breakdown (BG-23) shall have a VAT category rate (BT-119), except if the Invoice is not subject to VAT.", Location: d.Location(c0)})
	}
	// [BR-CO-03] ((ram:TaxPointDate) and not (ram:DueDateTypeCode)) or (not (ram:TaxPointDate) and (ram:DueDateTypeCode)) or (not (ram:TaxPointDate) and not (ram:DueDateTypeCode))
	if !(((rt.Exists(ix.Children(c0, 7)) && !rt.Exists(ix.Children(c0, 8))) || (!rt.Exists(ix.Children(c0, 7)) && rt.Exists(ix.Children(c0, 8)))) || (!rt.Exists(ix.Children(c0, 7)) && !rt.Exists(ix.Children(c0, 8)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-03", Flag: "error", Message: "[BR-CO-03]-Value added tax point date (BT-7) and Value added tax point date code (BT-8) are mutually exclusive.", Location: d.Location(c0)})
	}
	// [BR-CO-17] (round(.[normalize-space(upper-case(ram:TypeCode)) = 'VAT']/xs:decimal(ram:RateApplicablePercent)) = 0 and (round(xs:decimal(ram:CalculatedAmount)) = 0)) or (round(.[normalize-space(upper-case(ram:TypeCode)) = 'VAT']/xs:decimal(ram:RateApplicablePercent)) != 0 and ((abs(xs:decimal(ram:CalculatedAmount)) - 1 <= round(abs(xs:decimal(ram:BasisAmount)) * (.[normalize-space(upper-case(ram:TypeCode)) = 'VAT']/xs:decimal(ram:RateApplicablePercent) div 100) * 10 * 10) div 100 ) and (abs(xs:decimal(ram:CalculatedAmount)) + 1 >= round(abs(xs:decimal(ram:BasisAmount)) * (.[normalize-space(upper-case(ram:TypeCode)) = 'VAT']/xs:decimal(ram:RateApplicablePercent) div 100) * 10 * 10) div 100 ))) or (not(exists(.[normalize-space(upper-case(ram:TypeCode))='VAT']/xs:decimal(ram:RateApplicablePercent))) and (round(xs:decimal(ram:CalculatedAmount)) = 0))
	if !(((rt.CmpNum(rt.Round(rt.FirstNum(rt.MapDec(rt.Filter(rt.Once(c0), func(p2 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(p2, 9)))), "VAT", rt.Eq)
	}), func(m3 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m3, 6)) }))), rt.DecInt(0), rt.Eq) && rt.CmpNum(rt.Round(d.FirstDec(ix.Children(c0, 4))), rt.DecInt(0), rt.Eq)) || (rt.CmpNum(rt.Round(rt.FirstNum(rt.MapDec(rt.Filter(rt.Once(c0), func(p4 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(p4, 9)))), "VAT", rt.Eq)
	}), func(m5 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m5, 6)) }))), rt.DecInt(0), rt.Ne) && (rt.CmpNum(rt.Sub(rt.Abs(d.FirstDec(ix.Children(c0, 4))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Mul(rt.Abs(d.FirstDec(ix.Children(c0, 3))), rt.Div(rt.FirstNum(rt.MapDec(rt.Filter(rt.Once(c0), func(p6 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(p6, 9)))), "VAT", rt.Eq)
	}), func(m7 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m7, 6)) })), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Le) && rt.CmpNum(rt.Add(rt.Abs(d.FirstDec(ix.Children(c0, 4))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Mul(rt.Abs(d.FirstDec(ix.Children(c0, 3))), rt.Div(rt.FirstNum(rt.MapDec(rt.Filter(rt.Once(c0), func(p8 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(p8, 9)))), "VAT", rt.Eq)
	}), func(m9 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m9, 6)) })), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Ge)))) || (!rt.Exists(rt.MapDec(rt.Filter(rt.Once(c0), func(p10 rt.Node) bool {
		return rt.CmpStr(rt.NormalizeSpace(rt.UpperCase(d.FirstString(ix.Children(p10, 9)))), "VAT", rt.Eq)
	}), func(m11 rt.Node) rt.Dec { return d.FirstDec(ix.Children(m11, 6)) })) && rt.CmpNum(rt.Round(d.FirstDec(ix.Children(c0, 4))), rt.DecInt(0), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-17", Flag: "error", Message: "[BR-CO-17]-VAT category tax amount (BT-117) = VAT category taxable amount (BT-116) x (VAT category rate (BT-119) / 100), rounded to two decimals.", Location: d.Location(c0)})
	}
	// [BR-DEC-19] string-length(substring-after(ram:BasisAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 3)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-19", Flag: "error", Message: "[BR-DEC-19]-The allowed maximum number of decimals for the VAT category taxable amount (BT-116) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-20] string-length(substring-after(ram:CalculatedAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 4)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-20", Flag: "error", Message: "[BR-DEC-20]-The allowed maximum number of decimals for the VAT category tax amount (BT-117) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[. = 'Z']
func m2(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && rt.CmpStr(d.StringValue(node), "Z", rt.Eq) && func() bool {
		p12, ok := d.Parent(node)
		return ok && ((ix.Code(p12) == 1) && func() bool { p13, ok := d.Parent(p12); return ok && (ix.Code(p13) == 2) }())
	}())
}

func r2(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n14 rt.Node) iter.Seq[rt.Node] { return ix.Children(n14, 4) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-09", Flag: "error", Message: "[BR-Z-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"Zero rated\" shall equal 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-Z-10] not(../ram:ExemptionReason) and not (../ram:ExemptionReasonCode)
	if !(!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n15 rt.Node) iter.Seq[rt.Node] { return ix.Children(n15, 10) })) && !rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n16 rt.Node) iter.Seq[rt.Node] { return ix.Children(n16, 11) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-10", Flag: "error", Message: "[BR-Z-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"Zero rated\" shall not have a VAT exemption reason code (BT-121) or VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[.='S']
func m3(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && rt.CmpStr(d.StringValue(node), "S", rt.Eq) && func() bool {
		p17, ok := d.Parent(node)
		return ok && ((ix.Code(p17) == 1) && func() bool { p18, ok := d.Parent(p17); return ok && (ix.Code(p18) == 2) }())
	}())
}

func r3(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-09] (abs(xs:decimal(../ram:CalculatedAmount)) - 1 < round(abs(xs:decimal(../ram:BasisAmount)) * ../ram:RateApplicablePercent) div 100 ) and (abs(xs:decimal(../ram:CalculatedAmount)) + 1 > round(abs(xs:decimal(../ram:BasisAmount)) * ../ram:RateApplicablePercent) div 100 )
	if !(rt.CmpNum(rt.Sub(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n19 rt.Node) iter.Seq[rt.Node] { return ix.Children(n19, 4) }))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n20 rt.Node) iter.Seq[rt.Node] { return ix.Children(n20, 3) }))), d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n21 rt.Node) iter.Seq[rt.Node] { return ix.Children(n21, 6) })))), rt.DecInt(100)), rt.Lt) && rt.CmpNum(rt.Add(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n22 rt.Node) iter.Seq[rt.Node] { return ix.Children(n22, 4) }))), rt.DecInt(1)), rt.Div(rt.Round(rt.Mul(rt.Abs(d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n23 rt.Node) iter.Seq[rt.Node] { return ix.Children(n23, 3) }))), d.FirstDec(rt.FlatMap(d.ParentSeq(c0), func(n24 rt.Node) iter.Seq[rt.Node] { return ix.Children(n24, 6) })))), rt.DecInt(100)), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-09", Flag: "error", Message: "[BR-S-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"Standard rated\" shall equal the VAT category taxable amount (BT-116) multiplied by the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-S-10] not(../ram:ExemptionReason) and not (../ram:ExemptionReasonCode)
	if !(!rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n25 rt.Node) iter.Seq[rt.Node] { return ix.Children(n25, 10) })) && !rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n26 rt.Node) iter.Seq[rt.Node] { return ix.Children(n26, 11) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-10", Flag: "error", Message: "[BR-S-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"Standard rate\" shall not have a VAT exemption reason code (BT-121) or VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:BillingSpecifiedPeriod
func m4(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 12) && func() bool { p27, ok := d.Parent(node); return ok && (ix.Code(p27) == 2) }())
}

func r4(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-29] (ram:EndDateTime/udt:DateTimeString[@format = '102']) >= (ram:StartDateTime/udt:DateTimeString[@format = '102']) or not (ram:EndDateTime) or not (ram:StartDateTime)
	if !((rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 13), func(n28 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n28, 14), func(p29 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p29, "", "format"), "102", rt.Eq) })
	})), d.Strings(rt.FlatMap(ix.Children(c0, 15), func(n30 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n30, 14), func(p31 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p31, "", "format"), "102", rt.Eq) })
	})), rt.Ge) || !rt.Exists(ix.Children(c0, 13))) || !rt.Exists(ix.Children(c0, 15))) {
		*out = append(*out, rt.ValidationError{ID: "BR-29", Flag: "error", Message: "[BR-29]-If both Invoicing period start date (BT-73) and Invoicing period end date (BT-74) are given then the Invoicing period end date (BT-74) shall be later or equal to the Invoicing period start date (BT-73).", Location: d.Location(c0)})
	}
	// [BR-CO-19] (ram:StartDateTime) or (ram:EndDateTime)
	if !(rt.Exists(ix.Children(c0, 15)) || rt.Exists(ix.Children(c0, 13))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-19", Flag: "error", Message: "[BR-CO-19]-If Invoicing period (BG-14) is used, the Invoicing period start date (BT-73) or the Invoicing period end date (BT-74) shall be filled, or both.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:ChargeIndicator[udt:Indicator='false']
func m5(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 16) && rt.AnyStr(d.Strings(ix.Children(node, 17)), "false", rt.Eq) && func() bool {
		p32, ok := d.Parent(node)
		return ok && ((ix.Code(p32) == 18) && func() bool { p33, ok := d.Parent(p32); return ok && (ix.Code(p33) == 2) }())
	}())
}

func r5(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-31] (../ram:ActualAmount)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n34 rt.Node) iter.Seq[rt.Node] { return ix.Children(n34, 19) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-31", Flag: "error", Message: "[BR-31]-Each Document level allowance (BG-20) shall have a Document level allowance amount (BT-92).", Location: d.Location(c0)})
	}
	// [BR-32] (../ram:CategoryTradeTax[upper-case(ram:TypeCode) = 'VAT']/ram:CategoryCode)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n35 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n35, 20), func(p36 rt.Node) bool {
			return rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(p36, 9))), "VAT", rt.Eq)
		})
	}), func(n37 rt.Node) iter.Seq[rt.Node] { return ix.Children(n37, 5) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-32", Flag: "error", Message: "[BR-32]-Each Document level allowance (BG-20) shall have a Document level allowance VAT category code (BT-95).", Location: d.Location(c0)})
	}
	// [BR-33] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n38 rt.Node) iter.Seq[rt.Node] { return ix.Children(n38, 21) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n39 rt.Node) iter.Seq[rt.Node] { return ix.Children(n39, 22) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-33", Flag: "error", Message: "[BR-33]-Each Document level allowance (BG-20) shall have a Document level allowance reason (BT-97) or a Document level allowance reason code (BT-98).", Location: d.Location(c0)})
	}
	// [BR-CO-05] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-05", Flag: "error", Message: "[BR-CO-05]-Document level allowance reason code (BT-98) and Document level allowance reason (BT-97) shall indicate the same type of allowance.", Location: d.Location(c0)})
	}
	// [BR-CO-21] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n40 rt.Node) iter.Seq[rt.Node] { return ix.Children(n40, 21) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n41 rt.Node) iter.Seq[rt.Node] { return ix.Children(n41, 22) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-21", Flag: "error", Message: "[BR-CO-21]-Each Document level allowance (BG-20) shall contain a Document level allowance reason (BT-97) or a Document level allowance reason code (BT-98), or both.", Location: d.Location(c0)})
	}
	// [BR-DEC-01] string-length(substring-after(../ram:ActualAmount[1],'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n42 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n42, 19), 0) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-01", Flag: "error", Message: "[BR-DEC-01]-The allowed maximum number of decimals for the Document level allowance amount (BT-92) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-02] string-length(substring-after(../ram:BasisAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n43 rt.Node) iter.Seq[rt.Node] { return ix.Children(n43, 3) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-02", Flag: "error", Message: "[BR-DEC-02]-The allowed maximum number of decimals for the Document level allowance base amount (BT-93) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge/ram:ChargeIndicator[udt:Indicator='true']
func m6(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 16) && rt.AnyStr(d.Strings(ix.Children(node, 17)), "true", rt.Eq) && func() bool {
		p44, ok := d.Parent(node)
		return ok && ((ix.Code(p44) == 18) && func() bool { p45, ok := d.Parent(p44); return ok && (ix.Code(p45) == 2) }())
	}())
}

func r6(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-36] (../ram:ActualAmount)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n46 rt.Node) iter.Seq[rt.Node] { return ix.Children(n46, 19) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-36", Flag: "error", Message: "[BR-36]-Each Document level charge (BG-21) shall have a Document level charge amount (BT-99).", Location: d.Location(c0)})
	}
	// [BR-37] (../ram:CategoryTradeTax[upper-case(ram:TypeCode) = 'VAT']/ram:CategoryCode)
	if !(rt.Exists(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n47 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n47, 20), func(p48 rt.Node) bool {
			return rt.CmpStr(rt.UpperCase(d.FirstString(ix.Children(p48, 9))), "VAT", rt.Eq)
		})
	}), func(n49 rt.Node) iter.Seq[rt.Node] { return ix.Children(n49, 5) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-37", Flag: "error", Message: "[BR-37]-Each Document level charge (BG-21) shall have a Document level charge VAT category code (BT-102).", Location: d.Location(c0)})
	}
	// [BR-38] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n50 rt.Node) iter.Seq[rt.Node] { return ix.Children(n50, 21) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n51 rt.Node) iter.Seq[rt.Node] { return ix.Children(n51, 22) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-38", Flag: "error", Message: "[BR-38]-Each Document level charge (BG-21) shall have a Document level charge reason (BT-104) or a Document level charge reason code (BT-105).", Location: d.Location(c0)})
	}
	// [BR-CO-06] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-06", Flag: "error", Message: "[BR-CO-06]-Document level charge reason code (BT-105) and Document level charge reason (BT-104) shall indicate the same type of charge.", Location: d.Location(c0)})
	}
	// [BR-CO-22] (../ram:Reason) or (../ram:ReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n52 rt.Node) iter.Seq[rt.Node] { return ix.Children(n52, 21) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n53 rt.Node) iter.Seq[rt.Node] { return ix.Children(n53, 22) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-22", Flag: "error", Message: "[BR-CO-22]-Each Document level charge (BG-21) shall contain a Document level charge reason (BT-104) or a Document level charge reason code (BT-105), or both.", Location: d.Location(c0)})
	}
	// [BR-DEC-05] string-length(substring-after(../ram:ActualAmount[1],'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n54 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n54, 19), 0) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-05", Flag: "error", Message: "[BR-DEC-05]-The allowed maximum number of decimals for the Document level charge amount (BT-99) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-06] string-length(substring-after(../ram:BasisAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(rt.FlatMap(d.ParentSeq(c0), func(n55 rt.Node) iter.Seq[rt.Node] { return ix.Children(n55, 3) })), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-06", Flag: "error", Message: "[BR-DEC-06]-The allowed maximum number of decimals for the Document level charge base amount (BT-100) is 2.", Location: d.Location(c0)})
	}
}

// contexte : //ram:PayeeTradeParty
func m7(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 23)
}

func r7(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-17] (ram:Name) and (not(ram:Name = ../ram:SellerTradeParty/ram:Name) and not(ram:ID = ../ram:SellerTradeParty/ram:ID) and not(ram:SpecifiedLegalOrganization/ram:ID = ../ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID))
	if !(rt.Exists(ix.Children(c0, 24)) && ((!rt.AnyStr2(d.Strings(ix.Children(c0, 24)), d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n56 rt.Node) iter.Seq[rt.Node] { return ix.Children(n56, 25) }), func(n57 rt.Node) iter.Seq[rt.Node] { return ix.Children(n57, 24) })), rt.Eq) && !rt.AnyStr2(d.Strings(ix.Children(c0, 26)), d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n58 rt.Node) iter.Seq[rt.Node] { return ix.Children(n58, 25) }), func(n59 rt.Node) iter.Seq[rt.Node] { return ix.Children(n59, 26) })), rt.Eq)) && !rt.AnyStr2(d.Strings(rt.FlatMap(ix.Children(c0, 27), func(n60 rt.Node) iter.Seq[rt.Node] { return ix.Children(n60, 26) })), d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n61 rt.Node) iter.Seq[rt.Node] { return ix.Children(n61, 25) }), func(n62 rt.Node) iter.Seq[rt.Node] { return ix.Children(n62, 27) }), func(n63 rt.Node) iter.Seq[rt.Node] { return ix.Children(n63, 26) })), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-17", Flag: "error", Message: "[BR-17]-The Payee name (BT-59) shall be provided in the Invoice, if the Payee (BG-10) is different from the Seller (BG-4).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SellerTaxRepresentativeTradeParty
func m8(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 28)
}

func r8(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-18] normalize-space(ram:Name) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 24))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-18", Flag: "error", Message: "[BR-18]-The Seller tax representative name (BT-62) shall be provided in the Invoice, if the Seller (BG-4) has a Seller tax representative party (BG-11).", Location: d.Location(c0)})
	}
	// [BR-19] (ram:PostalTradeAddress)
	if !(rt.Exists(ix.Children(c0, 29))) {
		*out = append(*out, rt.ValidationError{ID: "BR-19", Flag: "error", Message: "[BR-19]-The Seller tax representative postal address (BG-12) shall be provided in the Invoice, if the Seller (BG-4) has a Seller tax representative party (BG-11).", Location: d.Location(c0)})
	}
	// [BR-20] normalize-space(ram:PostalTradeAddress/ram:CountryID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(rt.FlatMap(ix.Children(c0, 29), func(n64 rt.Node) iter.Seq[rt.Node] { return ix.Children(n64, 30) }))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-20", Flag: "error", Message: "[BR-20]-The Seller tax representative postal address (BG-12) shall contain a Tax representative country code (BT-69), if the Seller (BG-4) has a Seller tax representative party (BG-11).", Location: d.Location(c0)})
	}
	// [BR-56] (ram:SpecifiedTaxRegistration/ram:ID[@schemeID='VA']!='')
	if !(rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 31), func(n65 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n65, 26), func(p66 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p66, "", "schemeID"), "VA", rt.Eq) })
	})), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-56", Flag: "error", Message: "[BR-56]-Each Seller tax representative party (BG-11) shall have a Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SellerTradeParty
func m9(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 25)
}

func r9(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-26] (ram:ID) or (ram:GlobalID) or (ram:SpecifiedLegalOrganization/ram:ID) or (ram:SpecifiedTaxRegistration/ram:ID[@schemeID='VA'])
	if !(((rt.Exists(ix.Children(c0, 26)) || rt.Exists(ix.Children(c0, 32))) || rt.Exists(rt.FlatMap(ix.Children(c0, 27), func(n67 rt.Node) iter.Seq[rt.Node] { return ix.Children(n67, 26) }))) || rt.Exists(rt.FlatMap(ix.Children(c0, 31), func(n68 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n68, 26), func(p69 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p69, "", "schemeID"), "VA", rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-26", Flag: "error", Message: "[BR-CO-26]-In order for the buyer to automatically identify a supplier, the Seller identifier (BT-29), the Seller legal registration identifier (BT-30) and/or the Seller VAT identifier (BT-31) shall be present.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTaxRegistration/ram:ID[@schemeID='VA']
func m10(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && rt.AnyStr(d.AttrSeq(node, "", "schemeID"), "VA", rt.Eq) && func() bool { p70, ok := d.Parent(node); return ok && (ix.Code(p70) == 31) }())
}

func r10(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-09] contains(' 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH EL ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ', concat(' ', substring(.,1,2), ' '))
	if !(strings.Contains(" 1A AD AE AF AG AI AL AM AN AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BL BJ BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH EL ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XI YE YT ZA ZM ZW ", (" " + rt.Substring(d.StringValue(c0), rt.DecInt(1), true, rt.DecInt(2)) + " "))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-09", Flag: "error", Message: "[BR-CO-09]-The Seller VAT identifier (BT-31), the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) shall have a prefix in accordance with ISO code ISO 3166-1 alpha-2 by which the country of issue may be identified. Nevertheless, Greece may use the prefix ‘EL’.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge
func m11(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 18)
}

func r11(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-472] count(ram:RateApplicablePercent) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 6)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-472", Flag: "error", Message: "[CII-SR-472]-Each Specified Trade Allowance Charge (BG-20)(BG-21) should contain a VAT rate (BT-96).", Location: d.Location(c0)})
	}
	// [CII-SR-471] count(ram:CategoryTradeTax) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 20)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-471", Flag: "error", Message: "[CII-SR-471]-Each Specified Trade Allowance Charge (BG-20)(BG-21) shall contain a VAT category code (BT-95).", Location: d.Location(c0)})
	}
	// [CII-SR-473] count(ram:ActualAmount) <= 1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 19)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-473", Flag: "error", Message: "[CII-SR-473] - ActualAmount should exist maximum once", Location: d.Location(c0)})
	}
	// [CII-SR-463] (ram:ChargeIndicator)
	if !(rt.Exists(ix.Children(c0, 16))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-463", Flag: "error", Message: "[CII-SR-463]-Each Specified Trade Allowance Charge (BG-20)(BG-21) shall contain a Charge Indicator.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']/ram:CategoryTradeTax[ram:CategoryCode = 'AE']
func m12(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "AE", rt.Eq) && func() bool {
		p71, ok := d.Parent(node)
		return ok && ((ix.Code(p71) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p71, 16), func(n72 rt.Node) iter.Seq[rt.Node] { return ix.Children(n72, 17) })), "false", rt.Eq))
	}())
}

func r12(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-03] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:ID)
	if !((rt.Exists(g.h0()) || rt.Exists(g.h1())) && (rt.Exists(g.h2()) || rt.Exists(g.h3()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-03", Flag: "error", Message: "[BR-AE-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Reverse charge\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) and/or the Buyer legal registration identifier (BT-47).", Location: d.Location(c0)})
	}
	// [BR-AE-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-06", Flag: "error", Message: "[BR-AE-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Reverse charge\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']/ram:CategoryTradeTax[ram:CategoryCode = 'E']
func m13(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "E", rt.Eq) && func() bool {
		p84, ok := d.Parent(node)
		return ok && ((ix.Code(p84) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p84, 16), func(n85 rt.Node) iter.Seq[rt.Node] { return ix.Children(n85, 17) })), "false", rt.Eq))
	}())
}

func r13(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h4()) || rt.Exists(g.h5())) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-03", Flag: "error", Message: "[BR-E-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Exempt from VAT\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-E-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-06", Flag: "error", Message: "[BR-E-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Exempt from VAT\", the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']/ram:CategoryTradeTax[ram:CategoryCode = 'G']
func m14(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "G", rt.Eq) && func() bool {
		p98, ok := d.Parent(node)
		return ok && ((ix.Code(p98) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p98, 16), func(n99 rt.Node) iter.Seq[rt.Node] { return ix.Children(n99, 17) })), "false", rt.Eq))
	}())
}

func r14(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-03] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !(rt.Exists(g.h6()) || rt.Exists(g.h7())) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-03", Flag: "error", Message: "[BR-G-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Export outside the EU\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-G-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-06", Flag: "error", Message: "[BR-G-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Export outside the EU\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']/ram:CategoryTradeTax[ram:CategoryCode = 'K']
func m15(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "K", rt.Eq) && func() bool {
		p106, ok := d.Parent(node)
		return ok && ((ix.Code(p106) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p106, 16), func(n107 rt.Node) iter.Seq[rt.Node] { return ix.Children(n107, 17) })), "false", rt.Eq))
	}())
}

func r15(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-03] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and //ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !((rt.Exists(g.h8()) || rt.Exists(g.h9())) && rt.Exists(g.h10())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-03", Flag: "error", Message: "[BR-IC-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Intra-community supply\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-IC-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-06", Flag: "error", Message: "[BR-IC-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Intra-community supply\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']/ram:CategoryTradeTax[ram:CategoryCode = 'L']
func m16(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "L", rt.Eq) && func() bool {
		p117, ok := d.Parent(node)
		return ok && ((ix.Code(p117) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p117, 16), func(n118 rt.Node) iter.Seq[rt.Node] { return ix.Children(n118, 17) })), "false", rt.Eq))
	}())
}

func r16(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AF-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h11()) || rt.Exists(g.h12())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-03", Flag: "error", Message: "[BR-AF-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IGIC\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AF-06] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-06", Flag: "error", Message: "[BR-AF-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IGIC\" the Document level allowance VAT rate (BT-96) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']/ram:CategoryTradeTax[ram:CategoryCode = 'M']
func m17(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "M", rt.Eq) && func() bool {
		p131, ok := d.Parent(node)
		return ok && ((ix.Code(p131) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p131, 16), func(n132 rt.Node) iter.Seq[rt.Node] { return ix.Children(n132, 17) })), "false", rt.Eq))
	}())
}

func r17(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AG-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h13()) || rt.Exists(g.h14())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-03", Flag: "error", Message: "[BR-AG-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IPSI\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AG-06] ram:RateApplicablePercent >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-06", Flag: "error", Message: "[BR-AG-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"IPSI\" the Document level allowance VAT rate (BT-96) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']/ram:CategoryTradeTax[ram:CategoryCode = 'O']
func m18(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "O", rt.Eq) && func() bool {
		p145, ok := d.Parent(node)
		return ok && ((ix.Code(p145) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p145, 16), func(n146 rt.Node) iter.Seq[rt.Node] { return ix.Children(n146, 17) })), "false", rt.Eq))
	}())
}

func r18(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-03]  not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and not (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and not (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !((!rt.Exists(g.h15()) && !rt.Exists(g.h16())) && !rt.Exists(g.h17())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-03", Flag: "error", Message: "[BR-O-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Not subject to VAT\" shall not contain the Seller VAT identifier (BT-31), the Seller tax representative VAT identifier (BT-63) or the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-O-06] not(ram:RateApplicablePercent)
	if !(!rt.Exists(ix.Children(c0, 6))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-06", Flag: "error", Message: "[BR-O-06]-A Document level allowance (BG-20) where VAT category code (BT-95) is \"Not subject to VAT\" shall not contain a Document level allowance VAT rate (BT-96).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']/ram:CategoryTradeTax[ram:CategoryCode = 'S']
func m19(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "S", rt.Eq) && func() bool {
		p162, ok := d.Parent(node)
		return ok && ((ix.Code(p162) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p162, 16), func(n163 rt.Node) iter.Seq[rt.Node] { return ix.Children(n163, 17) })), "false", rt.Eq))
	}())
}

func r19(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h18()) || rt.Exists(g.h19())) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-03", Flag: "error", Message: "[BR-S-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Standard rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-S-06] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-06", Flag: "error", Message: "[BR-S-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Standard rated\" the Document level allowance VAT rate (BT-96) shall be greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']/ram:CategoryTradeTax[ram:CategoryCode = 'Z']
func m20(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "Z", rt.Eq) && func() bool {
		p176, ok := d.Parent(node)
		return ok && ((ix.Code(p176) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p176, 16), func(n177 rt.Node) iter.Seq[rt.Node] { return ix.Children(n177, 17) })), "false", rt.Eq))
	}())
}

func r20(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-03] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h20()) || rt.Exists(g.h21())) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-03", Flag: "error", Message: "[BR-Z-03]-An Invoice that contains a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Zero rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-Z-06] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-06", Flag: "error", Message: "[BR-Z-06]-In a Document level allowance (BG-20) where the Document level allowance VAT category code (BT-95) is \"Zero rated\" the Document level allowance VAT rate (BT-96) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']/ram:CategoryTradeTax[ram:CategoryCode = 'AE']
func m21(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "AE", rt.Eq) && func() bool {
		p190, ok := d.Parent(node)
		return ok && ((ix.Code(p190) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p190, 16), func(n191 rt.Node) iter.Seq[rt.Node] { return ix.Children(n191, 17) })), "true", rt.Eq))
	}())
}

func r21(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-04] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:ID)
	if !((rt.Exists(g.h22()) || rt.Exists(g.h23())) && (rt.Exists(g.h24()) || rt.Exists(g.h25()))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-04", Flag: "error", Message: "[BR-AE-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Reverse charge\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48) and/or the Buyer legal registration identifier (BT-47).", Location: d.Location(c0)})
	}
	// [BR-AE-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-07", Flag: "error", Message: "[BR-AE-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Reverse charge\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']/ram:CategoryTradeTax[ram:CategoryCode = 'E']
func m22(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "E", rt.Eq) && func() bool {
		p203, ok := d.Parent(node)
		return ok && ((ix.Code(p203) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p203, 16), func(n204 rt.Node) iter.Seq[rt.Node] { return ix.Children(n204, 17) })), "true", rt.Eq))
	}())
}

func r22(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h26()) || rt.Exists(g.h27())) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-04", Flag: "error", Message: "[BR-E-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Exempt from VAT\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-E-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-07", Flag: "error", Message: "[BR-E-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Exempt from VAT\", the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']/ram:CategoryTradeTax[ram:CategoryCode = 'G']
func m23(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "G", rt.Eq) && func() bool {
		p217, ok := d.Parent(node)
		return ok && ((ix.Code(p217) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p217, 16), func(n218 rt.Node) iter.Seq[rt.Node] { return ix.Children(n218, 17) })), "true", rt.Eq))
	}())
}

func r23(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-04] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !(rt.Exists(g.h28()) || rt.Exists(g.h29())) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-04", Flag: "error", Message: "[BR-G-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Export outside the EU\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-G-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-07", Flag: "error", Message: "[BR-G-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Export outside the EU\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']/ram:CategoryTradeTax[ram:CategoryCode = 'K']
func m24(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "K", rt.Eq) && func() bool {
		p225, ok := d.Parent(node)
		return ok && ((ix.Code(p225) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p225, 16), func(n226 rt.Node) iter.Seq[rt.Node] { return ix.Children(n226, 17) })), "true", rt.Eq))
	}())
}

func r24(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-04] (//ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'] or //ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and //ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !((rt.Exists(g.h30()) || rt.Exists(g.h31())) && rt.Exists(g.h32())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-04", Flag: "error", Message: "[BR-IC-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Intra-community supply\" shall contain the Seller VAT Identifier (BT-31) or the Seller tax representative VAT identifier (BT-63) and the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-IC-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-07", Flag: "error", Message: "[BR-IC-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Intra-community supply\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']/ram:CategoryTradeTax[ram:CategoryCode = 'L']
func m25(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "L", rt.Eq) && func() bool {
		p236, ok := d.Parent(node)
		return ok && ((ix.Code(p236) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p236, 16), func(n237 rt.Node) iter.Seq[rt.Node] { return ix.Children(n237, 17) })), "true", rt.Eq))
	}())
}

func r25(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AF-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h33()) || rt.Exists(g.h34())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-04", Flag: "error", Message: "[BR-AF-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IGIC\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AF-07] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-07", Flag: "error", Message: "[BR-AF-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IGIC\" the Document level charge VAT rate (BT-103) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']/ram:CategoryTradeTax[ram:CategoryCode = 'M']
func m26(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "M", rt.Eq) && func() bool {
		p250, ok := d.Parent(node)
		return ok && ((ix.Code(p250) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p250, 16), func(n251 rt.Node) iter.Seq[rt.Node] { return ix.Children(n251, 17) })), "true", rt.Eq))
	}())
}

func r26(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AG-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h35()) || rt.Exists(g.h36())) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-04", Flag: "error", Message: "[BR-AG-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IPSI\" shall contain the Seller VAT Identifier (BT-31), the Seller Tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-AG-07] ram:RateApplicablePercent >= 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-07", Flag: "error", Message: "[BR-AG-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"IPSI\" the Document level charge VAT rate (BT-103) shall be 0 (zero) or greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']/ram:CategoryTradeTax[ram:CategoryCode = 'O']
func m27(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "O", rt.Eq) && func() bool {
		p264, ok := d.Parent(node)
		return ok && ((ix.Code(p264) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p264, 16), func(n265 rt.Node) iter.Seq[rt.Node] { return ix.Children(n265, 17) })), "true", rt.Eq))
	}())
}

func r27(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-04]  not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and not (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']) and not (//ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA'])
	if !((!rt.Exists(g.h37()) && !rt.Exists(g.h38())) && !rt.Exists(g.h39())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-04", Flag: "error", Message: "[BR-O-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Not subject to VAT\" shall not contain the Seller VAT identifier (BT-31), the Seller tax representative VAT identifier (BT-63) or the Buyer VAT identifier (BT-48).", Location: d.Location(c0)})
	}
	// [BR-O-07] not(ram:RateApplicablePercent)
	if !(!rt.Exists(ix.Children(c0, 6))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-07", Flag: "error", Message: "[BR-O-07]-A Document level charge (BG-21) where the VAT category code (BT-102) is \"Not subject to VAT\" shall not contain a Document level charge VAT rate (BT-103).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']/ram:CategoryTradeTax[ram:CategoryCode = 'S']
func m28(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "S", rt.Eq) && func() bool {
		p281, ok := d.Parent(node)
		return ok && ((ix.Code(p281) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p281, 16), func(n282 rt.Node) iter.Seq[rt.Node] { return ix.Children(n282, 17) })), "true", rt.Eq))
	}())
}

func r28(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-S-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h40()) || rt.Exists(g.h41())) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-04", Flag: "error", Message: "[BR-S-04]-An Invoice that contains a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Standard rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-S-07] ram:RateApplicablePercent > 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Gt)) {
		*out = append(*out, rt.ValidationError{ID: "BR-S-07", Flag: "error", Message: "[BR-S-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Standard rated\" the Document level charge VAT rate (BT-103) shall be greater than zero.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']/ram:CategoryTradeTax[ram:CategoryCode = 'Z']
func m29(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "Z", rt.Eq) && func() bool {
		p295, ok := d.Parent(node)
		return ok && ((ix.Code(p295) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p295, 16), func(n296 rt.Node) iter.Seq[rt.Node] { return ix.Children(n296, 17) })), "true", rt.Eq))
	}())
}

func r29(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-Z-04] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = ('VA', 'FC')] or /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID[@schemeID = 'VA']
	if !(rt.Exists(g.h42()) || rt.Exists(g.h43())) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-04", Flag: "error", Message: "[BR-Z-04]-An Invoice that contains a Document level charge where the Document level charge VAT category code (BT-102) is \"Zero rated\" shall contain the Seller VAT Identifier (BT-31), the Seller tax registration identifier (BT-32) and/or the Seller tax representative VAT identifier (BT-63).", Location: d.Location(c0)})
	}
	// [BR-Z-07] ram:RateApplicablePercent = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 6)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-Z-07", Flag: "error", Message: "[BR-Z-07]-In a Document level charge (BG-21) where the Document level charge VAT category code (BT-102) is \"Zero rated\" the Document level charge VAT rate (BT-103) shall be 0 (zero).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementHeaderMonetarySummation
func m30(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 37)
}

func r30(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-12] (ram:LineTotalAmount)
	if !(rt.Exists(ix.Children(c0, 38))) {
		*out = append(*out, rt.ValidationError{ID: "BR-12", Flag: "error", Message: "[BR-12]-An Invoice shall have the Sum of Invoice line net amount (BT-106).", Location: d.Location(c0)})
	}
	// [BR-13] (ram:TaxBasisTotalAmount)
	if !(rt.Exists(ix.Children(c0, 39))) {
		*out = append(*out, rt.ValidationError{ID: "BR-13", Flag: "error", Message: "[BR-13]-An Invoice shall have the Invoice total amount without VAT (BT-109).", Location: d.Location(c0)})
	}
	// [BR-14] (ram:GrandTotalAmount)
	if !(rt.Exists(ix.Children(c0, 40))) {
		*out = append(*out, rt.ValidationError{ID: "BR-14", Flag: "error", Message: "[BR-14]-An Invoice shall have the Invoice total amount with VAT (BT-112).", Location: d.Location(c0)})
	}
	// [BR-15] (ram:DuePayableAmount)
	if !(rt.Exists(ix.Children(c0, 41))) {
		*out = append(*out, rt.ValidationError{ID: "BR-15", Flag: "error", Message: "[BR-15]-An Invoice shall have the Amount due for payment (BT-115).", Location: d.Location(c0)})
	}
	// [BR-CO-11] (not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false'])and not (ram:AllowanceTotalAmount)) or ram:AllowanceTotalAmount = (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='false']/ram:ActualAmount)* 10 * 10 ) div 100)
	if !((!rt.Exists(g.h44()) && !rt.Exists(ix.Children(c0, 42))) || rt.AnyNum(d.Decs(ix.Children(c0, 42)), rt.Div(rt.Round(rt.Mul(rt.Mul(d.SumNodes(g.h45()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-11", Flag: "error", Message: "[BR-CO-11]-Sum of allowances on document level (BT-107) = Σ Document level allowance amount (BT-92).", Location: d.Location(c0)})
	}
	// [BR-CO-12] (not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true'])and not (ram:ChargeTotalAmount)) or (round (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:ChargeTotalAmount * 10 * 10) div 100)=  round(((round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator='true']/ram:ActualAmount)* 10 * 10 ) div 100) + (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedLogisticsServiceCharge/ram:AppliedAmount)* 10 * 10 ) div 100))*10*10) div 100
	if !((!rt.Exists(g.h46()) && !rt.Exists(ix.Children(c0, 43))) || rt.CmpNum(rt.Div(rt.Round(rt.Mul(rt.Mul(d.FirstDec(g.h47()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Add(rt.Div(rt.Round(rt.Mul(rt.Mul(d.SumNodes(g.h48()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Div(rt.Round(rt.Mul(rt.Mul(d.SumNodes(g.h49()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-12", Flag: "error", Message: "[BR-CO-12]-Sum of charges on document level (BT-108) = Σ Document level charge amount (BT-99).", Location: d.Location(c0)})
	}
	// [BR-CO-13] (xs:decimal(ram:TaxBasisTotalAmount[1]) = round((xs:decimal(ram:LineTotalAmount[1]) - xs:decimal(ram:AllowanceTotalAmount[1]) + xs:decimal(ram:ChargeTotalAmount[1])) * 10 * 10) div 100)     or ((xs:decimal(ram:TaxBasisTotalAmount[1]) = round((xs:decimal(ram:LineTotalAmount[1]) - xs:decimal(ram:AllowanceTotalAmount[1])) * 10 * 10) div 100) and not(ram:ChargeTotalAmount))     or ((xs:decimal(ram:TaxBasisTotalAmount[1]) = round((xs:decimal(ram:LineTotalAmount[1]) + xs:decimal(ram:ChargeTotalAmount[1])) * 10 * 10) div 100) and not(ram:AllowanceTotalAmount))     or ((xs:decimal(ram:TaxBasisTotalAmount[1]) = round((xs:decimal(ram:LineTotalAmount[1])) * 10 * 10) div 100) and not(ram:ChargeTotalAmount) and not(ram:AllowanceTotalAmount))
	if !(((rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 39), 0)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Add(rt.Sub(d.FirstDec(rt.Nth(ix.Children(c0, 38), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 42), 0))), d.FirstDec(rt.Nth(ix.Children(c0, 43), 0))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq) || (rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 39), 0)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Sub(d.FirstDec(rt.Nth(ix.Children(c0, 38), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 42), 0))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq) && !rt.Exists(ix.Children(c0, 43)))) || (rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 39), 0)), rt.Div(rt.Round(rt.Mul(rt.Mul(rt.Add(d.FirstDec(rt.Nth(ix.Children(c0, 38), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 43), 0))), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq) && !rt.Exists(ix.Children(c0, 42)))) || ((rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 39), 0)), rt.Div(rt.Round(rt.Mul(rt.Mul(d.FirstDec(rt.Nth(ix.Children(c0, 38), 0)), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq) && !rt.Exists(ix.Children(c0, 43))) && !rt.Exists(ix.Children(c0, 42)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-13", Flag: "error", Message: "[BR-CO-13]-Invoice total amount without VAT (BT-109) = Σ Invoice line net amount (BT-131) - Sum of allowances on document level (BT-107) + Sum of charges on document level (BT-108).", Location: d.Location(c0)})
	}
	// [BR-CO-15] every $Currency in /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode     satisfies     (     (     count(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount[@currencyID = $Currency]) = 1     and     xs:decimal((/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:GrandTotalAmount)[1])     =     round(     (     xs:decimal((/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxBasisTotalAmount)[1])     +     xs:decimal((/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount[@currencyID = $Currency])[1])     ) * 100     ) div 100     )     or     (     xs:decimal((/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:GrandTotalAmount)[1])     =     xs:decimal((/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxBasisTotalAmount)[1])     )     )
	if !(rt.All(g.h50(), func(v342 rt.Node) bool {
		return ((rt.CmpNum(rt.Count(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n348 rt.Node) iter.Seq[rt.Node] { return ix.Children(n348, 35) }), func(n349 rt.Node) iter.Seq[rt.Node] { return ix.Children(n349, 2) }), func(n350 rt.Node) iter.Seq[rt.Node] { return ix.Children(n350, 37) }), func(n351 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n351, 47), func(p352 rt.Node) bool {
				return rt.AnyStr(d.AttrSeq(p352, "", "currencyID"), d.StringValue(v342), rt.Eq)
			})
		})), rt.DecInt(1), rt.Eq) && rt.CmpNum(d.FirstDec(rt.Nth(g.h51(), 0)), rt.Div(rt.Round(rt.Mul(rt.Add(d.FirstDec(rt.Nth(g.h52(), 0)), d.FirstDec(rt.Nth(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(rt.Node(0), 34), func(n366 rt.Node) iter.Seq[rt.Node] { return ix.Children(n366, 35) }), func(n367 rt.Node) iter.Seq[rt.Node] { return ix.Children(n367, 2) }), func(n368 rt.Node) iter.Seq[rt.Node] { return ix.Children(n368, 37) }), func(n369 rt.Node) iter.Seq[rt.Node] {
			return rt.Filter(ix.Children(n369, 47), func(p370 rt.Node) bool {
				return rt.AnyStr(d.AttrSeq(p370, "", "currencyID"), d.StringValue(v342), rt.Eq)
			})
		}), 0))), rt.DecInt(100))), rt.DecInt(100)), rt.Eq)) || rt.CmpNum(d.FirstDec(rt.Nth(g.h53(), 0)), d.FirstDec(rt.Nth(g.h54(), 0)), rt.Eq))
	})) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-15", Flag: "error", Message: "[BR-CO-15]-Invoice total amount with VAT (BT-112) = Invoice total amount without VAT (BT-109) + Invoice total VAT amount (BT-110).", Location: d.Location(c0)})
	}
	// [BR-CO-16] (xs:decimal(ram:DuePayableAmount[1]) = xs:decimal(ram:GrandTotalAmount[1]) - xs:decimal(ram:TotalPrepaidAmount[1]) + xs:decimal(ram:RoundingAmount[1]))     or ((xs:decimal(ram:DuePayableAmount[1]) = xs:decimal(ram:GrandTotalAmount[1]) + xs:decimal(ram:RoundingAmount[1])) and not(ram:TotalPrepaidAmount))     or ((xs:decimal(ram:DuePayableAmount[1]) = xs:decimal(ram:GrandTotalAmount[1]) - xs:decimal(ram:TotalPrepaidAmount[1])) and not(ram:RoundingAmount))     or ((xs:decimal(ram:DuePayableAmount[1]) = xs:decimal(ram:GrandTotalAmount[1])) and not(ram:TotalPrepaidAmount) and not(ram:RoundingAmount))
	if !(((rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 41), 0)), rt.Add(rt.Sub(d.FirstDec(rt.Nth(ix.Children(c0, 40), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 48), 0))), d.FirstDec(rt.Nth(ix.Children(c0, 49), 0))), rt.Eq) || (rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 41), 0)), rt.Add(d.FirstDec(rt.Nth(ix.Children(c0, 40), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 49), 0))), rt.Eq) && !rt.Exists(ix.Children(c0, 48)))) || (rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 41), 0)), rt.Sub(d.FirstDec(rt.Nth(ix.Children(c0, 40), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 48), 0))), rt.Eq) && !rt.Exists(ix.Children(c0, 49)))) || ((rt.CmpNum(d.FirstDec(rt.Nth(ix.Children(c0, 41), 0)), d.FirstDec(rt.Nth(ix.Children(c0, 40), 0)), rt.Eq) && !rt.Exists(ix.Children(c0, 48))) && !rt.Exists(ix.Children(c0, 49)))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-16", Flag: "error", Message: "[BR-CO-16]-Amount due for payment (BT-115) = Invoice total amount with VAT (BT-112) -Paid amount (BT-113) +Rounding amount (BT-114).", Location: d.Location(c0)})
	}
	// [BR-DEC-09] string-length(substring-after(ram:LineTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 38)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-09", Flag: "error", Message: "[BR-DEC-09]-The allowed maximum number of decimals for the Sum of Invoice line net amount (BT-106) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-10] string-length(substring-after(ram:AllowanceTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 42)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-10", Flag: "error", Message: "[BR-DEC-10]-The allowed maximum number of decimals for the Sum of allowances on document level (BT-107) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-11] string-length(substring-after(ram:ChargeTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 43)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-11", Flag: "error", Message: "[BR-DEC-11]-The allowed maximum number of decimals for the Sum of charges on document level (BT-108) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-12] string-length(substring-after(ram:TaxBasisTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 39)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-12", Flag: "error", Message: "[BR-DEC-12]-The allowed maximum number of decimals for the Invoice total amount without VAT (BT-109) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-13] not(ram:TaxTotalAmount) or ram:TaxTotalAmount[(@currencyID =/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode and . = round(. * 100) div 100) or not (@currencyID =/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode)]
	if !(!rt.Exists(ix.Children(c0, 47)) || rt.Exists(rt.Filter(ix.Children(c0, 47), func(p379 rt.Node) bool {
		return ((rt.AnyStr2(d.AttrSeq(p379, "", "currencyID"), d.Strings(g.h55()), rt.Eq) && rt.CmpNum(d.NodeDec(p379), rt.Div(rt.Round(rt.Mul(d.NodeDec(p379), rt.DecInt(100))), rt.DecInt(100)), rt.Eq)) || !rt.AnyStr2(d.AttrSeq(p379, "", "currencyID"), d.Strings(g.h56()), rt.Eq))
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-13", Flag: "error", Message: "[BR-DEC-13]-The allowed maximum number of decimals for the Invoice total VAT amount (BT-110) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-14] string-length(substring-after(ram:GrandTotalAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 40)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-14", Flag: "error", Message: "[BR-DEC-14]-The allowed maximum number of decimals for the Invoice total amount with VAT (BT-112) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-15] not(ram:TaxTotalAmount) or ram:TaxTotalAmount[(@currencyID =/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode and . = round(. * 100) div 100) or not (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode)]
	if !(!rt.Exists(ix.Children(c0, 47)) || rt.Exists(rt.Filter(ix.Children(c0, 47), func(p386 rt.Node) bool {
		return ((rt.AnyStr2(d.AttrSeq(p386, "", "currencyID"), d.Strings(g.h57()), rt.Eq) && rt.CmpNum(d.NodeDec(p386), rt.Div(rt.Round(rt.Mul(d.NodeDec(p386), rt.DecInt(100))), rt.DecInt(100)), rt.Eq)) || !rt.Exists(g.h58()))
	}))) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-15", Flag: "error", Message: "[BR-DEC-15]-The allowed maximum number of decimals for the Invoice total VAT amount in accounting currency (BT-111) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-16] string-length(substring-after(ram:TotalPrepaidAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 48)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-16", Flag: "error", Message: "[BR-DEC-16]-The allowed maximum number of decimals for the Paid amount (BT-113) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-17] string-length(substring-after(ram:RoundingAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 49)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-17", Flag: "error", Message: "[BR-DEC-17]-The allowed maximum number of decimals for the Rounding amount (BT-114) is 2.", Location: d.Location(c0)})
	}
	// [BR-DEC-18] string-length(substring-after(ram:DuePayableAmount,'.'))<=2
	if !(rt.CmpNum(rt.StringLength(rt.SubstringAfter(d.FirstString(ix.Children(c0, 41)), ".")), rt.DecInt(2), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "BR-DEC-18", Flag: "error", Message: "[BR-DEC-18]-The allowed maximum number of decimals for the Amount due for payment (BT-115) is 2.", Location: d.Location(c0)})
	}
	// [BR-53] not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode) or (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode and (ram:TaxTotalAmount/@currencyID = /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode) and not(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode = /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode))
	if !(!rt.Exists(g.h59()) || ((rt.Exists(g.h60()) && rt.AnyStr2(rt.FlatMap(ix.Children(c0, 47), func(n399 rt.Node) iter.Seq[string] { return d.AttrSeq(n399, "", "currencyID") }), d.Strings(g.h61()), rt.Eq)) && !rt.AnyStr2(d.Strings(g.h62()), d.Strings(g.h63()), rt.Eq))) {
		*out = append(*out, rt.ValidationError{ID: "BR-53", Flag: "error", Message: "[BR-53]-If the VAT accounting currency code (BT-6) is present, then the Invoice total VAT amount in accounting currency (BT-111) shall be provided.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount[@currencyID=/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode]
func m31(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.AnyStr2(d.AttrSeq(node, "", "currencyID"), d.Strings(g.h64()), rt.Eq) && func() bool { p412, ok := d.Parent(node); return ok && (ix.Code(p412) == 37) }())
}

func r31(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-14] . = (round(sum(/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CalculatedAmount)*10*10)div 100)
	if !(rt.CmpNum(d.NodeDec(c0), rt.Div(rt.Round(rt.Mul(rt.Mul(d.SumNodes(g.h65()), rt.DecInt(10)), rt.DecInt(10))), rt.DecInt(100)), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-14", Flag: "error", Message: "[BR-CO-14]-Invoice total VAT amount (BT-110) = Σ VAT category tax amount (BT-117).", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementPaymentMeans
func m32(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return (ix.Code(node) == 51)
}

func r32(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-49] (ram:TypeCode)
	if !(rt.Exists(ix.Children(c0, 9))) {
		*out = append(*out, rt.ValidationError{ID: "BR-49", Flag: "error", Message: "[BR-49]-A Payment instruction (BG-16) shall specify the Payment means type code (BT-81).", Location: d.Location(c0)})
	}
	// [CII-SR-464] (ram:PayeeSpecifiedCreditorFinancialInstitution or ram:PayerSpecifiedDebtorFinancialInstitution) or (not(ram:PayeeSpecifiedCreditorFinancialInstitution) and not(ram:PayerSpecifiedDebtorFinancialInstitution))
	if !((rt.Exists(ix.Children(c0, 52)) || rt.Exists(ix.Children(c0, 53))) || (!rt.Exists(ix.Children(c0, 52)) && !rt.Exists(ix.Children(c0, 53)))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-464", Flag: "error", Message: "[CII-SR-464]-Only one BT-86 element is allowed on an invoice.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementPaymentMeans[ram:TypeCode='30' or ram:TypeCode='58']/ram:PayeePartyCreditorFinancialAccount
func m33(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 54) && func() bool {
		p417, ok := d.Parent(node)
		return ok && ((ix.Code(p417) == 51) && (rt.AnyStr(d.Strings(ix.Children(p417, 9)), "30", rt.Eq) || rt.AnyStr(d.Strings(ix.Children(p417, 9)), "58", rt.Eq)))
	}())
}

func r33(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-50] normalize-space(ram:IBANID) != '' or normalize-space(ram:ProprietaryID) != ''
	if !(rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 55))), "", rt.Ne) || rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(c0, 56))), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-50", Flag: "error", Message: "[BR-50]-A Payment account identifier (BT-84) shall be present if Credit transfer (BG-16) information is provided in the Invoice.", Location: d.Location(c0)})
	}
	// [BR-61] (ram:IBANID) or (ram:ProprietaryID)
	if !(rt.Exists(ix.Children(c0, 55)) || rt.Exists(ix.Children(c0, 56))) {
		*out = append(*out, rt.ValidationError{ID: "BR-61", Flag: "error", Message: "[BR-61]-If the Payment means type code (BT-81) means SEPA credit transfer, Local credit transfer or Non-SEPA international credit transfer, the Payment account identifier (BT-84) shall be present.", Location: d.Location(c0)})
	}
}

// contexte : //ram:SpecifiedTradeSettlementPaymentMeans[some $code in tokenize('30 58', '\s')  satisfies normalize-space(ram:TypeCode) = $code]
func m34(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 51) && rt.Any(rt.Tokenize("30 58", re0), func(v418 string) bool {
		return rt.CmpStr(rt.NormalizeSpace(d.FirstString(ix.Children(node, 9))), v418, rt.Eq)
	}))
}

func r34(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-470] (ram:PayeePartyCreditorFinancialAccount/ram:IBANID or ram:PayeePartyCreditorFinancialAccount/ram:ProprietaryID) and not(ram:PayeePartyCreditorFinancialAccount/ram:IBANID and ram:PayeePartyCreditorFinancialAccount/ram:ProprietaryID)
	if !((rt.Exists(rt.FlatMap(ix.Children(c0, 54), func(n419 rt.Node) iter.Seq[rt.Node] { return ix.Children(n419, 55) })) || rt.Exists(rt.FlatMap(ix.Children(c0, 54), func(n420 rt.Node) iter.Seq[rt.Node] { return ix.Children(n420, 56) }))) && !(rt.Exists(rt.FlatMap(ix.Children(c0, 54), func(n421 rt.Node) iter.Seq[rt.Node] { return ix.Children(n421, 55) })) && rt.Exists(rt.FlatMap(ix.Children(c0, 54), func(n422 rt.Node) iter.Seq[rt.Node] { return ix.Children(n422, 56) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-470", Flag: "error", Message: "[CII-SR-470]-Either the IBAN or a Proprietary ID (BT-84) shall be used.", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement
func m35(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool { p423, ok := d.Parent(node); return ok && (ix.Code(p423) == 35) }())
}

func r35(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-CO-18] ram:ApplicableTradeTax
	if !(rt.Exists(ix.Children(c0, 1))) {
		*out = append(*out, rt.ValidationError{ID: "BR-CO-18", Flag: "error", Message: "[BR-CO-18]-An Invoice shall at least have one VAT breakdown group (BG-23).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[. = 'AE']
func m36(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && rt.CmpStr(d.StringValue(node), "AE", rt.Eq) && func() bool {
		p424, ok := d.Parent(node)
		return ok && ((ix.Code(p424) == 1) && func() bool {
			p425, ok := d.Parent(p424)
			return ok && ((ix.Code(p425) == 2) && func() bool { p426, ok := d.Parent(p425); return ok && (ix.Code(p426) == 35) }())
		}())
	}())
}

func r36(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AE-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n427 rt.Node) iter.Seq[rt.Node] { return ix.Children(n427, 4) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-09", Flag: "error", Message: "[BR-AE-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Reverse charge\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-AE-10] (../ram:ExemptionReason) or (../ram:ExemptionReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n428 rt.Node) iter.Seq[rt.Node] { return ix.Children(n428, 10) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n429 rt.Node) iter.Seq[rt.Node] { return ix.Children(n429, 11) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AE-10", Flag: "error", Message: "[BR-AE-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"Reverse charge\" shall have a VAT exemption reason code (BT-121), meaning \"Reverse charge\" or the VAT exemption reason text (BT-120) \"Reverse charge\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[. = 'E']
func m37(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && rt.CmpStr(d.StringValue(node), "E", rt.Eq) && func() bool {
		p430, ok := d.Parent(node)
		return ok && ((ix.Code(p430) == 1) && func() bool {
			p431, ok := d.Parent(p430)
			return ok && ((ix.Code(p431) == 2) && func() bool { p432, ok := d.Parent(p431); return ok && (ix.Code(p432) == 35) }())
		}())
	}())
}

func r37(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-E-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n433 rt.Node) iter.Seq[rt.Node] { return ix.Children(n433, 4) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-09", Flag: "error", Message: "[BR-E-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) equals \"Exempt from VAT\" shall equal 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-E-10] (../ram:ExemptionReason) or (../ram:ExemptionReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n434 rt.Node) iter.Seq[rt.Node] { return ix.Children(n434, 10) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n435 rt.Node) iter.Seq[rt.Node] { return ix.Children(n435, 11) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-E-10", Flag: "error", Message: "[BR-E-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"Exempt from VAT\" shall have a VAT exemption reason code (BT-121) or a VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[. = 'G']
func m38(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && rt.CmpStr(d.StringValue(node), "G", rt.Eq) && func() bool {
		p436, ok := d.Parent(node)
		return ok && ((ix.Code(p436) == 1) && func() bool {
			p437, ok := d.Parent(p436)
			return ok && ((ix.Code(p437) == 2) && func() bool { p438, ok := d.Parent(p437); return ok && (ix.Code(p438) == 35) }())
		}())
	}())
}

func r38(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-G-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n439 rt.Node) iter.Seq[rt.Node] { return ix.Children(n439, 4) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-09", Flag: "error", Message: "[BR-G-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Export outside the EU\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-G-10] (../ram:ExemptionReason) or (../ram:ExemptionReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n440 rt.Node) iter.Seq[rt.Node] { return ix.Children(n440, 10) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n441 rt.Node) iter.Seq[rt.Node] { return ix.Children(n441, 11) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-G-10", Flag: "error", Message: "[BR-G-10]-A VAT Breakdown (BG-23) with the VAT Category code (BT-118) \"Export outside the EU\" shall have a VAT exemption reason code (BT-121), meaning \"Export outside the EU\" or the VAT exemption reason text (BT-120) \"Export outside the EU\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode[.= 'K']
func m39(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && rt.CmpStr(d.StringValue(node), "K", rt.Eq) && func() bool {
		p442, ok := d.Parent(node)
		return ok && ((ix.Code(p442) == 1) && func() bool {
			p443, ok := d.Parent(p442)
			return ok && ((ix.Code(p443) == 2) && func() bool { p444, ok := d.Parent(p443); return ok && (ix.Code(p444) == 35) }())
		}())
	}())
}

func r39(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-IC-09] ../ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(rt.FlatMap(d.ParentSeq(c0), func(n445 rt.Node) iter.Seq[rt.Node] { return ix.Children(n445, 4) })), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-09", Flag: "error", Message: "[BR-IC-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-IC-10] (../ram:ExemptionReason) or (../ram:ExemptionReasonCode)
	if !(rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n446 rt.Node) iter.Seq[rt.Node] { return ix.Children(n446, 10) })) || rt.Exists(rt.FlatMap(d.ParentSeq(c0), func(n447 rt.Node) iter.Seq[rt.Node] { return ix.Children(n447, 11) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-10", Flag: "error", Message: "[BR-IC-10]-A VAT Breakdown (BG-23) with the VAT Category code (BT-118) \"Intra-community supply\" shall have a VAT exemption reason code (BT-121), meaning \"Intra-community supply\" or the VAT exemption reason text (BT-120) \"Intra-community supply\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
	// [BR-IC-11] (/rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ActualDeliverySupplyChainEvent/ram:OccurrenceDateTime/udt:DateTimeString) or (../../ram:BillingSpecifiedPeriod/ram:StartDateTime) or (../../ram:BillingSpecifiedPeriod/ram:EndDateTime)
	if !((rt.Exists(g.h66()) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n453 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n453) }), func(n454 rt.Node) iter.Seq[rt.Node] { return ix.Children(n454, 12) }), func(n455 rt.Node) iter.Seq[rt.Node] { return ix.Children(n455, 15) }))) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(d.ParentSeq(c0), func(n456 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n456) }), func(n457 rt.Node) iter.Seq[rt.Node] { return ix.Children(n457, 12) }), func(n458 rt.Node) iter.Seq[rt.Node] { return ix.Children(n458, 13) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-11", Flag: "error", Message: "[BR-IC-11]-In an Invoice with a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" the Actual delivery date (BT-72) or the Invoicing period (BG-14) shall not be blank.", Location: d.Location(c0)})
	}
	// [BR-IC-12] /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty/ram:PostalTradeAddress/ram:CountryID
	if !(rt.Exists(g.h67())) {
		*out = append(*out, rt.ValidationError{ID: "BR-IC-12", Flag: "error", Message: "[BR-IC-12]-In an Invoice with a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Intra-community supply\" the Deliver to country code (BT-80) shall not be blank.", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'L']
func m40(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 1) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "L", rt.Eq) && func() bool {
		p464, ok := d.Parent(node)
		return ok && ((ix.Code(p464) == 2) && func() bool { p465, ok := d.Parent(p464); return ok && (ix.Code(p465) == 35) }())
	}())
}

func r40(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AF-09] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-09", Flag: "error", Message: "[BR-AF-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"IGIC\" shall equal the VAT category taxable amount (BT-116) multiplied by the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-AF-10] not(ram:ExemptionReason) and not (ram:ExemptionReasonCode)
	if !(!rt.Exists(ix.Children(c0, 10)) && !rt.Exists(ix.Children(c0, 11))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AF-10", Flag: "error", Message: "[BR-AF-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"IGIC\" shall not have a VAT exemption reason code (BT-121) or VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'M']
func m41(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 1) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "M", rt.Eq) && func() bool {
		p466, ok := d.Parent(node)
		return ok && ((ix.Code(p466) == 2) && func() bool { p467, ok := d.Parent(p466); return ok && (ix.Code(p467) == 35) }())
	}())
}

func r41(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-AG-09] true()
	if !(true) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-09", Flag: "error", Message: "[BR-AG-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where VAT category code (BT-118) is \"IPSI\" shall equal the VAT category taxable amount (BT-116) multiplied by the VAT category rate (BT-119).", Location: d.Location(c0)})
	}
	// [BR-AG-10] not(ram:ExemptionReason) and not (ram:ExemptionReasonCode)
	if !(!rt.Exists(ix.Children(c0, 10)) && !rt.Exists(ix.Children(c0, 11))) {
		*out = append(*out, rt.ValidationError{ID: "BR-AG-10", Flag: "error", Message: "[BR-AG-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \"IPSI\" shall not have a VAT exemption reason code (BT-121) or VAT exemption reason text (BT-120).", Location: d.Location(c0)})
	}
}

// contexte : //rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax[ram:CategoryCode = 'O']
func m42(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 1) && rt.AnyStr(d.Strings(ix.Children(node, 5)), "O", rt.Eq) && func() bool {
		p468, ok := d.Parent(node)
		return ok && ((ix.Code(p468) == 2) && func() bool { p469, ok := d.Parent(p468); return ok && (ix.Code(p469) == 35) }())
	}())
}

func r42(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-O-09] ram:CalculatedAmount = 0
	if !(rt.AnyNum(d.Decs(ix.Children(c0, 4)), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-09", Flag: "error", Message: "[BR-O-09]-The VAT category tax amount (BT-117) in a VAT breakdown (BG-23) where the VAT category code (BT-118) is \"Not subject to VAT\" shall be 0 (zero).", Location: d.Location(c0)})
	}
	// [BR-O-10] (ram:ExemptionReason) or (ram:ExemptionReasonCode)
	if !(rt.Exists(ix.Children(c0, 10)) || rt.Exists(ix.Children(c0, 11))) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-10", Flag: "error", Message: "[BR-O-10]-A VAT Breakdown (BG-23) with VAT Category code (BT-118) \" Not subject to VAT\" shall have a VAT exemption reason code (BT-121), meaning \" Not subject to VAT\" or a VAT exemption reason text (BT-120) \" Not subject to VAT\" (or the equivalent standard text in another language).", Location: d.Location(c0)})
	}
	// [BR-O-11] not(//ram:ApplicableTradeTax[ram:CategoryCode != 'O'])
	if !(!rt.Exists(g.h68())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-11", Flag: "error", Message: "[BR-O-11]-An Invoice that contains a VAT breakdown group (BG-23) with a VAT category code (BT-118) \"Not subject to VAT\" shall not contain other VAT breakdown groups (BG-23).", Location: d.Location(c0)})
	}
	// [BR-O-13] not(//ram:CategoryTradeTax[ram:CategoryCode != 'O'])
	if !(!rt.Exists(g.h69())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-13", Flag: "error", Message: "[BR-O-13]-An Invoice that contains a VAT breakdown group (BG-23) with a VAT category code (BT-118) \"Not subject to VAT\" shall not contain Document level allowances (BG-20) where Document level allowance VAT category code (BT-95) is not \"Not subject to VAT\".", Location: d.Location(c0)})
	}
	// [BR-O-14] not(//ram:CategoryTradeTax[ram:CategoryCode != 'O'])
	if !(!rt.Exists(g.h70())) {
		*out = append(*out, rt.ValidationError{ID: "BR-O-14", Flag: "error", Message: "[BR-O-14]-An Invoice that contains a VAT breakdown group (BG-23) with a VAT category code (BT-118) \"Not subject to VAT\" shall not contain Document level charges (BG-21) where Document level charge VAT category code (BT-102) is not \"Not subject to VAT\".", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice
func m43(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 34) && func() bool { p473, ok := d.Parent(node); return ok && (p473 == 0) }())
}

func r43(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-01] (rsm:ExchangedDocumentContext/ram:GuidelineSpecifiedDocumentContextParameter/ram:ID != '')
	if !(rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(c0, 61), func(n474 rt.Node) iter.Seq[rt.Node] { return ix.Children(n474, 62) }), func(n475 rt.Node) iter.Seq[rt.Node] { return ix.Children(n475, 26) })), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-01", Flag: "error", Message: "[BR-01]-An Invoice shall have a Specification identifier (BT-24).", Location: d.Location(c0)})
	}
	// [BR-02] (rsm:ExchangedDocument/ram:ID !='')
	if !(rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 63), func(n476 rt.Node) iter.Seq[rt.Node] { return ix.Children(n476, 26) })), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-02", Flag: "error", Message: "[BR-02]-An Invoice shall have an Invoice number (BT-1).", Location: d.Location(c0)})
	}
	// [BR-03] (rsm:ExchangedDocument/ram:IssueDateTime/udt:DateTimeString[@format='102']!='')
	if !(rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(c0, 63), func(n477 rt.Node) iter.Seq[rt.Node] { return ix.Children(n477, 64) }), func(n478 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(ix.Children(n478, 14), func(p479 rt.Node) bool { return rt.AnyStr(d.AttrSeq(p479, "", "format"), "102", rt.Eq) })
	})), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-03", Flag: "error", Message: "[BR-03]-An Invoice shall have an Invoice issue date (BT-2).", Location: d.Location(c0)})
	}
	// [BR-04] (rsm:ExchangedDocument/ram:TypeCode!='')
	if !(rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(c0, 63), func(n480 rt.Node) iter.Seq[rt.Node] { return ix.Children(n480, 9) })), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-04", Flag: "error", Message: "[BR-04]-An Invoice shall have an Invoice type code (BT-3).", Location: d.Location(c0)})
	}
	// [BR-05] (rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode!='')
	if !(rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(c0, 35), func(n481 rt.Node) iter.Seq[rt.Node] { return ix.Children(n481, 2) }), func(n482 rt.Node) iter.Seq[rt.Node] { return ix.Children(n482, 46) })), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-05", Flag: "error", Message: "[BR-05]-An Invoice shall have an Invoice currency code (BT-5).", Location: d.Location(c0)})
	}
	// [BR-06] (rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:Name!='')
	if !(rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 35), func(n483 rt.Node) iter.Seq[rt.Node] { return ix.Children(n483, 36) }), func(n484 rt.Node) iter.Seq[rt.Node] { return ix.Children(n484, 25) }), func(n485 rt.Node) iter.Seq[rt.Node] { return ix.Children(n485, 24) })), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-06", Flag: "error", Message: "[BR-06]-An Invoice shall contain the Seller name (BT-27).", Location: d.Location(c0)})
	}
	// [BR-07] (rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:Name!='')
	if !(rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 35), func(n486 rt.Node) iter.Seq[rt.Node] { return ix.Children(n486, 36) }), func(n487 rt.Node) iter.Seq[rt.Node] { return ix.Children(n487, 33) }), func(n488 rt.Node) iter.Seq[rt.Node] { return ix.Children(n488, 24) })), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-07", Flag: "error", Message: "[BR-07]-An Invoice shall contain the Buyer name (BT-44).", Location: d.Location(c0)})
	}
	// [BR-08] //ram:SellerTradeParty/ram:PostalTradeAddress
	if !(rt.Exists(g.h71())) {
		*out = append(*out, rt.ValidationError{ID: "BR-08", Flag: "error", Message: "[BR-08]-An Invoice shall contain the Seller postal address (BG-5).", Location: d.Location(c0)})
	}
	// [BR-09] //ram:SellerTradeParty/ram:PostalTradeAddress/ram:CountryID!=''
	if !(rt.AnyStr(d.Strings(g.h72()), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-09", Flag: "error", Message: "[BR-09]-The Seller postal address (BG-5) shall contain a Seller country code (BT-40).", Location: d.Location(c0)})
	}
	// [BR-10] //ram:BuyerTradeParty/ram:PostalTradeAddress
	if !(rt.Exists(g.h73())) {
		*out = append(*out, rt.ValidationError{ID: "BR-10", Flag: "error", Message: "[BR-10]-An Invoice shall contain the Buyer postal address (BG-8).", Location: d.Location(c0)})
	}
	// [BR-11] //ram:BuyerTradeParty/ram:PostalTradeAddress/ram:CountryID!=''
	if !(rt.AnyStr(d.Strings(g.h74()), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-11", Flag: "error", Message: "[BR-11]-The Buyer postal address shall contain a Buyer country code (BT-55).", Location: d.Location(c0)})
	}
	// [BR-62] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication[1]/ram:URIID/@schemeID) != '' or not (rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication)
	if !(rt.CmpStr(rt.NormalizeSpace(rt.FirstStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 35), func(n495 rt.Node) iter.Seq[rt.Node] { return ix.Children(n495, 36) }), func(n496 rt.Node) iter.Seq[rt.Node] { return ix.Children(n496, 25) }), func(n497 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n497, 65), 0) }), func(n498 rt.Node) iter.Seq[rt.Node] { return ix.Children(n498, 66) }), func(n499 rt.Node) iter.Seq[string] { return d.AttrSeq(n499, "", "schemeID") }))), "", rt.Ne) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 35), func(n500 rt.Node) iter.Seq[rt.Node] { return ix.Children(n500, 36) }), func(n501 rt.Node) iter.Seq[rt.Node] { return ix.Children(n501, 25) }), func(n502 rt.Node) iter.Seq[rt.Node] { return ix.Children(n502, 65) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-62", Flag: "error", Message: "[BR-62]-The Seller electronic address (BT-34) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
	// [BR-63] normalize-space(rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication[1]/ram:URIID/@schemeID) != '' or not (rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication)
	if !(rt.CmpStr(rt.NormalizeSpace(rt.FirstStr(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 35), func(n503 rt.Node) iter.Seq[rt.Node] { return ix.Children(n503, 36) }), func(n504 rt.Node) iter.Seq[rt.Node] { return ix.Children(n504, 33) }), func(n505 rt.Node) iter.Seq[rt.Node] { return rt.Nth(ix.Children(n505, 65), 0) }), func(n506 rt.Node) iter.Seq[rt.Node] { return ix.Children(n506, 66) }), func(n507 rt.Node) iter.Seq[string] { return d.AttrSeq(n507, "", "schemeID") }))), "", rt.Ne) || !rt.Exists(rt.FlatMap(rt.FlatMap(rt.FlatMap(ix.Children(c0, 35), func(n508 rt.Node) iter.Seq[rt.Node] { return ix.Children(n508, 36) }), func(n509 rt.Node) iter.Seq[rt.Node] { return ix.Children(n509, 33) }), func(n510 rt.Node) iter.Seq[rt.Node] { return ix.Children(n510, 65) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-63", Flag: "error", Message: "[BR-63]-The Buyer electronic address (BT-49) shall have a Scheme identifier.", Location: d.Location(c0)})
	}
	// [CII-SR-467] count(//ram:SpecifiedTradeSettlementPaymentMeans/ram:TypeCode[normalize-space(.) != normalize-space((//ram:SpecifiedTradeSettlementPaymentMeans/ram:TypeCode)[1])]) = 0
	if !(rt.CmpNum(rt.Count(g.h75()), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-467", Flag: "error", Message: "[CII-SR-467] - All Payment means type codes (BT-81) shall have the same value across all SpecifiedTradeSettlementPaymentMeans.", Location: d.Location(c0)})
	}
	// [CII-SR-468] count(//ram:SpecifiedTradeSettlementPaymentMeans/ram:Information[normalize-space(.) != normalize-space((//ram:SpecifiedTradeSettlementPaymentMeans/ram:Information)[1])]) = 0
	if !(rt.CmpNum(rt.Count(g.h76()), rt.DecInt(0), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-468", Flag: "error", Message: "[CII-SR-468] - All Payment means texts (BT-82) shall have the same value across all SpecifiedTradeSettlementPaymentMeans.", Location: d.Location(c0)})
	}
	// [CII-SR-469] count(//ram:ApplicableHeaderTradeSettlement/ram:PaymentReference) <= 1
	if !(rt.CmpNum(rt.Count(g.h77()), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-469", Flag: "error", Message: "[CII-SR-469] - Payment reference (BT-83) shall occur at most once in the document.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement
func m44(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 36) && func() bool {
		p518, ok := d.Parent(node)
		return ok && ((ix.Code(p518) == 35) && func() bool {
			p519, ok := d.Parent(p518)
			return ok && ((ix.Code(p519) == 34) && func() bool { p520, ok := d.Parent(p519); return ok && (p520 == 0) }())
		}())
	}())
}

func r44(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [CII-SR-465] not(ram:SellerTradeParty/ram:DefinedTradeContact/ram:PersonName and ram:SellerTradeParty/ram:DefinedTradeContact/ram:DepartmentName)
	if !(!(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 25), func(n521 rt.Node) iter.Seq[rt.Node] { return ix.Children(n521, 69) }), func(n522 rt.Node) iter.Seq[rt.Node] { return ix.Children(n522, 70) })) && rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 25), func(n523 rt.Node) iter.Seq[rt.Node] { return ix.Children(n523, 69) }), func(n524 rt.Node) iter.Seq[rt.Node] { return ix.Children(n524, 71) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-465", Flag: "error", Message: "[CII-SR-465]-Only one BT-41 element is allowed on an invoice.", Location: d.Location(c0)})
	}
	// [CII-SR-466] not(ram:BuyerTradeParty/ram:DefinedTradeContact/ram:PersonName and ram:BuyerTradeParty/ram:DefinedTradeContact/ram:DepartmentName)
	if !(!(rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 33), func(n525 rt.Node) iter.Seq[rt.Node] { return ix.Children(n525, 69) }), func(n526 rt.Node) iter.Seq[rt.Node] { return ix.Children(n526, 70) })) && rt.Exists(rt.FlatMap(rt.FlatMap(ix.Children(c0, 33), func(n527 rt.Node) iter.Seq[rt.Node] { return ix.Children(n527, 69) }), func(n528 rt.Node) iter.Seq[rt.Node] { return ix.Children(n528, 71) })))) {
		*out = append(*out, rt.ValidationError{ID: "CII-SR-466", Flag: "error", Message: "[CII-SR-466]-Only one BT-56 element is allowed on an invoice.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000027] count(ram:SellerTradeParty)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 25)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000027", Flag: "error", Message: "Element 'ram:SellerTradeParty' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000028] count(ram:BuyerTradeParty)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 33)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000028", Flag: "error", Message: "Element 'ram:BuyerTradeParty' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery
func m45(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 57) && func() bool {
		p529, ok := d.Parent(node)
		return ok && ((ix.Code(p529) == 35) && func() bool {
			p530, ok := d.Parent(p529)
			return ok && ((ix.Code(p530) == 34) && func() bool { p531, ok := d.Parent(p530); return ok && (p531 == 0) }())
		}())
	}())
}

func r45(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-57] (ram:ShipToTradeParty/ram:PostalTradeAddress and ram:ShipToTradeParty/ram:PostalTradeAddress/ram:CountryID!='') or not (ram:ShipToTradeParty/ram:PostalTradeAddress)
	if !((rt.Exists(rt.FlatMap(ix.Children(c0, 60), func(n532 rt.Node) iter.Seq[rt.Node] { return ix.Children(n532, 29) })) && rt.AnyStr(d.Strings(rt.FlatMap(rt.FlatMap(ix.Children(c0, 60), func(n533 rt.Node) iter.Seq[rt.Node] { return ix.Children(n533, 29) }), func(n534 rt.Node) iter.Seq[rt.Node] { return ix.Children(n534, 30) })), "", rt.Ne)) || !rt.Exists(rt.FlatMap(ix.Children(c0, 60), func(n535 rt.Node) iter.Seq[rt.Node] { return ix.Children(n535, 29) }))) {
		*out = append(*out, rt.ValidationError{ID: "BR-57", Flag: "error", Message: "[BR-57]-Each Deliver to address (BG-15) shall contain a Deliver to country code (BT-80).", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceReferencedDocument
func m46(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 72) && func() bool {
		p536, ok := d.Parent(node)
		return ok && ((ix.Code(p536) == 2) && func() bool {
			p537, ok := d.Parent(p536)
			return ok && ((ix.Code(p537) == 35) && func() bool {
				p538, ok := d.Parent(p537)
				return ok && ((ix.Code(p538) == 34) && func() bool { p539, ok := d.Parent(p538); return ok && (p539 == 0) }())
			}())
		}())
	}())
}

func r46(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [BR-55] (ram:IssuerAssignedID!='')
	if !(rt.AnyStr(d.Strings(ix.Children(c0, 73)), "", rt.Ne)) {
		*out = append(*out, rt.ValidationError{ID: "BR-55", Flag: "error", Message: "[BR-55]-Each Preceding Invoice reference (BG-3) shall contain a Preceding Invoice reference (BT-25).", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000415] count(ram:IssuerAssignedID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 73)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000415", Flag: "error", Message: "Element 'ram:IssuerAssignedID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocument
func m47(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 63) && func() bool {
		p540, ok := d.Parent(node)
		return ok && ((ix.Code(p540) == 34) && func() bool { p541, ok := d.Parent(p540); return ok && (p541 == 0) }())
	}())
}

func r47(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000019] count(ram:ID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 26)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000019", Flag: "error", Message: "Element 'ram:ID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000020] count(ram:TypeCode)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000020", Flag: "error", Message: "Element 'ram:TypeCode' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:ID
func m48(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p542, ok := d.Parent(node)
		return ok && ((ix.Code(p542) == 63) && func() bool {
			p543, ok := d.Parent(p542)
			return ok && ((ix.Code(p543) == 34) && func() bool { p544, ok := d.Parent(p543); return ok && (p544 == 0) }())
		}())
	}())
}

func r48(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:IncludedNote
func m49(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 74) && func() bool {
		p545, ok := d.Parent(node)
		return ok && ((ix.Code(p545) == 63) && func() bool {
			p546, ok := d.Parent(p545)
			return ok && ((ix.Code(p546) == 34) && func() bool { p547, ok := d.Parent(p546); return ok && (p547 == 0) }())
		}())
	}())
}

func r49(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000160] count(ram:Content)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 75)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000160", Flag: "error", Message: "Element 'ram:Content' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000161] count(ram:SubjectCode)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 76)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000161", Flag: "error", Message: "Element 'ram:SubjectCode' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:IncludedNote/ram:SubjectCode
func m50(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 76) && func() bool {
		p548, ok := d.Parent(node)
		return ok && ((ix.Code(p548) == 74) && func() bool {
			p549, ok := d.Parent(p548)
			return ok && ((ix.Code(p549) == 63) && func() bool {
				p550, ok := d.Parent(p549)
				return ok && ((ix.Code(p550) == 34) && func() bool { p551, ok := d.Parent(p550); return ok && (p551 == 0) }())
			}())
		}())
	}())
}

func r50(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue4 := .
	v_codeValue4 := c0
	_ = v_codeValue4
	// [FX-SCH-A-000162] string-length($codeValue4)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=4]/enumeration[@value=$codeValue4]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue4)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x552 rt.Node) bool { return extDoc0().IsName(x552, "", "codedb") }), func(n553 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n553), func(x554 rt.Node) bool { return extDoc0().IsName(x554, "", "cl") }), func(p555 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p555, "", "id")), rt.DecInt(4), rt.Eq)
		})
	}), func(n556 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n556), func(x557 rt.Node) bool { return extDoc0().IsName(x557, "", "enumeration") }), func(p558 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p558, "", "value"), d.StringValue(v_codeValue4), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000162", Flag: "error", Message: "Value of 'ram:SubjectCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:IssueDateTime/udt:DateTimeString
func m51(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool {
		p559, ok := d.Parent(node)
		return ok && ((ix.Code(p559) == 64) && func() bool {
			p560, ok := d.Parent(p559)
			return ok && ((ix.Code(p560) == 63) && func() bool {
				p561, ok := d.Parent(p560)
				return ok && ((ix.Code(p561) == 34) && func() bool { p562, ok := d.Parent(p561); return ok && (p562 == 0) }())
			}())
		}())
	}())
}

func r51(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue3 := @format
	v_codeValue3 := d.AttrSeq(c0, "", "format")
	_ = v_codeValue3
	// [FX-SCH-A-000021] @format
	if !(rt.Exists(d.AttrSeq(c0, "", "format"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000021", Flag: "error", Message: "Attribute '@format' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000416] string-length($codeValue3)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=3]/enumeration[@value=$codeValue3]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue3)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x563 rt.Node) bool { return extDoc0().IsName(x563, "", "codedb") }), func(n564 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n564), func(x565 rt.Node) bool { return extDoc0().IsName(x565, "", "cl") }), func(p566 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p566, "", "id")), rt.DecInt(3), rt.Eq)
		})
	}), func(n567 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n567), func(x568 rt.Node) bool { return extDoc0().IsName(x568, "", "enumeration") }), func(p569 rt.Node) bool { return rt.AnyStr2(extDoc0().AttrSeq(p569, "", "value"), v_codeValue3, rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000416", Flag: "error", Message: "Value of '@format' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocument/ram:TypeCode
func m52(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p570, ok := d.Parent(node)
		return ok && ((ix.Code(p570) == 63) && func() bool {
			p571, ok := d.Parent(p570)
			return ok && ((ix.Code(p571) == 34) && func() bool { p572, ok := d.Parent(p571); return ok && (p572 == 0) }())
		}())
	}())
}

func r52(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue2 := .
	v_codeValue2 := c0
	_ = v_codeValue2
	// [FX-SCH-A-000417] string-length($codeValue2)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=2]/enumeration[@value=$codeValue2]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue2)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x573 rt.Node) bool { return extDoc0().IsName(x573, "", "codedb") }), func(n574 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n574), func(x575 rt.Node) bool { return extDoc0().IsName(x575, "", "cl") }), func(p576 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p576, "", "id")), rt.DecInt(2), rt.Eq)
		})
	}), func(n577 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n577), func(x578 rt.Node) bool { return extDoc0().IsName(x578, "", "enumeration") }), func(p579 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p579, "", "value"), d.StringValue(v_codeValue2), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000417", Flag: "error", Message: "Value of 'ram:TypeCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocumentContext
func m53(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 61) && func() bool {
		p580, ok := d.Parent(node)
		return ok && ((ix.Code(p580) == 34) && func() bool { p581, ok := d.Parent(p580); return ok && (p581 == 0) }())
	}())
}

func r53(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000024] count(ram:BusinessProcessSpecifiedDocumentContextParameter)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 77)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000024", Flag: "error", Message: "Element 'ram:BusinessProcessSpecifiedDocumentContextParameter' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000025] count(ram:GuidelineSpecifiedDocumentContextParameter)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 62)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000025", Flag: "error", Message: "Element 'ram:GuidelineSpecifiedDocumentContextParameter' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocumentContext/ram:BusinessProcessSpecifiedDocumentContextParameter
func m54(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 77) && func() bool {
		p582, ok := d.Parent(node)
		return ok && ((ix.Code(p582) == 61) && func() bool {
			p583, ok := d.Parent(p582)
			return ok && ((ix.Code(p583) == 34) && func() bool { p584, ok := d.Parent(p583); return ok && (p584 == 0) }())
		}())
	}())
}

func r54(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000406] count(ram:ID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 26)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000406", Flag: "error", Message: "Element 'ram:ID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocumentContext/ram:BusinessProcessSpecifiedDocumentContextParameter/ram:ID
func m55(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p585, ok := d.Parent(node)
		return ok && ((ix.Code(p585) == 77) && func() bool {
			p586, ok := d.Parent(p585)
			return ok && ((ix.Code(p586) == 61) && func() bool {
				p587, ok := d.Parent(p586)
				return ok && ((ix.Code(p587) == 34) && func() bool { p588, ok := d.Parent(p587); return ok && (p588 == 0) }())
			}())
		}())
	}())
}

func r55(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocumentContext/ram:GuidelineSpecifiedDocumentContextParameter
func m56(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 62) && func() bool {
		p589, ok := d.Parent(node)
		return ok && ((ix.Code(p589) == 61) && func() bool {
			p590, ok := d.Parent(p589)
			return ok && ((ix.Code(p590) == 34) && func() bool { p591, ok := d.Parent(p590); return ok && (p591 == 0) }())
		}())
	}())
}

func r56(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000407] count(ram:ID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 26)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000407", Flag: "error", Message: "Element 'ram:ID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:ExchangedDocumentContext/ram:GuidelineSpecifiedDocumentContextParameter/ram:ID
func m57(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p592, ok := d.Parent(node)
		return ok && ((ix.Code(p592) == 62) && func() bool {
			p593, ok := d.Parent(p592)
			return ok && ((ix.Code(p593) == 61) && func() bool {
				p594, ok := d.Parent(p593)
				return ok && ((ix.Code(p594) == 34) && func() bool { p595, ok := d.Parent(p594); return ok && (p595 == 0) }())
			}())
		}())
	}())
}

func r57(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue1 := .
	v_codeValue1 := c0
	_ = v_codeValue1
	// [FX-SCH-A-000418] string-length($codeValue1)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=1]/enumeration[@value=$codeValue1]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue1)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x596 rt.Node) bool { return extDoc0().IsName(x596, "", "codedb") }), func(n597 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n597), func(x598 rt.Node) bool { return extDoc0().IsName(x598, "", "cl") }), func(p599 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p599, "", "id")), rt.DecInt(1), rt.Eq)
		})
	}), func(n600 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n600), func(x601 rt.Node) bool { return extDoc0().IsName(x601, "", "enumeration") }), func(p602 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p602, "", "value"), d.StringValue(v_codeValue1), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000418", Flag: "error", Message: "Value of 'ram:ID' is not allowed.", Location: d.Location(c0)})
	}
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerOrderReferencedDocument
func m58(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 78) && func() bool {
		p603, ok := d.Parent(node)
		return ok && ((ix.Code(p603) == 36) && func() bool {
			p604, ok := d.Parent(p603)
			return ok && ((ix.Code(p604) == 35) && func() bool {
				p605, ok := d.Parent(p604)
				return ok && ((ix.Code(p605) == 34) && func() bool { p606, ok := d.Parent(p605); return ok && (p606 == 0) }())
			}())
		}())
	}())
}

func r58(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000029] count(ram:IssuerAssignedID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 73)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000029", Flag: "error", Message: "Element 'ram:IssuerAssignedID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerOrderReferencedDocument/ram:FormattedIssueDateTime
func m59(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 79) && func() bool {
		p607, ok := d.Parent(node)
		return ok && ((ix.Code(p607) == 78) && func() bool {
			p608, ok := d.Parent(p607)
			return ok && ((ix.Code(p608) == 36) && func() bool {
				p609, ok := d.Parent(p608)
				return ok && ((ix.Code(p609) == 35) && func() bool {
					p610, ok := d.Parent(p609)
					return ok && ((ix.Code(p610) == 34) && func() bool { p611, ok := d.Parent(p610); return ok && (p611 == 0) }())
				}())
			}())
		}())
	}())
}

func r59(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:FormattedIssueDateTime' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerOrderReferencedDocument/ram:IssuerAssignedID
func m60(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 73) && func() bool {
		p612, ok := d.Parent(node)
		return ok && ((ix.Code(p612) == 78) && func() bool {
			p613, ok := d.Parent(p612)
			return ok && ((ix.Code(p613) == 36) && func() bool {
				p614, ok := d.Parent(p613)
				return ok && ((ix.Code(p614) == 35) && func() bool {
					p615, ok := d.Parent(p614)
					return ok && ((ix.Code(p615) == 34) && func() bool { p616, ok := d.Parent(p615); return ok && (p616 == 0) }())
				}())
			}())
		}())
	}())
}

func r60(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty
func m61(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 33) && func() bool {
		p617, ok := d.Parent(node)
		return ok && ((ix.Code(p617) == 36) && func() bool {
			p618, ok := d.Parent(p617)
			return ok && ((ix.Code(p618) == 35) && func() bool {
				p619, ok := d.Parent(p618)
				return ok && ((ix.Code(p619) == 34) && func() bool { p620, ok := d.Parent(p619); return ok && (p620 == 0) }())
			}())
		}())
	}())
}

func r61(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000163] count(ram:ID)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 26)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000163", Flag: "error", Message: "Element 'ram:ID' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000164] count(ram:GlobalID)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 32)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000164", Flag: "error", Message: "Element 'ram:GlobalID' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000030] count(ram:Name)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 24)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000030", Flag: "error", Message: "Element 'ram:Name' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000419] count(ram:PostalTradeAddress)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 29)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000419", Flag: "error", Message: "Element 'ram:PostalTradeAddress' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000165] count(ram:URIUniversalCommunication)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 65)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000165", Flag: "error", Message: "Element 'ram:URIUniversalCommunication' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000166] count(ram:SpecifiedTaxRegistration)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 31)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000166", Flag: "error", Message: "Element 'ram:SpecifiedTaxRegistration' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:GlobalID
func m62(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 32) && func() bool {
		p621, ok := d.Parent(node)
		return ok && ((ix.Code(p621) == 33) && func() bool {
			p622, ok := d.Parent(p621)
			return ok && ((ix.Code(p622) == 36) && func() bool {
				p623, ok := d.Parent(p622)
				return ok && ((ix.Code(p623) == 35) && func() bool {
					p624, ok := d.Parent(p623)
					return ok && ((ix.Code(p624) == 34) && func() bool { p625, ok := d.Parent(p624); return ok && (p625 == 0) }())
				}())
			}())
		}())
	}())
}

func r62(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue5 := @schemeID
	v_codeValue5 := d.AttrSeq(c0, "", "schemeID")
	_ = v_codeValue5
	// [FX-SCH-A-000420] @schemeID
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000420", Flag: "error", Message: "Attribute '@schemeID' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000421] string-length($codeValue5)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=5]/enumeration[@value=$codeValue5]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue5)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x626 rt.Node) bool { return extDoc0().IsName(x626, "", "codedb") }), func(n627 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n627), func(x628 rt.Node) bool { return extDoc0().IsName(x628, "", "cl") }), func(p629 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p629, "", "id")), rt.DecInt(5), rt.Eq)
		})
	}), func(n630 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n630), func(x631 rt.Node) bool { return extDoc0().IsName(x631, "", "enumeration") }), func(p632 rt.Node) bool { return rt.AnyStr2(extDoc0().AttrSeq(p632, "", "value"), v_codeValue5, rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000421", Flag: "error", Message: "Value of '@schemeID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:ID
func m63(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p633, ok := d.Parent(node)
		return ok && ((ix.Code(p633) == 33) && func() bool {
			p634, ok := d.Parent(p633)
			return ok && ((ix.Code(p634) == 36) && func() bool {
				p635, ok := d.Parent(p634)
				return ok && ((ix.Code(p635) == 35) && func() bool {
					p636, ok := d.Parent(p635)
					return ok && ((ix.Code(p636) == 34) && func() bool { p637, ok := d.Parent(p636); return ok && (p637 == 0) }())
				}())
			}())
		}())
	}())
}

func r63(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:PostalTradeAddress
func m64(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 29) && func() bool {
		p638, ok := d.Parent(node)
		return ok && ((ix.Code(p638) == 33) && func() bool {
			p639, ok := d.Parent(p638)
			return ok && ((ix.Code(p639) == 36) && func() bool {
				p640, ok := d.Parent(p639)
				return ok && ((ix.Code(p640) == 35) && func() bool {
					p641, ok := d.Parent(p640)
					return ok && ((ix.Code(p641) == 34) && func() bool { p642, ok := d.Parent(p641); return ok && (p642 == 0) }())
				}())
			}())
		}())
	}())
}

func r64(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000422] count(ram:CountryID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 30)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000422", Flag: "error", Message: "Element 'ram:CountryID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000167] count(ram:CountrySubDivisionName)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 80)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000167", Flag: "error", Message: "Element 'ram:CountrySubDivisionName' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:PostalTradeAddress/ram:CountryID
func m65(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 30) && func() bool {
		p643, ok := d.Parent(node)
		return ok && ((ix.Code(p643) == 29) && func() bool {
			p644, ok := d.Parent(p643)
			return ok && ((ix.Code(p644) == 33) && func() bool {
				p645, ok := d.Parent(p644)
				return ok && ((ix.Code(p645) == 36) && func() bool {
					p646, ok := d.Parent(p645)
					return ok && ((ix.Code(p646) == 35) && func() bool {
						p647, ok := d.Parent(p646)
						return ok && ((ix.Code(p647) == 34) && func() bool { p648, ok := d.Parent(p647); return ok && (p648 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r65(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue7 := .
	v_codeValue7 := c0
	_ = v_codeValue7
	// [FX-SCH-A-000423] string-length($codeValue7)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=7]/enumeration[@value=$codeValue7]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue7)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x649 rt.Node) bool { return extDoc0().IsName(x649, "", "codedb") }), func(n650 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n650), func(x651 rt.Node) bool { return extDoc0().IsName(x651, "", "cl") }), func(p652 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p652, "", "id")), rt.DecInt(7), rt.Eq)
		})
	}), func(n653 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n653), func(x654 rt.Node) bool { return extDoc0().IsName(x654, "", "enumeration") }), func(p655 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p655, "", "value"), d.StringValue(v_codeValue7), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000423", Flag: "error", Message: "Value of 'ram:CountryID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:ID
func m66(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p656, ok := d.Parent(node)
		return ok && ((ix.Code(p656) == 27) && func() bool {
			p657, ok := d.Parent(p656)
			return ok && ((ix.Code(p657) == 33) && func() bool {
				p658, ok := d.Parent(p657)
				return ok && ((ix.Code(p658) == 36) && func() bool {
					p659, ok := d.Parent(p658)
					return ok && ((ix.Code(p659) == 35) && func() bool {
						p660, ok := d.Parent(p659)
						return ok && ((ix.Code(p660) == 34) && func() bool { p661, ok := d.Parent(p660); return ok && (p661 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r66(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue6 := @schemeID
	v_codeValue6 := d.AttrSeq(c0, "", "schemeID")
	_ = v_codeValue6
	// [FX-SCH-A-000424] string-length($codeValue6)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=6]/enumeration[@value=$codeValue6]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue6)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x662 rt.Node) bool { return extDoc0().IsName(x662, "", "codedb") }), func(n663 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n663), func(x664 rt.Node) bool { return extDoc0().IsName(x664, "", "cl") }), func(p665 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p665, "", "id")), rt.DecInt(6), rt.Eq)
		})
	}), func(n666 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n666), func(x667 rt.Node) bool { return extDoc0().IsName(x667, "", "enumeration") }), func(p668 rt.Node) bool { return rt.AnyStr2(extDoc0().AttrSeq(p668, "", "value"), v_codeValue6, rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000424", Flag: "error", Message: "Value of '@schemeID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:SpecifiedLegalOrganization/ram:TradingBusinessName
func m67(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 81) && func() bool {
		p669, ok := d.Parent(node)
		return ok && ((ix.Code(p669) == 27) && func() bool {
			p670, ok := d.Parent(p669)
			return ok && ((ix.Code(p670) == 33) && func() bool {
				p671, ok := d.Parent(p670)
				return ok && ((ix.Code(p671) == 36) && func() bool {
					p672, ok := d.Parent(p671)
					return ok && ((ix.Code(p672) == 35) && func() bool {
						p673, ok := d.Parent(p672)
						return ok && ((ix.Code(p673) == 34) && func() bool { p674, ok := d.Parent(p673); return ok && (p674 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r67(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:TradingBusinessName' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:SpecifiedTaxRegistration
func m68(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 31) && func() bool {
		p675, ok := d.Parent(node)
		return ok && ((ix.Code(p675) == 33) && func() bool {
			p676, ok := d.Parent(p675)
			return ok && ((ix.Code(p676) == 36) && func() bool {
				p677, ok := d.Parent(p676)
				return ok && ((ix.Code(p677) == 35) && func() bool {
					p678, ok := d.Parent(p677)
					return ok && ((ix.Code(p678) == 34) && func() bool { p679, ok := d.Parent(p678); return ok && (p679 == 0) }())
				}())
			}())
		}())
	}())
}

func r68(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000425] count(ram:ID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 26)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000425", Flag: "error", Message: "Element 'ram:ID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:SpecifiedTaxRegistration/ram:ID
func m69(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p680, ok := d.Parent(node)
		return ok && ((ix.Code(p680) == 31) && func() bool {
			p681, ok := d.Parent(p680)
			return ok && ((ix.Code(p681) == 33) && func() bool {
				p682, ok := d.Parent(p681)
				return ok && ((ix.Code(p682) == 36) && func() bool {
					p683, ok := d.Parent(p682)
					return ok && ((ix.Code(p683) == 35) && func() bool {
						p684, ok := d.Parent(p683)
						return ok && ((ix.Code(p684) == 34) && func() bool { p685, ok := d.Parent(p684); return ok && (p685 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r69(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue9 := @schemeID
	v_codeValue9 := d.AttrSeq(c0, "", "schemeID")
	_ = v_codeValue9
	// [FX-SCH-A-000426] @schemeID
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000426", Flag: "error", Message: "Attribute '@schemeID' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000427] string-length($codeValue9)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=9]/enumeration[@value=$codeValue9]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue9)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x686 rt.Node) bool { return extDoc0().IsName(x686, "", "codedb") }), func(n687 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n687), func(x688 rt.Node) bool { return extDoc0().IsName(x688, "", "cl") }), func(p689 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p689, "", "id")), rt.DecInt(9), rt.Eq)
		})
	}), func(n690 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n690), func(x691 rt.Node) bool { return extDoc0().IsName(x691, "", "enumeration") }), func(p692 rt.Node) bool { return rt.AnyStr2(extDoc0().AttrSeq(p692, "", "value"), v_codeValue9, rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000427", Flag: "error", Message: "Value of '@schemeID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication
func m70(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 65) && func() bool {
		p693, ok := d.Parent(node)
		return ok && ((ix.Code(p693) == 33) && func() bool {
			p694, ok := d.Parent(p693)
			return ok && ((ix.Code(p694) == 36) && func() bool {
				p695, ok := d.Parent(p694)
				return ok && ((ix.Code(p695) == 35) && func() bool {
					p696, ok := d.Parent(p695)
					return ok && ((ix.Code(p696) == 34) && func() bool { p697, ok := d.Parent(p696); return ok && (p697 == 0) }())
				}())
			}())
		}())
	}())
}

func r70(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000168] count(ram:URIID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 66)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000168", Flag: "error", Message: "Element 'ram:URIID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:BuyerTradeParty/ram:URIUniversalCommunication/ram:URIID
func m71(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 66) && func() bool {
		p698, ok := d.Parent(node)
		return ok && ((ix.Code(p698) == 65) && func() bool {
			p699, ok := d.Parent(p698)
			return ok && ((ix.Code(p699) == 33) && func() bool {
				p700, ok := d.Parent(p699)
				return ok && ((ix.Code(p700) == 36) && func() bool {
					p701, ok := d.Parent(p700)
					return ok && ((ix.Code(p701) == 35) && func() bool {
						p702, ok := d.Parent(p701)
						return ok && ((ix.Code(p702) == 34) && func() bool { p703, ok := d.Parent(p702); return ok && (p703 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r71(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue8 := @schemeID
	v_codeValue8 := d.AttrSeq(c0, "", "schemeID")
	_ = v_codeValue8
	// [FX-SCH-A-000428] @schemeID
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000428", Flag: "error", Message: "Attribute '@schemeID' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000429] string-length($codeValue8)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=8]/enumeration[@value=$codeValue8]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue8)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x704 rt.Node) bool { return extDoc0().IsName(x704, "", "codedb") }), func(n705 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n705), func(x706 rt.Node) bool { return extDoc0().IsName(x706, "", "cl") }), func(p707 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p707, "", "id")), rt.DecInt(8), rt.Eq)
		})
	}), func(n708 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n708), func(x709 rt.Node) bool { return extDoc0().IsName(x709, "", "enumeration") }), func(p710 rt.Node) bool { return rt.AnyStr2(extDoc0().AttrSeq(p710, "", "value"), v_codeValue8, rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000429", Flag: "error", Message: "Value of '@schemeID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:ContractReferencedDocument
func m72(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 82) && func() bool {
		p711, ok := d.Parent(node)
		return ok && ((ix.Code(p711) == 36) && func() bool {
			p712, ok := d.Parent(p711)
			return ok && ((ix.Code(p712) == 35) && func() bool {
				p713, ok := d.Parent(p712)
				return ok && ((ix.Code(p713) == 34) && func() bool { p714, ok := d.Parent(p713); return ok && (p714 == 0) }())
			}())
		}())
	}())
}

func r72(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000430] count(ram:IssuerAssignedID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 73)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000430", Flag: "error", Message: "Element 'ram:IssuerAssignedID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:ContractReferencedDocument/ram:FormattedIssueDateTime
func m73(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 79) && func() bool {
		p715, ok := d.Parent(node)
		return ok && ((ix.Code(p715) == 82) && func() bool {
			p716, ok := d.Parent(p715)
			return ok && ((ix.Code(p716) == 36) && func() bool {
				p717, ok := d.Parent(p716)
				return ok && ((ix.Code(p717) == 35) && func() bool {
					p718, ok := d.Parent(p717)
					return ok && ((ix.Code(p718) == 34) && func() bool { p719, ok := d.Parent(p718); return ok && (p719 == 0) }())
				}())
			}())
		}())
	}())
}

func r73(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:FormattedIssueDateTime' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:ContractReferencedDocument/ram:IssuerAssignedID
func m74(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 73) && func() bool {
		p720, ok := d.Parent(node)
		return ok && ((ix.Code(p720) == 82) && func() bool {
			p721, ok := d.Parent(p720)
			return ok && ((ix.Code(p721) == 36) && func() bool {
				p722, ok := d.Parent(p721)
				return ok && ((ix.Code(p722) == 35) && func() bool {
					p723, ok := d.Parent(p722)
					return ok && ((ix.Code(p723) == 34) && func() bool { p724, ok := d.Parent(p723); return ok && (p724 == 0) }())
				}())
			}())
		}())
	}())
}

func r74(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty
func m75(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 28) && func() bool {
		p725, ok := d.Parent(node)
		return ok && ((ix.Code(p725) == 36) && func() bool {
			p726, ok := d.Parent(p725)
			return ok && ((ix.Code(p726) == 35) && func() bool {
				p727, ok := d.Parent(p726)
				return ok && ((ix.Code(p727) == 34) && func() bool { p728, ok := d.Parent(p727); return ok && (p728 == 0) }())
			}())
		}())
	}())
}

func r75(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000431] count(ram:Name)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 24)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000431", Flag: "error", Message: "Element 'ram:Name' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000432] count(ram:PostalTradeAddress)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 29)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000432", Flag: "error", Message: "Element 'ram:PostalTradeAddress' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000169] count(ram:SpecifiedTaxRegistration)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 31)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000169", Flag: "error", Message: "Element 'ram:SpecifiedTaxRegistration' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:GlobalID
func m76(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 32) && func() bool {
		p729, ok := d.Parent(node)
		return ok && ((ix.Code(p729) == 28) && func() bool {
			p730, ok := d.Parent(p729)
			return ok && ((ix.Code(p730) == 36) && func() bool {
				p731, ok := d.Parent(p730)
				return ok && ((ix.Code(p731) == 35) && func() bool {
					p732, ok := d.Parent(p731)
					return ok && ((ix.Code(p732) == 34) && func() bool { p733, ok := d.Parent(p732); return ok && (p733 == 0) }())
				}())
			}())
		}())
	}())
}

func r76(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:GlobalID' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:ID
func m77(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p734, ok := d.Parent(node)
		return ok && ((ix.Code(p734) == 28) && func() bool {
			p735, ok := d.Parent(p734)
			return ok && ((ix.Code(p735) == 36) && func() bool {
				p736, ok := d.Parent(p735)
				return ok && ((ix.Code(p736) == 35) && func() bool {
					p737, ok := d.Parent(p736)
					return ok && ((ix.Code(p737) == 34) && func() bool { p738, ok := d.Parent(p737); return ok && (p738 == 0) }())
				}())
			}())
		}())
	}())
}

func r77(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:ID' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:PostalTradeAddress
func m78(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 29) && func() bool {
		p739, ok := d.Parent(node)
		return ok && ((ix.Code(p739) == 28) && func() bool {
			p740, ok := d.Parent(p739)
			return ok && ((ix.Code(p740) == 36) && func() bool {
				p741, ok := d.Parent(p740)
				return ok && ((ix.Code(p741) == 35) && func() bool {
					p742, ok := d.Parent(p741)
					return ok && ((ix.Code(p742) == 34) && func() bool { p743, ok := d.Parent(p742); return ok && (p743 == 0) }())
				}())
			}())
		}())
	}())
}

func r78(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000433] count(ram:CountryID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 30)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000433", Flag: "error", Message: "Element 'ram:CountryID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000434] count(ram:CountrySubDivisionName)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 80)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000434", Flag: "error", Message: "Element 'ram:CountrySubDivisionName' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:PostalTradeAddress/ram:CountryID
func m79(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 30) && func() bool {
		p744, ok := d.Parent(node)
		return ok && ((ix.Code(p744) == 29) && func() bool {
			p745, ok := d.Parent(p744)
			return ok && ((ix.Code(p745) == 28) && func() bool {
				p746, ok := d.Parent(p745)
				return ok && ((ix.Code(p746) == 36) && func() bool {
					p747, ok := d.Parent(p746)
					return ok && ((ix.Code(p747) == 35) && func() bool {
						p748, ok := d.Parent(p747)
						return ok && ((ix.Code(p748) == 34) && func() bool { p749, ok := d.Parent(p748); return ok && (p749 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r79(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue7 := .
	v_codeValue7 := c0
	_ = v_codeValue7
	// [FX-SCH-A-000435] string-length($codeValue7)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=7]/enumeration[@value=$codeValue7]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue7)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x750 rt.Node) bool { return extDoc0().IsName(x750, "", "codedb") }), func(n751 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n751), func(x752 rt.Node) bool { return extDoc0().IsName(x752, "", "cl") }), func(p753 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p753, "", "id")), rt.DecInt(7), rt.Eq)
		})
	}), func(n754 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n754), func(x755 rt.Node) bool { return extDoc0().IsName(x755, "", "enumeration") }), func(p756 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p756, "", "value"), d.StringValue(v_codeValue7), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000435", Flag: "error", Message: "Value of 'ram:CountryID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedLegalOrganization
func m80(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && func() bool {
		p757, ok := d.Parent(node)
		return ok && ((ix.Code(p757) == 28) && func() bool {
			p758, ok := d.Parent(p757)
			return ok && ((ix.Code(p758) == 36) && func() bool {
				p759, ok := d.Parent(p758)
				return ok && ((ix.Code(p759) == 35) && func() bool {
					p760, ok := d.Parent(p759)
					return ok && ((ix.Code(p760) == 34) && func() bool { p761, ok := d.Parent(p760); return ok && (p761 == 0) }())
				}())
			}())
		}())
	}())
}

func r80(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:SpecifiedLegalOrganization' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration
func m81(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 31) && func() bool {
		p762, ok := d.Parent(node)
		return ok && ((ix.Code(p762) == 28) && func() bool {
			p763, ok := d.Parent(p762)
			return ok && ((ix.Code(p763) == 36) && func() bool {
				p764, ok := d.Parent(p763)
				return ok && ((ix.Code(p764) == 35) && func() bool {
					p765, ok := d.Parent(p764)
					return ok && ((ix.Code(p765) == 34) && func() bool { p766, ok := d.Parent(p765); return ok && (p766 == 0) }())
				}())
			}())
		}())
	}())
}

func r81(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000436] count(ram:ID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 26)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000436", Flag: "error", Message: "Element 'ram:ID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:SpecifiedTaxRegistration/ram:ID
func m82(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p767, ok := d.Parent(node)
		return ok && ((ix.Code(p767) == 31) && func() bool {
			p768, ok := d.Parent(p767)
			return ok && ((ix.Code(p768) == 28) && func() bool {
				p769, ok := d.Parent(p768)
				return ok && ((ix.Code(p769) == 36) && func() bool {
					p770, ok := d.Parent(p769)
					return ok && ((ix.Code(p770) == 35) && func() bool {
						p771, ok := d.Parent(p770)
						return ok && ((ix.Code(p771) == 34) && func() bool { p772, ok := d.Parent(p771); return ok && (p772 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r82(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue10 := @schemeID
	v_codeValue10 := d.AttrSeq(c0, "", "schemeID")
	_ = v_codeValue10
	// [FX-SCH-A-000437] @schemeID
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000437", Flag: "error", Message: "Attribute '@schemeID' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000438] string-length($codeValue10)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=10]/enumeration[@value=$codeValue10]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue10)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x773 rt.Node) bool { return extDoc0().IsName(x773, "", "codedb") }), func(n774 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n774), func(x775 rt.Node) bool { return extDoc0().IsName(x775, "", "cl") }), func(p776 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p776, "", "id")), rt.DecInt(10), rt.Eq)
		})
	}), func(n777 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n777), func(x778 rt.Node) bool { return extDoc0().IsName(x778, "", "enumeration") }), func(p779 rt.Node) bool { return rt.AnyStr2(extDoc0().AttrSeq(p779, "", "value"), v_codeValue10, rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000438", Flag: "error", Message: "Value of '@schemeID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTaxRepresentativeTradeParty/ram:URIUniversalCommunication
func m83(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 65) && func() bool {
		p780, ok := d.Parent(node)
		return ok && ((ix.Code(p780) == 28) && func() bool {
			p781, ok := d.Parent(p780)
			return ok && ((ix.Code(p781) == 36) && func() bool {
				p782, ok := d.Parent(p781)
				return ok && ((ix.Code(p782) == 35) && func() bool {
					p783, ok := d.Parent(p782)
					return ok && ((ix.Code(p783) == 34) && func() bool { p784, ok := d.Parent(p783); return ok && (p784 == 0) }())
				}())
			}())
		}())
	}())
}

func r83(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:URIUniversalCommunication' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty
func m84(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 25) && func() bool {
		p785, ok := d.Parent(node)
		return ok && ((ix.Code(p785) == 36) && func() bool {
			p786, ok := d.Parent(p785)
			return ok && ((ix.Code(p786) == 35) && func() bool {
				p787, ok := d.Parent(p786)
				return ok && ((ix.Code(p787) == 34) && func() bool { p788, ok := d.Parent(p787); return ok && (p788 == 0) }())
			}())
		}())
	}())
}

func r84(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000409] count(ram:Name)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 24)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000409", Flag: "error", Message: "Element 'ram:Name' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000032] count(ram:PostalTradeAddress)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 29)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000032", Flag: "error", Message: "Element 'ram:PostalTradeAddress' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000439] count(ram:URIUniversalCommunication)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 65)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000439", Flag: "error", Message: "Element 'ram:URIUniversalCommunication' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000033] count(ram:SpecifiedTaxRegistration[ram:ID/@schemeID="VA"])<=1
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 31), func(p789 rt.Node) bool {
		return rt.AnyStr(rt.FlatMap(ix.Children(p789, 26), func(n790 rt.Node) iter.Seq[string] { return d.AttrSeq(n790, "", "schemeID") }), "VA", rt.Eq)
	})), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000033", Flag: "error", Message: "Element variant 'ram:SpecifiedTaxRegistration[ram:ID/@schemeID=\"VA\"]' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000034] count(ram:SpecifiedTaxRegistration[ram:ID/@schemeID="FC"])<=1
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 31), func(p791 rt.Node) bool {
		return rt.AnyStr(rt.FlatMap(ix.Children(p791, 26), func(n792 rt.Node) iter.Seq[string] { return d.AttrSeq(n792, "", "schemeID") }), "FC", rt.Eq)
	})), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000034", Flag: "error", Message: "Element variant 'ram:SpecifiedTaxRegistration[ram:ID/@schemeID=\"FC\"]' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:GlobalID
func m85(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 32) && func() bool {
		p793, ok := d.Parent(node)
		return ok && ((ix.Code(p793) == 25) && func() bool {
			p794, ok := d.Parent(p793)
			return ok && ((ix.Code(p794) == 36) && func() bool {
				p795, ok := d.Parent(p794)
				return ok && ((ix.Code(p795) == 35) && func() bool {
					p796, ok := d.Parent(p795)
					return ok && ((ix.Code(p796) == 34) && func() bool { p797, ok := d.Parent(p796); return ok && (p797 == 0) }())
				}())
			}())
		}())
	}())
}

func r85(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue5 := @schemeID
	v_codeValue5 := d.AttrSeq(c0, "", "schemeID")
	_ = v_codeValue5
	// [FX-SCH-A-000440] @schemeID
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000440", Flag: "error", Message: "Attribute '@schemeID' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000441] string-length($codeValue5)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=5]/enumeration[@value=$codeValue5]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue5)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x798 rt.Node) bool { return extDoc0().IsName(x798, "", "codedb") }), func(n799 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n799), func(x800 rt.Node) bool { return extDoc0().IsName(x800, "", "cl") }), func(p801 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p801, "", "id")), rt.DecInt(5), rt.Eq)
		})
	}), func(n802 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n802), func(x803 rt.Node) bool { return extDoc0().IsName(x803, "", "enumeration") }), func(p804 rt.Node) bool { return rt.AnyStr2(extDoc0().AttrSeq(p804, "", "value"), v_codeValue5, rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000441", Flag: "error", Message: "Value of '@schemeID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:ID
func m86(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p805, ok := d.Parent(node)
		return ok && ((ix.Code(p805) == 25) && func() bool {
			p806, ok := d.Parent(p805)
			return ok && ((ix.Code(p806) == 36) && func() bool {
				p807, ok := d.Parent(p806)
				return ok && ((ix.Code(p807) == 35) && func() bool {
					p808, ok := d.Parent(p807)
					return ok && ((ix.Code(p808) == 34) && func() bool { p809, ok := d.Parent(p808); return ok && (p809 == 0) }())
				}())
			}())
		}())
	}())
}

func r86(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:PostalTradeAddress
func m87(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 29) && func() bool {
		p810, ok := d.Parent(node)
		return ok && ((ix.Code(p810) == 25) && func() bool {
			p811, ok := d.Parent(p810)
			return ok && ((ix.Code(p811) == 36) && func() bool {
				p812, ok := d.Parent(p811)
				return ok && ((ix.Code(p812) == 35) && func() bool {
					p813, ok := d.Parent(p812)
					return ok && ((ix.Code(p813) == 34) && func() bool { p814, ok := d.Parent(p813); return ok && (p814 == 0) }())
				}())
			}())
		}())
	}())
}

func r87(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000035] count(ram:CountryID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 30)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000035", Flag: "error", Message: "Element 'ram:CountryID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000442] count(ram:CountrySubDivisionName)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 80)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000442", Flag: "error", Message: "Element 'ram:CountrySubDivisionName' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:PostalTradeAddress/ram:CountryID
func m88(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 30) && func() bool {
		p815, ok := d.Parent(node)
		return ok && ((ix.Code(p815) == 29) && func() bool {
			p816, ok := d.Parent(p815)
			return ok && ((ix.Code(p816) == 25) && func() bool {
				p817, ok := d.Parent(p816)
				return ok && ((ix.Code(p817) == 36) && func() bool {
					p818, ok := d.Parent(p817)
					return ok && ((ix.Code(p818) == 35) && func() bool {
						p819, ok := d.Parent(p818)
						return ok && ((ix.Code(p819) == 34) && func() bool { p820, ok := d.Parent(p819); return ok && (p820 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r88(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue7 := .
	v_codeValue7 := c0
	_ = v_codeValue7
	// [FX-SCH-A-000443] string-length($codeValue7)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=7]/enumeration[@value=$codeValue7]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue7)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x821 rt.Node) bool { return extDoc0().IsName(x821, "", "codedb") }), func(n822 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n822), func(x823 rt.Node) bool { return extDoc0().IsName(x823, "", "cl") }), func(p824 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p824, "", "id")), rt.DecInt(7), rt.Eq)
		})
	}), func(n825 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n825), func(x826 rt.Node) bool { return extDoc0().IsName(x826, "", "enumeration") }), func(p827 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p827, "", "value"), d.StringValue(v_codeValue7), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000443", Flag: "error", Message: "Value of 'ram:CountryID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedLegalOrganization/ram:ID
func m89(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p828, ok := d.Parent(node)
		return ok && ((ix.Code(p828) == 27) && func() bool {
			p829, ok := d.Parent(p828)
			return ok && ((ix.Code(p829) == 25) && func() bool {
				p830, ok := d.Parent(p829)
				return ok && ((ix.Code(p830) == 36) && func() bool {
					p831, ok := d.Parent(p830)
					return ok && ((ix.Code(p831) == 35) && func() bool {
						p832, ok := d.Parent(p831)
						return ok && ((ix.Code(p832) == 34) && func() bool { p833, ok := d.Parent(p832); return ok && (p833 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r89(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue6 := @schemeID
	v_codeValue6 := d.AttrSeq(c0, "", "schemeID")
	_ = v_codeValue6
	// [FX-SCH-A-000444] string-length($codeValue6)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=6]/enumeration[@value=$codeValue6]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue6)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x834 rt.Node) bool { return extDoc0().IsName(x834, "", "codedb") }), func(n835 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n835), func(x836 rt.Node) bool { return extDoc0().IsName(x836, "", "cl") }), func(p837 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p837, "", "id")), rt.DecInt(6), rt.Eq)
		})
	}), func(n838 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n838), func(x839 rt.Node) bool { return extDoc0().IsName(x839, "", "enumeration") }), func(p840 rt.Node) bool { return rt.AnyStr2(extDoc0().AttrSeq(p840, "", "value"), v_codeValue6, rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000444", Flag: "error", Message: "Value of '@schemeID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration[ not(ram:ID/@schemeID="VA") and  not(ram:ID/@schemeID="FC")]
func m90(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 31) && (!rt.AnyStr(rt.FlatMap(ix.Children(node, 26), func(n841 rt.Node) iter.Seq[string] { return d.AttrSeq(n841, "", "schemeID") }), "VA", rt.Eq) && !rt.AnyStr(rt.FlatMap(ix.Children(node, 26), func(n842 rt.Node) iter.Seq[string] { return d.AttrSeq(n842, "", "schemeID") }), "FC", rt.Eq)) && func() bool {
		p843, ok := d.Parent(node)
		return ok && ((ix.Code(p843) == 25) && func() bool {
			p844, ok := d.Parent(p843)
			return ok && ((ix.Code(p844) == 36) && func() bool {
				p845, ok := d.Parent(p844)
				return ok && ((ix.Code(p845) == 35) && func() bool {
					p846, ok := d.Parent(p845)
					return ok && ((ix.Code(p846) == 34) && func() bool { p847, ok := d.Parent(p846); return ok && (p847 == 0) }())
				}())
			}())
		}())
	}())
}

func r90(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element variant 'ram:SpecifiedTaxRegistration[ not(ram:ID/@schemeID=\"VA\") and not(ram:ID/@schemeID=\"FC\")]' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration[ram:ID/@schemeID="FC"]
func m91(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 31) && rt.AnyStr(rt.FlatMap(ix.Children(node, 26), func(n848 rt.Node) iter.Seq[string] { return d.AttrSeq(n848, "", "schemeID") }), "FC", rt.Eq) && func() bool {
		p849, ok := d.Parent(node)
		return ok && ((ix.Code(p849) == 25) && func() bool {
			p850, ok := d.Parent(p849)
			return ok && ((ix.Code(p850) == 36) && func() bool {
				p851, ok := d.Parent(p850)
				return ok && ((ix.Code(p851) == 35) && func() bool {
					p852, ok := d.Parent(p851)
					return ok && ((ix.Code(p852) == 34) && func() bool { p853, ok := d.Parent(p852); return ok && (p853 == 0) }())
				}())
			}())
		}())
	}())
}

func r91(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000411] count(ram:ID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 26)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000411", Flag: "error", Message: "Element 'ram:ID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration[ram:ID/@schemeID="FC"]/ram:ID
func m92(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p854, ok := d.Parent(node)
		return ok && ((ix.Code(p854) == 31) && rt.AnyStr(rt.FlatMap(ix.Children(p854, 26), func(n855 rt.Node) iter.Seq[string] { return d.AttrSeq(n855, "", "schemeID") }), "FC", rt.Eq) && func() bool {
			p856, ok := d.Parent(p854)
			return ok && ((ix.Code(p856) == 25) && func() bool {
				p857, ok := d.Parent(p856)
				return ok && ((ix.Code(p857) == 36) && func() bool {
					p858, ok := d.Parent(p857)
					return ok && ((ix.Code(p858) == 35) && func() bool {
						p859, ok := d.Parent(p858)
						return ok && ((ix.Code(p859) == 34) && func() bool { p860, ok := d.Parent(p859); return ok && (p860 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r92(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000037] @schemeID
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000037", Flag: "error", Message: "Attribute '@schemeID' is required in this context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration[ram:ID/@schemeID="VA"]
func m93(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 31) && rt.AnyStr(rt.FlatMap(ix.Children(node, 26), func(n861 rt.Node) iter.Seq[string] { return d.AttrSeq(n861, "", "schemeID") }), "VA", rt.Eq) && func() bool {
		p862, ok := d.Parent(node)
		return ok && ((ix.Code(p862) == 25) && func() bool {
			p863, ok := d.Parent(p862)
			return ok && ((ix.Code(p863) == 36) && func() bool {
				p864, ok := d.Parent(p863)
				return ok && ((ix.Code(p864) == 35) && func() bool {
					p865, ok := d.Parent(p864)
					return ok && ((ix.Code(p865) == 34) && func() bool { p866, ok := d.Parent(p865); return ok && (p866 == 0) }())
				}())
			}())
		}())
	}())
}

func r93(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000412] count(ram:ID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 26)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000412", Flag: "error", Message: "Element 'ram:ID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:SpecifiedTaxRegistration[ram:ID/@schemeID="VA"]/ram:ID
func m94(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p867, ok := d.Parent(node)
		return ok && ((ix.Code(p867) == 31) && rt.AnyStr(rt.FlatMap(ix.Children(p867, 26), func(n868 rt.Node) iter.Seq[string] { return d.AttrSeq(n868, "", "schemeID") }), "VA", rt.Eq) && func() bool {
			p869, ok := d.Parent(p867)
			return ok && ((ix.Code(p869) == 25) && func() bool {
				p870, ok := d.Parent(p869)
				return ok && ((ix.Code(p870) == 36) && func() bool {
					p871, ok := d.Parent(p870)
					return ok && ((ix.Code(p871) == 35) && func() bool {
						p872, ok := d.Parent(p871)
						return ok && ((ix.Code(p872) == 34) && func() bool { p873, ok := d.Parent(p872); return ok && (p873 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r94(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000413] @schemeID
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000413", Flag: "error", Message: "Attribute '@schemeID' is required in this context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication
func m95(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 65) && func() bool {
		p874, ok := d.Parent(node)
		return ok && ((ix.Code(p874) == 25) && func() bool {
			p875, ok := d.Parent(p874)
			return ok && ((ix.Code(p875) == 36) && func() bool {
				p876, ok := d.Parent(p875)
				return ok && ((ix.Code(p876) == 35) && func() bool {
					p877, ok := d.Parent(p876)
					return ok && ((ix.Code(p877) == 34) && func() bool { p878, ok := d.Parent(p877); return ok && (p878 == 0) }())
				}())
			}())
		}())
	}())
}

func r95(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000445] count(ram:URIID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 66)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000445", Flag: "error", Message: "Element 'ram:URIID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeAgreement/ram:SellerTradeParty/ram:URIUniversalCommunication/ram:URIID
func m96(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 66) && func() bool {
		p879, ok := d.Parent(node)
		return ok && ((ix.Code(p879) == 65) && func() bool {
			p880, ok := d.Parent(p879)
			return ok && ((ix.Code(p880) == 25) && func() bool {
				p881, ok := d.Parent(p880)
				return ok && ((ix.Code(p881) == 36) && func() bool {
					p882, ok := d.Parent(p881)
					return ok && ((ix.Code(p882) == 35) && func() bool {
						p883, ok := d.Parent(p882)
						return ok && ((ix.Code(p883) == 34) && func() bool { p884, ok := d.Parent(p883); return ok && (p884 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r96(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue8 := @schemeID
	v_codeValue8 := d.AttrSeq(c0, "", "schemeID")
	_ = v_codeValue8
	// [FX-SCH-A-000446] @schemeID
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000446", Flag: "error", Message: "Attribute '@schemeID' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000447] string-length($codeValue8)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=8]/enumeration[@value=$codeValue8]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue8)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x885 rt.Node) bool { return extDoc0().IsName(x885, "", "codedb") }), func(n886 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n886), func(x887 rt.Node) bool { return extDoc0().IsName(x887, "", "cl") }), func(p888 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p888, "", "id")), rt.DecInt(8), rt.Eq)
		})
	}), func(n889 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n889), func(x890 rt.Node) bool { return extDoc0().IsName(x890, "", "enumeration") }), func(p891 rt.Node) bool { return rt.AnyStr2(extDoc0().AttrSeq(p891, "", "value"), v_codeValue8, rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000447", Flag: "error", Message: "Value of '@schemeID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ActualDeliverySupplyChainEvent
func m97(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 58) && func() bool {
		p892, ok := d.Parent(node)
		return ok && ((ix.Code(p892) == 57) && func() bool {
			p893, ok := d.Parent(p892)
			return ok && ((ix.Code(p893) == 35) && func() bool {
				p894, ok := d.Parent(p893)
				return ok && ((ix.Code(p894) == 34) && func() bool { p895, ok := d.Parent(p894); return ok && (p895 == 0) }())
			}())
		}())
	}())
}

func r97(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000171] count(ram:OccurrenceDateTime)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 59)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000171", Flag: "error", Message: "Element 'ram:OccurrenceDateTime' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ActualDeliverySupplyChainEvent/ram:OccurrenceDateTime/udt:DateTimeString
func m98(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool {
		p896, ok := d.Parent(node)
		return ok && ((ix.Code(p896) == 59) && func() bool {
			p897, ok := d.Parent(p896)
			return ok && ((ix.Code(p897) == 58) && func() bool {
				p898, ok := d.Parent(p897)
				return ok && ((ix.Code(p898) == 57) && func() bool {
					p899, ok := d.Parent(p898)
					return ok && ((ix.Code(p899) == 35) && func() bool {
						p900, ok := d.Parent(p899)
						return ok && ((ix.Code(p900) == 34) && func() bool { p901, ok := d.Parent(p900); return ok && (p901 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r98(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue3 := @format
	v_codeValue3 := d.AttrSeq(c0, "", "format")
	_ = v_codeValue3
	// [FX-SCH-A-000448] @format
	if !(rt.Exists(d.AttrSeq(c0, "", "format"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000448", Flag: "error", Message: "Attribute '@format' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000449] string-length($codeValue3)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=3]/enumeration[@value=$codeValue3]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue3)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x902 rt.Node) bool { return extDoc0().IsName(x902, "", "codedb") }), func(n903 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n903), func(x904 rt.Node) bool { return extDoc0().IsName(x904, "", "cl") }), func(p905 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p905, "", "id")), rt.DecInt(3), rt.Eq)
		})
	}), func(n906 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n906), func(x907 rt.Node) bool { return extDoc0().IsName(x907, "", "enumeration") }), func(p908 rt.Node) bool { return rt.AnyStr2(extDoc0().AttrSeq(p908, "", "value"), v_codeValue3, rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000449", Flag: "error", Message: "Value of '@format' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:DespatchAdviceReferencedDocument
func m99(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 83) && func() bool {
		p909, ok := d.Parent(node)
		return ok && ((ix.Code(p909) == 57) && func() bool {
			p910, ok := d.Parent(p909)
			return ok && ((ix.Code(p910) == 35) && func() bool {
				p911, ok := d.Parent(p910)
				return ok && ((ix.Code(p911) == 34) && func() bool { p912, ok := d.Parent(p911); return ok && (p912 == 0) }())
			}())
		}())
	}())
}

func r99(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000450] count(ram:IssuerAssignedID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 73)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000450", Flag: "error", Message: "Element 'ram:IssuerAssignedID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:DespatchAdviceReferencedDocument/ram:FormattedIssueDateTime
func m100(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 79) && func() bool {
		p913, ok := d.Parent(node)
		return ok && ((ix.Code(p913) == 83) && func() bool {
			p914, ok := d.Parent(p913)
			return ok && ((ix.Code(p914) == 57) && func() bool {
				p915, ok := d.Parent(p914)
				return ok && ((ix.Code(p915) == 35) && func() bool {
					p916, ok := d.Parent(p915)
					return ok && ((ix.Code(p916) == 34) && func() bool { p917, ok := d.Parent(p916); return ok && (p917 == 0) }())
				}())
			}())
		}())
	}())
}

func r100(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:FormattedIssueDateTime' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:DespatchAdviceReferencedDocument/ram:IssuerAssignedID
func m101(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 73) && func() bool {
		p918, ok := d.Parent(node)
		return ok && ((ix.Code(p918) == 83) && func() bool {
			p919, ok := d.Parent(p918)
			return ok && ((ix.Code(p919) == 57) && func() bool {
				p920, ok := d.Parent(p919)
				return ok && ((ix.Code(p920) == 35) && func() bool {
					p921, ok := d.Parent(p920)
					return ok && ((ix.Code(p921) == 34) && func() bool { p922, ok := d.Parent(p921); return ok && (p922 == 0) }())
				}())
			}())
		}())
	}())
}

func r101(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty
func m102(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 60) && func() bool {
		p923, ok := d.Parent(node)
		return ok && ((ix.Code(p923) == 57) && func() bool {
			p924, ok := d.Parent(p923)
			return ok && ((ix.Code(p924) == 35) && func() bool {
				p925, ok := d.Parent(p924)
				return ok && ((ix.Code(p925) == 34) && func() bool { p926, ok := d.Parent(p925); return ok && (p926 == 0) }())
			}())
		}())
	}())
}

func r102(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000451] count(ram:ID)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 26)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000451", Flag: "error", Message: "Element 'ram:ID' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000452] count(ram:GlobalID)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 32)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000452", Flag: "error", Message: "Element 'ram:GlobalID' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty/ram:GlobalID
func m103(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 32) && func() bool {
		p927, ok := d.Parent(node)
		return ok && ((ix.Code(p927) == 60) && func() bool {
			p928, ok := d.Parent(p927)
			return ok && ((ix.Code(p928) == 57) && func() bool {
				p929, ok := d.Parent(p928)
				return ok && ((ix.Code(p929) == 35) && func() bool {
					p930, ok := d.Parent(p929)
					return ok && ((ix.Code(p930) == 34) && func() bool { p931, ok := d.Parent(p930); return ok && (p931 == 0) }())
				}())
			}())
		}())
	}())
}

func r103(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue5 := @schemeID
	v_codeValue5 := d.AttrSeq(c0, "", "schemeID")
	_ = v_codeValue5
	// [FX-SCH-A-000453] @schemeID
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000453", Flag: "error", Message: "Attribute '@schemeID' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000454] string-length($codeValue5)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=5]/enumeration[@value=$codeValue5]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue5)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x932 rt.Node) bool { return extDoc0().IsName(x932, "", "codedb") }), func(n933 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n933), func(x934 rt.Node) bool { return extDoc0().IsName(x934, "", "cl") }), func(p935 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p935, "", "id")), rt.DecInt(5), rt.Eq)
		})
	}), func(n936 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n936), func(x937 rt.Node) bool { return extDoc0().IsName(x937, "", "enumeration") }), func(p938 rt.Node) bool { return rt.AnyStr2(extDoc0().AttrSeq(p938, "", "value"), v_codeValue5, rt.Eq) })
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000454", Flag: "error", Message: "Value of '@schemeID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty/ram:ID
func m104(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p939, ok := d.Parent(node)
		return ok && ((ix.Code(p939) == 60) && func() bool {
			p940, ok := d.Parent(p939)
			return ok && ((ix.Code(p940) == 57) && func() bool {
				p941, ok := d.Parent(p940)
				return ok && ((ix.Code(p941) == 35) && func() bool {
					p942, ok := d.Parent(p941)
					return ok && ((ix.Code(p942) == 34) && func() bool { p943, ok := d.Parent(p942); return ok && (p943 == 0) }())
				}())
			}())
		}())
	}())
}

func r104(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty/ram:PostalTradeAddress
func m105(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 29) && func() bool {
		p944, ok := d.Parent(node)
		return ok && ((ix.Code(p944) == 60) && func() bool {
			p945, ok := d.Parent(p944)
			return ok && ((ix.Code(p945) == 57) && func() bool {
				p946, ok := d.Parent(p945)
				return ok && ((ix.Code(p946) == 35) && func() bool {
					p947, ok := d.Parent(p946)
					return ok && ((ix.Code(p947) == 34) && func() bool { p948, ok := d.Parent(p947); return ok && (p948 == 0) }())
				}())
			}())
		}())
	}())
}

func r105(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000455] count(ram:CountryID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 30)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000455", Flag: "error", Message: "Element 'ram:CountryID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000456] count(ram:CountrySubDivisionName)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 80)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000456", Flag: "error", Message: "Element 'ram:CountrySubDivisionName' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty/ram:PostalTradeAddress/ram:CountryID
func m106(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 30) && func() bool {
		p949, ok := d.Parent(node)
		return ok && ((ix.Code(p949) == 29) && func() bool {
			p950, ok := d.Parent(p949)
			return ok && ((ix.Code(p950) == 60) && func() bool {
				p951, ok := d.Parent(p950)
				return ok && ((ix.Code(p951) == 57) && func() bool {
					p952, ok := d.Parent(p951)
					return ok && ((ix.Code(p952) == 35) && func() bool {
						p953, ok := d.Parent(p952)
						return ok && ((ix.Code(p953) == 34) && func() bool { p954, ok := d.Parent(p953); return ok && (p954 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r106(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue7 := .
	v_codeValue7 := c0
	_ = v_codeValue7
	// [FX-SCH-A-000457] string-length($codeValue7)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=7]/enumeration[@value=$codeValue7]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue7)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x955 rt.Node) bool { return extDoc0().IsName(x955, "", "codedb") }), func(n956 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n956), func(x957 rt.Node) bool { return extDoc0().IsName(x957, "", "cl") }), func(p958 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p958, "", "id")), rt.DecInt(7), rt.Eq)
		})
	}), func(n959 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n959), func(x960 rt.Node) bool { return extDoc0().IsName(x960, "", "enumeration") }), func(p961 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p961, "", "value"), d.StringValue(v_codeValue7), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000457", Flag: "error", Message: "Value of 'ram:CountryID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty/ram:SpecifiedLegalOrganization
func m107(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 27) && func() bool {
		p962, ok := d.Parent(node)
		return ok && ((ix.Code(p962) == 60) && func() bool {
			p963, ok := d.Parent(p962)
			return ok && ((ix.Code(p963) == 57) && func() bool {
				p964, ok := d.Parent(p963)
				return ok && ((ix.Code(p964) == 35) && func() bool {
					p965, ok := d.Parent(p964)
					return ok && ((ix.Code(p965) == 34) && func() bool { p966, ok := d.Parent(p965); return ok && (p966 == 0) }())
				}())
			}())
		}())
	}())
}

func r107(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:SpecifiedLegalOrganization' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty/ram:SpecifiedTaxRegistration
func m108(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 31) && func() bool {
		p967, ok := d.Parent(node)
		return ok && ((ix.Code(p967) == 60) && func() bool {
			p968, ok := d.Parent(p967)
			return ok && ((ix.Code(p968) == 57) && func() bool {
				p969, ok := d.Parent(p968)
				return ok && ((ix.Code(p969) == 35) && func() bool {
					p970, ok := d.Parent(p969)
					return ok && ((ix.Code(p970) == 34) && func() bool { p971, ok := d.Parent(p970); return ok && (p971 == 0) }())
				}())
			}())
		}())
	}())
}

func r108(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:SpecifiedTaxRegistration' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeDelivery/ram:ShipToTradeParty/ram:URIUniversalCommunication
func m109(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 65) && func() bool {
		p972, ok := d.Parent(node)
		return ok && ((ix.Code(p972) == 60) && func() bool {
			p973, ok := d.Parent(p972)
			return ok && ((ix.Code(p973) == 57) && func() bool {
				p974, ok := d.Parent(p973)
				return ok && ((ix.Code(p974) == 35) && func() bool {
					p975, ok := d.Parent(p974)
					return ok && ((ix.Code(p975) == 34) && func() bool { p976, ok := d.Parent(p975); return ok && (p976 == 0) }())
				}())
			}())
		}())
	}())
}

func r109(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:URIUniversalCommunication' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement
func m110(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 2) && func() bool {
		p977, ok := d.Parent(node)
		return ok && ((ix.Code(p977) == 35) && func() bool {
			p978, ok := d.Parent(p977)
			return ok && ((ix.Code(p978) == 34) && func() bool { p979, ok := d.Parent(p978); return ok && (p979 == 0) }())
		}())
	}())
}

func r110(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000172] count(ram:PaymentReference)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 68)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000172", Flag: "error", Message: "Element 'ram:PaymentReference' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000038] count(ram:InvoiceCurrencyCode)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 46)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000038", Flag: "error", Message: "Element 'ram:InvoiceCurrencyCode' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000173] count(ram:ApplicableTradeTax)>=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 1)), rt.DecInt(1), rt.Ge)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000173", Flag: "error", Message: "Element 'ram:ApplicableTradeTax' must occur at least 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000174] count(ram:SpecifiedTradePaymentTerms)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 84)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000174", Flag: "error", Message: "Element 'ram:SpecifiedTradePaymentTerms' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000039] count(ram:SpecifiedTradeSettlementHeaderMonetarySummation)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 37)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000039", Flag: "error", Message: "Element 'ram:SpecifiedTradeSettlementHeaderMonetarySummation' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000175] count(ram:ReceivableSpecifiedTradeAccountingAccount)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 85)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000175", Flag: "error", Message: "Element 'ram:ReceivableSpecifiedTradeAccountingAccount' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax
func m111(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 1) && func() bool {
		p980, ok := d.Parent(node)
		return ok && ((ix.Code(p980) == 2) && func() bool {
			p981, ok := d.Parent(p980)
			return ok && ((ix.Code(p981) == 35) && func() bool {
				p982, ok := d.Parent(p981)
				return ok && ((ix.Code(p982) == 34) && func() bool { p983, ok := d.Parent(p982); return ok && (p983 == 0) }())
			}())
		}())
	}())
}

func r111(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000176] count(ram:CalculatedAmount)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 4)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000176", Flag: "error", Message: "Element 'ram:CalculatedAmount' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000458] count(ram:TypeCode)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000458", Flag: "error", Message: "Element 'ram:TypeCode' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000177] count(ram:BasisAmount)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 3)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000177", Flag: "error", Message: "Element 'ram:BasisAmount' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000178] count(ram:CategoryCode)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 5)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000178", Flag: "error", Message: "Element 'ram:CategoryCode' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:BasisAmount
func m112(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p984, ok := d.Parent(node)
		return ok && ((ix.Code(p984) == 1) && func() bool {
			p985, ok := d.Parent(p984)
			return ok && ((ix.Code(p985) == 2) && func() bool {
				p986, ok := d.Parent(p985)
				return ok && ((ix.Code(p986) == 35) && func() bool {
					p987, ok := d.Parent(p986)
					return ok && ((ix.Code(p987) == 34) && func() bool { p988, ok := d.Parent(p987); return ok && (p988 == 0) }())
				}())
			}())
		}())
	}())
}

func r112(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CalculatedAmount
func m113(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool {
		p989, ok := d.Parent(node)
		return ok && ((ix.Code(p989) == 1) && func() bool {
			p990, ok := d.Parent(p989)
			return ok && ((ix.Code(p990) == 2) && func() bool {
				p991, ok := d.Parent(p990)
				return ok && ((ix.Code(p991) == 35) && func() bool {
					p992, ok := d.Parent(p991)
					return ok && ((ix.Code(p992) == 34) && func() bool { p993, ok := d.Parent(p992); return ok && (p993 == 0) }())
				}())
			}())
		}())
	}())
}

func r113(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:CategoryCode
func m114(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p994, ok := d.Parent(node)
		return ok && ((ix.Code(p994) == 1) && func() bool {
			p995, ok := d.Parent(p994)
			return ok && ((ix.Code(p995) == 2) && func() bool {
				p996, ok := d.Parent(p995)
				return ok && ((ix.Code(p996) == 35) && func() bool {
					p997, ok := d.Parent(p996)
					return ok && ((ix.Code(p997) == 34) && func() bool { p998, ok := d.Parent(p997); return ok && (p998 == 0) }())
				}())
			}())
		}())
	}())
}

func r114(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue14 := .
	v_codeValue14 := c0
	_ = v_codeValue14
	// [FX-SCH-A-000179] string-length($codeValue14)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=14]/enumeration[@value=$codeValue14]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue14)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x999 rt.Node) bool { return extDoc0().IsName(x999, "", "codedb") }), func(n1000 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1000), func(x1001 rt.Node) bool { return extDoc0().IsName(x1001, "", "cl") }), func(p1002 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1002, "", "id")), rt.DecInt(14), rt.Eq)
		})
	}), func(n1003 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1003), func(x1004 rt.Node) bool { return extDoc0().IsName(x1004, "", "enumeration") }), func(p1005 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1005, "", "value"), d.StringValue(v_codeValue14), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000179", Flag: "error", Message: "Value of 'ram:CategoryCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:DueDateTypeCode
func m115(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool {
		p1006, ok := d.Parent(node)
		return ok && ((ix.Code(p1006) == 1) && func() bool {
			p1007, ok := d.Parent(p1006)
			return ok && ((ix.Code(p1007) == 2) && func() bool {
				p1008, ok := d.Parent(p1007)
				return ok && ((ix.Code(p1008) == 35) && func() bool {
					p1009, ok := d.Parent(p1008)
					return ok && ((ix.Code(p1009) == 34) && func() bool { p1010, ok := d.Parent(p1009); return ok && (p1010 == 0) }())
				}())
			}())
		}())
	}())
}

func r115(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue16 := .
	v_codeValue16 := c0
	_ = v_codeValue16
	// [FX-SCH-A-000180] string-length($codeValue16)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=16]/enumeration[@value=$codeValue16]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue16)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1011 rt.Node) bool { return extDoc0().IsName(x1011, "", "codedb") }), func(n1012 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1012), func(x1013 rt.Node) bool { return extDoc0().IsName(x1013, "", "cl") }), func(p1014 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1014, "", "id")), rt.DecInt(16), rt.Eq)
		})
	}), func(n1015 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1015), func(x1016 rt.Node) bool { return extDoc0().IsName(x1016, "", "enumeration") }), func(p1017 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1017, "", "value"), d.StringValue(v_codeValue16), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000180", Flag: "error", Message: "Value of 'ram:DueDateTypeCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:ExemptionReasonCode
func m116(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 11) && func() bool {
		p1018, ok := d.Parent(node)
		return ok && ((ix.Code(p1018) == 1) && func() bool {
			p1019, ok := d.Parent(p1018)
			return ok && ((ix.Code(p1019) == 2) && func() bool {
				p1020, ok := d.Parent(p1019)
				return ok && ((ix.Code(p1020) == 35) && func() bool {
					p1021, ok := d.Parent(p1020)
					return ok && ((ix.Code(p1021) == 34) && func() bool { p1022, ok := d.Parent(p1021); return ok && (p1022 == 0) }())
				}())
			}())
		}())
	}())
}

func r116(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue15 := .
	v_codeValue15 := c0
	_ = v_codeValue15
	// [FX-SCH-A-000181] string-length($codeValue15)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=15]/enumeration[@value=$codeValue15]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue15)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1023 rt.Node) bool { return extDoc0().IsName(x1023, "", "codedb") }), func(n1024 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1024), func(x1025 rt.Node) bool { return extDoc0().IsName(x1025, "", "cl") }), func(p1026 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1026, "", "id")), rt.DecInt(15), rt.Eq)
		})
	}), func(n1027 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1027), func(x1028 rt.Node) bool { return extDoc0().IsName(x1028, "", "enumeration") }), func(p1029 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1029, "", "value"), d.StringValue(v_codeValue15), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000181", Flag: "error", Message: "Value of 'ram:ExemptionReasonCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ApplicableTradeTax/ram:TypeCode
func m117(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p1030, ok := d.Parent(node)
		return ok && ((ix.Code(p1030) == 1) && func() bool {
			p1031, ok := d.Parent(p1030)
			return ok && ((ix.Code(p1031) == 2) && func() bool {
				p1032, ok := d.Parent(p1031)
				return ok && ((ix.Code(p1032) == 35) && func() bool {
					p1033, ok := d.Parent(p1032)
					return ok && ((ix.Code(p1033) == 34) && func() bool { p1034, ok := d.Parent(p1033); return ok && (p1034 == 0) }())
				}())
			}())
		}())
	}())
}

func r117(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue13 := .
	v_codeValue13 := c0
	_ = v_codeValue13
	// [FX-SCH-A-000459] string-length($codeValue13)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=13]/enumeration[@value=$codeValue13]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue13)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1035 rt.Node) bool { return extDoc0().IsName(x1035, "", "codedb") }), func(n1036 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1036), func(x1037 rt.Node) bool { return extDoc0().IsName(x1037, "", "cl") }), func(p1038 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1038, "", "id")), rt.DecInt(13), rt.Eq)
		})
	}), func(n1039 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1039), func(x1040 rt.Node) bool { return extDoc0().IsName(x1040, "", "enumeration") }), func(p1041 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1041, "", "value"), d.StringValue(v_codeValue13), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000459", Flag: "error", Message: "Value of 'ram:TypeCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:BillingSpecifiedPeriod/ram:EndDateTime/udt:DateTimeString
func m118(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool {
		p1042, ok := d.Parent(node)
		return ok && ((ix.Code(p1042) == 13) && func() bool {
			p1043, ok := d.Parent(p1042)
			return ok && ((ix.Code(p1043) == 12) && func() bool {
				p1044, ok := d.Parent(p1043)
				return ok && ((ix.Code(p1044) == 2) && func() bool {
					p1045, ok := d.Parent(p1044)
					return ok && ((ix.Code(p1045) == 35) && func() bool {
						p1046, ok := d.Parent(p1045)
						return ok && ((ix.Code(p1046) == 34) && func() bool { p1047, ok := d.Parent(p1046); return ok && (p1047 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r118(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue3 := @format
	v_codeValue3 := d.AttrSeq(c0, "", "format")
	_ = v_codeValue3
	// [FX-SCH-A-000460] @format
	if !(rt.Exists(d.AttrSeq(c0, "", "format"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000460", Flag: "error", Message: "Attribute '@format' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000461] string-length($codeValue3)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=3]/enumeration[@value=$codeValue3]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue3)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1048 rt.Node) bool { return extDoc0().IsName(x1048, "", "codedb") }), func(n1049 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1049), func(x1050 rt.Node) bool { return extDoc0().IsName(x1050, "", "cl") }), func(p1051 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1051, "", "id")), rt.DecInt(3), rt.Eq)
		})
	}), func(n1052 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1052), func(x1053 rt.Node) bool { return extDoc0().IsName(x1053, "", "enumeration") }), func(p1054 rt.Node) bool {
			return rt.AnyStr2(extDoc0().AttrSeq(p1054, "", "value"), v_codeValue3, rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000461", Flag: "error", Message: "Value of '@format' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:BillingSpecifiedPeriod/ram:StartDateTime/udt:DateTimeString
func m119(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool {
		p1055, ok := d.Parent(node)
		return ok && ((ix.Code(p1055) == 15) && func() bool {
			p1056, ok := d.Parent(p1055)
			return ok && ((ix.Code(p1056) == 12) && func() bool {
				p1057, ok := d.Parent(p1056)
				return ok && ((ix.Code(p1057) == 2) && func() bool {
					p1058, ok := d.Parent(p1057)
					return ok && ((ix.Code(p1058) == 35) && func() bool {
						p1059, ok := d.Parent(p1058)
						return ok && ((ix.Code(p1059) == 34) && func() bool { p1060, ok := d.Parent(p1059); return ok && (p1060 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r119(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue3 := @format
	v_codeValue3 := d.AttrSeq(c0, "", "format")
	_ = v_codeValue3
	// [FX-SCH-A-000462] @format
	if !(rt.Exists(d.AttrSeq(c0, "", "format"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000462", Flag: "error", Message: "Attribute '@format' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000463] string-length($codeValue3)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=3]/enumeration[@value=$codeValue3]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue3)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1061 rt.Node) bool { return extDoc0().IsName(x1061, "", "codedb") }), func(n1062 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1062), func(x1063 rt.Node) bool { return extDoc0().IsName(x1063, "", "cl") }), func(p1064 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1064, "", "id")), rt.DecInt(3), rt.Eq)
		})
	}), func(n1065 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1065), func(x1066 rt.Node) bool { return extDoc0().IsName(x1066, "", "enumeration") }), func(p1067 rt.Node) bool {
			return rt.AnyStr2(extDoc0().AttrSeq(p1067, "", "value"), v_codeValue3, rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000463", Flag: "error", Message: "Value of '@format' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:CreditorReferenceID
func m120(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 86) && func() bool {
		p1068, ok := d.Parent(node)
		return ok && ((ix.Code(p1068) == 2) && func() bool {
			p1069, ok := d.Parent(p1068)
			return ok && ((ix.Code(p1069) == 35) && func() bool {
				p1070, ok := d.Parent(p1069)
				return ok && ((ix.Code(p1070) == 34) && func() bool { p1071, ok := d.Parent(p1070); return ok && (p1071 == 0) }())
			}())
		}())
	}())
}

func r120(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceCurrencyCode
func m121(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 46) && func() bool {
		p1072, ok := d.Parent(node)
		return ok && ((ix.Code(p1072) == 2) && func() bool {
			p1073, ok := d.Parent(p1072)
			return ok && ((ix.Code(p1073) == 35) && func() bool {
				p1074, ok := d.Parent(p1073)
				return ok && ((ix.Code(p1074) == 34) && func() bool { p1075, ok := d.Parent(p1074); return ok && (p1075 == 0) }())
			}())
		}())
	}())
}

func r121(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue11 := .
	v_codeValue11 := c0
	_ = v_codeValue11
	// [FX-SCH-A-000464] string-length($codeValue11)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=11]/enumeration[@value=$codeValue11]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue11)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1076 rt.Node) bool { return extDoc0().IsName(x1076, "", "codedb") }), func(n1077 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1077), func(x1078 rt.Node) bool { return extDoc0().IsName(x1078, "", "cl") }), func(p1079 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1079, "", "id")), rt.DecInt(11), rt.Eq)
		})
	}), func(n1080 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1080), func(x1081 rt.Node) bool { return extDoc0().IsName(x1081, "", "enumeration") }), func(p1082 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1082, "", "value"), d.StringValue(v_codeValue11), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000464", Flag: "error", Message: "Value of 'ram:InvoiceCurrencyCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceReferencedDocument/ram:FormattedIssueDateTime/qdt:DateTimeString
func m122(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 87) && func() bool {
		p1083, ok := d.Parent(node)
		return ok && ((ix.Code(p1083) == 79) && func() bool {
			p1084, ok := d.Parent(p1083)
			return ok && ((ix.Code(p1084) == 72) && func() bool {
				p1085, ok := d.Parent(p1084)
				return ok && ((ix.Code(p1085) == 2) && func() bool {
					p1086, ok := d.Parent(p1085)
					return ok && ((ix.Code(p1086) == 35) && func() bool {
						p1087, ok := d.Parent(p1086)
						return ok && ((ix.Code(p1087) == 34) && func() bool { p1088, ok := d.Parent(p1087); return ok && (p1088 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r122(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue21 := @format
	v_codeValue21 := d.AttrSeq(c0, "", "format")
	_ = v_codeValue21
	// [FX-SCH-A-000465] @format
	if !(rt.Exists(d.AttrSeq(c0, "", "format"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000465", Flag: "error", Message: "Attribute '@format' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000466] string-length($codeValue21)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=21]/enumeration[@value=$codeValue21]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue21)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1089 rt.Node) bool { return extDoc0().IsName(x1089, "", "codedb") }), func(n1090 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1090), func(x1091 rt.Node) bool { return extDoc0().IsName(x1091, "", "cl") }), func(p1092 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1092, "", "id")), rt.DecInt(21), rt.Eq)
		})
	}), func(n1093 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1093), func(x1094 rt.Node) bool { return extDoc0().IsName(x1094, "", "enumeration") }), func(p1095 rt.Node) bool {
			return rt.AnyStr2(extDoc0().AttrSeq(p1095, "", "value"), v_codeValue21, rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000466", Flag: "error", Message: "Value of '@format' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:InvoiceReferencedDocument/ram:IssuerAssignedID
func m123(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 73) && func() bool {
		p1096, ok := d.Parent(node)
		return ok && ((ix.Code(p1096) == 72) && func() bool {
			p1097, ok := d.Parent(p1096)
			return ok && ((ix.Code(p1097) == 2) && func() bool {
				p1098, ok := d.Parent(p1097)
				return ok && ((ix.Code(p1098) == 35) && func() bool {
					p1099, ok := d.Parent(p1098)
					return ok && ((ix.Code(p1099) == 34) && func() bool { p1100, ok := d.Parent(p1099); return ok && (p1100 == 0) }())
				}())
			}())
		}())
	}())
}

func r123(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayeeTradeParty
func m124(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 23) && func() bool {
		p1101, ok := d.Parent(node)
		return ok && ((ix.Code(p1101) == 2) && func() bool {
			p1102, ok := d.Parent(p1101)
			return ok && ((ix.Code(p1102) == 35) && func() bool {
				p1103, ok := d.Parent(p1102)
				return ok && ((ix.Code(p1103) == 34) && func() bool { p1104, ok := d.Parent(p1103); return ok && (p1104 == 0) }())
			}())
		}())
	}())
}

func r124(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000467] count(ram:ID)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 26)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000467", Flag: "error", Message: "Element 'ram:ID' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000468] count(ram:GlobalID)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 32)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000468", Flag: "error", Message: "Element 'ram:GlobalID' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000469] count(ram:Name)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 24)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000469", Flag: "error", Message: "Element 'ram:Name' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayeeTradeParty/ram:GlobalID
func m125(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 32) && func() bool {
		p1105, ok := d.Parent(node)
		return ok && ((ix.Code(p1105) == 23) && func() bool {
			p1106, ok := d.Parent(p1105)
			return ok && ((ix.Code(p1106) == 2) && func() bool {
				p1107, ok := d.Parent(p1106)
				return ok && ((ix.Code(p1107) == 35) && func() bool {
					p1108, ok := d.Parent(p1107)
					return ok && ((ix.Code(p1108) == 34) && func() bool { p1109, ok := d.Parent(p1108); return ok && (p1109 == 0) }())
				}())
			}())
		}())
	}())
}

func r125(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue5 := @schemeID
	v_codeValue5 := d.AttrSeq(c0, "", "schemeID")
	_ = v_codeValue5
	// [FX-SCH-A-000470] @schemeID
	if !(rt.Exists(d.AttrSeq(c0, "", "schemeID"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000470", Flag: "error", Message: "Attribute '@schemeID' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000471] string-length($codeValue5)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=5]/enumeration[@value=$codeValue5]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue5)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1110 rt.Node) bool { return extDoc0().IsName(x1110, "", "codedb") }), func(n1111 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1111), func(x1112 rt.Node) bool { return extDoc0().IsName(x1112, "", "cl") }), func(p1113 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1113, "", "id")), rt.DecInt(5), rt.Eq)
		})
	}), func(n1114 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1114), func(x1115 rt.Node) bool { return extDoc0().IsName(x1115, "", "enumeration") }), func(p1116 rt.Node) bool {
			return rt.AnyStr2(extDoc0().AttrSeq(p1116, "", "value"), v_codeValue5, rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000471", Flag: "error", Message: "Value of '@schemeID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayeeTradeParty/ram:ID
func m126(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p1117, ok := d.Parent(node)
		return ok && ((ix.Code(p1117) == 23) && func() bool {
			p1118, ok := d.Parent(p1117)
			return ok && ((ix.Code(p1118) == 2) && func() bool {
				p1119, ok := d.Parent(p1118)
				return ok && ((ix.Code(p1119) == 35) && func() bool {
					p1120, ok := d.Parent(p1119)
					return ok && ((ix.Code(p1120) == 34) && func() bool { p1121, ok := d.Parent(p1120); return ok && (p1121 == 0) }())
				}())
			}())
		}())
	}())
}

func r126(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayeeTradeParty/ram:PostalTradeAddress
func m127(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 29) && func() bool {
		p1122, ok := d.Parent(node)
		return ok && ((ix.Code(p1122) == 23) && func() bool {
			p1123, ok := d.Parent(p1122)
			return ok && ((ix.Code(p1123) == 2) && func() bool {
				p1124, ok := d.Parent(p1123)
				return ok && ((ix.Code(p1124) == 35) && func() bool {
					p1125, ok := d.Parent(p1124)
					return ok && ((ix.Code(p1125) == 34) && func() bool { p1126, ok := d.Parent(p1125); return ok && (p1126 == 0) }())
				}())
			}())
		}())
	}())
}

func r127(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:PostalTradeAddress' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayeeTradeParty/ram:SpecifiedLegalOrganization/ram:ID
func m128(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p1127, ok := d.Parent(node)
		return ok && ((ix.Code(p1127) == 27) && func() bool {
			p1128, ok := d.Parent(p1127)
			return ok && ((ix.Code(p1128) == 23) && func() bool {
				p1129, ok := d.Parent(p1128)
				return ok && ((ix.Code(p1129) == 2) && func() bool {
					p1130, ok := d.Parent(p1129)
					return ok && ((ix.Code(p1130) == 35) && func() bool {
						p1131, ok := d.Parent(p1130)
						return ok && ((ix.Code(p1131) == 34) && func() bool { p1132, ok := d.Parent(p1131); return ok && (p1132 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r128(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue6 := @schemeID
	v_codeValue6 := d.AttrSeq(c0, "", "schemeID")
	_ = v_codeValue6
	// [FX-SCH-A-000472] string-length($codeValue6)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=6]/enumeration[@value=$codeValue6]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue6)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1133 rt.Node) bool { return extDoc0().IsName(x1133, "", "codedb") }), func(n1134 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1134), func(x1135 rt.Node) bool { return extDoc0().IsName(x1135, "", "cl") }), func(p1136 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1136, "", "id")), rt.DecInt(6), rt.Eq)
		})
	}), func(n1137 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1137), func(x1138 rt.Node) bool { return extDoc0().IsName(x1138, "", "enumeration") }), func(p1139 rt.Node) bool {
			return rt.AnyStr2(extDoc0().AttrSeq(p1139, "", "value"), v_codeValue6, rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000472", Flag: "error", Message: "Value of '@schemeID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayeeTradeParty/ram:SpecifiedLegalOrganization/ram:TradingBusinessName
func m129(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 81) && func() bool {
		p1140, ok := d.Parent(node)
		return ok && ((ix.Code(p1140) == 27) && func() bool {
			p1141, ok := d.Parent(p1140)
			return ok && ((ix.Code(p1141) == 23) && func() bool {
				p1142, ok := d.Parent(p1141)
				return ok && ((ix.Code(p1142) == 2) && func() bool {
					p1143, ok := d.Parent(p1142)
					return ok && ((ix.Code(p1143) == 35) && func() bool {
						p1144, ok := d.Parent(p1143)
						return ok && ((ix.Code(p1144) == 34) && func() bool { p1145, ok := d.Parent(p1144); return ok && (p1145 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r129(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:TradingBusinessName' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayeeTradeParty/ram:SpecifiedTaxRegistration
func m130(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 31) && func() bool {
		p1146, ok := d.Parent(node)
		return ok && ((ix.Code(p1146) == 23) && func() bool {
			p1147, ok := d.Parent(p1146)
			return ok && ((ix.Code(p1147) == 2) && func() bool {
				p1148, ok := d.Parent(p1147)
				return ok && ((ix.Code(p1148) == 35) && func() bool {
					p1149, ok := d.Parent(p1148)
					return ok && ((ix.Code(p1149) == 34) && func() bool { p1150, ok := d.Parent(p1149); return ok && (p1150 == 0) }())
				}())
			}())
		}())
	}())
}

func r130(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:SpecifiedTaxRegistration' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:PayeeTradeParty/ram:URIUniversalCommunication
func m131(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 65) && func() bool {
		p1151, ok := d.Parent(node)
		return ok && ((ix.Code(p1151) == 23) && func() bool {
			p1152, ok := d.Parent(p1151)
			return ok && ((ix.Code(p1152) == 2) && func() bool {
				p1153, ok := d.Parent(p1152)
				return ok && ((ix.Code(p1153) == 35) && func() bool {
					p1154, ok := d.Parent(p1153)
					return ok && ((ix.Code(p1154) == 34) && func() bool { p1155, ok := d.Parent(p1154); return ok && (p1155 == 0) }())
				}())
			}())
		}())
	}())
}

func r131(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:URIUniversalCommunication' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:ReceivableSpecifiedTradeAccountingAccount/ram:ID
func m132(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 26) && func() bool {
		p1156, ok := d.Parent(node)
		return ok && ((ix.Code(p1156) == 85) && func() bool {
			p1157, ok := d.Parent(p1156)
			return ok && ((ix.Code(p1157) == 2) && func() bool {
				p1158, ok := d.Parent(p1157)
				return ok && ((ix.Code(p1158) == 35) && func() bool {
					p1159, ok := d.Parent(p1158)
					return ok && ((ix.Code(p1159) == 34) && func() bool { p1160, ok := d.Parent(p1159); return ok && (p1160 == 0) }())
				}())
			}())
		}())
	}())
}

func r132(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ not(ram:ChargeIndicator/udt:Indicator="false") and  not(ram:ChargeIndicator/udt:Indicator="true")]
func m133(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && (!rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 16), func(n1161 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1161, 17) })), "false", rt.Eq) && !rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 16), func(n1162 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1162, 17) })), "true", rt.Eq)) && func() bool {
		p1163, ok := d.Parent(node)
		return ok && ((ix.Code(p1163) == 2) && func() bool {
			p1164, ok := d.Parent(p1163)
			return ok && ((ix.Code(p1164) == 35) && func() bool {
				p1165, ok := d.Parent(p1164)
				return ok && ((ix.Code(p1165) == 34) && func() bool { p1166, ok := d.Parent(p1165); return ok && (p1166 == 0) }())
			}())
		}())
	}())
}

func r133(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element variant 'ram:SpecifiedTradeAllowanceCharge[ not(ram:ChargeIndicator/udt:Indicator=\"false\") and not(ram:ChargeIndicator/udt:Indicator=\"true\")]' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="false"]
func m134(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 16), func(n1167 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1167, 17) })), "false", rt.Eq) && func() bool {
		p1168, ok := d.Parent(node)
		return ok && ((ix.Code(p1168) == 2) && func() bool {
			p1169, ok := d.Parent(p1168)
			return ok && ((ix.Code(p1169) == 35) && func() bool {
				p1170, ok := d.Parent(p1169)
				return ok && ((ix.Code(p1170) == 34) && func() bool { p1171, ok := d.Parent(p1170); return ok && (p1171 == 0) }())
			}())
		}())
	}())
}

func r134(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000183] count(ram:ChargeIndicator)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 16)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000183", Flag: "error", Message: "Element 'ram:ChargeIndicator' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000184] count(ram:ActualAmount)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 19)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000184", Flag: "error", Message: "Element 'ram:ActualAmount' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000185] count(ram:CategoryTradeTax)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 20)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000185", Flag: "error", Message: "Element 'ram:CategoryTradeTax' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="false"]/ram:ActualAmount
func m135(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool {
		p1172, ok := d.Parent(node)
		return ok && ((ix.Code(p1172) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1172, 16), func(n1173 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1173, 17) })), "false", rt.Eq) && func() bool {
			p1174, ok := d.Parent(p1172)
			return ok && ((ix.Code(p1174) == 2) && func() bool {
				p1175, ok := d.Parent(p1174)
				return ok && ((ix.Code(p1175) == 35) && func() bool {
					p1176, ok := d.Parent(p1175)
					return ok && ((ix.Code(p1176) == 34) && func() bool { p1177, ok := d.Parent(p1176); return ok && (p1177 == 0) }())
				}())
			}())
		}())
	}())
}

func r135(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="false"]/ram:BasisAmount
func m136(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p1178, ok := d.Parent(node)
		return ok && ((ix.Code(p1178) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1178, 16), func(n1179 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1179, 17) })), "false", rt.Eq) && func() bool {
			p1180, ok := d.Parent(p1178)
			return ok && ((ix.Code(p1180) == 2) && func() bool {
				p1181, ok := d.Parent(p1180)
				return ok && ((ix.Code(p1181) == 35) && func() bool {
					p1182, ok := d.Parent(p1181)
					return ok && ((ix.Code(p1182) == 34) && func() bool { p1183, ok := d.Parent(p1182); return ok && (p1183 == 0) }())
				}())
			}())
		}())
	}())
}

func r136(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="false"]/ram:CategoryTradeTax
func m137(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && func() bool {
		p1184, ok := d.Parent(node)
		return ok && ((ix.Code(p1184) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1184, 16), func(n1185 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1185, 17) })), "false", rt.Eq) && func() bool {
			p1186, ok := d.Parent(p1184)
			return ok && ((ix.Code(p1186) == 2) && func() bool {
				p1187, ok := d.Parent(p1186)
				return ok && ((ix.Code(p1187) == 35) && func() bool {
					p1188, ok := d.Parent(p1187)
					return ok && ((ix.Code(p1188) == 34) && func() bool { p1189, ok := d.Parent(p1188); return ok && (p1189 == 0) }())
				}())
			}())
		}())
	}())
}

func r137(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000473] count(ram:TypeCode)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000473", Flag: "error", Message: "Element 'ram:TypeCode' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000474] count(ram:CategoryCode)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 5)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000474", Flag: "error", Message: "Element 'ram:CategoryCode' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="false"]/ram:CategoryTradeTax/ram:BasisAmount
func m138(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p1190, ok := d.Parent(node)
		return ok && ((ix.Code(p1190) == 20) && func() bool {
			p1191, ok := d.Parent(p1190)
			return ok && ((ix.Code(p1191) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1191, 16), func(n1192 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1192, 17) })), "false", rt.Eq) && func() bool {
				p1193, ok := d.Parent(p1191)
				return ok && ((ix.Code(p1193) == 2) && func() bool {
					p1194, ok := d.Parent(p1193)
					return ok && ((ix.Code(p1194) == 35) && func() bool {
						p1195, ok := d.Parent(p1194)
						return ok && ((ix.Code(p1195) == 34) && func() bool { p1196, ok := d.Parent(p1195); return ok && (p1196 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r138(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:BasisAmount' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="false"]/ram:CategoryTradeTax/ram:CalculatedAmount
func m139(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool {
		p1197, ok := d.Parent(node)
		return ok && ((ix.Code(p1197) == 20) && func() bool {
			p1198, ok := d.Parent(p1197)
			return ok && ((ix.Code(p1198) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1198, 16), func(n1199 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1199, 17) })), "false", rt.Eq) && func() bool {
				p1200, ok := d.Parent(p1198)
				return ok && ((ix.Code(p1200) == 2) && func() bool {
					p1201, ok := d.Parent(p1200)
					return ok && ((ix.Code(p1201) == 35) && func() bool {
						p1202, ok := d.Parent(p1201)
						return ok && ((ix.Code(p1202) == 34) && func() bool { p1203, ok := d.Parent(p1202); return ok && (p1203 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r139(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:CalculatedAmount' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="false"]/ram:CategoryTradeTax/ram:CategoryCode
func m140(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p1204, ok := d.Parent(node)
		return ok && ((ix.Code(p1204) == 20) && func() bool {
			p1205, ok := d.Parent(p1204)
			return ok && ((ix.Code(p1205) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1205, 16), func(n1206 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1206, 17) })), "false", rt.Eq) && func() bool {
				p1207, ok := d.Parent(p1205)
				return ok && ((ix.Code(p1207) == 2) && func() bool {
					p1208, ok := d.Parent(p1207)
					return ok && ((ix.Code(p1208) == 35) && func() bool {
						p1209, ok := d.Parent(p1208)
						return ok && ((ix.Code(p1209) == 34) && func() bool { p1210, ok := d.Parent(p1209); return ok && (p1210 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r140(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue14 := .
	v_codeValue14 := c0
	_ = v_codeValue14
	// [FX-SCH-A-000475] string-length($codeValue14)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=14]/enumeration[@value=$codeValue14]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue14)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1211 rt.Node) bool { return extDoc0().IsName(x1211, "", "codedb") }), func(n1212 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1212), func(x1213 rt.Node) bool { return extDoc0().IsName(x1213, "", "cl") }), func(p1214 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1214, "", "id")), rt.DecInt(14), rt.Eq)
		})
	}), func(n1215 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1215), func(x1216 rt.Node) bool { return extDoc0().IsName(x1216, "", "enumeration") }), func(p1217 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1217, "", "value"), d.StringValue(v_codeValue14), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000475", Flag: "error", Message: "Value of 'ram:CategoryCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="false"]/ram:CategoryTradeTax/ram:DueDateTypeCode
func m141(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool {
		p1218, ok := d.Parent(node)
		return ok && ((ix.Code(p1218) == 20) && func() bool {
			p1219, ok := d.Parent(p1218)
			return ok && ((ix.Code(p1219) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1219, 16), func(n1220 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1220, 17) })), "false", rt.Eq) && func() bool {
				p1221, ok := d.Parent(p1219)
				return ok && ((ix.Code(p1221) == 2) && func() bool {
					p1222, ok := d.Parent(p1221)
					return ok && ((ix.Code(p1222) == 35) && func() bool {
						p1223, ok := d.Parent(p1222)
						return ok && ((ix.Code(p1223) == 34) && func() bool { p1224, ok := d.Parent(p1223); return ok && (p1224 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r141(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:DueDateTypeCode' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="false"]/ram:CategoryTradeTax/ram:ExemptionReason
func m142(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 10) && func() bool {
		p1225, ok := d.Parent(node)
		return ok && ((ix.Code(p1225) == 20) && func() bool {
			p1226, ok := d.Parent(p1225)
			return ok && ((ix.Code(p1226) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1226, 16), func(n1227 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1227, 17) })), "false", rt.Eq) && func() bool {
				p1228, ok := d.Parent(p1226)
				return ok && ((ix.Code(p1228) == 2) && func() bool {
					p1229, ok := d.Parent(p1228)
					return ok && ((ix.Code(p1229) == 35) && func() bool {
						p1230, ok := d.Parent(p1229)
						return ok && ((ix.Code(p1230) == 34) && func() bool { p1231, ok := d.Parent(p1230); return ok && (p1231 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r142(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:ExemptionReason' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="false"]/ram:CategoryTradeTax/ram:ExemptionReasonCode
func m143(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 11) && func() bool {
		p1232, ok := d.Parent(node)
		return ok && ((ix.Code(p1232) == 20) && func() bool {
			p1233, ok := d.Parent(p1232)
			return ok && ((ix.Code(p1233) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1233, 16), func(n1234 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1234, 17) })), "false", rt.Eq) && func() bool {
				p1235, ok := d.Parent(p1233)
				return ok && ((ix.Code(p1235) == 2) && func() bool {
					p1236, ok := d.Parent(p1235)
					return ok && ((ix.Code(p1236) == 35) && func() bool {
						p1237, ok := d.Parent(p1236)
						return ok && ((ix.Code(p1237) == 34) && func() bool { p1238, ok := d.Parent(p1237); return ok && (p1238 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r143(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:ExemptionReasonCode' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="false"]/ram:CategoryTradeTax/ram:TypeCode
func m144(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p1239, ok := d.Parent(node)
		return ok && ((ix.Code(p1239) == 20) && func() bool {
			p1240, ok := d.Parent(p1239)
			return ok && ((ix.Code(p1240) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1240, 16), func(n1241 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1241, 17) })), "false", rt.Eq) && func() bool {
				p1242, ok := d.Parent(p1240)
				return ok && ((ix.Code(p1242) == 2) && func() bool {
					p1243, ok := d.Parent(p1242)
					return ok && ((ix.Code(p1243) == 35) && func() bool {
						p1244, ok := d.Parent(p1243)
						return ok && ((ix.Code(p1244) == 34) && func() bool { p1245, ok := d.Parent(p1244); return ok && (p1245 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r144(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue13 := .
	v_codeValue13 := c0
	_ = v_codeValue13
	// [FX-SCH-A-000476] string-length($codeValue13)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=13]/enumeration[@value=$codeValue13]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue13)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1246 rt.Node) bool { return extDoc0().IsName(x1246, "", "codedb") }), func(n1247 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1247), func(x1248 rt.Node) bool { return extDoc0().IsName(x1248, "", "cl") }), func(p1249 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1249, "", "id")), rt.DecInt(13), rt.Eq)
		})
	}), func(n1250 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1250), func(x1251 rt.Node) bool { return extDoc0().IsName(x1251, "", "enumeration") }), func(p1252 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1252, "", "value"), d.StringValue(v_codeValue13), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000476", Flag: "error", Message: "Value of 'ram:TypeCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="false"]/ram:ReasonCode
func m145(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 22) && func() bool {
		p1253, ok := d.Parent(node)
		return ok && ((ix.Code(p1253) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1253, 16), func(n1254 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1254, 17) })), "false", rt.Eq) && func() bool {
			p1255, ok := d.Parent(p1253)
			return ok && ((ix.Code(p1255) == 2) && func() bool {
				p1256, ok := d.Parent(p1255)
				return ok && ((ix.Code(p1256) == 35) && func() bool {
					p1257, ok := d.Parent(p1256)
					return ok && ((ix.Code(p1257) == 34) && func() bool { p1258, ok := d.Parent(p1257); return ok && (p1258 == 0) }())
				}())
			}())
		}())
	}())
}

func r145(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue17 := .
	v_codeValue17 := c0
	_ = v_codeValue17
	// [FX-SCH-A-000186] string-length($codeValue17)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=17]/enumeration[@value=$codeValue17]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue17)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1259 rt.Node) bool { return extDoc0().IsName(x1259, "", "codedb") }), func(n1260 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1260), func(x1261 rt.Node) bool { return extDoc0().IsName(x1261, "", "cl") }), func(p1262 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1262, "", "id")), rt.DecInt(17), rt.Eq)
		})
	}), func(n1263 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1263), func(x1264 rt.Node) bool { return extDoc0().IsName(x1264, "", "enumeration") }), func(p1265 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1265, "", "value"), d.StringValue(v_codeValue17), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000186", Flag: "error", Message: "Value of 'ram:ReasonCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]
func m146(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(node, 16), func(n1266 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1266, 17) })), "true", rt.Eq) && func() bool {
		p1267, ok := d.Parent(node)
		return ok && ((ix.Code(p1267) == 2) && func() bool {
			p1268, ok := d.Parent(p1267)
			return ok && ((ix.Code(p1268) == 35) && func() bool {
				p1269, ok := d.Parent(p1268)
				return ok && ((ix.Code(p1269) == 34) && func() bool { p1270, ok := d.Parent(p1269); return ok && (p1270 == 0) }())
			}())
		}())
	}())
}

func r146(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000477] count(ram:ChargeIndicator)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 16)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000477", Flag: "error", Message: "Element 'ram:ChargeIndicator' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000478] count(ram:ActualAmount)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 19)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000478", Flag: "error", Message: "Element 'ram:ActualAmount' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000479] count(ram:CategoryTradeTax)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 20)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000479", Flag: "error", Message: "Element 'ram:CategoryTradeTax' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]/ram:ActualAmount
func m147(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 19) && func() bool {
		p1271, ok := d.Parent(node)
		return ok && ((ix.Code(p1271) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1271, 16), func(n1272 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1272, 17) })), "true", rt.Eq) && func() bool {
			p1273, ok := d.Parent(p1271)
			return ok && ((ix.Code(p1273) == 2) && func() bool {
				p1274, ok := d.Parent(p1273)
				return ok && ((ix.Code(p1274) == 35) && func() bool {
					p1275, ok := d.Parent(p1274)
					return ok && ((ix.Code(p1275) == 34) && func() bool { p1276, ok := d.Parent(p1275); return ok && (p1276 == 0) }())
				}())
			}())
		}())
	}())
}

func r147(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]/ram:BasisAmount
func m148(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p1277, ok := d.Parent(node)
		return ok && ((ix.Code(p1277) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1277, 16), func(n1278 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1278, 17) })), "true", rt.Eq) && func() bool {
			p1279, ok := d.Parent(p1277)
			return ok && ((ix.Code(p1279) == 2) && func() bool {
				p1280, ok := d.Parent(p1279)
				return ok && ((ix.Code(p1280) == 35) && func() bool {
					p1281, ok := d.Parent(p1280)
					return ok && ((ix.Code(p1281) == 34) && func() bool { p1282, ok := d.Parent(p1281); return ok && (p1282 == 0) }())
				}())
			}())
		}())
	}())
}

func r148(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]/ram:CategoryTradeTax
func m149(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 20) && func() bool {
		p1283, ok := d.Parent(node)
		return ok && ((ix.Code(p1283) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1283, 16), func(n1284 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1284, 17) })), "true", rt.Eq) && func() bool {
			p1285, ok := d.Parent(p1283)
			return ok && ((ix.Code(p1285) == 2) && func() bool {
				p1286, ok := d.Parent(p1285)
				return ok && ((ix.Code(p1286) == 35) && func() bool {
					p1287, ok := d.Parent(p1286)
					return ok && ((ix.Code(p1287) == 34) && func() bool { p1288, ok := d.Parent(p1287); return ok && (p1288 == 0) }())
				}())
			}())
		}())
	}())
}

func r149(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000480] count(ram:TypeCode)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000480", Flag: "error", Message: "Element 'ram:TypeCode' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000481] count(ram:CategoryCode)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 5)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000481", Flag: "error", Message: "Element 'ram:CategoryCode' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]/ram:CategoryTradeTax/ram:BasisAmount
func m150(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 3) && func() bool {
		p1289, ok := d.Parent(node)
		return ok && ((ix.Code(p1289) == 20) && func() bool {
			p1290, ok := d.Parent(p1289)
			return ok && ((ix.Code(p1290) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1290, 16), func(n1291 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1291, 17) })), "true", rt.Eq) && func() bool {
				p1292, ok := d.Parent(p1290)
				return ok && ((ix.Code(p1292) == 2) && func() bool {
					p1293, ok := d.Parent(p1292)
					return ok && ((ix.Code(p1293) == 35) && func() bool {
						p1294, ok := d.Parent(p1293)
						return ok && ((ix.Code(p1294) == 34) && func() bool { p1295, ok := d.Parent(p1294); return ok && (p1295 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r150(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:BasisAmount' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]/ram:CategoryTradeTax/ram:CalculatedAmount
func m151(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 4) && func() bool {
		p1296, ok := d.Parent(node)
		return ok && ((ix.Code(p1296) == 20) && func() bool {
			p1297, ok := d.Parent(p1296)
			return ok && ((ix.Code(p1297) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1297, 16), func(n1298 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1298, 17) })), "true", rt.Eq) && func() bool {
				p1299, ok := d.Parent(p1297)
				return ok && ((ix.Code(p1299) == 2) && func() bool {
					p1300, ok := d.Parent(p1299)
					return ok && ((ix.Code(p1300) == 35) && func() bool {
						p1301, ok := d.Parent(p1300)
						return ok && ((ix.Code(p1301) == 34) && func() bool { p1302, ok := d.Parent(p1301); return ok && (p1302 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r151(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:CalculatedAmount' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]/ram:CategoryTradeTax/ram:CategoryCode
func m152(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 5) && func() bool {
		p1303, ok := d.Parent(node)
		return ok && ((ix.Code(p1303) == 20) && func() bool {
			p1304, ok := d.Parent(p1303)
			return ok && ((ix.Code(p1304) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1304, 16), func(n1305 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1305, 17) })), "true", rt.Eq) && func() bool {
				p1306, ok := d.Parent(p1304)
				return ok && ((ix.Code(p1306) == 2) && func() bool {
					p1307, ok := d.Parent(p1306)
					return ok && ((ix.Code(p1307) == 35) && func() bool {
						p1308, ok := d.Parent(p1307)
						return ok && ((ix.Code(p1308) == 34) && func() bool { p1309, ok := d.Parent(p1308); return ok && (p1309 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r152(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue14 := .
	v_codeValue14 := c0
	_ = v_codeValue14
	// [FX-SCH-A-000482] string-length($codeValue14)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=14]/enumeration[@value=$codeValue14]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue14)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1310 rt.Node) bool { return extDoc0().IsName(x1310, "", "codedb") }), func(n1311 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1311), func(x1312 rt.Node) bool { return extDoc0().IsName(x1312, "", "cl") }), func(p1313 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1313, "", "id")), rt.DecInt(14), rt.Eq)
		})
	}), func(n1314 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1314), func(x1315 rt.Node) bool { return extDoc0().IsName(x1315, "", "enumeration") }), func(p1316 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1316, "", "value"), d.StringValue(v_codeValue14), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000482", Flag: "error", Message: "Value of 'ram:CategoryCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]/ram:CategoryTradeTax/ram:DueDateTypeCode
func m153(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 8) && func() bool {
		p1317, ok := d.Parent(node)
		return ok && ((ix.Code(p1317) == 20) && func() bool {
			p1318, ok := d.Parent(p1317)
			return ok && ((ix.Code(p1318) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1318, 16), func(n1319 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1319, 17) })), "true", rt.Eq) && func() bool {
				p1320, ok := d.Parent(p1318)
				return ok && ((ix.Code(p1320) == 2) && func() bool {
					p1321, ok := d.Parent(p1320)
					return ok && ((ix.Code(p1321) == 35) && func() bool {
						p1322, ok := d.Parent(p1321)
						return ok && ((ix.Code(p1322) == 34) && func() bool { p1323, ok := d.Parent(p1322); return ok && (p1323 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r153(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:DueDateTypeCode' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]/ram:CategoryTradeTax/ram:ExemptionReason
func m154(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 10) && func() bool {
		p1324, ok := d.Parent(node)
		return ok && ((ix.Code(p1324) == 20) && func() bool {
			p1325, ok := d.Parent(p1324)
			return ok && ((ix.Code(p1325) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1325, 16), func(n1326 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1326, 17) })), "true", rt.Eq) && func() bool {
				p1327, ok := d.Parent(p1325)
				return ok && ((ix.Code(p1327) == 2) && func() bool {
					p1328, ok := d.Parent(p1327)
					return ok && ((ix.Code(p1328) == 35) && func() bool {
						p1329, ok := d.Parent(p1328)
						return ok && ((ix.Code(p1329) == 34) && func() bool { p1330, ok := d.Parent(p1329); return ok && (p1330 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r154(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:ExemptionReason' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]/ram:CategoryTradeTax/ram:ExemptionReasonCode
func m155(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 11) && func() bool {
		p1331, ok := d.Parent(node)
		return ok && ((ix.Code(p1331) == 20) && func() bool {
			p1332, ok := d.Parent(p1331)
			return ok && ((ix.Code(p1332) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1332, 16), func(n1333 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1333, 17) })), "true", rt.Eq) && func() bool {
				p1334, ok := d.Parent(p1332)
				return ok && ((ix.Code(p1334) == 2) && func() bool {
					p1335, ok := d.Parent(p1334)
					return ok && ((ix.Code(p1335) == 35) && func() bool {
						p1336, ok := d.Parent(p1335)
						return ok && ((ix.Code(p1336) == 34) && func() bool { p1337, ok := d.Parent(p1336); return ok && (p1337 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r155(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element 'ram:ExemptionReasonCode' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]/ram:CategoryTradeTax/ram:TypeCode
func m156(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p1338, ok := d.Parent(node)
		return ok && ((ix.Code(p1338) == 20) && func() bool {
			p1339, ok := d.Parent(p1338)
			return ok && ((ix.Code(p1339) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1339, 16), func(n1340 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1340, 17) })), "true", rt.Eq) && func() bool {
				p1341, ok := d.Parent(p1339)
				return ok && ((ix.Code(p1341) == 2) && func() bool {
					p1342, ok := d.Parent(p1341)
					return ok && ((ix.Code(p1342) == 35) && func() bool {
						p1343, ok := d.Parent(p1342)
						return ok && ((ix.Code(p1343) == 34) && func() bool { p1344, ok := d.Parent(p1343); return ok && (p1344 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r156(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue13 := .
	v_codeValue13 := c0
	_ = v_codeValue13
	// [FX-SCH-A-000483] string-length($codeValue13)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=13]/enumeration[@value=$codeValue13]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue13)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1345 rt.Node) bool { return extDoc0().IsName(x1345, "", "codedb") }), func(n1346 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1346), func(x1347 rt.Node) bool { return extDoc0().IsName(x1347, "", "cl") }), func(p1348 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1348, "", "id")), rt.DecInt(13), rt.Eq)
		})
	}), func(n1349 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1349), func(x1350 rt.Node) bool { return extDoc0().IsName(x1350, "", "enumeration") }), func(p1351 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1351, "", "value"), d.StringValue(v_codeValue13), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000483", Flag: "error", Message: "Value of 'ram:TypeCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]/ram:ReasonCode[ not(not (@listID)) and  not(@listID="5153")]
func m157(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 22) && (!!rt.Exists(d.AttrSeq(node, "", "listID")) && !rt.AnyStr(d.AttrSeq(node, "", "listID"), "5153", rt.Eq)) && func() bool {
		p1352, ok := d.Parent(node)
		return ok && ((ix.Code(p1352) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1352, 16), func(n1353 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1353, 17) })), "true", rt.Eq) && func() bool {
			p1354, ok := d.Parent(p1352)
			return ok && ((ix.Code(p1354) == 2) && func() bool {
				p1355, ok := d.Parent(p1354)
				return ok && ((ix.Code(p1355) == 35) && func() bool {
					p1356, ok := d.Parent(p1355)
					return ok && ((ix.Code(p1356) == 34) && func() bool { p1357, ok := d.Parent(p1356); return ok && (p1357 == 0) }())
				}())
			}())
		}())
	}())
}

func r157(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element variant 'ram:ReasonCode[ not(not (@listID)) and not(@listID=\"5153\")]' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeAllowanceCharge[ram:ChargeIndicator/udt:Indicator="true"]/ram:ReasonCode[not (@listID)]
func m158(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 22) && !rt.Exists(d.AttrSeq(node, "", "listID")) && func() bool {
		p1358, ok := d.Parent(node)
		return ok && ((ix.Code(p1358) == 18) && rt.AnyStr(d.Strings(rt.FlatMap(ix.Children(p1358, 16), func(n1359 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1359, 17) })), "true", rt.Eq) && func() bool {
			p1360, ok := d.Parent(p1358)
			return ok && ((ix.Code(p1360) == 2) && func() bool {
				p1361, ok := d.Parent(p1360)
				return ok && ((ix.Code(p1361) == 35) && func() bool {
					p1362, ok := d.Parent(p1361)
					return ok && ((ix.Code(p1362) == 34) && func() bool { p1363, ok := d.Parent(p1362); return ok && (p1363 == 0) }())
				}())
			}())
		}())
	}())
}

func r158(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue18 := .
	v_codeValue18 := c0
	_ = v_codeValue18
	// [FX-SCH-A-000391] string-length($codeValue18)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=18]/enumeration[@value=$codeValue18]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue18)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1364 rt.Node) bool { return extDoc0().IsName(x1364, "", "codedb") }), func(n1365 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1365), func(x1366 rt.Node) bool { return extDoc0().IsName(x1366, "", "cl") }), func(p1367 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1367, "", "id")), rt.DecInt(18), rt.Eq)
		})
	}), func(n1368 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1368), func(x1369 rt.Node) bool { return extDoc0().IsName(x1369, "", "enumeration") }), func(p1370 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1370, "", "value"), d.StringValue(v_codeValue18), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000391", Flag: "error", Message: "Value of 'ram:ReasonCode[not (@listID)]' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradePaymentTerms
func m159(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 84) && func() bool {
		p1371, ok := d.Parent(node)
		return ok && ((ix.Code(p1371) == 2) && func() bool {
			p1372, ok := d.Parent(p1371)
			return ok && ((ix.Code(p1372) == 35) && func() bool {
				p1373, ok := d.Parent(p1372)
				return ok && ((ix.Code(p1373) == 34) && func() bool { p1374, ok := d.Parent(p1373); return ok && (p1374 == 0) }())
			}())
		}())
	}())
}

func r159(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000187] count(ram:Description)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 88)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000187", Flag: "error", Message: "Element 'ram:Description' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000188] count(ram:DirectDebitMandateID)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 89)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000188", Flag: "error", Message: "Element 'ram:DirectDebitMandateID' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradePaymentTerms/ram:DirectDebitMandateID
func m160(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 89) && func() bool {
		p1375, ok := d.Parent(node)
		return ok && ((ix.Code(p1375) == 84) && func() bool {
			p1376, ok := d.Parent(p1375)
			return ok && ((ix.Code(p1376) == 2) && func() bool {
				p1377, ok := d.Parent(p1376)
				return ok && ((ix.Code(p1377) == 35) && func() bool {
					p1378, ok := d.Parent(p1377)
					return ok && ((ix.Code(p1378) == 34) && func() bool { p1379, ok := d.Parent(p1378); return ok && (p1379 == 0) }())
				}())
			}())
		}())
	}())
}

func r160(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradePaymentTerms/ram:DueDateDateTime/udt:DateTimeString
func m161(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 14) && func() bool {
		p1380, ok := d.Parent(node)
		return ok && ((ix.Code(p1380) == 90) && func() bool {
			p1381, ok := d.Parent(p1380)
			return ok && ((ix.Code(p1381) == 84) && func() bool {
				p1382, ok := d.Parent(p1381)
				return ok && ((ix.Code(p1382) == 2) && func() bool {
					p1383, ok := d.Parent(p1382)
					return ok && ((ix.Code(p1383) == 35) && func() bool {
						p1384, ok := d.Parent(p1383)
						return ok && ((ix.Code(p1384) == 34) && func() bool { p1385, ok := d.Parent(p1384); return ok && (p1385 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r161(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue3 := @format
	v_codeValue3 := d.AttrSeq(c0, "", "format")
	_ = v_codeValue3
	// [FX-SCH-A-000484] @format
	if !(rt.Exists(d.AttrSeq(c0, "", "format"))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000484", Flag: "error", Message: "Attribute '@format' is required in this context.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000485] string-length($codeValue3)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=3]/enumeration[@value=$codeValue3]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue3)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1386 rt.Node) bool { return extDoc0().IsName(x1386, "", "codedb") }), func(n1387 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1387), func(x1388 rt.Node) bool { return extDoc0().IsName(x1388, "", "cl") }), func(p1389 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1389, "", "id")), rt.DecInt(3), rt.Eq)
		})
	}), func(n1390 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1390), func(x1391 rt.Node) bool { return extDoc0().IsName(x1391, "", "enumeration") }), func(p1392 rt.Node) bool {
			return rt.AnyStr2(extDoc0().AttrSeq(p1392, "", "value"), v_codeValue3, rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000485", Flag: "error", Message: "Value of '@format' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation
func m162(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 37) && func() bool {
		p1393, ok := d.Parent(node)
		return ok && ((ix.Code(p1393) == 2) && func() bool {
			p1394, ok := d.Parent(p1393)
			return ok && ((ix.Code(p1394) == 35) && func() bool {
				p1395, ok := d.Parent(p1394)
				return ok && ((ix.Code(p1395) == 34) && func() bool { p1396, ok := d.Parent(p1395); return ok && (p1396 == 0) }())
			}())
		}())
	}())
}

func r162(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000189] count(ram:LineTotalAmount)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 38)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000189", Flag: "error", Message: "Element 'ram:LineTotalAmount' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000190] count(ram:ChargeTotalAmount)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 43)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000190", Flag: "error", Message: "Element 'ram:ChargeTotalAmount' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000191] count(ram:AllowanceTotalAmount)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 42)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000191", Flag: "error", Message: "Element 'ram:AllowanceTotalAmount' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000041] count(ram:TaxBasisTotalAmount)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 39)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000041", Flag: "error", Message: "Element 'ram:TaxBasisTotalAmount' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000042] count(ram:TaxTotalAmount[@currencyID=../../ram:InvoiceCurrencyCode])<=1
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 47), func(p1397 rt.Node) bool {
		return rt.AnyStr2(d.AttrSeq(p1397, "", "currencyID"), d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p1397), func(n1398 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1398) }), func(n1399 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1399, 46) })), rt.Eq)
	})), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000042", Flag: "error", Message: "Element variant 'ram:TaxTotalAmount[@currencyID=../../ram:InvoiceCurrencyCode]' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000192] count(ram:TaxTotalAmount[@currencyID=../../ram:TaxCurrencyCode])<=1
	if !(rt.CmpNum(rt.Count(rt.Filter(ix.Children(c0, 47), func(p1400 rt.Node) bool {
		return rt.AnyStr2(d.AttrSeq(p1400, "", "currencyID"), d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(p1400), func(n1401 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1401) }), func(n1402 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1402, 50) })), rt.Eq)
	})), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000192", Flag: "error", Message: "Element variant 'ram:TaxTotalAmount[@currencyID=../../ram:TaxCurrencyCode]' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000043] count(ram:GrandTotalAmount)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 40)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000043", Flag: "error", Message: "Element 'ram:GrandTotalAmount' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000193] count(ram:TotalPrepaidAmount)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 48)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000193", Flag: "error", Message: "Element 'ram:TotalPrepaidAmount' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000044] count(ram:DuePayableAmount)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 41)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000044", Flag: "error", Message: "Element 'ram:DuePayableAmount' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:AllowanceTotalAmount
func m163(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 42) && func() bool {
		p1403, ok := d.Parent(node)
		return ok && ((ix.Code(p1403) == 37) && func() bool {
			p1404, ok := d.Parent(p1403)
			return ok && ((ix.Code(p1404) == 2) && func() bool {
				p1405, ok := d.Parent(p1404)
				return ok && ((ix.Code(p1405) == 35) && func() bool {
					p1406, ok := d.Parent(p1405)
					return ok && ((ix.Code(p1406) == 34) && func() bool { p1407, ok := d.Parent(p1406); return ok && (p1407 == 0) }())
				}())
			}())
		}())
	}())
}

func r163(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:ChargeTotalAmount
func m164(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 43) && func() bool {
		p1408, ok := d.Parent(node)
		return ok && ((ix.Code(p1408) == 37) && func() bool {
			p1409, ok := d.Parent(p1408)
			return ok && ((ix.Code(p1409) == 2) && func() bool {
				p1410, ok := d.Parent(p1409)
				return ok && ((ix.Code(p1410) == 35) && func() bool {
					p1411, ok := d.Parent(p1410)
					return ok && ((ix.Code(p1411) == 34) && func() bool { p1412, ok := d.Parent(p1411); return ok && (p1412 == 0) }())
				}())
			}())
		}())
	}())
}

func r164(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:DuePayableAmount
func m165(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 41) && func() bool {
		p1413, ok := d.Parent(node)
		return ok && ((ix.Code(p1413) == 37) && func() bool {
			p1414, ok := d.Parent(p1413)
			return ok && ((ix.Code(p1414) == 2) && func() bool {
				p1415, ok := d.Parent(p1414)
				return ok && ((ix.Code(p1415) == 35) && func() bool {
					p1416, ok := d.Parent(p1415)
					return ok && ((ix.Code(p1416) == 34) && func() bool { p1417, ok := d.Parent(p1416); return ok && (p1417 == 0) }())
				}())
			}())
		}())
	}())
}

func r165(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:GrandTotalAmount
func m166(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 40) && func() bool {
		p1418, ok := d.Parent(node)
		return ok && ((ix.Code(p1418) == 37) && func() bool {
			p1419, ok := d.Parent(p1418)
			return ok && ((ix.Code(p1419) == 2) && func() bool {
				p1420, ok := d.Parent(p1419)
				return ok && ((ix.Code(p1420) == 35) && func() bool {
					p1421, ok := d.Parent(p1420)
					return ok && ((ix.Code(p1421) == 34) && func() bool { p1422, ok := d.Parent(p1421); return ok && (p1422 == 0) }())
				}())
			}())
		}())
	}())
}

func r166(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:LineTotalAmount
func m167(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 38) && func() bool {
		p1423, ok := d.Parent(node)
		return ok && ((ix.Code(p1423) == 37) && func() bool {
			p1424, ok := d.Parent(p1423)
			return ok && ((ix.Code(p1424) == 2) && func() bool {
				p1425, ok := d.Parent(p1424)
				return ok && ((ix.Code(p1425) == 35) && func() bool {
					p1426, ok := d.Parent(p1425)
					return ok && ((ix.Code(p1426) == 34) && func() bool { p1427, ok := d.Parent(p1426); return ok && (p1427 == 0) }())
				}())
			}())
		}())
	}())
}

func r167(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxBasisTotalAmount
func m168(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 39) && func() bool {
		p1428, ok := d.Parent(node)
		return ok && ((ix.Code(p1428) == 37) && func() bool {
			p1429, ok := d.Parent(p1428)
			return ok && ((ix.Code(p1429) == 2) && func() bool {
				p1430, ok := d.Parent(p1429)
				return ok && ((ix.Code(p1430) == 35) && func() bool {
					p1431, ok := d.Parent(p1430)
					return ok && ((ix.Code(p1431) == 34) && func() bool { p1432, ok := d.Parent(p1431); return ok && (p1432 == 0) }())
				}())
			}())
		}())
	}())
}

func r168(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount[ not(@currencyID=../../ram:InvoiceCurrencyCode) and  not(@currencyID=../../ram:TaxCurrencyCode)]
func m169(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && (!rt.AnyStr2(d.AttrSeq(node, "", "currencyID"), d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(node), func(n1433 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1433) }), func(n1434 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1434, 46) })), rt.Eq) && !rt.AnyStr2(d.AttrSeq(node, "", "currencyID"), d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(node), func(n1435 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1435) }), func(n1436 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1436, 50) })), rt.Eq)) && func() bool {
		p1437, ok := d.Parent(node)
		return ok && ((ix.Code(p1437) == 37) && func() bool {
			p1438, ok := d.Parent(p1437)
			return ok && ((ix.Code(p1438) == 2) && func() bool {
				p1439, ok := d.Parent(p1438)
				return ok && ((ix.Code(p1439) == 35) && func() bool {
					p1440, ok := d.Parent(p1439)
					return ok && ((ix.Code(p1440) == 34) && func() bool { p1441, ok := d.Parent(p1440); return ok && (p1441 == 0) }())
				}())
			}())
		}())
	}())
}

func r169(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] true()
	if true {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Element variant 'ram:TaxTotalAmount[ not(@currencyID=../../ram:InvoiceCurrencyCode) and not(@currencyID=../../ram:TaxCurrencyCode)]' is marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount[@currencyID=../../ram:InvoiceCurrencyCode]
func m170(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.AnyStr2(d.AttrSeq(node, "", "currencyID"), d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(node), func(n1442 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1442) }), func(n1443 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1443, 46) })), rt.Eq) && func() bool {
		p1444, ok := d.Parent(node)
		return ok && ((ix.Code(p1444) == 37) && func() bool {
			p1445, ok := d.Parent(p1444)
			return ok && ((ix.Code(p1445) == 2) && func() bool {
				p1446, ok := d.Parent(p1445)
				return ok && ((ix.Code(p1446) == 35) && func() bool {
					p1447, ok := d.Parent(p1446)
					return ok && ((ix.Code(p1447) == 34) && func() bool { p1448, ok := d.Parent(p1447); return ok && (p1448 == 0) }())
				}())
			}())
		}())
	}())
}

func r170(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue19 := @currencyID
	v_codeValue19 := d.AttrSeq(c0, "", "currencyID")
	_ = v_codeValue19
	// [FX-SCH-A-000486] string-length($codeValue19)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=19]/enumeration[@value=$codeValue19]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue19)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1449 rt.Node) bool { return extDoc0().IsName(x1449, "", "codedb") }), func(n1450 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1450), func(x1451 rt.Node) bool { return extDoc0().IsName(x1451, "", "cl") }), func(p1452 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1452, "", "id")), rt.DecInt(19), rt.Eq)
		})
	}), func(n1453 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1453), func(x1454 rt.Node) bool { return extDoc0().IsName(x1454, "", "enumeration") }), func(p1455 rt.Node) bool {
			return rt.AnyStr2(extDoc0().AttrSeq(p1455, "", "value"), v_codeValue19, rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000486", Flag: "error", Message: "Value of '@currencyID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TaxTotalAmount[@currencyID=../../ram:TaxCurrencyCode]
func m171(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 47) && rt.AnyStr2(d.AttrSeq(node, "", "currencyID"), d.Strings(rt.FlatMap(rt.FlatMap(d.ParentSeq(node), func(n1456 rt.Node) iter.Seq[rt.Node] { return d.ParentSeq(n1456) }), func(n1457 rt.Node) iter.Seq[rt.Node] { return ix.Children(n1457, 50) })), rt.Eq) && func() bool {
		p1458, ok := d.Parent(node)
		return ok && ((ix.Code(p1458) == 37) && func() bool {
			p1459, ok := d.Parent(p1458)
			return ok && ((ix.Code(p1459) == 2) && func() bool {
				p1460, ok := d.Parent(p1459)
				return ok && ((ix.Code(p1460) == 35) && func() bool {
					p1461, ok := d.Parent(p1460)
					return ok && ((ix.Code(p1461) == 34) && func() bool { p1462, ok := d.Parent(p1461); return ok && (p1462 == 0) }())
				}())
			}())
		}())
	}())
}

func r171(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue20 := @currencyID
	v_codeValue20 := d.AttrSeq(c0, "", "currencyID")
	_ = v_codeValue20
	// [FX-SCH-A-000487] string-length($codeValue20)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=20]/enumeration[@value=$codeValue20]
	if !(rt.CmpNum(rt.StringLength(rt.FirstStr(v_codeValue20)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1463 rt.Node) bool { return extDoc0().IsName(x1463, "", "codedb") }), func(n1464 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1464), func(x1465 rt.Node) bool { return extDoc0().IsName(x1465, "", "cl") }), func(p1466 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1466, "", "id")), rt.DecInt(20), rt.Eq)
		})
	}), func(n1467 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1467), func(x1468 rt.Node) bool { return extDoc0().IsName(x1468, "", "enumeration") }), func(p1469 rt.Node) bool {
			return rt.AnyStr2(extDoc0().AttrSeq(p1469, "", "value"), v_codeValue20, rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000487", Flag: "error", Message: "Value of '@currencyID' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementHeaderMonetarySummation/ram:TotalPrepaidAmount
func m172(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 48) && func() bool {
		p1470, ok := d.Parent(node)
		return ok && ((ix.Code(p1470) == 37) && func() bool {
			p1471, ok := d.Parent(p1470)
			return ok && ((ix.Code(p1471) == 2) && func() bool {
				p1472, ok := d.Parent(p1471)
				return ok && ((ix.Code(p1472) == 35) && func() bool {
					p1473, ok := d.Parent(p1472)
					return ok && ((ix.Code(p1473) == 34) && func() bool { p1474, ok := d.Parent(p1473); return ok && (p1474 == 0) }())
				}())
			}())
		}())
	}())
}

func r172(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @currencyID
	if rt.Exists(d.AttrSeq(c0, "", "currencyID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @currencyID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementPaymentMeans
func m173(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 51) && func() bool {
		p1475, ok := d.Parent(node)
		return ok && ((ix.Code(p1475) == 2) && func() bool {
			p1476, ok := d.Parent(p1475)
			return ok && ((ix.Code(p1476) == 35) && func() bool {
				p1477, ok := d.Parent(p1476)
				return ok && ((ix.Code(p1477) == 34) && func() bool { p1478, ok := d.Parent(p1477); return ok && (p1478 == 0) }())
			}())
		}())
	}())
}

func r173(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000488] count(ram:TypeCode)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 9)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000488", Flag: "error", Message: "Element 'ram:TypeCode' must occur exactly 1 times.", Location: d.Location(c0)})
	}
	// [FX-SCH-A-000194] count(ram:PayeePartyCreditorFinancialAccount)<=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 54)), rt.DecInt(1), rt.Le)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000194", Flag: "error", Message: "Element 'ram:PayeePartyCreditorFinancialAccount' may occur at maximum 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementPaymentMeans/ram:PayeePartyCreditorFinancialAccount/ram:IBANID
func m174(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 55) && func() bool {
		p1479, ok := d.Parent(node)
		return ok && ((ix.Code(p1479) == 54) && func() bool {
			p1480, ok := d.Parent(p1479)
			return ok && ((ix.Code(p1480) == 51) && func() bool {
				p1481, ok := d.Parent(p1480)
				return ok && ((ix.Code(p1481) == 2) && func() bool {
					p1482, ok := d.Parent(p1481)
					return ok && ((ix.Code(p1482) == 35) && func() bool {
						p1483, ok := d.Parent(p1482)
						return ok && ((ix.Code(p1483) == 34) && func() bool { p1484, ok := d.Parent(p1483); return ok && (p1484 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r174(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementPaymentMeans/ram:PayeePartyCreditorFinancialAccount/ram:ProprietaryID
func m175(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 56) && func() bool {
		p1485, ok := d.Parent(node)
		return ok && ((ix.Code(p1485) == 54) && func() bool {
			p1486, ok := d.Parent(p1485)
			return ok && ((ix.Code(p1486) == 51) && func() bool {
				p1487, ok := d.Parent(p1486)
				return ok && ((ix.Code(p1487) == 2) && func() bool {
					p1488, ok := d.Parent(p1487)
					return ok && ((ix.Code(p1488) == 35) && func() bool {
						p1489, ok := d.Parent(p1488)
						return ok && ((ix.Code(p1489) == 34) && func() bool { p1490, ok := d.Parent(p1489); return ok && (p1490 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r175(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementPaymentMeans/ram:PayerPartyDebtorFinancialAccount
func m176(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 91) && func() bool {
		p1491, ok := d.Parent(node)
		return ok && ((ix.Code(p1491) == 51) && func() bool {
			p1492, ok := d.Parent(p1491)
			return ok && ((ix.Code(p1492) == 2) && func() bool {
				p1493, ok := d.Parent(p1492)
				return ok && ((ix.Code(p1493) == 35) && func() bool {
					p1494, ok := d.Parent(p1493)
					return ok && ((ix.Code(p1494) == 34) && func() bool { p1495, ok := d.Parent(p1494); return ok && (p1495 == 0) }())
				}())
			}())
		}())
	}())
}

func r176(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [FX-SCH-A-000195] count(ram:IBANID)=1
	if !(rt.CmpNum(rt.Count(ix.Children(c0, 55)), rt.DecInt(1), rt.Eq)) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000195", Flag: "error", Message: "Element 'ram:IBANID' must occur exactly 1 times.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementPaymentMeans/ram:PayerPartyDebtorFinancialAccount/ram:IBANID
func m177(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 55) && func() bool {
		p1496, ok := d.Parent(node)
		return ok && ((ix.Code(p1496) == 91) && func() bool {
			p1497, ok := d.Parent(p1496)
			return ok && ((ix.Code(p1497) == 51) && func() bool {
				p1498, ok := d.Parent(p1497)
				return ok && ((ix.Code(p1498) == 2) && func() bool {
					p1499, ok := d.Parent(p1498)
					return ok && ((ix.Code(p1499) == 35) && func() bool {
						p1500, ok := d.Parent(p1499)
						return ok && ((ix.Code(p1500) == 34) && func() bool { p1501, ok := d.Parent(p1500); return ok && (p1501 == 0) }())
					}())
				}())
			}())
		}())
	}())
}

func r177(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// [] @schemeID
	if rt.Exists(d.AttrSeq(c0, "", "schemeID")) {
		*out = append(*out, rt.ValidationError{ID: "", Flag: "error", Message: "Attribute @schemeID' marked as not used in the given context.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:SpecifiedTradeSettlementPaymentMeans/ram:TypeCode
func m178(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 9) && func() bool {
		p1502, ok := d.Parent(node)
		return ok && ((ix.Code(p1502) == 51) && func() bool {
			p1503, ok := d.Parent(p1502)
			return ok && ((ix.Code(p1503) == 2) && func() bool {
				p1504, ok := d.Parent(p1503)
				return ok && ((ix.Code(p1504) == 35) && func() bool {
					p1505, ok := d.Parent(p1504)
					return ok && ((ix.Code(p1505) == 34) && func() bool { p1506, ok := d.Parent(p1505); return ok && (p1506 == 0) }())
				}())
			}())
		}())
	}())
}

func r178(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue12 := .
	v_codeValue12 := c0
	_ = v_codeValue12
	// [FX-SCH-A-000489] string-length($codeValue12)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=12]/enumeration[@value=$codeValue12]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue12)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1507 rt.Node) bool { return extDoc0().IsName(x1507, "", "codedb") }), func(n1508 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1508), func(x1509 rt.Node) bool { return extDoc0().IsName(x1509, "", "cl") }), func(p1510 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1510, "", "id")), rt.DecInt(12), rt.Eq)
		})
	}), func(n1511 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1511), func(x1512 rt.Node) bool { return extDoc0().IsName(x1512, "", "enumeration") }), func(p1513 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1513, "", "value"), d.StringValue(v_codeValue12), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000489", Flag: "error", Message: "Value of 'ram:TypeCode' is not allowed.", Location: d.Location(c0)})
	}
}

// contexte : /rsm:CrossIndustryInvoice/rsm:SupplyChainTradeTransaction/ram:ApplicableHeaderTradeSettlement/ram:TaxCurrencyCode
func m179(d *rt.Doc, ix *rt.Index, g *globals, node rt.Node) bool {
	_, _, _ = d, ix, g
	return ((ix.Code(node) == 50) && func() bool {
		p1514, ok := d.Parent(node)
		return ok && ((ix.Code(p1514) == 2) && func() bool {
			p1515, ok := d.Parent(p1514)
			return ok && ((ix.Code(p1515) == 35) && func() bool {
				p1516, ok := d.Parent(p1515)
				return ok && ((ix.Code(p1516) == 34) && func() bool { p1517, ok := d.Parent(p1516); return ok && (p1517 == 0) }())
			}())
		}())
	}())
}

func r179(d *rt.Doc, ix *rt.Index, g *globals, c0 rt.Node, out *[]rt.ValidationError) {
	_, _, _ = d, ix, g
	// $codeValue11 := .
	v_codeValue11 := c0
	_ = v_codeValue11
	// [FX-SCH-A-000196] string-length($codeValue11)=0 or document('FACTUR-X_BASIC-WL_codedb.xml')/codedb/cl[@id=11]/enumeration[@value=$codeValue11]
	if !(rt.CmpNum(rt.StringLength(d.StringValue(v_codeValue11)), rt.DecInt(0), rt.Eq) || rt.Exists(rt.FlatMap(rt.FlatMap(rt.Filter(extDoc0().Children(rt.Node(0)), func(x1518 rt.Node) bool { return extDoc0().IsName(x1518, "", "codedb") }), func(n1519 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1519), func(x1520 rt.Node) bool { return extDoc0().IsName(x1520, "", "cl") }), func(p1521 rt.Node) bool {
			return rt.AnyNum(rt.ParseDecs(extDoc0().AttrSeq(p1521, "", "id")), rt.DecInt(11), rt.Eq)
		})
	}), func(n1522 rt.Node) iter.Seq[rt.Node] {
		return rt.Filter(rt.Filter(extDoc0().Children(n1522), func(x1523 rt.Node) bool { return extDoc0().IsName(x1523, "", "enumeration") }), func(p1524 rt.Node) bool {
			return rt.AnyStr(extDoc0().AttrSeq(p1524, "", "value"), d.StringValue(v_codeValue11), rt.Eq)
		})
	}))) {
		*out = append(*out, rt.ValidationError{ID: "FX-SCH-A-000196", Flag: "error", Message: "Value of 'ram:TaxCurrencyCode' is not allowed.", Location: d.Location(c0)})
	}
}

func dispatch(d *rt.Doc, ix *rt.Index, g *globals, n rt.Node, out *[]rt.ValidationError) {
	code := ix.Code(n)
	_ = code
	// pattern "pattern11"
	switch code {
	case 1:
		if m1(d, ix, g, n) {
			r1(d, ix, g, n, out)
		}
	}
	// pattern "pattern13"
	switch code {
	case 5:
		if m2(d, ix, g, n) {
			r2(d, ix, g, n, out)
		}
	}
	// pattern "pattern15"
	switch code {
	case 5:
		if m3(d, ix, g, n) {
			r3(d, ix, g, n, out)
		}
	}
	// pattern "pattern17"
	switch code {
	case 12:
		if m4(d, ix, g, n) {
			r4(d, ix, g, n, out)
		}
	}
	// pattern "pattern19"
	switch code {
	case 16:
		if m5(d, ix, g, n) {
			r5(d, ix, g, n, out)
		}
	}
	// pattern "pattern21"
	switch code {
	case 16:
		if m6(d, ix, g, n) {
			r6(d, ix, g, n, out)
		}
	}
	// pattern "pattern23"
	switch code {
	case 23:
		if m7(d, ix, g, n) {
			r7(d, ix, g, n, out)
		}
	}
	// pattern "pattern25"
	switch code {
	case 28:
		if m8(d, ix, g, n) {
			r8(d, ix, g, n, out)
		}
	}
	// pattern "pattern27"
	switch code {
	case 25:
		if m9(d, ix, g, n) {
			r9(d, ix, g, n, out)
		}
	}
	// pattern "pattern29"
	switch code {
	case 26:
		if m10(d, ix, g, n) {
			r10(d, ix, g, n, out)
		}
	}
	// pattern "pattern31"
	switch code {
	case 18:
		if m11(d, ix, g, n) {
			r11(d, ix, g, n, out)
		}
	}
	// pattern "pattern33"
	switch code {
	case 20:
		if m12(d, ix, g, n) {
			r12(d, ix, g, n, out)
		}
	}
	// pattern "pattern35"
	switch code {
	case 20:
		if m13(d, ix, g, n) {
			r13(d, ix, g, n, out)
		}
	}
	// pattern "pattern37"
	switch code {
	case 20:
		if m14(d, ix, g, n) {
			r14(d, ix, g, n, out)
		}
	}
	// pattern "pattern39"
	switch code {
	case 20:
		if m15(d, ix, g, n) {
			r15(d, ix, g, n, out)
		}
	}
	// pattern "pattern41"
	switch code {
	case 20:
		if m16(d, ix, g, n) {
			r16(d, ix, g, n, out)
		}
	}
	// pattern "pattern43"
	switch code {
	case 20:
		if m17(d, ix, g, n) {
			r17(d, ix, g, n, out)
		}
	}
	// pattern "pattern45"
	switch code {
	case 20:
		if m18(d, ix, g, n) {
			r18(d, ix, g, n, out)
		}
	}
	// pattern "pattern47"
	switch code {
	case 20:
		if m19(d, ix, g, n) {
			r19(d, ix, g, n, out)
		}
	}
	// pattern "pattern49"
	switch code {
	case 20:
		if m20(d, ix, g, n) {
			r20(d, ix, g, n, out)
		}
	}
	// pattern "pattern51"
	switch code {
	case 20:
		if m21(d, ix, g, n) {
			r21(d, ix, g, n, out)
		}
	}
	// pattern "pattern53"
	switch code {
	case 20:
		if m22(d, ix, g, n) {
			r22(d, ix, g, n, out)
		}
	}
	// pattern "pattern55"
	switch code {
	case 20:
		if m23(d, ix, g, n) {
			r23(d, ix, g, n, out)
		}
	}
	// pattern "pattern57"
	switch code {
	case 20:
		if m24(d, ix, g, n) {
			r24(d, ix, g, n, out)
		}
	}
	// pattern "pattern59"
	switch code {
	case 20:
		if m25(d, ix, g, n) {
			r25(d, ix, g, n, out)
		}
	}
	// pattern "pattern61"
	switch code {
	case 20:
		if m26(d, ix, g, n) {
			r26(d, ix, g, n, out)
		}
	}
	// pattern "pattern63"
	switch code {
	case 20:
		if m27(d, ix, g, n) {
			r27(d, ix, g, n, out)
		}
	}
	// pattern "pattern65"
	switch code {
	case 20:
		if m28(d, ix, g, n) {
			r28(d, ix, g, n, out)
		}
	}
	// pattern "pattern67"
	switch code {
	case 20:
		if m29(d, ix, g, n) {
			r29(d, ix, g, n, out)
		}
	}
	// pattern "pattern69"
	switch code {
	case 37:
		if m30(d, ix, g, n) {
			r30(d, ix, g, n, out)
		}
	}
	// pattern "pattern71"
	switch code {
	case 47:
		if m31(d, ix, g, n) {
			r31(d, ix, g, n, out)
		}
	}
	// pattern "pattern73"
	switch code {
	case 51:
		if m32(d, ix, g, n) {
			r32(d, ix, g, n, out)
		}
	}
	// pattern "pattern75"
	switch code {
	case 54:
		if m33(d, ix, g, n) {
			r33(d, ix, g, n, out)
		}
	}
	// pattern "pattern77"
	switch code {
	case 51:
		if m34(d, ix, g, n) {
			r34(d, ix, g, n, out)
		}
	}
	// pattern "pattern79"
	switch code {
	case 2:
		if m35(d, ix, g, n) {
			r35(d, ix, g, n, out)
		}
	}
	// pattern "pattern81"
	switch code {
	case 5:
		if m36(d, ix, g, n) {
			r36(d, ix, g, n, out)
		}
	}
	// pattern "pattern83"
	switch code {
	case 5:
		if m37(d, ix, g, n) {
			r37(d, ix, g, n, out)
		}
	}
	// pattern "pattern85"
	switch code {
	case 5:
		if m38(d, ix, g, n) {
			r38(d, ix, g, n, out)
		}
	}
	// pattern "pattern87"
	switch code {
	case 5:
		if m39(d, ix, g, n) {
			r39(d, ix, g, n, out)
		}
	}
	// pattern "pattern89"
	switch code {
	case 1:
		if m40(d, ix, g, n) {
			r40(d, ix, g, n, out)
		}
	}
	// pattern "pattern91"
	switch code {
	case 1:
		if m41(d, ix, g, n) {
			r41(d, ix, g, n, out)
		}
	}
	// pattern "pattern93"
	switch code {
	case 1:
		if m42(d, ix, g, n) {
			r42(d, ix, g, n, out)
		}
	}
	// pattern "pattern95"
	switch code {
	case 34:
		if m43(d, ix, g, n) {
			r43(d, ix, g, n, out)
		}
	}
	// pattern "pattern97"
	switch code {
	case 36:
		if m44(d, ix, g, n) {
			r44(d, ix, g, n, out)
		}
	}
	// pattern "pattern99"
	switch code {
	case 57:
		if m45(d, ix, g, n) {
			r45(d, ix, g, n, out)
		}
	}
	// pattern "pattern101"
	switch code {
	case 72:
		if m46(d, ix, g, n) {
			r46(d, ix, g, n, out)
		}
	}
	// pattern "pattern103"
	switch code {
	case 1:
		if m111(d, ix, g, n) {
			r111(d, ix, g, n, out)
		}
	case 2:
		if m110(d, ix, g, n) {
			r110(d, ix, g, n, out)
		}
	case 3:
		if m112(d, ix, g, n) {
			r112(d, ix, g, n, out)
		} else if m136(d, ix, g, n) {
			r136(d, ix, g, n, out)
		} else if m138(d, ix, g, n) {
			r138(d, ix, g, n, out)
		} else if m148(d, ix, g, n) {
			r148(d, ix, g, n, out)
		} else if m150(d, ix, g, n) {
			r150(d, ix, g, n, out)
		}
	case 4:
		if m113(d, ix, g, n) {
			r113(d, ix, g, n, out)
		} else if m139(d, ix, g, n) {
			r139(d, ix, g, n, out)
		} else if m151(d, ix, g, n) {
			r151(d, ix, g, n, out)
		}
	case 5:
		if m114(d, ix, g, n) {
			r114(d, ix, g, n, out)
		} else if m140(d, ix, g, n) {
			r140(d, ix, g, n, out)
		} else if m152(d, ix, g, n) {
			r152(d, ix, g, n, out)
		}
	case 8:
		if m115(d, ix, g, n) {
			r115(d, ix, g, n, out)
		} else if m141(d, ix, g, n) {
			r141(d, ix, g, n, out)
		} else if m153(d, ix, g, n) {
			r153(d, ix, g, n, out)
		}
	case 9:
		if m52(d, ix, g, n) {
			r52(d, ix, g, n, out)
		} else if m117(d, ix, g, n) {
			r117(d, ix, g, n, out)
		} else if m144(d, ix, g, n) {
			r144(d, ix, g, n, out)
		} else if m156(d, ix, g, n) {
			r156(d, ix, g, n, out)
		} else if m178(d, ix, g, n) {
			r178(d, ix, g, n, out)
		}
	case 10:
		if m142(d, ix, g, n) {
			r142(d, ix, g, n, out)
		} else if m154(d, ix, g, n) {
			r154(d, ix, g, n, out)
		}
	case 11:
		if m116(d, ix, g, n) {
			r116(d, ix, g, n, out)
		} else if m143(d, ix, g, n) {
			r143(d, ix, g, n, out)
		} else if m155(d, ix, g, n) {
			r155(d, ix, g, n, out)
		}
	case 14:
		if m51(d, ix, g, n) {
			r51(d, ix, g, n, out)
		} else if m98(d, ix, g, n) {
			r98(d, ix, g, n, out)
		} else if m118(d, ix, g, n) {
			r118(d, ix, g, n, out)
		} else if m119(d, ix, g, n) {
			r119(d, ix, g, n, out)
		} else if m161(d, ix, g, n) {
			r161(d, ix, g, n, out)
		}
	case 18:
		if m133(d, ix, g, n) {
			r133(d, ix, g, n, out)
		} else if m134(d, ix, g, n) {
			r134(d, ix, g, n, out)
		} else if m146(d, ix, g, n) {
			r146(d, ix, g, n, out)
		}
	case 19:
		if m135(d, ix, g, n) {
			r135(d, ix, g, n, out)
		} else if m147(d, ix, g, n) {
			r147(d, ix, g, n, out)
		}
	case 20:
		if m137(d, ix, g, n) {
			r137(d, ix, g, n, out)
		} else if m149(d, ix, g, n) {
			r149(d, ix, g, n, out)
		}
	case 22:
		if m145(d, ix, g, n) {
			r145(d, ix, g, n, out)
		} else if m157(d, ix, g, n) {
			r157(d, ix, g, n, out)
		} else if m158(d, ix, g, n) {
			r158(d, ix, g, n, out)
		}
	case 23:
		if m124(d, ix, g, n) {
			r124(d, ix, g, n, out)
		}
	case 25:
		if m84(d, ix, g, n) {
			r84(d, ix, g, n, out)
		}
	case 26:
		if m48(d, ix, g, n) {
			r48(d, ix, g, n, out)
		} else if m55(d, ix, g, n) {
			r55(d, ix, g, n, out)
		} else if m57(d, ix, g, n) {
			r57(d, ix, g, n, out)
		} else if m63(d, ix, g, n) {
			r63(d, ix, g, n, out)
		} else if m66(d, ix, g, n) {
			r66(d, ix, g, n, out)
		} else if m69(d, ix, g, n) {
			r69(d, ix, g, n, out)
		} else if m77(d, ix, g, n) {
			r77(d, ix, g, n, out)
		} else if m82(d, ix, g, n) {
			r82(d, ix, g, n, out)
		} else if m86(d, ix, g, n) {
			r86(d, ix, g, n, out)
		} else if m89(d, ix, g, n) {
			r89(d, ix, g, n, out)
		} else if m92(d, ix, g, n) {
			r92(d, ix, g, n, out)
		} else if m94(d, ix, g, n) {
			r94(d, ix, g, n, out)
		} else if m104(d, ix, g, n) {
			r104(d, ix, g, n, out)
		} else if m126(d, ix, g, n) {
			r126(d, ix, g, n, out)
		} else if m128(d, ix, g, n) {
			r128(d, ix, g, n, out)
		} else if m132(d, ix, g, n) {
			r132(d, ix, g, n, out)
		}
	case 27:
		if m80(d, ix, g, n) {
			r80(d, ix, g, n, out)
		} else if m107(d, ix, g, n) {
			r107(d, ix, g, n, out)
		}
	case 28:
		if m75(d, ix, g, n) {
			r75(d, ix, g, n, out)
		}
	case 29:
		if m64(d, ix, g, n) {
			r64(d, ix, g, n, out)
		} else if m78(d, ix, g, n) {
			r78(d, ix, g, n, out)
		} else if m87(d, ix, g, n) {
			r87(d, ix, g, n, out)
		} else if m105(d, ix, g, n) {
			r105(d, ix, g, n, out)
		} else if m127(d, ix, g, n) {
			r127(d, ix, g, n, out)
		}
	case 30:
		if m65(d, ix, g, n) {
			r65(d, ix, g, n, out)
		} else if m79(d, ix, g, n) {
			r79(d, ix, g, n, out)
		} else if m88(d, ix, g, n) {
			r88(d, ix, g, n, out)
		} else if m106(d, ix, g, n) {
			r106(d, ix, g, n, out)
		}
	case 31:
		if m68(d, ix, g, n) {
			r68(d, ix, g, n, out)
		} else if m81(d, ix, g, n) {
			r81(d, ix, g, n, out)
		} else if m90(d, ix, g, n) {
			r90(d, ix, g, n, out)
		} else if m91(d, ix, g, n) {
			r91(d, ix, g, n, out)
		} else if m93(d, ix, g, n) {
			r93(d, ix, g, n, out)
		} else if m108(d, ix, g, n) {
			r108(d, ix, g, n, out)
		} else if m130(d, ix, g, n) {
			r130(d, ix, g, n, out)
		}
	case 32:
		if m62(d, ix, g, n) {
			r62(d, ix, g, n, out)
		} else if m76(d, ix, g, n) {
			r76(d, ix, g, n, out)
		} else if m85(d, ix, g, n) {
			r85(d, ix, g, n, out)
		} else if m103(d, ix, g, n) {
			r103(d, ix, g, n, out)
		} else if m125(d, ix, g, n) {
			r125(d, ix, g, n, out)
		}
	case 33:
		if m61(d, ix, g, n) {
			r61(d, ix, g, n, out)
		}
	case 37:
		if m162(d, ix, g, n) {
			r162(d, ix, g, n, out)
		}
	case 38:
		if m167(d, ix, g, n) {
			r167(d, ix, g, n, out)
		}
	case 39:
		if m168(d, ix, g, n) {
			r168(d, ix, g, n, out)
		}
	case 40:
		if m166(d, ix, g, n) {
			r166(d, ix, g, n, out)
		}
	case 41:
		if m165(d, ix, g, n) {
			r165(d, ix, g, n, out)
		}
	case 42:
		if m163(d, ix, g, n) {
			r163(d, ix, g, n, out)
		}
	case 43:
		if m164(d, ix, g, n) {
			r164(d, ix, g, n, out)
		}
	case 46:
		if m121(d, ix, g, n) {
			r121(d, ix, g, n, out)
		}
	case 47:
		if m169(d, ix, g, n) {
			r169(d, ix, g, n, out)
		} else if m170(d, ix, g, n) {
			r170(d, ix, g, n, out)
		} else if m171(d, ix, g, n) {
			r171(d, ix, g, n, out)
		}
	case 48:
		if m172(d, ix, g, n) {
			r172(d, ix, g, n, out)
		}
	case 50:
		if m179(d, ix, g, n) {
			r179(d, ix, g, n, out)
		}
	case 51:
		if m173(d, ix, g, n) {
			r173(d, ix, g, n, out)
		}
	case 55:
		if m174(d, ix, g, n) {
			r174(d, ix, g, n, out)
		} else if m177(d, ix, g, n) {
			r177(d, ix, g, n, out)
		}
	case 56:
		if m175(d, ix, g, n) {
			r175(d, ix, g, n, out)
		}
	case 58:
		if m97(d, ix, g, n) {
			r97(d, ix, g, n, out)
		}
	case 60:
		if m102(d, ix, g, n) {
			r102(d, ix, g, n, out)
		}
	case 61:
		if m53(d, ix, g, n) {
			r53(d, ix, g, n, out)
		}
	case 62:
		if m56(d, ix, g, n) {
			r56(d, ix, g, n, out)
		}
	case 63:
		if m47(d, ix, g, n) {
			r47(d, ix, g, n, out)
		}
	case 65:
		if m70(d, ix, g, n) {
			r70(d, ix, g, n, out)
		} else if m83(d, ix, g, n) {
			r83(d, ix, g, n, out)
		} else if m95(d, ix, g, n) {
			r95(d, ix, g, n, out)
		} else if m109(d, ix, g, n) {
			r109(d, ix, g, n, out)
		} else if m131(d, ix, g, n) {
			r131(d, ix, g, n, out)
		}
	case 66:
		if m71(d, ix, g, n) {
			r71(d, ix, g, n, out)
		} else if m96(d, ix, g, n) {
			r96(d, ix, g, n, out)
		}
	case 73:
		if m60(d, ix, g, n) {
			r60(d, ix, g, n, out)
		} else if m74(d, ix, g, n) {
			r74(d, ix, g, n, out)
		} else if m101(d, ix, g, n) {
			r101(d, ix, g, n, out)
		} else if m123(d, ix, g, n) {
			r123(d, ix, g, n, out)
		}
	case 74:
		if m49(d, ix, g, n) {
			r49(d, ix, g, n, out)
		}
	case 76:
		if m50(d, ix, g, n) {
			r50(d, ix, g, n, out)
		}
	case 77:
		if m54(d, ix, g, n) {
			r54(d, ix, g, n, out)
		}
	case 78:
		if m58(d, ix, g, n) {
			r58(d, ix, g, n, out)
		}
	case 79:
		if m59(d, ix, g, n) {
			r59(d, ix, g, n, out)
		} else if m73(d, ix, g, n) {
			r73(d, ix, g, n, out)
		} else if m100(d, ix, g, n) {
			r100(d, ix, g, n, out)
		}
	case 81:
		if m67(d, ix, g, n) {
			r67(d, ix, g, n, out)
		} else if m129(d, ix, g, n) {
			r129(d, ix, g, n, out)
		}
	case 82:
		if m72(d, ix, g, n) {
			r72(d, ix, g, n, out)
		}
	case 83:
		if m99(d, ix, g, n) {
			r99(d, ix, g, n, out)
		}
	case 84:
		if m159(d, ix, g, n) {
			r159(d, ix, g, n, out)
		}
	case 86:
		if m120(d, ix, g, n) {
			r120(d, ix, g, n, out)
		}
	case 87:
		if m122(d, ix, g, n) {
			r122(d, ix, g, n, out)
		}
	case 89:
		if m160(d, ix, g, n) {
			r160(d, ix, g, n, out)
		}
	case 91:
		if m176(d, ix, g, n) {
			r176(d, ix, g, n, out)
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
