"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { buttonVariants } from "@/components/button";
import { PageMain } from "@/components/page-main";
import { useCountdown } from "@/hooks/use-countdown";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { bangkokDateKey, formatClock } from "@/lib/bangkok-time";
import { isAwaitingResult } from "@/lib/booking-payment";
import { formatPhone } from "@/lib/format-phone";
import { seatsHrefForLegs } from "@/lib/trip-urls";
import { cn } from "@/lib/utils";
import type { Booking, BookingStatus } from "@/types/booking";
import { useBooking } from "../api/use-bookings";
import { useRequestDeadline } from "../hooks/use-request-deadline";
import {
  BOOKING_BADGE,
  OPERATOR_BADGE,
  bookingNotice,
  bookingSeatNos,
  passengerSeats,
  shownBookingStatus,
} from "../utils/booking-display";
import {
  cancelledNotice,
  cancellationCard,
  reselectTarget,
  showsPayWarning,
} from "../utils/cancellation";
import { BookingLoadError, BookingLoading } from "./booking-states";
import { CancellationBanner } from "./cancellation-banner";
import { CancellationCard, UnpaidCancel } from "./cancellation-card";
import { CancellationPayWarning } from "./cancellation-pay-warning";
import { ConfirmedAlert, PaidSummary, RefundAlert } from "./booking-confirmed";
import { DeadlineStrip, EXPIRED_FACE } from "./deadline-strip";
import { displayBookingStatus, lastArrivalOf } from "../utils/booking-list";
import { PassengerList } from "./passenger-list";
import { PaymentAttempts } from "./payment-attempts";
import { money, PriceLines } from "./price-lines";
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
 * M3/D3 while pending, M4/D4 once expired, the cancellation views (feature
 * 15) while pending, confirmed or cancelled; other statuses keep only the summary.
 */
function BookingDetails({ booking, receivedAt, onRefetch }: BookingDetailsProps) {
  const t = useTranslations("booking");
  const tPay = useTranslations("payment");
  const locale = useTimeLocale();
  const pendingStored = booking.status === "pending_payment";
  const countdown = useCountdown(
    pendingStored
      ? { expiresAt: booking.expiresAt, serverTime: booking.serverTime, receivedAt }
      : null,
  );
  // Re-renders at the request deadline, so the card and the pay warning follow it.
  const serverNow = useRequestDeadline(booking, receivedAt, onRefetch);
  if (pendingStored && !countdown) return <BookingLoading />;

  const status = shownBookingStatus(booking.status, countdown?.tone ?? null);
  const badgeStatus = displayBookingStatus(status, lastArrivalOf(booking), booking.serverTime);
  const pending = status === "pending_payment";
  const expired = status === "expired";
  const confirmed = status === "confirmed";
  const cancelled = status === "cancelled";
  const inactive = expired || cancelled;
  const notice = bookingNotice(booking);
  const card = cancellationCard(booking, serverNow);
  // The orange "awaiting review" banner takes the confirmed alert's place (C3/CD1).
  const requestPending = confirmed && card.view === "pending";
  const awaiting = isAwaitingResult(booking);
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
  const firstTrip = booking.legs[0]?.trip;
  const operatorCancelled = cancelled && cancelledNotice(booking) === "operator";
  const reselect = cancelled ? reselectTarget(booking, bangkokDateKey(new Date(serverNow))) : null;
  const priceLines = booking.legs.map((leg) => ({
    key: leg.trip.id,
    count: leg.seats.length,
    price: leg.seats[0]?.price ?? leg.trip.price,
    subtotal: leg.subtotal,
  }));

  return (
    <div className="flex flex-col gap-4 lg:flex-row lg:flex-wrap lg:items-start lg:gap-x-6 lg:gap-y-5">
      {/* D4: full width above both columns; M4: right under the reference card. */}
      {confirmed && notice === "confirmed" && !requestPending ? (
        <ConfirmedAlert booking={booking} className="max-lg:-order-1 lg:basis-full" />
      ) : null}
      <CancellationBanner booking={booking} card={card} className="max-lg:-order-1 lg:basis-full" />
      {/* Below lg both columns are `display: contents`: one flat column where
          the reference and the timer are moved up with `order` (M3). */}
      <div className="contents lg:flex lg:min-w-0 lg:flex-1 lg:flex-col lg:gap-4">
        <ReferenceCard booking={booking} status={status} badgeStatus={badgeStatus} />
        {expired && notice === "refund" ? (
          <RefundAlert booking={booking} seatNos={bookingSeatNos(booking)} />
        ) : null}
        {expired && notice !== "refund" ? (
          <Alert tone="error" data-testid="booking-expired-alert">
            {t("expiredBooking", { time: deadline, seats: bookingSeatNos(booking).join(", ") })}
          </Alert>
        ) : null}
        <section className={CARD}>
          {booking.legs.map((leg, i) => (
            <TripCard key={leg.trip.id} trip={leg.trip} legIndex={i} dense={expired} />
          ))}
          <div className="h-px bg-line" />
          <div className={cn(confirmed && "max-lg:hidden")}>
            <PassengerList items={passengers} muted={inactive} />
          </div>
          {confirmed ? (
            <>
              <div className="h-px bg-line lg:hidden" />
              <div className="flex flex-col gap-1 lg:hidden">
                <PaidSummary booking={booking} />
              </div>
              <div className="hidden h-px bg-line lg:block" />
              <span className="hidden text-sm text-muted tabular-nums lg:block">
                {t("contactLine", {
                  phone: formatPhone(booking.contact.phone),
                  email: booking.contact.email,
                })}
              </span>
            </>
          ) : null}
          {pending ? (
            <>
              <div className="h-px bg-line lg:hidden" />
              <div className="flex items-baseline justify-between gap-3 lg:hidden">
                <span className="text-lead font-semibold">{t("amountDue")}</span>
                <span className="text-xl font-bold tabular-nums">{money(booking.total)}</span>
              </div>
              <div className="hidden h-px bg-line lg:block" />
              <span className="hidden text-sm text-muted tabular-nums lg:block">
                {t("contactLine", {
                  phone: formatPhone(booking.contact.phone),
                  email: booking.contact.email,
                })}
              </span>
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
            <section className={cn(CARD, "max-lg:hidden")}>
              <PriceLines
                lines={priceLines}
                total={booking.total}
                totalLabel={t("amountDue")}
                totalClassName="text-2xl"
              />
            </section>
            {showsPayWarning(booking, serverNow) ? <CancellationPayWarning /> : null}
            <Link
              href={`/bookings/${encodeURIComponent(booking.id)}/pay`}
              data-testid="booking-pay"
              className={buttonVariants({ intent: "primary", size: "lg", block: true })}
            >
              {awaiting ? tPay("viewStatus") : t("pay", { amount: money(booking.total) })}
            </Link>
            {card.view === "unpaid" ? (
              <UnpaidCancel
                booking={booking}
                awaiting={card.awaiting || awaiting}
                onRefetch={onRefetch}
              />
            ) : null}
            <PaymentAttempts payments={booking.payments} />
          </>
        ) : null}
        {confirmed ? (
          <>
            <section className={cn(CARD, "max-lg:hidden")}>
              <PriceLines
                lines={priceLines}
                total={booking.total}
                totalLabel={tPay("paid")}
                totalClassName="text-2xl"
              />
              {booking.confirmedAt ? (
                <span className="text-caption text-muted">
                  {tPay("paidAt", { time: formatClock(booking.confirmedAt, locale) })}
                </span>
              ) : null}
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
            {/* The operator banner already states the refund. */}
            {booking.paymentStatus === "refunded" && !operatorCancelled ? (
              <section className={CARD}>
                <PaidSummary booking={booking} />
              </section>
            ) : null}
            {booking.tickets.length > 0 ? <TicketsCard booking={booking} /> : null}
            {/* Never paid (C8): the seats were released, so offer new ones; an operator cancel searches again. */}
            {reselect ? (
              <Link
                href={reselect.href}
                data-testid="booking-reselect"
                className={buttonVariants({ intent: "primary", size: "lg", block: true })}
              >
                {t(reselect.labelKey)}
              </Link>
            ) : null}
          </>
        ) : null}
        {expired ? (
          <>
            <PaymentAttempts payments={booking.payments} />
            <Link
              href={firstTrip ? seatsHrefForLegs(booking.legs.map((l) => l.trip.id)) : "/"}
              data-testid="booking-reselect"
              className={buttonVariants({ intent: "primary", size: "lg", block: true })}
            >
              {t("pickNewSeats")}
            </Link>
          </>
        ) : null}
        <Link
          href="/"
          className={cn(
            "flex min-h-touch items-center justify-center text-lead font-semibold text-brand",
          )}
        >
          {t("home")}
        </Link>
      </div>
    </div>
  );
}

/** `/bookings/[bookingId]`: a booking awaiting payment, or why it no longer is. */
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
