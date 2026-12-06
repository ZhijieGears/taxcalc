package ops

import "github.com/ZhijieGears/taxcalc/gen"

func CorporatePrepayment(string) (func(*Rules, gen.CorporatePrepaymentItem) gen.CorporatePrepaymentResult, bool) {
	return corporatePrepayment, true
}

func corporateInvalid(f *fields) gen.CorporatePrepaymentResult {
	return gen.CorporatePrepaymentResult{Problems: f.problems, Rules: []gen.RuleUsed{}}
}

func corporatePrepayment(rules *Rules, it gen.CorporatePrepaymentItem) gen.CorporatePrepaymentResult {
	f := &fields{}
	d, _ := f.date("date", it.Date)
	profit := f.signed("profit", it.Profit)
	prepaid := f.money("prepaid", it.Prepaid, false)
	name := "cit." + it.Regime
	if !identifier(it.Regime) || !rules.Known(name) {
		f.add(ProblemCategory, "regime")
	}
	if !f.ok() {
		return corporateInvalid(f)
	}
	u := rules.Using(d)
	regime := u.Get(name)
	if u.missing {
		f.add(ProblemRange, "date")
		return corporateInvalid(f)
	}
	if regime.Threshold > 0 && profit > regime.Threshold {
		f.add(ProblemLimit, "profit")
		return corporateInvalid(f)
	}
	share := regime.Share
	if share == 0 {
		share = Whole(100)
	}
	taxable, err := max(profit, 0).Pct(share)
	if err != nil {
		f.add(ProblemAmount, "profit")
		return corporateInvalid(f)
	}
	tax, err := pctPctCents(max(profit, 0), share, regime.Rate)
	if err != nil {
		f.add(ProblemAmount, "profit")
		return corporateInvalid(f)
	}
	return gen.CorporatePrepaymentResult{
		Valid: true, Problems: []gen.ItemProblem{}, Rate: gen.Rate(regime.Rate.Rate()),
		TaxableIncome: gen.Exact(taxable.Exact()), CumulativeTax: gen.Money(tax.Money()),
		Balance: gen.Money((tax - prepaid).Money()), Rules: u.used, RulesVersion: rules.Version,
	}
}
