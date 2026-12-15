package hookdemo

import rt "schvalid/schrt"

// Implémentation manuelle de custom:is-valid-vat-rate.
func ext_custom_is_valid_vat_rate(d *rt.Doc, rate string) bool {
	switch rate {
	case "0", "0.0", "0.00", "10", "10.0", "10.00", "13", "13.0", "13.00", "20", "20.0", "20.00",
		"8.5", "8.50", "19.6", "19.60", "2.1", "2.10", "5.5", "5.50", "7", "7.0", "7.00",
		"20.6", "20.60", "1.05", "0.9", "0.90", "1.75", "9.2", "9.20", "9.6", "9.60":
		return true
	}
	return false
}
