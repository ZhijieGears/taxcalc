package main

import (
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/taxcalc"
)

var version = "dev"

func main() {
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "taxcalc", Version: version, Manifest: taxcalc.Manifest, Open: taxcalc.Open,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
