"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { parseApiError } from "@/lib/api-error";
import { cn } from "@/lib/utils";
import { useBooking } from "../api/use-bookings";
import type { BookingDetail } from "../types";
import { shownBookingStatus } from "../utils/shown-status";
import {
  AlreadyCancelledNotice,
  CancelBookingDialog,
  CancelledNotice,
} from "./cancel-booking-dialog";
import { CancellationCard } from "./cancellation-card";
import { CustomerCard } from "./customer-card";
import { PassengersCard } from "./passengers-card";
import { PaymentCard } from "./payment-card";
import { PdfButton } from "./pdf-button";
import { BookingStatusBadge, isMutedStatus, PaymentStatusBadge } from "./status-badge";
import { Timeline } from "./timeline";
import { TripCard } from "./trip-card";

const LIST_HREF = "/admin/bookings";

function BackLink() {
  const t = useTranslations("bookings.detail");
  return (
    <Link
      href={LIST_HREF}
      className="-ml-1 inline-flex min-h-touch items-center gap-1 self-start text-lead font-semibold text-brand no-underline"
    >
      <span aria-hidden="true">‹</span>
      {t("back")}
    </Link>
  );
}

/**
 * Reference, badges and the actions. "ยกเลิกการจอง" shows only when the server
 * allows it (`adminCancel.allowed`); it is disabled when no handler is given
 * (`BookingPage` passes one that opens the X1 dialog).
 */
export function BookingHeader({
  booking,
  onCancel,
}: {
  booking: BookingDetail;
  onCancel?: () => void;
}) {
  const t = useTranslations("bookings.detail");
  const allowed = booking.adminCancel.allowed;
  const hasActions = allowed || booking.tickets.length > 0;
  const status = shownBookingStatus(booking);
  return (
    <div className="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-end sm:justify-between">
      <div className="flex flex-col gap-1">
        <span className="text-sm text-muted">{t("referenceLabel")}</span>
        <h1
          className={cn(
            "text-title leading-tight font-bold tracking-wide lg:text-display",
            isMutedStatus(status) && "text-faint line-through",
          )}
        >
          {booking.reference}
        </h1>
        <div className="flex flex-wrap gap-1.5">
          <BookingStatusBadge status={status} />
          <PaymentStatusBadge status={booking.paymentStatus} long />
        </div>
      </div>
      {hasActions ? (
        <div role="group" aria-label={t("actions")} className="flex flex-wrap gap-2">
          <PdfButton booking={booking} className="max-sm:flex-1" />
          {allowed ? (
            <Button
              intent="danger-outline"
              size="sm"
              data-testid="booking-cancel"
              disabled={!onCancel}
              onClick={onCancel}
              className="max-sm:flex-1"
            >
              {t("cancel")}
            </Button>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}

/** Places a card: `order` is its place in the D-m stack below lg. */
function Slot({ order, children }: { order: string; children: ReactNode }) {
  return <div className={cn("min-w-0", order)}>{children}</div>;
}

/**
 * The cards in two columns from lg (D1: trip, passengers, timeline | customer,
 * payment, cancellation). Below lg the columns dissolve (`contents`) and the
 * cards stack in D-m order: trip, passengers, payment, cancellation, customer,
 * timeline.
 */
export function BookingBody({ booking }: { booking: BookingDetail }) {
  return (
    <div className="flex flex-col gap-4 lg:grid lg:grid-cols-[minmax(0,1fr)_360px] lg:items-start lg:gap-6">
      <div className="contents lg:flex lg:min-w-0 lg:flex-col lg:gap-4">
        <Slot order="max-lg:order-1">
          <TripCard booking={booking} />
        </Slot>
        <Slot order="max-lg:order-2">
          <PassengersCard booking={booking} />
        </Slot>
        <Slot order="max-lg:order-6">
          <Timeline
            events={booking.timeline}
            total={booking.total}
            tripCancelled={booking.tripCancelled}
          />
        </Slot>
      </div>
      <div className="contents lg:flex lg:min-w-0 lg:flex-col lg:gap-4">
        <Slot order="max-lg:order-5">
          <CustomerCard booking={booking} />
        </Slot>
        <Slot order="max-lg:order-3">
          <PaymentCard booking={booking} />
        </Slot>
        <Slot order="max-lg:order-4">
          <CancellationCard booking={booking} />
        </Slot>
      </div>
    </div>
  );
}

function Skeleton() {
  return (
    <div aria-hidden="true" className="flex flex-col gap-4" data-testid="booking-loading">
      <div className="h-8 w-48 animate-pulse rounded-field bg-divider/60" />
      <div className="flex flex-col gap-4 lg:grid lg:grid-cols-[minmax(0,1fr)_360px] lg:gap-6">
        {[0, 1].map((i) => (
          <div key={i} className="h-48 animate-pulse rounded-card border border-line bg-surface" />
        ))}
      </div>
    </div>
  );
}

function NotFound() {
  const t = useTranslations();
  return (
    <div data-testid="booking-not-found" className="flex flex-col gap-4">
      <BackLink />
      <div className="flex flex-col gap-2 rounded-card border-2 border-dashed border-divider p-6 text-center">
        <h1 className="text-heading font-bold">{t("errors.BOOKING_NOT_FOUND")}</h1>
        <p className="text-lead text-muted">{t("bookings.detail.notFoundBody")}</p>
      </div>
    </div>
  );
}

/**
 * /admin/bookings/:bookingId (D1 desktop, D-m mobile, D3 inside the payment
 * card). The header's "ยกเลิกการจอง" opens the X1 dialog; after a cancel the
 * X3 notice stays above the cards (or, when the press found the booking
 * already cancelled, a neutral notice) and takes the focus.
 */
export function BookingPage({ bookingId }: { bookingId: string }) {
  const t = useTranslations("bookings");
  const query = useBooking(bookingId);
  const [cancelOpen, setCancelOpen] = useState(false);
  // What the last cancel press ended in: X3 (`refund`) or already cancelled
  // (`refund` null), tied to its booking so another booking shown by the same
  // instance never inherits the notice.
  const [cancelled, setCancelled] = useState<{
    bookingId: string;
    refund: string | null;
  } | null>(null);

  const error = query.error ? parseApiError(query.error) : null;
  if (error?.status === 404) return <NotFound />;
  if (query.isPending) return <Skeleton />;
  if (!query.data) {
    return (
      <div className="flex flex-col gap-4">
        <BackLink />
        <Alert tone="error">
          <div className="flex flex-wrap items-center gap-3">
            <span>{t("detail.loadError")}</span>
            <Button intent="outline" size="sm" onClick={() => void query.refetch()}>
              {t("retry")}
            </Button>
          </div>
        </Alert>
      </div>
    );
  }

  const booking = query.data;
  return (
    <div data-testid="booking-page" className="flex flex-col gap-4">
      <BackLink />
      <BookingHeader
        booking={booking}
        onCancel={() => {
          setCancelOpen(true);
        }}
      />
      {cancelled?.bookingId === booking.id ? (
        cancelled.refund === null ? (
          <AlreadyCancelledNotice />
        ) : (
          <CancelledNotice amount={cancelled.refund} />
        )
      ) : null}
      <BookingBody booking={booking} />
      {cancelOpen ? (
        <CancelBookingDialog
          booking={booking}
          onClose={() => {
            setCancelOpen(false);
          }}
          onDone={(refund) => {
            setCancelOpen(false);
            setCancelled({ bookingId: booking.id, refund });
          }}
          onAlreadyCancelled={() => {
            setCancelOpen(false);
            setCancelled({ bookingId: booking.id, refund: null });
          }}
        />
      ) : null}
    </div>
  );
}
