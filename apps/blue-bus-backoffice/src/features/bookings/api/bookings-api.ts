import { api } from "@/service/api";
import type { ItemEnvelope, PageEnvelope } from "@/types/api";
import type { BookingDetail, BookingListItem, BookingPage, DayTrip, TicketLang } from "../types";
import { bookingFiltersToQuery, type BookingFilters } from "../utils/filters";

export const BOOKINGS_PER_PAGE = 20;

const BASE = "/api/v1/admin/bookings";

function bookingPath(id: string): string {
  return `${BASE}/${encodeURIComponent(id)}`;
}

export async function fetchBookings(filters: BookingFilters): Promise<BookingPage> {
  const params = Object.fromEntries(bookingFiltersToQuery(filters));
  const res = await api.get<PageEnvelope<BookingListItem>>(BASE, {
    params: { ...params, perPage: BOOKINGS_PER_PAGE },
  });
  const { items, pagination } = res.data.data;
  return { items, pagination };
}

export async function fetchBooking(id: string): Promise<BookingDetail> {
  const res = await api.get<ItemEnvelope<BookingDetail>>(bookingPath(id));
  return res.data.data.item;
}

/** The note is required (1..500 characters) and shown to Admins only. */
export async function cancelBooking(id: string, note: string): Promise<BookingDetail> {
  const res = await api.post<ItemEnvelope<BookingDetail>>(`${bookingPath(id)}/cancel`, { note });
  return res.data.data.item;
}

/**
 * The trips of one Bangkok day (YYYY-MM-DD), for the trip filter. No `page`
 * is sent on purpose: without it the endpoint returns the whole day
 * unpaginated (perPage applies only with page), so a busy day is never cut.
 */
export async function fetchTripsForDay(date: string): Promise<DayTrip[]> {
  const res = await api.get<PageEnvelope<DayTrip>>("/api/v1/admin/trips", { params: { date } });
  return res.data.data.items;
}

/** The booking's tickets as one PDF. A failure arrives as a JSON error inside the Blob. */
export async function downloadTicketsPdf(bookingId: string, lang: TicketLang): Promise<Blob> {
  const res = await api.get<Blob>(`/api/v1/bookings/${encodeURIComponent(bookingId)}/tickets.pdf`, {
    params: { lang },
    responseType: "blob",
  });
  return res.data;
}
