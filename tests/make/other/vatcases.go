package other

import "github.com/ZhijieGears/taxcalc/tests/make/casefile"

// Guangdong 税务局《广东省增值税纳税申报操作指南》(2021-04), 一般纳税人申报案例.
const gdGuide = "https://guangdong.chinatax.gov.cn/gdsw/zhhqsw_tzgg/2021-04/27/966edb4b187e4f3ab4da3cd070f2d199/files/70c3cdffce854802b42991e3f6219454.pdf"

const aeatManual = "https://sede.agenciatributaria.gob.es/Sede/ayuda/manuales-videos-folletos/manuales-practicos/manual-iva-2026/capitulo-02-introduccion/funcionamiento-general-impuesto.html"

const aeat390 = "https://sede.agenciatributaria.gob.es/Sede/ayuda/manuales-videos-folletos/manuales-practicos/manual-iva-2026/capitulo-09-declaraciones-informativas-iva-379/declaracion-resumen-anual-modelo-390/supuesto-practico-modelo-390.html"

const aeatCobros = "https://sede.agenciatributaria.gob.es/Sede/iva/facturacion-registro/preguntas-frecuentes/cuestiones-especificas-criterio-cobros-pagos.html"

const aeatViajes = "https://www3.agenciatributaria.gob.es/Sede/iva/facturacion-registro/preguntas-frecuentes/cuestiones-especificas-regimen-especial-agencias-viaje.html"

func vatFile() casefile.File {
	return casefile.File{
		Name:      "calculate-vat.json",
		Operation: "calculateVat",
		Note: "中国增值税（财税〔2016〕36号、财税〔2018〕32号、公告2019年第39号、公告2023年第19号、中华人民共和国增值税法）与西班牙 IVA" +
			"（Real Decreto-ley 20/2012 artículo 23）的税率、含税价的换算与舍入。期望值来自广东省税务局与 Agencia Tributaria 的算例" +
			"（source 为其网址），其余由独立的参照实现按法规计算（source 为 reference）。",
		Echo:  echo,
		Cases: build("calculateVat", vatSpecs, calcVat),
	}
}

var vatSpecs = []spec{
	{
		params: cn, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"general","amount":"1000.00"}]}`,
		note: "财政部 税务总局 海关总署公告2019年第39号 第一条：一般税率 13%，不含税",
	},
	{
		params: cn, item: `{"date":"2025-06-30","includes_tax":true,"lines":[{"category":"general","amount":"1130.00"}]}`,
		note: "财政部 税务总局 海关总署公告2019年第39号 第一条：含税价按 销售额＝含税销售额÷（1+税率）（财税〔2016〕36号 附件1 第二十三条）",
	},
	{
		params: cn, item: `{"date":"2025-06-30","includes_tax":true,"lines":[{"category":"general","amount":"100.00"}]}`,
		note: "含税 100 元：税额 100 × 13 ÷ 113 = 11.504…，舍入为 11.50",
	},
	{
		params: cn, item: `{"date":"2018-05-01","includes_tax":false,"lines":[{"category":"general","amount":"100.00"}]}`,
		note: "财税〔2018〕32号 第一条：2018-05-01 起 16%",
	},
	{
		params: cn, item: `{"date":"2019-03-31","includes_tax":false,"lines":[{"category":"general","amount":"99.99"}]}`,
		note: "财税〔2018〕32号 的最后一天",
	},
	{
		params: cn, item: `{"date":"2019-04-01","includes_tax":false,"lines":[{"category":"general","amount":"99.99"}]}`,
		note: "财政部 税务总局 海关总署公告2019年第39号 第一条：2019-04-01 起 13% 的第一天",
	},
	{
		params: cn, item: `{"date":"2018-12-31","includes_tax":true,"lines":[{"category":"low","amount":"250.00"}]}`,
		note: "财税〔2018〕32号：低税率 10%",
	},
	{
		params: cn, item: `{"date":"2025-01-15","includes_tax":true,"lines":[{"category":"low","amount":"250.00"}]}`,
		note: "财政部 税务总局 海关总署公告2019年第39号 第一条：低税率 9%",
	},
	{
		params: cn, item: `{"date":"2025-01-15","includes_tax":true,"lines":[{"category":"services","amount":"10000.00"}]}`,
		note: "财税〔2016〕36号 附件1 第十五条：现代服务等 6%",
	},
	{
		params: cn, item: `{"date":"2026-01-01","includes_tax":false,"lines":[{"category":"general","amount":"0.05"}]}`,
		note: "中华人民共和国增值税法 第十条（2026-01-01 起施行）：13%",
	},
	{
		params: cn, item: `{"date":"2026-03-01","includes_tax":true,"lines":[{"category":"low","amount":"1.00"}]}`,
		note: "中华人民共和国增值税法 第十条：9%",
	},
	{
		params: cn, item: `{"date":"2026-03-01","includes_tax":false,"lines":[{"category":"services","amount":"1.00"}]}`,
		note: "中华人民共和国增值税法 第十条：6%",
	},
	{
		params: cn, item: `{"date":"2026-03-01","includes_tax":true,"lines":[{"category":"small_scale","amount":"10300.00"}]}`,
		note: "中华人民共和国增值税法 第十一条：小规模纳税人征收率 3%",
	},
	{
		params: cn, item: `{"date":"2020-03-01","includes_tax":false,"lines":[{"category":"small_scale","amount":"1000.00"}]}`,
		note: "财税〔2016〕36号 附件1 第十六条：征收率 3%",
	},
	{
		params: cn, item: `{"date":"2027-12-31","includes_tax":true,"lines":[{"category":"small_scale_reduced","amount":"10100.00"}]}`,
		note: "财政部 税务总局公告2023年第19号：小规模纳税人减按 1%，增值税法施行后照用（是否适用由调用方定）",
	},
	{
		params: cn, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"zero","amount":"5000.00"}]}`,
		note: "零税率（财税〔2016〕36号 附件1 第十五条）：税额 0.00",
	},
	{
		params: cn, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"general","amount":"0.50"}]}`,
		note: "舍入的半分向远离零的方向进：0.50 × 13% = 0.065 舍入为 0.07",
	},
	{
		params: cn, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"general","amount":"0.10"},{"category":"general","amount":"0.10"},{"category":"general","amount":"0.10"},{"category":"low","amount":"0.10"}]}`,
		note: "整张单据：同一税率的行先加总再算税，0.30 × 13% = 0.039 舍入为 0.04；9% 的一行 0.009 舍入为 0.01",
	},
	{
		params: cn, item: `{"date":"2025-06-30","includes_tax":true,"lines":[{"category":"general","amount":"113.00"},{"category":"low","amount":"54.50"},{"category":"general","amount":"11.30"},{"category":"services","amount":"1.06"}]}`,
		note: "含税的多税率单据，按税率出现的先后分组（整张单据）",
	},
	{
		params: cnLine, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"general","amount":"0.10"},{"category":"general","amount":"0.10"},{"category":"general","amount":"0.10"},{"category":"low","amount":"0.10"}]}`,
		note: "逐行：每行 0.10 × 13% = 0.013 舍入为 0.01，三行合计 0.03，与整张单据的 0.04 不同",
	},
	{
		params: cnLine, item: `{"date":"2025-06-30","includes_tax":true,"lines":[{"category":"general","amount":"113.00"},{"category":"low","amount":"54.50"},{"category":"general","amount":"11.30"},{"category":"services","amount":"1.06"}]}`,
		note: "同一张含税单据逐行舍入",
	},
	{
		params: es, item: `{"date":"2012-09-01","includes_tax":false,"lines":[{"category":"general","amount":"100.00"}]}`,
		note: "Real Decreto-ley 20/2012 artículo 23：tipo general 21%（2012-09-01 起）",
	},
	{
		params: es, item: `{"date":"2025-06-30","includes_tax":true,"lines":[{"category":"general","amount":"121.00"}]}`,
		note: "tipo general 21%，含税：121.00 × 21 ÷ 121 = 21.00",
	},
	{
		params: es, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"reduced","amount":"33.33"}]}`,
		note: "tipo reducido 10%：33.33 × 10% = 3.333 舍入为 3.33",
	},
	{
		params: es, item: `{"date":"2025-06-30","includes_tax":true,"lines":[{"category":"super_reduced","amount":"10.00"}]}`,
		note: "tipo superreducido 4%，含税：10.00 × 4 ÷ 104 = 0.3846… 舍入为 0.38",
	},
	{
		params: es, item: `{"date":"2025-06-30","includes_tax":true,"lines":[{"category":"general","amount":"10.00"},{"category":"general","amount":"10.01"}]}`,
		note: "tipo general 21%，含税的两行先加总再算税：20.01 × 21 ÷ 121 = 3.4728… 舍入为 3.47",
	},
	{
		params: es, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"reduced","amount":"0.05"}]}`,
		note: "舍入的半分向远离零的方向进：0.05 × 10% = 0.005 舍入为 0.01",
	},
	{
		params: es, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"general","amount":"10.10"},{"category":"reduced","amount":"5.55"},{"category":"super_reduced","amount":"3.33"},{"category":"general","amount":"0.05"}]}`,
		note: "三种税率的不含税单据，按税率出现的先后分组（整张单据）",
	},
	{
		params: es, item: `{"date":"2025-06-30","includes_tax":true,"lines":[{"category":"general","amount":"12.10"},{"category":"reduced","amount":"11.00"},{"category":"super_reduced","amount":"10.40"},{"category":"general","amount":"0.99"}]}`,
		note: "三种税率的含税单据（整张单据）",
	},
	{
		params: esLine, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"general","amount":"0.02"},{"category":"reduced","amount":"0.05"},{"category":"super_reduced","amount":"0.13"},{"category":"general","amount":"0.02"}]}`,
		note: "三种税率逐行舍入",
	},
	{
		params: esLine, item: `{"date":"2025-06-30","includes_tax":true,"lines":[{"category":"general","amount":"10.00"},{"category":"general","amount":"10.01"}]}`,
		note: "同样两行逐行：10.00 → 1.74，10.01 → 1.74，合计 3.48，与整张单据的 3.47 不同",
	},
	{
		params: esLine, item: `{"date":"2025-06-30","includes_tax":true,"lines":[{"category":"general","amount":"12.10"},{"category":"reduced","amount":"11.00"},{"category":"super_reduced","amount":"10.40"},{"category":"general","amount":"0.99"}]}`,
		note: "同一张含税单据逐行舍入",
	},
	{
		params: cn, item: `{"date":"2018-04-30","includes_tax":false,"lines":[{"category":"general","amount":"100.00"}]}`,
		note: "日期不在任何规则的期间内（财税〔2018〕32号 之前的 17% 没有转录）",
	},
	{
		params: cn, item: `{"date":"2025-13-01","includes_tax":true,"lines":[{"category":"general","amount":"1.00"},{"category":"luxury","amount":"-1.00"}]}`,
		note: "没有的类别、负的金额与写错的日期一起报出，按行指出",
	},
	{
		params: es, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"small_scale","amount":"1.00"}]}`,
		note: "小规模纳税人的征收率是中国的类别，西班牙没有",
	},
	{
		params: cn, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"general@x","amount":"1.00"}]}`,
		note: "类别只能是小写字母与下划线，不能借它查别的规则",
	},
	{
		params: cnLine, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"general","amount":"999999999999.99"},{"category":"general","amount":"999999999999.99"},{"category":"general","amount":"999999999999.99"},{"category":"general","amount":"999999999999.99"},{"category":"general","amount":"999999999999.99"},{"category":"general","amount":"999999999999.99"},{"category":"general","amount":"999999999999.99"},{"category":"general","amount":"999999999999.99"},{"category":"general","amount":"999999999999.99"},{"category":"general","amount":"999999999999.99"}]}`,
		note: "十行合计 9999999999999.90，超过一张单据合计的上限 999999999999.99：在第一阶段报 lines 的 amount，不算出错误的结果",
	},

	{
		params: cn, item: `{"date":"2020-08-31","includes_tax":true,"lines":[{"category":"general","amount":"904000.00"}]}`,
		note:   "广东省税务局申报案例：2020 年 8 月含税收入中开具专用发票的 90.4 万元，904000 ÷（1+13%）= 800000，销项税额 104000",
		source: gdGuide, want: map[string]any{"net": "800000.00", "tax": "104000.00", "gross": "904000.00"},
	},
	{
		params: cn, item: `{"date":"2020-08-31","includes_tax":true,"lines":[{"category":"general","amount":"226000.00"}]}`,
		note:   "广东省税务局申报案例：同月开具普通发票的 22.6 万元，226000 ÷（1+13%）= 200000，销项税额 26000",
		source: gdGuide, want: map[string]any{"net": "200000.00", "tax": "26000.00"},
	},
	{
		params: cn, item: `{"date":"2020-08-31","includes_tax":true,"lines":[{"category":"low","amount":"850.00"}]}`,
		note:   "广东省税务局申报案例：航空客票票价 800 元加燃油附加费 50 元，（800+50）÷（1+9%）× 9% = 70.18（交通运输适用 9% 的低税率）",
		source: gdGuide, want: map[string]any{"tax": "70.18"},
	},
	{
		params: cn, item: `{"date":"2020-08-31","includes_tax":true,"lines":[{"category":"low","amount":"240.00"}]}`,
		note:   "广东省税务局申报案例：铁路车票 240 元，240 ÷（1+9%）× 9% = 19.82",
		source: gdGuide, want: map[string]any{"tax": "19.82"},
	},
	{
		params: cn, item: `{"date":"2020-08-31","includes_tax":true,"lines":[{"category":"small_scale","amount":"103.00"}]}`,
		note:   "广东省税务局申报案例：公路客票 103 元按 3% 计算，103 ÷（1+3%）× 3% = 3（3% 即 small_scale 的征收率）",
		source: gdGuide, want: map[string]any{"net": "100.00", "tax": "3.00"},
	},
	{
		params: es, item: `{"date":"2026-06-30","includes_tax":false,"lines":[{"category":"general","amount":"100.00"}]}`,
		note:   "Manual práctico IVA 2026 的例子：materias primas 100，IVA repercutido 21%：21，precio de venta 121",
		source: aeatManual, want: map[string]any{"tax": "21.00", "gross": "121.00"},
	},
	{
		params: es, item: `{"date":"2026-06-30","includes_tax":false,"lines":[{"category":"general","amount":"200.00"}]}`,
		note:   "Manual práctico IVA 2026 的例子：transformación 200，IVA 42，precio de venta 242",
		source: aeatManual, want: map[string]any{"tax": "42.00", "gross": "242.00"},
	},
	{
		params: es, item: `{"date":"2026-06-30","includes_tax":false,"lines":[{"category":"general","amount":"400.00"}]}`,
		note:   "Manual práctico IVA 2026 的例子：mayorista 400，IVA 84，precio de venta 484",
		source: aeatManual, want: map[string]any{"tax": "84.00", "gross": "484.00"},
	},
	{
		params: es, item: `{"date":"2026-06-30","includes_tax":false,"lines":[{"category":"general","amount":"500.00"}]}`,
		note:   "Manual práctico IVA 2026 的例子：venta por minorista 500，IVA 105，precio de venta 605",
		source: aeatManual, want: map[string]any{"tax": "105.00", "gross": "605.00"},
	},
	{
		params: es, item: `{"date":"2026-03-31","includes_tax":false,"lines":[{"category":"general","amount":"55000.00"}]}`,
		note:   "modelo 390 的 supuesto práctico：2026 年第一季度向批发商销售 55.000，IVA devengado 55.000 × 21% = 11.550",
		source: aeat390, want: map[string]any{"tax": "11550.00"},
	},
	{
		params: es, item: `{"date":"2026-03-31","includes_tax":false,"lines":[{"category":"general","amount":"4000.00"}]}`,
		note:   "modelo 390 的 supuesto práctico：第一季度 montajes y arreglos 4.000，IVA 4.000 × 21% = 840",
		source: aeat390, want: map[string]any{"tax": "840.00"},
	},
	{
		params: es, item: `{"date":"2026-11-30","includes_tax":true,"lines":[{"category":"general","amount":"108900.00"}]}`,
		note:   "modelo 390 的 supuesto práctico：含税的中标价 108.900，11 月交付时 devengo；base imponible 108.900 ÷ 1,21 = 90.000，IVA 18.900",
		source: aeat390, want: map[string]any{"net": "90000.00", "tax": "18900.00", "gross": "108900.00"},
	},
	{
		params: es, item: `{"date":"2022-08-01","includes_tax":false,"lines":[{"category":"general","amount":"1000.00"},{"category":"reduced","amount":"500.00"}]}`,
		note:   "criterio de cobros y pagos 的 Ejemplo 2：2022-08-01 开具的一张两种税率的发票，base 1000,00（21%）与 500,00（10%），total factura 1210,00 与 550,00，合计 1760,00",
		source: aeatCobros, want: map[string]any{
			"by_rate": []any{
				map[string]any{"rate": "21", "net": "1000.00", "tax": "210.00", "gross": "1210.00"},
				map[string]any{"rate": "10", "net": "500.00", "tax": "50.00", "gross": "550.00"},
			},
			"net": "1500.00", "gross": "1760.00",
		},
	},
	{
		params: es, item: `{"date":"2022-12-31","includes_tax":false,"lines":[{"category":"general","amount":"1000.00"}]}`,
		note:   "criterio de cobros y pagos 的 Ejemplo 1：2022 年第四季度开具的发票，base imponible 1000,00，cuota 210,00，total 1210,00",
		source: aeatCobros, want: map[string]any{"tax": "210.00", "gross": "1210.00"},
	},
	{
		params: es, item: `{"date":"2023-01-31","includes_tax":true,"lines":[{"category":"general","amount":"1210.00"}]}`,
		note:   "agencias de viajes 的例子：servicios de mediación 含税 1.210，base imponible 1.000，tipo 21%，cuota 210（例子没有日期，取 tipo general 期间内的一天）",
		source: aeatViajes, want: map[string]any{"net": "1000.00", "tax": "210.00"},
	},

	{
		params: cn, item: `{"date":"2016-04-30","includes_tax":false,"lines":[{"category":"services","amount":"100.00"}]}`,
		note: "财税〔2016〕36号 自 2016-05-01 起施行，前一天没有 6% 的规则：range",
	},
	{
		params: cn, item: `{"date":"2016-05-01","includes_tax":false,"lines":[{"category":"services","amount":"100.00"}]}`,
		note: "财税〔2016〕36号 附件1 第十五条 施行的第一天：6%，税额 6.00",
	},
	{
		params: cn, item: `{"date":"2016-05-01","includes_tax":false,"lines":[{"category":"general","amount":"100.00"}]}`,
		note: "2016-05-01 时一般税率仍是 17%，财税〔2018〕32号 之前的税率没有转录：range",
	},
	{
		params: cn, item: `{"date":"2023-12-31","includes_tax":true,"lines":[{"category":"small_scale_reduced","amount":"10100.00"}]}`,
		note: "small_scale_reduced 按公告2023年第19号 自 2024-01-01 起（2023 年的公告2023年第1号 没有转录），前一天：range",
	},
	{
		params: cn, item: `{"date":"2024-01-01","includes_tax":true,"lines":[{"category":"small_scale_reduced","amount":"10100.00"}]}`,
		note: "公告2023年第19号 的第一天：10100 ÷（1+1%）= 10000，税额 100.00",
	},
	{
		params: cn, item: `{"date":"2028-01-01","includes_tax":true,"lines":[{"category":"small_scale_reduced","amount":"10100.00"}]}`,
		note: "公告2023年第19号 到 2027-12-31 为止，次日：range",
	},
	{
		params: cn, item: `{"date":"2025-12-31","includes_tax":true,"lines":[{"category":"small_scale","amount":"10300.00"},{"category":"zero","amount":"500.00"}]}`,
		note: "增值税法施行前一天：财税〔2016〕36号 的征收率 3% 与零税率，10300 ÷ 1.03 × 3% = 300.00",
	},
	{
		params: es, item: `{"date":"2012-08-31","includes_tax":false,"lines":[{"category":"general","amount":"100.00"}]}`,
		note: "Real Decreto-ley 20/2012 artículo 23 之前（18% 没有转录）：range",
	},
	{
		params: cnLine, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"general","amount":"999999999999.98"},{"category":"low","amount":"0.01"}]}`,
		note: "合计正好等于上限 999999999999.99，可以计算：13% 的一行 129999999999.9974 舍入为 130000000000.00",
	},
	{
		params: cn, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"general","amount":"999999999999.99"},{"category":"low","amount":"0.01"}]}`,
		note: "合计 1000000000000.00 超过上限 999999999999.99：lines 的 amount",
	},
	{
		params: cn, item: `{"date":"2025-02-29","includes_tax":false,"lines":[{"category":"general","amount":"1.005"},{"category":"general","amount":"1234567890123.00"}]}`,
		note: "2025 年没有 2 月 29 日；三位小数与 13 位整数都不是金额",
	},
	{
		params: es, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"services","amount":"1.00"},{"category":"general","amount":"-0.01"}]}`,
		note: "services 是中国的类别，西班牙没有；负的金额",
	},
	{
		params: cn, item: `{"date":"2018-04-30","includes_tax":false,"lines":[{"category":"luxury","amount":"1.00"}]}`,
		note: "两个阶段：没有的类别先报出，不再按日期查规则（不报 range）",
	},
	{
		params: esLine, item: `{"date":"2025-06-30","includes_tax":false,"lines":[{"category":"super_reduced","amount":"0.13"},{"category":"super_reduced","amount":"0.12"}]}`,
		note: "逐行舍入：0.13 × 4% = 0.0052 舍入为 0.01，0.12 × 4% = 0.0048 舍入为 0.00；整张单据会是 0.25 × 4% = 0.01",
	},
}
