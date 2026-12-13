"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import type { Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import type { RouteListItem } from "../types";
import { routeHref } from "../utils/route-form";

/** Below md: the route with provinces, then slots · upcoming trips · the return route. */
export function RouteCard({ route }: { route: RouteListItem }) {
  const t = useTranslations("routes.card");
  const locale = useLocale() as Locale;
  return (
    <li>
      <article
        data-testid="route-card"
        className="relative flex flex-col gap-1.5 rounded-card border border-line bg-surface px-4 py-3.5 focus-within:border-brand"
      >
        <Link
          href={routeHref(route.id)}
          className="text-base font-semibold text-ink no-underline after:absolute after:inset-0 after:rounded-card after:content-[''] hover:no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
        >
          {routeLabel(route.origin, route.destination, locale)}
        </Link>
        <span className="text-sm text-muted tabular-nums">
          {t("schedules", { count: route.activeScheduleCount })} ·{" "}
          {t("upcomingTrips", { count: route.upcomingTripCount })} ·{" "}
          {route.hasReverse ? (
            t("hasReverse")
          ) : (
            <span className="font-semibold text-warn-foreground">{t("noReverse")}</span>
          )}
        </span>
      </article>
    </li>
  );
}
