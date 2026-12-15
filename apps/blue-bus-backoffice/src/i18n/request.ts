import { cookies } from "next/headers";
import { getRequestConfig } from "next-intl/server";
import { LOCALE_COOKIE, resolveLocale } from "./locales";

interface MessagesModule {
  default: Record<string, unknown>;
}

// next-intl "without i18n routing": the locale comes from the bluebus-bo.locale
// cookie, never from the URL (D11).
// next-intl loads this file through the plugin in next.config.ts and requires
// a default export (eslint.config.js carve-out).
export default getRequestConfig(async () => {
  const store = await cookies();
  const locale = resolveLocale(store.get(LOCALE_COOKIE)?.value);
  const messages = ((await import(`../../messages/${locale}.json`)) as MessagesModule).default;
  return { locale, messages };
});
