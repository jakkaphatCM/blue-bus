import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { cn } from "@/lib/utils";
import { BrandMark } from "./brand-mark";

export interface AppShellProps {
  user: { name: string; role: "admin" | "staff" };
  /** The role's menu (AppNav), composed by the area layout. */
  nav: ReactNode;
  /** The sign-out control, composed by the area layout. */
  logout: ReactNode;
  children: ReactNode;
}

/**
 * Signed-in layout for /admin and /staff (mockups BoAdmin, BoStaff): a white
 * 248px sidebar with the brand and the menu, a white 64px header with the
 * role badge, the user's name and sign-out, and the page on the grey main
 * area. Below lg the sidebar stacks above the header.
 */
export function AppShell({ user, nav, logout, children }: AppShellProps) {
  const t = useTranslations();
  return (
    <div className="flex flex-1 flex-col bg-page lg:flex-row">
      <aside className="flex flex-col gap-5 border-b border-line bg-surface px-3.5 py-5 lg:sticky lg:top-0 lg:h-dvh lg:w-62 lg:flex-none lg:border-r lg:border-b-0">
        <div className="flex items-center gap-2.5 px-2 text-[17px] font-bold">
          <BrandMark height={28} />
          {t("nav.title")}
        </div>
        {nav}
      </aside>

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="flex min-h-16 flex-none flex-wrap items-center justify-end gap-4 border-b border-line bg-surface px-5 py-2 lg:px-8">
          <span
            className={cn(
              "rounded-full px-2.5 py-1 text-xs font-semibold tracking-[0.04em]",
              user.role === "admin"
                ? "bg-navy text-navy-foreground"
                : "bg-brand-subtle text-brand-hover",
            )}
          >
            {t(`home.roles.${user.role}`)}
          </span>
          <span data-testid="user-name" className="text-lead font-medium">
            {user.name}
          </span>
          {logout}
        </header>
        <main className="flex flex-1 flex-col gap-6 p-5 lg:p-10">{children}</main>
      </div>
    </div>
  );
}
