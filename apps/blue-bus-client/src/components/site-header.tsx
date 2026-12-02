import Link from "next/link";
import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { cn } from "@/lib/utils";
import { BusIcon } from "./bus-icon";

export interface SiteHeaderProps {
  /** Right-hand slot (the account menu); composed by the layout. */
  actions: ReactNode;
  /**
   * Auth split layout: from lg the brand panel carries the logo, so the
   * header turns into a plain bar over the form side with only `actions`.
   * Below lg it looks exactly like the default header.
   */
  split?: boolean;
}

export function SiteHeader({ actions, split = false }: SiteHeaderProps) {
  const t = useTranslations("common");
  return (
    <header
      className={cn(
        "border-b border-line bg-surface",
        split && "lg:border-transparent lg:bg-transparent",
      )}
    >
      <div
        className={cn(
          "mx-auto flex h-header max-w-5xl items-center justify-between px-5",
          split && "lg:max-w-none lg:justify-end lg:px-10",
        )}
      >
        <Link
          href="/"
          className={cn(
            "flex items-center gap-2 text-lg font-bold text-ink hover:text-ink hover:no-underline",
            split && "lg:hidden",
          )}
        >
          <BusIcon className="text-brand" />
          {t("appName")}
        </Link>
        {actions}
      </div>
    </header>
  );
}
