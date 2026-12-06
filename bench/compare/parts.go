package compare

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/ZhijieGears/taxcalc/gen"
	"github.com/ZhijieGears/taxcalc/ops"

	"github.com/ZhijieGears/taxcalc/bench/packs"
)

const Own = "自己写"

type Candidate struct {
	Name      string
	Footprint string
	Run       func(c map[string]any) any
	Same      bool
}

type Part struct {
	Name       string
	File       string
	Select     func(c map[string]any) bool
	Input      []string
	Candidates []Candidate
	Generate   func() []map[string]any
	Check      func(got any, k map[string]any) bool
}

var rules = sync.OnceValue(func() map[string]*ops.Rules { return packs.Rules(repoRoot()) })

// repoRoot is the Gear's root, the nearest directory up with its go.mod: the compare tests run in bench/compare,
// the footprint programs in bench (devkit v0.12.3 gearbench).
func repoRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	for {
		if b, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil && strings.HasPrefix(string(b), "module github.com/ZhijieGears/taxcalc\n") {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			panic("no go.mod of the Gear above " + dir)
		}
		dir = up
	}
}

var decoded sync.Map

func itemOf[T any](c map[string]any) *T {
	key := reflect.ValueOf(c).Pointer()
	if v, ok := decoded.Load(key); ok {
		if t, ok := v.(*T); ok {
			return t
		}
	}
	b, err := json.Marshal(c["item"])
	if err != nil {
		panic(err)
	}
	t := new(T)
	if err := json.Unmarshal(b, t); err != nil {
		panic(err)
	}
	decoded.Store(key, t)
	return t
}

func country(c map[string]any) string {
	p, _ := c["params"].(map[string]any)
	s, _ := p["country"].(string)
	return s
}

func incomeType(types ...string) func(map[string]any) bool {
	return func(c map[string]any) bool {
		it, _ := c["item"].(map[string]any)
		s, _ := it["income_type"].(string)
		return country(c) == "CN" && slices.Contains(types, s)
	}
}

func OwnWithholding(c map[string]any) any {
	f, _ := ops.Withholder(country(c))
	return f(rules()[country(c)], *itemOf[gen.WithholdingItem](c))
}

func OwnAnnual(c map[string]any) any {
	f, _ := ops.Assessor(country(c))
	return f(rules()[country(c)], *itemOf[gen.AnnualItem](c))
}

func OwnGross(c map[string]any) any {
	f, _ := ops.Grosser(country(c))
	return f(rules()[country(c)], *itemOf[gen.GrossFromNetItem](c))
}

func OwnVat(c map[string]any) any {
	f, _ := ops.VAT(country(c))
	p, _ := c["params"].(map[string]any)
	mode, _ := p["rounding"].(string)
	if mode == "" {
		mode = string(gen.VatRoundingDocument)
	}
	return f(rules()[country(c)], gen.VatRounding(mode), *itemOf[gen.VatItem](c))
}

func stamp(c map[string]any) bool {
	it, _ := c["item"].(map[string]any)
	s, _ := it["levy"].(string)
	return strings.HasPrefix(s, "stamp_")
}

func OwnCorporate(c map[string]any) any {
	f, _ := ops.CorporatePrepayment(country(c))
	return f(rules()[country(c)], *itemOf[gen.CorporatePrepaymentItem](c))
}

func OwnContributions(c map[string]any) any {
	f, _ := ops.Contributions(country(c))
	return f(rules()[country(c)], *itemOf[gen.ContributionItem](c))
}

func OwnLevy(c map[string]any) any {
	f, _ := ops.Levy(country(c))
	return f(rules()[country(c)], *itemOf[gen.LevyItem](c))
}

var Parts = []Part{
	{
		Name: "中国个人所得税预扣预缴", File: "withhold-income-tax.json", Input: []string{"item"},
		Select:     incomeType("wages", "annual_bonus", "labour", "author", "royalty"),
		Candidates: []Candidate{{Name: Own, Footprint: "own", Run: OwnWithholding}},
	},
	{
		Name: "中国综合所得年度汇算", File: "assess-income-tax.json", Input: []string{"item"},
		Select:     func(c map[string]any) bool { return country(c) == "CN" },
		Candidates: []Candidate{{Name: Own, Footprint: "own", Run: OwnAnnual}},
	},
	{
		Name: "中国由税后反算税前", File: "gross-from-net.json", Input: []string{"item"},
		Select:     func(c map[string]any) bool { return country(c) == "CN" },
		Candidates: []Candidate{{Name: Own, Footprint: "own", Run: OwnGross}},
	},
	{
		Name: "中国增值税计算", File: "calculate-vat.json", Input: []string{"item"},
		Select:     func(c map[string]any) bool { return country(c) == "CN" },
		Candidates: []Candidate{{Name: Own, Footprint: "own", Run: OwnVat}},
	},
	{
		Name: "中国城市维护建设税与教育费附加", File: "calculate-levies.json", Input: []string{"item"},
		Select:     func(c map[string]any) bool { return country(c) == "CN" && !stamp(c) },
		Candidates: []Candidate{{Name: Own, Footprint: "own", Run: OwnLevy}},
	},
	{
		Name: "中国印花税", File: "calculate-levies.json", Input: []string{"item"},
		Select:     func(c map[string]any) bool { return country(c) == "CN" && stamp(c) },
		Candidates: []Candidate{{Name: Own, Footprint: "own", Run: OwnLevy}},
	},
	{
		Name: "中国企业所得税预缴", File: "prepay-corporate-tax.json", Input: []string{"item"},
		Select:     func(c map[string]any) bool { return country(c) == "CN" },
		Candidates: []Candidate{{Name: Own, Footprint: "own", Run: OwnCorporate}},
	},
	{
		Name: "西班牙社会保险缴费", File: "calculate-contributions.json", Input: []string{"item"},
		Select:     func(c map[string]any) bool { return country(c) == "ES" },
		Candidates: []Candidate{{Name: Own, Footprint: "own", Run: OwnContributions}},
	},
	{
		Name: "西班牙增值税计算", File: "calculate-vat.json", Input: []string{"item"},
		Select:     func(c map[string]any) bool { return country(c) == "ES" },
		Candidates: []Candidate{{Name: Own, Footprint: "own", Run: OwnVat}},
	},
}

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}

func (p Part) OwnIndex() int {
	return slices.IndexFunc(p.Candidates, func(c Candidate) bool { return c.Name == Own })
}

func (p Part) Cases(root string) ([]map[string]any, error) {
	b, err := os.ReadFile(filepath.Join(root, "tests", "cases", p.File))
	if err != nil {
		return nil, err
	}
	var f struct {
		Cases []map[string]any `json:"cases"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", p.File, err)
	}
	var out []map[string]any
	for _, c := range f.Cases {
		if p.Select == nil || p.Select(c) {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: no cases in %s", p.Name, p.File)
	}
	if p.Generate != nil {
		out = append(out, p.Generate()...)
	}
	return out, nil
}

func (p Part) Passes(c Candidate, k map[string]any) (pass bool) {
	defer func() {
		if recover() != nil {
			pass = false
		}
	}()
	if p.Check != nil {
		return p.Check(c.Run(k), k)
	}
	b, err := json.Marshal(c.Run(k))
	if err != nil {
		return false
	}
	var got any
	if err := json.Unmarshal(b, &got); err != nil {
		return false
	}
	want := map[string]any{}
	for f, v := range k {
		if f != "params" && f != "note" && !slices.ContainsFunc(p.Input, func(in string) bool { return strings.Split(in, ":")[0] == f }) {
			want[f] = v
		}
	}
	return reflect.DeepEqual(got, want)
}
