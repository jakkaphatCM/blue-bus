"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { Fragment, type ReactNode } from "react";
import { splitPlate } from "@/lib/bus-plate";
import { formatTime, type Locale } from "@/lib/format-date";
import { stationLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import type { DashboardTrip } from "../types";
import { bangkokDay, formatWeekdayDay } from "../utils/format";
import { addDays } from "../utils/range";
import { DashboardCard } from "./card-states";

/**
 * Mobile (A2v2): each row is its own grid, time | two-line route | n/cap, with
 * a thin bar under the route. Desktop (A1): one table grid, time | route |
 * plate | bar | n/cap | ›, that the header and every row join as subgrids, so
 * the plate column is as wide as the longest plate in the list (its number and
 * province never wrap) and the bar column gives way instead. Every cell is
 * placed explicitly so the hidden ones never shift the others.
 */
const TABLE =
  "lg:grid lg:grid-cols-[auto_minmax(0,1fr)_max-content_minmax(48px,110px)_auto_auto] lg:gap-x-3";
const SUBGRID = "lg:col-span-full lg:grid lg:grid-cols-subgrid";
const ROW = cn(
  "grid grid-cols-[52px_minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1.5 lg:gap-y-0",
  SUBGRID,
);

function Seats({ trip }: { trip: DashboardTrip }) {
  const t = useTranslations("dashboard.trips");
  const full = trip.capacity > 0 && trip.seatsSold >= trip.capacity;
  const ratio = trip.capacity > 0 ? Math.min(1, trip.seatsSold / trip.capacity) : 0;
  const count = `${String(trip.seatsSold)}/${String(trip.capacity)}`;
  return (
    <>
      <span
        aria-hidden="true"
        className="col-span-2 col-start-2 row-start-2 h-1 overflow-hidden rounded-full bg-line lg:col-span-1 lg:col-start-4 lg:row-start-1 lg:h-2"
      >
        <span
          className={cn("block h-full rounded-full", full ? "bg-pending" : "bg-brand")}
          style={{ width: `${String(Math.round(ratio * 100))}%` }}
        />
      </span>
      <span
        className={cn(
          "col-start-3 row-start-1 text-right text-caption whitespace-nowrap tabular-nums lg:col-start-5",
          full ? "font-bold text-pending-foreground" : "text-ink-soft",
        )}
      >
        <span className="sr-only">
          {t("sold", { sold: trip.seatsSold, capacity: trip.capacity })}
        </span>
        <span aria-hidden="true" className="lg:hidden">
          {full ? t("full") : count}
        </span>
        <span aria-hidden="true" className="max-lg:hidden">
          {count}
        </span>
      </span>
    </>
  );
}

/** The plate as two unbroken lines: the number, then the province smaller. */
function Plate({ plate }: { plate: string }) {
  const { number, province } = splitPlate(plate);
  return (
    <span className="col-start-3 row-start-1 flex flex-col text-xs leading-snug max-lg:hidden">
      <span className="whitespace-nowrap text-muted">{number}</span>
      {province ? (
        <span className="text-[11px] whitespace-nowrap text-faint">{province}</span>
      ) : null}
    </span>
  );
}

/**
 * The next scheduled trips (at most 10, the API's order). A day separator
 * ("พรุ่งนี้ · เสาร์ 12 ธ.ค.", later days weekday and date only) comes before
 * the first trip of each Bangkok day after `serverTime`'s. A row opens the trip.
 */
export function UpcomingTripsCard({
  trips,
  serverTime,
  placeholder,
}: {
  trips: DashboardTrip[] | undefined;
  serverTime: string | undefined;
  placeholder?: ReactNode;
}) {
  const t = useTranslations("dashboard.trips");
  const locale = useLocale() as Locale;
  const allLink = (
    <Link href="/admin/trips" className="text-sm font-semibold whitespace-nowrap">
      {t("all")}
    </Link>
  );

  if (!trips || serverTime === undefined) {
    return (
      <DashboardCard title={t("title")} action={allLink}>
        {placeholder}
      </DashboardCard>
    );
  }

  const today = bangkokDay(serverTime);
  const tomorrow = addDays(today, 1);
  const days = trips.map((trip) => bangkokDay(trip.departureAt));

  return (
    <DashboardCard title={t("title")} action={allLink} className="gap-1 lg:gap-3">
      {trips.length === 0 ? (
        <p className="py-6 text-center text-sm text-muted">{t("empty")}</p>
      ) : (
        <div className={TABLE}>
          <div
            aria-hidden="true"
            className={cn(
              SUBGRID,
              "border-b border-line px-2.5 py-2 text-caption font-semibold text-muted max-lg:hidden",
            )}
          >
            <span>{t("columns.time")}</span>
            <span>{t("columns.route")}</span>
            <span>{t("columns.bus")}</span>
            <span className="col-span-3">{t("columns.sold")}</span>
          </div>
          <ul className={SUBGRID}>
            {trips.map((trip, i) => {
              const day = days[i] ?? today;
              const newDay = day !== (i === 0 ? today : days[i - 1]);
              const date = formatWeekdayDay(day, locale);
              return (
                <Fragment key={trip.id}>
                  {newDay ? (
                    <li className="-mx-4 border-b border-line bg-surface-muted px-4 py-1.5 text-xs font-semibold text-muted lg:col-span-full lg:mx-0 lg:px-2.5">
                      {day === tomorrow ? t("tomorrow", { date }) : date}
                    </li>
                  ) : null}
                  <li className={cn(SUBGRID, "border-b border-line last:border-b-0")}>
                    <Link
                      href={`/admin/trips/${trip.id}`}
                      data-testid="dashboard-trip"
                      className={cn(
                        ROW,
                        "py-2.75 font-normal text-ink no-underline hover:bg-surface-muted hover:text-ink hover:no-underline lg:px-2.5 lg:py-2.5",
                      )}
                    >
                      <span className="col-start-1 row-start-1 text-[15px] font-bold tabular-nums">
                        {formatTime(trip.departureAt)}
                      </span>
                      <span className="col-start-2 row-start-1 text-caption leading-snug lg:text-sm lg:font-semibold">
                        <span className="block">{stationLabel(trip.origin, locale)}</span>
                        <span className="block">
                          <span className="text-faint">→</span>{" "}
                          {stationLabel(trip.destination, locale)}
                        </span>
                      </span>
                      <Plate plate={trip.busPlate} />
                      <Seats trip={trip} />
                      <span
                        aria-hidden="true"
                        className="col-start-6 row-start-1 text-line-strong max-lg:hidden"
                      >
                        ›
                      </span>
                    </Link>
                  </li>
                </Fragment>
              );
            })}
          </ul>
        </div>
      )}
    </DashboardCard>
  );
}
