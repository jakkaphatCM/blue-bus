"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useId, useState } from "react";
import { RouteArrow } from "@/components/route-arrow";
import { ShowAllToggle } from "@/components/show-all-toggle";
import type { Locale } from "@/lib/format-date";
import { stationLabel, stationName } from "@/lib/station-label";
import { visibleRows } from "@/lib/visible-rows";
import type { StationDetail, StationRef } from "../types";
import { routesActiveFirst, stationRoutesHref } from "../utils/station-status";
import { StationStatusBadge } from "./station-status-badge";

/** Routes shown before "แสดงทั้งหมด". */
const COLLAPSED_ROUTES = 8;

/**
 * "เส้นทางที่ผ่านสถานีนี้": every route that starts or ends here, active first.
 * This station is bold and bare (the page header names its province); the
 * other end carries its province. Each row opens the route. Past 8 routes the
 * rest wait behind "แสดงทั้งหมด (n)", expanded in place.
 */
export function StationRoutesCard({ station }: { station: StationDetail }) {
  const t = useTranslations("stations.routes");
  const locale = useLocale() as Locale;
  const routes = routesActiveFirst(station.routes);
  const [expanded, setExpanded] = useState(false);
  const listId = useId();
  const shown = visibleRows(routes, COLLAPSED_ROUTES, expanded);
  const end = (ref: StationRef) =>
    ref.id === station.id ? (
      <b className="font-semibold">{stationName(ref, locale)}</b>
    ) : (
      stationLabel(ref, locale)
    );

  return (
    <section
      data-testid="station-routes-card"
      aria-labelledby="station-routes-title"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <div className="flex items-center justify-between gap-3">
        <h2 id="station-routes-title" className="text-base font-semibold">
          {t("title", { count: routes.length })}
        </h2>
        <Link
          href={stationRoutesHref(station)}
          className="inline-flex min-h-touch items-center text-sm font-semibold text-brand max-md:hidden"
        >
          {t("all")}
        </Link>
      </div>
      {routes.length === 0 ? (
        <p className="text-sm text-muted">{t("empty")}</p>
      ) : (
        <ul id={listId} className="flex flex-col" data-testid="station-routes">
          {shown.rows.map((route) => (
            <li
              key={route.id}
              className="border-b border-line last:border-b-0"
              data-testid="station-route"
            >
              <Link
                href={`/admin/routes/${route.id}`}
                className="flex min-h-touch items-center justify-between gap-2.5 py-2.5 text-sm text-ink no-underline hover:no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
              >
                <span className="min-w-0">
                  {end(route.origin)} <RouteArrow /> {end(route.destination)}
                </span>
                <StationStatusBadge status={route.status} />
              </Link>
            </li>
          ))}
        </ul>
      )}
      {shown.hidden > 0 || expanded ? (
        <ShowAllToggle
          expanded={expanded}
          total={routes.length}
          controls={listId}
          onToggle={() => {
            setExpanded((e) => !e);
          }}
        />
      ) : null}
    </section>
  );
}
