package schrt

import (
	"fmt"
	"strconv"
	"strings"
)

// Fonctions `u:*` du Schematron Peppol réimplémentées en Go (table NATIVE du
// générateur). Les autres xsl:function sont transpilées automatiquement.

func digitsOf(s string) ([]int64, bool) {
	out := make([]int64, 0, len(s))
	for _, c := range s {
		if c < '0' || c > '9' {
			return nil, false
		}
		out = append(out, int64(c-'0'))
	}
	return out, true
}

func ExtGLN(val string) bool {
	d, ok := digitsOf(val)
	if !ok || len(d) == 0 {
		return false
	}
	check, body := d[len(d)-1], d[:len(d)-1]
	var sum int64
	for i := 0; i < len(body); i++ {
		w := int64(1)
		if i%2 == 0 {
			w = 3
		}
		sum += body[len(body)-1-i] * w
	}
	return (10-sum%10)%10 == check
}

func ExtSlack(exp, val, slack Dec) bool {
	if !exp.Ok || !val.Ok || !slack.Ok {
		return false
	}
	return Cmp(Add(exp, slack), val) >= 0 && Cmp(Sub(exp, slack), val) <= 0
}

func ExtMod11(val string) bool {
	d, ok := digitsOf(val)
	if !ok || len(d) == 0 {
		return false
	}
	allZero := true
	for _, x := range d {
		if x != 0 {
			allZero = false
		}
	}
	if allZero {
		return false
	}
	check, body := d[len(d)-1], d[:len(d)-1]
	var sum int64
	for i := 0; i < len(body); i++ {
		sum += body[len(body)-1-i] * (int64(i%6) + 2)
	}
	return (11-sum%11)%11 == check
}

func ExtMod97BE(val string) bool {
	r := []rune(val)
	if len(r) < 10 {
		return false
	}
	b, err1 := strconv.ParseInt(string(r[:8]), 10, 64)
	c, err2 := strconv.ParseInt(string(r[8:10]), 10, 64)
	return err1 == nil && err2 == nil && 97-b%97 == c
}

func ExtABN(val string) bool {
	r := []rune(val)
	if len(r) < 11 {
		return false
	}
	w := []int64{10, 1, 3, 5, 7, 9, 11, 13, 15, 17, 19}
	sum := (int64(r[0]) - 49) * w[0]
	for i := 1; i < 11; i++ {
		sum += (int64(r[i]) - 48) * w[i]
	}
	return sum%89 == 0
}

func ExtTinVerification(val string) bool {
	d, ok := digitsOf(val)
	if !ok || len(d) < 9 {
		return false
	}
	var sum int64
	for i := 0; i < 8; i++ {
		sum += d[i] << (8 - i)
	}
	return (sum%11)%10 == d[8]
}

func ExtCheckSEOrgnr(val string) bool {
	d, ok := digitsOf(val)
	if !ok || len(d) < 10 {
		return false
	}
	var sum int64
	for i := 0; i < 9; i++ {
		v := d[8-i]
		if i%2 == 0 {
			sum += (v*2)%10 + (v*2)/10
		} else {
			sum += v
		}
	}
	return (10-sum%10)%10 == d[9]
}

func ExtMod89LU(val string) bool {
	n := []rune(strings.ToUpper(strings.TrimSpace(val)))
	if len(n) < 10 {
		return false
	}
	b, err := strconv.ParseInt(string(n[2:8]), 10, 64)
	return err == nil && fmt.Sprintf("%02d", b%89) == string(n[8:10])
}
