package data

import (
	"slices"
	"strings"
	"testing"
)

func TestChineseNumerals(t *testing.T) {
	for n, want := range map[int]string{800: "八百", 20: "二十", 10: "十", 4000: "四千", 36000: "三万六千", 60000: "六万", 105: "一百零五", 10500: "一万零五百", 144000: "十四万四千"} {
		if got := chinese(n); got != want {
			t.Errorf("chinese(%d) = %s, want %s", n, got, want)
		}
	}
}

func TestSpellings(t *testing.T) {
	got := spellings("12450.5")
	for _, want := range []string{"12450.5", "12450,50", "12.450,50", "12,450.50"} {
		if !slices.Contains(got, want) {
			t.Errorf("spellings(12450.5) lacks %s: %v", want, got)
		}
	}
	for n, want := range map[string]string{"0.005": "万分之零点五", "0.03": "万分之三", "0.025": "万分之二点五", "0.1": "千分之一"} {
		if !slices.Contains(spellings(n), want) {
			t.Errorf("spellings(%s) lacks %s: %v", n, want, spellings(n))
		}
	}
	if !slices.Contains(spellings("50"), "减半") {
		t.Errorf("spellings(50) lacks 减半: %v", spellings("50"))
	}
}

func TestSqueezeDropsEveryKindOfSpace(t *testing.T) {
	if got := squeeze("第四条\u2002城市\u00a0维护\u3000建设 税\n２０１１年２％"); got != "第四条城市维护建设税2011年2%" {
		t.Errorf("squeeze = %q", got)
	}
}

func TestMistypedNumberFailsTheBuild(t *testing.T) {
	texts := map[string]string{"a.html": squeeze("税率表：不超过36000元的 3 0；超过36000元 10 2520")}
	cites := map[string]map[string]string{"a.html": {"title": "a", "url": "https://example.org"}}
	line := func(v string) []string { return []string{"r", "-", "2019-01-01", "-", "a.html", v} }
	if _, err := ruleRow(line(`{"brackets":[{"over":"0","rate":"3","quick":"0"},{"over":"36000","rate":"10","quick":"2520"}]}`), texts, cites); err != nil {
		t.Fatal(err)
	}
	if _, err := ruleRow(line(`{"amount":"36500"}`), texts, cites); err == nil || !strings.Contains(err.Error(), "36500") {
		t.Errorf("a threshold the source does not carry: %v", err)
	}
	if _, err := ruleRow(line(`{"brackets":[{"over":"0","rate":"3","quick":"0"},{"over":"36000","rate":"10","quick":"2250"}]}`), texts, cites); err == nil {
		t.Error("a quick deduction the scale does not give was accepted")
	}
}
