package compare

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/taxcalc/bench/adapt/gobl"
	"github.com/ZhijieGears/taxcalc/bench/adapt/own"
	"github.com/ZhijieGears/taxcalc/bench/cases"
	"github.com/ZhijieGears/taxcalc/internal/casejson"
)

const Own = "自己写"

type Candidate struct {
	Name      string
	Footprint string
	Prepare   func(c map[string]any) any
	Run       func(in any) any
	Same      bool
}

func (c Candidate) Input(k map[string]any) any {
	if c.Prepare == nil {
		return k
	}
	return c.Prepare(k)
}

type Part struct {
	Name       string
	Input      []string
	Candidates []Candidate
	Check      func(got any, k map[string]any) bool
}

var Parts = []Part{
	{Name: "中国个人所得税预扣预缴", Input: []string{"item"}, Candidates: []Candidate{{Name: Own, Prepare: own.WithholdingPrepare, Run: own.WithholdingRun}}},
	{Name: "中国综合所得年度汇算", Input: []string{"item"}, Candidates: []Candidate{{Name: Own, Prepare: own.AnnualPrepare, Run: own.AnnualRun}}},
	{Name: "中国由税后反算税前", Input: []string{"item"}, Candidates: []Candidate{{Name: Own, Prepare: own.GrossPrepare, Run: own.GrossRun}}},
	{Name: "中国增值税计算", Input: []string{"item"}, Candidates: []Candidate{{Name: Own, Prepare: own.VatPrepare, Run: own.VatRun}}},
	{Name: "中国城市维护建设税与教育费附加", Input: []string{"item"}, Candidates: []Candidate{{Name: Own, Prepare: own.LevyPrepare, Run: own.LevyRun}}},
	{Name: "中国印花税", Input: []string{"item"}, Candidates: []Candidate{{Name: Own, Prepare: own.LevyPrepare, Run: own.LevyRun}}},
	{Name: "中国企业所得税预缴", Input: []string{"item"}, Candidates: []Candidate{{Name: Own, Prepare: own.CorporatePrepare, Run: own.CorporateRun}}},
	{Name: "西班牙社会保险缴费", Input: []string{"item"}, Candidates: []Candidate{{Name: Own, Prepare: own.ContributionsPrepare, Run: own.ContributionsRun}}},
	{
		Name: "西班牙增值税计算", Input: []string{"item"}, Check: VatAnswer,
		Candidates: []Candidate{
			{Name: Own, Footprint: "own-vat-es", Prepare: own.VatPrepare, Run: own.VatRun},
			{Name: "invopop/gobl", Footprint: "gobl", Prepare: gobl.Prepare, Run: gobl.Run, Same: true},
		},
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
	src, err := cases.Of(p.Name)
	if err != nil {
		return nil, err
	}
	return src.Read(p.Name, root)
}

func (p Part) BenchCandidates(cs []map[string]any) []bench.Candidate {
	out := make([]bench.Candidate, len(p.Candidates))
	for i, c := range p.Candidates {
		out[i] = bench.Candidate{Calls: make([]func(), len(cs)), Pass: make([]bool, len(cs)), Same: c.Same}
		for j, k := range cs {
			in := c.Input(k)
			out[i].Calls[j] = func() { c.Run(in) }
			out[i].Pass[j] = p.Passes(c, in, k)
		}
	}
	return out
}

func (p Part) Passes(c Candidate, in any, k map[string]any) (pass bool) {
	defer func() {
		if recover() != nil {
			pass = false
		}
	}()
	if p.Check != nil {
		return p.Check(c.Run(in), k)
	}
	want := map[string]any{}
	for f, v := range k {
		if f != "params" && f != "note" && !slices.ContainsFunc(p.Input, func(in string) bool { return strings.Split(in, ":")[0] == f }) {
			want[f] = v
		}
	}
	return casejson.Equal(c.Run(in), want)
}
