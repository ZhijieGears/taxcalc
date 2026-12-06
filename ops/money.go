package ops

import (
	"errors"
	"math"
	"math/big"
	"math/bits"
	"strconv"
	"strings"
)

// Dec is an exact decimal in millionths: amounts given to the cent, multiplied by percentages with up to four
// decimals and by shares, stay exact. Its range is ±9.2 × 10^12; amounts read from requests stay below 10^12, so
// sums of a few of them stay within it, and an overflow is an error, never a wrapped value.
type Dec int64

const unit = 1_000_000

var errRange = errors.New("amount out of range")

// maxMoney is 999999999999.99, the largest amount of the ProblemCode amount in contract/openapi.yaml v0.1.0; a
// document's lines may add up to no more.
const maxMoney = Dec(999_999_999_999_990_000)

func ParseMoney(s string) (Dec, bool) {
	return parseDec(s, 2)
}

func ParseRate(s string) (Dec, bool) {
	return parseDec(s, 4)
}

func ParseDec(s string) (Dec, bool) {
	return parseDec(s, 6)
}

func parseDec(s string, places int) (Dec, bool) {
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	whole, frac, dot := strings.Cut(s, ".")
	if whole == "" || len(whole) > 12 || dot && (frac == "" || len(frac) > places) || !digits(whole) || !digits(frac) {
		return 0, false
	}
	w, _ := strconv.ParseInt(whole, 10, 64)
	f := int64(0)
	if frac != "" {
		f, _ = strconv.ParseInt(frac+strings.Repeat("0", 6-len(frac)), 10, 64)
	}
	d := Dec(w*unit + f)
	if neg {
		d = -d
	}
	return d, true
}

func digits(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return r < '0' || r > '9' })
}

func Whole(n int64) Dec { return Dec(n * unit) }

func (a Dec) Mul(b Dec) (Dec, error) {
	return a.mulDiv(b, unit)
}

func (a Dec) Pct(p Dec) (Dec, error) {
	return a.mulDiv(p, 100*unit)
}

func (a Dec) Div(n int64) Dec {
	q, r := int64(a)/n, int64(a)%n
	if 2*abs64(r) >= n {
		// gremlins v0.7.0 CONDITIONALS_BOUNDARY (a <= 0) equals this: a is not 0 here, its remainder would be 0.
		if a < 0 {
			q--
		} else {
			q++
		}
	}
	return Dec(q)
}

func (a Dec) toCents(b Dec, d uint64) (Dec, error) {
	c, err := a.mulDiv(b, d*(unit/100))
	if err != nil {
		return 0, err
	}
	// gremlins v0.7.0 CONDITIONALS_BOUNDARY, INVERT_LOGICAL and ARITHMETIC_BASE equal this: the callers pass amounts of
	// at most 12 integer digits, not negative, times at most 100%, far inside both limits.
	if c > math.MaxInt64/(unit/100) || c < math.MinInt64/(unit/100) {
		return 0, errRange
	}
	return c * (unit / 100), nil
}

func (a Dec) mulDiv(b Dec, d uint64) (Dec, error) {
	// gremlins v0.7.0 CONDITIONALS_BOUNDARY (a <= 0, b <= 0) equals this: a zero operand gives 0 either sign.
	neg := (a < 0) != (b < 0)
	hi, lo := bits.Mul64(magnitude(a), magnitude(b))
	// gremlins v0.7.0 CONDITIONALS_BOUNDARY (hi > d, q >= math.MaxInt64) equals these: the boundaries need products
	// near 2^64·d, far beyond 12 integer digits × 100%.
	if hi >= d {
		return 0, errRange
	}
	q, r := bits.Div64(hi, lo, d)
	if r >= d-r {
		q++
	}
	if q > math.MaxInt64 {
		return 0, errRange
	}
	if neg {
		return -Dec(q), nil
	}
	return Dec(q), nil
}

// gremlins v0.7.0 CONDITIONALS_BOUNDARY (<= 0) equals magnitude and abs64: 0 gives 0 on either branch.
func magnitude(d Dec) uint64 {
	if d < 0 {
		return uint64(-(d + 1)) + 1 //nolint:gosec // -(d+1) is not negative for d < 0, even for math.MinInt64
	}
	return uint64(d)
}

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func (a Dec) Add(b Dec) (Dec, error) {
	s := a + b
	// gremlins v0.7.0 INVERT_LOGICAL (a > 0 || b > 0) equals this: the callers add amounts that are not negative.
	if (a > 0 && b > 0 && s < 0) || (a < 0 && b < 0 && s >= 0) {
		return 0, errRange
	}
	return s, nil
}

func (a Dec) Cents() Dec {
	return a.Div(10_000) * 10_000
}

func (a Dec) Money() string {
	return a.Cents().format(2)
}

func (a Dec) Exact() string {
	s := a.format(6)
	for strings.HasSuffix(s, "0") && len(s)-strings.Index(s, ".") > 3 {
		s = s[:len(s)-1]
	}
	return s
}

func (a Dec) Rate() string {
	s := strings.TrimRight(a.format(6), "0")
	return strings.TrimSuffix(s, ".")
}

func (a Dec) format(places int) string {
	sign := ""
	n := int64(a)
	if n < 0 {
		sign, n = "-", -n
	}
	frac := strconv.FormatInt(n%unit+unit, 10)[1:]
	return sign + strconv.FormatInt(n/unit, 10) + "." + frac[:places]
}

func pctPctCents(a, p, q Dec) (Dec, error) {
	n := new(big.Int).Mul(big.NewInt(int64(a)), big.NewInt(int64(p)))
	n.Mul(n, big.NewInt(int64(q)))
	d := new(big.Int).Exp(big.NewInt(unit), big.NewInt(3), nil)
	d.Mul(d, big.NewInt(100))
	neg := n.Sign() < 0
	n.Abs(n)
	c, r := new(big.Int).QuoRem(n, d, new(big.Int))
	if r.Lsh(r, 1).Cmp(d) >= 0 {
		c.Add(c, big.NewInt(1))
	}
	if neg {
		c.Neg(c)
	}
	c.Mul(c, big.NewInt(unit/100))
	if !c.IsInt64() {
		return 0, errRange
	}
	return Dec(c.Int64()), nil
}
