import assert from 'node:assert/strict';
import { test } from 'node:test';

import { conditionsOf, holds } from '../src/conditions.ts';

const form = [
    { name: 'tier' },
    { name: 'notes', when: { field: 'tier', values: ['pro'] } },
    { name: 'color', when: { field: 'notes', values: ['open'] } },
];
const shows = (name, values) => conditionsOf(form.find((f) => f.name === name), form).every((c) => holds(c, values[c.field]));

test('a field behind a hidden field is hidden with it', () => {
    assert.equal(shows('tier', {}), true);
    assert.equal(shows('color', { tier: 'pro', notes: 'open' }), true);
    assert.equal(shows('color', { tier: 'free', notes: 'open' }), false);
    assert.equal(shows('color', { tier: 'pro', notes: 'shut' }), false);
});

test('a condition on nothing, and on one value of a list', () => {
    const list = [
        { name: 'extras', type: 'checkbox_list' },
        { name: 'pool', when: { field: 'extras', values: ['heated'] } },
        { name: 'why', when: { field: 'extras', values: [''] } },
        { name: 'kind_id', type: 'belongs_to' },
        { name: 'guest', when: { field: 'kind_id', values: [''] } },
    ];
    const shown = (name, value) => conditionsOf(list.find((f) => f.name === name), list).every((c) => holds(c, value));
    // As ticked, and as the record stores it.
    for (const ticked of [['wifi', 'heated'], '["wifi","heated"]']) {
        assert.equal(shown('pool', ticked), true);
        assert.equal(shown('why', ticked), false);
    }
    for (const none of [[], '', '[]', null, undefined]) {
        assert.equal(shown('pool', none), false);
        assert.equal(shown('why', none), true);
    }
    assert.equal(shown('guest', null), true);
    assert.equal(shown('guest', ''), true);
    assert.equal(shown('guest', 5), false);
});

test('a condition on a field the user does not have is asked alone', () => {
    const when = { field: 'gone', values: [true] };
    assert.deepEqual(conditionsOf({ name: 'x', when }, form), [when]);
    assert.equal(holds(when, 'true'), true);
    assert.equal(holds(when, undefined), false);
});
