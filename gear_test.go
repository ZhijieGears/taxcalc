package taxcalc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
	"go.yaml.in/yaml/v4"

	"github.com/ZhijieGears/taxcalc/data"
	"github.com/ZhijieGears/taxcalc/gen"
	"github.com/ZhijieGears/taxcalc/internal/buildcache"
	"github.com/ZhijieGears/taxcalc/internal/casejson"
)

// builtData holds the data packages built from the sources archived in data/<table>/sources, once per change of what
// the build reads (internal/buildcache); they are the ones gear.yaml lists (TestPackagesAreTheReleasedOnes), so the
// tests run on them before a new data version is released (launchpad docs/platform/gears.md section 3.3).
var builtData string

var dataInputs = []string{"data", "gear.yaml", "go.mod", "go.sum"}

var packages = []string{"taxrules"}

func TestMain(m *testing.M) {
	os.Exit(func() int {
		var err error
		builtData, err = buildcache.Dir(".", "data", dataInputs, func(dir string) error {
			for _, name := range packages {
				args := []string{"build", name, filepath.Join("data", name, "sources"), dir}
				if err := build.Run(Manifest, data.Recipes(), args, io.Discard); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			panic(err)
		}
		return m.Run()
	}())
}

func dataDir(*testing.T) string { return builtData }

func TestPackagesAreTheReleasedOnes(t *testing.T) {
	for _, name := range packages {
		if err := build.Run(Manifest, data.Recipes(), []string{"release", name, builtData}, io.Discard); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func serverWith(t *testing.T, dir string, c gearkit.Config) *httptest.Server {
	t.Helper()
	h, err := Open(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(gearkit.Mux(gearkit.Gear{Name: "taxcalc", Version: "test", Manifest: Manifest, Handler: h},
		false, slog.New(slog.NewJSONHandler(io.Discard, nil))))
	t.Cleanup(s.Close)
	return s
}

func paths(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	path := ""
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "  /") && strings.HasSuffix(line, ":") {
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
		} else if id, ok := strings.CutPrefix(strings.TrimSpace(line), "operationId: "); ok {
			out[id] = path
		}
	}
	return out
}

var batch = map[string]struct {
	field string
	item  []string
}{
	"withholdIncomeTax":      {"items", []string{"item"}},
	"assessIncomeTax":        {"items", []string{"item"}},
	"grossFromNet":           {"items", []string{"item"}},
	"calculateVat":           {"items", []string{"item"}},
	"calculateLevies":        {"items", []string{"item"}},
	"prepayCorporateTax":     {"items", []string{"item"}},
	"calculateContributions": {"items", []string{"item"}},
}

func item(c map[string]any, keys []string) any {
	if len(keys) == 1 && !strings.Contains(keys[0], ":") {
		return c[keys[0]]
	}
	m := map[string]any{}
	for _, k := range keys {
		from, to, ok := strings.Cut(k, ":")
		if !ok {
			to = from
		}
		m[to] = c[from]
	}
	return m
}

func TestItemTakesTheBatchFields(t *testing.T) {
	c := map[string]any{"a": 1.0, "a_text": "x", "b": true, "params": map[string]any{}}
	for _, k := range []struct {
		keys []string
		want any
	}{
		{[]string{"a"}, 1.0},
		{[]string{"a_text:a"}, map[string]any{"a": "x"}},
		{[]string{"a_text:a", "b"}, map[string]any{"a": "x", "b": true}},
	} {
		if got := item(c, k.keys); !reflect.DeepEqual(got, k.want) {
			t.Errorf("item(%v) = %v, want %v", k.keys, got, k.want)
		}
	}
}

func TestCaseFilesKeepNumberText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "op.json")
	if err := os.WriteFile(path, []byte(`{"operation": "op", "cases": [{"a": 1.10, "b": "1.10"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	f := readCases(t, path)
	if want := []map[string]any{{"a": json.Number("1.10"), "b": "1.10"}}; f.Operation != "op" || !reflect.DeepEqual(f.Cases, want) {
		t.Errorf("got %#v", f)
	}
}

type caseFile struct {
	Operation string           `json:"operation"`
	Echo      []string         `json:"echo"`
	Cases     []map[string]any `json:"cases"`
}

func readCases(t *testing.T, path string) caseFile {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f caseFile
	if err := casejson.Decode(raw, &f); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	for i, c := range f.Cases {
		f.Cases[i] = casejson.ForBuild(c)
	}
	return f
}

func post(url string, body any) (int, string, []byte, error) {
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		return 0, "", nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	out, err := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out, err
}

func TestManifestListsEveryOperation(t *testing.T) {
	if !strings.Contains(string(Manifest), "name: taxcalc\n") {
		t.Fatalf("manifest: %s", Manifest)
	}
	for op := range paths(t) {
		if !strings.Contains(string(Manifest), "  "+op+":") {
			t.Errorf("gear.yaml does not list %s", op)
		}
	}
}

func TestServes(t *testing.T) {
	dir := dataDir(t)
	if len(paths(t)) == 0 {
		if _, err := Open(dir, gearkit.Config{}); err == nil {
			t.Fatal("the Gear starts without any operation in its contract")
		}
		return
	}
	s := serverWith(t, dir, gearkit.Config{})
	resp, err := http.Get(s.URL + "/manifest")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if b, _ := io.ReadAll(resp.Body); !bytes.Equal(b, Manifest) {
		t.Errorf("manifest: %s", b)
	}
	code, _, body, err := post(s.URL+"/nope", map[string]any{})
	if err != nil || code != http.StatusNotFound || !strings.Contains(string(body), gearkit.CodeNotFound) {
		t.Errorf("unknown path: %d %s %v", code, body, err)
	}
}

func caseFiles(t *testing.T) (map[string]string, []string) {
	t.Helper()
	paths := paths(t)
	files, _ := filepath.Glob(filepath.Join("tests", "cases", "*.json"))
	if len(files) != len(paths) {
		t.Fatalf("%d case files for %d operations", len(files), len(paths))
	}
	return paths, files
}

// Every case runs with every unit loaded at start-up, the default (launchpad docs/platform/performance.md section 2).
func TestCasesOverHTTP(t *testing.T) {
	paths, files := caseFiles(t)
	if len(files) == 0 {
		return
	}
	s := serverWith(t, dataDir(t), gearkit.Config{})
	for _, path := range files {
		for _, p := range caseProblems(s, paths, readCases(t, path), limits(t, paths)) {
			t.Error(p)
		}
	}
}

// unitCase names, for every load unit New registers, one case that uses it: the file in tests/cases and the case's
// note (launchpad docs/platform/performance.md section 2: one case per unit).
var unitCase = map[string]struct{ file, note string }{
	"taxrules-country-CN": {"prepay-corporate-tax.json", "中华人民共和国企业所得税法 第四条：税率 25%，第一季度"},
	"taxrules-country-ES": {"calculate-contributions.json", "Orden PJC/297/2026 artículos 3、4、16、33：grupo 7、contrato indefinido，2000.00 在 base mínima 1424.40 与 base máxima 5101.20 之间，各项的 base 都是 2000.00"},
}

// In the lazy mode each unit loads on its first use, and several requests using it first at once are safe
// (launchpad docs/platform/performance.md section 2); gearcheck -race runs this under the race detector in CI.
func TestLazyUnitsLoadOnFirstUse(t *testing.T) {
	paths, _ := caseFiles(t)
	dir := dataDir(t)
	lazy := gearkit.LoadModes()["lazy"]
	_, units, err := New(dir, lazy)
	if len(paths) == 0 {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range units.Names() {
		if _, ok := unitCase[u]; !ok {
			t.Errorf("load unit %s has no case in unitCase", u)
		}
	}
	for u, c := range unitCase {
		if !slices.Contains(units.Names(), u) {
			t.Errorf("unitCase names %s, which is not a load unit", u)
			continue
		}
		f := readCases(t, filepath.Join("tests", "cases", c.file))
		f.Cases = slices.DeleteFunc(f.Cases, func(k map[string]any) bool { return k["note"] != c.note })
		if len(f.Cases) == 0 {
			t.Errorf("unit %s: no case noted %q in %s", u, c.note, c.file)
			continue
		}
		lim := limits(t, paths)
		t.Run(u, func(t *testing.T) {
			for _, p := range caseProblems(serverWith(t, dir, lazy), paths, f, lim) {
				t.Error(p)
			}
			s := serverWith(t, dir, lazy)
			var wg sync.WaitGroup
			problems := make([][]string, 8)
			for i := range problems {
				wg.Go(func() { problems[i] = caseProblems(s, paths, f, lim) })
			}
			wg.Wait()
			for _, p := range slices.Concat(problems...) {
				t.Error("concurrent first use: " + p)
			}
		})
	}
}

func limits(t *testing.T, paths map[string]string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for op, path := range paths {
		if in := batch[op]; in.field != "" {
			out[op] = maxItems(t, path, in.field)
		}
	}
	return out
}

func caseProblems(s *httptest.Server, paths map[string]string, f caseFile, limits map[string]int) []string {
	in, ok := batch[f.Operation]
	if !ok {
		return []string{fmt.Sprintf("no batch field for %s", f.Operation)}
	}
	if in.field == "" {
		var out []string
		for _, c := range f.Cases {
			code, _, body, err := post(s.URL+paths[f.Operation], c["request"])
			var got map[string]any
			if err != nil || code != http.StatusOK || casejson.Decode(body, &got) != nil {
				out = append(out, fmt.Sprintf("%s: status %d %s %v", f.Operation, code, body, err))
				continue
			}
			if !casejson.Matches(got, c, nil, f.Echo) {
				out = append(out, fmt.Sprintf("%s %v:\n got  %v\n want %v", f.Operation, c["note"], got, casejson.Expected(c, nil, f.Echo)))
			}
		}
		return out
	}
	batches := map[string][]map[string]any{}
	var order []string
	for _, c := range f.Cases {
		key, _ := json.Marshal(c["params"])
		if _, ok := batches[string(key)]; !ok {
			order = append(order, string(key))
		}
		batches[string(key)] = append(batches[string(key)], c)
	}
	var out []string
	for _, key := range order {
		for cases := range slices.Chunk(batches[key], limits[f.Operation]) {
			out = append(out, batchProblems(s, paths[f.Operation], f, key, in.field, in.item, cases)...)
		}
	}
	return out
}

func batchProblems(s *httptest.Server, path string, f caseFile, key, field string, keys []string, cases []map[string]any) []string {
	req := map[string]any{}
	if p, ok := cases[0]["params"].(map[string]any); ok {
		maps.Copy(req, p)
	}
	items := []any{}
	for _, c := range cases {
		items = append(items, item(c, keys))
	}
	req[field] = items
	code, _, body, err := post(s.URL+path, req)
	if err != nil || code != http.StatusOK {
		return []string{fmt.Sprintf("%s: status %d %s %v", f.Operation, code, body, err)}
	}
	var got struct{ Results []map[string]any }
	if err := casejson.Decode(body, &got); err != nil {
		return []string{fmt.Sprintf("%s: %v", f.Operation, err)}
	}
	if len(got.Results) != len(cases) {
		return []string{fmt.Sprintf("%s %s: %d results for %d cases", f.Operation, key, len(got.Results), len(cases))}
	}
	var out []string
	for i, c := range cases {
		if !casejson.Matches(got.Results[i], c, keys, f.Echo) {
			out = append(out, fmt.Sprintf("%s %v %v %v:\n got  %v\n want %v", f.Operation, c["note"], item(c, keys), c["params"], got.Results[i], casejson.Expected(c, keys, f.Echo)))
		}
	}
	return out
}

// Each case says where its expected values come from (launchpad docs/platform/gears.md section 2.4): source is an
// https URL of the outside source, or reference when the reference implementation in tests/make or the vectors
// in tests/sources gave them. Fields the implementation echoes are listed in the file's echo and not compared.
func TestCaseSources(t *testing.T) {
	_, files := caseFiles(t)
	_, errMake := os.Stat(filepath.Join("tests", "make"))
	_, errSources := os.Stat(filepath.Join("tests", "sources"))
	for _, path := range files {
		f := readCases(t, path)
		for i, c := range f.Cases {
			switch src, _ := c["source"].(string); {
			case strings.HasPrefix(src, "https://"):
			case src == "reference" && (errMake == nil || errSources == nil):
			case src == "reference":
				t.Errorf("%s case %d (%v): source reference, but there is no tests/make or tests/sources", path, i, c["note"])
			default:
				t.Errorf("%s case %d (%v): source %q is neither an https URL nor reference", path, i, c["note"], c["source"])
			}
		}
	}
}

// A generator in tests/make writes the case files it makes into the directory it is given, under the names they
// have in tests/; they must equal the committed ones. It never calls the implementation under test (launchpad
// docs/platform/gears.md section 2.4), which would write the implementation's output back as expected values.
func TestGeneratedCasesAreCurrent(t *testing.T) {
	if _, err := os.Stat(filepath.Join("tests", "make")); os.IsNotExist(err) {
		return
	}
	deps, err := exec.Command("go", "list", "-deps", "-test=false", "./tests/make").Output()
	if err != nil {
		t.Fatalf("go list ./tests/make: %v", err)
	}
	const module = "github.com/ZhijieGears/taxcalc"
	for _, d := range strings.Fields(string(deps)) {
		if d == module || (strings.HasPrefix(d, module+"/") && !strings.HasPrefix(d, module+"/tests/make") && d != module+"/internal/casejson") {
			t.Errorf("tests/make imports %s: generators do not call the implementation under test", d)
		}
	}
	out := t.TempDir()
	if b, err := exec.Command("go", "run", "./tests/make", out).CombinedOutput(); err != nil {
		t.Fatalf("go run ./tests/make: %v\n%s", err, b)
	}
	made := 0
	err = filepath.WalkDir(out, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(out, path)
		made++
		want, err := os.ReadFile(filepath.Join("tests", rel))
		got, _ := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("tests/%s differs from what tests/make writes (%v): run go run ./tests/make tests and commit", rel, err)
		}
		return nil
	})
	if err != nil || made == 0 {
		t.Errorf("tests/make wrote no files: %v", err)
	}
}

func maxItems(t *testing.T, path, field string) int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	at := func(v any, keys ...string) any {
		for _, k := range keys {
			m, _ := v.(map[string]any)
			v = m[k]
			if r, _ := v.(map[string]any); r != nil {
				if ref, ok := r["$ref"].(string); ok {
					v = doc
					for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
						m, _ := v.(map[string]any)
						v = m[part]
					}
				}
			}
		}
		return v
	}
	n, ok := at(doc, "paths", path, "post", "requestBody", "content", "application/json", "schema", "properties", field, "maxItems").(int)
	if !ok {
		return math.MaxInt
	}
	return n
}

var rejected = []struct {
	name, path string
	body       any
}{
	{"country without rules", "/income-tax/withholding", map[string]any{"country": "FR", "items": []any{}}},
	{"too many items", "/income-tax/annual", map[string]any{"country": "CN", "items": make([]map[string]any, 1001)}},
	{"item without its required field", "/income-tax/gross-from-net", map[string]any{"country": "CN", "items": []any{map[string]any{"date": "2026-01-01", "income_type": "wages"}}}},
	{"withholding item without income", "/income-tax/withholding", map[string]any{"country": "CN", "items": []any{map[string]any{"date": "2026-01-31", "income_type": "wages", "months": 1}}}},
	{"annual item without year", "/income-tax/annual", map[string]any{"country": "CN", "items": []any{map[string]any{"wages": "100000"}}}},
}

func TestRejectedRequests(t *testing.T) {
	server := sync.OnceValue(func() *httptest.Server { return serverWith(t, dataDir(t), gearkit.Config{}) })
	for _, c := range rejected {
		code, ct, body, err := post(server().URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if err != nil || code != http.StatusBadRequest || ct != "application/problem+json" || p["code"] != gearkit.CodeInvalidRequest || p["retryable"] != false {
			t.Errorf("%s: %d %s %s", c.name, code, ct, body)
		}
	}
}

// The vectors of tests/sources/gobl-vat-es.json are what invopop/gobl v0.513.0, the reference of the part
// 西班牙增值税计算, computes for Spanish VAT documents without the tax (bench/vectors writes them, and says why only
// those and only the lines' rates and the totals by rate); taxcalc must give the same.
func TestSpanishVatAgreesWithGobl(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("tests", "sources", "gobl-vat-es.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Vectors []struct {
			Item   map[string]any `json:"item"`
			Result map[string]any `json:"result"`
		} `json:"vectors"`
	}
	if err := casejson.Decode(raw, &f); err != nil {
		t.Fatal(err)
	}
	items := make([]any, len(f.Vectors))
	for i, v := range f.Vectors {
		items[i] = v.Item
	}
	s := serverWith(t, dataDir(t), gearkit.Config{})
	code, _, body, err := post(s.URL+"/vat", map[string]any{"country": "ES", "items": items})
	var got struct{ Results []map[string]any }
	if err != nil || code != http.StatusOK || casejson.Decode(body, &got) != nil || len(got.Results) != len(items) {
		t.Fatalf("status %d %v %.300s", code, err, body)
	}
	for i, v := range f.Vectors {
		r := got.Results[i]
		mine := map[string]any{"lines": r["lines"], "by_rate": r["by_rate"]}
		if r["valid"] != true || !casejson.Same(mine, v.Result) {
			t.Errorf("%v:\n got  %v\n gobl %v", v.Item, r, v.Result)
		}
	}
}

// A package of a source that publishes every Updates may lag behind it once that period has passed since its version
// (launchpad docs/platform/gears.md section 3.3); every answer says so next to rules_version, and an invalid item, which
// used no package, says false.
func TestAnswersSayWhenTheRulesMayBeStale(t *testing.T) {
	m, err := datapack.ParseManifest(Manifest)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(m.Data, func(d datapack.Published) bool { return d.Name == "taxrules-country-ES" })
	if i < 0 || m.Data[i].Updates != "P1Y" {
		t.Fatalf("gear.yaml: taxrules-country-ES with updates P1Y, got %+v", m.Data)
	}
	if cn := slices.IndexFunc(m.Data, func(d datapack.Published) bool { return d.Name == "taxrules-country-CN" }); cn < 0 || m.Data[cn].Updates != "" {
		t.Fatalf("gear.yaml: taxrules-country-CN without an update period (China publishes on no schedule), got %+v", m.Data)
	}
	retrieved, err := time.Parse("2006.01.02", m.Data[i].Version[:len("2006.01.02")])
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := New(dataDir(t), gearkit.Config{})
	if err != nil {
		t.Fatal(err)
	}
	items := []gen.VatItem{
		{Date: "2026-03-01", Lines: []gen.VatLine{{Category: "general", Amount: "100.00"}}},
		{Date: "2026-03-01", Lines: []gen.VatLine{{Category: "none", Amount: "100.00"}}},
	}
	for _, k := range []struct {
		on    time.Time
		stale bool
	}{{retrieved.AddDate(1, 0, -1), false}, {retrieved.AddDate(1, 0, 0), true}} {
		g.now = func() time.Time { return k.on }
		res, err := g.CalculateVat(context.Background(), &gen.VatRequest{Country: "ES", Items: items})
		if err != nil {
			t.Fatal(err)
		}
		valid, invalid := res.Results[0], res.Results[1]
		if !valid.Valid || valid.RulesVersion != m.Data[i].Version || valid.RulesStale != k.stale || invalid.Valid || invalid.RulesStale {
			t.Errorf("on %s: rules_stale %v (version %s) and %v for the invalid item, want %v and false",
				k.on.Format(time.DateOnly), valid.RulesStale, valid.RulesVersion, invalid.RulesStale, k.stale)
		}
	}
}
