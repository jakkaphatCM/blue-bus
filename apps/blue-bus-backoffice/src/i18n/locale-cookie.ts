import { LOCALE_COOKIE, type Locale } from "./locales";

/** Options of the locale cookie, shared by the server (`cookies().set`) and the browser. */
export const LOCALE_COOKIE_OPTIONS = {
  path: "/",
  maxAge: 31_536_000,
  sameSite: "lax",
} as const;

/** The locale cookie as a `document.cookie` assignment string. */
export function localeCookieString(locale: Locale): string {
  const { path, maxAge, sameSite } = LOCALE_COOKIE_OPTIONS;
  return `${LOCALE_COOKIE}=${locale}; path=${path}; max-age=${String(maxAge)}; samesite=${sameSite}`;
}
