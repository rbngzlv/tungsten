import { locale } from './i18n';

const format = new Intl.NumberFormat(locale);

// formatNumber writes a number as the user's language does: "1,250.5". An
// exact one (a numeric.Decimal) arrives as text and is given to Intl as
// text, which keeps the digits a JavaScript number has no room for. Text
// that is no plain number, "007" too, stays as it is.
export function formatNumber(value: unknown): string {
    if (typeof value === 'number') return format.format(value);
    const text = String(value);
    return /^-?(0|[1-9]\d*)(\.\d+)?$/.test(text) ? format.format(text as unknown as number) : text;
}

// decimalMark is the one the user's language writes: "," in Turkish, "." in
// English.
export const decimalMark = format.formatToParts(1.5).some((p) => p.type === 'decimal' && p.value === ',') ? ',' : '.';

const grouped = String.raw`[1-9]\d{0,2}`;
const spaced = new RegExp(String.raw`^([+-]?)(${grouped}(?:([\s'\u2019\u066c])\d{3})(?:\3\d{3})*)(?:[.,](\d*))?$`);
const both = new RegExp(String.raw`^([+-]?)(${grouped}(?:([.,])\d{3})(?:\3\d{3})*)(?!\3)[.,](\d*)$`);
const thousands = new RegExp(String.raw`^([+-]?)(${grouped}(?:([.,])\d{3})(?:\3\d{3})*)$`);
const plain = /^([+-]?)(\d*)(?:[.,](\d*))?$/;

// typedNumber is a number as people write one, "1.250,5" in Turkish, as the
// form keeps it and the server reads it: "1250.5". The language's own mark
// is the decimal one; the other one is too, as "12.5" typed on a number pad,
// unless it stands where thousands are set apart: "25.000" is twenty-five
// thousand in Turkish, and 25 in English. Text that is no number goes as it
// is, for the server to refuse.
export function typedNumber(text: string, mark = decimalMark): string {
    // Arabic and Persian keyboards type their own digits and decimal mark.
    const s = text.replace(/[\u200e\u200f\u061c]/g, '').trim() // marks that only set the direction
        .replace(/[\u0660-\u0669]/g, (d) => String(d.charCodeAt(0) - 0x0660))
        .replace(/[\u06f0-\u06f9]/g, (d) => String(d.charCodeAt(0) - 0x06f0))
        .replace(/\u066b/g, mark);
    const written = (sign: string, whole: string, part?: string) =>
        (sign === '-' ? '-' : '') + (whole.replace(/\D/g, '') || '0') + (part ? `.${part}` : '');

    let m = spaced.exec(s) ?? both.exec(s);
    if (m) return written(m[1], m[2], m[4]);
    m = thousands.exec(s);
    if (m && (m[3] !== mark || m[2].split(mark).length > 2)) return written(m[1], m[2]);
    m = plain.exec(s);
    if (m && (m[2] || m[3])) return written(m[1], m[2], m[3]);
    return s;
}

// numberText is a number as an input shows it for editing, "1250,5" in
// Turkish: typedNumber reads it back as the same number.
export function numberText(value: unknown, mark = decimalMark): string {
    const s = value === null || value === undefined ? '' : String(value);
    return /^-?\d+\.\d+$/.test(s) ? s.replace('.', mark) : s;
}

// isNumber reports whether s is a plain number, as typedNumber writes one.
export const isNumber = (s: string) => /^-?\d+(\.\d+)?$/.test(s);
