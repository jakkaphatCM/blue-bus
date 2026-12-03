"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { holdDeadline, useCurrentHold } from "@/hooks/use-current-hold";
import { useCountdown } from "@/hooks/use-countdown";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock } from "@/lib/bangkok-time";
import { stationLabel } from "@/lib/station-name";
import { useSignedIn } from "../hooks/use-signed-in";
import { ClockIcon } from "./clock-icon";

/**
 * Full-width link back to `/hold` under the site header (H11), shown only to
 * a signed-in user whose hold is still running. From lg it also names the
 * route and departure time.
 */
export function HoldResumeBanner() {
  const t = useTranslations("hold");
  const locale = useTimeLocale();
  const { signedIn } = useSignedIn();
  const query = useCurrentHold({ enabled: signedIn });
  const snapshot = signedIn ? query.data : undefined;
  const countdown = useCountdown(holdDeadline(snapshot));
  const hold = snapshot?.hold;
  const first = hold?.legs[0];
  if (!hold || !first || !countdown || countdown.tone === "expired") return null;

  const count = hold.legs.reduce((n, leg) => n + leg.seatNos.length, 0);
  const route = t("route", {
    from: stationLabel(first.trip.origin, locale),
    to: stationLabel(first.trip.destination, locale),
  });
  return (
    <div className="border-b border-brand-subtle-border bg-brand-subtle">
      <Link
        href="/hold"
        data-testid="hold-resume-banner"
        className="mx-auto flex min-h-touch max-w-auth items-center gap-2.5 px-5 py-2.5 text-sm font-normal text-brand-subtle-foreground hover:text-brand-subtle-foreground hover:no-underline lg:max-w-6xl"
      >
        <ClockIcon stopwatch className="flex-none" />
        <span className="flex-1 leading-snug">
          {t.rich("resume", {
            count,
            route,
            departure: formatClock(first.trip.departureAt, locale),
            time: countdown.text,
            trip: (chunks: ReactNode) => <span className="hidden lg:inline">{chunks}</span>,
            b: (chunks: ReactNode) => <strong className="tabular-nums">{chunks}</strong>,
          })}
        </span>
        <span className="font-semibold whitespace-nowrap">{t("resumeCta")}</span>
      </Link>
    </div>
  );
}
