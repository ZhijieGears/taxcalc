package compare

import (
	"encoding/json"
	"reflect"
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
)

// goblRates maps the contract's Spanish VAT categories to gobl's rate keys (gobl v0.513.0 regimes/es/tax_categories.go).
var goblRates = map[string]cbc.Key{"general": tax.RateGeneral, "reduced": tax.RateReduced, "super_reduced": tax.RateSuperReduced}

// goblRounding maps the contract's rounding to gobl's rounding rules (gobl v0.513.0 tax/rounding_rules.go and
// tax/totals_calculator_currency.go): "precise" keeps four decimals and rounds each rate's tax once; "currency"
// rounds each line's amount to the cent before the sums but still computes each rate's tax once on the summed base,
// so gobl has no rounding of each line's tax.
var goblRounding = map[gen.VatRounding]cbc.Key{gen.VatRoundingDocument: tax.RoundingRulePrecise, gen.VatRoundingLine: tax.RoundingRuleCurrency}

// GoblVat computes the case's invoice with the Spanish regime of invopop/gobl v0.513.0 and returns it in the
// contract's shape; gobl carries no sources of its rates, so rules stay empty (VatAnswer leaves them out).
func GoblVat(c map[string]any) any {
	it := itemOf[gen.VatItem](c)
	p, _ := c["params"].(map[string]any)
	mode, _ := p["rounding"].(string)
	if mode == "" {
		mode = string(gen.VatRoundingDocument)
	}
	invalid := gen.VatResult{Rounding: gen.VatRounding(mode)}
	d, err := time.Parse(time.DateOnly, it.Date)
	if err != nil {
		return invalid
	}
	inv := &bill.Invoice{
		Regime: tax.WithRegime("ES"), Currency: currency.EUR, IssueDate: cal.DateOf(d), Code: "1",
		Supplier: &org.Party{Name: "S", TaxID: &tax.Identity{Country: "ES", Code: "B98602642"}},
		Tax:      &bill.Tax{Rounding: goblRounding[gen.VatRounding(mode)]},
	}
	if it.IncludesTax {
		inv.Tax.PricesInclude = tax.CategoryVAT
	}
	for _, l := range it.Lines {
		price, err := num.AmountFromString(string(l.Amount))
		if err != nil {
			return invalid
		}
		rate, ok := goblRates[l.Category]
		if !ok {
			rate = cbc.Key(l.Category)
		}
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(1, 0), Item: &org.Item{Name: "x", Price: &price},
			Taxes: tax.Set{{Category: tax.CategoryVAT, Rate: rate}},
		})
	}
	if err := inv.Calculate(); err != nil {
		return invalid
	}
	out := gen.VatResult{
		Valid: true, Problems: []gen.ItemProblem{}, Rounding: gen.VatRounding(mode),
		Net: gen.Money(inv.Totals.Total.String()), Tax: gen.Money(inv.Totals.Tax.String()), Gross: gen.Money(inv.Totals.TotalWithTax.String()),
	}
	for _, l := range inv.Lines {
		out.Lines = append(out.Lines, gen.VatLineResult{Rate: goblRate(l.Taxes[0].Percent)})
	}
	if ct := inv.Totals.Taxes.Category(tax.CategoryVAT); ct != nil {
		for _, rt := range ct.Rates {
			out.ByRate = append(out.ByRate, gen.VatRateTotal{
				Rate: goblRate(rt.Percent), Net: gen.Money(rt.Base.String()),
				Tax: gen.Money(rt.Amount.String()), Gross: gen.Money(rt.Base.Add(rt.Amount).String()),
			})
		}
	}
	return out
}

// goblRate writes gobl's percentage ("21.0%") as the contract's rate ("21").
func goblRate(p *num.Percentage) gen.Rate {
	if p == nil {
		return ""
	}
	s := strings.TrimSuffix(p.String(), "%")
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return gen.Rate(s)
}

// VatAnswer is the part's Check (devkit v0.12.7 README, bench conventions) and compares what every candidate
// computes: validity, each line's rate and amounts, the totals by rate and of the document. The rules with their
// sources and the rules version are the Gear's own record and left out, as are the problems' codes (each candidate
// reports errors its own way).
func VatAnswer(got any, k map[string]any) bool {
	b, err := json.Marshal(got)
	if err != nil {
		return false
	}
	var g map[string]any
	if err := json.Unmarshal(b, &g); err != nil {
		return false
	}
	project := func(m map[string]any) map[string]any {
		if m["valid"] != true {
			return map[string]any{"valid": false}
		}
		return map[string]any{"valid": true, "lines": m["lines"], "by_rate": m["by_rate"], "net": m["net"], "tax": m["tax"], "gross": m["gross"]}
	}
	return reflect.DeepEqual(project(g), project(k))
}
