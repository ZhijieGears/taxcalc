// Command make writes the case files of tests/cases into the directory it is given, under cases/<name>
// (launchpad docs/platform/gears.md section 2.4).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/taxcalc/tests/make/casefile"
	"github.com/ZhijieGears/taxcalc/tests/make/iit"
	"github.com/ZhijieGears/taxcalc/tests/make/other"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: make <dir>")
		os.Exit(2)
	}
	files := append(iit.Files(), other.Files()...)
	//nolint:gosec // G703: the directory is the one the developer or TestGeneratedCasesAreCurrent gives
	if err := os.MkdirAll(filepath.Join(os.Args[1], "cases"), 0o750); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, f := range files {
		if err := write(filepath.Join(os.Args[1], "cases", f.Name), f); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

func write(path string, f casefile.File) error {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", " ")
	if err := e.Encode(f); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o600) //nolint:gosec // G703: a file under the directory main was given
}
