"use client";

import { useRouter } from "next/navigation";
import { useSession } from "next-auth/react";
import { useLocale, useTranslations } from "next-intl";
import { useEffect, useId, useRef, useState } from "react";
import { localeCookieString } from "@/i18n/locale-cookie";
import { LOCALES, type Locale } from "@/i18n/locales";
import { isSignedIn } from "@/features/auth/server";
import { cn } from "@/lib/utils";
import { useSetLanguage } from "../api/profile-api";

function isLocale(value: string): value is Locale {
  return (LOCALES as readonly string[]).includes(value);
}

function Icon({ paths, className }: { paths: string[]; className: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={cn("flex-none", className)}
    >
      {paths.map((d) => (
        <path key={d} d={d} />
      ))}
    </svg>
  );
}

/** A globe: meridian ellipse, equator and the outline. */
const GLOBE_PATHS = [
  "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z",
  "M3 12h18",
  "M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18",
];
const CHEVRON_PATHS = ["M6 9l6 6 6-6"];
const CHECK_PATHS = ["M5 12l5 5L20 7"];

/**
 * Header language control (a disclosure menu). Choosing a language writes the
 * locale cookie and refreshes the page at once; a signed-in user's choice is
 * also saved to the account, best effort (the page language never waits on it).
 */
export function LanguageSwitcher() {
  const t = useTranslations("language");
  const rawLocale = useLocale();
  const current: Locale = isLocale(rawLocale) ? rawLocale : "th";
  const router = useRouter();
  const { data: session, update } = useSession();
  const { mutateAsync } = useSetLanguage();
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const menuId = useId();
  // The language last chosen: `current` lags until the refresh lands.
  const pendingLocale = useRef<Locale | null>(null);

  useEffect(() => {
    pendingLocale.current = null;
  }, [current]);

  useEffect(() => {
    if (!open) return;
    const onPointerDown = (event: PointerEvent) => {
      if (!rootRef.current?.contains(event.target as Node)) setOpen(false);
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setOpen(false);
        buttonRef.current?.focus();
      }
    };
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  const choose = async (next: Locale) => {
    setOpen(false);
    buttonRef.current?.focus();
    if (next === (pendingLocale.current ?? current)) return;
    pendingLocale.current = next;
    document.cookie = localeCookieString(next);
    router.refresh();
    if (!isSignedIn(session)) return;
    try {
      await mutateAsync(next);
      await update({ language: next });
    } catch (error) {
      console.warn("language save failed", error);
    }
  };

  return (
    <div ref={rootRef} className="relative">
      <button
        ref={buttonRef}
        type="button"
        aria-label={t("switcher.label")}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        onClick={() => {
          setOpen((value) => !value);
        }}
        className="flex min-h-touch min-w-touch items-center justify-center gap-1.5 rounded-full px-2.5 text-sm text-ink hover:bg-page focus-visible:outline-2 focus-visible:outline-brand"
      >
        <Icon paths={GLOBE_PATHS} className="size-4" />
        <span className="hidden lg:inline">{t(`names.${current}`)}</span>
        <Icon paths={CHEVRON_PATHS} className="hidden size-3.5 lg:block" />
      </button>

      {open ? (
        <div
          id={menuId}
          role="menu"
          aria-label={t("switcher.label")}
          className="absolute top-[calc(100%+0.25rem)] right-0 z-10 flex w-40 flex-col rounded-xl border border-line bg-surface p-1.5 shadow-lg"
        >
          {LOCALES.map((locale) => (
            <button
              key={locale}
              type="button"
              role="menuitemradio"
              aria-checked={locale === current}
              onClick={() => void choose(locale)}
              className="flex min-h-touch items-center justify-between gap-2 rounded-lg px-3 text-left text-sm text-ink hover:bg-page"
            >
              {t(`names.${locale}`)}
              {locale === current ? <Icon paths={CHECK_PATHS} className="size-4" /> : null}
            </button>
          ))}
        </div>
      ) : null}
    </div>
  );
}
