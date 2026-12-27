// When a VisibleWhen field shows. The server applies the same rules (form.go).
import type { FieldSpec } from './api';
import { tagsOf } from './lists';

// list: the field looked at holds several values, any of which will do.
export type Condition = NonNullable<FieldSpec['when']> & { list?: true };

// holds compares as text; nothing, an empty list included, is ''.
export function holds(c: Condition, value: unknown): boolean {
    const list = c.list ? tagsOf(value) : [];
    const held = list.length ? list : [c.list ? '' : String(value ?? '')];
    return c.values.some((v) => held.includes(String(v ?? '')));
}

// conditionsOf lists what must hold for a field to show: its VisibleWhen,
// and that of the field it looks at, which is no answer while it is hidden.
export function conditionsOf(field: FieldSpec, form: FieldSpec[]): Condition[] {
    const out: Condition[] = [];
    for (let f: FieldSpec | undefined = field; f?.when && out.length < form.length; ) {
        const when: Condition = f.when;
        f = form.find((x) => x.name === when.field);
        out.push(f?.type === 'checkbox_list' || f?.type === 'tags' ? { ...when, list: true } : when);
    }
    return out;
}
