package other

import (
	"math/big"

	"github.com/ZhijieGears/taxcalc/tests/make/casefile"
)

type regimeRule struct {
	period
	rate  string
	share string
	limit string
}

var regimeRules = map[string][]regimeRule{
	// 中华人民共和国企业所得税法 第四条 (25%) and 第二十八条 (高新技术企业 15%), in force 2008-01-01 (第六十条).
	"standard":  {{period{"2008-01-01", ""}, "25", "100", ""}},
	"high_tech": {{period{"2008-01-01", ""}, "15", "100", ""}},
	// 财政部 税务总局公告2023年第12号 第三条 (减按25%计算应纳税所得额，按20%的税率) and 第五条 (年度应纳税所得额不超过300万元).
	"small_low_profit": {{period{"2023-01-01", "2028-01-01"}, "20", "25", "3000000"}},
}

// 《中华人民共和国企业所得税法》 第五十四条: 分月或者分季预缴; the cumulative method is the contract's.
func calcCorporate(params, item map[string]any) map[string]any {
	var ps []problem
	date, _ := str(item, "date")
	if !validDate(date) {
		ps = append(ps, problem{"date", "date"})
	}
	regime, _ := str(item, "regime")
	if !nameRe.MatchString(regime) || regimeRules[regime] == nil {
		ps = append(ps, problem{"regime", "category"})
	}
	profit, _ := str(item, "profit")
	if !validAmount(profit, true) {
		ps = append(ps, problem{"profit", "amount"})
	}
	prepaid, hasPrepaid := str(item, "prepaid")
	if hasPrepaid && !validAmount(prepaid, false) {
		ps = append(ps, problem{"prepaid", "amount"})
	}
	invalid := func() map[string]any {
		return map[string]any{
			"valid": false, "problems": problemList(ps), "rate": "", "taxable_income": "",
			"cumulative_tax": "", "balance": "",
		}
	}
	if len(ps) > 0 {
		return invalid()
	}
	var rule *regimeRule
	for i, r := range regimeRules[regime] {
		if r.has(date) {
			rule = &regimeRules[regime][i]
		}
	}
	if rule == nil {
		ps = append(ps, problem{"date", "range"})
		return invalid()
	}
	p := rat(profit)
	if rule.limit != "" && p.Cmp(rat(rule.limit)) > 0 {
		ps = append(ps, problem{"profit", "limit"})
		return invalid()
	}
	taxable := mul(p, pct(rat(rule.share)))
	tax := new(big.Rat)
	if taxable.Sign() > 0 {
		tax = cents(mul(taxable, pct(rat(rule.rate))))
	}
	paid := new(big.Rat)
	if hasPrepaid {
		paid = rat(prepaid)
	}
	return map[string]any{
		"valid": true, "problems": []any{}, "rate": rateText(rat(rule.rate)), "taxable_income": exact(taxable),
		"cumulative_tax": money(tax), "balance": money(sub(tax, paid)),
	}
}

// 国家税务总局《支持小微企业和个体工商户发展税费优惠政策指引（1.0）》实例讲解 (2023).
const citGuide = "https://www.chinatax.gov.cn/chinatax/n810356/n3010387/c5211219/content.html"

// 国家税务总局 企业如何享受小型微利企业所得税优惠政策 (2023 年 2 季度的例子).
const citQ2 = "https://www.chinatax.gov.cn/chinatax/n810356/n3255681/c5209999/content.html"

// 国家税务总局贵港市税务局 举例说明：在预缴企业所得税时，小型微利企业如何享受所得税优惠政策.
const citGuigang = "https://guangxi.chinatax.gov.cn/guigang/gzdt_15328/xjgzdt_15330/202304/t20230407_386097.html"

// 关于《国家税务总局关于小型微利企业所得税优惠政策征管问题的公告》的解读 (国家税务总局公告2022年第5号), 例3.
const cit2022 = "https://www.chinatax.gov.cn/chinatax/n810341/n810760/c5173858/content.html"

func corporateFile() casefile.File {
	return casefile.File{
		Name:      "prepay-corporate-tax.json",
		Operation: "prepayCorporateTax",
		Note: "中国企业所得税按季（月）累计预缴：企业所得税法 第四条、第二十八条、第五十四条与小型微利企业（公告2023年第12号）。" +
			"期望值来自国家税务总局及其下属税务局的算例（source 为其网址），其余由独立的参照实现按法规计算（source 为 reference）。",
		Echo:  echo,
		Cases: build("prepayCorporateTax", corporateSpecs, calcCorporate),
	}
}

var corporateSpecs = []spec{
	{
		params: cn, item: `{"date":"2025-03-31","regime":"standard","profit":"1000000.00"}`,
		note: "中华人民共和国企业所得税法 第四条：税率 25%，第一季度",
	},
	{
		params: cn, item: `{"date":"2025-06-30","regime":"standard","profit":"2500000.00","prepaid":"250000.00"}`,
		note: "中华人民共和国企业所得税法 第五十四条：按季累计预缴，减去前几季已预缴的",
	},
	{
		params: cn, item: `{"date":"2025-09-30","regime":"standard","profit":"800000.00","prepaid":"625000.00"}`,
		note: "累计利润下降：应补为负（是否退由调用方定）",
	},
	{
		params: cn, item: `{"date":"2025-03-31","regime":"standard","profit":"-50000.00"}`,
		note: "累计亏损不产生税：应纳税所得额照算为 -50000.00，税额 0.00",
	},
	{
		params: cn, item: `{"date":"2025-12-31","regime":"high_tech","profit":"1234567.89"}`,
		note: "中华人民共和国企业所得税法 第二十八条：高新技术企业 15%",
	},
	{
		params: cn, item: `{"date":"2008-01-01","regime":"standard","profit":"0.03"}`,
		note: "中华人民共和国企业所得税法 自 2008-01-01 起施行（第六十条）的第一天：0.03 × 25% = 0.0075 舍入为 0.01",
	},
	{
		params: cn, item: `{"date":"2023-03-31","regime":"small_low_profit","profit":"1000000.00"}`,
		note: "财政部 税务总局公告2023年第12号 第三条：小型微利企业减按 25% 计入、按 20%（实际 5%）；2023 年第一季度当时依据公告2023年第6号，比例相同",
	},
	{
		params: cn, item: `{"date":"2027-12-31","regime":"small_low_profit","profit":"3000000.00","prepaid":"100000.00"}`,
		note: "公告2023年第12号 第五条：300 万元以内照用",
	},
	{
		params: cn, item: `{"date":"2025-03-31","regime":"small_low_profit","profit":"0.01"}`,
		note: "应纳税所得额 0.01 × 25% = 0.0025 精确保留，税额 0.0005 舍入为 0.00",
	},
	{
		params: cn, item: `{"date":"2025-06-30","regime":"small_low_profit","profit":"3000000.01"}`,
		note: "超过 300 万元不是小型微利企业（公告2023年第12号 第五条）",
	},
	{
		params: cn, item: `{"date":"2022-12-31","regime":"small_low_profit","profit":"100.00"}`,
		note: "2023 年以前的小型微利企业规则没有转录",
	},
	{
		params: cn, item: `{"date":"2025-02-30","regime":"nonprofit","profit":"1.00","prepaid":"-1.00"}`,
		note: "没有的类型、负的已预缴、写错的日期一起报出",
	},

	{
		params: cn, item: `{"date":"2023-03-31","regime":"small_low_profit","profit":"1900000.00"}`,
		note:   "政策指引的案例：A 企业 2023 年 1 季度应纳税所得额 190 万元，符合小型微利企业条件，190 × 25% × 20% = 9.5 万元",
		source: citGuide, want: map[string]any{"cumulative_tax": "95000.00", "balance": "95000.00"},
	},
	{
		params: cn, item: `{"date":"2023-06-30","regime":"small_low_profit","profit":"2000000.00","prepaid":"45000.00"}`,
		note:   "A 企业 2 季度累计应纳税所得额 200 万元，1 季度已预缴 4.5 万元，2 季度应纳 200 × 25% × 20% － 4.5 = 5.5 万元",
		source: citQ2, want: map[string]any{"cumulative_tax": "100000.00", "balance": "55000.00"},
	},
	{
		params: cn, item: `{"date":"2023-03-31","regime":"small_low_profit","profit":"900000.00"}`,
		note:   "贵港市税务局的例子：A 企业 2023 年 1 季度应纳税所得额 90 万元，90 × 25% × 20% = 4.5 万元",
		source: citGuigang, want: map[string]any{"taxable_income": "225000.00", "cumulative_tax": "45000.00"},
	},
	{
		params: cn, item: `{"date":"2022-03-31","regime":"standard","profit":"200000.00"}`,
		note:   "解读 例3：C 企业 2022 年第 1 季度不符合小型微利企业条件，累计应纳税所得额 20 万元，20 × 25% = 5 万元",
		source: cit2022, want: map[string]any{"rate": "25", "cumulative_tax": "50000.00", "balance": "50000.00"},
	},

	{
		params: cn, item: `{"date":"2007-12-31","regime":"standard","profit":"100.00"}`,
		note: "企业所得税法 施行前一天（之前的暂行条例没有转录）：range",
	},
	{
		params: cn, item: `{"date":"2023-01-01","regime":"small_low_profit","profit":"100.00"}`,
		note: "小型微利企业规则期间的第一天：100 × 25% = 25.00，× 20% = 5.00",
	},
	{
		params: cn, item: `{"date":"2028-01-01","regime":"small_low_profit","profit":"100.00"}`,
		note: "公告2023年第12号 第三条 到 2027-12-31 为止，次日：range",
	},
	{
		params: cn, item: `{"date":"2028-01-01","regime":"small_low_profit","profit":"3000000.01"}`,
		note: "没有规则时先报 range，不再看限额",
	},
	{
		params: cn, item: `{"date":"2025-06-30","regime":"high_tech","profit":"-0.01","prepaid":"30000.00"}`,
		note: "亏损：税额 0.00，已预缴 30000 全部为负的应补",
	},
	{
		params: cn, item: `{"date":"2025-12-31","regime":"high_tech","profit":"0.10"}`,
		note: "0.10 × 15% = 0.015，半分向远离零进为 0.02",
	},
	{
		params: cn, item: `{"date":"2025-12-31","regime":"standard","profit":"-999999999999.99"}`,
		note: "企业所得税的利润可以为负，最小的金额",
	},
	{
		params: cn, item: `{"date":"2025-12-31","regime":"small_low_profit","profit":"-100.00"}`,
		note: "小型微利企业亏损：应纳税所得额 -25.00，税额 0.00",
	},
	{
		params: cn, item: `{"date":"2025-12-31","regime":"standard","profit":"1.001","prepaid":"1234567890123.00"}`,
		note: "三位小数的利润与 13 位整数的已预缴都不是金额",
	},
	{
		params: cn, item: `{"date":"2025-12-31","regime":"small_low_profit","profit":"333.33","prepaid":"16.67"}`,
		note: "333.33 × 25% = 83.3325 精确保留，× 20% = 16.6665 舍入为 16.67，应补 0.00",
	},
}
