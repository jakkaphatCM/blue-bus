"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { dayOffset, durationMinutes, formatClock } from "@/lib/bangkok-time";
import { formatCurrency } from "@/lib/format-currency";
import { cn } from "@/lib/utils";
import type { TripSummary } from "@/types/trip";

/** Seats-left count at or below which the number turns orange. */
const FEW_SEATS = 5;

export interface TripCardProps {
  trip: TripSummary;
  pax: number;
}

/**
 * One result. A card on mobile (the whole card is the link, through a
 * stretched pseudo-element); a grid row from lg with a "select seats" button.
 * Too few seats for the party: a dashed, non-interactive card with the reason.
 */
export function TripCard({ trip, pax }: TripCardProps) {
  const t = useTranslations("trips");
  const tType = useTranslations("common.busType");
  const locale = useTimeLocale();
  const enough = trip.seatsLeft >= pax;
  const dep = formatClock(trip.departureAt, locale);
  const arr = formatClock(trip.arrivalAt, locale);
  const days = dayOffset(trip.departureAt, trip.arrivalAt);
  const minutes = durationMinutes(trip.departureAt, trip.arrivalAt);
  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;
  const duration =
    hours === 0
      ? t("durationMinutes", { minutes: rest })
      : rest === 0
        ? t("durationHours", { hours })
        : t("durationHoursMinutes", { hours, minutes: rest });
  const few = trip.seatsLeft <= FEW_SEATS;

  return (
    <li
      data-testid="trip-card"
      data-trip-id={trip.id}
      aria-disabled={enough ? undefined : true}
      className={cn(
        "relative flex flex-col gap-2.5 rounded-card border px-4 py-3.5 lg:grid lg:grid-cols-[minmax(0,380px)_1fr_120px_140px_150px] lg:items-center lg:gap-7 lg:px-6 lg:py-4",
        enough
          ? "border-line bg-surface text-ink"
          : "border-dashed border-line-strong bg-page text-muted lg:bg-subtle",
      )}
    >
      <div className="flex items-start gap-2.5 lg:gap-3.5">
        <div className="flex flex-col">
          <span className="text-xs">{t("depart")}</span>
          <span className="text-[22px] leading-snug font-bold tabular-nums lg:text-2xl">{dep}</span>
        </div>
        <div className="flex flex-1 flex-col items-center gap-1 pt-3.5 text-xs lg:pt-4">
          <span>{duration}</span>
          <span aria-hidden="true" className="h-0.5 self-stretch rounded-full bg-divider" />
        </div>
        <div className="flex flex-col items-end">
          <span className="text-xs">{t("arrive")}</span>
          <span className="text-[22px] leading-snug font-bold tabular-nums lg:text-2xl">{arr}</span>
          {days > 0 ? (
            <span className={cn("text-xs font-semibold", enough && "text-warn-foreground")}>
              {t("nextDay", { days })}
            </span>
          ) : null}
        </div>
      </div>

      <div
        className={cn(
          "flex items-center justify-between gap-2 border-t pt-2.5 text-caption lg:contents",
          enough ? "border-line" : "border-dashed border-divider",
        )}
      >
        <span
          className={cn(
            "w-fit rounded-full px-2 py-0.5 text-xs font-semibold",
            !enough && "max-lg:hidden",
            trip.busType === "vip"
              ? "bg-navy text-navy-foreground"
              : "bg-brand-subtle text-brand-subtle-foreground",
          )}
        >
          {tType(trip.busType)}
        </span>
        <span className="lg:text-lg lg:text-ink lg:tabular-nums">
          {t.rich("seats", {
            l: (chunks) => <span className="lg:block lg:text-xs lg:text-muted">{chunks}</span>,
            n: (chunks) => (
              <span
                data-testid="trip-seats-left"
                className={cn(
                  "font-semibold lg:font-bold",
                  few ? "text-warn-foreground" : "text-success-foreground",
                )}
              >
                {chunks}
              </span>
            ),
            left: trip.seatsLeft,
            cap: trip.capacity,
          })}
        </span>
        <span
          className={cn(
            "text-[17px] font-bold text-brand-subtle-foreground tabular-nums lg:text-right lg:text-xl lg:text-inherit",
            !enough && "max-lg:hidden",
          )}
        >
          {formatCurrency(Number(trip.price))}
        </span>
        {enough ? null : (
          <span className="font-semibold text-warn-foreground lg:flex lg:h-11 lg:items-center lg:justify-center lg:rounded-field lg:bg-line lg:text-sm lg:text-muted">
            {trip.seatsLeft === 0 ? t("full") : t("notEnough", { pax })}
          </span>
        )}
        {enough ? (
          <Link
            href={`/trips/${trip.id}/seats?pax=${String(pax)}`}
            aria-label={t("selectSeatsFor", { time: dep })}
            className="after:absolute after:inset-0 after:content-[''] max-lg:absolute max-lg:inset-0 max-lg:rounded-card lg:flex lg:h-11 lg:items-center lg:justify-center lg:rounded-field lg:bg-brand lg:text-lead lg:font-semibold lg:text-brand-foreground lg:no-underline lg:hover:bg-brand-hover lg:hover:text-brand-foreground lg:hover:no-underline"
          >
            <span className="max-lg:sr-only">{t("selectSeats")}</span>
          </Link>
        ) : null}
      </div>
    </li>
  );
}
