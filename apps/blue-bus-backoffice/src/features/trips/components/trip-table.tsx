"use client";

import { useLocale, useTranslations } from "next-intl";
import { formatTime, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import type { AdminTrip, BusType } from "../types";
import { arrivesNextDay } from "../utils/trip-list";
import { NextDayTag, PlateCell, SourceBadge, StatusBadge } from "./trip-parts";

export interface TripListProps {
  trips: AdminTrip[];
  /** Bus type by full plate; the list answer has none. */
  busTypes: ReadonlyMap<string, BusType>;
}

/** T5: the day's trips as a table (from md); rows are not links in part 1. */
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
            return (
              <tr
                key={trip.id}
                data-testid="trip-row"
                className="border-b border-line align-top last:border-b-0"
              >
                <td className={`px-3.5 py-3 tabular-nums ${off ? "text-muted" : ""}`}>
                  <b>{formatTime(trip.departureAt)}</b>
                </td>
                <td className="px-3.5 py-3 whitespace-nowrap text-ink-soft tabular-nums">
                  {formatTime(trip.arrivalAt)} {arrivesNextDay(trip) ? <NextDayTag /> : null}
                </td>
                <td className={`px-3.5 py-3 leading-snug ${off ? "text-muted" : ""}`}>
                  {routeLabel(trip.origin, trip.destination, locale)}
                </td>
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
                  <StatusBadge trip={trip} />
                </td>
                <td className="px-3.5 py-3">
                  <SourceBadge scheduleId={trip.scheduleId} />
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
