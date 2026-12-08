"use client";

import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { useCountdown } from "@/hooks/use-countdown";
import { holdDeadline } from "@/hooks/use-current-hold";
import { useErrorText } from "@/hooks/use-error-text";
import { fieldErrorMessageKey } from "@/lib/error-messages";
import type { MineHold } from "../hooks/use-seat-hold-flow";
import type { LegFieldError } from "../utils/hold-decision";
import { ClockIcon } from "./clock-icon";

/**
 * The banner's text: the held seats (per leg on a round trip, "ขาไป 2C, 2D ·
 * ขากลับ 2A, 2B", like the replace sheet) and the time left.
 */
export function MineText({ seatNosByLeg, time }: { seatNosByLeg: string[][]; time: string }) {
  const t = useTranslations("hold");
  const tBooking = useTranslations("booking");
  const [outbound, ret] = seatNosByLeg;
  const seats =
    outbound && ret
      ? tBooking("pendingNewSeatsRound", { outbound: outbound.join(", "), ret: ret.join(", ") })
      : seatNosByLeg.flat().join(", ");
  return (
    <>
      {t.rich("mine", {
        seats,
        time,
        timer: (chunks: ReactNode) => (
          <span role="timer" className="tabular-nums">
            {chunks}
          </span>
        ),
      })}
    </>
  );
}

/**
 * "You already hold these seats" on the seat map (H24). Not a live region:
 * the time inside ticks every second and would be read out each time.
 */
function MineBanner({ mine }: { mine: MineHold }) {
  // The countdown ticks here only, not on the whole seat board.
  const countdown = useCountdown(holdDeadline(mine.snapshot));
  if (!countdown || countdown.tone === "expired") return null;
  return (
    <div
      data-testid="seat-mine-banner"
      className="flex items-start gap-2.5 rounded-field border border-brand-subtle-border bg-brand-subtle px-3 py-2.5 text-sm leading-normal text-brand-subtle-foreground lg:px-3.5 lg:py-3"
    >
      <ClockIcon className="mt-px flex-none" />
      <span>
        <MineText seatNosByLeg={mine.seatNosByLeg} time={countdown.text} />
      </span>
    </div>
  );
}

export interface HoldNoticesProps {
  mine: MineHold | null;
  failedSeats: string[];
  errorCode: string | null;
  /** A validation error's leg field code, shown as `fieldErrors.<code>` instead of `errorCode`. */
  fieldError?: LegFieldError | null;
}

/** What the hold flow has to say above the seat summary. */
export function HoldNotices({ mine, failedSeats, errorCode, fieldError }: HoldNoticesProps) {
  const t = useTranslations("hold");
  const tAll = useTranslations();
  const { formError } = useErrorText();
  return (
    <>
      {failedSeats.length > 0 ? (
        <Alert tone="error" data-testid="hold-failed-alert">
          {t.rich("failed", {
            b: (chunks: ReactNode) => <strong>{chunks}</strong>,
            seats: failedSeats.join(", "),
          })}
        </Alert>
      ) : null}
      {errorCode ? (
        <Alert tone="error" data-testid="hold-error-alert">
          {fieldError
            ? tAll(fieldErrorMessageKey(fieldError.code), fieldError.params)
            : formError(errorCode)}
        </Alert>
      ) : null}
      {mine ? <MineBanner mine={mine} /> : null}
    </>
  );
}
