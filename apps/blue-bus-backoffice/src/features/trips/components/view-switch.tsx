"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";

export type SchedulesView = "routes" | "buses";

const VIEWS: readonly SchedulesView[] = ["routes", "buses"];

export function schedulesHref(params: {
  view?: SchedulesView;
  province?: string;
  /** Destination province filter of the route view; dropped with no origin province. */
  to?: string;
}): string {
  const q = new URLSearchParams();
  if (params.view === "buses") q.set("view", "buses");
  if (params.province) q.set("province", params.province);
  if (params.province && params.to) q.set("to", params.to);
  const s = q.toString();
  return s ? `/admin/schedules?${s}` : "/admin/schedules";
}

/** "ตามเส้นทาง | ตามรถ" under the title, kept in the URL (`?view=buses`); the province stays in the URL across both. */
export function ViewSwitch({ view, province }: { view: SchedulesView; province?: string }) {
  const t = useTranslations("trips.schedules.view");
  return (
    <nav
      aria-label={t("label")}
      className="flex gap-1 self-start rounded-xl bg-line p-1 max-md:self-stretch"
    >
      {VIEWS.map((v) => (
        <Link
          key={v}
          href={schedulesHref({ view: v, province })}
          aria-current={v === view ? "page" : undefined}
          data-testid={`schedules-view-${v}`}
          className={cn(
            "flex min-h-10 flex-1 items-center justify-center rounded-lg px-3.5 text-lead font-semibold whitespace-nowrap no-underline hover:no-underline max-md:min-h-11",
            v === view
              ? "bg-surface text-ink shadow-sm hover:text-ink"
              : "text-muted hover:text-ink",
          )}
        >
          {t(v)}
        </Link>
      ))}
    </nav>
  );
}
