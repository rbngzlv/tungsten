import assert from 'node:assert/strict';
import { test } from 'node:test';

test('the languages offered are those on the page, and an old pick outside them is ignored', async () => {
    const store = new Map([['admin:locale', 'es']]);
    let reloads = 0;
    globalThis.localStorage = {
        getItem: (k) => store.get(k) ?? null,
        setItem: (k, v) => store.set(k, String(v)),
        removeItem: (k) => store.delete(k),
    };
    globalThis.document = {
        cookie: '',
        getElementById: (id) => (id === 'admin' ? { dataset: { locale: 'ca', languages: 'ca,de', path: '/admin' } } : null),
    };
    globalThis.window = { location: { reload: () => { reloads++; } } };

    const i18n = await import('../src/i18n.ts');
    assert.deepEqual(i18n.languages.map((l) => l.code), ['ca', 'de']);
    assert.equal(i18n.locale, 'ca');
    assert.equal(store.has('admin:locale'), false);
    assert.equal(reloads, 0);
    assert.equal(globalThis.document.cookie, '');
});
