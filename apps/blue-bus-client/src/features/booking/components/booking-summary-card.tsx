"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useEffect, useRef } from "react";
import { buttonVariants } from "@/components/button";
import { LegChip } from "@/components/leg-chip";
import { useCountdown } from "@/hooks/use-countdown";
import { useTimeLocale } from "@/hooks/use-time-locale";
import {
  bangkokDateKey,
  dayOffset,
  formatClock,
  formatDate,
  formatDateTile,
  formatTripDate,
  formatTripDay,
} from "@/lib/bangkok-time";
import { stationLabel } from "@/lib/station-name";
import { cn } from "@/lib/utils";
import type { BookingSummary, BookingTab } from "@/types/booking";
import {
  EXPIRY_REFETCH_DELAY_MS,
  shouldReportExpiry,
  summaryCardModel,
  type SummaryAction,
} from "../utils/booking-list";
import { BOOKING_BADGE, joinFilled, OPERATOR_BADGE } from "../utils/booking-display";
import { money } from "./price-lines";

export interface BookingSummaryCardProps {
  summary: BookingSummary;
  tab: BookingTab;
  /** `Date.now()` when this booking's own page arrived; pairs with its `serverTime`. */
  receivedAt: number;
  /**
   * Called a moment after a pending booking's countdown reaches zero, once per
   * response that still reads it pending.
   */
  onExpired: () => void;
}

function TimerIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.2"
      strokeLinecap="round"
      aria-hidden="true"
      className="size-4.5 flex-none lg:hidden"
    >
      <circle cx="12" cy="13" r="8" />
      <path d="M12 9v4l2.5 2M9 2h6" />
    </svg>
  );
}

/** A 16px line icon drawn from its path strings. */
function LineIcon({ paths, className }: { paths: string[]; className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={cn("size-4 flex-none", className)}
    >
      {paths.map((d) => (
        <path key={d} d={d} />
      ))}
    </svg>
  );
}

const CLOCK = ["M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z", "M12 7v5l3 2"];
const PIN = [
  "M12 21s-7-6.1-7-11a7 7 0 0 1 14 0c0 4.9-7 11-7 11z",
  "M12 12.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5z",
];
const USERS = [
  "M9 11.5a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7z",
  "M2.5 20a6.5 6.5 0 0 1 13 0",
  "M16 4.5a3.5 3.5 0 0 1 0 7M18 14a6 6 0 0 1 3.5 6",
];
const SWAP = ["M4 8h14M14 4l4 4-4 4", "M20 16H6M10 12l-4 4 4 4"];
const ONE_WAY = ["M4 12h15M14 7l5 5-5 5"];
const TICKET = [
  "M4 7a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v2a2 2 0 0 0 0 4v2a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-2a2 2 0 0 0 0-4z",
  "M14 5v2M14 11v2M14 17v2",
];

// Buttons sit above the reference's stretched link (no <a> inside <a>).
const ACTION = "relative z-1 ml-auto text-lead lg:ml-0 lg:self-stretch";

function SummaryActionLink({ action, bookingId }: { action: SummaryAction; bookingId: string }) {
  const t = useTranslations("myBookings");
  const tPay = useTranslations("payment");
  const id = encodeURIComponent(bookingId);
  if (action === "pay") {
    return (
      <Link
        href={`/bookings/${id}/pay`}
        data-testid="booking-summary-pay"
        className={cn(buttonVariants({ intent: "primary" }), ACTION)}
      >
        {t("payNow")}
      </Link>
    );
  }
  if (action === "awaiting") {
    return (
      <Link
        href={`/bookings/${id}/pay`}
        data-testid="booking-summary-pay"
        className={cn(buttonVariants({ intent: "outline" }), "border-divider text-muted", ACTION)}
      >
        <span
          aria-hidden="true"
          className="size-4.5 flex-none animate-spin rounded-full border-3 border-line border-t-brand motion-reduce:animate-none"
        />
        {tPay("viewStatus")}
      </Link>
    );
  }
  if (action === "tickets") {
    return (
      <Link
        href={`/bookings/${id}/tickets`}
        data-testid="booking-summary-tickets"
        className={cn(buttonVariants({ intent: "outline" }), ACTION)}
      >
        <LineIcon paths={TICKET} className="size-4.5" />
        {t("viewTickets")}
      </Link>
    );
  }
  return null;
}

/**
 * One booking in the my-bookings list (M1–M3, D1–D2): stacked on mobile,
 * details left and money and action right from lg. The whole card links to
 * the booking through the reference's stretched link.
 */
export function BookingSummaryCard({
  summary,
  tab,
  receivedAt,
  onExpired,
}: BookingSummaryCardProps) {
  const t = useTranslations("myBookings");
  const tBooking = useTranslations("booking");
  const tCxl = useTranslations("cancellation");
  const tTicket = useTranslations("ticket");
  const locale = useTimeLocale();

  const storedPending = summary.status === "pending_payment";
  const countdown = useCountdown(
    storedPending
      ? { expiresAt: summary.expiresAt, serverTime: summary.serverTime, receivedAt }
      : null,
  );
  const countdownExpired = countdown?.tone === "expired";
  const model = summaryCardModel(summary, tab, countdownExpired);
  // Ran out while on screen (M3): the list refetches so it moves to history.
  const expiredHere = storedPending && countdownExpired;

  // Asked once per response, a moment after zero: the countdown can run out
  // before the server's deadline (the API sends whole seconds), so a refetch
  // that still reads the booking pending re-arms this and asks again a second
  // later. The timer is not cleared when a newer response lands (the awaiting
  // poll refetches every second and would starve it) or on unmount: a late
  // refetch is harmless.
  const responseKey = `${String(receivedAt)}|${summary.serverTime}`;
  const reportedKey = useRef<string | null>(null);
  useEffect(() => {
    if (!shouldReportExpiry(expiredHere, reportedKey.current, responseKey)) return;
    reportedKey.current = responseKey;
    setTimeout(onExpired, EXPIRY_REFETCH_DELAY_MS);
  }, [expiredHere, responseKey, onExpired]);

  const id = encodeURIComponent(summary.id);
  const legs = [...summary.legs].sort((a, b) => a.legIndex - b.legIndex);
  const round = legs.length > 1;
  const tile = formatDateTile(legs[0]?.trip.departureAt ?? summary.firstDepartureAt, locale);
  const passengers = t("passengers", { count: summary.passengerCount });
  const createdAt = `${formatDate(bangkokDateKey(new Date(summary.createdAt)), locale)} ${formatClock(summary.createdAt, locale)}`;

  let note: string | null = null;
  if (expiredHere) {
    note = t("expiredAt", { time: formatClock(summary.expiresAt, locale) });
  } else if (model.muted) {
    note = joinFilled([t("bookedAt", { time: createdAt }), passengers]);
  } else if (tab === "history") {
    note = t("bookedAt", { time: createdAt });
  }

  const hasFoot = model.showTotal || model.action !== null;

  return (
    <article
      data-testid="booking-summary"
      data-status={model.status}
      data-muted={model.muted ? "true" : "false"}
      className={cn(
        "relative flex flex-col gap-2.5 rounded-card border border-line bg-surface p-4 hover:border-brand-subtle-border lg:flex-row lg:items-stretch lg:gap-6 lg:px-5 lg:py-4.5",
        model.muted && "bg-subtle",
      )}
    >
      <div className="flex min-w-0 flex-col gap-2.5 lg:flex-1">
        <div className="flex items-center justify-between gap-3 lg:justify-start">
          <Link
            href={`/bookings/${id}`}
            className={cn(
              "text-lg font-bold tracking-[0.1em] text-ink tabular-nums no-underline outline-none after:absolute after:inset-0 after:rounded-card hover:text-ink hover:no-underline focus-visible:after:outline-2 focus-visible:after:outline-offset-2 focus-visible:after:outline-brand",
              model.muted && "text-faint hover:text-faint",
            )}
          >
            {summary.reference}
          </Link>
          <span
            className={cn(
              "rounded-full border px-2.5 py-1 text-caption font-semibold whitespace-nowrap",
              model.operator ? OPERATOR_BADGE : BOOKING_BADGE[model.status],
            )}
          >
            {model.operator
              ? tBooking("status.cancelledOperator")
              : tBooking(`status.${model.status}`)}
          </span>
          <span
            data-testid="booking-summary-trip-type"
            className="inline-flex items-center gap-1 rounded-full bg-neutral-subtle px-2.5 py-1 text-caption font-semibold whitespace-nowrap text-neutral-foreground max-lg:hidden"
          >
            <LineIcon paths={round ? SWAP : ONE_WAY} className="size-3.5" />
            {tTicket(round ? "tripType.roundTrip" : "tripType.oneWay")}
          </span>
        </div>
        <div className="flex items-start gap-3.5">
          <div
            data-testid="booking-summary-date"
            className={cn(
              "flex w-14.5 flex-none flex-col items-center rounded-xl bg-brand-subtle px-1 pt-1.5 pb-1.75 leading-[1.15] text-brand-subtle-foreground",
              model.muted && "bg-line/70 text-faint",
            )}
          >
            <span className="text-xs font-semibold">{tile.weekday}</span>
            <span className="text-[1.625rem] font-bold tabular-nums">{tile.day}</span>
            <span className="text-xs font-semibold whitespace-nowrap">{tile.monthYear}</span>
          </div>
          <div className="flex min-w-0 flex-1 flex-col">
            {legs.map((leg, i) => {
              const { departureAt, arrivalAt } = leg.trip;
              const days = dayOffset(departureAt, arrivalAt);
              // The tile shows the first departure; a round trip dates each leg,
              // with the year only when it differs from the tile's.
              const legDate = round
                ? formatDateTile(departureAt, locale).year === tile.year
                  ? formatTripDay(departureAt, locale)
                  : formatTripDate(departureAt, locale)
                : null;
              return (
                <div
                  key={leg.trip.id}
                  data-testid="booking-summary-leg"
                  className={cn(
                    "flex flex-col gap-1",
                    round && i > 0 && "mt-2 border-t border-dashed border-divider pt-2",
                  )}
                >
                  <span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-muted tabular-nums">
                    {round ? (
                      <LegChip tone={leg.legIndex === 0 ? "outbound" : "return"}>
                        {tTicket(leg.legIndex === 0 ? "leg.outbound" : "leg.return")}
                      </LegChip>
                    ) : null}
                    {legDate !== null ? <span>{legDate}</span> : null}
                    <span className="inline-flex items-center gap-1.5">
                      <LineIcon paths={CLOCK} />
                      <b
                        className={cn("text-base font-bold text-ink", model.muted && "text-faint")}
                      >
                        {formatClock(departureAt, locale)}
                      </b>
                      → {formatClock(arrivalAt, locale)}
                      {days > 0 ? ` (+${String(days)})` : null}
                    </span>
                  </span>
                  <span
                    className={cn(
                      "flex items-start gap-1.5 text-sm leading-[1.45] text-ink wrap-break-word",
                      model.muted && "text-faint",
                    )}
                  >
                    <LineIcon paths={PIN} className="mt-0.5 text-muted" />
                    <span>
                      {stationLabel(leg.trip.origin, locale)} →{" "}
                      {stationLabel(leg.trip.destination, locale)}
                    </span>
                  </span>
                </div>
              );
            })}
          </div>
        </div>
        {model.showCountdown && countdown ? (
          <div className="flex items-center gap-2 rounded-field border border-warn-border bg-warn-subtle px-3 py-2.5 text-sm text-warn-foreground lg:min-w-60 lg:self-start">
            <TimerIcon />
            <span className="flex-1">{t("payWithin")}</span>
            <span
              role="timer"
              data-testid="booking-summary-timer"
              className="text-lg leading-tight font-bold text-warn-strong tabular-nums"
            >
              {countdown.text}
            </span>
          </div>
        ) : null}
        {model.requestPending ? (
          <span
            data-testid="booking-summary-request-pending"
            className="inline-flex items-center gap-1.5 self-start text-caption font-semibold text-warn-foreground"
          >
            <span aria-hidden="true" className="size-2 flex-none rounded-full bg-warn-strong" />
            {tCxl("requestPendingBadge")}
          </span>
        ) : null}
        {model.operatorKey !== null ? (
          <p
            data-testid="booking-summary-operator-notice"
            className={cn(
              "rounded-field px-3 py-2 text-sm",
              model.operatorRefund === null
                ? "bg-neutral-subtle text-neutral-foreground"
                : "bg-success-subtle text-success-foreground",
            )}
          >
            <b className="font-semibold">{tCxl("cancelled.operatorTitle")}</b>{" "}
            {tCxl.rich(`cancelled.${model.operatorKey}`, {
              amount: model.operatorRefund ?? "",
              b: (chunks) => <b className="font-bold">{chunks}</b>,
            })}
          </p>
        ) : null}
      </div>
      <div
        className={cn(
          "flex flex-col gap-1 lg:w-65 lg:flex-none lg:items-end lg:gap-2.5",
          hasFoot ? "lg:justify-between" : "lg:justify-end",
        )}
      >
        {hasFoot ? (
          <div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-2 lg:contents">
            {model.showTotal ? (
              <span className="inline-flex items-center gap-1.5 text-sm text-muted tabular-nums">
                <LineIcon paths={USERS} />
                {passengers} ·{" "}
                <b className="text-base font-bold whitespace-nowrap text-ink">
                  {money(summary.total)}
                </b>
              </span>
            ) : null}
            <SummaryActionLink action={model.action} bookingId={summary.id} />
            {model.refundTag ? (
              <span
                data-testid="booking-summary-refunded"
                className="text-caption font-semibold text-muted"
              >
                {tCxl("refunded")}
              </span>
            ) : null}
          </div>
        ) : null}
        {note !== null ? (
          <span className="text-caption text-faint tabular-nums">{note}</span>
        ) : null}
      </div>
    </article>
  );
}
