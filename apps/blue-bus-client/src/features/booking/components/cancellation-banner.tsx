"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import type { ReactNode } from "react";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { orderHref } from "@/lib/order-urls";
import { provinceName } from "@/lib/station-name";
import { cn } from "@/lib/utils";
import type { Booking } from "@/types/booking";
import { bookingSeatNos } from "../utils/booking-display";
import {
  cancelledNotice,
  formatDeparture,
  formatStamp,
  operatorAttemptUndecided,
  operatorNoticeKey,
  operatorRefund,
  type CancellationCard,
} from "../utils/cancellation";

const TONE = {
  warn: "border-warn-border bg-warn-subtle text-warn-foreground",
  info: "border-divider bg-neutral-subtle text-neutral-foreground",
  success: "border-success-border bg-success-subtle text-success-foreground",
} as const;

const CLOCK = (
  <>
    <circle cx="12" cy="13" r="8" />
    <path d="M12 9v4l2.5 2" />
  </>
);
const CROSS = (
  <>
    <circle cx="12" cy="12" r="9" />
    <path d="m9 9 6 6m0-6-6 6" />
  </>
);
const SWAP = <path d="M4 12h12m0 0-4-4m4 4-4 4M20 5v14" />;

function Banner({
  tone,
  icon,
  title,
  body,
  testId,
  className,
}: {
  tone: keyof typeof TONE;
  icon: ReactNode;
  title: string;
  body: ReactNode;
  testId: string;
  className?: string;
}) {
  return (
    <div
      role="status"
      data-testid={testId}
      className={cn(
        "flex items-start gap-2.5 rounded-field border px-3.5 py-3 text-sm leading-normal",
        TONE[tone],
        className,
      )}
    >
      <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2.2"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
        className="mt-px size-5 flex-none"
      >
        {icon}
      </svg>
      <span>
        <b className="font-semibold">{title}</b> {body}
      </span>
    </div>
  );
}

/** "ดูคำสั่งซื้อ ›" inside a banner: the order this booking was cancelled with. */
function OrderLink({ orderId }: { orderId: string }) {
  const t = useTranslations("booking");
  return (
    <Link
      href={orderHref(orderId)}
      data-testid="cancelled-order-link"
      className="inline-flex items-center gap-1 font-semibold whitespace-nowrap text-brand"
    >
      {t("viewOrder")}
      <span aria-hidden="true">›</span>
    </Link>
  );
}

export interface CancellationBannerProps {
  booking: Booking;
  /** The cancellation card's model: the orange banner goes with its pending view only. */
  card: CancellationCard;
  className?: string;
}

/**
 * The banner under the reference card (full width from lg): the orange
 * "awaiting review" one while a request is pending (C3/CD1), the grey one of
 * a cancelled booking by `cancellationReason` (C4 approved, C8 customer or
 * replaced, by an Admin, by a trip cancel: its own trip's, or the other
 * booking's, which cancelled its pending order with it). Null otherwise.
 */
export function CancellationBanner({ booking, card, className }: CancellationBannerProps) {
  const t = useTranslations("cancellation");
  const locale = useTimeLocale();

  if (booking.status === "confirmed" && card.view === "pending") {
    return (
      <Banner
        tone="warn"
        icon={CLOCK}
        title={t("pending.banner")}
        body={t("pending.bannerSince", { time: formatStamp(card.request.createdAt, locale) })}
        testId="cancellation-pending-banner"
        className={className}
      />
    );
  }
  if (booking.status !== "cancelled") return null;
  const notice = cancelledNotice(booking);
  if (notice === null) return null;

  const cancelledAt = booking.cancelledAt ?? booking.serverTime;
  if (notice === "approved") {
    const decidedAt = booking.cancellation.request?.decidedAt ?? cancelledAt;
    return (
      <Banner
        tone="info"
        icon={CROSS}
        title={t("approved.banner")}
        body={t("approved.body", { time: formatStamp(decidedAt, locale) })}
        testId="cancelled-banner"
        className={className}
      />
    );
  }
  if (notice === "operator" || notice === "withOrder") {
    const refund = operatorRefund(booking);
    const key = operatorNoticeKey(refund, operatorAttemptUndecided(booking.latestPaymentStatus));
    const money = t.rich(`cancelled.${key}`, {
      amount: refund ?? "",
      b: (chunks) => <b className="font-bold">{chunks}</b>,
    });
    return (
      <Banner
        tone={refund === null ? "info" : "success"}
        icon={CROSS}
        title={t(`cancelled.${notice}Title`)}
        body={
          notice === "operator" ? (
            money
          ) : (
            <>
              {booking.cancelledWith
                ? t.rich("cancelled.withOrderCause", {
                    reference: booking.cancelledWith.reference,
                    when: formatDeparture(booking.cancelledWith.trip.departureAt, locale),
                    route: `${provinceName(booking.cancelledWith.trip.origin, locale)} → ${provinceName(booking.cancelledWith.trip.destination, locale)}`,
                    b: (chunks) => <b className="font-bold">{chunks}</b>,
                  })
                : t("cancelled.withOrderBody")}{" "}
              {money} <OrderLink orderId={booking.orderId} />
            </>
          )
        }
        testId="cancelled-banner"
        className={className}
      />
    );
  }
  const values = {
    time: formatStamp(cancelledAt, locale),
    seats: bookingSeatNos(booking).join(", "),
  };
  return (
    <Banner
      tone="info"
      icon={notice === "replaced" ? SWAP : CROSS}
      title={t(`cancelled.${notice}Title`)}
      body={t(`cancelled.${notice}Body`, values)}
      testId="cancelled-banner"
      className={className}
    />
  );
}
