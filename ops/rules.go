package ops

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/taxcalc/gen"
)

// Rules are a country's rules package read; Stale is set per request by the Gear (datapack.Pack.Stale, gearkit
// go/v0.5.0), as the answers carry it next to Version.
type Rules struct {
	Version string
	Stale   bool
	byKey   map[string][]*Rule
}

type Rule struct {
	Name, Region string
	From, To     int64
	Value        Value
	used         gen.RuleUsed
}

type Value struct {
	Brackets     []Bracket `json:"brackets"`
	Amount       Dec       `json:"amount"`
	Rate         Dec       `json:"rate"`
	Threshold    Dec       `json:"threshold"`
	Fixed        Dec       `json:"fixed"`
	Share        Dec       `json:"share"`
	ExpenseShare Dec       `json:"expense_share"`
	AuthorShare  Dec       `json:"author_share"`
	Levies       []string  `json:"levies"`
	Min          Dec       `json:"min"`
	Max          Dec       `json:"max"`
	MinDaily     Dec       `json:"min_daily"`
	MaxDaily     Dec       `json:"max_daily"`
	Employer     Dec       `json:"employer"`
	Employee     Dec       `json:"employee"`
	Tranches     []Tranche `json:"tranches"`
}

// Tranche is a band of the cotización adicional de solidaridad (Orden PJC/297/2026 artículo 4): its rates apply to
// the part of the remuneration above Over, up to the next band.
type Tranche struct {
	Over     Dec `json:"over"`
	Employer Dec `json:"employer"`
	Employee Dec `json:"employee"`
}

// Bracket is a band of a progressive scale (国家税务总局公告2018年第61号 预扣率表一): the rate applies to the part above Over; Quick is the quick deduction
// (速算扣除数) that makes the rate times the whole amount less it equal the tax of the bands.
type Bracket struct {
	Over  Dec `json:"over"`
	Rate  Dec `json:"rate"`
	Quick Dec `json:"quick"`
}

func (d *Dec) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	v, ok := ParseDec(s)
	if !ok {
		return fmt.Errorf("%q is not a decimal", s)
	}
	*d = v
	return nil
}

func NewRules(p *datapack.Pack) (*Rules, error) {
	r := &Rules{Version: p.Meta.Version, byKey: map[string][]*Rule{}}
	for row := range p.Rows() {
		from, to := p.Period(row)
		rule := &Rule{Name: p.Value(row, "rule"), Region: p.Value(row, "region"), From: from, To: to}
		dec := json.NewDecoder(strings.NewReader(p.Value(row, "value")))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&rule.Value); err != nil {
			return nil, fmt.Errorf("%s: rule %s: %w", p.Meta.Name, rule.Name, err)
		}
		var sources []gen.Citation
		if err := json.Unmarshal([]byte(p.Value(row, "sources")), &sources); err != nil {
			return nil, fmt.Errorf("%s: rule %s: %w", p.Meta.Name, rule.Name, err)
		}
		rule.used = gen.RuleUsed{
			Rule: rule.Name, Region: rule.Region, ValidFrom: day(from, datapack.OpenFrom),
			ValidUntil: day(to, datapack.OpenTo), Sources: sources,
		}
		key := p.Value(row, "key")
		r.byKey[key] = append(r.byKey[key], rule)
	}
	return r, nil
}

func day(d, open int64) string {
	if d == open {
		return ""
	}
	return datapack.DayTime(d).Format(time.DateOnly)
}

// At is the rule in force on a day (days since 1970-01-01) in a region, or nationwide when region is empty.
func (r *Rules) At(name, region string, d int64) *Rule {
	key := name
	if region != "" {
		key += "@" + region
	}
	for _, rule := range r.byKey[key] {
		if rule.From <= d && d < rule.To {
			return rule
		}
	}
	return nil
}

func (r *Rules) Known(name string) bool { return len(r.byKey[name]) > 0 }

func (r *Rules) KnownIn(name, region string) bool { return len(r.byKey[name+"@"+region]) > 0 }

func (r *Rules) Regional(name string) bool {
	for key := range r.byKey {
		if strings.HasPrefix(key, name+"@") {
			return true
		}
	}
	return false
}

type Using struct {
	rules   *Rules
	day     int64
	used    []gen.RuleUsed
	missing bool
}

func (r *Rules) Using(d int64) *Using { return &Using{rules: r, day: d} }

func (u *Using) Get(name string) Value {
	return u.GetIn(name, "")
}

func (u *Using) GetIn(name, region string) Value {
	rule := u.rules.At(name, region, u.day)
	if rule == nil {
		u.missing = true
		return Value{}
	}
	if !containsRule(u.used, rule.used) {
		u.used = append(u.used, rule.used)
	}
	return rule.Value
}

func (u *Using) Has(name string) bool { return u.rules.At(name, "", u.day) != nil }

func containsRule(list []gen.RuleUsed, r gen.RuleUsed) bool {
	for _, e := range list {
		if reflect.DeepEqual(e, r) {
			return true
		}
	}
	return false
}

func Scale(brackets []Bracket, amount Dec) (rate, quick, tax Dec, err error) {
	// equivalent mutant: CONDITIONALS_BOUNDARY: an amount of 0 (amount < 0) falls in the first bracket, tax 0, quick 0.
	if amount <= 0 || len(brackets) == 0 {
		return brackets0(brackets), 0, 0, nil
	}
	b := brackets[0]
	for _, x := range brackets[1:] {
		if amount > x.Over {
			b = x
		}
	}
	t, err := amount.Pct(b.Rate)
	if err != nil {
		return 0, 0, 0, err
	}
	return b.Rate, b.Quick, t - b.Quick, nil
}

func brackets0(b []Bracket) Dec {
	if len(b) == 0 {
		return 0
	}
	return b[0].Rate
}
