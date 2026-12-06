package main

import (
	"github.com/ZhijieGears/taxcalc/bench/adapt/gobl"
	"github.com/ZhijieGears/taxcalc/bench/footprint/measure"
)

func main() { measure.Run("西班牙增值税计算", gobl.Prepare, gobl.Run) }
