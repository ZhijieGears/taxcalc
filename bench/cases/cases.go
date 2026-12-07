package cases

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ZhijieGears/taxcalc/internal/casejson"
)

type Source struct {
	File     string
	Select   func(c map[string]any) bool
	Generate func() []map[string]any
}

var Sources = map[string]Source{
	"中国个人所得税预扣预缴":     {File: "withhold-income-tax.json", Select: incomeType("wages", "annual_bonus", "labour", "author", "royalty")},
	"中国综合所得年度汇算":      {File: "assess-income-tax.json", Select: Country("CN")},
	"中国由税后反算税前":       {File: "gross-from-net.json", Select: Country("CN")},
	"中国增值税计算":         {File: "calculate-vat.json", Select: Country("CN")},
	"中国城市维护建设税与教育费附加": {File: "calculate-levies.json", Select: func(c map[string]any) bool { return CountryOf(c) == "CN" && !stamp(c) }},
	"中国印花税":           {File: "calculate-levies.json", Select: func(c map[string]any) bool { return CountryOf(c) == "CN" && stamp(c) }},
	"中国企业所得税预缴":       {File: "prepay-corporate-tax.json", Select: Country("CN")},
	"西班牙社会保险缴费":       {File: "calculate-contributions.json", Select: Country("ES")},
	"西班牙增值税计算":        {File: "calculate-vat.json", Select: Country("ES")},
}

func CountryOf(c map[string]any) string {
	p, _ := c["params"].(map[string]any)
	s, _ := p["country"].(string)
	return s
}

func Country(cc string) func(map[string]any) bool {
	return func(c map[string]any) bool { return CountryOf(c) == cc }
}

func incomeType(types ...string) func(map[string]any) bool {
	return func(c map[string]any) bool {
		it, _ := c["item"].(map[string]any)
		s, _ := it["income_type"].(string)
		return CountryOf(c) == "CN" && slices.Contains(types, s)
	}
}

func Of(part string) (Source, error) {
	s, ok := Sources[part]
	if !ok {
		return Source{}, fmt.Errorf("no case source for part %q in bench/cases", part)
	}
	return s, nil
}

func (s Source) Read(part, root string) ([]map[string]any, []string, error) {
	var out []map[string]any
	var echo []string
	if s.File != "" {
		b, err := os.ReadFile(filepath.Join(root, "tests", "cases", s.File))
		if err != nil {
			return nil, nil, err
		}
		var f struct {
			Echo  []string         `json:"echo"`
			Cases []map[string]any `json:"cases"`
		}
		if err := casejson.Decode(b, &f); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", s.File, err)
		}
		echo = f.Echo
		for _, c := range f.Cases {
			c = casejson.ForBuild(c)
			if s.Select == nil || s.Select(c) {
				out = append(out, c)
			}
		}
	}
	if s.Generate != nil {
		out = append(out, s.Generate()...)
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("%s: no cases selected from the file %q and none generated", part, s.File)
	}
	return out, echo, nil
}

func stamp(c map[string]any) bool {
	it, _ := c["item"].(map[string]any)
	s, _ := it["levy"].(string)
	return strings.HasPrefix(s, "stamp_")
}
