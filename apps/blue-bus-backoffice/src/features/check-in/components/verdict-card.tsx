"use client";

import type { ReactNode } from "react";
import { useLocale, useTranslations } from "next-intl";
import { formatTime, formatTripDate, type Locale } from "@/lib/format-date";
import { routeLabel } from "@/lib/station-label";
import { cn } from "@/lib/utils";
import type { CheckInOutcome, CheckInVerdict } from "../types";
import { verdictTone } from "../utils/verdict";
import { TONE_CLASS, useWho } from "./check-in-parts";

/** One glyph per outcome (C6). */
export const OUTCOME_ICON: Record<CheckInOutcome, string> = {
  valid: "✓",
  checked_in: "✓",
  already_checked_in: "✓",
  wrong_trip: "⇄",
  too_early: "⏱",
  departed: "→",
  ticket_cancelled: "✕",
  trip_cancelled: "✕",
  not_paid: "฿",
  invalid_code: "!",
};

export interface VerdictCardProps {
  verdict: CheckInVerdict;
  viewerId: string;
  /** Rendered under the card; the "เช็กอิน" button for `valid`. */
  action?: ReactNode;
  /** The scanner's done sheet: the title, then one line instead of the details list. */
  compact?: boolean;
  testId?: string;
}

/** One ticket's verdict (C6): tone, title, the reason, then who and where. */
export function VerdictCard({
  verdict,
  viewerId,
  action,
  compact = false,
  testId = "verdict-card",
}: VerdictCardProps) {
  const t = useTranslations("checkIn");
  const locale = useLocale() as Locale;
  const who = useWho();
  const { outcome } = verdict;
  const tone = verdictTone(outcome);

  let body = "";
  if (outcome === "already_checked_in" && verdict.checkIn) {
    body = t("outcome.already_checked_in.body", {
      time: formatTime(verdict.checkIn.at),
      staff: who.staff(verdict.checkIn, viewerId),
      method: who.method(verdict.checkIn.method),
    });
  } else if (outcome === "wrong_trip" && verdict.realTrip) {
    const r = verdict.realTrip;
    body = t("outcome.wrong_trip.body", {
      trip: `${formatTime(r.departureAt)} ${routeLabel(r.origin, r.destination, locale)} · ${formatTripDate(r.departureAt, locale)}`,
    });
  } else if (outcome === "too_early" && verdict.opensAt) {
    body = t("outcome.too_early.body", { time: formatTime(verdict.opensAt) });
  } else if (outcome === "not_paid") {
    body = t("outcome.not_paid.body", { reference: verdict.bookingReference });
  } else if (
    outcome !== "valid" &&
    outcome !== "checked_in" &&
    outcome !== "already_checked_in" &&
    outcome !== "wrong_trip" &&
    outcome !== "too_early"
  ) {
    body = t(`outcome.${outcome}.body`);
  }

  // An invalid code names no ticket; a not-paid booking has none.
  const showTicket = outcome !== "invalid_code" && outcome !== "not_paid";
  const booking =
    verdict.paymentStatus === "refunded"
      ? t("verdict.bookingRefunded", { reference: verdict.bookingReference })
      : verdict.paymentStatus === "paid" || verdict.paymentStatus === "succeeded"
        ? t("verdict.bookingPaid", { reference: verdict.bookingReference })
        : verdict.bookingReference;

  return (
    <div data-testid={testId} data-outcome={outcome} data-tone={tone}>
      <div
        className={cn(
          "rounded-card border-2 p-4 text-ink",
          TONE_CLASS[tone].border,
          compact && tone === "ok" ? "bg-success-subtle" : "bg-surface",
        )}
      >
        <div className="flex items-center gap-2.5">
          <span
            aria-hidden="true"
            className={cn(
              "inline-flex size-7 flex-none items-center justify-center rounded-full text-base leading-none font-bold text-white",
              TONE_CLASS[tone].icon,
            )}
          >
            {OUTCOME_ICON[outcome]}
          </span>
          <p className={cn("text-lg font-bold", TONE_CLASS[tone].title)}>
            {t(`outcome.${outcome}.title`)}
          </p>
        </div>
        {body ? <p className="mt-2 text-sm leading-snug">{body}</p> : null}
        {compact && showTicket ? (
          <p data-testid="verdict-compact" className="mt-2 text-sm text-ink">
            {[
              verdict.passengerName,
              t("verdict.seatShort", { seat: verdict.seatNo }),
              verdict.checkIn ? formatTime(verdict.checkIn.at) : null,
            ]
              .filter(Boolean)
              .join(" · ")}
          </p>
        ) : null}
        {showTicket && !compact ? (
          <dl className="mt-3 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm text-ink">
            {verdict.passengerName ? (
              <>
                <dt className="text-muted">{t("verdict.passenger")}</dt>
                <dd data-testid="verdict-passenger" className="font-semibold">
                  {verdict.passengerName}
                </dd>
              </>
            ) : null}
            {verdict.seatNo ? (
              <>
                <dt className="text-muted">{t("verdict.seat")}</dt>
                <dd data-testid="verdict-seat" className="font-semibold tabular-nums">
                  {verdict.seatNo}
                </dd>
              </>
            ) : null}
            {verdict.bookingReference ? (
              <>
                <dt className="text-muted">{t("verdict.booking")}</dt>
                <dd data-testid="verdict-booking" className="font-semibold tabular-nums">
                  {booking}
                </dd>
              </>
            ) : null}
          </dl>
        ) : null}
      </div>
      {action ? <div className="mt-3">{action}</div> : null}
    </div>
  );
}
