"use client";

import { useLocale, useTranslations } from "next-intl";
import { formatTime, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import type { AdminTrip, BusType } from "../types";
import { splitPlate } from "../utils/bus-label";
import { arrivesNextDay } from "../utils/trip-list";
import { NextDayTag, SourceBadge, StatusBadge } from "./trip-parts";

/** T9: one trip as a card (below md); not a link in part 1. */
export function TripCard({ trip, type }: { trip: AdminTrip; type: BusType | undefined }) {
  const t = useTranslations("trips.list");
  const tBus = useTranslations("trips.bus.type");
  const locale = useLocale() as Locale;
  const off = trip.status === "cancelled";
  const { number, province } = splitPlate(trip.busPlate);
  return (
    <li
      data-testid="trip-card"
      className="flex flex-col gap-2 rounded-card border border-line bg-surface px-4 py-3.5"
    >
      <div className="flex items-center justify-between gap-2">
        <span className="text-sm text-muted tabular-nums">
          <b className={cn("text-lead", off ? "text-muted" : "text-ink")}>
            {formatTime(trip.departureAt)}
          </b>{" "}
          → {formatTime(trip.arrivalAt)} {arrivesNextDay(trip) ? <NextDayTag /> : null}
        </span>
        <StatusBadge trip={trip} />
      </div>
      <p className={cn("text-lead leading-snug font-semibold", off && "text-muted")}>
        {routeLabel(trip.origin, trip.destination, locale)}
      </p>
      <div className="flex items-center justify-between gap-2">
        <span className="text-sm text-muted">
          {t("bus")} <b className="text-ink">{number}</b>
          {province ? <span className="ml-1 text-xs text-faint">{province}</span> : null}
          {type ? ` · ${tBus(type)}` : ""} ·{" "}
          <span className="whitespace-nowrap">
            {t("busSold", { sold: trip.seatsSold, capacity: trip.capacity })}
          </span>
        </span>
        <SourceBadge scheduleId={trip.scheduleId} />
      </div>
    </li>
  );
}
