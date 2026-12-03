import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type { Booking } from "@/types/booking";
import type { Hold } from "@/types/hold";

/** Holds `seatNos` on one trip, replacing the caller's previous hold. */
export async function createHold(tripId: string, seatNos: string[]): Promise<Hold> {
  const res = await api.post<ItemEnvelope<Hold>>("/api/v1/holds", {
    legs: [{ tripId, seatNos }],
  });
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
