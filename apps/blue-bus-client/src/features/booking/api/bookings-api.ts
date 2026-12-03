import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type { Booking } from "@/types/booking";
import type { CreateBookingBody } from "../utils/to-booking-request";

/** 201 = new booking, 200 = the hold already had one (returned as is). */
export async function createBooking(
  body: CreateBookingBody,
): Promise<{ booking: Booking; created: boolean }> {
  const res = await api.post<ItemEnvelope<Booking>>("/api/v1/bookings", body);
  return { booking: res.data.data.item, created: res.status === 201 };
}

export async function fetchBooking(id: string): Promise<Booking> {
  const res = await api.get<ItemEnvelope<Booking>>(`/api/v1/bookings/${encodeURIComponent(id)}`);
  return res.data.data.item;
}
