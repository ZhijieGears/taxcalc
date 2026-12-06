package other

import (
	"math/big"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	amountRe = regexp.MustCompile(`^-?[0-9]{1,12}(\.[0-9]{1,2})?$`)
	dateRe   = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
	rateRe   = regexp.MustCompile(`^[0-9]{1,3}(\.[0-9]{1,4})?$`)
	nameRe   = regexp.MustCompile(`^[a-z_]+$`)
)

func rat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic("not a decimal: " + s)
	}
	return r
}

func mul(xs ...*big.Rat) *big.Rat {
	r := big.NewRat(1, 1)
	for _, x := range xs {
		r.Mul(r, x)
	}
	return r
}

func add(xs ...*big.Rat) *big.Rat {
	r := new(big.Rat)
	for _, x := range xs {
		r.Add(r, x)
	}
	return r
}

func sub(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }

func pct(x *big.Rat) *big.Rat { return new(big.Rat).Quo(x, big.NewRat(100, 1)) }

func minRat(a, b *big.Rat) *big.Rat {
	if a.Cmp(b) <= 0 {
		return a
	}
	return b
}

func maxRat(a, b *big.Rat) *big.Rat {
	if a.Cmp(b) >= 0 {
		return a
	}
	return b
}

func cents(x *big.Rat) *big.Rat {
	y := mul(x, big.NewRat(100, 1))
	neg := y.Sign() < 0
	y.Abs(y)
	y.Add(y, big.NewRat(1, 2))
	q := new(big.Int).Quo(y.Num(), y.Denom())
	if neg {
		q.Neg(q)
	}
	return new(big.Rat).SetFrac(q, big.NewInt(100))
}

func decimals(x *big.Rat, min int) string {
	ten := big.NewInt(10)
	scale := new(big.Int).Exp(ten, big.NewInt(int64(min)), nil)
	k := min
	for {
		y := new(big.Rat).Mul(x, new(big.Rat).SetInt(scale))
		if y.IsInt() {
			n := new(big.Int).Set(y.Num())
			neg := n.Sign() < 0
			n.Abs(n)
			s := n.String()
			for len(s) <= k {
				s = "0" + s
			}
			if k > 0 {
				s = s[:len(s)-k] + "." + s[len(s)-k:]
			}
			if neg {
				s = "-" + s
			}
			return s
		}
		if k > 40 {
			panic("not a finite decimal: " + x.RatString())
		}
		scale.Mul(scale, ten)
		k++
	}
}

func money(x *big.Rat) string {
	c := cents(x)
	if c.Cmp(x) != 0 {
		panic("money not rounded: " + x.RatString())
	}
	return decimals(c, 2)
}

func exact(x *big.Rat) string { return decimals(x, 2) }

func rateText(x *big.Rat) string { return decimals(x, 0) }

func validDate(s string) bool {
	if !dateRe.MatchString(s) {
		return false
	}
	t, err := time.Parse("2006-01-02", s)
	return err == nil && t.Format("2006-01-02") == s
}

func validAmount(s string, negative bool) bool {
	if !amountRe.MatchString(s) {
		return false
	}
	return negative || !strings.HasPrefix(s, "-")
}

func validRate(s string) bool {
	return rateRe.MatchString(s) && rat(s).Cmp(big.NewRat(100, 1)) <= 0
}

type period struct{ from, until string }

func (p period) has(date string) bool {
	return date >= p.from && (p.until == "" || date < p.until)
}

type problem struct{ field, code string }

func problemList(ps []problem) []any {
	sort.Slice(ps, func(i, j int) bool {
		if ps[i].field != ps[j].field {
			return ps[i].field < ps[j].field
		}
		return ps[i].code < ps[j].code
	})
	out := []any{}
	for _, p := range ps {
		out = append(out, map[string]any{"code": p.code, "field": p.field})
	}
	return out
}

func str(item map[string]any, key string) (string, bool) {
	v, ok := item[key]
	if !ok {
		return "", false
	}
	s, isStr := v.(string)
	if !isStr {
		panic("item field " + key + " is not a string")
	}
	return s, true
}
