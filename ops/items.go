package ops

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/taxcalc/gen"
)

// ogen v1.27.0 generates no constants for an x-extensible-enum.
const (
	ProblemAmount     gen.ProblemCode = "amount"
	ProblemDate       gen.ProblemCode = "date"
	ProblemRange      gen.ProblemCode = "range"
	ProblemIncomeType gen.ProblemCode = "income_type"
	ProblemMonths     gen.ProblemCode = "months"
	ProblemDays       gen.ProblemCode = "days"
	ProblemMissing    gen.ProblemCode = "missing"
	ProblemUnused     gen.ProblemCode = "unused"
	ProblemCategory   gen.ProblemCode = "category"
	ProblemRelief     gen.ProblemCode = "relief"
	ProblemLimit      gen.ProblemCode = "limit"
)

var Problems = []gen.ProblemCode{ProblemAmount, ProblemDate, ProblemRange, ProblemIncomeType, ProblemMonths, ProblemDays, ProblemMissing, ProblemUnused, ProblemCategory, ProblemRelief, ProblemLimit}

type fields struct {
	problems []gen.ItemProblem
}

func (f *fields) add(code gen.ProblemCode, field string) {
	f.problems = append(f.problems, gen.ItemProblem{Code: code, Field: field})
}

func (f *fields) ok() bool { return len(f.problems) == 0 }

func (f *fields) sorted() []gen.ItemProblem {
	return slices.SortedFunc(slices.Values(f.problems), func(a, b gen.ItemProblem) int {
		return cmp.Or(strings.Compare(a.Field, b.Field), strings.Compare(string(a.Code), string(b.Code)))
	})
}

func (f *fields) money(field string, v gen.OptMoney, need bool) Dec {
	if !v.Set {
		if need {
			f.add(ProblemMissing, field)
		}
		return 0
	}
	return f.required(field, v.Value)
}

func (f *fields) required(field string, v gen.Money) Dec {
	d, ok := ParseMoney(string(v))
	if !ok || d < 0 {
		f.add(ProblemAmount, field)
		return 0
	}
	return d
}

func (f *fields) signed(field string, v gen.Money) Dec {
	d, ok := ParseMoney(string(v))
	if !ok {
		f.add(ProblemAmount, field)
		return 0
	}
	return d
}

func (f *fields) unused(set map[string]bool) {
	for _, name := range slices.Sorted(maps.Keys(set)) {
		if set[name] {
			f.add(ProblemUnused, name)
		}
	}
}

func (f *fields) date(field, s string) (int64, time.Time) {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		f.add(ProblemDate, field)
		return 0, t
	}
	return datapack.Day(t), t
}

func sum(ds ...Dec) (Dec, error) {
	var s Dec
	for _, d := range ds {
		var err error
		if s, err = s.Add(d); err != nil {
			return 0, err
		}
	}
	return s, nil
}
