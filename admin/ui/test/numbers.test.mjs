import assert from 'node:assert/strict';
import { readdirSync } from 'node:fs';
import { test } from 'node:test';

import { formatNumber, formatTotal, numberText, typedNumber } from '../src/numbers.ts';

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
    const cases = [[1250.5, '1,250.5'], ['1250.50', '1,250.5'], ['-0.125', '-0.125'], ['0', '0'], ['12345678901234567.89', '12,345,678,901,234,567.89'], ['0.0725', '0.0725'], ['42.69650634', '42.69650634'], ['9999999999.9999', '9,999,999,999.9999'], [0.0725, '0.073'], [0.1 + 0.2, '0.3'], ['007', '007'], ['1e5', '1e5'], ['', '']];
    for (const [value, want] of cases) assert.equal(formatNumber(value), want, String(value));
});

// The foot of a list of invoices said 66,704,813.1 for 66,704,813.06.
test('a total is written to its last cent', () => {
    for (const [value, of, exact, want] of [
        [66704813.06, 'sum', true, '66,704,813.06'], [66704813.060000001, 'sum', true, '66,704,813.06'], [0.1 + 0.2, 'sum', true, '0.3'],
        [1234.0725, 'sum', true, '1,234.0725'], [1250, 'sum', true, '1,250'], [1234.5678, 'sum', false, '1,234.568'], [0.1 + 0.2, 'sum', false, '0.3'],
        [264077.14316, 'avg', true, '264,077.14'], [4.25, 'avg', false, '4.25'], [0.0725, 'avg', true, '0.0725'], [-0.33333, 'avg', false, '-0.3333'], [12, 'avg', false, '12'],
    ]) assert.equal(formatTotal(value, of, exact), want, `${value} ${of}`);
});

// "25.000" typed in a Turkish panel was saved as 25, and said "Saved".
test('a typed number is read as the user\'s language writes it', () => {
    const cases = [
        // typed, in Turkish, in English
        ['25.000', '25000', '25.000'],
        ['25,000', '25.000', '25000'],
        ['1.250.000', '1250000', '1250000'],
        ['1,250,000', '1250000', '1250000'],
        ['1.250,50', '1250.50', '1250.50'],
        ['1,250.50', '1250.50', '1250.50'],
        ['1.000.000,5', '1000000.5', '1000000.5'],
        ['12,5', '12.5', '12.5'],
        ['12.5', '12.5', '12.5'],
        ['0.125', '0.125', '0.125'],
        ['0,0725', '0.0725', '0.0725'],
        ['1234.567', '1234.567', '1234.567'],
        ['-25.000', '-25000', '-25.000'],
        ['+5', '5', '5'],
        [',5', '0.5', '0.5'],
        ['5,', '5', '5'],
        ['25 000', '25000', '25000'],
        ['25\u202f000,5', '25000.5', '25000.5'],
        ["1'250.5", '1250.5', '1250.5'],
        [' 7 ', '7', '7'],
        ['007', '007', '007'],
        ['\u0661\u0662\u066b\u0665', '12.5', '12.5'],
        ['\u0661\u066c\u0662\u0665\u0660', '1250', '1250'],
        ['', '', ''],
        // Nothing to guess here: the server refuses these.
        ['abc', 'abc', 'abc'], ['12.50.00', '12.50.00', '12.50.00'], ['1.25.000', '1.25.000', '1.25.000'],
        ['0.250.000', '0.250.000', '0.250.000'], ['12 5', '12 5', '12 5'], ['.', '.', '.'], ['-', '-', '-'], ['1.250 TL', '1.250 TL', '1.250 TL'],
    ];
    for (const [typed, tr, en] of cases) {
        assert.equal(typedNumber(typed, ','), tr, `${typed} in Turkish`);
        assert.equal(typedNumber(typed, '.'), en, `${typed} in English`);
    }
});

// A form saved untouched must not change what it holds: 480.447 kilos is
// shown as 480,447 in Turkish, not as the 480447 that "480.447" would be.
test('a number shown for editing is read back as it was', () => {
    for (const value of ['10000.00', '480.447', '0.0725', '-1.250', '99999999999999999.999', 1250.5, 480.447, 25000, 0, -3, 1e21, 1e-7, '', null, undefined, '007', 'abc'])
        for (const mark of [',', '.']) assert.equal(typedNumber(numberText(value, mark), mark), String(value ?? ''), `${value} with ${mark}`);
    assert.equal(numberText('480.447', ','), '480,447');
});
