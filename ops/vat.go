package ops

import (
	"fmt"
	"strings"

	"github.com/ZhijieGears/taxcalc/gen"
)

func VAT(string) (func(*Rules, gen.VatRounding, gen.VatItem) gen.VatResult, bool) { return vat, true }

func vatInvalid(f *fields, mode gen.VatRounding) gen.VatResult {
	return gen.VatResult{
		Problems: f.sorted(), Rounding: mode, Lines: []gen.VatLineResult{}, ByRate: []gen.VatRateTotal{},
		Rules: []gen.RuleUsed{},
	}
}

type rateTotal struct {
	rate, amount, tax Dec
}

func vat(rules *Rules, mode gen.VatRounding, it gen.VatItem) gen.VatResult {
	f := &fields{}
	d, _ := f.date("date", it.Date)
	amounts := make([]Dec, len(it.Lines))
	names := make([]string, len(it.Lines))
	for i, l := range it.Lines {
		amounts[i] = f.required(fmt.Sprintf("lines[%d].amount", i), l.Amount)
		names[i] = "vat." + l.Category
		if l.Category == "" || strings.ContainsFunc(l.Category, func(r rune) bool { return (r < 'a' || r > 'z') && r != '_' }) ||
			!rules.Known(names[i]) {
			f.add(ProblemCategory, fmt.Sprintf("lines[%d].category", i))
		}
	}
	if total, err := sum(amounts...); err != nil || total > maxMoney {
		f.add(ProblemAmount, "lines")
	}
	if !f.ok() {
		return vatInvalid(f, mode)
	}
	u := rules.Using(d)
	rates := make([]Dec, len(it.Lines))
	for i := range it.Lines {
		rates[i] = u.Get(names[i]).Rate
	}
	if u.missing {
		f.add(ProblemRange, "date")
		return vatInvalid(f, mode)
	}
	lines, totals, err := vatLines(amounts, rates, it.IncludesTax, mode)
	if err != nil {
		f.add(ProblemAmount, "lines")
		return vatInvalid(f, mode)
	}
	r := gen.VatResult{
		Valid: true, Problems: []gen.ItemProblem{}, Rounding: mode, Lines: lines, Rules: u.used,
		RulesVersion: rules.Version,
	}
	var net, tax, gross Dec
	for _, t := range totals {
		n, g, err := vatSides(t.amount, t.tax, it.IncludesTax)
		if err != nil {
			f.add(ProblemAmount, "lines")
			return vatInvalid(f, mode)
		}
		r.ByRate = append(r.ByRate, gen.VatRateTotal{
			Rate: gen.Rate(t.rate.Rate()), Net: gen.Money(n.Money()), Tax: gen.Money(t.tax.Money()), Gross: gen.Money(g.Money()),
		})
		if net, err = net.Add(n); err == nil {
			if tax, err = tax.Add(t.tax); err == nil {
				gross, err = gross.Add(g)
			}
		}
		if err != nil {
			f.add(ProblemAmount, "lines")
			return vatInvalid(f, mode)
		}
	}
	r.Net, r.Tax, r.Gross = gen.Money(net.Money()), gen.Money(tax.Money()), gen.Money(gross.Money())
	return r
}

func vatLines(amounts, rates []Dec, includesTax bool, mode gen.VatRounding) ([]gen.VatLineResult, []rateTotal, error) {
	lines := make([]gen.VatLineResult, len(amounts))
	var totals []rateTotal
	for i, a := range amounts {
		lines[i].Rate = gen.Rate(rates[i].Rate())
		j := 0
		for j < len(totals) && totals[j].rate != rates[i] {
			j++
		}
		if j == len(totals) {
			totals = append(totals, rateTotal{rate: rates[i]})
		}
		var err error
		if totals[j].amount, err = totals[j].amount.Add(a); err != nil {
			return nil, nil, err
		}
		if mode != gen.VatRoundingLine {
			continue
		}
		t, err := vatOf(a, rates[i], includesTax)
		if err != nil {
			return nil, nil, err
		}
		if totals[j].tax, err = totals[j].tax.Add(t); err != nil {
			return nil, nil, err
		}
		n, g, err := vatSides(a, t, includesTax)
		if err != nil {
			return nil, nil, err
		}
		lines[i].Net, lines[i].Tax, lines[i].Gross = n.Money(), t.Money(), g.Money()
	}
	if mode != gen.VatRoundingLine {
		for j := range totals {
			t, err := vatOf(totals[j].amount, totals[j].rate, includesTax)
			if err != nil {
				return nil, nil, err
			}
			totals[j].tax = t
		}
	}
	return lines, totals, nil
}

// vatOf: the tax in a price with the tax is price × rate ÷ (100 + rate), from 销售额＝含税销售额÷（1+税率） of
// 《营业税改征增值税试点实施办法》 (财税〔2016〕36号 附件1) 第二十三条.
func vatOf(amount, rate Dec, includesTax bool) (Dec, error) {
	if includesTax {
		return amount.toCents(rate, magnitude(Whole(100)+rate))
	}
	return amount.toCents(rate, magnitude(Whole(100)))
}

func vatSides(amount, tax Dec, includesTax bool) (net, gross Dec, err error) {
	if includesTax {
		return amount - tax, amount, nil
	}
	gross, err = amount.Add(tax)
	return amount, gross, err
}
