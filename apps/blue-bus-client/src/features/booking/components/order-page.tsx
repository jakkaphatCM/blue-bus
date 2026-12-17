"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useId } from "react";
import { Alert } from "@/components/alert";
import { buttonVariants } from "@/components/button";
import { PageMain } from "@/components/page-main";
import { homeHref } from "@/features/seat-hold";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { bangkokDateKey, dayOffset, formatClock, formatDateTile } from "@/lib/bangkok-time";
import { formatPhone } from "@/lib/format-phone";
import { bookingsByDeparture } from "@/lib/order-bookings";
import { isAwaitingResult, latestPayment } from "@/lib/order-payment";
import { orderPayHref } from "@/lib/order-urls";
import { stationLabel } from "@/lib/station-name";
import { seatsHrefForLegs } from "@/lib/trip-urls";
import { cn } from "@/lib/utils";
import type { Payment } from "@/types/booking";
import type { Order, OrderBooking } from "@/types/order";
import { useOrder } from "../api/use-orders";
import { BOOKING_BADGE, OPERATOR_BADGE } from "../utils/booking-display";
import { displayBookingStatus } from "../utils/booking-list";
import {
  cancelledNotice,
  formatDeadline,
  formatStamp,
  operatorAttemptUndecided,
} from "../utils/cancellation";
import { ORDER_BADGE, orderNotice, orderSeatNos, type OrderNotice } from "../utils/order-display";
import { BookingLoadError, BookingLoading } from "./booking-states";
import { CLOCK, LineIcon, PIN, USERS } from "./line-icon";
import { PaymentAttempts } from "./payment-attempts";
import { money } from "./price-lines";
import { SeatChip } from "./seat-chip";

const CARD = "flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5";
const BADGE =
  "flex-none rounded-full border px-2.5 py-1 text-caption font-semibold whitespace-nowrap";

/** The attempt behind a refund notice: the one with that status, newest first. */
function attemptWith(order: Order, status: Payment["status"]): Payment | undefined {
  return order.payments.find((p) => p.status === status);
}

/**
 * PAY-09 for the whole order (O6): a success arrived that could not confirm
 * the bookings, so its amount goes back. Once the order expired or was
 * cancelled its seats are already free for others.
 */
function RefundAlert({ order }: { order: Order }) {
  const t = useTranslations("order");
  const tPay = useTranslations("payment");
  const locale = useTimeLocale();
  const count = order.bookings.length;
  const amount = money(attemptWith(order, "refund_required")?.amount ?? order.total);
  const time = formatClock(order.expiresAt, locale);
  let lead: string;
  if (order.status === "expired") {
    lead =
      count > 1
        ? t("refundExpiredAll", { amount, time, count })
        : t("refundExpiredOne", { amount, time });
  } else {
    lead = t("refundOther", { amount });
  }
  const released = order.status === "expired" || order.status === "cancelled";
  return (
    <Alert tone="warn" data-testid="order-refund-alert">
      {lead} <b className="font-bold">{tPay("refundNote")}</b>
      {released ? ` ${tPay("seatsReleased", { seats: orderSeatNos(order).join(", ") })}` : null}
    </Alert>
  );
}

/** Why a cancelled order was cancelled: by the customer, by a new hold, or by a trip cancel. */
function CancelledAlert({ order }: { order: Order }) {
  const t = useTranslations("order");
  const tCxl = useTranslations("cancellation.cancelled");
  const locale = useTimeLocale();
  const seats = orderSeatNos(order).join(", ");
  const time = order.cancelledAt ? formatStamp(order.cancelledAt, locale) : "";
  let title: string;
  let body: string;
  if (order.cancellationReason === "trip_cancelled") {
    title = t("tripCancelTitle");
    body = `${t("tripCancelBody")} ${tCxl(
      operatorAttemptUndecided(latestPayment(order)?.status ?? null)
        ? "operatorPendingBody"
        : "operatorUnpaidBody",
    )}`;
  } else if (order.cancellationReason === "replaced") {
    title = t("cancelledTitle");
    body = tCxl("replacedBody", { time, seats });
  } else {
    title = order.cancellationReason === "customer" ? t("customerTitle") : t("cancelledTitle");
    body = tCxl("customerBody", { time, seats });
  }
  return (
    <Alert tone="info" data-testid="order-cancelled-alert">
      <b className="font-semibold">{title}</b> {body}
    </Alert>
  );
}

/** The message the order page leads with (O4–O7), full width above both columns. */
function NoticeAlert({ order, notice }: { order: Order; notice: OrderNotice }) {
  const t = useTranslations("order");
  const tPay = useTranslations("payment");
  const locale = useTimeLocale();
  const count = order.bookings.length;
  switch (notice) {
    case "paid": {
      const time = formatClock(order.paidAt ?? order.serverTime, locale);
      // Bookings cancelled after payment have no tickets: stop saying they are ready.
      const later = order.bookings.filter((b) => b.status === "cancelled" || b.refund).length;
      let body: string;
      if (later > 0) body = t("paidBodyLater", { time, count: later });
      else if (count > 1) body = t("paidBodyAll", { count, time });
      else body = t("paidBodyOne", { time });
      return (
        <Alert tone="success" data-testid="order-paid-alert">
          <b className="font-semibold">{tPay("confirmedTitle")}</b> {body}
        </Alert>
      );
    }
    case "refundRequired":
      return <RefundAlert order={order} />;
    case "tripCancelRefund":
      return (
        <Alert tone="success" data-testid="order-trip-cancel-alert">
          <b className="font-semibold">{t("tripCancelTitle")}</b>{" "}
          {t.rich("tripCancelRefundBody", {
            amount: money(attemptWith(order, "refunded")?.amount ?? order.total),
            b: (chunks) => <b className="font-bold">{chunks}</b>,
          })}
        </Alert>
      );
    case "expired":
      return (
        <Alert tone="error" data-testid="order-expired-alert">
          {t("expiredBody", {
            time: formatClock(order.expiresAt, locale),
            seats: orderSeatNos(order).join(", "),
          })}
        </Alert>
      );
    case "cancelled":
      return <CancelledAlert order={order} />;
    default:
      return (
        <Alert tone="info" data-testid="order-pending-alert">
          {isAwaitingResult(order)
            ? tPay("waitingTitle")
            : t("pendingBody", { time: formatClock(order.expiresAt, locale) })}
        </Alert>
      );
  }
}

/**
 * One booking of the order (O4-A): reference and status, the date tile,
 * times, route, seats, its own amount and a link to it. No leg label: after
 * payment each booking stands on its own. Only a booking whose own trip was
 * cancelled reads "cancelled by the operator" (O7).
 */
function OrderBookingCard({ booking, serverTime }: { booking: OrderBooking; serverTime: string }) {
  const t = useTranslations("order");
  const tBooking = useTranslations("booking");
  const tList = useTranslations("myBookings");
  const locale = useTimeLocale();
  const { trip } = booking;
  const status = displayBookingStatus(booking.status, trip.arrivalAt, serverTime);
  const muted = status === "expired" || status === "cancelled";
  const operator = status === "cancelled" && cancelledNotice(booking) === "operator";
  const tile = formatDateTile(trip.departureAt, locale);
  const days = dayOffset(trip.departureAt, trip.arrivalAt);
  const price = booking.seats[0]?.price ?? trip.price;
  return (
    <article data-testid="order-booking" data-status={status} className={CARD}>
      <div className="flex items-center justify-between gap-3">
        <span
          className={cn("text-xl font-bold tracking-[0.1em] tabular-nums", muted && "text-faint")}
        >
          {booking.reference}
        </span>
        <span className={cn(BADGE, operator ? OPERATOR_BADGE : BOOKING_BADGE[status])}>
          {operator ? tBooking("status.cancelledOperator") : tBooking(`status.${status}`)}
        </span>
      </div>
      <div className="flex items-start gap-3.5">
        <div
          className={cn(
            "flex w-14.5 flex-none flex-col items-center rounded-xl bg-brand-subtle px-1 pt-1.5 pb-1.75 leading-[1.15] text-brand-subtle-foreground",
            muted && "bg-line/70 text-faint",
          )}
        >
          <span className="text-xs font-semibold">{tile.weekday}</span>
          <span className="text-[1.625rem] font-bold tabular-nums">{tile.day}</span>
          <span className="text-xs font-semibold whitespace-nowrap">{tile.monthYear}</span>
        </div>
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <span className="inline-flex flex-wrap items-center gap-x-1.5 text-sm text-muted tabular-nums">
            <LineIcon paths={CLOCK} />
            <b className={cn("text-base font-bold text-ink", muted && "text-faint")}>
              {formatClock(trip.departureAt, locale)}
            </b>
            → {formatClock(trip.arrivalAt, locale)}
            {days > 0 ? (
              <span className="text-caption">({tBooking("nextDay", { days })})</span>
            ) : null}
          </span>
          <span
            className={cn(
              "flex items-start gap-1.5 text-sm leading-[1.45] wrap-break-word",
              muted && "text-faint",
            )}
          >
            <LineIcon paths={PIN} className="mt-0.5 text-muted" />
            <span>
              {stationLabel(trip.origin, locale)} → {stationLabel(trip.destination, locale)}
            </span>
          </span>
          <span className="flex flex-wrap items-center gap-1.5 text-muted">
            <LineIcon paths={USERS} />
            {booking.seats.map((s) => (
              <SeatChip key={s.seatNo} seatNo={s.seatNo} muted={muted} />
            ))}
            <span className="text-caption">
              {tList("passengers", { count: booking.passengers.length })}
            </span>
          </span>
        </div>
      </div>
      <div className="h-px bg-line" />
      <div className="flex flex-wrap items-center justify-between gap-3">
        <span className="text-sm">
          <span className="text-caption text-muted tabular-nums">
            {tBooking("seatsTimesPrice", { count: booking.seats.length, price: money(price) })}
          </span>{" "}
          <b className="ml-1 text-base font-bold tabular-nums">{money(booking.total)}</b>
        </span>
        <Link
          href={`/bookings/${encodeURIComponent(booking.id)}`}
          data-testid="order-booking-view"
          className={cn(buttonVariants({ intent: "outline" }), "font-semibold")}
        >
          {t("viewBooking")}
          <span aria-hidden="true">›</span>
        </Link>
      </div>
    </article>
  );
}

/** "สรุปการชำระ" (O4-A side column): each booking's share, then what happened to the money. */
function PaymentSummaryCard({ order, notice }: { order: Order; notice: OrderNotice }) {
  const t = useTranslations("order");
  const tPay = useTranslations("payment");
  const tBooking = useTranslations("booking");
  const tCxl = useTranslations("cancellation");
  const locale = useTimeLocale();
  const titleId = useId();
  const bookings = bookingsByDeparture(order);

  let totalLabel = t("orderTotal");
  if (notice === "paid") totalLabel = tPay("paid");
  if (notice === "tripCancelRefund") totalLabel = tCxl("refunded");
  const refunded = attemptWith(order, "refunded");
  const due = attemptWith(order, "refund_required");

  return (
    <section aria-labelledby={titleId} className={cn(CARD, "gap-2.5")}>
      <h2 id={titleId} className="text-lead font-semibold">
        {t("summaryTitle")}
      </h2>
      {bookings.map((b) => (
        <div
          key={b.id}
          className="flex items-baseline justify-between gap-3 text-caption text-muted"
        >
          <span>
            {t("summaryLine", {
              reference: b.reference,
              count: b.seats.length,
              price: money(b.seats[0]?.price ?? b.trip.price),
            })}
          </span>
          <span className="tabular-nums">{money(b.total)}</span>
        </div>
      ))}
      <div className="h-px bg-line" />
      <div className="flex items-baseline justify-between gap-3">
        <span className="text-lead font-semibold">{totalLabel}</span>
        <span data-testid="order-total" className="text-2xl font-bold tabular-nums">
          {money(refunded && notice === "tripCancelRefund" ? refunded.amount : order.total)}
        </span>
      </div>
      {notice === "refundRequired" ? (
        <>
          <div className="flex items-baseline justify-between gap-3 font-semibold text-warn-foreground">
            <span>{t("refundDue")}</span>
            <span className="tabular-nums">{money(due?.amount ?? order.total)}</span>
          </div>
          <span className="text-caption text-muted">
            {order.status === "expired" ? `${t("refundDueLate")} · ` : null}
            {tCxl("refundToPaymentMethod")}
          </span>
        </>
      ) : null}
      {notice === "tripCancelRefund" ? (
        <span className="text-caption text-muted tabular-nums">
          {refunded?.resolvedAt
            ? `${t("refundedLate", { time: formatClock(refunded.resolvedAt, locale) })} · `
            : null}
          {tCxl("refundToPaymentMethod")}
        </span>
      ) : null}
      {notice === "paid" && order.paidAt ? (
        <span className="text-caption text-muted tabular-nums">
          {t("paidAt", { time: formatDeadline(order.paidAt, locale) })}
        </span>
      ) : null}
      {bookings.map((b) =>
        b.refund ? (
          <div
            key={b.id}
            data-testid="order-booking-refund"
            className="flex items-baseline justify-between gap-3 text-sm text-muted"
          >
            <span>{t("bookingRefunded", { reference: b.reference })}</span>
            <span className="tabular-nums">{money(b.refund.amount)}</span>
          </div>
        ) : null,
      )}
      <div className="h-px bg-line" />
      <span className="text-caption text-muted tabular-nums">
        {tBooking("contactLine", {
          phone: formatPhone(order.contact.phone),
          email: order.contact.email,
        })}
      </span>
    </section>
  );
}

/** The call to action under the summary: pay a pending order, or pick or search again. */
function NextStep({ order, notice }: { order: Order; notice: OrderNotice }) {
  const t = useTranslations("order");
  const tPay = useTranslations("payment");
  const tBooking = useTranslations("booking");
  const primary = buttonVariants({ intent: "primary", size: "lg", block: true });
  const bookings = bookingsByDeparture(order);
  if (notice === null) {
    return (
      <Link href={orderPayHref(order.id)} data-testid="order-pay" className={primary}>
        {isAwaitingResult(order)
          ? tPay("viewStatus")
          : tBooking("pay", { amount: money(order.total) })}
      </Link>
    );
  }
  if (notice === "paid") return null;
  const operator = notice === "tripCancelRefund" || order.cancellationReason === "trip_cancelled";
  const today = bangkokDateKey(new Date(order.serverTime));
  const href = operator
    ? homeHref(bookings[0]?.trip, today, bookings[1]?.trip)
    : seatsHrefForLegs(bookings.map((b) => b.trip.id));
  return (
    <Link href={href} data-testid="order-reselect" className={primary}>
      {operator ? t("searchTrips") : tBooking("pickNewSeats")}
    </Link>
  );
}

/**
 * The order page's content for one fetched order (O4-A, O5–O7): the title
 * with the order's status, the notice, one card per booking, and the side
 * column with the payment summary, the attempts and what to do next. Below lg
 * it is one column in that order.
 */
export function OrderDetails({ order }: { order: Order }) {
  const t = useTranslations("order");
  const tBooking = useTranslations("booking");
  const locale = useTimeLocale();
  const bookingsTitleId = useId();
  const notice = orderNotice(order);
  const bookings = bookingsByDeparture(order);
  return (
    <>
      <div className="flex flex-col gap-1">
        <div className="flex items-center justify-between gap-3">
          <h1 className="text-title font-bold">{t("title")}</h1>
          <span
            data-testid="order-status"
            data-status={order.status}
            className={cn(BADGE, ORDER_BADGE[order.status])}
          >
            {t(`status.${order.status}`)}
          </span>
        </div>
        <span data-testid="order-placed" className="text-caption text-muted tabular-nums">
          {t("placedAt", { time: formatDeadline(order.createdAt, locale) })} ·{" "}
          {t("bookingCount", { count: bookings.length })}
        </span>
      </div>
      <NoticeAlert order={order} notice={notice} />
      <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:gap-6">
        <section
          aria-labelledby={bookingsTitleId}
          className="flex flex-col gap-3 lg:min-w-0 lg:flex-1"
        >
          <h2 id={bookingsTitleId} className="text-lead font-semibold">
            {t("bookingsTitle")}
          </h2>
          {bookings.map((b) => (
            <OrderBookingCard key={b.id} booking={b} serverTime={order.serverTime} />
          ))}
        </section>
        <div className="flex flex-col gap-3.5 lg:w-85 lg:flex-none">
          <PaymentSummaryCard order={order} notice={notice} />
          <PaymentAttempts payments={order.payments} />
          <NextStep order={order} notice={notice} />
          <Link
            href="/"
            className="flex min-h-touch items-center justify-center text-lead font-semibold text-brand"
          >
            {tBooking("home")}
          </Link>
        </div>
      </div>
    </>
  );
}

/**
 * `/orders/[orderId]`: the receipt. It keeps polling while the payment
 * result is awaited, refetches a pending order at its deadline and, after the
 * deadline, polls while a late success may still turn the expired order into
 * a refund (`LATE_RESULT_WINDOW_MS`).
 */
export function OrderPage({ orderId }: { orderId: string }) {
  const t = useTranslations("order");
  const tList = useTranslations("myBookings");
  const query = useOrder(orderId, {
    pollWhileAwaiting: true,
    pollWhileLateResult: true,
    refetchAtDeadline: true,
  });

  let body;
  if (query.data) {
    body = <OrderDetails order={query.data} />;
  } else {
    body = (
      <>
        <h1 className="text-title font-bold">{t("title")}</h1>
        {query.isError ? (
          <BookingLoadError error={query.error} onRetry={() => void query.refetch()} />
        ) : (
          <BookingLoading />
        )}
      </>
    );
  }

  return (
    <PageMain data-testid="order-page" className="gap-4 pt-5 pb-8 lg:max-w-240 lg:gap-5 lg:py-8">
      <Link
        href="/bookings"
        data-testid="order-back"
        className="-mt-1.5 -mb-2 -ml-1 inline-flex min-h-touch items-center gap-1 self-start text-lead font-semibold"
      >
        <span aria-hidden="true">‹</span>
        {tList("backToList")}
      </Link>
      {body}
    </PageMain>
  );
}
