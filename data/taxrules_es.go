package data

// esRules transcribes Spain's rules. Impuesto sobre el Valor Añadido: the rates of Ley 37/1992 artículos 90 y 91 as
// Real Decreto-ley 20/2012 artículo 23 set them from 2012-09-01; the temporary rates of later decrees for some goods
// (Real Decreto-ley 20/2022 and its extensions) are not transcribed. Seguridad Social, Régimen General: the yearly
// Orden de cotización (Orden PJC/178/2025 for 2025, Orden PJC/297/2026 for 2026): the bases of artículo 3, the rates
// of artículo 4 (contingencias comunes, mecanismo de equidad intergeneracional, cotización adicional de solidaridad)
// and of artículo 33 (desempleo, Fondo de Garantía Salarial, formación profesional); the special systems, the
// self-employed and the years before 2025 are not transcribed.
//
// covers is the last day of the year of the latest Orden de cotización transcribed (Orden PJC/297/2026: "para el
// ejercicio 2026").
var esRules = countryRules{
	covers:  "2026-12-31",
	updates: "P1Y",
	sources: []source{
		{"es-orden-2025.html", "https://www.boe.es/buscar/doc.php?id=BOE-A-2025-3780", "Orden PJC/178/2025", "Orden PJC/178/2025, de 25 de febrero, normas legales de cotización a la Seguridad Social para 2025 (BOE-A-2025-3780)"},
		{"es-orden-2026.html", "https://www.boe.es/buscar/doc.php?id=BOE-A-2026-7296", "Orden PJC/297/2026", "Orden PJC/297/2026, de 30 de marzo, normas legales de cotización a la Seguridad Social para 2026 (BOE-A-2026-7296)"},
		{"es-rdl-20-2012.html", "https://www.boe.es/buscar/doc.php?id=BOE-A-2012-9364", "Real Decreto-ley 20/2012", "Real Decreto-ley 20/2012, de 13 de julio, artículo 23 (BOE-A-2012-9364)"},
	},
	rules: `
vat.general - 2012-09-01 - es-rdl-20-2012.html {"rate":"21"}
vat.reduced - 2012-09-01 - es-rdl-20-2012.html {"rate":"10"}
vat.super_reduced - 2012-09-01 - es-rdl-20-2012.html {"rate":"4"}
ss.general.base_group_1 - 2025-01-01 2026-01-01 es-orden-2025.html {"min":"1929.00","max":"4909.50"}
ss.general.base_group_2 - 2025-01-01 2026-01-01 es-orden-2025.html {"min":"1599.60","max":"4909.50"}
ss.general.base_group_3 - 2025-01-01 2026-01-01 es-orden-2025.html {"min":"1391.70","max":"4909.50"}
ss.general.base_group_4 - 2025-01-01 2026-01-01 es-orden-2025.html {"min":"1381.20","max":"4909.50"}
ss.general.base_group_5 - 2025-01-01 2026-01-01 es-orden-2025.html {"min":"1381.20","max":"4909.50"}
ss.general.base_group_6 - 2025-01-01 2026-01-01 es-orden-2025.html {"min":"1381.20","max":"4909.50"}
ss.general.base_group_7 - 2025-01-01 2026-01-01 es-orden-2025.html {"min":"1381.20","max":"4909.50"}
ss.general.base_group_8 - 2025-01-01 2026-01-01 es-orden-2025.html {"min_daily":"46.04","max_daily":"163.65"}
ss.general.base_group_9 - 2025-01-01 2026-01-01 es-orden-2025.html {"min_daily":"46.04","max_daily":"163.65"}
ss.general.base_group_10 - 2025-01-01 2026-01-01 es-orden-2025.html {"min_daily":"46.04","max_daily":"163.65"}
ss.general.base_group_11 - 2025-01-01 2026-01-01 es-orden-2025.html {"min_daily":"46.04","max_daily":"163.65"}
ss.general.professional_base - 2025-01-01 2026-01-01 es-orden-2025.html {"min":"1381.20","max":"4909.50"}
ss.general.common - 2025-01-01 2026-01-01 es-orden-2025.html {"employer":"23.60","employee":"4.70"}
ss.general.intergenerational_equity - 2025-01-01 2026-01-01 es-orden-2025.html {"employer":"0.67","employee":"0.13"}
ss.general.unemployment_indefinite - 2025-01-01 2026-01-01 es-orden-2025.html {"employer":"5.5","employee":"1.55"}
ss.general.unemployment_temporary - 2025-01-01 2026-01-01 es-orden-2025.html {"employer":"6.70","employee":"1.60"}
ss.general.wage_guarantee - 2025-01-01 2026-01-01 es-orden-2025.html {"employer":"0.20"}
ss.general.training - 2025-01-01 2026-01-01 es-orden-2025.html {"employer":"0.60","employee":"0.10"}
ss.general.solidarity - 2025-01-01 2026-01-01 es-orden-2025.html {"tranches":[{"over":"4909.50","employer":"0.77","employee":"0.15"},{"over":"5400.45","employer":"0.83","employee":"0.17"},{"over":"7364.25","employer":"0.98","employee":"0.19"}]}
ss.general.base_group_1 - 2026-01-01 - es-orden-2026.html {"min":"1989.30","max":"5101.20"}
ss.general.base_group_2 - 2026-01-01 - es-orden-2026.html {"min":"1649.70","max":"5101.20"}
ss.general.base_group_3 - 2026-01-01 - es-orden-2026.html {"min":"1435.20","max":"5101.20"}
ss.general.base_group_4 - 2026-01-01 - es-orden-2026.html {"min":"1424.40","max":"5101.20"}
ss.general.base_group_5 - 2026-01-01 - es-orden-2026.html {"min":"1424.40","max":"5101.20"}
ss.general.base_group_6 - 2026-01-01 - es-orden-2026.html {"min":"1424.40","max":"5101.20"}
ss.general.base_group_7 - 2026-01-01 - es-orden-2026.html {"min":"1424.40","max":"5101.20"}
ss.general.base_group_8 - 2026-01-01 - es-orden-2026.html {"min_daily":"47.48","max_daily":"170.04"}
ss.general.base_group_9 - 2026-01-01 - es-orden-2026.html {"min_daily":"47.48","max_daily":"170.04"}
ss.general.base_group_10 - 2026-01-01 - es-orden-2026.html {"min_daily":"47.48","max_daily":"170.04"}
ss.general.base_group_11 - 2026-01-01 - es-orden-2026.html {"min_daily":"47.48","max_daily":"170.04"}
ss.general.professional_base - 2026-01-01 - es-orden-2026.html {"min":"1424.40","max":"5101.20"}
ss.general.common - 2026-01-01 - es-orden-2026.html {"employer":"23.60","employee":"4.70"}
ss.general.intergenerational_equity - 2026-01-01 - es-orden-2026.html {"employer":"0.75","employee":"0.15"}
ss.general.unemployment_indefinite - 2026-01-01 - es-orden-2026.html {"employer":"5.5","employee":"1.55"}
ss.general.unemployment_temporary - 2026-01-01 - es-orden-2026.html {"employer":"6.70","employee":"1.60"}
ss.general.wage_guarantee - 2026-01-01 - es-orden-2026.html {"employer":"0.20"}
ss.general.training - 2026-01-01 - es-orden-2026.html {"employer":"0.60","employee":"0.10"}
ss.general.solidarity - 2026-01-01 - es-orden-2026.html {"tranches":[{"over":"5101.20","employer":"0.96","employee":"0.19"},{"over":"5611.32","employer":"1.04","employee":"0.21"},{"over":"7651.80","employer":"1.22","employee":"0.24"}]}
`,
}
