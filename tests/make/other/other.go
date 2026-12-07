package other

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/ZhijieGears/taxcalc/tests/make/casefile"
)

func Files() []casefile.File {
	return []casefile.File{vatFile(), leviesFile(), corporateFile(), contributionsFile()}
}

type spec struct {
	params map[string]any
	item   string
	note   string
	source string
	want   map[string]any
}

func obj(s string) map[string]any {
	d := json.NewDecoder(bytes.NewReader([]byte(s)))
	d.UseNumber()
	var m map[string]any
	if err := d.Decode(&m); err != nil {
		panic(fmt.Sprintf("item %s: %v", s, err))
	}
	return m
}

func build(op string, specs []spec, calc func(params, item map[string]any) map[string]any) []map[string]any {
	var cases []map[string]any
	for _, s := range specs {
		item := obj(s.item)
		res := calc(s.params, item)
		source := "reference"
		if s.source != "" {
			source = s.source
			if len(s.want) == 0 {
				panic(op + ": external case without the values its source states: " + s.item)
			}
		}
		for k, v := range s.want {
			if !reflect.DeepEqual(norm(res[k]), norm(v)) {
				panic(fmt.Sprintf("%s: %s: source gives %s = %v, reference %v", op, s.item, k, v, res[k]))
			}
		}
		c := map[string]any{"params": s.params, "item": item, "note": s.note, "source": source}
		for k, v := range res {
			c[k] = v
		}
		cases = append(cases, c)
	}
	return cases
}

func norm(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		panic(err)
	}
	return out
}

var (
	cn     = map[string]any{"country": "CN"}
	es     = map[string]any{"country": "ES"}
	cnLine = map[string]any{"country": "CN", "rounding": "line"}
	esLine = map[string]any{"country": "ES", "rounding": "line"}
)

var echo = []string{"rules", "rules_version", "rules_stale"}
