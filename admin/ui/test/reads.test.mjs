import assert from 'node:assert/strict';
import { test } from 'node:test';

import { askAgain, changeSession, read } from '../src/reads.ts';

// A request is answered when the test says so.
function request() {
    const r = { asked: 0, dropped: 0 };
    r.ask = (signal) =>
        new Promise((resolve, reject) => {
            r.asked++;
            r.answer = resolve;
            r.fail = reject;
            signal?.addEventListener('abort', () => {
                r.dropped++;
                reject(signal.reason);
            });
        });
    return r;
}
const settle = () => new Promise((resolve) => setTimeout(resolve, 2));

test('a read under way when the session changes is asked again afterwards, and none beside it', async () => {
    const list = request();
    const counts = request();
    const back = request();
    const rows = read(list.ask);
    await settle();
    const pressed = changeSession(() => back.ask());
    const number = read(counts.ask);
    await settle();
    assert.deepEqual([back.asked, list.dropped, list.asked, counts.asked], [1, 1, 1, 0]);

    back.answer('signed in');
    assert.equal(await pressed, 'signed in');
    await settle();
    assert.deepEqual([list.asked, counts.asked], [2, 1]);
    list.answer('rows');
    counts.answer(7);
    assert.deepEqual([await rows, await number], ['rows', 7]);
});

test('a change that fails says so, and the reads go on', async () => {
    const list = request();
    const back = request();
    const rows = read(list.ask);
    await settle();
    const pressed = assert.rejects(changeSession(() => back.ask()), /No\./);
    back.fail(new Error('No.'));
    await pressed;
    await settle();
    list.answer('rows');
    assert.equal(await rows, 'rows');
});

test('a dropped read is asked again at once when nothing else runs', async () => {
    const list = request();
    const rows = read(list.ask);
    await settle();
    askAgain();
    await settle();
    assert.deepEqual([list.asked, list.dropped], [2, 1]);
    list.answer('rows');
    assert.equal(await rows, 'rows');
});

test('a read that fails by itself is asked once', async () => {
    const list = request();
    const rows = assert.rejects(read(list.ask), /Gone\./);
    await settle();
    list.fail(new Error('Gone.'));
    await rows;
    await settle();
    assert.equal(list.asked, 1);
});
