package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/taxcalc/bench/compare"
)

type call struct {
	run func(map[string]any) any
	c   map[string]any
}

func main() {
	bench.Footprint(func() []call {
		var out []call
		for _, f := range []struct {
			file string
			run  func(map[string]any) any
		}{
			{"withhold-income-tax.json", compare.OwnWithholding},
			{"assess-income-tax.json", compare.OwnAnnual},
			{"gross-from-net.json", compare.OwnGross},
			{"calculate-vat.json", compare.OwnVat},
			{"calculate-levies.json", compare.OwnLevy},
			{"prepay-corporate-tax.json", compare.OwnCorporate},
			{"calculate-contributions.json", compare.OwnContributions},
		} {
			b, err := os.ReadFile(filepath.Join("..", "tests", "cases", f.file))
			if err != nil {
				panic(err)
			}
			var cases struct {
				Cases []map[string]any `json:"cases"`
			}
			if err := json.Unmarshal(b, &cases); err != nil {
				panic(err)
			}
			for _, c := range cases.Cases {
				out = append(out, call{f.run, c})
			}
		}
		return out
	}, func(c call) { c.run(c.c) })
}
