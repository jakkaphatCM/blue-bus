"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { signOut, useSession } from "next-auth/react";
import { useTranslations } from "next-intl";
import { useEffect, useId, useRef, useState } from "react";
import { clearCheckoutDraft } from "@/lib/checkout-draft-key";
import { isSignedIn } from "@/lib/session-state";
import { cn } from "@/lib/utils";

function initial(name: string): string {
  const first = name.trim().codePointAt(0);
  return first === undefined ? "" : String.fromCodePoint(first).toUpperCase();
}

function firstName(name: string): string {
  return name.trim().split(/\s+/)[0] ?? name;
}

/** An 18px line icon in the menu's style, drawn from its path strings. */
function MenuIcon({ paths }: { paths: string[] }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="size-4.5 flex-none"
    >
      {paths.map((d) => (
        <path key={d} d={d} />
      ))}
    </svg>
  );
}

/** A ticket with a perforation: "my bookings". */
const TICKET_PATHS = [
  "M4 7a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v2a2 2 0 0 0 0 4v2a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-2a2 2 0 0 0 0-4z",
  "M14 5v2M14 11v2M14 17v2",
];
/** A person: "my account". */
const USER_PATHS = ["M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8z", "M4 20a8 8 0 0 1 16 0"];
/** An arrow into a door: sign out. */
const LOGOUT_PATHS = ["M15 4h3a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-3", "M10 17l5-5-5-5M15 12H4"];

function SignedOutLinks() {
  const t = useTranslations("auth.userMenu");
  const pathname = usePathname();
  // Hide the link to the page the visitor is already on. A phone has room for
  // one link next to the logo: sign-in, whose page links to sign-up.
  return (
    <div className="flex items-center gap-1">
      {pathname !== "/login" ? (
        <Link
          href="/login"
          className="inline-flex min-h-touch items-center px-2.5 text-sm whitespace-nowrap"
        >
          {t("login")}
        </Link>
      ) : null}
      {pathname !== "/register" ? (
        <Link
          href="/register"
          className={cn(
            "group min-h-touch items-center whitespace-nowrap hover:no-underline",
            pathname === "/login" ? "inline-flex" : "hidden sm:inline-flex",
          )}
        >
          {/* 36px pill (mockup) inside a 44px touch target. */}
          <span className="inline-flex h-9 items-center rounded-full bg-brand px-3.5 text-sm font-medium text-brand-foreground group-hover:bg-brand-hover">
            {t("register")}
          </span>
        </Link>
      ) : null}
    </div>
  );
}

/**
 * Header account control. Signed in: a disclosure button with the user's
 * first name that opens the account link and sign-out. Signed out (including
 * a session whose refresh failed): sign-in and sign-up links.
 */
export function UserMenu() {
  const t = useTranslations("auth");
  const { data: session, status } = useSession();
  const pathname = usePathname();
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const panelId = useId();

  // Close on navigation, outside click and Escape.
  useEffect(() => {
    setOpen(false);
  }, [pathname]);
  useEffect(() => {
    if (!open) return;
    const onPointerDown = (event: PointerEvent) => {
      if (!rootRef.current?.contains(event.target as Node)) setOpen(false);
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false);
    };
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  if (status === "loading") {
    return <div aria-hidden="true" className="h-touch w-28 animate-pulse rounded-full bg-page" />;
  }
  if (!isSignedIn(session)) return <SignedOutLinks />;

  const { name, email } = session.user;
  return (
    <div ref={rootRef} className="relative">
      <button
        type="button"
        aria-label={t("userMenu.label")}
        aria-expanded={open}
        aria-controls={panelId}
        onClick={() => {
          setOpen((value) => !value);
        }}
        className="flex h-touch items-center gap-2 rounded-full pr-1.5 pl-1 text-ink focus-visible:outline-2 focus-visible:outline-brand"
      >
        <span
          aria-hidden="true"
          className="flex size-8 items-center justify-center rounded-full bg-brand text-sm font-semibold text-brand-foreground"
        >
          {initial(name)}
        </span>
        <span data-testid="user-menu-name" className="max-w-32 truncate text-sm font-medium">
          {firstName(name)}
        </span>
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          aria-hidden="true"
          className="size-4"
        >
          <path d="M6 9l6 6 6-6" />
        </svg>
      </button>

      {open ? (
        <div
          id={panelId}
          className="absolute top-[calc(100%+0.25rem)] right-0 z-10 flex w-56 flex-col rounded-xl border border-line bg-surface p-1.5 shadow-lg"
        >
          <div className="mb-1 border-b border-line px-3 py-2.5">
            <p className="truncate text-sm font-semibold">{name}</p>
            <p className="truncate text-caption text-muted">{email}</p>
          </div>
          <Link
            href="/bookings"
            data-testid="user-menu-bookings"
            className="flex min-h-touch items-center gap-2 rounded-lg px-3 text-sm text-ink hover:bg-page hover:text-ink hover:no-underline"
          >
            <MenuIcon paths={TICKET_PATHS} />
            {t("userMenu.bookings")}
          </Link>
          <Link
            href="/account"
            data-testid="user-menu-account"
            className="flex min-h-touch items-center gap-2 rounded-lg px-3 text-sm text-ink hover:bg-page hover:text-ink hover:no-underline"
          >
            <MenuIcon paths={USER_PATHS} />
            {t("userMenu.account")}
          </Link>
          <button
            type="button"
            data-testid="logout-button"
            onClick={() => {
              // The checkout draft holds full ID numbers: never past sign-out.
              clearCheckoutDraft();
              void signOut({ redirectTo: "/" });
            }}
            className="flex min-h-touch items-center gap-2 rounded-lg px-3 text-left text-sm text-danger hover:bg-danger-subtle"
          >
            <MenuIcon paths={LOGOUT_PATHS} />
            {t("logout")}
          </button>
        </div>
      ) : null}
    </div>
  );
}
