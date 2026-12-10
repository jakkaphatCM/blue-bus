import { formatCurrency } from "@/lib/format-currency";
import { isBookingAwaiting } from "@/lib/order-payment";
import { orderPayHref } from "@/lib/order-urls";
import {
  byTripCancel,
  cancelledNotice,
  operatorAttemptUndecided,
  operatorNoticeKey,
  type OperatorNoticeKey,
} from "./cancellation";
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

// The customer was charged: a success callback after the deadline leaves the
// booking expired (or cancelled) with `refund_required`, and that money is
// still theirs to see.
const PAID: ReadonlySet<PaymentStatus> = new Set(["succeeded", "refund_required", "refunded"]);

function neverPaid(status: BookingStatus, paymentStatus: PaymentStatus): boolean {
  return (status === "expired" || status === "cancelled") && !PAID.has(paymentStatus);
}

/**
 * Expired or cancelled without ever being charged (no succeeded, refund-owed
 * or refunded payment): nothing to show a total for.
 */
export function isNeverPaid(s: BookingSummary): boolean {
  return neverPaid(s.status, s.paymentStatus);
}

/**
 * Still waiting for the payment result: the order's latest attempt is
 * pending, or it succeeded while the booking still reads `pending_payment`
 * (`isBookingAwaiting`, the rule a full booking uses).
 */
export function isSummaryAwaiting(s: BookingSummary): boolean {
  return isBookingAwaiting(s);
}

/** A listed booking with the device-clock time of the page response that carried it. */
export interface BookingListItem {
  summary: BookingSummary;
  receivedAt: number;
}

/**
 * Each booking's `serverTime` belongs to its own page, so every item keeps its
 * page's `receivedAt` (a countdown offset needs the pair). Offset paging can
 * show a booking on two pages when it moves tabs: the first occurrence wins.
 */
export function flattenBookingPages(
  pages: { items: BookingSummary[]; receivedAt: number }[],
): BookingListItem[] {
  const seen = new Set<string>();
  const out: BookingListItem[] = [];
  for (const page of pages) {
    for (const summary of page.items) {
      if (seen.has(summary.id)) continue;
      seen.add(summary.id);
      out.push({ summary, receivedAt: page.receivedAt });
    }
  }
  return out;
}

/** How long after a card's countdown runs out before the list is refetched. */
export const EXPIRY_REFETCH_DELAY_MS = 1000;

/**
 * Whether a card whose countdown ran out should ask for a refetch. `responseKey`
 * names the response the card is showing, `reportedKey` the one it last asked
 * about: a refetch that still reads the booking pending (the countdown can run
 * out up to a second before the server's deadline, since the API sends whole
 * seconds) brings a new key, so the card asks again instead of staying stuck.
 */
export function shouldReportExpiry(
  countdownExpired: boolean,
  reportedKey: string | null,
  responseKey: string,
): boolean {
  return countdownExpired && reportedKey !== responseKey;
}

export type SummaryAction = "pay" | "awaiting" | "tickets" | null;

export interface SummaryCardModel {
  status: BookingStatus;
  muted: boolean;
  action: SummaryAction;
  /** Where "pay" and "awaiting" lead: the order's pay page; null otherwise. */
  payHref: string | null;
  showTotal: boolean;
  showCountdown: boolean;
  /** A confirmed booking with a cancellation request awaiting review. */
  requestPending: boolean;
  /** Cancelled after payment and the money is returned (simulated). */
  refunded: boolean;
  /** Cancelled by the operator (its own trip was cancelled): the badge differs. */
  operator: boolean;
  /** The refunded money after a trip cancel; null when it was never charged. */
  operatorRefund: string | null;
  /** The trip-cancel notice's title: the operator's, or cancelled with its order; null otherwise. */
  noticeTitleKey: "operatorTitle" | "withOrderTitle" | null;
  /** Which money line the trip-cancel notice shows; null when there is no notice. */
  operatorKey: OperatorNoticeKey | null;
  /** The booking whose trip cancel cancelled this one with its order; null otherwise. */
  cancelledWithReference: string | null;
  /** The generic "refunded (simulated)" tag: not with a trip-cancel notice, its line says it. */
  refundTag: boolean;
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
  const notice = status === "cancelled" ? cancelledNotice(s) : null;
  const operator = notice === "operator";
  const tripCancel = byTripCancel(notice);
  // A trip cancel always refunds the booking in full, so its total is the refunded amount.
  const operatorRefund =
    tripCancel && s.paymentStatus === "refunded" ? formatCurrency(Number(s.total)) : null;
  return {
    status,
    muted,
    action,
    // One payment pays the whole order, so it happens on the order's pay page.
    payHref: action === "pay" || action === "awaiting" ? orderPayHref(s.orderId) : null,
    showTotal: !muted,
    showCountdown: status === "pending_payment",
    requestPending: status === "confirmed" && s.cancellationRequestPending,
    refunded: s.paymentStatus === "refunded",
    operator,
    operatorRefund,
    noticeTitleKey: tripCancel ? (operator ? "operatorTitle" : "withOrderTitle") : null,
    operatorKey: tripCancel
      ? operatorNoticeKey(operatorRefund, operatorAttemptUndecided(s.latestPaymentStatus))
      : null,
    cancelledWithReference: notice === "withOrder" ? (s.cancelledWith?.reference ?? null) : null,
    // C9: a paid cancelled booking keeps its total with "refunded (simulated)" beside it.
    refundTag: s.paymentStatus === "refunded" && action === null && !tripCancel,
  };
}
