package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/taxcalc/bench/compare"
)

func main() {
	bench.Footprint(func() []map[string]any {
		b, err := os.ReadFile(filepath.Join("..", "tests", "cases", "calculate-vat.json"))
		if err != nil {
			panic(err)
		}
		var cases struct {
			Cases []map[string]any `json:"cases"`
		}
		if err := json.Unmarshal(b, &cases); err != nil {
			panic(err)
		}
		var out []map[string]any
		for _, c := range cases.Cases {
			if p, _ := c["params"].(map[string]any); p["country"] == "ES" {
				out = append(out, c)
			}
		}
		return out
	}, func(c map[string]any) { compare.GoblVat(c) })
}
