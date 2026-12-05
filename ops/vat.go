package ops

import (
	"strings"

	"github.com/ZhijieGears/taxcalc/gen"
)

// VAT is the same for every country: a category names the rule vat.<category> of the country's package.
func VAT(string) (func(*Rules, gen.VatItem) gen.VatResult, bool) { return vat, true }

func vatInvalid(f *fields) gen.VatResult {
	return gen.VatResult{Problems: f.problems, Rules: []gen.RuleUsed{}}
}

func vat(rules *Rules, it gen.VatItem) gen.VatResult {
	f := &fields{}
	d, _ := f.date("date", it.Date)
	amount := f.required("amount", it.Amount)
	name := "vat." + it.Category
	if it.Category == "" || strings.ContainsFunc(it.Category, func(r rune) bool { return (r < 'a' || r > 'z') && r != '_' }) ||
		!rules.Known(name) {
		f.add(ProblemCategory, "category")
	}
	if !f.ok() {
		return vatInvalid(f)
	}
	u := rules.Using(d)
	rate := u.Get(name).Rate
	if u.missing {
		f.add(ProblemRange, "date")
		return vatInvalid(f)
	}
	net, tax, gross, err := vatOf(amount, rate, it.IncludesTax)
	if err != nil {
		f.add(ProblemAmount, "amount")
		return vatInvalid(f)
	}
	return gen.VatResult{
		Valid: true, Problems: []gen.ItemProblem{}, Rate: gen.Rate(rate.Rate()), Net: gen.Money(net.Money()),
		Tax: gen.Money(tax.Money()), Gross: gen.Money(gross.Money()), Rules: u.used, RulesVersion: rules.Version,
	}
}

// vatOf rounds the tax to the cent once, from the exact product.
func vatOf(amount, rate Dec, includesTax bool) (net, tax, gross Dec, err error) {
	if !includesTax {
		if tax, err = amount.toCents(rate, magnitude(Whole(100))); err != nil {
			return 0, 0, 0, err
		}
		gross, err = amount.Add(tax)
		return amount, tax, gross, err
	}
	if tax, err = amount.toCents(rate, magnitude(Whole(100)+rate)); err != nil {
		return 0, 0, 0, err
	}
	return amount - tax, tax, amount, nil
}
