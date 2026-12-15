package schrt

import "testing"

func TestDec(t *testing.T) {
	d := ParseDec
	cases := []struct {
		got  Dec
		want string
	}{
		{Add(d("0.1"), d("0.2")), "0.3"},
		{Mul(d("3"), d("333.50")), "1000.5"},
		{Div(d("1"), d("4")), "0.25"},
		{Round(d("2.5")), "3"},
		{Round(d("-2.5")), "-2"},
		{RoundPrec(d("1.005"), DecInt(2)), "1.01"},
		{Mod(d("-7"), d("3")), "-1"},
		{IDiv(d("7.5"), d("2")), "3"},
		{Floor(d("-1.5")), "-2"},
		// grands entiers (contrôle IBAN) : précision arbitraire
		{Mod(ParseInt("3214282912345698765432161182"), DecInt(97)), "1"},
		{d("12345678901234567890123"), "12345678901234567890123"},
	}
	for i, c := range cases {
		if c.got.String() != c.want {
			t.Errorf("cas %d : %s, attendu %s", i, c.got, c.want)
		}
	}
	if CmpNum(d("10.0"), d("10"), Eq) != true || CmpNum(Dec{}, d("1"), Ne) {
		t.Error("comparaisons")
	}
	if NormalizeSpace("  a \n b ") != "a b" || NormalizeSpace("a b") != "a b" {
		t.Error("normalize-space")
	}
	if Substring("12345", d("1.5"), true, d("2.6")) != "234" {
		t.Error("substring")
	}
}
