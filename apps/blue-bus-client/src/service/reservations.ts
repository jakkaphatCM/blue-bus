import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type { Booking } from "@/types/booking";
import type { Hold } from "@/types/hold";

/**
 * Holds `seatNos` on one trip, replacing the caller's previous hold. A live
 * pending booking blocks it (409 `PENDING_BOOKING_EXISTS`) unless named in
 * `replaceBookingId`, which cancels that booking in the same transaction (B6).
 * That replacement is refused with 409 `PAYMENT_IN_PROGRESS` while the
 * booking's payment attempt still awaits its result (P4).
 */
export async function createHold(
  tripId: string,
  seatNos: string[],
  replaceBookingId?: string,
): Promise<Hold> {
  const legs = [{ tripId, seatNos }];
  const res = await api.post<ItemEnvelope<Hold>>(
    "/api/v1/holds",
    replaceBookingId ? { legs, replaceBookingId } : { legs },
  );
  return res.data.data.item;
}

/** The caller's live hold, or null when there is none. */
export async function fetchCurrentHold(): Promise<Hold | null> {
  const res = await api.get<ItemEnvelope<{ hold: Hold | null }>>("/api/v1/holds/current");
  return res.data.data.item.hold;
}

/** The caller's pending booking, or null when there is none. */
export async function fetchCurrentBooking(): Promise<Booking | null> {
  const res = await api.get<ItemEnvelope<{ booking: Booking | null }>>("/api/v1/bookings/current");
  return res.data.data.item.booking;
}
