"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { bookingDeadline, useCurrentBooking } from "@/hooks/use-current-booking";
import { holdDeadline, useCurrentHold } from "@/hooks/use-current-hold";
import { useCountdown } from "@/hooks/use-countdown";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock } from "@/lib/bangkok-time";
import { stationLabel } from "@/lib/station-name";
import { useSignedIn } from "../hooks/use-signed-in";
import { bookingHref } from "../utils/booking-href";
import { ClockIcon } from "./clock-icon";

const BAR = "border-b border-brand-subtle-border bg-brand-subtle";
const LINK =
  "mx-auto flex min-h-touch max-w-auth items-center gap-2.5 px-5 py-2.5 text-sm font-normal text-brand-subtle-foreground hover:text-brand-subtle-foreground hover:no-underline lg:max-w-6xl";

/**
 * Full-width link under the site header (H11), shown only to a signed-in
 * user: back to `/hold` while their hold is running (from lg it also names
 * the route and departure time), or else to their pending booking while it
 * waits for payment.
 */
export function HoldResumeBanner() {
  const t = useTranslations("hold");
  const tBooking = useTranslations("booking");
  const locale = useTimeLocale();
  const { signedIn } = useSignedIn();
  const holdQuery = useCurrentHold({ enabled: signedIn });
  const bookingQuery = useCurrentBooking({ enabled: signedIn });
  const holdSnapshot = signedIn ? holdQuery.data : undefined;
  const bookingSnapshot = signedIn ? bookingQuery.data : undefined;
  const holdCountdown = useCountdown(holdDeadline(holdSnapshot));
  const bookingCountdown = useCountdown(bookingDeadline(bookingSnapshot));
  const hold = holdSnapshot?.hold;
  const first = hold?.legs[0];
  const booking = bookingSnapshot?.booking;

  if (hold && first && holdCountdown && holdCountdown.tone !== "expired") {
    const count = hold.legs.reduce((n, leg) => n + leg.seatNos.length, 0);
    const names = {
      from: stationLabel(first.trip.origin, locale),
      to: stationLabel(first.trip.destination, locale),
    };
    const round = hold.legs.length > 1;
    const route = round ? t("routeRound", names) : t("route", names);
    return (
      <div className={BAR}>
        <Link href="/hold" data-testid="hold-resume-banner" className={LINK}>
          <ClockIcon stopwatch className="flex-none" />
          <span className="flex-1 leading-snug">
            {t.rich(round ? "resumeRound" : "resume", {
              count,
              route,
              departure: formatClock(first.trip.departureAt, locale),
              time: holdCountdown.text,
              trip: (chunks: ReactNode) => <span className="hidden lg:inline">{chunks}</span>,
              b: (chunks: ReactNode) => <strong className="tabular-nums">{chunks}</strong>,
            })}
          </span>
          <span className="font-semibold whitespace-nowrap">{t("resumeCta")}</span>
        </Link>
      </div>
    );
  }

  if (booking && bookingCountdown && bookingCountdown.tone !== "expired") {
    return (
      <div className={BAR}>
        <Link href={bookingHref(booking.id)} data-testid="booking-resume-banner" className={LINK}>
          <ClockIcon stopwatch className="flex-none" />
          <span className="flex-1 leading-snug">
            {tBooking.rich("resume", {
              reference: booking.reference,
              time: bookingCountdown.text,
              b: (chunks: ReactNode) => <strong className="tabular-nums">{chunks}</strong>,
            })}
          </span>
          <span className="font-semibold whitespace-nowrap">{t("resumeCta")}</span>
        </Link>
      </div>
    );
  }

  return null;
}
