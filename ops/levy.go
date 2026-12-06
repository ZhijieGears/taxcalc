package ops

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ZhijieGears/taxcalc/gen"
)

func Levy(string) (func(*Rules, gen.LevyItem) gen.LevyResult, bool) { return levy, true }

func levyInvalid(f *fields) gen.LevyResult {
	return gen.LevyResult{Problems: f.sorted(), Rules: []gen.RuleUsed{}}
}

func identifier(s string) bool {
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool { return (r < 'a' || r > 'z') && r != '_' })
}

func levy(rules *Rules, it gen.LevyItem) gen.LevyResult {
	f := &fields{}
	d, _ := f.date("date", it.Date)
	base := f.required("base", it.Base)
	name := "levy." + it.Levy
	region := ""
	switch {
	case !identifier(it.Levy):
		f.add(ProblemCategory, "levy")
	case it.Region.Set && rules.KnownIn(name, it.Region.Value):
		region = it.Region.Value
	case !rules.Known(name) && !it.Region.Set && rules.Regional(name):
		f.add(ProblemMissing, "region")
	case !rules.Known(name) && it.Region.Set && rules.Regional(name):
		f.add(ProblemCategory, "region")
	case !rules.Known(name):
		f.add(ProblemCategory, "levy")
	}
	for i, r := range it.Reliefs {
		if !identifier(r) || !rules.Known("relief."+r) || slices.Index(it.Reliefs, r) < i {
			f.add(ProblemRelief, fmt.Sprintf("reliefs[%d]", i))
		}
	}
	if !f.ok() {
		return levyInvalid(f)
	}
	u := rules.Using(d)
	lv := u.GetIn(name, region)
	rate := lv.Rate
	if u.missing {
		f.add(ProblemRange, "date")
		return levyInvalid(f)
	}
	reliefs := make([]Value, len(it.Reliefs))
	for i, r := range it.Reliefs {
		if !u.Has("relief." + r) {
			f.add(ProblemRange, fmt.Sprintf("reliefs[%d]", i))
			continue
		}
		reliefs[i] = u.Get("relief." + r)
	}
	if !f.ok() {
		return levyInvalid(f)
	}
	keep := Whole(100) - lv.Share
	for i, r := range reliefs {
		if !slices.Contains(r.Levies, it.Levy) {
			f.add(ProblemRelief, fmt.Sprintf("reliefs[%d]", i))
		}
		keep -= r.Share
	}
	if !f.ok() {
		return levyInvalid(f)
	}
	amount, err := levyAmount(base, rate, max(keep, 0))
	if err != nil {
		f.add(ProblemAmount, "base")
		return levyInvalid(f)
	}
	return gen.LevyResult{
		Valid: true, Problems: []gen.ItemProblem{}, Rate: gen.Rate(rate.Rate()), Amount: gen.Money(amount.Money()),
		Rules: u.used, RulesVersion: rules.Version,
	}
}

func levyAmount(base, rate, keep Dec) (Dec, error) {
	return pctPctCents(base, rate, keep)
}
