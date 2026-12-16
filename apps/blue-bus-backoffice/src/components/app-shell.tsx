import Link from "next/link";
import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { cn } from "@/lib/utils";
import { BrandMark } from "./brand-mark";
import { MobileNav } from "./mobile-nav";
import { UserMenu } from "./user-menu";

export interface AppShellProps {
  user: { name: string; email: string; role: "admin" | "staff" };
  /** The role's menu (AppNav), composed by the area layout. */
  nav: ReactNode;
  /** The sign-out control, composed by the area layout. */
  logout: ReactNode;
  /** The sign-out control inside the mobile user menu. */
  menuLogout: ReactNode;
  /** The language switcher, composed by the area layout. */
  language: ReactNode;
  children: ReactNode;
}

/**
 * Signed-in layout for /admin and /staff (mockups BoAdmin, BoStaff): a white
 * 248px sidebar with the brand and the menu, a white 64px header with the
 * role badge, the user's name and sign-out, and the page on the grey main
 * area. Below lg the sidebar is replaced by one 56px top bar with a hamburger that opens
 * a drawer holding the menu and an avatar menu holding the user and sign-out.
 */
export function AppShell({ user, nav, logout, menuLogout, language, children }: AppShellProps) {
  const t = useTranslations();
  const profileHref = user.role === "admin" ? "/admin/profile" : "/staff/profile";
  const brand = (
    <>
      <BrandMark height={28} />
      {t("nav.title")}
    </>
  );
  const badge = (className?: string) => (
    <span
      className={cn(
        "rounded-full px-2.5 py-1 text-xs font-semibold tracking-[0.04em]",
        user.role === "admin" ? "bg-navy text-navy-foreground" : "bg-brand-subtle text-brand-hover",
        className,
      )}
    >
      {t(`home.roles.${user.role}`)}
    </span>
  );
  return (
    <div className="flex flex-1 flex-col bg-page lg:flex-row">
      <aside className="hidden flex-col gap-5 bg-surface px-3.5 py-5 lg:sticky lg:top-0 lg:flex lg:h-dvh lg:w-62 lg:flex-none lg:border-r">
        <div className="flex items-center gap-2.5 px-2 text-[17px] font-bold">{brand}</div>
        {nav}
      </aside>

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-30 flex h-header flex-none items-center justify-between gap-4 border-b border-line bg-surface px-4 lg:static lg:h-auto lg:min-h-16 lg:justify-end lg:px-8 lg:py-2">
          <MobileNav brand={brand} nav={nav} />
          <div className="flex items-center gap-1 lg:contents">
            {language}
            <UserMenu
              name={user.name}
              email={user.email}
              badge={badge()}
              logout={menuLogout}
              profileHref={profileHref}
            />
          </div>
          {badge("hidden lg:inline")}
          <Link
            href={profileHref}
            data-testid="user-name"
            className="hidden rounded-sm text-lead font-medium hover:text-brand-hover hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand lg:inline"
          >
            {user.name}
          </Link>
          <div className="hidden lg:block">{logout}</div>
        </header>
        <main className="flex flex-1 flex-col gap-6 p-4 lg:p-10">{children}</main>
      </div>
    </div>
  );
}
