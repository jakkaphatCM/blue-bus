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
 * Signed-in layout for /admin and /staff: a navy sidebar with the brand, the
 * menu, and the user with their role and sign-out. From lg it is a fixed
 * column on the left; below lg it stacks above the content.
 */
export function AppShell({ user, nav, logout, children }: AppShellProps) {
  const t = useTranslations();
  return (
    <div className="flex flex-1 flex-col lg:flex-row">
      <aside className="flex flex-col gap-5 bg-navy px-4 py-5 text-navy-foreground lg:sticky lg:top-0 lg:h-dvh lg:w-64 lg:flex-none lg:gap-6">
        <div className="flex items-center gap-2.5 px-2 text-lg font-bold">
          <BrandMark height={32} tone="light" />
          {t("nav.title")}
        </div>

        <div className="lg:flex-1">{nav}</div>

        <div className="flex flex-wrap items-center gap-3 border-t border-navy-foreground/15 px-2 pt-4 lg:flex-col lg:items-stretch">
          <div className="flex min-w-0 flex-1 items-center gap-2.5">
            <span
              className={cn(
                "flex-none rounded-full px-2.5 py-1 text-xs font-semibold tracking-wide",
                user.role === "admin"
                  ? "bg-navy-foreground text-navy"
                  : "bg-brand-subtle text-brand-subtle-foreground",
              )}
            >
              {t(`home.roles.${user.role}`)}
            </span>
            <span data-testid="user-name" className="truncate text-sm font-medium">
              {user.name}
            </span>
          </div>
          {logout}
        </div>
      </aside>

      <main className="flex min-w-0 flex-1 flex-col gap-6 px-5 py-8 lg:p-10">{children}</main>
    </div>
  );
}
