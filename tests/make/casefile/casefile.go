// Package casefile is the shape of a case file in tests/cases.
package casefile

// File is one case file: Name is its file name in tests/cases, Echo the result fields that are not compared.
type File struct {
	Name      string           `json:"-"`
	Operation string           `json:"operation"`
	Note      string           `json:"note"`
	Echo      []string         `json:"echo"`
	Cases     []map[string]any `json:"cases"`
}
