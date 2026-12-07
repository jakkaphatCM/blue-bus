"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { formatShortDate, formatTime, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import type { StaffTripView } from "../types";
import { groupByBangkokDay } from "../utils/upcoming";
import { RouteText } from "./route-text";
import { StaffTripTableHead } from "./staff-trip-list";
import { StaffTripRow } from "./staff-trip-row";

const noStep = () => undefined;

/**
 * C1/C2 bottom: the covered trips of the next 7 days by day, read-only (no step buttons).
 * Mobile: a compact list per day; desktop: one table with the Staff home's columns and a
 * header row per day.
 */
export function UpcomingTrips({ trips }: { trips: StaffTripView[] }) {
  const t = useTranslations("staffTrips");
  const locale = useLocale() as Locale;
  if (trips.length === 0) return null;
  const groups = groupByBangkokDay(trips);
  const day = (date: string) => formatShortDate(`${date}T12:00:00+07:00`, locale);
  const href = (trip: StaffTripView) => `/staff/trips/${encodeURIComponent(trip.id)}`;
  const sold = (trip: StaffTripView) =>
    t("soldCount", { count: [trip.seatsSold, trip.capacity].join("/") });
  return (
    <section data-testid="staff-upcoming" className="flex flex-col gap-2">
      <div>
        <h2 className="text-lg font-bold">{t("upcomingTitle")}</h2>
        <p className="text-sm text-muted">{t("upcomingSub")}</p>
      </div>
      {groups.map((group) => (
        <div
          key={group.date}
          data-testid="upcoming-day"
          className="flex flex-col gap-1.5 md:hidden"
        >
          <h3 className="pt-1 text-caption font-bold text-muted">{day(group.date)}</h3>
          <ul className="rounded-card border border-line bg-surface px-3.5 py-1">
            {group.trips.map((trip) => (
              <li key={trip.id} className="border-b border-line py-2 last:border-b-0">
                <Link
                  href={href(trip)}
                  className="block rounded-field font-normal text-ink hover:text-ink hover:no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
                >
                  <span className="flex justify-between gap-2">
                    <b className="tabular-nums">{formatTime(trip.departureAt)}</b>
                    <span className="text-caption text-muted tabular-nums">{sold(trip)}</span>
                  </span>
                  <span className="text-sm leading-snug text-ink-soft">
                    <RouteText route={routeLabel(trip.origin, trip.destination, locale)} />
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        </div>
      ))}
      <div className="overflow-x-auto rounded-card border border-line bg-surface max-md:hidden">
        <table className="w-full border-collapse text-sm" data-testid="staff-upcoming-table">
          <StaffTripTableHead />
          {groups.map((group) => (
            <tbody key={group.date} data-testid="upcoming-day-rows">
              <tr className="border-y border-line">
                <th
                  scope="rowgroup"
                  colSpan={6}
                  className="bg-page px-3.5 py-2 text-left text-caption font-bold text-muted"
                >
                  {day(group.date)}
                </th>
              </tr>
              {group.trips.map((trip) => (
                <StaffTripRow
                  key={trip.id}
                  trip={trip}
                  layout="row"
                  busy={false}
                  canStep={false}
                  onStep={noStep}
                />
              ))}
            </tbody>
          ))}
        </table>
      </div>
    </section>
  );
}
