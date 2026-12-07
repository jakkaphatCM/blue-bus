"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { formatTime, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import type { AdminTrip, BusType } from "../types";
import { tripSource } from "../utils/trip-ops";
import { arrivesNextDay, tripHref } from "../utils/trip-list";
import { NextDayTag, OverdueChip, PlateCell, SourceBadge, StatusBadge } from "./trip-parts";

export interface TripListProps {
  trips: AdminTrip[];
  /** Bus type by full plate; the list answer has none. */
  busTypes: ReadonlyMap<string, BusType>;
}

/** T5/P11: the day's trips as a table (from md); each row opens the trip page. */
export function TripTable({ trips, busTypes }: TripListProps) {
  const t = useTranslations("trips.list");
  const tBus = useTranslations("trips.bus.type");
  const locale = useLocale() as Locale;
  const th =
    "bg-page px-3.5 py-3 text-left text-caption font-semibold whitespace-nowrap text-muted";
  const cols = ["departs", "arrives", "route", "bus", "sold", "status", "source"] as const;
  return (
    <div className="overflow-x-auto rounded-card border border-line bg-surface max-md:hidden">
      <table className="w-full border-collapse text-sm" data-testid="trips-table">
        <thead>
          <tr className="border-b border-line">
            {cols.map((c) => (
              <th key={c} scope="col" className={c === "sold" ? `${th} text-right` : th}>
                {t(`columns.${c}`)}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {trips.map((trip) => {
            const type = busTypes.get(trip.busPlate);
            const off = trip.status === "cancelled";
            const time = formatTime(trip.departureAt);
            const route = routeLabel(trip.origin, trip.destination, locale);
            return (
              <tr
                key={trip.id}
                data-testid="trip-row"
                className="relative border-b border-line align-top last:border-b-0 hover:bg-page"
              >
                <td className={`px-3.5 py-3 tabular-nums ${off ? "text-muted" : ""}`}>
                  {/* The link stretches over the whole row (`after:inset-0`). */}
                  <Link
                    href={tripHref(trip.id)}
                    aria-label={t("open", { time, route })}
                    data-testid="trip-link"
                    className="font-bold text-inherit no-underline after:absolute after:inset-0 hover:no-underline"
                  >
                    {time}
                  </Link>
                </td>
                <td className="px-3.5 py-3 whitespace-nowrap text-ink-soft tabular-nums">
                  {formatTime(trip.arrivalAt)} {arrivesNextDay(trip) ? <NextDayTag /> : null}
                </td>
                <td className={`px-3.5 py-3 leading-snug ${off ? "text-muted" : ""}`}>{route}</td>
                <td className="px-3.5 py-3">
                  <PlateCell
                    plate={trip.busPlate}
                    type={type}
                    typeLabel={type ? tBus(type) : undefined}
                  />
                </td>
                <td className="px-3.5 py-3 text-right tabular-nums">
                  {trip.seatsSold}/{trip.capacity}
                </td>
                <td className="px-3.5 py-3">
                  <span className="flex flex-wrap gap-1.5">
                    <StatusBadge trip={trip} />
                    {trip.overdue ? <OverdueChip>{t("overdue")}</OverdueChip> : null}
                  </span>
                </td>
                <td className="px-3.5 py-3">
                  <span className="flex items-center justify-between gap-2">
                    <SourceBadge source={tripSource(trip)} />
                    <span aria-hidden="true" className="text-lead font-semibold text-brand">
                      ›
                    </span>
                  </span>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
