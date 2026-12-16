"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { RouteArrow } from "@/components/route-arrow";
import type { Locale } from "@/lib/format-date";
import { provinceName, routeLabel, stationName } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import type { RouteListItem, StationRef } from "../types";
import { routeHref } from "../utils/route-form";

function End({ station, locale }: { station: StationRef; locale: Locale }) {
  return (
    <>
      <div className="text-base font-semibold">{stationName(station, locale)}</div>
      <div className="text-caption text-muted">{provinceName(station, locale)}</div>
    </>
  );
}

/** "มี" / "ไม่มี": whether the return route exists. */
export function ReverseBadge({ hasReverse }: { hasReverse: boolean }) {
  const t = useTranslations("routes.reverseBadge");
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-0.5 text-caption font-semibold whitespace-nowrap",
        hasReverse
          ? "border-[#86efac] bg-[#f0fdf4] text-[#166534]"
          : "border-divider bg-[#f1f5f9] text-muted",
      )}
    >
      {hasReverse ? t("yes") : t("no")}
    </span>
  );
}

/** md and up: origin → destination (name over province), return, active slots, upcoming trips, "ดู". */
export function RouteTable({ items }: { items: RouteListItem[] }) {
  const t = useTranslations("routes.columns");
  const locale = useLocale() as Locale;
  const th = "px-3.5 pt-3 pb-2.5 text-left text-caption font-semibold whitespace-nowrap text-muted";
  return (
    <div className="overflow-hidden rounded-card border border-line bg-surface px-5 py-2">
      <table className="w-full border-collapse text-sm" data-testid="route-table">
        <thead>
          <tr className="border-b border-line">
            <th scope="col" className={th}>
              {t("origin")}
            </th>
            <th scope="col" className={th}>
              <span className="sr-only">→</span>
            </th>
            <th scope="col" className={th}>
              {t("destination")}
            </th>
            <th scope="col" className={th}>
              {t("reverse")}
            </th>
            <th scope="col" className={th}>
              {t("schedules")}
            </th>
            <th scope="col" className={th}>
              {t("upcomingTrips")}
            </th>
            <th scope="col" className={th}>
              <span className="sr-only">{t("view")}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          {items.map((route) => (
            <tr
              key={route.id}
              data-testid="route-row"
              className="relative border-b border-line align-top last:border-b-0 hover:bg-brand-subtle focus-within:bg-brand-subtle"
            >
              <td className="px-3.5 py-3">
                {/* The link covers the whole row (after:inset-0 on the relative <tr>). */}
                {/* The visible text is the origin only: name both ends for a screen reader. */}
                <Link
                  href={routeHref(route.id)}
                  aria-label={routeLabel(route.origin, route.destination, locale)}
                  className="text-ink no-underline after:absolute after:inset-0 after:content-[''] hover:no-underline focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand"
                >
                  <End station={route.origin} locale={locale} />
                </Link>
              </td>
              <td aria-hidden="true" className="px-1 py-3 text-muted">
                <RouteArrow />
              </td>
              <td className="px-3.5 py-3">
                <End station={route.destination} locale={locale} />
              </td>
              <td className="px-3.5 py-3">
                <ReverseBadge hasReverse={route.hasReverse} />
              </td>
              <td className="px-3.5 py-3 tabular-nums">{route.activeScheduleCount}</td>
              <td className="px-3.5 py-3 tabular-nums">{route.upcomingTripCount}</td>
              <td aria-hidden="true" className="px-3.5 py-3 font-semibold text-brand">
                {t("view")}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
