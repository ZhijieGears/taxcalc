package compare

import (
	"encoding/json"

	"github.com/ZhijieGears/taxcalc/internal/casejson"
)

// VatAnswer is the VAT parts' Check (devkit v0.12.8 README, bench conventions) and compares what every candidate
// computes: validity, each line's rate and amounts, the totals by rate and of the document. The rules with their
// sources and the rules version are the Gear's own record and left out, as are the problems' codes (each candidate
// reports errors its own way).
func VatAnswer(got any, k map[string]any) bool {
	b, err := json.Marshal(got)
	if err != nil {
		return false
	}
	var g map[string]any
	if err := casejson.Decode(b, &g); err != nil {
		return false
	}
	project := func(m map[string]any) map[string]any {
		if m["valid"] != true {
			return map[string]any{"valid": false}
		}
		return map[string]any{"valid": true, "lines": m["lines"], "by_rate": m["by_rate"], "net": m["net"], "tax": m["tax"], "gross": m["gross"]}
	}
	return casejson.Equal(project(g), project(k))
}
