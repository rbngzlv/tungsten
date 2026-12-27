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
