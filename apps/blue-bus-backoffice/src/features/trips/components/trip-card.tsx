"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { formatTime, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import type { AdminTrip, BusType } from "../types";
import { splitPlate } from "../utils/bus-label";
import { arrivesNextDay, tripHref } from "../utils/trip-list";
import { tripSource } from "../utils/trip-ops";
import { NextDayTag, OverdueChip, SourceBadge, StatusBadge } from "./trip-parts";

/** T9/P11: one trip as a card (below md); the whole card opens the trip page. */
export function TripCard({ trip, type }: { trip: AdminTrip; type: BusType | undefined }) {
  const t = useTranslations("trips.list");
  const tBus = useTranslations("trips.bus.type");
  const locale = useLocale() as Locale;
  const off = trip.status === "cancelled";
  const { number, province } = splitPlate(trip.busPlate);
  const time = formatTime(trip.departureAt);
  const route = routeLabel(trip.origin, trip.destination, locale);
  return (
    <li
      data-testid="trip-card"
      className="relative flex flex-col gap-2 rounded-card border border-line bg-surface px-4 py-3.5 hover:bg-page"
    >
      <div className="flex items-center justify-between gap-2">
        <span className="text-sm text-muted tabular-nums">
          {/* The link stretches over the whole card (`after:inset-0`). */}
          <Link
            href={tripHref(trip.id)}
            aria-label={t("open", { time, route })}
            data-testid="trip-link"
            className={cn(
              "text-lead font-bold no-underline after:absolute after:inset-0 hover:no-underline",
              off ? "text-muted" : "text-ink",
            )}
          >
            {time}
          </Link>{" "}
          → {formatTime(trip.arrivalAt)} {arrivesNextDay(trip) ? <NextDayTag /> : null}
        </span>
        <span className="flex flex-wrap justify-end gap-1.5">
          {trip.overdue ? <OverdueChip>{t("overdue")}</OverdueChip> : null}
          <StatusBadge trip={trip} />
        </span>
      </div>
      <p className={cn("text-lead leading-snug font-semibold", off && "text-muted")}>{route}</p>
      <div className="flex items-center justify-between gap-2">
        <span className="text-sm text-muted">
          {t("bus")} <b className="text-ink">{number}</b>
          {province ? <span className="ml-1 text-xs text-faint">{province}</span> : null}
          {type ? ` · ${tBus(type)}` : ""} ·{" "}
          <span className="whitespace-nowrap">
            {t("busSold", { sold: trip.seatsSold, capacity: trip.capacity })}
          </span>
        </span>
        <SourceBadge source={tripSource(trip)} />
      </div>
    </li>
  );
}
