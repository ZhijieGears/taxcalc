package data

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"maps"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

// RuleColumns: a row per rule of a country in force for its period (the end day excluded), nationwide (region
// empty) or in one region (an ISO 3166-2 code, or a code the country's rules name). key is the rule and the region
// joined by "@" (the rule alone when nationwide), the one index; value is the rule as a JSON object; sources is a
// JSON array of the documents it was transcribed from, each {title, url}.
var RuleColumns = []string{"key", "rule", "region", "value", "sources"}

type source struct {
	file, url, marker, title string
}

// countryRules is a country's transcription (launchpad docs/platform/gears.md section 3.3): its documents and its
// rules, a line each:
// <rule> <region or -> <from> <to or -> <files, comma-separated> <value as JSON>. Every number in the value has to
// appear in the text of the files the line names, so a mistyped number fails the build.
type countryRules struct {
	sources []source
	rules   string
	covers  string
}

var countries = map[string]countryRules{"CN": cnRules, "ES": esRules}

// taxrules is split by country (launchpad docs/platform/gears.md section 3.3), each country transcribed from its
// laws, regulations and tax authority publications. Official documents of state organs are not protected by
// copyright (中华人民共和国著作权法 第五条; Ley de Propiedad Intelectual, Real Decreto Legislativo 1/1996, artículo 13).
// Updates is P1Y: Spain sets the contribution bases and rates by an Orden de cotización every year (Orden PJC/178/2025
// for 2025, Orden PJC/297/2026 for 2026). gearkit go/v0.5.0 takes one period per table, so the CN package carries it
// as well; China's laws and announcements follow no schedule, though its time-limited reliefs mostly end on 31
// December (公告2023年第30号 第三条: 执行至2027年12月31日).
var taxrules = build.Recipe{
	Updates: "P1Y",
	Sources: func(time.Time) map[string]string {
		out := map[string]string{}
		for _, c := range countries {
			for _, s := range c.sources {
				out[s.file] = s.url
			}
		}
		return out
	},
	Units: prefixed(datapack.CountryUnit, slices.Sorted(maps.Keys(countries))),
	Unit: func(unit string) build.Package {
		c := countries[strings.TrimPrefix(unit, datapack.CountryUnit)]
		files := make([]string, len(c.sources))
		for i, s := range c.sources {
			files[i] = s.file
		}
		return build.Package{License: "public domain", Files: files, Build: func(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
			rows, err := ruleRows(c, sources)
			return datapack.Meta{Columns: RuleColumns, Keys: map[string][]string{"key": {"key"}}, Covers: c.covers}, rows, err
		}}
	},
}

func prefixed(prefix string, list []string) []string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = prefix + s
	}
	return out
}

func ruleRows(c countryRules, root *os.Root) ([]datapack.Row, error) {
	texts := map[string]string{}
	cites := map[string]map[string]string{}
	for _, s := range c.sources {
		b, err := root.ReadFile(s.file)
		if err != nil {
			return nil, err
		}
		t, err := text(s.file, b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.file, err)
		}
		if !strings.Contains(t, squeeze(s.marker)) {
			return nil, fmt.Errorf("%s does not carry %q", s.file, s.marker)
		}
		texts[s.file] = t
		cites[s.file] = map[string]string{"title": s.title, "url": s.url}
	}
	var rows []datapack.Row
	for n, line := range strings.Split(c.rules, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		f := strings.SplitN(strings.TrimSpace(line), " ", 6)
		if len(f) != 6 {
			return nil, fmt.Errorf("rules line %d: %q is not <rule> <region> <from> <to> <files> <value>", n+1, line)
		}
		row, err := ruleRow(f, texts, cites)
		if err != nil {
			return nil, fmt.Errorf("rules line %d: %w", n+1, err)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func ruleRow(f []string, texts map[string]string, cites map[string]map[string]string) (datapack.Row, error) {
	rule, region, value := f[0], f[1], f[5]
	if region == "-" {
		region = ""
	}
	from, err := day(f[2], datapack.OpenFrom)
	if err != nil {
		return datapack.Row{}, err
	}
	to, err := day(f[3], datapack.OpenTo)
	if err != nil {
		return datapack.Row{}, err
	}
	var v any
	if err := json.Unmarshal([]byte(value), &v); err != nil {
		return datapack.Row{}, fmt.Errorf("value: %w", err)
	}
	if err := checkScale(v); err != nil {
		return datapack.Row{}, err
	}
	var used []map[string]string
	var all strings.Builder
	for _, file := range strings.Split(f[4], ",") {
		t, ok := texts[file]
		if !ok {
			return datapack.Row{}, fmt.Errorf("no source %s", file)
		}
		all.WriteString(t)
		used = append(used, cites[file])
	}
	for _, num := range numbers(v) {
		if !slices.ContainsFunc(spellings(num), func(s string) bool { return strings.Contains(all.String(), s) }) {
			return datapack.Row{}, fmt.Errorf("%s: %s is not in %s", rule, num, f[4])
		}
	}
	cited, err := json.Marshal(used)
	if err != nil {
		return datapack.Row{}, err
	}
	key := rule
	if region != "" {
		key += "@" + region
	}
	return datapack.Row{From: from, To: to, Values: map[string]string{
		"key": key, "rule": rule, "region": region, "value": value, "sources": string(cited),
	}}, nil
}

func day(s string, open int64) (int64, error) {
	if s == "-" {
		return open, nil
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return 0, err
	}
	return datapack.Day(t), nil
}

// checkScale checks the quick deductions of a progressive scale ({"brackets": [{over, rate, quick}]}) against its
// thresholds and rates: the quick deduction of a bracket is the one before it plus its threshold times the
// difference of the rates (速算扣除数, as the tables of 国家税务总局公告2018年第61号 give them).
func checkScale(v any) error {
	m, _ := v.(map[string]any)
	bs, ok := m["brackets"].([]any)
	if !ok {
		return nil
	}
	prevRate, prevQuick := new(big.Rat), new(big.Rat)
	for i, b := range bs {
		bm, _ := b.(map[string]any)
		over, rate := rat(bm["over"]), rat(bm["rate"])
		step := new(big.Rat).Mul(over, new(big.Rat).Sub(rate, prevRate))
		want := new(big.Rat).Add(prevQuick, step.Quo(step, big.NewRat(100, 1)))
		if q, has := bm["quick"]; has && rat(q).Cmp(want) != 0 {
			return fmt.Errorf("bracket %d: quick deduction %v, the thresholds and rates give %s", i+1, q, want.FloatString(2))
		}
		prevRate, prevQuick = rate, want
	}
	return nil
}

func rat(v any) *big.Rat {
	s, _ := v.(string)
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return new(big.Rat)
	}
	return r
}

func numbers(v any) []string {
	var out []string
	switch t := v.(type) {
	case string:
		if r, ok := new(big.Rat).SetString(t); ok && r.Sign() != 0 {
			out = append(out, t)
		}
	case []any:
		for _, e := range t {
			out = append(out, numbers(e)...)
		}
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(t)) {
			out = append(out, numbers(t[k])...)
		}
	}
	return out
}

// spellings gives the ways a source may write a number: with or without thousands separators (comma, full stop or
// space) and with a decimal point or a decimal comma, trailing zeros of the decimals added up to two; whole numbers
// also in Chinese numerals (四千, 三万六千) and in ten thousands (6万), as 国家税务总局公告2018年第61号 and
// 国家税务总局公告2020年第19号 write them; a share of 50 also as 减半 (halved), as 财政部 税务总局公告2023年第12号 writes it;
// a percentage also per ten thousand and per thousand in Chinese numerals (0.005 万分之零点五, 0.1 千分之一), as the
// 印花税税目税率表 of 《中华人民共和国印花税法》 writes rates.
func spellings(n string) []string {
	n = strings.TrimPrefix(n, "-")
	whole, frac, _ := strings.Cut(n, ".")
	var out []string
	if i, err := strconv.Atoi(whole); err == nil && frac == "" {
		out = append(out, chinese(i))
		if i == 50 {
			out = append(out, "减半")
		}
		if i%10000 == 0 {
			out = append(out, strconv.Itoa(i/10000)+"万")
		}
	}
	if r, ok := new(big.Rat).SetString(n); ok {
		for _, f := range []struct {
			prefix string
			times  int64
		}{{"万分之", 100}, {"千分之", 10}} {
			if c, ok := chineseDecimal(new(big.Rat).Mul(r, big.NewRat(f.times, 1))); ok {
				out = append(out, f.prefix+c)
			}
		}
	}
	fracs := []string{frac}
	if frac != "" && len(frac) < 2 {
		fracs = append(fracs, frac+"0")
	}
	for _, sep := range []string{"", ",", ".", " "} {
		w := group(whole, sep)
		for _, fr := range fracs {
			if fr == "" {
				out = append(out, w)
				continue
			}
			for _, dp := range []string{".", ","} {
				if dp != sep {
					out = append(out, w+dp+fr)
				}
			}
		}
	}
	return out
}

// chinese writes a whole number below 10^8 in Chinese numerals, as 《中华人民共和国个人所得税法》 第六条 does (六万元): 800 八百, 20 二十, 36000 三万六千,
// 10 十, 105 一百零五.
func chinese(n int) string {
	if n >= 100000000 || n <= 0 {
		return strconv.Itoa(n)
	}
	digits := []rune("零一二三四五六七八九")
	four := func(n int, leading bool) string {
		var b strings.Builder
		zero := false
		for i, unit := range []string{"千", "百", "十", ""} {
			d := n / []int{1000, 100, 10, 1}[i] % 10
			if d == 0 {
				zero = b.Len() > 0 || !leading
				continue
			}
			if zero {
				b.WriteRune(digits[0])
				zero = false
			}
			if d != 1 || unit != "十" || b.Len() > 0 || !leading {
				b.WriteRune(digits[d])
			}
			b.WriteString(unit)
		}
		return b.String()
	}
	if n < 10000 {
		return four(n, true)
	}
	s := four(n/10000, true) + "万"
	switch rest := n % 10000; {
	case rest == 0:
	case rest < 1000:
		s += "零" + strings.TrimPrefix(four(rest, false), "零")
	default:
		s += four(rest, false)
	}
	return s
}

// chineseDecimal writes a positive decimal in Chinese numerals, the decimals digit by digit after 点, as the
// 印花税税目税率表 of 《中华人民共和国印花税法》 writes them (万分之零点五, 万分之二点五).
func chineseDecimal(r *big.Rat) (string, bool) {
	scaled := new(big.Rat).Mul(r, big.NewRat(1_000_000, 1))
	if !scaled.IsInt() || r.Sign() <= 0 {
		return "", false
	}
	s := strings.TrimRight(r.FloatString(6), "0")
	s = strings.TrimSuffix(s, ".")
	whole, frac, _ := strings.Cut(s, ".")
	w, err := strconv.Atoi(whole)
	if err != nil || w >= 100000000 {
		return "", false
	}
	out := "零"
	if w > 0 {
		out = chinese(w)
	}
	if frac == "" {
		return out, true
	}
	digits := []rune("零一二三四五六七八九")
	out += "点"
	for _, d := range frac {
		out += string(digits[d-'0'])
	}
	return out, true
}

func group(whole, sep string) string {
	if sep == "" || len(whole) <= 3 {
		return whole
	}
	var b strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteString(sep)
		}
		b.WriteRune(r)
	}
	return b.String()
}

func text(file string, b []byte) (string, error) {
	switch {
	case strings.HasSuffix(file, ".docx"):
		z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			return "", err
		}
		f, err := z.Open("word/document.xml")
		if err != nil {
			return "", err
		}
		defer func() { _ = f.Close() }()
		x, err := io.ReadAll(f)
		if err != nil {
			return "", err
		}
		return squeeze(html.UnescapeString(stripTags(string(x)))), nil
	case strings.HasSuffix(file, ".html"):
		return squeeze(html.UnescapeString(stripTags(string(b)))), nil
	case strings.HasSuffix(file, ".pdf"):
		t, err := pdfText(b)
		return squeeze(t), err
	}
	return squeeze(string(b)), nil
}

func stripTags(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
			b.WriteByte(' ')
		case !in:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// squeeze drops the spaces and writes full-width digits and percent signs as ASCII, as 《黑龙江省人民政府关于调整地方教育附加征收标准的通知》
// writes them (２０１１年２月１日, ２％).
func squeeze(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return -1
		case r >= '０' && r <= '９':
			return r - '０' + '0'
		case r == '％':
			return '%'
		}
		return r
	}, s)
}
