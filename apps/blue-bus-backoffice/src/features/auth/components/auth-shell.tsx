import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { BrandMark } from "@/components/brand-mark";
import { Phrases } from "@/components/phrases";

/** Desktop-only brand panel (mockup BoLogin): who the backoffice is for. */
function BrandPanel() {
  const t = useTranslations("auth.shell");
  return (
    <aside className="hidden bg-navy text-navy-foreground lg:sticky lg:top-0 lg:flex lg:h-dvh lg:w-5/12 lg:max-w-[560px] lg:flex-none lg:flex-col lg:justify-between lg:p-12 xl:p-14">
      <div className="flex items-center gap-2.5 text-xl font-bold">
        <BrandMark height={40} tone="light" />
        {t("brand")}
      </div>

      <div className="flex flex-col gap-3.5">
        {/* A <p>, not a heading: the page's h1 is the form title. */}
        <p className="text-title font-bold xl:text-display">
          <Phrases text={t("headline")} />
        </p>
        <p className="text-base leading-relaxed text-pretty text-navy-muted">
          <Phrases text={t("audience")} />
        </p>
      </div>

      <p className="text-caption text-navy-faint">{t("copyright")}</p>
    </aside>
  );
}

/** Mobile-only bar: the logo and app name above the single column. */
function MobileHeader({ language }: { language: ReactNode }) {
  const t = useTranslations("auth.shell");
  return (
    <header className="border-b border-line bg-surface lg:hidden">
      <div className="mx-auto flex h-header max-w-5xl items-center gap-2 px-5 text-lg font-bold">
        <BrandMark height={32} />
        {t("brand")}
        <div className="ml-auto text-base font-normal">{language}</div>
      </div>
    </header>
  );
}

/**
 * Layout for /login, /forgot-password and /reset-password. Below lg it is a
 * header over a single column; from lg it splits into the navy brand panel
 * on the left and the form on the right.
 */
export function AuthShell({ children, language }: { children: ReactNode; language: ReactNode }) {
  return (
    <div className="flex flex-1 flex-col lg:flex-row">
      <BrandPanel />
      <div className="flex min-w-0 flex-1 flex-col">
        <MobileHeader language={language} />
        <div className="hidden justify-end px-12 pt-6 lg:flex xl:px-14">{language}</div>
        {children}
      </div>
    </div>
  );
}
