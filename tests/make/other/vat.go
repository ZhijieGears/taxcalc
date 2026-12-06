package other

import (
	"fmt"
	"math/big"
)

type rateRule struct {
	period
	rate string
}

var vatRules = map[string]map[string][]rateRule{
	"CN": {
		// 财税〔2018〕32号 第一条: 17% → 16%, 11% → 10% from 2018-05-01; 财政部 税务总局 海关总署公告2019年第39号 第一条: 16% → 13%,
		// 10% → 9% from 2019-04-01; 中华人民共和国增值税法 第十条 (in force 2026-01-01): 13%, 9%, 6%, 0.
		"general": {{period{"2018-05-01", "2019-04-01"}, "16"}, {period{"2019-04-01", "2026-01-01"}, "13"}, {period{"2026-01-01", ""}, "13"}},
		"low":     {{period{"2018-05-01", "2019-04-01"}, "10"}, {period{"2019-04-01", "2026-01-01"}, "9"}, {period{"2026-01-01", ""}, "9"}},
		// 财税〔2016〕36号 附件1 第十五条 (6%, 零税率) and 第十六条 (征收率 3%), from 2016-05-01; 中华人民共和国增值税法 第十条, 第十一条.
		"services":    {{period{"2016-05-01", "2026-01-01"}, "6"}, {period{"2026-01-01", ""}, "6"}},
		"zero":        {{period{"2016-05-01", "2026-01-01"}, "0"}, {period{"2026-01-01", ""}, "0"}},
		"small_scale": {{period{"2016-05-01", "2026-01-01"}, "3"}, {period{"2026-01-01", ""}, "3"}},
		// 财政部 税务总局公告2023年第19号 第一条: 3% 征收率 reduced to 1% to 2027-12-31; scope of the rules package: from 2024-01-01.
		"small_scale_reduced": {{period{"2024-01-01", "2028-01-01"}, "1"}},
	},
	"ES": {
		// Real Decreto-ley 20/2012 artículo 23 (Ley 37/1992 artículos 90 y 91), from 2012-09-01: 21%, 10%, 4%.
		"general":       {{period{"2012-09-01", ""}, "21"}},
		"reduced":       {{period{"2012-09-01", ""}, "10"}},
		"super_reduced": {{period{"2012-09-01", ""}, "4"}},
	},
}

func findRate(rules []rateRule, date string) (string, bool) {
	for _, r := range rules {
		if r.has(date) {
			return r.rate, true
		}
	}
	return "", false
}

var vatLimit = rat("999999999999.99")

func calcVat(params, item map[string]any) map[string]any {
	country, _ := params["country"].(string)
	rounding := "document"
	if r, ok := params["rounding"].(string); ok {
		rounding = r
	}
	cats := vatRules[country]
	var ps []problem
	date, _ := str(item, "date")
	if !validDate(date) {
		ps = append(ps, problem{"date", "date"})
	}
	includes, _ := item["includes_tax"].(bool)
	rawLines, _ := item["lines"].([]any)
	type line struct{ cat, amount string }
	var lines []line
	sum := new(big.Rat)
	sumOK := true
	for i, rl := range rawLines {
		m, _ := rl.(map[string]any)
		cat, _ := str(m, "category")
		amt, _ := str(m, "amount")
		if !nameRe.MatchString(cat) || cats[cat] == nil {
			ps = append(ps, problem{fmt.Sprintf("lines[%d].category", i), "category"})
		}
		if !validAmount(amt, false) {
			ps = append(ps, problem{fmt.Sprintf("lines[%d].amount", i), "amount"})
			sumOK = false
		} else {
			sum.Add(sum, rat(amt))
		}
		lines = append(lines, line{cat, amt})
	}
	if sumOK && sum.Cmp(vatLimit) > 0 {
		ps = append(ps, problem{"lines", "amount"})
	}
	invalid := func() map[string]any {
		return map[string]any{
			"valid": false, "problems": problemList(ps), "rounding": rounding, "lines": []any{},
			"by_rate": []any{}, "net": "", "tax": "", "gross": "",
		}
	}
	if len(ps) > 0 {
		return invalid()
	}
	rates := make([]string, len(lines))
	for i, l := range lines {
		r, ok := findRate(cats[l.cat], date)
		if !ok {
			ps = append(ps, problem{"date", "range"})
			return invalid()
		}
		rates[i] = r
	}
	// 财税〔2016〕36号 附件1 第二十二条 (销项税额＝销售额×税率), 第二十三条 (销售额＝含税销售额÷（1+税率）) and 第三十五条 (简易计税);
	// Ley 37/1992 artículo 90 (cuota = base imponible × tipo).
	taxOf := func(amount *big.Rat, rate string) *big.Rat {
		r := rat(rate)
		if includes {
			return cents(new(big.Rat).Quo(mul(amount, r), add(big.NewRat(100, 1), r)))
		}
		return cents(mul(amount, pct(r)))
	}
	type total struct{ net, tax, gross *big.Rat }
	var order []string
	byRate := map[string]*total{}
	outLines := []any{}
	for i, l := range lines {
		r := rates[i]
		if byRate[r] == nil {
			byRate[r] = &total{new(big.Rat), new(big.Rat), new(big.Rat)}
			order = append(order, r)
		}
		a := rat(l.amount)
		if rounding == "line" {
			t := taxOf(a, r)
			net, gross := a, add(a, t)
			if includes {
				net, gross = sub(a, t), a
			}
			byRate[r].net.Add(byRate[r].net, net)
			byRate[r].tax.Add(byRate[r].tax, t)
			byRate[r].gross.Add(byRate[r].gross, gross)
			outLines = append(outLines, map[string]any{"rate": rateText(rat(r)), "net": money(net), "tax": money(t), "gross": money(gross)})
		} else {
			if includes {
				byRate[r].gross.Add(byRate[r].gross, a)
			} else {
				byRate[r].net.Add(byRate[r].net, a)
			}
			outLines = append(outLines, map[string]any{"rate": rateText(rat(r)), "net": "", "tax": "", "gross": ""})
		}
	}
	net, tax, gross := new(big.Rat), new(big.Rat), new(big.Rat)
	outRates := []any{}
	for _, r := range order {
		t := byRate[r]
		if rounding != "line" {
			if includes {
				t.tax = taxOf(t.gross, r)
				t.net = sub(t.gross, t.tax)
			} else {
				t.tax = taxOf(t.net, r)
				t.gross = add(t.net, t.tax)
			}
		}
		net.Add(net, t.net)
		tax.Add(tax, t.tax)
		gross.Add(gross, t.gross)
		outRates = append(outRates, map[string]any{"rate": rateText(rat(r)), "net": money(t.net), "tax": money(t.tax), "gross": money(t.gross)})
	}
	return map[string]any{
		"valid": true, "problems": []any{}, "rounding": rounding, "lines": outLines, "by_rate": outRates,
		"net": money(net), "tax": money(tax), "gross": money(gross),
	}
}
