// Command vectors writes tests/sources/gobl-vat-es.json: Spanish VAT documents and what invopop/gobl v0.513.0
// computes for them, the differential check of the part 西班牙增值税计算 (launchpad docs/platform/gears.md section
// 2.4). Only what gobl v0.513.0 computes as taxcalc's contract does: amounts without the tax, rounded once per rate
// (gobl has no rounding of each line's tax), and the totals by rate. gobl's document totals round the sum of the
// unrounded taxes, where the contract sums the rates' rounded taxes; with prices that include the tax, gobl takes
// each line's base to four decimals and its gross per rate can differ from the sum of the prices by a cent. Run it
// from bench/.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"github.com/ZhijieGears/taxcalc/gen"

	"github.com/ZhijieGears/taxcalc/bench/adapt/gobl"
)

const file = "gobl-vat-es.json"

type vector struct {
	Item   map[string]any `json:"item"`
	Result map[string]any `json:"result"`
}

type vectors struct {
	Note    string   `json:"note"`
	Vectors []vector `json:"vectors"`
}

func main() {
	b, err := Make()
	if err == nil {
		err = os.WriteFile(filepath.Join("..", "tests", "sources", file), b, 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func Make() ([]byte, error) {
	r := rand.New(rand.NewPCG(1, 2))
	first := time.Date(2012, 9, 1, 0, 0, 0, 0, time.UTC)
	days := int(time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC).Sub(first).Hours() / 24)
	categories := []string{"general", "reduced", "super_reduced"}
	out := vectors{Note: "invopop/gobl v0.513.0 (regimes/es, rounding precise) on Spanish VAT documents without the tax, dated from 2012-09-01; taxcalc must give the same lines' rates and totals by rate."}
	for range 200 {
		lines := []any{}
		for range 1 + r.IntN(6) {
			cents := 1 + r.IntN(10_000_000)
			lines = append(lines, map[string]any{
				"category": categories[r.IntN(len(categories))],
				"amount":   fmt.Sprintf("%d.%02d", cents/100, cents%100),
			})
		}
		item := map[string]any{
			"date":         first.AddDate(0, 0, r.IntN(days+1)).Format(time.DateOnly),
			"includes_tax": false,
			"lines":        lines,
		}
		res, ok := gobl.Run(gobl.Prepare(map[string]any{"params": map[string]any{"country": "ES"}, "item": item})).(gen.VatResult)
		if !ok || !res.Valid {
			return nil, fmt.Errorf("gobl gives no result for %v", item)
		}
		b, err := json.Marshal(res)
		if err != nil {
			return nil, err
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, err
		}
		out.Vectors = append(out.Vectors, vector{Item: item, Result: map[string]any{"lines": m["lines"], "by_rate": m["by_rate"]}})
	}
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", " ")
	err := e.Encode(out)
	return b.Bytes(), err
}
