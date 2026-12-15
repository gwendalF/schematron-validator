package main

import (
	"schvalid/rules"
	rt "schvalid/schrt"
)

type rulesErr = rt.ValidationError

func validate(vs []rules.Validator, xml []byte) ([]rt.ValidationError, error) {
	return rules.Validate(vs, xml)
}
