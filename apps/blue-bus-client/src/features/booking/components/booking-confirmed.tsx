"use client";

import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock } from "@/lib/bangkok-time";
import type { Booking } from "@/types/booking";
import { formatStamp } from "../utils/cancellation";
import { money } from "./price-lines";

/** BKG-06: "ชำระเงินสำเร็จ การจองได้รับการยืนยันเมื่อ 14:58 น." (M4, D4). */
export function ConfirmedAlert({ booking, className }: { booking: Booking; className?: string }) {
  const t = useTranslations("payment");
  const locale = useTimeLocale();
  const time = formatClock(booking.confirmedAt ?? booking.serverTime, locale);
  return (
    <Alert tone="success" data-testid="booking-confirmed-alert" className={className}>
      <b>{t("confirmedTitle")}</b>{" "}
      {t(booking.tickets.length > 0 ? "confirmedBodyTickets" : "confirmedBody", { time })}
    </Alert>
  );
}

/**
 * "ชำระแล้ว ฿1,100.00" with the confirmation time; once an approved
 * cancellation refunded it, "คืนเงินแล้ว (จำลอง)" with the refunded amount (C4).
 */
export function PaidSummary({ booking }: { booking: Booking }) {
  const t = useTranslations("payment");
  const tCxl = useTranslations("cancellation");
  const locale = useTimeLocale();
  if (booking.paymentStatus === "refunded") {
    const refunded = booking.payments.find((p) => p.status === "refunded");
    const paidAt = booking.confirmedAt
      ? tCxl("approved.paidAt", { time: formatStamp(booking.confirmedAt, locale) })
      : null;
    return (
      <>
        <div className="flex items-baseline justify-between gap-3">
          <span className="text-lead font-semibold">{tCxl("refunded")}</span>
          <span data-testid="booking-refunded" className="text-heading font-bold tabular-nums">
            {money(refunded?.amount ?? booking.total)}
          </span>
        </div>
        <span className="text-caption text-muted tabular-nums">
          {paidAt ? `${paidAt} · ` : null}
          {tCxl("noRealTransfer")}
        </span>
      </>
    );
  }
  return (
    <>
      <div className="flex items-baseline justify-between gap-3">
        <span className="text-lead font-semibold">{t("paid")}</span>
        <span data-testid="booking-paid" className="text-2xl font-bold tabular-nums">
          {money(booking.total)}
        </span>
      </div>
      {booking.confirmedAt ? (
        <span className="text-caption text-muted">
          {t("paidAt", { time: formatClock(booking.confirmedAt, locale) })}
        </span>
      ) : null}
    </>
  );
}

/** PAY-09: the result arrived after the deadline, so the money goes back (M5, D5). */
export function RefundAlert({ booking, seatNos }: { booking: Booking; seatNos: string[] }) {
  const t = useTranslations("payment");
  const locale = useTimeLocale();
  const refund = booking.payments.find((p) => p.status === "refund_required");
  return (
    <Alert tone="warn" data-testid="booking-refund-alert">
      {t("refundNotice", {
        amount: money(refund?.amount ?? booking.total),
        time: formatClock(booking.expiresAt, locale),
      })}{" "}
      <b>{t("refundNote")}</b> {t("seatsReleased", { seats: seatNos.join(", ") })}
    </Alert>
  );
}
