"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { formatCurrency } from "@/lib/format-currency";
import { formatDateTimeWithYear, formatTime, type Locale } from "@/lib/format-date";
import type { BookingAttempt, BookingDetail, GatewayRefund } from "../types";
import { bookingHref } from "../utils/filters";
import { attemptsSummary } from "../utils/payment-summary";
import { PAYMENT_STATUS_KEY } from "../utils/labels";
import { CardHead, DetailCard } from "./detail-parts";
import { PaymentStatusBadge } from "./status-badge";

const baht = (amount: string) => formatCurrency(Number(amount));

interface Overrun {
  unit: "seconds" | "minutes" | "hours";
  count: number;
}

/** How long after the order's deadline the money arrived, in the largest whole unit. */
function overrunOf(expiresAt: string, resolvedAt: string): Overrun {
  const seconds = Math.max(
    1,
    Math.round((new Date(resolvedAt).getTime() - new Date(expiresAt).getTime()) / 1000),
  );
  if (seconds < 60) return { unit: "seconds", count: seconds };
  if (seconds < 3600) return { unit: "minutes", count: Math.floor(seconds / 60) };
  return { unit: "hours", count: Math.floor(seconds / 3600) };
}

/** D3: why this attempt's money is owed back. No action here: refunds are settled by the payment gateway. */
function RefundWarning({ booking, attempt }: { booking: BookingDetail; attempt?: BookingAttempt }) {
  const t = useTranslations("bookings.detail.payment");
  const locale = useLocale() as Locale;
  const amount = baht(attempt?.amount ?? booking.order.total);
  let text: string;
  if (attempt?.late && attempt.resolvedAt) {
    const overrun = overrunOf(booking.expiresAt, attempt.resolvedAt);
    text = t("lateRefund", {
      time: formatDateTimeWithYear(attempt.resolvedAt, locale),
      overrun: t(`overrun.${overrun.unit}`, { count: overrun.count }),
      amount,
    });
  } else {
    text = t("refundRequired", { amount });
  }
  return (
    <Alert tone="warn" data-testid="payment-refund-warning">
      {text}
    </Alert>
  );
}

function AttemptRow({ attempt, n }: { attempt: BookingAttempt; n: number }) {
  const t = useTranslations("bookings.detail.payment");
  const locale = useLocale() as Locale;
  const when =
    attempt.late && attempt.resolvedAt
      ? t("sentAndResult", {
          sent: formatDateTimeWithYear(attempt.createdAt, locale),
          result: formatTime(attempt.resolvedAt),
        })
      : formatDateTimeWithYear(attempt.resolvedAt ?? attempt.createdAt, locale);
  const failure = attempt.failureReason ? t(`failure.${attempt.failureReason}`) : null;
  return (
    <li className="flex flex-wrap items-center justify-between gap-x-2 gap-y-1 border-t border-line py-2 text-sm first:border-t-0">
      <span className="font-medium tabular-nums">
        {t("attempt", { n, amount: baht(attempt.amount) })}
      </span>
      <PaymentStatusBadge status={attempt.status} />
      <span className="w-full text-caption text-faint tabular-nums">
        {failure ? `${when} · ${failure}` : when}
        {attempt.gatewayFailureCode
          ? ` · ${t("gatewayCode", { code: attempt.gatewayFailureCode })}`
          : null}
      </span>
      {attempt.gateway === "omise" && attempt.gatewayChargeId ? (
        <span
          data-testid="payment-charge-id"
          className="w-full break-all font-mono text-caption text-faint select-all"
        >
          {attempt.gatewayChargeId}
        </span>
      ) : null}
    </li>
  );
}

/** One refund job: amount, status, the gateway's refund ID, and the error only when it failed. */
function RefundRow({ refund }: { refund: GatewayRefund }) {
  const t = useTranslations("bookings.detail.payment");
  const locale = useLocale() as Locale;
  return (
    <li
      data-testid="payment-gateway-refund"
      className="flex flex-wrap items-center justify-between gap-x-2 gap-y-1 border-t border-line py-2 text-sm first:border-t-0"
    >
      <span className="font-medium tabular-nums">{baht(refund.amount)}</span>
      <span className="text-caption font-semibold">{t(`refundStatus.${refund.status}`)}</span>
      <span className="w-full text-caption text-faint tabular-nums">
        {formatDateTimeWithYear(refund.createdAt, locale)}
      </span>
      {refund.gatewayRefundId ? (
        <span className="w-full break-all font-mono text-caption text-faint select-all">
          {t("gatewayRefundId", { id: refund.gatewayRefundId })}
        </span>
      ) : null}
      {refund.status === "failed" && refund.lastError ? (
        <span className="w-full break-words text-caption text-danger">
          {t("refundError", { error: refund.lastError })}
        </span>
      ) : null}
    </li>
  );
}

/** D-m: "ความพยายาม 2 ครั้ง · ล่าสุดสำเร็จ 11 ธ.ค. 69 09:15", below md only. */
function MobileSummary({ booking }: { booking: BookingDetail }) {
  const t = useTranslations("bookings");
  const locale = useLocale() as Locale;
  const summary = attemptsSummary(booking.attempts);
  return (
    <p
      data-testid="payment-summary-mobile"
      className="text-caption text-muted tabular-nums md:hidden"
    >
      {summary
        ? t("detail.payment.summary", {
            count: summary.count,
            status: t(PAYMENT_STATUS_KEY[summary.status]),
            time: formatDateTimeWithYear(summary.at, locale),
          })
        : t("detail.payment.noAttempts")}
    </p>
  );
}

/**
 * The payment card (D1, D3): the booking's own total, the shared-order notice
 * naming the order's other booking, the order's attempts newest first, and the
 * D3 explanation when the shown status is `refund_required`.
 */
export function PaymentCard({ booking }: { booking: BookingDetail }) {
  const t = useTranslations("bookings.detail.payment");
  const { attempts, order } = booking;
  const paid = attempts.some((a) => a.status === "succeeded");
  return (
    <DetailCard testId="booking-payment-card">
      <CardHead title={t("title")} aside={<PaymentStatusBadge status={booking.paymentStatus} />} />
      {booking.paymentStatus === "refund_required" ? (
        <RefundWarning
          booking={booking}
          attempt={attempts.find((a) => a.status === "refund_required")}
        />
      ) : null}
      <div className="flex items-center justify-between gap-2 text-sm">
        <span className="text-muted">{t("bookingTotal")}</span>
        <b className="tabular-nums">{baht(booking.total)}</b>
      </div>
      <MobileSummary booking={booking} />
      {/* D-m shows only the line above; the notice and the attempt rows are md+ (D1). */}
      <div data-testid="payment-full" className="flex flex-col gap-3 max-md:hidden">
        {order.others.length > 0 ? (
          <p
            data-testid="payment-shared-order"
            className="rounded-field bg-brand-subtle px-3 py-2 text-caption text-brand-subtle-foreground"
          >
            {t("sameOrder")}{" "}
            {order.others.map((other, i) => (
              <span key={other.id}>
                {i > 0 ? ", " : null}
                <Link href={bookingHref(other.id)} className="font-bold text-brand hover:underline">
                  {other.reference}
                </Link>
              </span>
            ))}
            {` · ${t(paid ? "paidOnce" : "orderTotal", { total: baht(order.total) })}`}
          </p>
        ) : null}
        {attempts.length === 0 ? (
          <p className="text-sm text-muted">{t("noAttempts")}</p>
        ) : (
          <div className="flex flex-col gap-1">
            <h3 className="text-caption font-semibold text-muted">
              {t("attempts", { count: attempts.length })}
            </h3>
            <ol className="flex flex-col">
              {attempts.map((attempt, i) => (
                <AttemptRow key={attempt.id} attempt={attempt} n={attempts.length - i} />
              ))}
            </ol>
          </div>
        )}
      </div>
      {booking.gatewayRefunds.length > 0 ? (
        <div data-testid="payment-gateway-refunds" className="flex flex-col gap-1">
          <h3 className="text-caption font-semibold text-muted">{t("refunds")}</h3>
          <ul className="flex flex-col">
            {booking.gatewayRefunds.map((refund) => (
              <RefundRow key={refund.id} refund={refund} />
            ))}
          </ul>
        </div>
      ) : null}
    </DetailCard>
  );
}
