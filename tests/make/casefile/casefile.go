package casefile

// File is one case file of launchpad docs/platform/gears.md section 2.4: Echo lists the fields not compared.
type File struct {
	Name      string           `json:"-"`
	Operation string           `json:"operation"`
	Note      string           `json:"note"`
	Echo      []string         `json:"echo"`
	Cases     []map[string]any `json:"cases"`
}
