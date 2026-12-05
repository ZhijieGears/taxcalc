package data

// esRules transcribes Spain's rules. Impuesto sobre el Valor Añadido: the rates of Ley 37/1992 artículos 90 y 91 as
// Real Decreto-ley 20/2012 artículo 23 set them from 2012-09-01; the temporary rates of later decrees for some goods
// (Real Decreto-ley 20/2022 and its extensions) are not transcribed.
var esRules = countryRules{
	sources: []source{
		{"es-rdl-20-2012.html", "https://www.boe.es/buscar/doc.php?id=BOE-A-2012-9364", "Real Decreto-ley 20/2012", "Real Decreto-ley 20/2012, de 13 de julio, artículo 23 (BOE-A-2012-9364)"},
	},
	rules: `
vat.general - 2012-09-01 - es-rdl-20-2012.html {"rate":"21"}
vat.reduced - 2012-09-01 - es-rdl-20-2012.html {"rate":"10"}
vat.super_reduced - 2012-09-01 - es-rdl-20-2012.html {"rate":"4"}
`,
}
