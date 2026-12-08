"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { dayOffset, durationMinutes, formatClock } from "@/lib/bangkok-time";
import { formatCurrency } from "@/lib/format-currency";
import { seatsHref } from "@/lib/trip-urls";
import { cn } from "@/lib/utils";
import type { TripSummary } from "@/types/trip";
import type { ReturnCardState } from "../utils/return-choice";

/** Seats-left count at or below which the number turns orange. */
const FEW_SEATS = 5;

/** What the card does: link to the seat map (default), or pick it as a leg. */
export type TripCardAction =
  | { kind: "link"; href: string }
  | { kind: "select"; selected: boolean; onSelect: () => void; blocked?: "beforeArrival" };

export interface TripCardProps {
  trip: TripSummary;
  action?: TripCardAction;
  /** Set on a return card: whether it can be chosen. */
  state?: ReturnCardState;
  testId?: string;
  /**
   * The list shares its width with the round-trip summary aside: from lg the
   * times take a row of their own over the rest, from xl one narrower row.
   */
  narrow?: boolean;
}

/** The full-width row (one-way results, round-trip step 1). */
const ROW_FULL =
  "lg:grid lg:grid-cols-[minmax(0,23.75rem)_1fr_7.5rem_8.75rem_9.375rem] lg:items-center lg:gap-7 lg:px-6 lg:py-4";
/** The row beside the aside (round-trip step 2). */
const ROW_NARROW =
  "lg:grid lg:grid-cols-[5.5rem_minmax(0,1fr)_auto_7.5rem] lg:items-center lg:gap-x-5 lg:gap-y-3 lg:px-6 lg:py-4 xl:grid-cols-[minmax(14rem,1fr)_5.5rem_4.5rem_6.5rem_7.5rem]";

/**
 * One result. A card on mobile (the whole card is the link, through a
 * stretched pseudo-element); a grid row from lg with a "select seats" button.
 * A full trip (no free seats): a dashed, non-interactive card with the reason.
 */
export function TripCard({
  trip,
  action,
  state,
  testId = "trip-card",
  narrow = false,
}: TripCardProps) {
  const t = useTranslations("trips");
  const tType = useTranslations("common.busType");
  const locale = useTimeLocale();
  const select = action?.kind === "select" ? action : null;
  const blocked = select?.blocked;
  const open = trip.seatsLeft > 0 && !blocked;
  const selected = select?.selected ?? false;
  const href = action?.kind === "link" ? action.href : seatsHref(trip.id);
  // A link that is not the seat map picks a leg of a round trip.
  const picksLeg = action?.kind === "link";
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
      data-testid={testId}
      data-trip-id={trip.id}
      data-state={state}
      aria-disabled={open ? undefined : true}
      className={cn(
        "relative flex flex-col gap-2.5 rounded-card border px-4 py-3.5",
        narrow ? ROW_NARROW : ROW_FULL,
        open
          ? selected
            ? "border-2 border-brand bg-brand-selected text-ink"
            : "border-line bg-surface text-ink"
          : "border-dashed border-line-strong bg-page text-muted lg:bg-subtle",
      )}
    >
      <div
        className={cn(
          "flex items-start gap-2.5 lg:gap-3.5",
          narrow && "lg:col-span-4 xl:col-span-1",
        )}
      >
        <div className="flex flex-col">
          <span className="text-xs">{t("depart")}</span>
          <span className="text-[1.375rem] leading-snug font-bold tabular-nums lg:text-2xl">
            {dep}
          </span>
        </div>
        <div className="flex flex-1 flex-col items-center gap-1 pt-3.5 text-xs lg:pt-4">
          <span>{duration}</span>
          <span aria-hidden="true" className="h-0.5 self-stretch rounded-full bg-divider" />
        </div>
        <div className="flex flex-col items-end">
          <span className="text-xs">{t("arrive")}</span>
          <span className="text-[1.375rem] leading-snug font-bold tabular-nums lg:text-2xl">
            {arr}
          </span>
          {days > 0 ? (
            <span className={cn("text-xs font-semibold", open && "text-warn-foreground")}>
              {t("nextDay", { days })}
            </span>
          ) : null}
        </div>
      </div>

      <div
        className={cn(
          "flex items-center justify-between gap-2 border-t pt-2.5 text-caption lg:contents",
          open ? "border-line" : "border-dashed border-divider",
        )}
      >
        <span
          className={cn(
            "w-fit rounded-full px-2 py-0.5 text-xs font-semibold",
            !open && "max-lg:hidden",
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
            "text-[1.0625rem] font-bold text-brand-subtle-foreground tabular-nums lg:text-right lg:text-xl lg:text-inherit",
            !open && "max-lg:hidden",
          )}
        >
          {formatCurrency(Number(trip.price))}
        </span>
        {open ? null : (
          <span className="font-semibold text-warn-foreground lg:flex lg:h-11 lg:items-center lg:justify-center lg:rounded-field lg:bg-line lg:text-sm lg:text-muted">
            {blocked ? t("beforeArrival") : t("full")}
          </span>
        )}
        {open && select ? (
          <button
            type="button"
            aria-pressed={selected}
            aria-label={t("chooseTripFor", { time: dep })}
            onClick={select.onSelect}
            className="cursor-pointer after:absolute after:inset-0 after:content-[''] max-lg:absolute max-lg:inset-0 max-lg:rounded-card lg:flex lg:h-11 lg:items-center lg:justify-center lg:rounded-field lg:text-lead lg:font-semibold lg:no-underline"
          >
            <span
              className={cn(
                "max-lg:sr-only lg:flex lg:h-11 lg:w-full lg:items-center lg:justify-center lg:rounded-field",
                selected
                  ? "lg:bg-brand-subtle lg:text-brand-subtle-foreground"
                  : "lg:bg-brand lg:text-brand-foreground",
              )}
            >
              {selected ? `✓ ${t("chosenReturn")}` : t("chooseReturn")}
            </span>
          </button>
        ) : open ? (
          <Link
            href={href}
            aria-label={
              picksLeg ? t("chooseTripFor", { time: dep }) : t("selectSeatsFor", { time: dep })
            }
            className="after:absolute after:inset-0 after:content-[''] max-lg:absolute max-lg:inset-0 max-lg:rounded-card lg:flex lg:h-11 lg:items-center lg:justify-center lg:rounded-field lg:bg-brand lg:text-lead lg:font-semibold lg:text-brand-foreground lg:no-underline lg:hover:bg-brand-hover lg:hover:text-brand-foreground lg:hover:no-underline"
          >
            <span className="max-lg:sr-only">
              {picksLeg ? t("chooseReturn") : t("selectSeats")}
            </span>
          </Link>
        ) : null}
      </div>
    </li>
  );
}
