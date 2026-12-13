"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { buttonVariants } from "@/components/button";
import { PageMain } from "@/components/page-main";
import { useCountdown } from "@/hooks/use-countdown";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { bangkokDateKey, formatClock } from "@/lib/bangkok-time";
import { formatPhone } from "@/lib/format-phone";
import { isBookingAwaiting } from "@/lib/order-payment";
import { orderPayHref } from "@/lib/order-urls";
import { seatsHrefForLegs } from "@/lib/trip-urls";
import { cn } from "@/lib/utils";
import type { Booking, BookingStatus } from "@/types/booking";
import { useBooking } from "../api/use-bookings";
import { useRequestDeadline } from "../hooks/use-request-deadline";
import {
  BOOKING_BADGE,
  OPERATOR_BADGE,
  bookingSeatNos,
  passengerSeats,
  refundOwed,
  shownBookingStatus,
} from "../utils/booking-display";
import { displayBookingStatus, lastArrivalOf } from "../utils/booking-list";
import {
  byTripCancel,
  cancelledNotice,
  cancellationCard,
  formatDeparture,
  reselectTarget,
  withOrderActions,
} from "../utils/cancellation";
import { ConfirmedAlert, OrderPaymentLink, PaidSummary, usePaidAtText } from "./booking-confirmed";
import { BookingLoadError, BookingLoading } from "./booking-states";
import { CancellationBanner } from "./cancellation-banner";
import { CancellationCard } from "./cancellation-card";
import { DeadlineStrip, EXPIRED_FACE } from "./deadline-strip";
import { PassengerList } from "./passenger-list";
import { money, PriceLines, type PriceLine } from "./price-lines";
import { TicketsCard } from "./tickets-card";
import { TripCard } from "./trip-card";

const CARD = "flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5";

function ReferenceCard({
  booking,
  status,
  badgeStatus,
}: {
  booking: Booking;
  status: BookingStatus;
  /** Only the badge may read "completed"; the layout keys off `status`. */
  badgeStatus: BookingStatus;
}) {
  const t = useTranslations("booking");
  const operator = status === "cancelled" && cancelledNotice(booking) === "operator";
  const showHint = status === "pending_payment" || status === "confirmed";
  return (
    <section
      aria-label={t("reference")}
      className="grid grid-cols-[1fr_auto] items-center gap-x-3 gap-y-2 rounded-card border border-line bg-surface p-4 max-lg:-order-2 lg:gap-y-1 lg:p-5"
    >
      <span className="col-start-1 row-start-1 text-caption text-muted">{t("reference")}</span>
      <span
        data-testid="booking-status"
        data-status={badgeStatus}
        className={cn(
          "col-start-2 row-start-1 justify-self-end rounded-full border px-2.5 py-1 text-caption font-semibold lg:row-span-3",
          operator ? OPERATOR_BADGE : BOOKING_BADGE[badgeStatus],
        )}
      >
        {operator ? t("status.cancelledOperator") : t(`status.${badgeStatus}`)}
      </span>
      <span
        data-testid="booking-reference"
        className={cn(
          "col-span-2 row-start-2 text-[1.875rem] leading-tight font-bold tracking-[0.12em] tabular-nums lg:col-span-1",
          (status === "expired" || status === "cancelled") && "text-faint",
        )}
      >
        {booking.reference}
      </span>
      {showHint ? (
        <span className="col-span-2 row-start-3 text-caption text-muted lg:col-span-1">
          {t("referenceHint")}
        </span>
      ) : null}
    </section>
  );
}

interface BookingDetailsProps {
  booking: Booking;
  receivedAt: number;
  /** Reload the booking (a cancellation dialog learnt it is out of date, the request deadline passed). */
  onRefetch: () => void;
}

/**
 * PAY-09 for one booking: a payment arrived that could not confirm it. The
 * amount is the order's, so it is shown on the order page, not here.
 */
function RefundAtOrderAlert({ booking, released }: { booking: Booking; released: boolean }) {
  const t = useTranslations("booking");
  const tPay = useTranslations("payment");
  return (
    <Alert tone="warn" data-testid="booking-refund-alert">
      {t.rich("refundAtOrder", { b: (chunks) => <b className="font-bold">{chunks}</b> })}
      {released ? ` ${tPay("seatsReleased", { seats: bookingSeatNos(booking).join(", ") })}` : null}
      <OrderPaymentLink booking={booking} className="-mb-3 mt-0" />
    </Alert>
  );
}

/**
 * The amount due while the order awaits payment (O8): the order's total, and
 * when the order has other bookings, why ("การจองนี้ ฿1,300.00 + P4R9TB
 * ฿1,300.00"). Before payment the booking page may name them.
 */
function PendingAmount({ booking }: { booking: Booking }) {
  const t = useTranslations("booking");
  const others = booking.pendingOrder?.others ?? [];
  const total = booking.pendingOrder?.total ?? booking.total;
  return (
    <div className="flex flex-col gap-1">
      <div className="flex items-baseline justify-between gap-3">
        <span className="text-lead font-semibold">{t("amountDue")}</span>
        <span className="text-xl font-bold tabular-nums">{money(total)}</span>
      </div>
      {others.length > 0 ? (
        <span data-testid="booking-pay-split" className="text-caption text-muted tabular-nums">
          {[
            t("thisBookingAmount", { amount: money(booking.total) }),
            ...others.map((o) => `${o.reference} ${money(o.total)}`),
          ].join(" + ")}
        </span>
      ) : null}
    </div>
  );
}

/** From lg, the side card of a pending booking: its share, the other bookings, the order total. */
function PendingPriceCard({ booking, line }: { booking: Booking; line: PriceLine }) {
  const t = useTranslations("booking");
  const others = booking.pendingOrder?.others ?? [];
  const total = booking.pendingOrder?.total ?? booking.total;
  if (others.length === 0) {
    return (
      <section className={cn(CARD, "max-lg:hidden")}>
        <PriceLines
          lines={[line]}
          total={total}
          totalLabel={t("amountDue")}
          totalClassName="text-2xl"
        />
      </section>
    );
  }
  const row = "flex items-baseline justify-between gap-3 text-sm text-muted";
  return (
    <section className={cn(CARD, "max-lg:hidden")}>
      <div data-testid="price-line" className={row}>
        <span>{t("thisBookingLine", { count: line.count, price: money(line.price) })}</span>
        <span className="tabular-nums">{money(booking.total)}</span>
      </div>
      {others.map((o) => (
        <div key={o.reference} data-testid="price-line" className={row}>
          <span>{t("boughtWithLine", { reference: o.reference })}</span>
          <span className="tabular-nums">{money(o.total)}</span>
        </div>
      ))}
      <div className="h-px bg-line" />
      <div className="flex items-baseline justify-between gap-3">
        <span className="text-lead font-semibold">{t("amountDue")}</span>
        <span className="text-2xl font-bold tabular-nums">{money(total)}</span>
      </div>
      <span className="text-caption text-muted">
        {t.rich("payTogetherNote", {
          references: others.map((o) => o.reference).join(", "),
          b: (chunks) => <b className="font-bold tracking-widest text-ink">{chunks}</b>,
        })}
      </span>
    </section>
  );
}

/**
 * One booking, one trip: M3/D3 (O8) while its order is pending, M4/D4 once
 * expired, O9A once paid, the cancellation views (feature 15) while confirmed
 * or cancelled (O10). After payment it shows only its own share and links to
 * the order page for the payment; it never names the other bookings.
 */
export function BookingDetails({ booking, receivedAt, onRefetch }: BookingDetailsProps) {
  const t = useTranslations("booking");
  const tPay = useTranslations("payment");
  const locale = useTimeLocale();
  const pendingStored = booking.status === "pending_payment";
  const countdown = useCountdown(
    pendingStored
      ? { expiresAt: booking.expiresAt, serverTime: booking.serverTime, receivedAt }
      : null,
  );
  // Re-renders at the request deadline, so the cancellation card follows it.
  const serverNow = useRequestDeadline(booking, receivedAt, onRefetch);
  const paidAt = usePaidAtText(booking);
  if (pendingStored && !countdown) return <BookingLoading />;

  const status = shownBookingStatus(booking.status, countdown?.tone ?? null);
  const badgeStatus = displayBookingStatus(status, lastArrivalOf(booking), booking.serverTime);
  const pending = status === "pending_payment";
  const expired = status === "expired";
  const confirmed = status === "confirmed";
  const cancelled = status === "cancelled";
  const inactive = expired || cancelled;
  // A success that could not confirm it: the money goes back from the order.
  const owed = refundOwed(status, booking);
  const card = cancellationCard(booking, serverNow);
  // The orange "awaiting review" banner takes the confirmed alert's place (C3/CD1).
  const requestPending = confirmed && card.view === "pending";
  const awaiting = isBookingAwaiting(booking);
  const deadline = formatClock(booking.expiresAt, locale);
  const docName = (type: string) => (type === "passport" ? t("passport") : t("nationalId"));
  const passengers = passengerSeats(booking).map(({ passenger, seatNos }) => ({
    key: String(passenger.position),
    seatNos,
    name: passenger.fullName,
    detail: inactive
      ? undefined
      : t("idMasked", { type: docName(passenger.idType), last4: passenger.idLast4 }),
  }));
  const leg = booking.legs[0];
  const trip = leg?.trip;
  // A trip cancel's banner already states the money (its own trip's, or its order's).
  const tripCancel = cancelled && byTripCancel(cancelledNotice(booking));
  const operatorCancelled = cancelled && cancelledNotice(booking) === "operator";
  const today = bangkokDateKey(new Date(serverNow));
  // W1A: cancelled with its order: search the round trip again, or rebook its own trip.
  const withOrder = cancelled ? withOrderActions(booking, today, serverNow) : null;
  const reselect = cancelled && !withOrder ? reselectTarget(booking, today) : null;
  const ownLine: PriceLine = {
    key: trip?.id ?? booking.id,
    count: leg?.seats.length ?? 0,
    price: leg?.seats[0]?.price ?? trip?.price ?? "0",
    subtotal: booking.total,
  };
  const amountDue = booking.pendingOrder?.total ?? booking.total;
  const contactLine = (
    <span className="hidden text-sm text-muted tabular-nums lg:block">
      {t("contactLine", {
        phone: formatPhone(booking.contact.phone),
        email: booking.contact.email,
      })}
    </span>
  );

  return (
    <div className="flex flex-col gap-4 lg:flex-row lg:flex-wrap lg:items-start lg:gap-x-6 lg:gap-y-5">
      {/* D4: full width above both columns; M4: right under the reference card. */}
      {confirmed && !requestPending ? (
        <ConfirmedAlert booking={booking} className="max-lg:-order-1 lg:basis-full" />
      ) : null}
      <CancellationBanner booking={booking} card={card} className="max-lg:-order-1 lg:basis-full" />
      {/* Below lg both columns are `display: contents`: one flat column where
          the reference and the timer are moved up with `order` (M3). */}
      <div className="contents lg:flex lg:min-w-0 lg:flex-1 lg:flex-col lg:gap-4">
        <ReferenceCard booking={booking} status={status} badgeStatus={badgeStatus} />
        {owed ? <RefundAtOrderAlert booking={booking} released /> : null}
        {expired && !owed ? (
          <Alert tone="error" data-testid="booking-expired-alert">
            {t("expiredBooking", { time: deadline, seats: bookingSeatNos(booking).join(", ") })}
          </Alert>
        ) : null}
        <section className={CARD}>
          {/* Expired (never paid) hides the stops; cancelled keeps them for its rebook and own-trip seat actions. */}
          {trip ? <TripCard trip={trip} dense={expired} stops={!expired} /> : null}
          {/* Mobile hides a confirmed booking's passengers (the tickets list them): one rule only. */}
          <div className={cn("h-px bg-line", confirmed && "max-lg:hidden")} />
          <div className={cn(confirmed && "max-lg:hidden")}>
            <PassengerList items={passengers} muted={inactive} />
          </div>
          {confirmed ? (
            <>
              {/* M (O9A): the paid share and the payment link sit in this card. */}
              <div className="h-px bg-line lg:hidden" />
              <div className="flex flex-col gap-1 lg:hidden">
                <PaidSummary booking={booking} />
              </div>
              <div className="h-px bg-line lg:hidden" />
              <OrderPaymentLink
                booking={booking}
                testId="booking-order-link-mobile"
                className="lg:hidden"
              />
              <div className="hidden h-px bg-line lg:block" />
              {contactLine}
            </>
          ) : null}
          {pending ? (
            <>
              <div className="h-px bg-line lg:hidden" />
              <div className="lg:hidden">
                <PendingAmount booking={booking} />
              </div>
              <div className="hidden h-px bg-line lg:block" />
              {contactLine}
            </>
          ) : null}
        </section>
      </div>
      <div className="contents lg:flex lg:w-85 lg:flex-none lg:flex-col lg:gap-3.5">
        {pending && countdown ? (
          <DeadlineStrip
            face={countdown}
            activeLabel={t("payWithin")}
            note={t("payDeadlineNote", { time: deadline })}
            noteClassName="max-lg:hidden"
            timerTestId="booking-timer"
            large
            className="max-lg:-order-1"
          />
        ) : null}
        {expired ? (
          <DeadlineStrip
            face={EXPIRED_FACE}
            activeLabel={t("payWithin")}
            timerTestId="booking-timer"
            className="max-lg:hidden"
          />
        ) : null}
        {pending ? (
          <>
            <PendingPriceCard booking={booking} line={ownLine} />
            {/* One payment pays the whole order (O8); unpaid cancel lives there too. */}
            <Link
              href={orderPayHref(booking.orderId)}
              data-testid="booking-pay"
              className={buttonVariants({ intent: "primary", size: "lg", block: true })}
            >
              {awaiting ? tPay("viewStatus") : t("pay", { amount: money(amountDue) })}
            </Link>
          </>
        ) : null}
        {confirmed ? (
          <>
            <section className={cn(CARD, "max-lg:hidden")}>
              <PriceLines
                lines={[ownLine]}
                total={booking.total}
                totalLabel={tPay("paid")}
                totalClassName="text-2xl"
              />
              {paidAt ? (
                <span className="text-caption text-muted tabular-nums">{paidAt}</span>
              ) : null}
              <div className="h-px bg-line" />
              <OrderPaymentLink booking={booking} />
            </section>
            <TicketsCard booking={booking} />
            {/* A travelled booking reads "completed": the badge says it, no card. */}
            {badgeStatus === "confirmed" ? (
              <CancellationCard booking={booking} card={card} onRefetch={onRefetch} />
            ) : null}
          </>
        ) : null}
        {cancelled ? (
          <>
            {/* A trip cancel's banner already states the refund: only the link here. */}
            {booking.paymentStatus === "refunded" && !tripCancel ? (
              <section className={CARD}>
                <PaidSummary booking={booking} />
                <div className="h-px bg-line" />
                <OrderPaymentLink booking={booking} />
              </section>
            ) : null}
            {booking.paymentStatus === "refunded" && operatorCancelled ? (
              <OrderPaymentLink booking={booking} className="my-0 self-center text-lead" />
            ) : null}
            {booking.tickets.length > 0 ? <TicketsCard booking={booking} /> : null}
            {/* Never paid (C8): the seats were released, so offer new ones (its own trip
                still runs when cancelled with its order); an operator cancel searches again. */}
            {reselect ? (
              <Link
                href={reselect.href}
                data-testid="booking-reselect"
                className={buttonVariants({ intent: "primary", size: "lg", block: true })}
              >
                {t(reselect.labelKey)}
              </Link>
            ) : null}
            {withOrder ? (
              <>
                <Link
                  href={withOrder.searchHref}
                  data-testid="booking-search-round-trip"
                  className={buttonVariants({ intent: "primary", size: "lg", block: true })}
                >
                  {t("searchRoundTripAgain")}
                </Link>
                {withOrder.rebookHref !== null ? (
                  <>
                    <Link
                      href={withOrder.rebookHref}
                      data-testid="booking-rebook-trip"
                      className={buttonVariants({ intent: "outline", size: "lg", block: true })}
                    >
                      {t("rebookThisTrip")}
                    </Link>
                    {trip ? (
                      <span className="-mt-1 text-center text-caption text-muted tabular-nums">
                        {t("ownTripRuns", { when: formatDeparture(trip.departureAt, locale) })}
                      </span>
                    ) : null}
                  </>
                ) : null}
              </>
            ) : null}
          </>
        ) : null}
        {expired ? (
          <Link
            href={trip ? seatsHrefForLegs([trip.id]) : "/"}
            data-testid="booking-reselect"
            className={buttonVariants({ intent: "primary", size: "lg", block: true })}
          >
            {t("pickNewSeats")}
          </Link>
        ) : null}
        <Link
          href="/"
          className="flex min-h-touch items-center justify-center text-lead font-semibold text-brand"
        >
          {t("home")}
        </Link>
      </div>
    </div>
  );
}

/** `/bookings/[bookingId]`: one booking (one trip) of an order. */
export function BookingPage({ bookingId }: { bookingId: string }) {
  const t = useTranslations("booking");
  const tList = useTranslations("myBookings");
  const query = useBooking(bookingId, { pollWhileAwaiting: true, pollWhileLateResult: true });

  let body;
  if (query.data) {
    body = (
      <BookingDetails
        booking={query.data}
        receivedAt={query.dataUpdatedAt}
        onRefetch={() => void query.refetch()}
      />
    );
  } else if (query.isError) {
    body = <BookingLoadError error={query.error} onRetry={() => void query.refetch()} />;
  } else {
    body = <BookingLoading />;
  }

  return (
    <PageMain data-testid="booking-page" className="gap-4 pt-5 pb-8 lg:max-w-240 lg:gap-5 lg:py-8">
      <Link
        href="/bookings"
        data-testid="booking-back"
        className="-mt-1.5 -mb-2 -ml-1 inline-flex min-h-touch items-center gap-1 self-start text-lead font-semibold"
      >
        <span aria-hidden="true">‹</span>
        {tList("backToList")}
      </Link>
      <h1 className="text-title font-bold">{t("yourBooking")}</h1>
      {body}
    </PageMain>
  );
}
