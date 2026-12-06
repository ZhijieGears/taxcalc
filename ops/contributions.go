package ops

import (
	"fmt"

	"github.com/ZhijieGears/taxcalc/gen"
)

func Contributions(country string) (func(*Rules, gen.ContributionItem) gen.ContributionResult, bool) {
	switch country {
	case "ES":
		return contributionsES, true
	}
	return nil, false
}

func contributionsInvalid(f *fields) gen.ContributionResult {
	return gen.ContributionResult{Problems: f.sorted(), Lines: []gen.ContributionLine{}, Rules: []gen.RuleUsed{}}
}

type contribution struct {
	concept        string
	base           Dec
	employer, empl Dec
}

// contributionsES is the Régimen General of the Orden de cotización (Orden PJC/297/2026 artículos 2, 3, 4 and 33).
func contributionsES(rules *Rules, it gen.ContributionItem) gen.ContributionResult {
	f := &fields{}
	d, _ := f.date("date", it.Date)
	rem := f.required("remuneration", it.Remuneration)
	if it.Scheme != "general" {
		f.add(ProblemCategory, "scheme")
	}
	group, days := 0, 0
	switch {
	case !it.Group.Set:
		f.add(ProblemMissing, "group")
	case it.Group.Value < 1 || it.Group.Value > 11:
		f.add(ProblemCategory, "group")
	default:
		group = it.Group.Value
	}
	switch {
	case group >= 8 && !it.Days.Set:
		f.add(ProblemMissing, "days")
	case group >= 8 && (it.Days.Value < 1 || it.Days.Value > 31):
		f.add(ProblemDays, "days")
	case group >= 8:
		days = it.Days.Value
	case group > 0 && it.Days.Set:
		f.add(ProblemUnused, "days")
	}
	unemployment := ""
	switch {
	case !it.Contract.Set:
		f.add(ProblemMissing, "contract")
	case it.Contract.Value == "indefinite" || it.Contract.Value == "temporary":
		unemployment = "ss.general.unemployment_" + it.Contract.Value
	default:
		f.add(ProblemCategory, "contract")
	}
	var injury Dec
	if !it.WorkInjuryRate.Set {
		f.add(ProblemMissing, "work_injury_rate")
	} else if r, ok := ParseRate(string(it.WorkInjuryRate.Value)); !ok || r < 0 || r > Whole(100) {
		f.add(ProblemAmount, "work_injury_rate")
	} else {
		injury = r
	}
	if !f.ok() {
		return contributionsInvalid(f)
	}
	u := rules.Using(d)
	gb := u.Get(fmt.Sprintf("ss.general.base_group_%d", group))
	pb := u.Get("ss.general.professional_base")
	common := u.Get("ss.general.common")
	equity := u.Get("ss.general.intergenerational_equity")
	unemp := u.Get(unemployment)
	guarantee := u.Get("ss.general.wage_guarantee")
	training := u.Get("ss.general.training")
	solidarity := u.Get("ss.general.solidarity")
	if u.missing {
		f.add(ProblemRange, "date")
		return contributionsInvalid(f)
	}
	lo, hi, plo := gb.Min, gb.Max, pb.Min
	if group >= 8 {
		lo, hi = gb.MinDaily*Dec(days), gb.MaxDaily*Dec(days)
		plo = lo
	}
	base := min(max(rem, lo), hi)
	prof := min(max(rem, plo), hi)
	lines := []contribution{
		{"common", base, common.Employer, common.Employee},
		{"intergenerational_equity", base, equity.Employer, equity.Employee},
		{"work_injury", prof, injury, 0},
		{"unemployment", prof, unemp.Employer, unemp.Employee},
		{"wage_guarantee", prof, guarantee.Employer, guarantee.Employee},
		{"training", prof, training.Employer, training.Employee},
	}
	tranches, err := solidarityTranches(solidarity.Tranches, hi)
	if err != nil {
		f.add(ProblemAmount, "remuneration")
		return contributionsInvalid(f)
	}
	for i, t := range tranches {
		top := rem
		if i+1 < len(tranches) {
			top = min(rem, tranches[i+1].Over)
		}
		if top > t.Over {
			lines = append(lines, contribution{"solidarity", top - t.Over, t.Employer, t.Employee})
		}
	}
	r, err := contributionLines(lines)
	if err != nil {
		f.add(ProblemAmount, "remuneration")
		return contributionsInvalid(f)
	}
	r.Valid, r.Problems, r.Rules, r.RulesVersion = true, []gen.ItemProblem{}, u.used, rules.Version
	return r
}

func contributionLines(lines []contribution) (gen.ContributionResult, error) {
	var r gen.ContributionResult
	var employer, employee Dec
	for _, l := range lines {
		er, err := l.base.toCents(l.employer, magnitude(Whole(100)))
		if err != nil {
			return r, err
		}
		ee, err := l.base.toCents(l.empl, magnitude(Whole(100)))
		if err != nil {
			return r, err
		}
		if employer, err = employer.Add(er); err != nil {
			return r, err
		}
		if employee, err = employee.Add(ee); err != nil {
			return r, err
		}
		r.Lines = append(r.Lines, gen.ContributionLine{
			Concept: l.concept, Base: gen.Money(l.base.Money()), EmployerRate: gen.Rate(l.employer.Rate()),
			EmployeeRate: gen.Rate(l.empl.Rate()), Employer: gen.Money(er.Money()), Employee: gen.Money(ee.Money()),
		})
	}
	r.Employer, r.Employee = gen.Money(employer.Money()), gen.Money(employee.Money())
	return r, nil
}

// solidarityTranches starts the cotización adicional de solidaridad at top, the maximum base of the month: for a
// group with daily bases the daily maximum times the days (Orden PJC/297/2026 artículo 17.2), the tranches' limits
// then scaled from the monthly maximum's like the tranches of Ley General de la Seguridad Social artículo 19 bis (up
// to 10% and 50% above the maximum base), each rounded to the cent.
func solidarityTranches(tranches []Tranche, top Dec) ([]Tranche, error) {
	if len(tranches) == 0 || tranches[0].Over == top {
		return tranches, nil
	}
	out := make([]Tranche, len(tranches))
	for i, t := range tranches {
		over, err := t.Over.toCents(top, magnitude(tranches[0].Over))
		if err != nil {
			return nil, err
		}
		out[i] = t
		out[i].Over = over
	}
	return out, nil
}
