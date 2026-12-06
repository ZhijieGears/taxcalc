package data

// cnRules transcribes China's rules. Individual income tax: the law as amended in 2018 (中华人民共和国个人所得税法,
// in force 2019-01-01) and the State Taxation Administration's withholding measures (国家税务总局公告2018年第61号).
// The law's own rate table is an image on the tax bureau's page, so the numbers of the comprehensive income scale are
// checked against 预扣率表一 of 公告2018年第61号, which restates it. Value added tax: the rates of 财税〔2016〕36号 附件1
// 第十五条 and 第十六条, lowered by 财税〔2018〕32号 (2018-05-01) and 公告2019年第39号 (2019-04-01), then those of
// 中华人民共和国增值税法 第十条 and 第十一条 (2026-01-01); 17% before 2018-05-01 is not transcribed. The 1% of
// 公告2023年第19号 for small-scale taxpayers starts in 2024: 2023 fell under 公告2023年第1号, not transcribed.
// Levies on the value added and consumption tax paid: 城市维护建设税 by 中华人民共和国城市维护建设税法 第四条 (from
// 2021-09-01; the 1985 regulations before it are not transcribed), 教育费附加 by 国务院令第448号 (from 2005-10-01),
// and their halving for small-scale taxpayers, small low-profit enterprises and individual businesses by 公告2023年第12号
// 第二条. 地方教育附加 is set by each province (财综〔2010〕98号 unified it at 2%, each province from its own date):
// Jiangsu (苏政发〔2011〕3号), Heilongjiang (黑政发〔2011〕13号), Hunan (湘财综〔2011〕5号) and Guangdong (粤府办〔2011〕10号)
// are transcribed, from the day each started the 2%; the earlier 1% and the other provinces are not. Stamp duty: the
// 印花税税目税率表 of 中华人民共和国印花税法 (from 2022-07-01; the 1988 regulations before it are not transcribed), the
// securities rate halved by 公告2023年第39号 from 2023-08-28; 公告2023年第12号 halves the others for small businesses.
// Corporate income tax: the rates of 中华人民共和国企业所得税法 第四条 and 第二十八条 (from 2008-01-01; the amendments of
// 2017 and 2018 left them), and for small low-profit enterprises 25% of the income at 20% under 300万元 by
// 公告2023年第12号 第三条 and 第五条 (2023 to 2027); the earlier small-enterprise rules are not transcribed.
var cnRules = countryRules{
	sources: []source{
		{"cn-iit-law-2018.html", "https://jiangsu.chinatax.gov.cn/art/2018/8/31/art_23636_1794.html", "第六条应纳税所得额的计算", "中华人民共和国个人所得税法（2018年修正）"},
		{"cn-2018-61.html", "https://www.gov.cn/gongbao/content/2019/content_5386991.htm", "国家税务总局公告2018年第61号", "个人所得税扣缴申报管理办法（试行）（国家税务总局公告2018年第61号）"},
		{"cn-2018-164.html", "https://www.gov.cn/zhengce/zhengceku/2018-12/31/content_5440172.htm", "财税〔2018〕164号", "财政部 税务总局关于个人所得税法修改后有关优惠政策衔接问题的通知（财税〔2018〕164号）"},
		{"cn-2018-164-table.docx", "https://fgk.chinatax.gov.cn/zcfgk/c102416/c5202364/5202364/files/%E6%8C%89%E6%9C%88%E6%8D%A2%E7%AE%97%E5%90%8E%E7%9A%84%E7%BB%BC%E5%90%88%E6%89%80%E5%BE%97%E7%A8%8E%E7%8E%87%E8%A1%A8.docx", "按月换算后的综合所得税率表", "按月换算后的综合所得税率表（财税〔2018〕164号附件）"},
		{"cn-2020-19.html", "https://fgk.chinatax.gov.cn/zcfgk/c100012/c5194953/content.html", "国家税务总局公告2020年第19号", "国家税务总局关于进一步简便优化部分纳税人个人所得税预扣预缴方法的公告（国家税务总局公告2020年第19号）"},
		{"cn-2021-42.html", "https://www.gov.cn/zhengce/zhengceku/2021-12/31/content_5665897.htm", "财政部税务总局公告2021年第42号", "财政部 税务总局关于延续实施全年一次性奖金等个人所得税优惠政策的公告（财政部 税务总局公告2021年第42号）"},
		{"cn-2023-30.html", "https://www.gov.cn/zhengce/zhengceku/202308/content_6900595.htm", "财政部税务总局公告2023年第30号", "财政部 税务总局关于延续实施全年一次性奖金个人所得税政策的公告（财政部 税务总局公告2023年第30号）"},
		{"cn-2016-36.html", "https://www.gov.cn/gongbao/content/2016/content_5088782.htm", "财税〔2016〕36号", "财政部 国家税务总局关于全面推开营业税改征增值税试点的通知（财税〔2016〕36号）"},
		{"cn-2018-32.html", "https://www.gov.cn/zhengce/zhengceku/2018-12/31/content_5439278.htm", "财税〔2018〕32号", "财政部 税务总局关于调整增值税税率的通知（财税〔2018〕32号）"},
		{"cn-2019-39.html", "https://www.gov.cn/zhengce/zhengceku/2019-10/17/content_5441139.htm", "公告2019年第39号", "财政部 税务总局 海关总署关于深化增值税改革有关政策的公告（财政部 税务总局 海关总署公告2019年第39号）"},
		{"cn-2023-19.html", "https://fgk.chinatax.gov.cn/zcfgk/c102416/c5210457/content.html", "公告2023年第19号", "财政部 税务总局关于增值税小规模纳税人减免增值税政策的公告（财政部 税务总局公告2023年第19号）"},
		{"cn-vat-law-2024.html", "https://www.gov.cn/yaowen/liebiao/202412/content_6994557.htm", "自2026年1月1日起施行", "中华人民共和国增值税法（2024年）"},
		{"cn-urban-maintenance-law-2020.html", "https://fgk.chinatax.gov.cn/zcfgk/c100009/c5193055/content.html", "第四条城市维护建设税税率如下", "中华人民共和国城市维护建设税法"},
		{"cn-2005-448.html", "https://www.gov.cn/gongbao/content/2005/content_91662.htm", "国务院令第448号", "国务院关于修改《征收教育费附加的暂行规定》的决定（国务院令第448号）"},
		{"cn-2023-12.html", "https://www.gov.cn/zhengce/zhengceku/202308/content_6896379.htm", "公告2023年第12号", "财政部 税务总局关于进一步支持小微企业和个体工商户发展有关税费政策的公告（财政部 税务总局公告2023年第12号）"},
		{"cn-js-2011-3.html", "https://www.jiangsu.gov.cn/art/2011/1/19/art_46810_2680802.html", "苏政发〔2011〕3号", "江苏省人民政府关于调整地方教育附加等政府性基金有关政策的通知（苏政发〔2011〕3号）"},
		{"cn-hl-2011-13.html", "https://www.hlj.gov.cn/hlj/c108372/201403/c00_31184920.shtml", "黑政发〔2011〕13号", "黑龙江省人民政府关于调整地方教育附加征收标准的通知（黑政发〔2011〕13号）"},
		{"cn-hn-2011-5.html", "http://hunan.gov.cn/hnszf/xxgk/wjk/szbm_1/szfzcbm_19689/sczt_19750/gfxwj_19751/201109/t20110907_4884810.html", "湘财综〔2011〕5号", "湖南省财政厅 湖南省地方税务局关于调整地方教育附加征收标准的通知（湘财综〔2011〕5号）"},
		{"cn-gd-2011-10.html", "https://guangdong.chinatax.gov.cn/gdsw/ssfggds/201104/0e7fa17199fa4b5b9a1f8d492b3802eb.shtml", "粤府办〔2011〕10号", "广东省人民政府办公厅印发广东省地方教育附加征收使用管理暂行办法的通知（粤府办〔2011〕10号）"},
		{"cn-stamp-law-2021.pdf", "https://fgw.sh.gov.cn/cmsres/6e/6e0ae5b039b94614b734f9247c9ea53e/3e2664f9a24fdac2bbe6085ba7a3680e.pdf", "印花税税目税率表", "中华人民共和国印花税法（中华人民共和国主席令第八十九号）"},
		{"cn-2023-39.html", "https://www.gov.cn/zhengce/zhengceku/202308/content_6900443.htm", "公告2023年第39号", "财政部 税务总局关于减半征收证券交易印花税的公告（财政部 税务总局公告2023年第39号）"},
		{"cn-cit-law-2007.html", "https://www.gov.cn/gongbao/content/2007/content_609907.htm", "第二十八条符合条件的小型微利企业", "中华人民共和国企业所得税法（中华人民共和国主席令第六十三号）"},
		{"cn-2025-57.html", "https://www.gov.cn/zhengce/202502/content_7006605.htm", "国家税务总局令第57号", "个人所得税综合所得汇算清缴管理办法（国家税务总局令第57号）"},
	},
	rules: `
iit.comprehensive.scale - 2019-01-01 - cn-iit-law-2018.html,cn-2018-61.html {"brackets":[{"over":"0","rate":"3","quick":"0"},{"over":"36000","rate":"10","quick":"2520"},{"over":"144000","rate":"20","quick":"16920"},{"over":"300000","rate":"25","quick":"31920"},{"over":"420000","rate":"30","quick":"52920"},{"over":"660000","rate":"35","quick":"85920"},{"over":"960000","rate":"45","quick":"181920"}]}
iit.comprehensive.basic_deduction - 2019-01-01 - cn-iit-law-2018.html,cn-2025-57.html {"amount":"60000"}
iit.comprehensive.income_amount - 2019-01-01 - cn-iit-law-2018.html,cn-2018-61.html {"expense_share":"20","author_share":"70"}
iit.wages.withholding_scale - 2019-01-01 - cn-2018-61.html {"brackets":[{"over":"0","rate":"3","quick":"0"},{"over":"36000","rate":"10","quick":"2520"},{"over":"144000","rate":"20","quick":"16920"},{"over":"300000","rate":"25","quick":"31920"},{"over":"420000","rate":"30","quick":"52920"},{"over":"660000","rate":"35","quick":"85920"},{"over":"960000","rate":"45","quick":"181920"}]}
iit.wages.monthly_deduction - 2019-01-01 - cn-2018-61.html {"amount":"5000"}
iit.wages.full_year_deduction - 2021-01-01 - cn-2020-19.html {"amount":"60000"}
iit.remuneration.withholding_expense - 2019-01-01 - cn-2018-61.html {"threshold":"4000","fixed":"800","share":"20","author_share":"70"}
iit.labour.withholding_scale - 2019-01-01 - cn-2018-61.html {"brackets":[{"over":"0","rate":"20","quick":"0"},{"over":"20000","rate":"30","quick":"2000"},{"over":"50000","rate":"40","quick":"7000"}]}
iit.author.withholding_rate - 2019-01-01 - cn-2018-61.html {"rate":"20"}
iit.royalty.withholding_rate - 2019-01-01 - cn-2018-61.html {"rate":"20"}
iit.bonus.scale - 2019-01-01 2022-01-01 cn-2018-164.html,cn-2018-164-table.docx {"brackets":[{"over":"0","rate":"3","quick":"0"},{"over":"3000","rate":"10","quick":"210"},{"over":"12000","rate":"20","quick":"1410"},{"over":"25000","rate":"25","quick":"2660"},{"over":"35000","rate":"30","quick":"4410"},{"over":"55000","rate":"35","quick":"7160"},{"over":"80000","rate":"45","quick":"15160"}]}
iit.bonus.scale - 2022-01-01 2024-01-01 cn-2021-42.html,cn-2018-164-table.docx {"brackets":[{"over":"0","rate":"3","quick":"0"},{"over":"3000","rate":"10","quick":"210"},{"over":"12000","rate":"20","quick":"1410"},{"over":"25000","rate":"25","quick":"2660"},{"over":"35000","rate":"30","quick":"4410"},{"over":"55000","rate":"35","quick":"7160"},{"over":"80000","rate":"45","quick":"15160"}]}
iit.bonus.scale - 2024-01-01 2028-01-01 cn-2023-30.html,cn-2018-164-table.docx {"brackets":[{"over":"0","rate":"3","quick":"0"},{"over":"3000","rate":"10","quick":"210"},{"over":"12000","rate":"20","quick":"1410"},{"over":"25000","rate":"25","quick":"2660"},{"over":"35000","rate":"30","quick":"4410"},{"over":"55000","rate":"35","quick":"7160"},{"over":"80000","rate":"45","quick":"15160"}]}
vat.general - 2018-05-01 2019-04-01 cn-2018-32.html {"rate":"16"}
vat.general - 2019-04-01 2026-01-01 cn-2019-39.html {"rate":"13"}
vat.general - 2026-01-01 - cn-vat-law-2024.html {"rate":"13"}
vat.low - 2018-05-01 2019-04-01 cn-2018-32.html {"rate":"10"}
vat.low - 2019-04-01 2026-01-01 cn-2019-39.html {"rate":"9"}
vat.low - 2026-01-01 - cn-vat-law-2024.html {"rate":"9"}
vat.services - 2016-05-01 2026-01-01 cn-2016-36.html {"rate":"6"}
vat.services - 2026-01-01 - cn-vat-law-2024.html {"rate":"6"}
vat.zero - 2016-05-01 2026-01-01 cn-2016-36.html {"rate":"0"}
vat.zero - 2026-01-01 - cn-vat-law-2024.html {"rate":"0"}
vat.small_scale - 2016-05-01 2026-01-01 cn-2016-36.html {"rate":"3"}
vat.small_scale - 2026-01-01 - cn-vat-law-2024.html {"rate":"3"}
vat.small_scale_reduced - 2024-01-01 2028-01-01 cn-2023-19.html {"rate":"1"}
levy.urban_maintenance_city - 2021-09-01 - cn-urban-maintenance-law-2020.html {"rate":"7"}
levy.urban_maintenance_county_town - 2021-09-01 - cn-urban-maintenance-law-2020.html {"rate":"5"}
levy.urban_maintenance_other - 2021-09-01 - cn-urban-maintenance-law-2020.html {"rate":"1"}
levy.education - 2005-10-01 - cn-2005-448.html {"rate":"3"}
levy.local_education CN-JS 2011-02-01 - cn-js-2011-3.html {"rate":"2"}
levy.local_education CN-HL 2011-02-01 - cn-hl-2011-13.html {"rate":"2"}
levy.local_education CN-HN 2011-02-01 - cn-hn-2011-5.html {"rate":"2"}
levy.local_education CN-GD 2011-01-01 - cn-gd-2011-10.html {"rate":"2"}
levy.stamp_loan - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.005"}
levy.stamp_financing_lease - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.005"}
levy.stamp_sale - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.03"}
levy.stamp_contracting - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.03"}
levy.stamp_construction - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.03"}
levy.stamp_transport - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.03"}
levy.stamp_technology - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.03"}
levy.stamp_lease - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.1"}
levy.stamp_custody - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.1"}
levy.stamp_warehousing - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.1"}
levy.stamp_property_insurance - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.1"}
levy.stamp_land_use_transfer - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.05"}
levy.stamp_property_transfer - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.05"}
levy.stamp_equity_transfer - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.05"}
levy.stamp_ip_transfer - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.03"}
levy.stamp_business_books - 2022-07-01 - cn-stamp-law-2021.pdf {"rate":"0.025"}
levy.stamp_securities - 2022-07-01 2023-08-28 cn-stamp-law-2021.pdf {"rate":"0.1"}
levy.stamp_securities - 2023-08-28 - cn-stamp-law-2021.pdf,cn-2023-39.html {"rate":"0.1","share":"50"}
cit.standard - 2008-01-01 - cn-cit-law-2007.html {"rate":"25"}
cit.high_tech - 2008-01-01 - cn-cit-law-2007.html {"rate":"15"}
cit.small_low_profit - 2023-01-01 2028-01-01 cn-cit-law-2007.html,cn-2023-12.html {"rate":"20","share":"25","threshold":"3000000"}
relief.small_business - 2023-01-01 2028-01-01 cn-2023-12.html {"share":"50","levies":["urban_maintenance_city","urban_maintenance_county_town","urban_maintenance_other","education","local_education","stamp_loan","stamp_financing_lease","stamp_sale","stamp_contracting","stamp_construction","stamp_transport","stamp_technology","stamp_lease","stamp_custody","stamp_warehousing","stamp_property_insurance","stamp_land_use_transfer","stamp_property_transfer","stamp_equity_transfer","stamp_ip_transfer","stamp_business_books"]}
`,
}
