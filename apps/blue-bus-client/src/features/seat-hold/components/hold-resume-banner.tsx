"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { type ReactNode } from "react";
import { holdDeadline, useCurrentHold } from "@/hooks/use-current-hold";
import { orderDeadline, useCurrentOrder } from "@/hooks/use-current-order";
import { useCountdown } from "@/hooks/use-countdown";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { orderReferences } from "@/lib/order-bookings";
import { orderPayHref } from "@/lib/order-urls";
import { useSignedIn } from "../hooks/use-signed-in";
import { resumeMessage } from "../utils/resume-message";
import { ClockIcon } from "./clock-icon";

const BAR = "border-b border-brand-subtle-border bg-brand-subtle";
const LINK =
  "mx-auto flex min-h-touch max-w-auth items-center gap-2.5 px-5 py-2.5 text-sm font-normal text-brand-subtle-foreground hover:text-brand-subtle-foreground hover:no-underline lg:max-w-6xl";

/**
 * Full-width link under the site header (H11), shown only to a signed-in
 * user: back to `/hold` while their hold is running (from lg it also names
 * the route and departure time), or else to their pending order's pay page
 * while it waits for payment.
 */
export function HoldResumeBanner() {
  const t = useTranslations("hold");
  const tBooking = useTranslations("booking");
  const locale = useTimeLocale();
  const { signedIn } = useSignedIn();
  const holdQuery = useCurrentHold({ enabled: signedIn });
  const orderQuery = useCurrentOrder({ enabled: signedIn });
  const holdSnapshot = signedIn ? holdQuery.data : undefined;
  const orderSnapshot = signedIn ? orderQuery.data : undefined;
  const holdCountdown = useCountdown(holdDeadline(holdSnapshot));
  const orderCountdown = useCountdown(orderDeadline(orderSnapshot));
  const hold = holdSnapshot?.hold;
  const first = hold?.legs[0];
  const order = orderSnapshot?.order;

  if (hold && first && holdCountdown && holdCountdown.tone !== "expired") {
    const count = hold.legs.reduce((n, leg) => n + leg.seatNos.length, 0);
    const message = resumeMessage(hold, locale);
    if (!message) return null;
    const route = t(message.routeKey, { from: message.from, to: message.to });
    return (
      <div className={BAR}>
        <Link href="/hold" data-testid="hold-resume-banner" className={LINK}>
          <ClockIcon stopwatch className="flex-none" />
          <span className="flex-1 leading-snug">
            {t.rich(message.key, {
              count,
              route,
              departure: message.departure ?? "",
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

  if (order && orderCountdown && orderCountdown.tone !== "expired") {
    return (
      <div className={BAR}>
        <Link href={orderPayHref(order.id)} data-testid="booking-resume-banner" className={LINK}>
          <ClockIcon stopwatch className="flex-none" />
          <span className="flex-1 leading-snug">
            {tBooking.rich("resume", {
              references: orderReferences(order).join(", "),
              time: orderCountdown.text,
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
