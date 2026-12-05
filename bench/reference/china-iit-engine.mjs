// Runs china-iit-engine 1.0.0 (npm pack china-iit-engine@1.0.0, unpacked; node china-iit-engine.mjs <package dir>)
// on the cases of tests/cases it has a function for, and prints its tax beside the expected one per case: the
// differential reference of launchpad docs/platform/gears.md section 2.3.
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';

const { calculateAnnualIITFromTaxable, calculateAnnualOneOffBonusIIT } = await import(
  pathToFileURL(join(process.argv[2], 'dist', 'esm', 'index.js')).href);

const cases = (f) => JSON.parse(readFileSync(new URL(`../../tests/cases/${f}`, import.meta.url))).cases;
let same = 0;
let total = 0;
const report = (file, c, got, want) => {
  total++;
  const ok = Number(got).toFixed(2) === want;
  if (ok) same++;
  console.log(`${ok ? 'same' : 'diff'}\t${file}\t${c.note}\tgot ${got}\twant ${want}`);
};
for (const c of cases('withhold-income-tax.json')) {
  if (!c.valid) continue;
  const it = c.item;
  if (it.income_type === 'wages') {
    const cum = Math.max(0, calculateAnnualIITFromTaxable(Number(c.taxable_income)).iit - Number(it.reliefs ?? 0));
    report('withhold', c, Math.max(0, cum - Number(it.withheld ?? 0)), c.tax);
  } else if (it.income_type === 'annual_bonus') {
    report('withhold', c, calculateAnnualOneOffBonusIIT(Number(it.income)).bonusIIT, c.tax);
  }
}
for (const c of cases('assess-income-tax.json')) {
  if (!c.valid) continue;
  const tax = Math.max(0, calculateAnnualIITFromTaxable(Number(c.taxable_income)).iit - Number(c.item.reliefs ?? 0));
  report('annual', c, tax, c.tax);
}
console.log(`cases ${same}/${total}`);
