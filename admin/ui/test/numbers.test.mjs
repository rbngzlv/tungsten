import assert from 'node:assert/strict';
import { readdirSync } from 'node:fs';
import { test } from 'node:test';

import { formatNumber } from '../src/numbers.ts';

// The number of a list's records stands over the list and under it: "9.040
// kayıt" beside "1–25 / 9040" reads as two numbers.
test('every language writes a list\'s total one way', async () => {
    const files = readdirSync(new URL('../src/locales/', import.meta.url)).filter((f) => f.endsWith('.ts'));
    assert.ok(files.length >= 7, files.join());
    for (const file of files) {
        const [t] = Object.values(await import(`../src/locales/${file}`));
        const total = t.records(12040).match(/[\p{Nd}][\p{Nd}\p{P}\p{Zs}]*[\p{Nd}]/u)?.[0];
        assert.ok(total && total.length === 6, `${file}: ${t.records(12040)}`);
        assert.ok(t.showing(12001, 12025, 12040).includes(total), `${file}: ${t.showing(12001, 12025, 12040)}, and over the list ${total}`);
    }
});

// An exact number comes as text, with digits a float has no room for.
test('a number is written alike as a number and as text', () => {
    const cases = [[1250.5, '1,250.5'], ['1250.50', '1,250.5'], ['-0.125', '-0.125'], ['0', '0'], ['12345678901234567.89', '12,345,678,901,234,567.89'], ['007', '007'], ['1e5', '1e5'], ['', '']];
    for (const [value, want] of cases) assert.equal(formatNumber(value), want, String(value));
});
