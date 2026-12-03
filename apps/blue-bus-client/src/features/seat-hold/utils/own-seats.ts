import { clockOffsetMs } from "@/lib/countdown";
import type { Booking, BookingSnapshot } from "@/types/booking";
import type { Hold, HoldSnapshot } from "@/types/hold";
import type { SeatMap } from "../types";

/**
 * How long an expired reservation's seats may still count as the user's own,
 * and when the client refetches it after the deadline: the hold sweeper's
 * interval (SEAT_HOLD_SWEEP_INTERVAL, default 2 s, assumed at most ~10 s)
 * plus a margin.
 */
export const EXPIRED_HOLD_GRACE_MS = 15_000;

/**
 * What keeps seats the user's own: the live hold, or else the pending
 * booking (its seats stay held through the converted hold until its
 * deadline). `offsetMs` is the server clock minus the device clock, from the
 * snapshot it came from.
 */
export type OwnReservation =
  | { kind: "hold"; hold: Hold; offsetMs: number }
  | { kind: "booking"; booking: Booking; offsetMs: number };

/**
 * The reservation behind the user's own seats. A hold wins: a new hold
 * replaces the pending booking, so a booking still cached next to one is stale.
 */
export function currentReservation(
  hold: HoldSnapshot | undefined,
  booking: BookingSnapshot | undefined,
): OwnReservation | null {
  if (hold?.hold) {
    return {
      kind: "hold",
      hold: hold.hold,
      offsetMs: clockOffsetMs(hold.hold.serverTime, hold.receivedAt),
    };
  }
  if (booking?.booking) {
    return {
      kind: "booking",
      booking: booking.booking,
      offsetMs: clockOffsetMs(booking.booking.serverTime, booking.receivedAt),
    };
  }
  return null;
}

/** The reservation's seats on `tripId` (empty when it has no leg there). */
export function reservationSeats(reservation: OwnReservation, tripId: string): string[] {
  if (reservation.kind === "hold") {
    return reservation.hold.legs.find((l) => l.trip.id === tripId)?.seatNos ?? [];
  }
  const leg = reservation.booking.legs.find((l) => l.trip.id === tripId);
  return leg ? leg.seats.map((s) => s.seatNo) : [];
}

/** When the reservation runs out (server clock, RFC 3339). */
export function reservationExpiresAt(reservation: OwnReservation): string {
  return reservation.kind === "hold" ? reservation.hold.expiresAt : reservation.booking.expiresAt;
}

/**
 * The user's own seats on `tripId` at `nowMs` (device clock). While the
 * reservation is live they are its seats on the trip. After the deadline,
 * and only within the grace, a seat stays own while the live map still shows
 * it held (not yet swept); anything else means it is no longer this user's,
 * so the selection can drop it. Same rule for a hold and a pending booking.
 */
export function ownSeatsFor(
  reservation: OwnReservation | null,
  tripId: string,
  map: SeatMap | undefined,
  nowMs: number,
): string[] {
  if (!reservation) return [];
  const seatNos = reservationSeats(reservation, tripId);
  if (seatNos.length === 0) return [];
  const pastDeadline = nowMs + reservation.offsetMs - Date.parse(reservationExpiresAt(reservation));
  if (pastDeadline < 0) return seatNos;
  if (pastDeadline > EXPIRED_HOLD_GRACE_MS || !map) return [];
  const held = new Set(map.seats.filter((s) => s.status === "held").map((s) => s.seatNo));
  return seatNos.filter((n) => held.has(n));
}
