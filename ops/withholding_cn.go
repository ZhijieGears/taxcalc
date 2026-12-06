package ops

import "github.com/ZhijieGears/taxcalc/gen"

// withholdCN follows the withholding measures of 国家税务总局公告2018年第61号 (第六条 wages, 第八条 labour, author and
// royalty income) and the one-off annual bonus of 财税〔2018〕164号 一（一）.
func withholdCN(rules *Rules, it gen.WithholdingItem) gen.WithholdingResult {
	f := &fields{}
	d, _ := f.date("date", it.Date)
	income := f.required("income", it.Income)
	var c cumulative
	switch it.IncomeType {
	case "wages":
		c = wagesFields(f, it, income)
	case "annual_bonus", "labour", "author", "royalty":
		cumulativeUnused(f, it)
	default:
		f.add(ProblemIncomeType, "income_type")
	}
	if !f.ok() {
		return withholdingInvalid(f)
	}
	u := rules.Using(d)
	var r gen.WithholdingResult
	var err error
	switch it.IncomeType {
	case "wages":
		r, err = wagesCN(u, f, c)
	case "annual_bonus":
		r, err = bonusCN(u, income)
	default:
		r, err = remunerationCN(u, it.IncomeType, income)
	}
	if err != nil {
		f.add(ProblemAmount, "income")
	}
	if u.missing {
		f.add(ProblemRange, "date")
	}
	if !f.ok() {
		return withholdingInvalid(f)
	}
	return withholdingResult(u, r)
}

type cumulative struct {
	income, exempt, special, additional, other, reliefs, withheld Dec
	months                                                        int
	fullYear                                                      bool
}

func wagesFields(f *fields, it gen.WithholdingItem, income Dec) cumulative {
	c := cumulative{
		income:     income,
		exempt:     f.money("exempt_income", it.ExemptIncome, false),
		special:    f.money("special_deductions", it.SpecialDeductions, false),
		additional: f.money("special_additional_deductions", it.SpecialAdditionalDeductions, false),
		other:      f.money("other_deductions", it.OtherDeductions, false),
		reliefs:    f.money("reliefs", it.Reliefs, false),
		withheld:   f.money("withheld", it.Withheld, false),
		fullYear:   it.FullYearDeduction.Value,
	}
	c.months = months(f, it.Months)
	return c
}

func months(f *fields, m gen.OptInt) int {
	switch {
	case !m.Set:
		f.add(ProblemMissing, "months")
	case m.Value < 1 || m.Value > 12:
		f.add(ProblemMonths, "months")
	}
	return m.Value
}

func cumulativeUnused(f *fields, it gen.WithholdingItem) {
	f.unused(map[string]bool{
		"exempt_income": it.ExemptIncome.Set, "special_deductions": it.SpecialDeductions.Set,
		"special_additional_deductions": it.SpecialAdditionalDeductions.Set, "other_deductions": it.OtherDeductions.Set,
		"reliefs": it.Reliefs.Set, "withheld": it.Withheld.Set, "months": it.Months.Set,
		"full_year_deduction": it.FullYearDeduction.Set,
	})
}

// wagesCN is 公告2018年第61号 第六条: the cumulative taxable income is the year's income less exempt income, 5000 a month
// worked (or the 60000 of 公告2020年第19号 from January) and the deductions; the scale of 预扣率表一 gives the
// cumulative tax, less reliefs and the tax withheld before; a negative balance is not refunded (暂不退税).
func wagesCN(u *Using, f *fields, c cumulative) (gen.WithholdingResult, error) {
	if !f.ok() {
		return gen.WithholdingResult{}, nil
	}
	deduction, err := u.Get("iit.wages.monthly_deduction").Amount.Mul(Whole(int64(c.months)))
	if err != nil {
		return gen.WithholdingResult{}, err
	}
	if c.fullYear {
		if !u.Has("iit.wages.full_year_deduction") {
			f.add(ProblemRange, "full_year_deduction")
			return gen.WithholdingResult{}, nil
		}
		deduction = u.Get("iit.wages.full_year_deduction").Amount
	}
	taxable, rate, quick, cum, err := cumulativeTax(u, c, deduction)
	if err != nil {
		return gen.WithholdingResult{}, err
	}
	return gen.WithholdingResult{
		Tax: gen.Money(max(cum-c.withheld, 0).Money()), TaxableIncome: gen.Exact(taxable.Exact()), Rate: gen.Rate(rate.Rate()),
		QuickDeduction: gen.Money(quick.Money()), CumulativeTax: cum.Money(),
	}, nil
}

func cumulativeTax(u *Using, c cumulative, deduction Dec) (taxable, rate, quick, cum Dec, err error) {
	off, err := sum(c.exempt, deduction, c.special, c.additional, c.other)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	taxable = c.income - off
	rate, quick, tax, err := Scale(u.Get("iit.wages.withholding_scale").Brackets, taxable)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	return taxable, rate, quick, max(tax.Cents()-c.reliefs, 0), nil
}

// bonusCN is 财税〔2018〕164号 一（一）: the bonus divided by 12 picks the rate and quick deduction of the monthly table
// (月度税率表), and the tax is the bonus times the rate less the quick deduction.
func bonusCN(u *Using, income Dec) (gen.WithholdingResult, error) {
	brackets := u.Get("iit.bonus.scale").Brackets
	rate, quick, tax, err := bandOf(brackets, income, 12)
	if err != nil {
		return gen.WithholdingResult{}, err
	}
	return gen.WithholdingResult{
		Tax: gen.Money(max(tax, 0).Money()), TaxableIncome: gen.Exact(income.Exact()), Rate: gen.Rate(rate.Rate()),
		QuickDeduction: gen.Money(quick.Money()),
	}, nil
}

func bandOf(brackets []Bracket, amount Dec, divisor int64) (rate, quick, tax Dec, err error) {
	if len(brackets) == 0 {
		return 0, 0, 0, nil
	}
	b := brackets[0]
	for _, x := range brackets[1:] {
		over, err := x.Over.Mul(Whole(divisor))
		if err != nil {
			return 0, 0, 0, err
		}
		if amount > over {
			b = x
		}
	}
	t, err := amount.Pct(b.Rate)
	return b.Rate, b.Quick, t - b.Quick, err
}

// remunerationCN is 公告2018年第61号 第八条: the income amount is the payment less 800 up to 4000 and less 20% above,
// author income reduced to 70%; labour income takes 预扣率表二, author and royalty income 20%.
func remunerationCN(u *Using, kind string, income Dec) (gen.WithholdingResult, error) {
	e := u.Get("iit.remuneration.withholding_expense")
	amount := income - e.Fixed
	// gremlins v0.7.0 CONDITIONALS_BOUNDARY (>=) equals this: at 4000 both deductions of 第八条 leave 3200.
	if income > e.Threshold {
		expense, err := income.Pct(e.Share)
		if err != nil {
			return gen.WithholdingResult{}, err
		}
		amount = income - expense
	}
	var rate, quick, tax Dec
	var err error
	switch kind {
	case "labour":
		rate, quick, tax, err = Scale(u.Get("iit.labour.withholding_scale").Brackets, amount)
	case "author":
		if amount, err = amount.Pct(e.AuthorShare); err == nil {
			rate = u.Get("iit.author.withholding_rate").Rate
			tax, err = max(amount, 0).Pct(rate)
		}
	default:
		rate = u.Get("iit.royalty.withholding_rate").Rate
		tax, err = max(amount, 0).Pct(rate)
	}
	return gen.WithholdingResult{
		Tax: gen.Money(tax.Money()), TaxableIncome: gen.Exact(amount.Exact()), Rate: gen.Rate(rate.Rate()),
		QuickDeduction: gen.Money(quick.Money()),
	}, err
}
