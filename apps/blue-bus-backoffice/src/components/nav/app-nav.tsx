"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useTranslations } from "next-intl";
import { useAbility } from "@/lib/casl";
import { visibleNavItems } from "./nav-items";

export function AppNav() {
  const ability = useAbility();
  const pathname = usePathname();
  const t = useTranslations();
  const items = visibleNavItems(ability);

  return (
    <nav aria-label={t("nav.title")}>
      <ul className="flex flex-col gap-1">
        {items.map((item) => {
          const active = pathname === item.href || pathname.startsWith(`${item.href}/`);
          return (
            <li key={`${item.subject}-${item.href}`}>
              <Link
                href={item.href}
                data-testid={`nav-item-${item.subject}`}
                aria-current={active ? "page" : undefined}
                className={
                  active
                    ? "block rounded-md bg-white/15 px-3 py-2 text-sm font-medium text-white"
                    : "block rounded-md px-3 py-2 text-sm text-white/70 hover:bg-white/10 hover:text-white"
                }
              >
                {t(item.labelKey)}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
