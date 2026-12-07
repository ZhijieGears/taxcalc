package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/taxcalc"
	"github.com/ZhijieGears/taxcalc/data"
)

func main() {
	dir, err := installed()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	bench.Load(func(lazy bool) (bench.Units, error) {
		c := gearkit.LoadModes()["eager"]
		if lazy {
			c = gearkit.LoadModes()["lazy"]
		}
		_, units, err := taxcalc.New(dir, c)
		return units, err
	})
}

func installed() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "gears", "load", "taxcalc")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := datapack.Install(dir, taxcalc.Manifest); err != nil {
		return "", err
	}
	m, err := datapack.ParseManifest(taxcalc.Manifest)
	if err != nil {
		return "", err
	}
	for _, p := range m.Provided {
		csv := filepath.Join("..", "tests", "data", p.Name+".csv")
		if err := build.Run(taxcalc.Manifest, data.Recipes(), []string{"csv", p.Name, csv, dir}, io.Discard); err != nil {
			return "", fmt.Errorf("the table %s the project provides, from the sample rows %s: %w", p.Name, csv, err)
		}
	}
	return dir, nil
}
