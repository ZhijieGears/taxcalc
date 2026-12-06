package other

import (
	"fmt"
	"math/big"

	"github.com/ZhijieGears/taxcalc/tests/make/casefile"
)

type levyRule struct {
	period
	region string
	rate   string
	share  string
}

var levyRules = map[string][]levyRule{
	// 中华人民共和国城市维护建设税法 第四条 (in force 2021-09-01, 第十一条): 7%, 5%, 1%.
	"urban_maintenance_city":        {{period{"2021-09-01", ""}, "", "7", "1"}},
	"urban_maintenance_county_town": {{period{"2021-09-01", ""}, "", "5", "1"}},
	"urban_maintenance_other":       {{period{"2021-09-01", ""}, "", "1", "1"}},
	// 国务院令第448号 第一条 (征收教育费附加的暂行规定 第三条): 3%, from 2005-10-01.
	"education": {{period{"2005-10-01", ""}, "", "3", "1"}},
	// 苏政发〔2011〕3号 第一条（二）and 第四条; 黑政发〔2011〕13号; 湘财综〔2011〕5号 第一条; 粤府办〔2011〕10号 第六条: 2%.
	"local_education": {
		{period{"2011-02-01", ""}, "CN-JS", "2", "1"},
		{period{"2011-02-01", ""}, "CN-HL", "2", "1"},
		{period{"2011-02-01", ""}, "CN-HN", "2", "1"},
		{period{"2011-01-01", ""}, "CN-GD", "2", "1"},
	},
	// 中华人民共和国印花税法 印花税税目税率表, in force 2022-07-01 (第二十条); rates as percentages.
	"stamp_loan":               {{period{"2022-07-01", ""}, "", "0.005", "1"}},
	"stamp_financing_lease":    {{period{"2022-07-01", ""}, "", "0.005", "1"}},
	"stamp_sale":               {{period{"2022-07-01", ""}, "", "0.03", "1"}},
	"stamp_contracting":        {{period{"2022-07-01", ""}, "", "0.03", "1"}},
	"stamp_construction":       {{period{"2022-07-01", ""}, "", "0.03", "1"}},
	"stamp_transport":          {{period{"2022-07-01", ""}, "", "0.03", "1"}},
	"stamp_technology":         {{period{"2022-07-01", ""}, "", "0.03", "1"}},
	"stamp_lease":              {{period{"2022-07-01", ""}, "", "0.1", "1"}},
	"stamp_custody":            {{period{"2022-07-01", ""}, "", "0.1", "1"}},
	"stamp_warehousing":        {{period{"2022-07-01", ""}, "", "0.1", "1"}},
	"stamp_property_insurance": {{period{"2022-07-01", ""}, "", "0.1", "1"}},
	"stamp_land_use_transfer":  {{period{"2022-07-01", ""}, "", "0.05", "1"}},
	"stamp_property_transfer":  {{period{"2022-07-01", ""}, "", "0.05", "1"}},
	"stamp_equity_transfer":    {{period{"2022-07-01", ""}, "", "0.05", "1"}},
	"stamp_ip_transfer":        {{period{"2022-07-01", ""}, "", "0.03", "1"}},
	"stamp_business_books":     {{period{"2022-07-01", ""}, "", "0.025", "1"}},
	// 财政部 税务总局公告2023年第39号: 证券交易印花税 halved from 2023-08-28 for every payer.
	"stamp_securities": {{period{"2022-07-01", "2023-08-28"}, "", "0.1", "1"}, {period{"2023-08-28", ""}, "", "0.1", "0.5"}},
}

type reliefRule struct {
	period
	share  string
	except map[string]bool
}

var reliefRules = map[string]reliefRule{
	// 财政部 税务总局公告2023年第12号 第二条: halving from 2023-01-01 to 2027-12-31, 印花税 except 证券交易印花税.
	"small_business": {period{"2023-01-01", "2028-01-01"}, "0.5", map[string]bool{"stamp_securities": true}},
}

func regional(levy string) bool { return levy == "local_education" }

func calcLevy(params, item map[string]any) map[string]any {
	var ps []problem
	date, _ := str(item, "date")
	if !validDate(date) {
		ps = append(ps, problem{"date", "date"})
	}
	levy, _ := str(item, "levy")
	known := nameRe.MatchString(levy) && levyRules[levy] != nil
	if !known {
		ps = append(ps, problem{"levy", "category"})
	}
	base, _ := str(item, "base")
	if !validAmount(base, false) {
		ps = append(ps, problem{"base", "amount"})
	}
	region, hasRegion := str(item, "region")
	if known && regional(levy) {
		if !hasRegion {
			ps = append(ps, problem{"region", "missing"})
		} else {
			found := false
			for _, r := range levyRules[levy] {
				if r.region == region {
					found = true
				}
			}
			if !found {
				ps = append(ps, problem{"region", "category"})
			}
		}
	}
	var reliefs []string
	if rs, ok := item["reliefs"].([]any); ok {
		seen := map[string]bool{}
		for i, x := range rs {
			name, _ := x.(string)
			f := fmt.Sprintf("reliefs[%d]", i)
			rr, ok := reliefRules[name]
			switch {
			case !ok || seen[name]:
				ps = append(ps, problem{f, "relief"})
			case known && rr.except[levy]:
				ps = append(ps, problem{f, "relief"})
			}
			seen[name] = true
			reliefs = append(reliefs, name)
		}
	}
	invalid := func() map[string]any {
		return map[string]any{"valid": false, "problems": problemList(ps), "rate": "", "amount": ""}
	}
	if len(ps) > 0 {
		return invalid()
	}
	var rule *levyRule
	for i, r := range levyRules[levy] {
		if r.has(date) && (!regional(levy) || r.region == region) {
			rule = &levyRules[levy][i]
		}
	}
	if rule == nil {
		ps = append(ps, problem{"date", "range"})
	}
	shares := []*big.Rat{}
	for i, name := range reliefs {
		rr := reliefRules[name]
		if !rr.has(date) {
			ps = append(ps, problem{fmt.Sprintf("reliefs[%d]", i), "range"})
			continue
		}
		shares = append(shares, rat(rr.share))
	}
	if len(ps) > 0 {
		return invalid()
	}
	amount := mul(rat(base), pct(rat(rule.rate)), rat(rule.share))
	for _, s := range shares {
		amount = mul(amount, sub(big.NewRat(1, 1), s))
	}
	return map[string]any{"valid": true, "problems": []any{}, "rate": rateText(rat(rule.rate)), "amount": money(cents(amount))}
}

// 国家税务总局关于城市维护建设税征收管理有关事项的公告 的解读 (gov.cn), 例1 to 例4.
const umtExamples = "https://www.gov.cn/zhengce/2021-09/02/content_5634938.htm"

// 关于《国家税务总局关于实施〈中华人民共和国印花税法〉等有关事项的公告》的解读 (国家税务总局政策法规库), 举例说明1 to 3.
const stampExamples = "https://fgk.chinatax.gov.cn/zcfgk/c100015/c5200988/content.html"

func leviesFile() casefile.File {
	return casefile.File{
		Name:      "calculate-levies.json",
		Operation: "calculateLevies",
		Note: "中国城市维护建设税（城市维护建设税法）、教育费附加（国务院令第448号）、地方教育附加（江苏、黑龙江、湖南、广东的文件）、" +
			"印花税（印花税法 印花税税目税率表、公告2023年第39号）与小微企业减半（公告2023年第12号）。期望值来自国家税务总局解读中的算例" +
			"（source 为其网址），其余由独立的参照实现按法规计算（source 为 reference）。",
		Echo:  echo,
		Cases: build("calculateLevies", levySpecs, calcLevy),
	}
}

var levySpecs = []spec{
	{
		params: cn, item: `{"date":"2025-06-30","levy":"urban_maintenance_city","base":"13000.00"}`,
		note: "中华人民共和国城市维护建设税法 第四条：纳税人所在地在市区 7%",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"urban_maintenance_county_town","base":"13000.00"}`,
		note: "中华人民共和国城市维护建设税法 第四条：在县城、镇 5%",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"urban_maintenance_other","base":"13000.00"}`,
		note: "中华人民共和国城市维护建设税法 第四条：不在市区、县城或者镇 1%",
	},
	{
		params: cn, item: `{"date":"2021-09-01","levy":"urban_maintenance_city","base":"0.07"}`,
		note: "中华人民共和国城市维护建设税法 施行的第一天 2021-09-01：0.07 × 7% = 0.0049 舍入为 0.00",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"education","base":"0.15"}`,
		note: "舍入到分：0.15 × 3% = 0.0045 舍入为 0.00（不到半分）",
	},
	{
		params: cn, item: `{"date":"2005-10-01","levy":"education","base":"9999.99"}`,
		note: "国务院令第448号：教育费附加率 3%（2005-10-01 起）",
	},
	{
		params: cn, item: `{"date":"2023-01-01","levy":"urban_maintenance_city","base":"1000.01","reliefs":["small_business"]}`,
		note: "财政部 税务总局公告2023年第12号 第二条：小规模纳税人等减半征收城市维护建设税",
	},
	{
		params: cn, item: `{"date":"2027-12-31","levy":"education","base":"0.50","reliefs":["small_business"]}`,
		note: "减半后再舍入一次：0.50 × 3% × 50% = 0.0075 舍入为 0.01",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"education","base":"100.00","region":"CN-JS"}`,
		note: "全国统一的税率，给了地区也照用全国的规则",
	},
	{
		params: cn, item: `{"date":"2011-02-01","levy":"local_education","base":"13000.00","region":"CN-JS"}`,
		note: "江苏：苏政发〔2011〕3号，地方教育附加 2%（2011-02-01 起）",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"local_education","base":"333.33","region":"CN-HL"}`,
		note: "黑龙江：黑政发〔2011〕13号，2%（2011-02-01 起）",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"local_education","base":"0.25","region":"CN-HN"}`,
		note: "湖南：湘财综〔2011〕5号，2%（2011-02-01 起）",
	},
	{
		params: cn, item: `{"date":"2011-01-01","levy":"local_education","base":"100.00","region":"CN-GD"}`,
		note: "广东：粤府办〔2011〕10号，2%（2011-01-01 起）",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"local_education","base":"1234.56","region":"CN-JS","reliefs":["small_business"]}`,
		note: "地方教育附加也减半（财政部 税务总局公告2023年第12号 第二条）",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"local_education","base":"100.00"}`,
		note: "地方教育附加按省定，没给地区",
	},
	{
		params: cn, item: `{"date":"2011-01-31","levy":"local_education","base":"100.00","region":"CN-JS"}`,
		note: "江苏的 2% 自 2011-02-01 起，之前的 1% 没有转录",
	},
	{
		params: cn, item: `{"date":"2021-08-31","levy":"urban_maintenance_city","base":"100.00"}`,
		note: "城建税法施行之前（1985 年的暂行条例没有转录）",
	},
	{
		params: cn, item: `{"date":"2028-01-01","levy":"education","base":"100.00","reliefs":["small_business"]}`,
		note: "减半政策到 2027-12-31 为止",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"local_education","base":"100.00","region":"CN-BJ"}`,
		note: "北京的地方教育附加还没有转录",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"education","base":"-1.00","reliefs":["small_business","small_business","nonsense"]}`,
		note: "没有的减免、重复的减免与负的基数一起报出",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"education@CN-JS","base":"1.00"}`,
		note: "类别只能是小写字母与下划线",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"local_education@CN-JS","base":"1.00"}`,
		note: "地区不能写进类别：local_education@CN-JS 不是类别",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"tonnage","region":"CN-JS","base":"1.00"}`,
		note: "没有的类别给了地区：报类别不对，不报地区",
	},
	{
		params: cn, item: `{"date":"2022-07-01","levy":"stamp_sale","base":"1000000.00"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：买卖合同 价款的万分之三",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_loan","base":"12345678.90"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：借款合同 借款金额的万分之零点五",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_financing_lease","base":"1000.00"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：融资租赁合同 万分之零点五",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_contracting","base":"33333.33"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：承揽合同 万分之三",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_construction","base":"50000000.00"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：建设工程合同 万分之三",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_transport","base":"1666.67"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：运输合同 万分之三；1666.67 × 万分之三 = 0.500001 舍入为 0.50",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_technology","base":"200000.00"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：技术合同 万分之三",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_lease","base":"60000.00"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：租赁合同 千分之一",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_custody","base":"5.00"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：保管合同 千分之一",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_warehousing","base":"4999.99"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：仓储合同 千分之一",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_property_insurance","base":"1200.00"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：财产保险合同 千分之一",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_land_use_transfer","base":"80000000.00"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：土地使用权出让书据 万分之五",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_property_transfer","base":"3000000.00"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：房屋等所有权转让书据 万分之五",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_equity_transfer","base":"2000000.00"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：股权转让书据 万分之五",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_ip_transfer","base":"99999.99"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：商标专用权、著作权等转让书据 万分之三",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_business_books","base":"10000000.00"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：营业账簿 实收资本与资本公积合计的万分之二点五",
	},
	{
		params: cn, item: `{"date":"2023-08-27","levy":"stamp_securities","base":"100000.00"}`,
		note: "中华人民共和国印花税法 印花税税目税率表：证券交易 成交金额的千分之一（减半之前的最后一天）",
	},
	{
		params: cn, item: `{"date":"2023-08-28","levy":"stamp_securities","base":"100000.00"}`,
		note: "财政部 税务总局公告2023年第39号：2023-08-28 起证券交易印花税减半，对所有出让方",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_sale","base":"1000000.00","reliefs":["small_business"]}`,
		note: "财政部 税务总局公告2023年第12号 第二条：小规模纳税人等的印花税减半（不含证券交易）",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_equity_transfer","base":"10.00"}`,
		note: "舍入到分一次，半分向远离零进：10 × 万分之五 = 0.005 舍入为 0.01",
	},
	{
		params: cn, item: `{"date":"2022-06-30","levy":"stamp_sale","base":"100.00"}`,
		note: "印花税法施行之前（1988 年的暂行条例没有转录）",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_securities","base":"100.00","reliefs":["small_business"]}`,
		note: "证券交易印花税不适用小微企业的减半（公告2023年第12号 第二条：不含证券交易印花税）",
	},

	{
		params: cn, item: `{"date":"2021-10-15","levy":"urban_maintenance_city","base":"550000.00"}`,
		note:   "解读 例1：市区的甲企业 2021 年 10 月申报期，计税依据（50＋6＋4－5）万元 = 55 万元，×7% = 3.85 万元",
		source: umtExamples, want: map[string]any{"rate": "7", "amount": "38500.00"},
	},
	{
		params: cn, item: `{"date":"2021-10-15","levy":"urban_maintenance_county_town","base":"1200000.00"}`,
		note:   "解读 例2：县城的乙企业，增值税 90 万元与消费税 30 万元，（90＋30）× 5% = 6 万元",
		source: umtExamples, want: map[string]any{"rate": "5", "amount": "60000.00"},
	},
	{
		params: cn, item: `{"date":"2021-10-15","levy":"urban_maintenance_city","base":"500000.00"}`,
		note:   "解读 例3：市区，增值税 100 万元中 50 万元是进口环节的，（100－50）× 7% = 3.5 万元",
		source: umtExamples, want: map[string]any{"amount": "35000.00"},
	},
	{
		params: cn, item: `{"date":"2021-10-15","levy":"urban_maintenance_city","base":"200000.00"}`,
		note:   "解读 例4：留抵退税 200 万元先扣一般计税的 100 万元，计税依据只剩简易计税的 20 万元，20 × 7% = 1.4 万元",
		source: umtExamples, want: map[string]any{"amount": "14000.00"},
	},
	{
		params: cn, item: `{"date":"2022-09-30","levy":"stamp_sale","base":"1000000.00"}`,
		note:   "解读 举例说明1：2022 年第三季度买卖合同价款 100 万元，100 万元 × 0.3‰ = 300 元",
		source: stampExamples, want: map[string]any{"rate": "0.03", "amount": "300.00"},
	},
	{
		params: cn, item: `{"date":"2022-09-30","levy":"stamp_construction","base":"10000000.00"}`,
		note:   "解读 举例说明1：同季度建筑工程合同价款 1000 万元，× 0.3‰ = 3000 元",
		source: stampExamples, want: map[string]any{"amount": "3000.00"},
	},
	{
		params: cn, item: `{"date":"2022-09-30","levy":"stamp_property_transfer","base":"5000000.00"}`,
		note:   "解读 举例说明1：同季度产权转移书据价款 500 万元，× 0.5‰ = 2500 元（三项合计 5800 元）",
		source: stampExamples, want: map[string]any{"rate": "0.05", "amount": "2500.00"},
	},
	{
		params: cn, item: `{"date":"2022-09-30","levy":"stamp_property_insurance","base":"1000000000.00"}`,
		note:   "解读 举例说明2：财产保险合同保险费共 100000 万元，× 1‰ = 100 万元",
		source: stampExamples, want: map[string]any{"rate": "0.1", "amount": "1000000.00"},
	},
	{
		params: cn, item: `{"date":"2023-03-07","levy":"stamp_sale","base":"3000000.00"}`,
		note:   "解读 举例说明3：钢材买卖合同 2023-03-07 结算价款 300 万元，3000000 元 × 0.3‰ = 900 元",
		source: stampExamples, want: map[string]any{"amount": "900.00"},
	},

	{
		params: cn, item: `{"date":"2021-09-01","levy":"urban_maintenance_county_town","base":"100.00"}`,
		note: "城市维护建设税法 施行的第一天：5%，5.00",
	},
	{
		params: cn, item: `{"date":"2021-08-31","levy":"urban_maintenance_other","base":"100.00"}`,
		note: "城市维护建设税法 施行前一天：range",
	},
	{
		params: cn, item: `{"date":"2005-09-30","levy":"education","base":"100.00"}`,
		note: "国务院令第448号 自 2005-10-01 起施行，前一天：range",
	},
	{
		params: cn, item: `{"date":"2010-12-31","levy":"local_education","base":"100.00","region":"CN-GD"}`,
		note: "粤府办〔2011〕10号 自 2011-01-01 起征收，前一天：range",
	},
	{
		params: cn, item: `{"date":"2011-01-31","levy":"local_education","base":"100.00","region":"CN-HL"}`,
		note: "黑政发〔2011〕13号 自 2011-02-01 起，前一天：range",
	},
	{
		params: cn, item: `{"date":"2011-02-01","levy":"local_education","base":"100.00","region":"CN-HN"}`,
		note: "湘财综〔2011〕5号 第一条：2011-02-01（含）起 2%，2.00",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"local_education","base":"100.00","region":"JS"}`,
		note: "地区要写成 ISO 3166-2 代码（CN-JS），JS 不是：region 的 category",
	},
	{
		params: cn, item: `{"date":"2022-12-31","levy":"urban_maintenance_city","base":"100.00","reliefs":["small_business"]}`,
		note: "公告2023年第12号 的减半自 2023-01-01 起（之前的财税〔2019〕13号 等没有转录），前一天：reliefs[0] 的 range",
	},
	{
		params: cn, item: `{"date":"2027-12-31","levy":"stamp_business_books","base":"10000000.00","reliefs":["small_business"]}`,
		note: "减半的最后一天：10000000 × 万分之二点五 × 50% = 1250.00",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"urban_maintenance_city","base":"0.01","reliefs":["small_business"]}`,
		note: "0.01 × 7% × 50% = 0.00035 舍入为 0.00",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_securities","base":"0.10"}`,
		note: "证券交易减半之后：0.10 × 千分之一 × 50% = 0.00005 舍入为 0.00；税率仍是千分之一，减半是规则带的份额",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_securities","base":"10.00"}`,
		note: "10.00 × 千分之一 × 50% = 0.005，半分向远离零进为 0.01",
	},
	{
		params: cn, item: `{"date":"2022-07-01","levy":"stamp_loan","base":"999999999999.99"}`,
		note: "最大的基数：999999999999.99 × 万分之零点五 = 49999999.9999995 舍入为 50000000.00",
	},
	{
		params: cn, item: `{"date":"2025-06-30","levy":"stamp_lease","base":"1.005","reliefs":["small_business","small_business"]}`,
		note: "三位小数的基数；重复的减免在第二个位置报出",
	},
	{
		params: cn, item: `{"date":"2021-08-31","levy":"local_education","base":"100.00"}`,
		note: "第一阶段的 region missing 先报出，不再按日期查规则",
	},
}
