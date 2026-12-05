package main

import (
	"github.com/ZhijieGears/devkit/go/bench"

	_ "github.com/ZhijieGears/taxcalc/gen"
)

func main() { bench.Footprint(func() []struct{} { return nil }, func(struct{}) {}) }
