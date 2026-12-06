package own

import (
	"encoding/json"
	"sync"

	"github.com/ZhijieGears/taxcalc/gen"
	"github.com/ZhijieGears/taxcalc/ops"

	"github.com/ZhijieGears/taxcalc/bench/cases"
	"github.com/ZhijieGears/taxcalc/bench/packs"
)

var rules = sync.OnceValue(func() map[string]*ops.Rules { return packs.Rules(packs.Root()) })

func itemOf[T any](c map[string]any) T {
	b, err := json.Marshal(c["item"])
	if err != nil {
		panic(err)
	}
	var t T
	if err := json.Unmarshal(b, &t); err != nil {
		panic(err)
	}
	return t
}

type call[I, R any] struct {
	f     func(*ops.Rules, I) R
	rules *ops.Rules
	item  I
}

func prepare[I, R any](c map[string]any, pick func(string) (func(*ops.Rules, I) R, bool)) any {
	cc := cases.CountryOf(c)
	f, _ := pick(cc)
	return call[I, R]{f, rules()[cc], itemOf[I](c)}
}

func run[I, R any](in any) any {
	c, _ := in.(call[I, R])
	return c.f(c.rules, c.item)
}

func WithholdingPrepare(c map[string]any) any { return prepare(c, ops.Withholder) }
func WithholdingRun(in any) any               { return run[gen.WithholdingItem, gen.WithholdingResult](in) }

func AnnualPrepare(c map[string]any) any { return prepare(c, ops.Assessor) }
func AnnualRun(in any) any               { return run[gen.AnnualItem, gen.AnnualResult](in) }

func GrossPrepare(c map[string]any) any { return prepare(c, ops.Grosser) }
func GrossRun(in any) any               { return run[gen.GrossFromNetItem, gen.GrossFromNetResult](in) }

func CorporatePrepare(c map[string]any) any { return prepare(c, ops.CorporatePrepayment) }
func CorporateRun(in any) any {
	return run[gen.CorporatePrepaymentItem, gen.CorporatePrepaymentResult](in)
}

func ContributionsPrepare(c map[string]any) any { return prepare(c, ops.Contributions) }
func ContributionsRun(in any) any               { return run[gen.ContributionItem, gen.ContributionResult](in) }

func LevyPrepare(c map[string]any) any { return prepare(c, ops.Levy) }
func LevyRun(in any) any               { return run[gen.LevyItem, gen.LevyResult](in) }

type vatCall struct {
	f     func(*ops.Rules, gen.VatRounding, gen.VatItem) gen.VatResult
	rules *ops.Rules
	mode  gen.VatRounding
	item  gen.VatItem
}

func Rounding(c map[string]any) gen.VatRounding {
	p, _ := c["params"].(map[string]any)
	if mode, _ := p["rounding"].(string); mode != "" {
		return gen.VatRounding(mode)
	}
	return gen.VatRoundingDocument
}

func VatPrepare(c map[string]any) any {
	cc := cases.CountryOf(c)
	f, _ := ops.VAT(cc)
	return vatCall{f, rules()[cc], Rounding(c), itemOf[gen.VatItem](c)}
}

func VatRun(in any) any {
	c, _ := in.(vatCall)
	return c.f(c.rules, c.mode, c.item)
}
