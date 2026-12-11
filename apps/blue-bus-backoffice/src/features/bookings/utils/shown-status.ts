import type { BookingDetail, BookingStatus } from "../types";

/**
 * The status the booking page shows: a confirmed booking whose latest leg
 * arrival is at or before the server's now reads as `travelled`, like the
 * list (the API's admin list rule) and the customer's My Booking
 * (`displayBookingStatus` in the client app). The comparison uses the
 * response's `serverTime`, never the device clock. Every other status, and
 * a booking with no parsable arrival, is shown as the API sent it.
 */
export function shownBookingStatus(
  booking: Pick<BookingDetail, "status" | "legs" | "serverTime">,
): BookingStatus {
  if (booking.status !== "confirmed") return booking.status;
  let lastArrival = -Infinity;
  for (const leg of booking.legs) {
    const ms = Date.parse(leg.trip.arrivalAt);
    if (ms > lastArrival) lastArrival = ms;
  }
  const now = Date.parse(booking.serverTime);
  return Number.isFinite(lastArrival) && lastArrival <= now ? "travelled" : "confirmed";
}
