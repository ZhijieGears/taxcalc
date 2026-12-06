package gobl

import (
	"strings"
	"time"

	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	_ "github.com/invopop/gobl/regimes"
	"github.com/invopop/gobl/tax"

	"github.com/ZhijieGears/taxcalc/gen"

	"github.com/ZhijieGears/taxcalc/bench/adapt/own"
)

// rates maps the contract's Spanish VAT categories to gobl's rate keys (gobl v0.513.0 regimes/es/tax_categories.go).
var rates = map[string]cbc.Key{"general": tax.RateGeneral, "reduced": tax.RateReduced, "super_reduced": tax.RateSuperReduced}

// rounding maps the contract's rounding to gobl's rounding rules (gobl v0.513.0 tax/rounding_rules.go and
// tax/totals_calculator_currency.go): "precise" keeps four decimals and rounds each rate's tax once; "currency"
// rounds each line's amount to the cent before the sums but still computes each rate's tax once on the summed base,
// so gobl has no rounding of each line's tax.
var rounding = map[gen.VatRounding]cbc.Key{gen.VatRoundingDocument: tax.RoundingRulePrecise, gen.VatRoundingLine: tax.RoundingRuleCurrency}

type line struct {
	price num.Amount
	rate  cbc.Key
}

type input struct {
	valid    bool
	mode     gen.VatRounding
	date     cal.Date
	includes bool
	lines    []line
}

// Prepare parses the case's item into the values gobl v0.513.0 takes; an item it cannot parse gives an invalid result.
func Prepare(c map[string]any) any {
	it, _ := c["item"].(map[string]any)
	in := input{mode: own.Rounding(c)}
	date, _ := it["date"].(string)
	d, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return in
	}
	in.date = cal.DateOf(d)
	in.includes, _ = it["includes_tax"].(bool)
	ls, _ := it["lines"].([]any)
	for _, l := range ls {
		m, _ := l.(map[string]any)
		amount, _ := m["amount"].(string)
		price, err := num.AmountFromString(amount)
		if err != nil {
			return in
		}
		category, _ := m["category"].(string)
		rate, ok := rates[category]
		if !ok {
			rate = cbc.Key(category)
		}
		in.lines = append(in.lines, line{price, rate})
	}
	in.valid = true
	return in
}

// Run computes the invoice with the Spanish regime of invopop/gobl v0.513.0 and returns it in the contract's shape;
// gobl carries no sources of its rates, so rules stay empty (the part's Check leaves them out).
func Run(a any) any {
	in, _ := a.(input)
	invalid := gen.VatResult{Rounding: in.mode}
	if !in.valid {
		return invalid
	}
	inv := &bill.Invoice{
		Regime: tax.WithRegime("ES"), Currency: currency.EUR, IssueDate: in.date, Code: "1",
		Supplier: &org.Party{Name: "S", TaxID: &tax.Identity{Country: "ES", Code: "B98602642"}},
		Tax:      &bill.Tax{Rounding: rounding[in.mode]},
	}
	if in.includes {
		inv.Tax.PricesInclude = tax.CategoryVAT
	}
	for _, l := range in.lines {
		price := l.price
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "x", Price: &price},
			Taxes: tax.Set{{Category: tax.CategoryVAT, Rate: l.rate}},
		})
	}
	if err := inv.Calculate(); err != nil {
		return invalid
	}
	out := gen.VatResult{
		Valid: true, Problems: []gen.ItemProblem{}, Rounding: in.mode,
		Net: gen.Money(inv.Totals.Total.String()), Tax: gen.Money(inv.Totals.Tax.String()), Gross: gen.Money(inv.Totals.TotalWithTax.String()),
	}
	for _, l := range inv.Lines {
		out.Lines = append(out.Lines, gen.VatLineResult{Rate: rateOf(l.Taxes[0].Percent)})
	}
	if ct := inv.Totals.Taxes.Category(tax.CategoryVAT); ct != nil {
		for _, rt := range ct.Rates {
			out.ByRate = append(out.ByRate, gen.VatRateTotal{
				Rate: rateOf(rt.Percent), Net: gen.Money(rt.Base.String()),
				Tax: gen.Money(rt.Amount.String()), Gross: gen.Money(rt.Base.Add(rt.Amount).String()),
			})
		}
	}
	return out
}

// rateOf writes gobl's percentage ("21.0%") as the contract's rate ("21").
func rateOf(p *num.Percentage) gen.Rate {
	if p == nil {
		return ""
	}
	s := strings.TrimSuffix(p.String(), "%")
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return gen.Rate(s)
}
