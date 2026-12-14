"use client";

import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { TripStops } from "@/components/trip-stops";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { dayOffset, formatClock, formatTripDate } from "@/lib/bangkok-time";
import { stationLabel } from "@/lib/station-name";
import { tripDuration } from "@/lib/trip-duration";
import { cn } from "@/lib/utils";
import type { TripSummary } from "@/types/trip";

function useTripText() {
  const t = useTranslations("booking");
  const tType = useTranslations("common.busType");
  const locale = useTimeLocale();
  return {
    legName: (index: number) => (index === 0 ? t("outbound") : t("return")),
    date: (iso: string) => formatTripDate(iso, locale),
    clock: (iso: string) => formatClock(iso, locale),
    route: (trip: TripSummary) =>
      `${stationLabel(trip.origin, locale)} → ${stationLabel(trip.destination, locale)}`,
    bus: (trip: TripSummary) => t("busLayout", { type: tType(trip.busType), layout: trip.layout }),
    busType: (trip: TripSummary) => tType(trip.busType),
    duration: (trip: TripSummary) => {
      const { hours, minutes } = tripDuration(trip.departureAt, trip.arrivalAt);
      if (hours === 0) return t("durationShort", { minutes });
      return minutes === 0 ? t("duration", { hours }) : t("durationMinutes", { hours, minutes });
    },
    nextDay: (trip: TripSummary) => {
      const days = dayOffset(trip.departureAt, trip.arrivalAt);
      return days > 0 ? t("nextDay", { days }) : null;
    },
  };
}

/** The travel time pill (B8): "10 ชม.", "9 ชม. 30 นาที". */
function DurationPill({ trip }: { trip: TripSummary }) {
  const text = useTripText();
  return (
    <span className="rounded-full bg-neutral-subtle px-2 py-0.5 text-xs font-medium whitespace-nowrap text-muted">
      {text.duration(trip)}
    </span>
  );
}

/** "20:00 → 06:00 +1 วัน [10 ชม.]" */
function Times({ trip, nextDayClassName }: { trip: TripSummary; nextDayClassName: string }) {
  const text = useTripText();
  const nextDay = text.nextDay(trip);
  return (
    <>
      {text.clock(trip.departureAt)} → {text.clock(trip.arrivalAt)}
      {nextDay ? <span className={nextDayClassName}> {nextDay}</span> : null}{" "}
      <DurationPill trip={trip} />
    </>
  );
}

export interface TripCardProps {
  trip: TripSummary;
  /**
   * Which leg of a round trip, before payment ("เที่ยวไป"); left out after
   * payment, when a booking is one trip and names no leg.
   */
  legLabel?: string;
  /** M2: the bus type under the route on mobile. */
  showBusOnMobile?: boolean;
  /** M4: date and times on one muted line on mobile. */
  dense?: boolean;
  /**
   * The boarding and drop-off stops with their addresses (STN-01): a dotted
   * list on mobile, two columns from lg.
   */
  stops?: boolean;
}

/**
 * One trip, inside a card the page draws. Mobile: date, times with the
 * duration, route (M2, M3; one muted line when `dense`, M4). From lg: the
 * caption (the leg, else "การเดินทาง"), the route large, then a 4-column grid
 * of departure, arrival, duration and bus (D2, D3, D4).
 */
export function TripCard({
  trip,
  legLabel,
  showBusOnMobile = false,
  dense = false,
  stops = false,
}: TripCardProps) {
  const t = useTranslations("booking");
  const text = useTripText();
  const when = (iso: string) => (
    <>
      {text.date(iso)}
      <br />
      {text.clock(iso)}
    </>
  );
  return (
    <>
      <div className="flex flex-col gap-1 lg:hidden">
        {dense ? (
          <span className="text-caption text-muted tabular-nums">
            {legLabel ? `${legLabel} · ` : null}
            {text.date(trip.departureAt)} · <Times trip={trip} nextDayClassName="" />
          </span>
        ) : (
          <>
            <span className="text-caption text-muted">
              {legLabel ? `${legLabel} · ` : null}
              {text.date(trip.departureAt)}
            </span>
            <span className="text-[1.0625rem] font-bold tabular-nums">
              <Times trip={trip} nextDayClassName="text-xs font-medium text-muted" />
            </span>
          </>
        )}
        <span className="text-sm">{text.route(trip)}</span>
        {showBusOnMobile ? (
          <span className="text-caption text-muted">{text.busType(trip)}</span>
        ) : null}
        {stops ? (
          <TripStops
            origin={trip.origin}
            destination={trip.destination}
            variant="both"
            detail="inline"
            className="mt-2.5"
          />
        ) : null}
      </div>
      <div className="hidden flex-col gap-3 lg:flex">
        <span className="text-caption text-muted">{legLabel ?? t("tripCaption")}</span>
        <span className="-mt-2 text-lg leading-[1.4] font-semibold">{text.route(trip)}</span>
        <dl className="grid grid-cols-4 gap-3 text-sm">
          <div className="flex flex-col gap-0.5">
            <dt className="text-muted">{t("departs")}</dt>
            <dd className="font-semibold tabular-nums">{when(trip.departureAt)}</dd>
          </div>
          <div className="flex flex-col gap-0.5">
            <dt className="text-muted">{t("arrives")}</dt>
            <dd className="font-semibold tabular-nums">{when(trip.arrivalAt)}</dd>
          </div>
          <div className="flex flex-col gap-0.5">
            <dt className="text-muted">{t("durationLabel")}</dt>
            <dd className="font-semibold">{text.duration(trip)}</dd>
          </div>
          <div className="flex flex-col gap-0.5">
            <dt className="text-muted">{t("bus")}</dt>
            <dd className="font-semibold">{text.bus(trip)}</dd>
          </div>
        </dl>
        {stops ? (
          <TripStops origin={trip.origin} destination={trip.destination} variant="columns" />
        ) : null}
      </div>
    </>
  );
}

export interface TripBriefProps {
  trips: TripSummary[];
  /** From lg the card also carries the price (D1, D1c). */
  price?: ReactNode;
  className?: string;
}

/**
 * The small trip card of the passenger form and the expired state. Mobile:
 * date, times, route in bold (M1, M1c). From lg it sits in the side column
 * with the route first, the bus, and the price below a rule (D1, D1c).
 */
export function TripBrief({ trips, price, className }: TripBriefProps) {
  const text = useTripText();
  return (
    <section
      className={cn(
        "flex flex-col gap-1 rounded-card border border-line bg-surface p-4 lg:gap-3 lg:p-5",
        className,
      )}
    >
      {trips.map((trip, i) => (
        <div key={trip.id} className="flex flex-col gap-1 lg:gap-3">
          <span className="text-caption text-muted">
            {text.legName(i)} · {text.date(trip.departureAt)}
          </span>
          {/* Mobile reads date, times, route; from lg the route moves up. */}
          <span className="text-sm tabular-nums lg:order-2">
            <Times trip={trip} nextDayClassName="text-caption text-muted" />
            <span className="hidden lg:inline"> · {text.bus(trip)}</span>
          </span>
          <span className="text-sm font-semibold lg:order-1 lg:-mt-2 lg:text-base lg:leading-[1.4]">
            {text.route(trip)}
          </span>
        </div>
      ))}
      {price ? (
        <div className="hidden flex-col gap-3 lg:flex">
          <div className="h-px bg-line" />
          {price}
        </div>
      ) : null}
    </section>
  );
}
