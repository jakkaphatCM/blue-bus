export const LOCALES = ["th", "en"] as const;

export type Locale = (typeof LOCALES)[number];

export const DEFAULT_LOCALE: Locale = "th";

/** Cookie that holds the visitor's locale (D11: no locale in the URL). */
export const LOCALE_COOKIE = "NEXT_LOCALE";

function isLocale(value: string): value is Locale {
  return (LOCALES as readonly string[]).includes(value);
}

/** Maps a raw cookie value to a supported locale, falling back to Thai. */
export function resolveLocale(value: string | undefined): Locale {
  return value !== undefined && isLocale(value) ? value : DEFAULT_LOCALE;
}
