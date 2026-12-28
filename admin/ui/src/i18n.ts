// Interface text, one file per language in ./locales. English is the base:
// every other language has each of its keys (Dict), so a key added to
// English fails the build until each language has it.

import { match as matchTag } from './language';
import { ar } from './locales/ar';
import { ca } from './locales/ca';
import { de } from './locales/de';
import { en, type Dict } from './locales/en';
import { es } from './locales/es';
import { fr } from './locales/fr';
import { ptBR } from './locales/pt-BR';
import { tr } from './locales/tr';

// allLanguages are the panel's own languages, each with its name in itself
// for the user menu.
const allLanguages = [
    { code: 'en', name: 'English', dict: en },
    { code: 'ar', name: 'العربية', dict: ar },
    { code: 'ca', name: 'Català', dict: ca },
    { code: 'de', name: 'Deutsch', dict: de },
    { code: 'es', name: 'Español', dict: es },
    { code: 'fr', name: 'Français', dict: fr },
    { code: 'pt-BR', name: 'Português (Brasil)', dict: ptBR },
    { code: 'tr', name: 'Türkçe', dict: tr },
] as const;

export type Locale = (typeof allLanguages)[number]['code'];

const page = document.getElementById('admin')?.dataset;

// languages are the ones the panel offers its users: those in the page's
// data-languages, or all of them when the page does not say.
const offered = page?.languages ? page.languages.split(',').map((code) => code.trim()).filter(Boolean) : [];
export const languages = offered.length > 0 ? allLanguages.filter((l) => offered.includes(l.code)) : allLanguages;

const codes = languages.map((l) => l.code);
const match = (tag: string | null | undefined) => matchTag(tag, codes);

// The server picks the language, so that its own words are in it too, and
// the page carries it: the user's pick from the user menu (a cookie), else
// Config.Locale, else the app's own language.
export const locale: Locale = match(page?.locale) ?? languages[0]?.code ?? 'en';

// remember keeps the user's pick for a year in the cookie the server reads
// (localeCookie in locale.go), on the panel's own path.
function remember(next: Locale) {
    document.cookie = `admin_locale=${next}; path=${page?.path || '/'}; max-age=${365 * 24 * 60 * 60}; samesite=lax`;
}

export function setLocale(next: Locale) {
    remember(next);
    window.location.reload();
}

// A pick made before the server knew of it is in localStorage: it moves to
// the cookie once. Removed first, so that a browser without cookies does not
// reload for ever.
try {
    const old = match(localStorage.getItem('admin:locale'));
    localStorage.removeItem('admin:locale');
    if (old && !document.cookie.includes('admin_locale=')) {
        remember(old);
        if (old !== locale) window.location.reload();
    }
} catch {
    // Without storage there is no old pick.
}

const words: Dict = languages.find((l) => l.code === locale)!.dict;

// A limit in a message is written as the language writes numbers, every
// digit of it: a column's own is a long one, "99,999,999.99".
const limit = new Intl.NumberFormat(locale, { maximumFractionDigits: 20 });
export const t: Dict = {
    ...words,
    rule: (rule, value) => words.rule(rule, (rule === 'max' || rule === 'min') && /^-?\d+(\.\d+)?$/.test(String(value)) ? limit.format(value as number) : value),
};

// dir is the language's writing direction: Arabic reads right to left.
export const dir: 'ltr' | 'rtl' = locale === 'ar' ? 'rtl' : 'ltr';
