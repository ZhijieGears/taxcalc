package ops

import "github.com/ZhijieGears/taxcalc/gen"

func Withholder(country string) (func(*Rules, gen.WithholdingItem) gen.WithholdingResult, bool) {
	switch country {
	case "CN":
		return withholdCN, true
	}
	return nil, false
}

func withholdingInvalid(f *fields) gen.WithholdingResult {
	return gen.WithholdingResult{Problems: f.sorted(), Rules: []gen.RuleUsed{}}
}

func withholdingResult(u *Using, r gen.WithholdingResult) gen.WithholdingResult {
	r.Valid, r.Problems, r.Rules, r.RulesVersion, r.RulesStale = true, []gen.ItemProblem{}, u.used, u.rules.Version, u.rules.Stale
	return r
}
