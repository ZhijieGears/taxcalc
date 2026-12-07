// Package iit computes China's individual income tax as 中华人民共和国个人所得税法（2018年修正）, 国家税务总局公告2018年第61号,
// 国家税务总局公告2020年第19号, 财税〔2018〕164号 and its extensions, and 国家税务总局令第57号 set it out.
package iit

import (
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/ZhijieGears/taxcalc/tests/make/casefile"
)

func Files() []casefile.File {
	return []casefile.File{withholdFile(), assessFile(), grossFile()}
}

const reference = "reference"

func dec(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic("iit: bad decimal " + s)
	}
	return r
}

func add(a, b *big.Rat) *big.Rat { return new(big.Rat).Add(a, b) }
func sub(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }
func mul(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }

func pct(a, rate *big.Rat) *big.Rat { return mul(a, new(big.Rat).Quo(rate, dec("100"))) }

func maxZero(a *big.Rat) *big.Rat {
	if a.Sign() < 0 {
		return new(big.Rat)
	}
	return a
}

// round2 rounds to the cent, half away from zero (contract/openapi.yaml v0.1.0, info.description).
func round2(a *big.Rat) *big.Rat {
	x := mul(a, dec("100"))
	neg := x.Sign() < 0
	x.Abs(x)
	q, m := new(big.Int).QuoRem(x.Num(), x.Denom(), new(big.Int))
	if new(big.Int).Mul(m, big.NewInt(2)).Cmp(x.Denom()) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if neg {
		q.Neg(q)
	}
	return new(big.Rat).SetFrac(q, big.NewInt(100))
}

func exactDigits(a *big.Rat, min int) string {
	s := a.FloatString(12)
	if dec(s).Cmp(a) != 0 {
		panic("iit: not a terminating decimal " + a.String())
	}
	intPart, frac, _ := strings.Cut(s, ".")
	frac = strings.TrimRight(frac, "0")
	for len(frac) < min {
		frac += "0"
	}
	if frac == "" {
		return intPart
	}
	return intPart + "." + frac
}

func money(a *big.Rat) string {
	if round2(a).Cmp(a) != 0 {
		panic("iit: money with more than two decimals " + a.String())
	}
	return a.FloatString(2)
}

func exact(a *big.Rat) string { return exactDigits(a, 2) }
func rate(a *big.Rat) string  { return exactDigits(a, 0) }

type scaleTable []bracket

type bracket struct {
	upper *big.Rat
	rate  *big.Rat
	quick *big.Rat
}

func scale(rows ...string) scaleTable {
	var out scaleTable
	for i := 0; i < len(rows); i += 3 {
		b := bracket{rate: dec(rows[i+1]), quick: dec(rows[i+2])}
		if rows[i] != "" {
			b.upper = dec(rows[i])
		}
		out = append(out, b)
	}
	return out
}

func (s scaleTable) find(x *big.Rat) bracket {
	for _, b := range s {
		if b.upper == nil || x.Cmp(b.upper) <= 0 {
			return b
		}
	}
	panic("iit: scale without an open top bracket")
}

// comprehensive is 个人所得税预扣率表一 of 国家税务总局公告2018年第61号, the same rates and quick deductions as the
// annual 综合所得 scale of 中华人民共和国个人所得税法 第三条（一）, applied to the year's taxable income.
var comprehensive = scale(
	"36000", "3", "0",
	"144000", "10", "2520",
	"300000", "20", "16920",
	"420000", "25", "31920",
	"660000", "30", "52920",
	"960000", "35", "85920",
	"", "45", "181920",
)

// monthly is 按月换算后的综合所得税率表 (财税〔2018〕164号 附件; reused by 财政部 税务总局公告2021年第42号 and 2023年第30号).
var monthly = scale(
	"3000", "3", "0",
	"12000", "10", "210",
	"25000", "20", "1410",
	"35000", "25", "2660",
	"55000", "30", "4410",
	"80000", "35", "7160",
	"", "45", "15160",
)

// labourScale is 个人所得税预扣率表二 of 国家税务总局公告2018年第61号.
var labourScale = scale(
	"20000", "20", "0",
	"50000", "30", "2000",
	"", "40", "7000",
)

const (
	// 国家税务总局公告2018年第61号 第二十一条 and 中华人民共和国个人所得税法（2018年修正）: from 2019-01-01.
	newLawFrom = "2019-01-01"
	// 国家税务总局公告2020年第19号: 本公告自2021年1月1日起施行.
	fullYearFrom = "2021-01-01"
	// 财政部 税务总局公告2023年第30号 三: 执行至2027年12月31日 (earlier periods: 财税〔2018〕164号 until 2021-12-31,
	// 财政部 税务总局公告2021年第42号 until 2023-12-31, with the same table).
	bonusUntil = "2028-01-01"
)

type problem struct{ field, code string }

type checker struct {
	item  map[string]any
	probs []problem
}

func (c *checker) add(field, code string) { c.probs = append(c.probs, problem{field, code}) }

var amountRe = regexp.MustCompile(`^[0-9]{1,12}(\.[0-9]{1,2})?$`)

func (c *checker) amount(field string, applies, required bool) *big.Rat {
	v, ok := c.item[field]
	if !ok {
		if applies && required {
			c.add(field, "missing")
		}
		return new(big.Rat)
	}
	if !applies {
		c.add(field, "unused")
		return new(big.Rat)
	}
	s, isString := v.(string)
	if !isString || !amountRe.MatchString(s) {
		c.add(field, "amount")
		return new(big.Rat)
	}
	return dec(s)
}

func (c *checker) date() string {
	v, ok := c.item["date"]
	if !ok {
		c.add("date", "missing")
		return ""
	}
	s, isString := v.(string)
	if isString && len(s) == 10 {
		if _, err := time.Parse("2006-01-02", s); err == nil {
			return s
		}
	}
	c.add("date", "date")
	return ""
}

func (c *checker) months(applies bool) int {
	v, ok := c.item["months"]
	if !ok {
		if applies {
			c.add("months", "missing")
		}
		return 0
	}
	if !applies {
		c.add("months", "unused")
		return 0
	}
	n, isInt := v.(int)
	if !isInt || n < 1 || n > 12 {
		c.add("months", "months")
		return 0
	}
	return n
}

func (c *checker) flag(field string, applies bool) bool {
	v, ok := c.item[field]
	if !ok {
		return false
	}
	if !applies {
		c.add(field, "unused")
		return false
	}
	b, _ := v.(bool)
	return b
}

func (c *checker) sorted() []problem {
	sort.Slice(c.probs, func(i, j int) bool {
		if c.probs[i].field != c.probs[j].field {
			return c.probs[i].field < c.probs[j].field
		}
		return c.probs[i].code < c.probs[j].code
	})
	return c.probs
}

func problemList(ps []problem) []map[string]any {
	out := []map[string]any{}
	for _, p := range ps {
		out = append(out, map[string]any{"code": p.code, "field": p.field})
	}
	return out
}

type withholding struct {
	date, kind                                                    string
	income, exempt, special, additional, other, reliefs, withheld *big.Rat
	months                                                        int
	fullYear                                                      bool
}

type withheldTax struct {
	tax, taxable, rate, quick, cumulative *big.Rat
}

var withholdTypes = map[string]bool{"wages": true, "annual_bonus": true, "labour": true, "author": true, "royalty": true}

func rangeProblems(w withholding) []problem {
	if w.date < newLawFrom || (w.kind == "annual_bonus" && w.date >= bonusUntil) {
		return []problem{{"date", "range"}}
	}
	if w.kind == "wages" && w.fullYear && w.date < fullYearFrom {
		return []problem{{"full_year_deduction", "range"}}
	}
	return nil
}

// payIncomeAmount is 国家税务总局公告2018年第61号 第八条: income less 800 up to 4000 per payment, less 20% above; author
// income amounts reduced to 70%.
func payIncomeAmount(kind string, income *big.Rat) *big.Rat {
	var ia *big.Rat
	if income.Cmp(dec("4000")) <= 0 {
		ia = sub(income, dec("800"))
	} else {
		ia = mul(income, dec("0.8"))
	}
	if kind == "author" {
		ia = mul(ia, dec("0.7"))
	}
	return ia
}

func computeWithholding(w withholding) withheldTax {
	switch w.kind {
	case "wages":
		// 国家税务总局公告2018年第61号 第六条: 累计减除费用 5000元/月 × months; 国家税务总局公告2020年第19号 一: 60000 from January.
		deduction := mul(dec("5000"), new(big.Rat).SetInt64(int64(w.months)))
		if w.fullYear {
			deduction = dec("60000")
		}
		taxable := w.income
		for _, d := range []*big.Rat{w.exempt, deduction, w.special, w.additional, w.other} {
			taxable = sub(taxable, d)
		}
		b := comprehensive.find(maxZero(taxable))
		cumulative := maxZero(sub(round2(sub(pct(maxZero(taxable), b.rate), b.quick)), w.reliefs))
		// 国家税务总局公告2018年第61号 第六条: 余额为负值时，暂不退税.
		tax := maxZero(sub(cumulative, w.withheld))
		return withheldTax{tax, taxable, b.rate, b.quick, cumulative}
	case "annual_bonus":
		// 财政部 税务总局公告2023年第30号 一: 应纳税额＝全年一次性奖金收入×适用税率－速算扣除数, the rate picked by income / 12.
		b := monthly.find(new(big.Rat).Quo(w.income, dec("12")))
		return withheldTax{round2(sub(pct(w.income, b.rate), b.quick)), w.income, b.rate, b.quick, nil}
	case "labour":
		ia := payIncomeAmount(w.kind, w.income)
		b := labourScale.find(maxZero(ia))
		return withheldTax{round2(sub(pct(maxZero(ia), b.rate), b.quick)), ia, b.rate, b.quick, nil}
	default:
		// 国家税务总局公告2018年第61号 第八条: 稿酬所得、特许权使用费所得适用百分之二十的比例预扣率.
		ia := payIncomeAmount(w.kind, w.income)
		return withheldTax{round2(pct(maxZero(ia), dec("20"))), ia, dec("20"), new(big.Rat), nil}
	}
}

func withhold(item map[string]any) map[string]any {
	c := &checker{item: item}
	w := withholding{date: c.date()}
	kind, _ := item["income_type"].(string)
	if _, ok := item["income_type"]; !ok {
		c.add("income_type", "missing")
	} else if !withholdTypes[kind] {
		c.add("income_type", "income_type")
	}
	w.kind = kind
	w.income = c.amount("income", true, true)
	if withholdTypes[kind] {
		wages := kind == "wages"
		w.exempt = c.amount("exempt_income", wages, false)
		w.special = c.amount("special_deductions", wages, false)
		w.additional = c.amount("special_additional_deductions", wages, false)
		w.other = c.amount("other_deductions", wages, false)
		w.reliefs = c.amount("reliefs", wages, false)
		w.withheld = c.amount("withheld", wages, false)
		w.months = c.months(wages)
		w.fullYear = c.flag("full_year_deduction", wages)
	}
	probs := c.sorted()
	if len(probs) == 0 {
		probs = rangeProblems(w)
	}
	if len(probs) > 0 {
		return map[string]any{
			"valid": false, "problems": problemList(probs), "tax": "", "taxable_income": "",
			"rate": "", "quick_deduction": "", "cumulative_tax": "",
		}
	}
	t := computeWithholding(w)
	cumulative := ""
	if t.cumulative != nil {
		cumulative = money(t.cumulative)
	}
	return map[string]any{
		"valid": true, "problems": []map[string]any{}, "tax": money(t.tax),
		"taxable_income": exact(t.taxable), "rate": rate(t.rate), "quick_deduction": money(t.quick),
		"cumulative_tax": cumulative,
	}
}

func assess(item map[string]any) map[string]any {
	c := &checker{item: item}
	year, isInt := item["year"].(int)
	if _, ok := item["year"]; !ok {
		c.add("year", "missing")
	} else if isInt && (year < 1 || year > 9999) {
		c.add("year", "date")
	}
	f := func(name string) *big.Rat { return c.amount(name, true, false) }
	wages, labour, author, royalty := f("wages"), f("labour"), f("author"), f("royalty")
	exempt, special, additional, other := f("exempt_income"), f("special_deductions"), f("special_additional_deductions"), f("other_deductions")
	donations, reliefs, prepaid := f("donations"), f("reliefs"), f("prepaid")
	probs := c.sorted()
	// 《中华人民共和国个人所得税法》（2018年修正） applies to tax years from 2019: the rules of the year's last day.
	if len(probs) == 0 && isInt && fmt.Sprintf("%04d-12-31", year) < newLawFrom {
		probs = []problem{{"year", "range"}}
	}
	if len(probs) > 0 {
		return map[string]any{
			"valid": false, "problems": problemList(probs), "income_amount": "",
			"taxable_income": "", "rate": "", "quick_deduction": "", "tax": "", "balance": "",
		}
	}
	// 《中华人民共和国个人所得税法》 第六条: 劳务报酬所得、稿酬所得、特许权使用费所得以收入减除百分之二十的费用后的余额为收入额。
	// 稿酬所得的收入额减按百分之七十计算.
	incomeAmount := add(add(wages, mul(add(labour, royalty), dec("0.8"))), mul(author, dec("0.56")))
	// 国家税务总局令第57号 第三条: (综合所得收入额－60000元－专项扣除－专项附加扣除－依法确定的其他扣除－符合条件的公益慈善事业捐赠).
	taxable := incomeAmount
	for _, d := range []*big.Rat{exempt, dec("60000"), special, additional, other, donations} {
		taxable = sub(taxable, d)
	}
	b := comprehensive.find(maxZero(taxable))
	tax := maxZero(sub(round2(sub(pct(maxZero(taxable), b.rate), b.quick)), reliefs))
	return map[string]any{
		"valid": true, "problems": []map[string]any{}, "income_amount": exact(incomeAmount),
		"taxable_income": exact(taxable), "rate": rate(b.rate), "quick_deduction": money(b.quick),
		"tax": money(tax), "balance": money(sub(tax, prepaid)),
	}
}

var maxGross = dec("999999999999.99")

func grossFromNet(item map[string]any) map[string]any {
	c := &checker{item: item}
	w := withholding{date: c.date()}
	kind, _ := item["income_type"].(string)
	known := kind == "wages" || kind == "annual_bonus"
	if _, ok := item["income_type"]; !ok {
		c.add("income_type", "missing")
	} else if !known {
		c.add("income_type", "income_type")
	}
	w.kind = kind
	net := c.amount("net", true, true)
	var payDeductions, before *big.Rat
	if known {
		wages := kind == "wages"
		payDeductions = c.amount("pay_deductions", true, false)
		before = c.amount("income_before", wages, false)
		w.exempt = c.amount("exempt_income", wages, false)
		w.special = c.amount("special_deductions", wages, false)
		w.additional = c.amount("special_additional_deductions", wages, false)
		w.other = c.amount("other_deductions", wages, false)
		w.reliefs = c.amount("reliefs", wages, false)
		w.withheld = c.amount("withheld", wages, false)
		w.months = c.months(wages)
		w.fullYear = c.flag("full_year_deduction", wages)
	}
	probs := c.sorted()
	if len(probs) == 0 {
		probs = rangeProblems(w)
	}
	if len(probs) > 0 {
		return map[string]any{"valid": false, "problems": problemList(probs), "gross": "", "tax": "", "net": ""}
	}
	netOf := func(gross *big.Rat) (*big.Rat, *big.Rat) {
		v := w
		v.income = add(before, gross)
		tax := computeWithholding(v).tax
		return sub(sub(gross, payDeductions), tax), tax
	}
	// openapi.yaml grossFromNet: the smallest gross to the cent whose net pay reaches net; the tax jumps only at the
	// brackets of 按月换算后的综合所得税率表 (财政部 税务总局公告2023年第30号 一), so each bracket is searched on its own.
	segments := [][2]*big.Rat{{new(big.Rat), maxGross}}
	if kind == "annual_bonus" {
		segments = nil
		lo := new(big.Rat)
		for _, b := range monthly {
			hi := maxGross
			if b.upper != nil {
				hi = mul(b.upper, dec("12"))
			}
			segments = append(segments, [2]*big.Rat{lo, hi})
			lo = add(hi, dec("0.01"))
		}
	}
	var best *big.Rat
	for _, s := range segments {
		lo, hi := cents(s[0]), cents(s[1])
		if n, _ := netOf(fromCents(hi)); n.Cmp(net) < 0 {
			continue
		}
		for lo < hi {
			mid := lo + (hi-lo)/2
			if n, _ := netOf(fromCents(mid)); n.Cmp(net) >= 0 {
				hi = mid
			} else {
				lo = mid + 1
			}
		}
		if g := fromCents(lo); best == nil || g.Cmp(best) < 0 {
			best = g
		}
	}
	if best == nil {
		panic("iit: no gross reaches the net asked for")
	}
	if best.Sign() > 0 {
		if n, _ := netOf(sub(best, dec("0.01"))); n.Cmp(net) >= 0 {
			panic("iit: gross search is not minimal")
		}
	}
	n, tax := netOf(best)
	return map[string]any{
		"valid": true, "problems": []map[string]any{}, "gross": money(best), "tax": money(tax),
		"net": money(n),
	}
}

func cents(a *big.Rat) int64 {
	x := mul(a, dec("100"))
	if !x.IsInt() {
		panic("iit: not whole cents")
	}
	return x.Num().Int64()
}

func fromCents(n int64) *big.Rat { return new(big.Rat).SetFrac(big.NewInt(n), big.NewInt(100)) }

func item(kv ...any) map[string]any {
	m := map[string]any{}
	for pair := range slices.Chunk(kv, 2) {
		k, ok := pair[0].(string)
		if !ok || len(pair) != 2 {
			panic(fmt.Sprintf("iit: item %v", kv))
		}
		m[k] = pair[1]
	}
	return m
}

type want map[string]string

func build(calc func(map[string]any) map[string]any, it map[string]any, note, source string, expect want) map[string]any {
	res := calc(it)
	for k, v := range expect {
		if got := res[k]; got != v {
			panic(fmt.Sprintf("iit: %s disagrees with %s on %s: reference %v, source %s", note, source, k, got, v))
		}
	}
	if source != reference && len(expect) == 0 {
		panic("iit: external case without the source's numbers: " + note)
	}
	c := map[string]any{"params": map[string]any{"country": "CN"}, "item": it, "note": note, "source": source}
	for k, v := range res {
		c[k] = v
	}
	return c
}

var echo = []string{"rules", "rules_version", "rules_stale"}
