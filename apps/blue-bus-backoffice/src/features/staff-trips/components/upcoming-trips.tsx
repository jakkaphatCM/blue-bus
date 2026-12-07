"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { formatTime, formatTripDate, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import type { StaffTripView } from "../types";
import { RouteText } from "./route-text";
import { groupByBangkokDay } from "../utils/upcoming";

/** C1/C2 bottom: the covered trips of the next 7 days by day, read-only (no step buttons). */
export function UpcomingTrips({ trips }: { trips: StaffTripView[] }) {
  const t = useTranslations("staffTrips");
  const locale = useLocale() as Locale;
  if (trips.length === 0) return null;
  const href = (trip: StaffTripView) => `/staff/trips/${encodeURIComponent(trip.id)}`;
  const sold = (trip: StaffTripView) =>
    t("soldCount", { count: [trip.seatsSold, trip.capacity].join("/") });
  return (
    <section data-testid="staff-upcoming" className="flex flex-col gap-2">
      <div>
        <h2 className="text-lg font-bold">{t("upcomingTitle")}</h2>
        <p className="text-sm text-muted">{t("upcomingSub")}</p>
      </div>
      {groupByBangkokDay(trips).map((group) => (
        <div key={group.date} data-testid="upcoming-day" className="flex flex-col gap-1.5">
          <h3 className="pt-1 text-sm font-semibold text-ink-soft">
            {formatTripDate(`${group.date}T12:00:00+07:00`, locale)}
          </h3>
          <ul className="md:hidden rounded-card border border-line bg-surface px-3.5 py-1">
            {group.trips.map((trip) => (
              <li key={trip.id} className="border-b border-line py-2 last:border-b-0">
                <Link
                  href={href(trip)}
                  className="block font-normal text-ink hover:text-ink hover:no-underline"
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
          <div className="overflow-x-auto rounded-card border border-line bg-surface max-md:hidden">
            <table className="w-full border-collapse text-sm">
              <tbody>
                {group.trips.map((trip) => (
                  <tr key={trip.id} className="border-b border-line last:border-b-0">
                    <td className="px-3.5 py-3 whitespace-nowrap tabular-nums">
                      <b>{formatTime(trip.departureAt)}</b>
                    </td>
                    <td className="px-3.5 py-3 leading-snug">
                      <Link href={href(trip)} className="text-brand hover:underline">
                        <RouteText route={routeLabel(trip.origin, trip.destination, locale)} /> ›
                      </Link>
                    </td>
                    <td className="px-3.5 py-3 text-right whitespace-nowrap text-muted tabular-nums">
                      {sold(trip)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      ))}
    </section>
  );
}
