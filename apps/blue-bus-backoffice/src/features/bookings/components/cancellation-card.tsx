"use client";

import Link from "next/link";
import { useLocale, useTranslations } from "next-intl";
import type { ReactNode } from "react";
import { formatCurrency } from "@/lib/format-currency";
import { formatDateTimeWithYear, formatTime, type Locale } from "@/lib/format-date";
import { cn } from "@/lib/utils";
import { useActorLabel } from "../hooks/use-actor-label";
import type { BookingDetail, CancellationRequestView } from "../types";
import { CANCEL_REASON_KEY, cancellationReasonKey } from "../utils/labels";
import { CardHead, DetailCard, LINK, Rows } from "./detail-parts";

const REQUEST_TONE: Record<CancellationRequestView["status"], string> = {
  pending: "border-warn-border bg-warn-subtle text-warn-foreground",
  approved: "border-success-border bg-success-subtle text-success-foreground",
  rejected: "border-danger-border bg-danger-subtle text-danger-foreground",
  withdrawn: "border-divider bg-page text-muted",
  lapsed: "border-divider bg-page text-muted",
};

/** The X2 block: why the Admin cannot cancel (the header button is hidden then). */
function Blocked({ children }: { children: ReactNode }) {
  return (
    <div
      data-testid="cancellation-blocked"
      className="flex flex-col gap-1.5 rounded-field border border-line bg-surface-sunken px-3 py-2.5 text-sm"
    >
      {children}
    </div>
  );
}

function BlockReason({ booking }: { booking: BookingDetail }) {
  const t = useTranslations("bookings");
  const d = useTranslations("bookings.detail.cancellation");
  const locale = useLocale() as Locale;
  switch (booking.adminCancel.reason) {
    case null:
      return null;
    case "not_confirmed":
      if (booking.status === "pending_payment") {
        return <Blocked>{d("pending", { time: formatTime(booking.expiresAt) })}</Blocked>;
      }
      if (booking.status === "expired") {
        return (
          <Blocked>
            {d("expired", { time: formatDateTimeWithYear(booking.expiresAt, locale) })}
          </Blocked>
        );
      }
      return <Blocked>{t(CANCEL_REASON_KEY.not_confirmed)}</Blocked>;
    case "trip_cancelled": {
      const tripId = booking.legs[0]?.trip.id;
      return (
        <Blocked>
          <span>{d("tripCancelled")}</span>
          {tripId ? (
            <Link href={`/admin/trips/${encodeURIComponent(tripId)}`} className={LINK}>
              {d("openTrip")} <span aria-hidden="true">›</span>
            </Link>
          ) : null}
        </Blocked>
      );
    }
    case "checked_in":
      return (
        <Blocked>
          {d("checkedIn", { count: booking.tickets.filter((tk) => tk.checkedInAt).length })}
        </Blocked>
      );
    default:
      return <Blocked>{t(CANCEL_REASON_KEY[booking.adminCancel.reason])}</Blocked>;
  }
}

function RequestBlock({ request }: { request: CancellationRequestView }) {
  const d = useTranslations("bookings.detail.cancellation");
  return (
    <>
      <Rows
        rows={[
          [
            d("request"),
            <span
              key="status"
              className={cn(
                "inline-flex items-center rounded-full border px-2.5 py-0.5 text-caption font-semibold whitespace-nowrap",
                REQUEST_TONE[request.status],
              )}
            >
              {d(`requestStatus.${request.status}`)}
            </span>,
          ],
          [d("reason"), d(`requestReason.${request.reason}`)],
        ]}
      />
      <Link
        href={`/admin/cancellations/${encodeURIComponent(request.id)}`}
        className={cn(LINK, "self-start")}
      >
        {d("openRequest")} <span aria-hidden="true">›</span>
      </Link>
    </>
  );
}

/** X3: who cancelled, when, why (the Admin's note, Admin only) and the refund. */
function CancelledRows({ booking }: { booking: BookingDetail }) {
  const t = useTranslations("bookings");
  const d = useTranslations("bookings.detail.cancellation");
  const locale = useLocale() as Locale;
  const actorOf = useActorLabel();
  const rows: [string, ReactNode][] = [];
  if (booking.cancelledBy) rows.push([d("by"), actorOf(booking.cancelledBy)]);
  if (booking.cancelledAt) {
    rows.push([
      d("at"),
      <span key="at" className="tabular-nums">
        {formatDateTimeWithYear(booking.cancelledAt, locale)}
      </span>,
    ]);
  }
  const reason = booking.cancellationReason;
  if (reason === "admin" && booking.cancellationNote) {
    rows.push([d("reason"), booking.cancellationNote]);
  } else if (reason) {
    rows.push([d("reason"), t(cancellationReasonKey(reason, booking.tripCancelled))]);
  }
  if (booking.refund) {
    rows.push([
      d("refund"),
      <span key="refund" className="tabular-nums">
        {d("refundValue", { amount: formatCurrency(Number(booking.refund.amount)) })}
      </span>,
    ]);
  }
  return <Rows rows={rows} />;
}

/**
 * The cancellation card: after a cancel who/when/why/refund (X3); otherwise
 * the request with a link to its review page, then why the Admin cannot
 * cancel (X2), or the customer's own request deadline when nothing is going on.
 * After an Admin cancel the card is X3's rows only: a request it approved
 * shows in the timeline.
 */
export function CancellationCard({ booking }: { booking: BookingDetail }) {
  const d = useTranslations("bookings.detail.cancellation");
  const locale = useLocale() as Locale;
  const { request, requestDeadline } = booking.cancellation;
  const cancelled = booking.status === "cancelled";
  const showRequest = request !== null && booking.cancellationReason !== "admin";
  const quiet = !cancelled && !request && booking.adminCancel.allowed;
  return (
    <DetailCard testId="booking-cancellation-card">
      <CardHead title={d("title")} />
      {cancelled ? <CancelledRows booking={booking} /> : null}
      {showRequest ? <RequestBlock request={request} /> : null}
      {cancelled ? null : <BlockReason booking={booking} />}
      {quiet ? (
        <p className="text-sm text-muted">
          {d(new Date(booking.serverTime) < new Date(requestDeadline) ? "none" : "noneClosed", {
            time: formatDateTimeWithYear(requestDeadline, locale),
          })}
        </p>
      ) : null}
    </DetailCard>
  );
}
