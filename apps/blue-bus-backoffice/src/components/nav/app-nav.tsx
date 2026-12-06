"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useTranslations } from "next-intl";
import { useCancellationCount } from "@/features/cancellation-requests";
import { useAbility } from "@/lib/casl";
import { cn } from "@/lib/utils";
import { visibleNavItems } from "./nav-items";

function HomeIcon() {
  return (
    <svg
      width="18"
      height="18"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="flex-none"
    >
      <path d="M4 11l8-7 8 7v9H4z" />
    </svg>
  );
}

/** Placeholder module icon from the mockup until each module gets its own. */
function ModuleIcon() {
  return (
    <span
      aria-hidden="true"
      className="size-[18px] flex-none rounded-[5px] border-2 border-line-strong"
    />
  );
}

/** Pending cancellation requests; renders nothing at 0 or while the count is not allowed or loaded. */
function CancellationBadge() {
  const t = useTranslations("cancellations");
  const { data } = useCancellationCount();
  const count = data?.pending ?? 0;
  if (count <= 0) return null;
  return (
    <span
      data-testid="nav-badge-CancellationRequest"
      className="ml-auto min-w-6 flex-none rounded-full bg-red-600 px-2 text-center text-xs font-semibold text-white"
    >
      <span aria-hidden="true">{count > 99 ? "99+" : count}</span>
      <span className="sr-only">{t("badge", { count })}</span>
    </span>
  );
}

export function AppNav() {
  const ability = useAbility();
  const pathname = usePathname();
  const t = useTranslations();
  const items = visibleNavItems(ability);

  return (
    <nav aria-label={t("nav.label")}>
      <ul className="flex flex-col gap-0.5">
        {items.map((item) => {
          const active = pathname === item.href || pathname.startsWith(`${item.href}/`);
          const isHome = item.subject === "AdminArea" || item.subject === "StaffArea";
          return (
            <li key={`${item.subject}-${item.href}`}>
              <Link
                href={item.href}
                data-testid={`nav-item-${item.subject}`}
                aria-current={active ? "page" : undefined}
                className={cn(
                  "flex min-h-touch items-center gap-2.5 rounded-lg px-3 text-lead hover:no-underline",
                  active
                    ? "bg-brand-subtle font-semibold text-brand-hover hover:text-brand-hover"
                    : "font-medium text-slate-700 hover:bg-page hover:text-ink",
                )}
              >
                {isHome ? <HomeIcon /> : <ModuleIcon />}
                {t(item.labelKey)}
                {item.subject === "CancellationRequest" ? <CancellationBadge /> : null}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
