"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useId } from "react";
import { Alert } from "@/components/alert";
import { Button, buttonVariants } from "@/components/button";
import { PageMain } from "@/components/page-main";
import { useCountdown } from "@/hooks/use-countdown";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { parseApiError } from "@/lib/api-error";
import { formatClock } from "@/lib/bangkok-time";
import { formatPhone } from "@/lib/format-phone";
import { cn } from "@/lib/utils";
import type { Booking, BookingStatus } from "@/types/booking";
import { useBooking } from "../api/use-bookings";
import {
  bookingSeatNos,
  passengerSeats,
  seatsHref,
  shownBookingStatus,
} from "../utils/booking-display";
import { DeadlineStrip, EXPIRED_FACE } from "./deadline-strip";
import { PassengerList } from "./passenger-list";
import { money, PriceLines } from "./price-lines";
import { TripCard } from "./trip-card";

const BADGE: Record<BookingStatus, string> = {
  pending_payment: "border-warn-border bg-warn-subtle text-warn-foreground",
  expired: "border-danger-border bg-danger-subtle text-danger-foreground",
  confirmed: "border-success-border bg-success-subtle text-success-foreground",
  cancelled: "border-line bg-neutral-subtle text-neutral-foreground",
  completed: "border-line bg-neutral-subtle text-neutral-foreground",
};

const CARD = "flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5";

function LoadingState() {
  const t = useTranslations("booking");
  return (
    <div
      role="status"
      aria-busy="true"
      data-testid="booking-loading"
      className="flex flex-col gap-4"
    >
      <span className="sr-only">{t("loading")}</span>
      <div className="h-28 animate-pulse rounded-card border border-line bg-surface" />
      <div className="h-56 animate-pulse rounded-card border border-line bg-surface" />
    </div>
  );
}

function NotFound() {
  const t = useTranslations("booking");
  return (
    <div
      data-testid="booking-not-found"
      className="flex flex-col items-center gap-1.5 rounded-card border border-line bg-surface px-4 py-8 text-center lg:max-w-auth lg:self-center"
    >
      <p className="text-base font-semibold">{t("notFoundTitle")}</p>
      <p className="text-sm leading-relaxed text-muted">{t("notFoundHint")}</p>
      <Link href="/" className={cn(buttonVariants({ intent: "primary" }), "mt-2.5")}>
        {t("home")}
      </Link>
    </div>
  );
}

function ReferenceCard({ booking, status }: { booking: Booking; status: BookingStatus }) {
  const t = useTranslations("booking");
  const pending = status === "pending_payment";
  return (
    <section
      aria-label={t("reference")}
      className="grid grid-cols-[1fr_auto] items-center gap-x-3 gap-y-2 rounded-card border border-line bg-surface p-4 max-lg:-order-2 lg:gap-y-1 lg:p-5"
    >
      <span className="col-start-1 row-start-1 text-caption text-muted">{t("reference")}</span>
      <span
        data-testid="booking-status"
        data-status={status}
        // Not cn(): tailwind-merge reads `text-caption` as a colour and would
        // drop it for the badge's text colour, leaving the badge at 16px.
        className={`col-start-2 row-start-1 justify-self-end rounded-full border px-2.5 py-1 text-caption font-semibold lg:row-span-3 ${BADGE[status]}`}
      >
        {t(`status.${status}`)}
      </span>
      <span
        data-testid="booking-reference"
        className={cn(
          "col-span-2 row-start-2 text-[1.875rem] leading-tight font-bold tracking-[0.12em] tabular-nums lg:col-span-1",
          status === "expired" && "text-faint",
        )}
      >
        {booking.reference}
      </span>
      {pending ? (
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
}

/** M3/D3 while pending, M4/D4 once expired; other statuses keep only the summary. */
function BookingDetails({ booking, receivedAt }: BookingDetailsProps) {
  const t = useTranslations("booking");
  const locale = useTimeLocale();
  const payHintId = useId();
  const pendingStored = booking.status === "pending_payment";
  const countdown = useCountdown(
    pendingStored
      ? { expiresAt: booking.expiresAt, serverTime: booking.serverTime, receivedAt }
      : null,
  );
  if (pendingStored && !countdown) return <LoadingState />;

  const status = shownBookingStatus(booking.status, countdown?.tone ?? null);
  const pending = status === "pending_payment";
  const expired = status === "expired";
  const deadline = formatClock(booking.expiresAt, locale);
  const docName = (type: string) => (type === "passport" ? t("passport") : t("nationalId"));
  const passengers = passengerSeats(booking).map(({ passenger, seatNos }) => ({
    key: String(passenger.position),
    seatNos,
    name: passenger.fullName,
    detail: expired
      ? undefined
      : t("idMasked", { type: docName(passenger.idType), last4: passenger.idLast4 }),
  }));
  const firstTrip = booking.legs[0]?.trip;
  const priceLines = booking.legs.map((leg) => ({
    key: leg.trip.id,
    count: leg.seats.length,
    price: leg.seats[0]?.price ?? leg.trip.price,
    subtotal: leg.subtotal,
  }));

  return (
    <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:gap-6">
      {/* Below lg both columns are `display: contents`: one flat column where
          the reference and the timer are moved up with `order` (M3). */}
      <div className="contents lg:flex lg:min-w-0 lg:flex-1 lg:flex-col lg:gap-4">
        <ReferenceCard booking={booking} status={status} />
        {expired ? (
          <Alert tone="error" data-testid="booking-expired-alert">
            {t("expiredBooking", { time: deadline, seats: bookingSeatNos(booking).join(", ") })}
          </Alert>
        ) : null}
        <section className={CARD}>
          {booking.legs.map((leg, i) => (
            <TripCard key={leg.trip.id} trip={leg.trip} legIndex={i} dense={expired} />
          ))}
          <div className="h-px bg-line" />
          <PassengerList items={passengers} muted={expired} />
          {pending ? (
            <>
              <div className="h-px bg-line lg:hidden" />
              <div className="flex items-baseline justify-between gap-3 lg:hidden">
                <span className="text-[0.9375rem] font-semibold">{t("amountDue")}</span>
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
            <Button
              size="lg"
              block
              disabled
              data-testid="booking-pay"
              aria-describedby={payHintId}
              className="font-semibold disabled:bg-divider disabled:text-neutral-foreground disabled:opacity-100"
            >
              {t("pay", { amount: money(booking.total) })}
            </Button>
            <span id={payHintId} className="-mt-1.5 text-center text-caption text-muted">
              {t("payLater")}
            </span>
          </>
        ) : null}
        {expired ? (
          <Link
            href={firstTrip ? seatsHref(firstTrip.id) : "/"}
            data-testid="booking-reselect"
            className={buttonVariants({ intent: "primary", size: "lg", block: true })}
          >
            {t("pickNewSeats")}
          </Link>
        ) : null}
        <Link
          href="/"
          className={cn(
            "flex min-h-touch items-center justify-center text-[0.9375rem] font-semibold",
            pending ? "text-brand" : "text-ink hover:text-ink",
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
  const query = useBooking(bookingId);

  let body;
  if (query.data) {
    body = <BookingDetails booking={query.data} receivedAt={query.dataUpdatedAt} />;
  } else if (query.isError) {
    const { status, code } = parseApiError(query.error);
    body =
      code === "BOOKING_NOT_FOUND" || status === 404 || status === 400 ? (
        <NotFound />
      ) : (
        <Alert tone="error" data-testid="booking-error" className="items-center">
          <span className="flex flex-wrap items-center justify-between gap-3">
            <span>{t("loadError")}</span>
            <Button intent="outline" size="sm" onClick={() => void query.refetch()}>
              {t("retry")}
            </Button>
          </span>
        </Alert>
      );
  } else {
    body = <LoadingState />;
  }

  return (
    <PageMain data-testid="booking-page" className="gap-4 pt-5 pb-8 lg:max-w-240 lg:gap-5 lg:py-8">
      <h1 className="text-title font-bold">{t("yourBooking")}</h1>
      {body}
    </PageMain>
  );
}
