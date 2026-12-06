package other

import (
	"encoding/json"
	"math/big"

	"github.com/ZhijieGears/taxcalc/tests/make/casefile"
)

type split struct{ employer, employee string }

type ssYear struct {
	period
	groupMin   [12]string
	dailyMin   string
	monthlyMax string
	dailyMax   string
	topeMin    string
	equity     split
	solidarity [3]split
}

var ssYears = []ssYear{
	// Orden PJC/178/2025: artículo 2 (tope máximo 4.909,50; tope mínimo 1.381,20), artículo 3 (bases por grupo), artículo 16
	// (equidad intergeneracional 0,67 + 0,13), artículo 17 (solidaridad 0,77 + 0,15, 0,83 + 0,17, 0,98 + 0,19).
	{
		period{"2025-01-01", "2026-01-01"},
		[12]string{"", "1929.00", "1599.60", "1391.70", "1381.20", "1381.20", "1381.20", "1381.20"},
		"46.04", "4909.50", "163.65", "1381.20",
		split{"0.67", "0.13"},
		[3]split{{"0.77", "0.15"}, {"0.83", "0.17"}, {"0.98", "0.19"}},
	},
	// Orden PJC/297/2026: artículo 2 (tope máximo 5.101,20; tope mínimo 1.424,40), artículo 3, artículo 16 (0,75 + 0,15),
	// artículo 17 (1,15: 0,96 + 0,19; 1,25: 1,04 + 0,21; 1,46: 1,22 + 0,24).
	{
		period{"2026-01-01", ""},
		[12]string{"", "1989.30", "1649.70", "1435.20", "1424.40", "1424.40", "1424.40", "1424.40"},
		"47.48", "5101.20", "170.04", "1424.40",
		split{"0.75", "0.15"},
		[3]split{{"0.96", "0.19"}, {"1.04", "0.21"}, {"1.22", "0.24"}},
	},
}

// Orden PJC/178/2025 and Orden PJC/297/2026, artículo 4.a (contingencias comunes 23,60 + 4,70) and artículo 33.2
// (desempleo indefinida 5,50 + 1,55, duración determinada 6,70 + 1,60; Fondo de Garantía Salarial 0,20; formación
// profesional 0,60 + 0,10); the rates are the same in both years.
var (
	ssCommon       = split{"23.6", "4.7"}
	ssUnemployment = map[string]split{"indefinite": {"5.5", "1.55"}, "temporary": {"6.7", "1.6"}}
	ssWage         = split{"0.2", "0"}
	ssTraining     = split{"0.6", "0.1"}
)

func intField(item map[string]any, key string) (int64, bool, bool) {
	v, ok := item[key]
	if !ok {
		return 0, false, true
	}
	n, isNum := v.(json.Number)
	if !isNum {
		return 0, true, false
	}
	i, err := n.Int64()
	return i, true, err == nil
}

func calcContributions(params, item map[string]any) map[string]any {
	var ps []problem
	date, _ := str(item, "date")
	if !validDate(date) {
		ps = append(ps, problem{"date", "date"})
	}
	if s, _ := str(item, "scheme"); s != "general" {
		ps = append(ps, problem{"scheme", "category"})
	}
	group, hasGroup, groupInt := intField(item, "group")
	groupOK := false
	switch {
	case !hasGroup:
		ps = append(ps, problem{"group", "missing"})
	case !groupInt || group < 1 || group > 11:
		ps = append(ps, problem{"group", "category"})
	default:
		groupOK = true
	}
	daily := groupOK && group >= 8
	days, hasDays, daysInt := intField(item, "days")
	switch {
	case groupOK && daily && !hasDays:
		ps = append(ps, problem{"days", "missing"})
	case groupOK && daily && (!daysInt || days < 1 || days > 31):
		ps = append(ps, problem{"days", "days"})
	case groupOK && !daily && hasDays:
		ps = append(ps, problem{"days", "unused"})
	}
	contract, hasContract := str(item, "contract")
	if !hasContract {
		ps = append(ps, problem{"contract", "missing"})
	} else if _, ok := ssUnemployment[contract]; !ok {
		ps = append(ps, problem{"contract", "category"})
	}
	rem, _ := str(item, "remuneration")
	if !validAmount(rem, false) {
		ps = append(ps, problem{"remuneration", "amount"})
	}
	wir, hasWir := str(item, "work_injury_rate")
	if !hasWir {
		ps = append(ps, problem{"work_injury_rate", "missing"})
	} else if !validRate(wir) {
		ps = append(ps, problem{"work_injury_rate", "amount"})
	}
	invalid := func() map[string]any {
		return map[string]any{"valid": false, "problems": problemList(ps), "lines": []any{}, "employer": "", "employee": ""}
	}
	if len(ps) > 0 {
		return invalid()
	}
	var y *ssYear
	for i := range ssYears {
		if ssYears[i].has(date) {
			y = &ssYears[i]
		}
	}
	if y == nil {
		ps = append(ps, problem{"date", "range"})
		return invalid()
	}
	r := rat(rem)
	// Orden PJC/297/2026 and Orden PJC/178/2025: artículo 1.1 tercera (bases mínima y máxima del grupo, artículo 3) and 1.2 (topes del artículo 2);
	// for groups 8 to 11 the daily bases of artículo 3 times days.
	var cMin, cMax, pMin, pMax *big.Rat
	if daily {
		d := big.NewRat(days, 1)
		cMin, cMax = mul(rat(y.dailyMin), d), mul(rat(y.dailyMax), d)
		pMin, pMax = cMin, cMax
	} else {
		cMin, cMax = rat(y.groupMin[group]), rat(y.monthlyMax)
		pMin, pMax = rat(y.topeMin), rat(y.monthlyMax)
	}
	common := minRat(maxRat(r, cMin), cMax)
	prof := minRat(maxRat(r, pMin), pMax)
	var lines []any
	er, ee := new(big.Rat), new(big.Rat)
	line := func(concept string, base *big.Rat, s split) {
		a, b := cents(mul(base, pct(rat(s.employer)))), cents(mul(base, pct(rat(s.employee))))
		er.Add(er, a)
		ee.Add(ee, b)
		lines = append(lines, map[string]any{
			"concept": concept, "base": money(base), "employer_rate": rateText(rat(s.employer)),
			"employee_rate": rateText(rat(s.employee)), "employer": money(a), "employee": money(b),
		})
	}
	line("common", common, ssCommon)
	line("intergenerational_equity", common, y.equity)
	line("work_injury", prof, split{wir, "0"})
	line("unemployment", prof, ssUnemployment[contract])
	line("wage_guarantee", prof, ssWage)
	line("training", prof, ssTraining)
	// Artículo 17.1 of both Órdenes: tranches from the maximum base to 110% and 150% of it; artículo 17.2: for daily groups the
	// daily maximum base times days.
	limits := []*big.Rat{cMax, cents(mul(cMax, big.NewRat(11, 10))), cents(mul(cMax, big.NewRat(15, 10)))}
	for i, lo := range limits {
		hi := r
		if i+1 < len(limits) {
			hi = minRat(r, limits[i+1])
		}
		if hi.Cmp(lo) > 0 {
			line("solidarity", sub(hi, lo), y.solidarity[i])
		}
	}
	return map[string]any{"valid": true, "problems": []any{}, "lines": lines, "employer": money(er), "employee": money(ee)}
}

func contributionsFile() casefile.File {
	return casefile.File{
		Name:      "calculate-contributions.json",
		Operation: "calculateContributions",
		Note: "西班牙 Régimen General 的月度社会保险缴费：Orden PJC/178/2025（2025 年）与 Orden PJC/297/2026（2026 年）的 bases、" +
			"topes 与 tipos，含 mecanismo de equidad intergeneracional 与 cotización adicional de solidaridad。没有找到可用的官方算例，" +
			"期望值全部由独立的参照实现按两份 Orden 计算（source 为 reference）。",
		Echo:  echo,
		Cases: build("calculateContributions", contributionSpecs, calcContributions),
	}
}

var contributionSpecs = []spec{
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":7,"remuneration":"2000.00","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "Orden PJC/297/2026 artículos 3、4、16、33：grupo 7、contrato indefinido，2000.00 在 base mínima 1424.40 与 base máxima 5101.20 之间，各项的 base 都是 2000.00",
	},
	{
		params: es, item: `{"date":"2026-03-31","scheme":"general","group":1,"remuneration":"1500.00","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "Orden PJC/297/2026：低于 grupo 1 的 base mínima 1989.30，contingencias comunes 与 equidad intergeneracional 按 1989.30；contingencias profesionales 的 base 只受 artículo 2.2 的 tope mínimo 1424.40 限制，仍是 1500.00",
	},
	{
		params: es, item: `{"date":"2026-06-30","scheme":"general","group":3,"remuneration":"1800.55","contract":"temporary","work_injury_rate":"3.7"}`,
		note: "Orden PJC/297/2026 artículo 33.2：contrato de duración determinada，desempleo 6.70 + 1.60",
	},
	{
		params: es, item: `{"date":"2026-12-31","scheme":"general","group":1,"remuneration":"9000.00","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "Orden PJC/297/2026 artículo 17：超过 base máxima 5101.20，solidaridad 三段：510.12（至 5611.32）、2040.48（至 7651.80）、1348.20",
	},
	{
		params: es, item: `{"date":"2026-12-31","scheme":"general","group":1,"remuneration":"5500.00","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "Orden PJC/297/2026 artículo 17：只有第一段 solidaridad，5500.00 − 5101.20 = 398.80",
	},
	{
		params: es, item: `{"date":"2026-04-30","scheme":"general","group":9,"remuneration":"1600.00","contract":"indefinite","work_injury_rate":"6.7","days":30}`,
		note: "Orden PJC/297/2026 artículo 3：grupo 9 按日 base，30 天的 base mínima 47.48 × 30 = 1424.40，1600.00 在范围内",
	},
	{
		params: es, item: `{"date":"2026-05-31","scheme":"general","group":11,"remuneration":"500.00","contract":"temporary","work_injury_rate":"1.5","days":15}`,
		note: "Orden PJC/297/2026：grupo 11 按日 base，15 天，低于 base mínima 47.48 × 15 = 712.20，各项按 712.20",
	},
	{
		params: es, item: `{"date":"2025-01-01","scheme":"general","group":2,"remuneration":"2500.00","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "Orden PJC/178/2025 的第一天：grupo 2，equidad intergeneracional 0.67 + 0.13",
	},
	{
		params: es, item: `{"date":"2025-12-31","scheme":"general","group":1,"remuneration":"8000.00","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "Orden PJC/178/2025 的最后一天：base máxima 4909.50，solidaridad 0.92 / 1 / 1.17 三段：490.95、1963.80、635.75",
	},
	{
		params: es, item: `{"date":"2025-07-31","scheme":"general","group":10,"remuneration":"6000.00","contract":"temporary","work_injury_rate":"3.6","days":31}`,
		note: "Orden PJC/178/2025：grupo 10 按日 base，31 天的 base máxima 163.65 × 31 = 5073.15；solidaridad 按 artículo 17.2 自 5073.15 起，段界 110% = 5580.465、150% = 7609.725 舍入到分为 5580.47 与 7609.73（段界按 Ley General de la Seguridad Social artículo 19 bis 的 10%、50% 随按日的最高基数伸缩，舍入到分）",
	},
	{
		params: es, item: `{"date":"2024-12-31","scheme":"general","group":1,"remuneration":"2000.00","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "2025 年以前的 Orden de cotización 没有转录：range",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","remuneration":"2000.00"}`,
		note: "缺 group、contract 与 work_injury_rate：missing",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":8,"remuneration":"2000.00","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "grupo 8 按日 base，没给 days：missing",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":2,"days":30,"remuneration":"2000.00","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "grupo 2 按月 base，给了 days 不忽略：unused",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"autonomos","group":12,"remuneration":"2000.00","contract":"seasonal","work_injury_rate":"101"}`,
		note: "没有的 scheme、group、contract，work_injury_rate 超过 100",
	},

	{
		params: es, item: `{"date":"2026-01-01","scheme":"general","group":1,"remuneration":"5101.20","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "Orden PJC/297/2026 的第一天，正好等于 base máxima 5101.20：没有 solidaridad",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":1,"remuneration":"5101.21","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "超过 base máxima 0.01：solidaridad 第一段 base 0.01，0.01 × 0.96% 与 × 0.19% 都舍入为 0.00",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":1,"remuneration":"5611.32","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "正好到第一段的上界 5611.32（artículo 17.1.a）：只有第一段，base 510.12",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":1,"remuneration":"5611.33","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "第二段的第一分（artículo 17.1.b 自 5611.33 起）：第二段 base 0.01",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":1,"remuneration":"7651.80","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "正好到第二段的上界 7651.80：两段，510.12 与 2040.48",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":1,"remuneration":"7651.81","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "超过 7651.80 的第一分进入第三段（artículo 17.1.c）",
	},
	{
		params: es, item: `{"date":"2025-06-30","scheme":"general","group":1,"remuneration":"4909.51","contract":"temporary","work_injury_rate":"2"}`,
		note: "Orden PJC/178/2025：超过 base máxima 4909.50 的第一分",
	},
	{
		params: es, item: `{"date":"2025-06-30","scheme":"general","group":7,"remuneration":"1000.00","contract":"indefinite","work_injury_rate":"0.9"}`,
		note: "Orden PJC/178/2025：低于 grupo 7 的 base mínima与 tope mínimo 1381.20，各项按 1381.20",
	},
	{
		params: es, item: `{"date":"2026-02-28","scheme":"general","group":8,"remuneration":"9000.00","contract":"indefinite","work_injury_rate":"1.5","days":28}`,
		note: "grupo 8，28 天：base máxima 170.04 × 28 = 4761.12；段界 110% = 5237.232 与 150% = 7141.68，前者舍入为 5237.23（段界按 Ley General de la Seguridad Social artículo 19 bis 的 10%、50% 随按日的最高基数伸缩，舍入到分）",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":9,"remuneration":"0.00","contract":"temporary","work_injury_rate":"1.5","days":1}`,
		note: "1 天、没有报酬：各项按一天的 base mínima 47.48",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":0,"days":0,"remuneration":"-1.00","contract":"indefinite","work_injury_rate":"1.12345"}`,
		note: "group 0 不是组；group 不对时不再判断 days；负的报酬；work_injury_rate 小数位过多",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":10,"days":32,"remuneration":"2000.00","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "一个月最多 31 天：days 不是 1–31 的天数：days",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":8,"days":0,"remuneration":"2000.00","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "grupo 8 是第一个按日 base 的组：days 0 不是 1–31 的天数：days",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":7,"remuneration":"2000.00","contract":"indefinite","work_injury_rate":"0"}`,
		note: "work_injury_rate 0 是允许的最小值：AT y EP 为 0",
	},
	{
		params: es, item: `{"date":"2026-01-31","scheme":"general","group":7,"remuneration":"2000.00","contract":"indefinite","work_injury_rate":"100"}`,
		note: "work_injury_rate 100 是允许的最大值：AT y EP 等于 base",
	},
	{
		params: es, item: `{"date":"2026-13-31","scheme":"general","group":1,"remuneration":"2000.00","contract":"indefinite","work_injury_rate":"1.5"}`,
		note: "写错的日期",
	},
}
