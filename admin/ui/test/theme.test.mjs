import assert from 'node:assert/strict';
import { test } from 'node:test';

test('fixed appearance uses the app\'s theme and density and keeps the mode', async () => {
    const store = new Map([
        ['admin:mode', 'dark'],
        ['admin:theme', 'contrast'],
        ['admin:density', 'compact'],
    ]);
    globalThis.localStorage = {
        getItem: (k) => store.get(k) ?? null,
        setItem: (k, v) => store.set(k, String(v)),
        removeItem: (k) => store.delete(k),
    };
    const attrs = new Set();
    globalThis.document = {
        documentElement: {
            dataset: { defaultTheme: 'slate', defaultDensity: 'compact' },
            hasAttribute: (name) => attrs.has(name),
        },
    };

    const theme = await import('../src/theme.ts');
    assert.equal(theme.fixedAppearance(), false);
    assert.deepEqual(theme.storedAppearance(), { mode: 'dark', theme: 'contrast', density: 'compact' });

    attrs.add('data-fixed-appearance');
    assert.equal(theme.fixedAppearance(), true);
    assert.deepEqual(theme.storedAppearance(), { mode: 'dark', theme: 'slate', density: 'compact' });
});
