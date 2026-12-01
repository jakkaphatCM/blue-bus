import { type ReactNode } from "react";
import { IBM_Plex_Sans_Thai } from "next/font/google";
import Link from "next/link";
import { NextIntlClientProvider } from "next-intl";
import { getLocale, getTranslations } from "next-intl/server";
import { UserMenu } from "@/features/auth";
import { Providers } from "./providers";
import "./globals.css";

const plexThai = IBM_Plex_Sans_Thai({
  subsets: ["thai", "latin"],
  weight: ["400", "500", "600", "700"],
  variable: "--font-plex-thai",
  display: "swap",
});

export async function generateMetadata() {
  const t = await getTranslations();
  const appName = t("common.appName");
  return {
    title: { default: appName, template: `%s — ${appName}` },
    description: t("home.tagline"),
  };
}

async function SiteHeader() {
  const t = await getTranslations("common");
  return (
    <header className="border-b border-line bg-surface">
      <div className="mx-auto flex h-header max-w-5xl items-center justify-between px-5">
        <Link
          href="/"
          className="flex items-center gap-2 text-lg font-bold text-ink hover:text-ink hover:no-underline"
        >
          <svg
            width="28"
            height="28"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
            className="text-brand"
          >
            <rect x="4" y="3" width="16" height="14" rx="3" />
            <path d="M4 11h16" />
            <circle cx="8" cy="20" r="1.5" />
            <circle cx="16" cy="20" r="1.5" />
          </svg>
          {t("appName")}
        </Link>
        <UserMenu />
      </div>
    </header>
  );
}

export async function RootLayout({ children }: { children: ReactNode }) {
  // Locale comes from the NEXT_LOCALE cookie via src/i18n/request.ts (D11).
  const locale = await getLocale();
  return (
    <html lang={locale} className={plexThai.variable}>
      <body className="flex min-h-dvh flex-col bg-page font-sans text-ink antialiased">
        <NextIntlClientProvider>
          <Providers>
            <SiteHeader />
            {children}
          </Providers>
        </NextIntlClientProvider>
      </body>
    </html>
  );
}

// Next.js requires route files as default exports — the one sanctioned
// exception to the named-exports rule (see eslint.config.js carve-out).
export default RootLayout;
