package ops

import (
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/taxcalc/gen"
)

// assessCN is the annual reconciliation of 中华人民共和国个人所得税法 第六条 and 个人所得税综合所得汇算清缴管理办法
// (国家税务总局令第57号) 第三条: the income amount less 60000, the deductions and donations, times the rate less the
// quick deduction, less reliefs and the tax prepaid.
func assessCN(rules *Rules, it gen.AnnualItem) gen.AnnualResult {
	f := &fields{}
	wages := f.money("wages", it.Wages, false)
	labour := f.money("labour", it.Labour, false)
	author := f.money("author", it.Author, false)
	royalty := f.money("royalty", it.Royalty, false)
	exempt := f.money("exempt_income", it.ExemptIncome, false)
	special := f.money("special_deductions", it.SpecialDeductions, false)
	additional := f.money("special_additional_deductions", it.SpecialAdditionalDeductions, false)
	other := f.money("other_deductions", it.OtherDeductions, false)
	donations := f.money("donations", it.Donations, false)
	reliefs := f.money("reliefs", it.Reliefs, false)
	prepaid := f.money("prepaid", it.Prepaid, false)
	if it.Year < 1 || it.Year > 9999 {
		f.add(ProblemDate, "year")
	}
	if !f.ok() {
		return annualInvalid(f)
	}
	u := rules.Using(datapack.Day(time.Date(it.Year, 12, 31, 0, 0, 0, 0, time.UTC)))
	shares := u.Get("iit.comprehensive.income_amount")
	basic := u.Get("iit.comprehensive.basic_deduction").Amount
	brackets := u.Get("iit.comprehensive.scale").Brackets
	if u.missing {
		f.add(ProblemRange, "year")
		return annualInvalid(f)
	}
	r, err := annualCN(shares, basic, brackets, []Dec{wages, labour, author, royalty},
		[]Dec{exempt, special, additional, other, donations}, reliefs, prepaid)
	if err != nil {
		f.add(ProblemAmount, "wages")
		return annualInvalid(f)
	}
	r.Valid, r.Problems, r.Rules, r.RulesVersion, r.RulesStale = true, []gen.ItemProblem{}, u.used, rules.Version, rules.Stale
	return r
}

func annualCN(shares Value, basic Dec, brackets []Bracket, incomes, deductions []Dec, reliefs, prepaid Dec) (gen.AnnualResult, error) {
	wages, labour, author, royalty := incomes[0], incomes[1], incomes[2], incomes[3]
	keep := Whole(100) - shares.ExpenseShare
	other, err := sum(labour, royalty)
	if err != nil {
		return gen.AnnualResult{}, err
	}
	other, err = other.Pct(keep)
	if err != nil {
		return gen.AnnualResult{}, err
	}
	a, err := author.Pct(keep)
	if err != nil {
		return gen.AnnualResult{}, err
	}
	if a, err = a.Pct(shares.AuthorShare); err != nil {
		return gen.AnnualResult{}, err
	}
	amount, err := sum(wages, other, a)
	if err != nil {
		return gen.AnnualResult{}, err
	}
	off, err := sum(append(deductions, basic)...)
	if err != nil {
		return gen.AnnualResult{}, err
	}
	taxable := amount - off
	rate, quick, tax, err := Scale(brackets, taxable)
	if err != nil {
		return gen.AnnualResult{}, err
	}
	due := max(tax.Cents()-reliefs, 0)
	return gen.AnnualResult{
		IncomeAmount: gen.Exact(amount.Exact()), TaxableIncome: gen.Exact(taxable.Exact()), Rate: gen.Rate(rate.Rate()),
		QuickDeduction: gen.Money(quick.Money()), Tax: gen.Money(due.Money()), Balance: gen.Money((due - prepaid).Money()),
	}, nil
}
