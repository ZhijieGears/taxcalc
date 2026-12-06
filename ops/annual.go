package ops

import "github.com/ZhijieGears/taxcalc/gen"

func Assessor(country string) (func(*Rules, gen.AnnualItem) gen.AnnualResult, bool) {
	switch country {
	case "CN":
		return assessCN, true
	}
	return nil, false
}

func annualInvalid(f *fields) gen.AnnualResult {
	return gen.AnnualResult{Problems: f.sorted(), Rules: []gen.RuleUsed{}}
}
