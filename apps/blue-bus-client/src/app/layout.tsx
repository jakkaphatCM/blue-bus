import { type ReactNode } from "react";
import { NextIntlClientProvider } from "next-intl";
import { getLocale, getTranslations } from "next-intl/server";
import { Providers } from "./providers";
import "./globals.css";

export async function generateMetadata() {
  const t = await getTranslations();
  return { title: t("common.appName"), description: t("home.tagline") };
}

export async function RootLayout({ children }: { children: ReactNode }) {
  // Locale comes from the NEXT_LOCALE cookie via src/i18n/request.ts (D11).
  const locale = await getLocale();
  return (
    <html lang={locale}>
      <body>
        <NextIntlClientProvider>
          <Providers>{children}</Providers>
        </NextIntlClientProvider>
      </body>
    </html>
  );
}

// Next.js requires route files as default exports — the one sanctioned
// exception to the named-exports rule (see eslint.config.js carve-out).
export default RootLayout;
