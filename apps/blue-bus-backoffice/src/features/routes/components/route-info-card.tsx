"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { Button } from "@/components/button";
import { RouteArrow } from "@/components/route-arrow";
import type { Locale } from "@/lib/format-date";
import { stationLabel, stationName } from "@/lib/station-label";
import type { RouteDetail, StationRef } from "../types";
import { EditRouteStationsDialog } from "./edit-route-stations-dialog";
import { RouteStatusBadge } from "./route-status-badge";

const LOCKED_REASONS = new Set(["has_trips", "has_schedules"]);

function Fact({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="grid grid-cols-[4.375rem_1fr] gap-3.5 md:grid-cols-[6.875rem_1fr]">
      <dt className="text-muted">{label}</dt>
      <dd className="leading-normal font-medium wrap-anywhere">{children}</dd>
    </div>
  );
}

function StationFact({ station, locale }: { station: StationRef; locale: Locale }) {
  return (
    <>
      <Link href={`/admin/stations/${station.id}`} className="inline-flex font-semibold text-brand">
        {stationLabel(station, locale)}
      </Link>
      <span className="block text-sm font-normal text-muted">{station.address}</span>
    </>
  );
}

/**
 * "ข้อมูลเส้นทาง": origin and destination (each with its address, linking to
 * the station), the return route, and the station change: offered while the
 * route has no trips and no slots, explained otherwise.
 */
export function RouteInfoCard({ route }: { route: RouteDetail }) {
  const t = useTranslations("routes.info");
  const locale = useLocale() as Locale;
  const [editing, setEditing] = useState(false);
  const lockedKey =
    route.delete.reason && LOCKED_REASONS.has(route.delete.reason)
      ? route.delete.reason
      : "unknown";

  return (
    <section
      data-testid="route-info-card"
      aria-labelledby="route-info-title"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <div className="flex items-center justify-between gap-3">
        <h2 id="route-info-title" className="text-base font-semibold">
          {t("title")}
        </h2>
        {route.stationsEditable ? (
          <Button
            intent="outline"
            size="sm"
            data-testid="route-edit-stations"
            aria-label={t("editStationsLabel")}
            onClick={() => {
              setEditing(true);
            }}
          >
            {t("editStations")}
          </Button>
        ) : null}
      </div>
      <dl className="flex flex-col gap-2 text-sm">
        <Fact label={t("origin")}>
          <StationFact station={route.origin} locale={locale} />
        </Fact>
        <Fact label={t("destination")}>
          <StationFact station={route.destination} locale={locale} />
        </Fact>
        <Fact label={t("reverse")}>
          {route.reverse ? (
            <span className="inline-flex flex-wrap items-center gap-2">
              <Link
                href={`/admin/routes/${route.reverse.id}`}
                data-testid="route-reverse-link"
                className="font-semibold text-brand"
              >
                {stationName(route.destination, locale)} <RouteArrow />{" "}
                {stationName(route.origin, locale)}
              </Link>
              <RouteStatusBadge status={route.reverse.status} />
            </span>
          ) : (
            <span data-testid="route-no-reverse">
              {t("noReverse")}
              <span className="block text-sm font-normal text-muted">{t("noReverseHint")}</span>
            </span>
          )}
        </Fact>
      </dl>
      <p className="text-caption leading-normal text-muted" data-testid="route-stations-hint">
        {route.stationsEditable ? t("editableHint") : t(`locked.${lockedKey}`)}
      </p>
      {editing ? (
        <EditRouteStationsDialog
          route={route}
          onClose={() => {
            setEditing(false);
          }}
        />
      ) : null}
    </section>
  );
}
