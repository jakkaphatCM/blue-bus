import { type ReactNode } from "react";
import { IBM_Plex_Sans_Thai } from "next/font/google";
import { NextIntlClientProvider } from "next-intl";
import { getLocale, getTranslations } from "next-intl/server";
import { auth } from "@/auth";
import { Providers } from "./providers";
import "./globals.css";

// No metric-adjusted Arial fallback: glyphs Plex lacks (the arrow "→") then
// come from system-ui (the stack in globals.css), short as in the mockups,
// not from Arial's long arrow.
const plexThai = IBM_Plex_Sans_Thai({
  subsets: ["thai", "latin"],
  adjustFontFallback: false,
  weight: ["400", "500", "600", "700"],
  variable: "--font-plex-thai",
  display: "swap",
});

export async function generateMetadata() {
  const t = await getTranslations();
  const appName = t("common.appName");
  return {
    title: { default: appName, template: `%s — ${appName}` },
    description: t("common.tagline"),
  };
}

export async function RootLayout({ children }: { children: ReactNode }) {
  // Locale comes from the NEXT_LOCALE cookie via src/i18n/request.ts.
  const locale = await getLocale();
  // Seeds the client session so the first queries carry the token.
  const session = await auth();
  return (
    <html lang={locale} className={plexThai.variable}>
      <body className="flex min-h-dvh flex-col bg-page font-sans text-ink antialiased">
        <NextIntlClientProvider>
          <Providers session={session}>{children}</Providers>
        </NextIntlClientProvider>
      </body>
    </html>
  );
}

// Next.js requires route files as default exports — the one sanctioned
// exception to the named-exports rule (see eslint.config.js carve-out).
export default RootLayout;
