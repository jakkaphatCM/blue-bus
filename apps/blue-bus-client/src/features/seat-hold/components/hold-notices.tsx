"use client";

import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { useCountdown } from "@/hooks/use-countdown";
import { holdDeadline } from "@/hooks/use-current-hold";
import { useErrorText } from "@/hooks/use-error-text";
import type { MineHold } from "../hooks/use-seat-hold-flow";
import { ClockIcon } from "./clock-icon";

/**
 * "You already hold these seats" on the seat map (H24). Not a live region:
 * the time inside ticks every second and would be read out each time.
 */
function MineBanner({ mine }: { mine: MineHold }) {
  const t = useTranslations("hold");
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
        {t.rich("mine", {
          seats: mine.seatNos.join(", "),
          time: countdown.text,
          timer: (chunks: ReactNode) => (
            <span role="timer" className="tabular-nums">
              {chunks}
            </span>
          ),
        })}
      </span>
    </div>
  );
}

export interface HoldNoticesProps {
  mine: MineHold | null;
  failedSeats: string[];
  errorCode: string | null;
}

/** What the hold flow has to say above the seat summary. */
export function HoldNotices({ mine, failedSeats, errorCode }: HoldNoticesProps) {
  const t = useTranslations("hold");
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
          {formError(errorCode)}
        </Alert>
      ) : null}
      {mine ? <MineBanner mine={mine} /> : null}
    </>
  );
}
