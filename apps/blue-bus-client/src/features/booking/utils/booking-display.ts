import type { CountdownTone } from "@/lib/countdown";
import type { Booking, BookingPassenger, BookingStatus } from "@/types/booking";

/**
 * The status to show: the API's, except a pending booking whose countdown
 * has reached zero reads expired at once (BKG-05), before any refetch.
 */
export function shownBookingStatus(
  status: BookingStatus,
  tone: CountdownTone | null,
): BookingStatus {
  return status === "pending_payment" && tone === "expired" ? "expired" : status;
}

/** Passengers in form order, each with their seat on every leg. */
export function passengerSeats(
  booking: Booking,
): { passenger: BookingPassenger; seatNos: string[] }[] {
  return [...booking.passengers]
    .sort((a, b) => a.position - b.position)
    .map((passenger) => ({
      passenger,
      seatNos: booking.legs.flatMap((leg) =>
        leg.seats.filter((s) => s.passengerPosition === passenger.position).map((s) => s.seatNo),
      ),
    }));
}

export function bookingSeatNos(booking: Booking): string[] {
  return booking.legs.flatMap((leg) => leg.seats.map((s) => s.seatNo));
}

export function seatsHref(tripId: string): string {
  return `/trips/${encodeURIComponent(tripId)}/seats`;
}

/** The filled-in parts joined with " · "; empty when none is filled in. */
export function joinFilled(parts: string[]): string {
  return parts.filter((part) => part !== "").join(" · ");
}
