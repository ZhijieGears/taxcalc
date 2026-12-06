package main

import (
	"github.com/ZhijieGears/taxcalc/bench/adapt/own"
	"github.com/ZhijieGears/taxcalc/bench/footprint/measure"
)

func main() { measure.Run("西班牙增值税计算", own.VatPrepare, own.VatRun) }
