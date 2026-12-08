import {
  paymentInProgressFrom,
  pendingBookingFrom,
  unavailableSeatsByLeg,
  unavailableSeatsFrom,
  type ApiError,
} from "@/lib/api-error";
import type { Booking } from "@/types/booking";
import type { Hold, HoldLegInput } from "@/types/hold";
import { paymentInProgressAsk, replaceAskFor, type ReplaceBookingAsk } from "./replace-ask";
import { signInForSeatsHref } from "./seat-params";

/** What Continue on the seat page does with the picks (H20, H24, B6). */
export type ContinueDecision =
  | { kind: "wait" }
  | { kind: "signIn"; href: string }
  | { kind: "toHold" }
  | { kind: "toBooking"; bookingId: string }
  | { kind: "askReplace"; ask: ReplaceBookingAsk }
  | { kind: "hold" };

export interface ContinueInput {
  /** The session is known (not loading). */
  known: boolean;
  signedIn: boolean;
  /** A hold call is running. */
  busy: boolean;
  /** The picked seats per leg, in page order (outbound, then return). */
  picks: HoldLegInput[];
  /** The user's hold while it is live; null otherwise. */
  liveHold: Hold | null;
  /** The user's own seats per page leg (from the hold, or the pending booking). */
  ownByLeg: readonly ReadonlySet<string>[];
  /** The user's pending booking while it is live; null otherwise. */
  pendingBooking: Booking | null;
}

function sameSeats(a: readonly string[], b: ReadonlySet<string>): boolean {
  return a.length === b.size && a.every((n) => b.has(n));
}

/**
 * True when the live hold is exactly these picks: the same trips in the same
 * order, and the same seats on each. A one-way hold on the outbound is not
 * the same as a round-trip pick (Review Focus 3).
 */
function holdMatches(hold: Hold, picks: HoldLegInput[]): boolean {
  return (
    hold.legs.length === picks.length &&
    picks.every((p, i) => {
      const leg = hold.legs[i];
      return leg?.trip.id === p.tripId && sameSeats(p.seatNos, new Set(leg.seatNos));
    })
  );
}

/**
 * True when the pending booking is on exactly the picked trips, in order (as
 * `holdMatches`), and each pick is exactly the user's own seats on its leg.
 * A round-trip booking is not the one-way pick on its outbound, nor a pick
 * of its legs in the other order.
 */
function bookingMatches(
  booking: Booking,
  picks: HoldLegInput[],
  ownByLeg: readonly ReadonlySet<string>[],
): boolean {
  return (
    picks.length > 0 &&
    booking.legs.length === picks.length &&
    picks.every((p, i) => {
      const own = ownByLeg[i];
      return (
        booking.legs[i]?.trip.id === p.tripId &&
        own !== undefined &&
        own.size > 0 &&
        sameSeats(p.seatNos, own)
      );
    })
  );
}

/**
 * Continue on the seat map. A signed-out visitor signs in and comes back to
 * the same seats; exactly the live hold goes on to `/hold`; exactly the live
 * pending booking's seats (on every leg) go back to that booking; any other
 * pick with a live pending booking asks first, because the new hold cancels
 * it (B2, B6); anything else holds the picks.
 */
export function decideContinue(input: ContinueInput): ContinueDecision {
  const { picks, liveHold, ownByLeg, pendingBooking } = input;
  if (!input.known || input.busy) return { kind: "wait" };
  if (!input.signedIn) return { kind: "signIn", href: signInForSeatsHref(picks) };
  if (liveHold && holdMatches(liveHold, picks)) return { kind: "toHold" };
  if (pendingBooking) {
    if (bookingMatches(pendingBooking, picks, ownByLeg)) {
      return { kind: "toBooking", bookingId: pendingBooking.id };
    }
    return { kind: "askReplace", ask: replaceAskFor(pendingBooking, picks) };
  }
  return { kind: "hold" };
}

/** Why a hold call failed, as the seat page handles it. */
export type HoldFailure =
  | { kind: "paymentInProgress"; ask: ReplaceBookingAsk }
  | { kind: "pendingBooking"; ask: ReplaceBookingAsk }
  | { kind: "seatsTaken"; byLeg: { legIndex: number; seatNos: string[] }[] }
  | { kind: "notBookable"; legIndex: number }
  | { kind: "other"; code: string; field: LegFieldError | null };

/** A field error on one leg of a `VALIDATION_FAILED` hold answer, to translate as `fieldErrors.<code>`. */
export interface LegFieldError {
  code: string;
  params: Record<string, string | number>;
}

/**
 * The first field error under `legs[<i>]` of a `VALIDATION_FAILED` answer
 * (e.g. `SEAT_COUNT_MISMATCH`, `INVALID_RETURN_TRIP`), with its plain
 * params; null for any other error.
 */
function legFieldError(error: ApiError): LegFieldError | null {
  if (error.code !== "VALIDATION_FAILED") return null;
  const field = error.fields.find((f) => /^legs\[\d+\]/.test(f.field));
  if (!field) return null;
  const params: Record<string, string | number> = {};
  for (const [key, value] of Object.entries(field.params ?? {})) {
    if (typeof value === "string" || typeof value === "number") params[key] = value;
  }
  return { code: field.code, params };
}

/** The leg a field such as `legs[1].tripId` names, or 0. */
function legIndexOf(error: ApiError): number {
  for (const field of error.fields) {
    const match = /^legs\[(\d+)\]/.exec(field.field);
    if (match) return Number(match[1]);
  }
  return 0;
}

/**
 * Sorts a failed `POST /holds`. P4 (payment in progress) and an unknown
 * pending booking (B6) become the sheet's question; taken seats are named per
 * leg (`legs[<i>].seatNos`), or else every seat the answer names, or else
 * every picked seat, on the first leg; a closed trip names its leg; a
 * validation error on a leg carries that leg's field code.
 */
export function classifyHoldError(error: ApiError, picks: HoldLegInput[]): HoldFailure {
  const inProgress = paymentInProgressFrom(error);
  if (inProgress)
    return { kind: "paymentInProgress", ask: paymentInProgressAsk(inProgress, picks) };
  const pending = pendingBookingFrom(error);
  if (pending) {
    return { kind: "pendingBooking", ask: { ...pending, picks, waitingPayment: false } };
  }
  if (error.code === "SEATS_UNAVAILABLE") {
    const byLeg = unavailableSeatsByLeg(error);
    if (byLeg.length > 0) return { kind: "seatsTaken", byLeg };
    const named = unavailableSeatsFrom(error);
    const seatNos = named.length > 0 ? named : (picks[0]?.seatNos ?? []);
    return { kind: "seatsTaken", byLeg: [{ legIndex: 0, seatNos }] };
  }
  if (error.code === "TRIP_NOT_BOOKABLE")
    return { kind: "notBookable", legIndex: legIndexOf(error) };
  return { kind: "other", code: error.code, field: legFieldError(error) };
}
