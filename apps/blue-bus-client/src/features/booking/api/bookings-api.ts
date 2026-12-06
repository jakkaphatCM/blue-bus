import { api } from "@/service/api";
import type { ItemEnvelope, PageEnvelope } from "@/types/api";
import type { TimeLocale } from "@/lib/bangkok-time";
import type {
  Booking,
  BookingSummary,
  BookingTab,
  CancellationRequestReason,
} from "@/types/booking";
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

export const BOOKINGS_PER_PAGE = 10;

/** One page of the signed-in customer's bookings; `receivedAt` is the device clock on arrival. */
export async function listBookings(
  tab: BookingTab,
  page: number,
): Promise<{ items: BookingSummary[]; nextPage: number | null; receivedAt: number }> {
  const res = await api.get<PageEnvelope<BookingSummary>>("/api/v1/bookings", {
    params: { tab, page, perPage: BOOKINGS_PER_PAGE },
  });
  const { items, pagination } = res.data.data;
  return { items, nextPage: pagination.nextPage, receivedAt: Date.now() };
}

/** The booking's tickets as one PDF. A failure arrives as a JSON error inside the Blob. */
export async function downloadTicketsPdf(bookingId: string, lang: TimeLocale): Promise<Blob> {
  const res = await api.get<Blob>(`/api/v1/bookings/${encodeURIComponent(bookingId)}/tickets.pdf`, {
    params: { lang },
    responseType: "blob",
  });
  return res.data;
}

function bookingPath(id: string): string {
  return `/api/v1/bookings/${encodeURIComponent(id)}`;
}

/** Cancels an unpaid booking at once. */
export async function cancelBooking(id: string): Promise<Booking> {
  const res = await api.post<ItemEnvelope<Booking>>(`${bookingPath(id)}/cancel`);
  return res.data.data.item;
}

/** Asks to cancel a paid booking; an admin decides. */
export async function requestCancellation(
  id: string,
  body: { reason: CancellationRequestReason; note?: string },
): Promise<Booking> {
  const res = await api.post<ItemEnvelope<Booking>>(
    `${bookingPath(id)}/cancellation-request`,
    body,
  );
  return res.data.data.item;
}

export async function withdrawCancellationRequest(id: string): Promise<Booking> {
  const res = await api.delete<ItemEnvelope<Booking>>(`${bookingPath(id)}/cancellation-request`);
  return res.data.data.item;
}
