import { z } from "zod";
import { type ApiError } from "@/lib/api-error";
import {
  bangkokDateKey,
  formatClock,
  formatDate,
  formatTripDate,
  formatTripDay,
  type TimeLocale,
} from "@/lib/bangkok-time";
import { homeHref } from "@/features/seat-hold";
import { clockOffsetMs } from "@/lib/countdown";
import { errorMessageKey } from "@/lib/error-messages";
import { formatCurrency } from "@/lib/format-currency";
import type {
  Booking,
  CancellationReason,
  CancellationRequest,
  CancellationRequestReason,
  PaymentStatus,
} from "@/types/booking";
import type { Order } from "@/types/order";
import { seatsHrefForLegs } from "@/lib/trip-urls";

/** The API's now: a booking's or order's `serverTime` plus the time since it arrived (device clock). */
export function serverNowMs(
  read: Pick<Booking, "serverTime">,
  receivedAt: number,
  nowMs = Date.now(),
): number {
  return nowMs + clockOffsetMs(read.serverTime, receivedAt);
}

/** The longest delay `setTimeout` keeps (2^31 - 1 ms, about 24.8 days); longer ones fire at once. */
export const MAX_TIMER_MS = 2_147_483_647;

/**
 * How long until `deadlineIso` on the server's clock, for one timer that
 * re-renders the cancellation card there; null once it is reached. Capped at
 * `MAX_TIMER_MS`: an early wake-up simply re-arms.
 */
export function deadlineDelayMs(deadlineIso: string, serverNow: number): number | null {
  const ms = Date.parse(deadlineIso) - serverNow;
  return ms > 0 ? Math.min(ms, MAX_TIMER_MS) : null;
}

/** The booking's first departure: the earliest over its legs. */
export function firstDepartureOf(booking: Booking): string {
  let first = "";
  let firstMs = Infinity;
  for (const leg of booking.legs) {
    const ms = Date.parse(leg.trip.departureAt);
    if (ms < firstMs) {
      firstMs = ms;
      first = leg.trip.departureAt;
    }
  }
  return first;
}

// Thai copy writes "น." after a clock time; the cancellation strings leave it to the value.
const CLOCK_SUFFIX: Record<TimeLocale, string> = { th: " น.", en: "" };

function withClock(date: string, iso: string, locale: TimeLocale): string {
  return `${date} ${formatClock(iso, locale)}${CLOCK_SUFFIX[locale]}`;
}

/** A deadline. th "ศ. 11 ธ.ค. 2569 20:00 น."; en "Fri, 11 Dec 2026 20:00". */
export function formatDeadline(iso: string, locale: TimeLocale): string {
  return withClock(formatTripDate(iso, locale), iso, locale);
}

/** When something happened. th "6 ธ.ค. 2569 14:35 น."; en "6 Dec 2026 14:35". */
export function formatStamp(iso: string, locale: TimeLocale): string {
  return withClock(formatDate(bangkokDateKey(new Date(iso)), locale), iso, locale);
}

/** A departure, without the year. th "ส. 12 ธ.ค. 20:00 น."; en "Sat, 12 Dec 20:00". */
export function formatDeparture(iso: string, locale: TimeLocale): string {
  return withClock(formatTripDay(iso, locale), iso, locale);
}

export type CancellationCard =
  | { view: "hidden" }
  | { view: "request"; deadline: string }
  | { view: "pending"; request: CancellationRequest; withdrawNeedsConfirm: boolean }
  | { view: "rejected"; request: CancellationRequest }
  | {
      view: "blocked";
      reason: "past_cutoff" | "past_cutoff_at_booking" | "departed" | "checked_in" | "lapsed";
    };

const HIDDEN: CancellationCard = { view: "hidden" };

/**
 * What the booking page's cancellation card shows, judged against the server's
 * clock. An unpaid booking has no card: it is cancelled with its whole order,
 * on the order's pay page.
 */
export function cancellationCard(booking: Booking, serverNow: number): CancellationCard {
  const c = booking.cancellation;
  if (booking.status !== "confirmed" || c.kind === null) return HIDDEN;

  // A withdrawn request is as good as none.
  const request = c.request?.status === "withdrawn" ? null : c.request;
  const deadlineMs = Date.parse(c.requestDeadline);
  const pastDeadline = serverNow >= deadlineMs;

  if (c.reason === "checked_in") return { view: "blocked", reason: "checked_in" };
  if (request?.status === "lapsed") return { view: "blocked", reason: "lapsed" };
  if (c.reason === "departed") return { view: "blocked", reason: "departed" };
  if (request && (request.status === "rejected" || c.reason === "request_rejected")) {
    return { view: "rejected", request };
  }
  if (request?.status === "pending") {
    return { view: "pending", request, withdrawNeedsConfirm: pastDeadline };
  }
  if (c.reason === "past_cutoff" || (c.allowed && pastDeadline)) {
    const bookedInside =
      booking.confirmedAt !== null && Date.parse(booking.confirmedAt) >= deadlineMs;
    return { view: "blocked", reason: bookedInside ? "past_cutoff_at_booking" : "past_cutoff" };
  }
  if (c.allowed) return { view: "request", deadline: c.deadline ?? c.requestDeadline };
  return HIDDEN;
}

export type CancelledNotice =
  "approved" | "customer" | "replaced" | "admin" | "operator" | "withOrder";

const NOTICE: Record<Exclude<CancellationReason, "trip_cancelled">, CancelledNotice> = {
  request_approved: "approved",
  customer: "customer",
  replaced: "replaced",
  admin: "admin",
};

/**
 * Which banner a cancelled booking shows (also the badge and the next step).
 * A trip cancel is the operator's only on the booking whose own trip was
 * cancelled; the other booking of its pending order was cancelled with the
 * order (`withOrder`) and its trip still runs.
 */
export function cancelledNotice(
  booking: Pick<Booking, "cancellationReason" | "tripCancelled">,
): CancelledNotice | null {
  const reason = booking.cancellationReason;
  if (reason === null) return null;
  if (reason === "trip_cancelled") return booking.tripCancelled ? "operator" : "withOrder";
  return NOTICE[reason];
}

/** A trip cancel ended the booking: its own trip's (`operator`) or its order's (`withOrder`). */
export function byTripCancel(notice: CancelledNotice | null): boolean {
  return notice === "operator" || notice === "withOrder";
}

/**
 * The money a booking got back, unformatted: its own refund, or its total when
 * the whole attempt was refunded at callback (`refunded` without a refund
 * row); null when nothing came back. The one definition for the paid summary
 * and the trip-cancel notices.
 */
export function refundAmount(
  booking: Pick<Booking, "refund" | "paymentStatus" | "total">,
): string | null {
  return booking.refund?.amount ?? (booking.paymentStatus === "refunded" ? booking.total : null);
}

/** What a booking ended by a trip cancel got back, formatted; null when it was never charged. */
export function operatorRefund(
  booking: Pick<Booking, "refund" | "paymentStatus" | "total">,
): string | null {
  const amount = refundAmount(booking);
  return amount === null ? null : formatCurrency(Number(amount));
}

export type OperatorNoticeKey = "operatorRefundBody" | "operatorPendingBody" | "operatorUnpaidBody";

/**
 * Which money line a booking ended by a trip cancel shows (one choice for the
 * list card and the detail banner): the refund once money came back; a hedge
 * while a payment attempt has not settled (the email promises a refund "if you
 * were charged"); otherwise that nothing was charged.
 */
export function operatorNoticeKey(
  refund: string | null,
  attemptUndecided: boolean,
): OperatorNoticeKey {
  if (refund !== null) return "operatorRefundBody";
  return attemptUndecided ? "operatorPendingBody" : "operatorUnpaidBody";
}

/**
 * The order's newest payment attempt has not settled (`latestPaymentStatus`,
 * null when there is none). The API reads a pending attempt on a dead
 * (cancelled) order as `expired` (it never writes that status), so there
 * `expired` means the callback has not landed yet.
 */
export function operatorAttemptUndecided(latestPaymentStatus: PaymentStatus | null): boolean {
  return latestPaymentStatus === "pending" || latestPaymentStatus === "expired";
}

export interface ReselectTarget {
  labelKey: "pickNewSeats" | "searchOther";
  href: string;
}

/**
 * The call to action of a cancelled booking. An operator cancel never links to
 * the cancelled trip (its seat page is gone): it goes to the search with the
 * route and day prefilled (a past day is left out). Otherwise an unpaid
 * booking offers its trip's seats again (a booking cancelled with its order
 * included: its own trip still runs); a paid one offers nothing. A booking has
 * one trip: the other booking of its order is never offered here.
 */
export function reselectTarget(booking: Booking, today: string): ReselectTarget | null {
  const trip = booking.legs[0]?.trip;
  if (!trip) return null;
  if (cancelledNotice(booking) === "operator") {
    return { labelKey: "searchOther", href: homeHref(trip, today) };
  }
  return booking.confirmedAt === null
    ? { labelKey: "pickNewSeats", href: seatsHrefForLegs([trip.id]) }
    : null;
}

export interface WithOrderActions {
  /** The round-trip search with the route and both days prefilled, earlier trip first. */
  searchHref: string;
  /** This booking's own trip, which still runs: its seat page; null once it has departed. */
  rebookHref: string | null;
}

/**
 * The two calls to action of a booking cancelled with its order (W1A): search
 * the round trip again, or rebook this booking's own trip. Null unless the
 * booking is `withOrder` and names the other booking (`cancelledWith`); then
 * `reselectTarget` is the fallback. `serverNow` (ms) decides whether its own
 * trip has departed: then only the search is offered.
 */
export function withOrderActions(
  booking: Booking,
  today: string,
  serverNow: number,
): WithOrderActions | null {
  const own = booking.legs[0]?.trip;
  const other = booking.cancelledWith?.trip;
  if (!own || !other || cancelledNotice(booking) !== "withOrder") return null;
  const [first, second] =
    Date.parse(other.departureAt) < Date.parse(own.departureAt) ? [other, own] : [own, other];
  return {
    searchHref: homeHref(first, today, second),
    rebookHref: serverNow < Date.parse(own.departureAt) ? seatsHrefForLegs([own.id]) : null,
  };
}

/**
 * C11: before paying, warn that a booking of the order cannot be cancelled
 * once paid: its own request cut-off (24 hours before its departure) has passed.
 */
export function showsPayWarning(
  order: Pick<Order, "status" | "bookings">,
  serverNow: number,
): boolean {
  return (
    order.status === "pending_payment" &&
    order.bookings.some((b) => serverNow >= Date.parse(b.requestDeadline))
  );
}

export const CANCELLATION_REASONS: readonly CancellationRequestReason[] = [
  "change_of_plans",
  "illness_emergency",
  "wrong_booking",
  "other",
];

export const NOTE_MAX = 500;

/** Characters as the API counts them: code points (runes), not UTF-16 units. */
export function noteLength(note: string): number {
  return Array.from(note).length;
}

export const cancellationRequestSchema = z
  .object({
    reason: z.enum(["change_of_plans", "illness_emergency", "wrong_booking", "other"], {
      error: "cancellation.form.reasonRequired",
    }),
    note: z
      .string()
      .trim()
      .refine((n) => noteLength(n) <= NOTE_MAX, "cancellation.form.noteTooLong"),
  })
  .superRefine((v, ctx) => {
    if (v.reason === "other" && v.note === "") {
      ctx.addIssue({
        code: "custom",
        path: ["note"],
        message: "cancellation.form.noteRequired",
      });
    }
  });

export type CancellationRequestValues = z.input<typeof cancellationRequestSchema>;

export interface CancellationErrorAction {
  /** Reload the booking: what the dialog offered is out of date. */
  refetch: boolean;
  messageKey: string | null;
}

/** What a failed cancellation call means: refetch for the 409s, and which message to show. */
export function cancellationErrorAction(error: ApiError): CancellationErrorAction {
  switch (error.code) {
    case "CANCELLATION_REQUEST_EXISTS":
      return { refetch: true, messageKey: null };
    case "CANCELLATION_NOT_ALLOWED": {
      const reason = error.fields.find((f) => f.code === "CANCELLATION_BLOCKED")?.params?.reason;
      return {
        refetch: true,
        messageKey:
          typeof reason === "string" && reason !== ""
            ? `cancellation.blocked.${reason}`
            : errorMessageKey("CANCELLATION_NOT_ALLOWED"),
      };
    }
    // The booking moved on (paid meanwhile, request decided or gone).
    case "CANCELLATION_REQUEST_NOT_PENDING":
    case "CANCELLATION_REQUIRES_REQUEST":
    case "CANCELLATION_REQUEST_NOT_FOUND":
    case "PAYMENT_IN_PROGRESS":
      return { refetch: true, messageKey: errorMessageKey(error.code) };
    default:
      return { refetch: false, messageKey: errorMessageKey(error.code) };
  }
}
