package ops

import "github.com/ZhijieGears/taxcalc/gen"

func grossCN(rules *Rules, it gen.GrossFromNetItem) gen.GrossFromNetResult {
	f := &fields{}
	d, _ := f.date("date", it.Date)
	target := f.required("net", it.Net)
	deducted := f.money("pay_deductions", it.PayDeductions, false)
	if !f.ok() {
		return grossInvalid(f)
	}
	u := rules.Using(d)
	var segments []segment
	var tax func(Dec) (Dec, error)
	switch it.IncomeType {
	case "wages":
		c := cumulative{
			income:     f.money("income_before", it.IncomeBefore, false),
			exempt:     f.money("exempt_income", it.ExemptIncome, false),
			special:    f.money("special_deductions", it.SpecialDeductions, false),
			additional: f.money("special_additional_deductions", it.SpecialAdditionalDeductions, false),
			other:      f.money("other_deductions", it.OtherDeductions, false),
			reliefs:    f.money("reliefs", it.Reliefs, false),
			withheld:   f.money("withheld", it.Withheld, false),
			months:     months(f, it.Months),
			fullYear:   it.FullYearDeduction.Value,
		}
		if c.fullYear && !u.Has("iit.wages.full_year_deduction") {
			f.add(ProblemRange, "full_year_deduction")
		}
		before := c.income
		segments = []segment{{0, 0}}
		tax = func(g Dec) (Dec, error) {
			c.income = before + g
			r, err := wagesCN(u, f, c)
			if err != nil {
				return 0, err
			}
			t, _ := ParseMoney(string(r.Tax))
			return t, nil
		}
	case "annual_bonus":
		f.unused(map[string]bool{
			"income_before": it.IncomeBefore.Set, "exempt_income": it.ExemptIncome.Set,
			"special_deductions": it.SpecialDeductions.Set, "special_additional_deductions": it.SpecialAdditionalDeductions.Set,
			"other_deductions": it.OtherDeductions.Set, "reliefs": it.Reliefs.Set, "withheld": it.Withheld.Set,
			"months": it.Months.Set, "full_year_deduction": it.FullYearDeduction.Set,
		})
		brackets := u.Get("iit.bonus.scale").Brackets
		segments = bonusSegments(brackets)
		tax = func(g Dec) (Dec, error) {
			_, _, t, err := bandOf(brackets, g, 12)
			return max(t, 0).Cents(), err
		}
	default:
		f.add(ProblemIncomeType, "income_type")
	}
	if !f.ok() {
		return grossInvalid(f)
	}
	net := func(g Dec) (Dec, error) {
		t, err := tax(g)
		return g - deducted - t, err
	}
	g, err := smallestGross(segments, target, net)
	if u.missing {
		f.add(ProblemRange, "date")
	}
	if !f.ok() {
		return grossInvalid(f)
	}
	if err != nil {
		f.add(ProblemAmount, "net")
		return grossInvalid(f)
	}
	t, _ := tax(g)
	return gen.GrossFromNetResult{
		Valid: true, Problems: []gen.ItemProblem{}, Gross: gen.Money(g.Money()), Tax: gen.Money(t.Money()),
		Net: gen.Money((g - deducted - t).Money()), Rules: u.used, RulesVersion: rules.Version,
	}
}

func bonusSegments(brackets []Bracket) []segment {
	var out []segment
	lo := Dec(0)
	for _, b := range brackets[min(1, len(brackets)):] {
		top := b.Over * 12
		out = append(out, segment{lo, top})
		// gremlins v0.7.0 ARITHMETIC_BASE (top - cent) equals this: smallestGross searches this segment only when
		// net(top) < target, and net does not decrease up to top.
		lo = top + cent
	}
	return append(out, segment{lo, 0})
}
