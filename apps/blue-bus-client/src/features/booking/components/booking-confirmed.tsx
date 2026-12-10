"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { formatClock } from "@/lib/bangkok-time";
import { orderHref } from "@/lib/order-urls";
import { cn } from "@/lib/utils";
import type { Booking } from "@/types/booking";
import { formatDeadline, refundAmount } from "../utils/cancellation";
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
 * "ดูการชำระเงิน ›": the booking's order page, where its payment (the order's
 * total and attempts) is shown. The booking page itself shows only its own share.
 */
export function OrderPaymentLink({
  booking,
  testId = "booking-order-link",
  className,
}: {
  booking: Pick<Booking, "orderId">;
  testId?: string;
  className?: string;
}) {
  const t = useTranslations("booking");
  return (
    <Link
      href={orderHref(booking.orderId)}
      data-testid={testId}
      className={cn(
        "-my-2.5 flex min-h-touch items-center gap-1 self-start text-sm font-semibold text-brand",
        className,
      )}
    >
      {t("viewPayment")}
      <span aria-hidden="true">›</span>
    </Link>
  );
}

/** "ชำระเมื่อ อ. 8 ธ.ค. 2569 14:58 น.": when the booking's order was paid; null before. */
export function usePaidAtText(booking: Pick<Booking, "confirmedAt">): string | null {
  const t = useTranslations("order");
  const locale = useTimeLocale();
  return booking.confirmedAt
    ? t("paidAt", { time: formatDeadline(booking.confirmedAt, locale) })
    : null;
}

/**
 * The booking's own share (O9A, O10): "ชำระแล้ว ฿1,300.00" with the payment
 * time; once refunded, "คืนเงินแล้ว (จำลอง)" with its own refund, or its total
 * when the whole attempt was refunded (C4). Never the order's amount.
 */
export function PaidSummary({ booking }: { booking: Booking }) {
  const t = useTranslations("payment");
  const tCxl = useTranslations("cancellation");
  const paidAt = usePaidAtText(booking);
  if (booking.paymentStatus === "refunded") {
    return (
      <>
        <div className="flex items-baseline justify-between gap-3">
          <span className="text-lead font-semibold">{tCxl("refunded")}</span>
          <span data-testid="booking-refunded" className="text-heading font-bold tabular-nums">
            {money(refundAmount(booking) ?? booking.total)}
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
      {paidAt ? <span className="text-caption text-muted tabular-nums">{paidAt}</span> : null}
    </>
  );
}
