package schrt

import (
	"math"
	"math/big"
	"math/bits"
	"strconv"
	"strings"
)

// Dec est un xs:decimal exact : M × 10^-S. La valeur zéro (Ok=false)
// représente la séquence vide / NaN ; toute comparaison avec elle est fausse.
//
// Le cas courant (montants, quantités, taux) tient dans un int64 sans
// allocation ; les débordements repassent par math/big (rare).
type Dec struct {
	M  int64
	S  int32
	Ok bool
	// R : représentation exacte en précision arbitraire quand la valeur ne tient
	// pas dans M×10^-S (ex. contrôle d'IBAN sur 26 chiffres). nil dans le cas courant.
	R *big.Rat
}

var pow10 = [19]int64{1, 10, 100, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18}

// maxScale borne la précision des divisions non exactes.
const maxScale = 18

func DecInt(i int64) Dec  { return Dec{M: i, Ok: true} }
func DecNaN() Dec         { return Dec{} }
func DecBool(b bool) Dec {
	if b {
		return DecInt(1)
	}
	return DecInt(0)
}

// DecLit construit un littéral (mantisse, échelle) émis par le générateur.
func DecLit(m int64, s int32) Dec { return Dec{M: m, S: s, Ok: true} }

func isXMLSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

func trimXML(s string) string {
	i, j := 0, len(s)
	for i < j && isXMLSpace(s[i]) {
		i++
	}
	for j > i && isXMLSpace(s[j-1]) {
		j--
	}
	return s[i:j]
}

// ParseDec : cast xs:untypedAtomic -> nombre (accepte aussi l'exposant des doubles).
func ParseDec(s string) Dec {
	s = trimXML(s)
	if s == "" {
		return Dec{}
	}
	i := 0
	neg := false
	if s[0] == '+' || s[0] == '-' {
		neg = s[0] == '-'
		i = 1
	}
	var m int64
	var scale int32
	digits, frac, truncated := 0, false, false
	for ; i < len(s); i++ {
		c := s[i]
		if c == '.' {
			if frac {
				return Dec{}
			}
			frac = true
			continue
		}
		if c == 'e' || c == 'E' {
			break
		}
		if c < '0' || c > '9' {
			return Dec{}
		}
		digits++
		if truncated {
			if !frac {
				return parseBig(s)
			}
			continue
		}
		if m > (math.MaxInt64-9)/10 {
			if !frac {
				return parseBig(s)
			}
			truncated = true
			continue
		}
		m = m*10 + int64(c-'0')
		if frac {
			scale++
		}
	}
	if digits == 0 {
		return Dec{}
	}
	if i < len(s) { // exposant
		e, err := strconv.Atoi(s[i+1:])
		if err != nil {
			return Dec{}
		}
		scale -= int32(e)
	}
	if neg {
		m = -m
	}
	d := Dec{M: m, S: scale, Ok: true}
	if scale < 0 {
		return d.rescale(0)
	}
	return d
}

func parseBig(s string) Dec {
	r, ok := new(big.Rat).SetString(trimXML(s))
	if !ok {
		return Dec{}
	}
	return fromRat(r)
}

func (d Dec) rat() *big.Rat {
	if d.R != nil {
		return d.R
	}
	r := new(big.Rat).SetInt64(d.M)
	if d.S > 0 {
		r.Quo(r, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(d.S)), nil)))
	} else if d.S < 0 {
		r.Mul(r, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-d.S)), nil)))
	}
	return r
}

// fromRat : repli exact. Revient à la forme compacte quand c'est possible.
func fromRat(r *big.Rat) Dec {
	if r.IsInt() && r.Num().IsInt64() {
		return DecInt(r.Num().Int64())
	}
	if !r.IsInt() {
		// dénominateur 10^k tenant dans un int64 ?
		den := new(big.Int).Set(r.Denom())
		k := int32(0)
		ten := big.NewInt(10)
		rem := new(big.Int)
		for den.Cmp(big.NewInt(1)) > 0 && k <= 18 {
			q, m := new(big.Int).QuoRem(den, ten, rem)
			if m.Sign() != 0 {
				break
			}
			den = q
			k++
		}
		if den.Cmp(big.NewInt(1)) == 0 && k <= 18 && r.Num().IsInt64() {
			return Dec{M: r.Num().Int64(), S: k, Ok: true}
		}
	}
	return Dec{Ok: true, R: new(big.Rat).Set(r)}
}

func parseSmall(s string) Dec {
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var scale int32
	if i := strings.IndexByte(s, '.'); i >= 0 {
		scale = int32(len(s) - i - 1)
		s = s[:i] + s[i+1:]
	}
	m, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return Dec{}
	}
	if neg {
		m = -m
	}
	return Dec{M: m, S: scale, Ok: true}
}

// scaleUp multiplie la mantisse par 10^k sans débordement.
func scaleUp(m int64, k int32) (int64, bool) {
	if k == 0 {
		return m, true
	}
	if k < 0 || k > 18 {
		return 0, m == 0 && k > 0
	}
	p := pow10[k]
	if m > math.MaxInt64/p || m < math.MinInt64/p {
		return 0, false
	}
	return m * p, true
}

// rescale vers une échelle >= courante.
func (d Dec) rescale(s int32) Dec {
	if s < d.S {
		return d
	}
	m, ok := scaleUp(d.M, s-d.S)
	if !ok {
		return fromRat(d.rat())
	}
	return Dec{M: m, S: s, Ok: true}
}

func (d Dec) Normalize() Dec {
	if d.R != nil {
		return d
	}
	for d.S > 0 && d.M%10 == 0 {
		d.M /= 10
		d.S--
	}
	if d.M == 0 {
		d.S = 0
	}
	return d
}

// align met a et b à la même échelle ; false en cas de débordement.
func align(a, b Dec) (int64, int64, int32, bool) {
	if a.R != nil || b.R != nil {
		return 0, 0, 0, false
	}
	s := max(a.S, b.S)
	x, ok1 := scaleUp(a.M, s-a.S)
	y, ok2 := scaleUp(b.M, s-b.S)
	return x, y, s, ok1 && ok2
}

func Add(a, b Dec) Dec {
	if !a.Ok || !b.Ok {
		return Dec{}
	}
	x, y, s, ok := align(a, b)
	if ok {
		r := x + y
		if !((x > 0 && y > 0 && r < 0) || (x < 0 && y < 0 && r >= 0)) {
			return Dec{M: r, S: s, Ok: true}
		}
	}
	return fromRat(new(big.Rat).Add(a.rat(), b.rat()))
}

func Neg(a Dec) Dec {
	if !a.Ok {
		return a
	}
	if a.R != nil || a.M == math.MinInt64 {
		return fromRat(new(big.Rat).Neg(a.rat()))
	}
	a.M = -a.M
	return a
}

func Sub(a, b Dec) Dec { return Add(a, Neg(b)) }

func abs64(m int64) uint64 {
	if m < 0 {
		return uint64(-m)
	}
	return uint64(m)
}

func Mul(a, b Dec) Dec {
	if !a.Ok || !b.Ok {
		return Dec{}
	}
	if a.R != nil || b.R != nil {
		return fromRat(new(big.Rat).Mul(a.rat(), b.rat()))
	}
	hi, lo := bits.Mul64(abs64(a.M), abs64(b.M))
	neg := (a.M < 0) != (b.M < 0)
	if hi == 0 && lo <= math.MaxInt64 {
		m := int64(lo)
		if neg {
			m = -m
		}
		return Dec{M: m, S: a.S + b.S, Ok: true}
	}
	return fromRat(new(big.Rat).Mul(a.rat(), b.rat()))
}

// Div : division décimale exacte quand elle se termine, sinon tronquée à 18 décimales.
func Div(a, b Dec) Dec {
	if !a.Ok || !b.Ok || b.Sign() == 0 {
		return Dec{}
	}
	if a.R != nil || b.R != nil {
		return fromRat(new(big.Rat).Quo(a.rat(), b.rat()))
	}
	n, dv := abs64(a.M), abs64(b.M)
	neg := (a.M < 0) != (b.M < 0)
	q, r := n/dv, n%dv
	scale := a.S - b.S
	extra := int32(0)
	for r != 0 && extra < maxScale {
		if q > (math.MaxInt64-9)/10 {
			break
		}
		hi, lo := bits.Mul64(r, 10)
		var digit uint64
		digit, r = bits.Div64(hi, lo, dv)
		q = q*10 + digit
		extra++
	}
	if q > math.MaxInt64 {
		return fromRat(new(big.Rat).Quo(a.rat(), b.rat()))
	}
	m := int64(q)
	if neg {
		m = -m
	}
	d := Dec{M: m, S: scale + extra, Ok: true}
	if d.S < 0 {
		return d.rescale(0)
	}
	return d
}

// IDiv : division entière (troncature).
func IDiv(a, b Dec) Dec {
	if !a.Ok || !b.Ok || b.Sign() == 0 {
		return Dec{}
	}
	x, y, _, ok := align(a, b)
	if !ok {
		return Trunc(fromRat(new(big.Rat).Quo(a.rat(), b.rat())))
	}
	return DecInt(x / y)
}

// Mod : reste avec le signe du dividende (comme XPath).
func Mod(a, b Dec) Dec {
	if !a.Ok || !b.Ok || b.Sign() == 0 {
		return Dec{}
	}
	x, y, s, ok := align(a, b)
	if !ok {
		// a - b × trunc(a / b)
		return Sub(a, Mul(b, IDiv(a, b)))
	}
	return Dec{M: x % y, S: s, Ok: true}
}

// Cmp compare deux décimaux valides (-1, 0, 1).
func Cmp(a, b Dec) int {
	x, y, _, ok := align(a, b)
	if !ok {
		return a.rat().Cmp(b.rat())
	}
	switch {
	case x < y:
		return -1
	case x > y:
		return 1
	}
	return 0
}

func floorDiv(m, p int64) int64 {
	q := m / p
	if (m%p != 0) && ((m < 0) != (p < 0)) {
		q--
	}
	return q
}

// Round : fn:round, arrondi au plus proche, .5 vers +∞.
func Round(a Dec) Dec { return RoundPrec(a, DecInt(0)) }

func RoundPrec(a, p Dec) Dec {
	if !a.Ok || !p.Ok {
		return Dec{}
	}
	pi, _ := p.Int()
	prec := int32(pi)
	if a.R != nil {
		scale := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(max(prec, 0))), nil))
		x := new(big.Rat).Mul(a.R, scale)
		x.Add(x, big.NewRat(1, 2))
		f := new(big.Int).Div(x.Num(), x.Denom()) // Euclidienne, dénominateur > 0 : floor
		return fromRat(new(big.Rat).Quo(new(big.Rat).SetInt(f), scale))
	}
	if a.S <= prec {
		return a
	}
	k := a.S - prec
	if k > 18 {
		return Dec{M: 0, S: 0, Ok: true}
	}
	unit := pow10[k]
	half := unit / 2
	if a.M > math.MaxInt64-half {
		return fromRat(a.rat()) // improbable
	}
	return Dec{M: floorDiv(a.M+half, unit), S: prec, Ok: true}
}

func Floor(a Dec) Dec {
	if a.R != nil {
		return fromRat(new(big.Rat).SetInt(new(big.Int).Div(a.R.Num(), a.R.Denom())))
	}
	if !a.Ok || a.S <= 0 {
		return a
	}
	if a.S > 18 {
		return DecInt(0)
	}
	return DecInt(floorDiv(a.M, pow10[a.S]))
}

func Ceiling(a Dec) Dec {
	if !a.Ok || a.S <= 0 {
		return a
	}
	return Neg(Floor(Neg(a)))
}

func Trunc(a Dec) Dec {
	if a.R != nil {
		return fromRat(new(big.Rat).SetInt(new(big.Int).Quo(a.R.Num(), a.R.Denom())))
	}
	if !a.Ok || a.S <= 0 {
		return a
	}
	if a.S > 18 {
		return DecInt(0)
	}
	return DecInt(a.M / pow10[a.S])
}

func Abs(a Dec) Dec {
	if a.Ok && a.Sign() < 0 {
		return Neg(a)
	}
	return a
}

func (a Dec) IsZero() bool { return a.Ok && a.Sign() == 0 }

// Sign : -1, 0 ou 1.
func (a Dec) Sign() int {
	if a.R != nil {
		return a.R.Sign()
	}
	switch {
	case a.M < 0:
		return -1
	case a.M > 0:
		return 1
	}
	return 0
}

// String : représentation canonique XPath ("" si vide/NaN).
func (a Dec) String() string {
	if !a.Ok {
		return ""
	}
	if a.R != nil {
		if a.R.IsInt() {
			return a.R.Num().String()
		}
		return strings.TrimRight(strings.TrimRight(a.R.FloatString(30), "0"), ".")
	}
	a = a.Normalize()
	if a.S <= 0 {
		return strconv.FormatInt(a.M, 10)
	}
	neg := a.M < 0
	s := strconv.FormatUint(abs64(a.M), 10)
	for int32(len(s)) <= a.S {
		s = "0" + s
	}
	cut := int32(len(s)) - a.S
	s = s[:cut] + "." + s[cut:]
	if neg {
		s = "-" + s
	}
	return s
}

// Int renvoie la valeur entière (tronquée) si elle tient dans un int64.
func (a Dec) Int() (int64, bool) {
	if !a.Ok {
		return 0, false
	}
	t := Trunc(a)
	if t.R != nil {
		return 0, false
	}
	return t.M, true
}
