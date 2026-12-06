import type {
  Booking,
  BookingStatus,
  BookingSummary,
  BookingTab,
  PaymentStatus,
} from "@/types/booking";

/** Only the exact value `history` selects the history tab. */
export function parseBookingTab(param: string | null | undefined): BookingTab {
  return param === "history" ? "history" : "upcoming";
}

/**
 * The status to show: a confirmed booking whose last arrival is not after the
 * server's now has been travelled and reads as `completed`. The comparison
 * uses the API's `serverTime`, never the device clock.
 */
export function displayBookingStatus(
  status: BookingStatus,
  lastArrivalAt: string,
  serverTime: string,
): BookingStatus {
  if (status === "confirmed" && Date.parse(lastArrivalAt) <= Date.parse(serverTime)) {
    return "completed";
  }
  return status;
}

/** The latest arrival over a booking's legs (RFC 3339 UTC, as returned). */
export function lastArrivalOf(booking: Booking): string {
  let latest = "";
  let latestMs = -Infinity;
  for (const leg of booking.legs) {
    const ms = Date.parse(leg.trip.arrivalAt);
    if (ms > latestMs) {
      latestMs = ms;
      latest = leg.trip.arrivalAt;
    }
  }
  return latest;
}

function neverPaid(status: BookingStatus, paymentStatus: PaymentStatus): boolean {
  if (status === "expired") return true;
  return status === "cancelled" && paymentStatus !== "succeeded" && paymentStatus !== "refunded";
}

/** Expired, or cancelled without ever being paid: nothing to charge or show a total for. */
export function isNeverPaid(s: BookingSummary): boolean {
  return neverPaid(s.status, s.paymentStatus);
}

/**
 * Still waiting for the payment result: the latest attempt is pending, or it
 * succeeded while the booking still reads `pending_payment` (same rule as
 * `isAwaitingResult` for a full booking).
 */
export function isSummaryAwaiting(s: BookingSummary): boolean {
  return (
    s.latestPaymentStatus === "pending" ||
    (s.latestPaymentStatus === "succeeded" && s.status === "pending_payment")
  );
}

/** Offset paging can show a booking on two pages when it moves tabs: keep the first. */
export function flattenBookingPages(pages: { items: BookingSummary[] }[]): BookingSummary[] {
  const seen = new Set<string>();
  const out: BookingSummary[] = [];
  for (const page of pages) {
    for (const item of page.items) {
      if (seen.has(item.id)) continue;
      seen.add(item.id);
      out.push(item);
    }
  }
  return out;
}

export type SummaryAction = "pay" | "awaiting" | "tickets" | null;

export interface SummaryCardModel {
  status: BookingStatus;
  muted: boolean;
  action: SummaryAction;
  showTotal: boolean;
  showCountdown: boolean;
}

/**
 * What a list card shows. `countdownExpired` is the card's own countdown
 * reaching zero: a pending booking then reads expired at once, without waiting
 * for the next fetch, and stops offering payment.
 */
export function summaryCardModel(
  s: BookingSummary,
  tab: BookingTab,
  countdownExpired: boolean,
): SummaryCardModel {
  const status: BookingStatus =
    s.status === "pending_payment" && countdownExpired
      ? "expired"
      : displayBookingStatus(s.status, s.lastArrivalAt, s.serverTime);
  const muted = neverPaid(status, s.paymentStatus);
  let action: SummaryAction = null;
  if (status === "pending_payment") action = isSummaryAwaiting(s) ? "awaiting" : "pay";
  else if (status === "confirmed" && tab === "upcoming") action = "tickets";
  return {
    status,
    muted,
    action,
    showTotal: !muted,
    showCountdown: status === "pending_payment",
  };
}
