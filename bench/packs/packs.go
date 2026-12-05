package packs

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/taxcalc"
	"github.com/ZhijieGears/taxcalc/data"
	"github.com/ZhijieGears/taxcalc/ops"
)

// Rules builds the taxrules-country-<CC> packages from the sources archived in data/taxrules/sources as the tests
// do (gearkit v0.4.2 datapack/build), maps them as the Gear does and reads each country's rules.
func Rules(root string) map[string]*ops.Rules {
	dir, err := os.MkdirTemp("", "packs")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	src := filepath.Join(root, "data", "taxrules", "sources")
	if err := build.Run(taxcalc.Manifest, data.Recipes(), []string{"build", "taxrules", src, dir}, io.Discard); err != nil {
		panic(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "taxrules-country-*.gpk"))
	if err != nil {
		panic(err)
	}
	out := map[string]*ops.Rules{}
	for _, f := range files {
		p, err := datapack.Open(dir, filepath.Base(f))
		if err != nil {
			panic(err)
		}
		r, err := ops.NewRules(p)
		if err != nil {
			panic(err)
		}
		name := strings.TrimSuffix(filepath.Base(f), ".gpk")
		out[strings.TrimPrefix(name, datapack.CountryPackage("taxrules", ""))] = r
	}
	return out
}
