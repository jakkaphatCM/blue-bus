import { firstParam, type SearchParamValue } from "@/lib/search-params";
import {
  BOOKING_STATUSES,
  PAYMENT_STATUSES,
  type BookingStatusFilter,
  type PaymentStatusFilter,
} from "../types";

export interface BookingFilters {
  q: string;
  status: BookingStatusFilter | null;
  paymentStatus: PaymentStatusFilter | null;
  tripId: string | null;
  /** YYYY-MM-DD, Asia/Bangkok, inclusive. */
  from: string | null;
  to: string | null;
  page: number;
}

export const SEARCH_MAX = 100;

/** The search as the URL keeps it: trimmed, at most SEARCH_MAX characters. */
export function normalizeSearch(text: string): string {
  return Array.from(text.trim()).slice(0, SEARCH_MAX).join("");
}

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

function oneOf<T extends string>(value: string | undefined, allowed: readonly T[]): T | null {
  return allowed.find((a) => a === value) ?? null;
}

function parseDate(value: string | undefined): string | null {
  if (!value || !DATE_RE.test(value)) return null;
  const d = new Date(`${value}T00:00:00Z`);
  return Number.isNaN(d.getTime()) || d.toISOString().slice(0, 10) !== value ? null : value;
}

/**
 * Reads the list's URL. A bad value becomes null (page 1); `from > to` is kept
 * as typed and left for the API to refuse.
 */
export function parseBookingFilters(params: Record<string, SearchParamValue>): BookingFilters {
  const page = Number(firstParam(params.page));
  const tripId = (firstParam(params.tripId) ?? "").trim();
  return {
    q: normalizeSearch(firstParam(params.q) ?? ""),
    status: oneOf(firstParam(params.status), BOOKING_STATUSES),
    paymentStatus: oneOf(firstParam(params.paymentStatus), PAYMENT_STATUSES),
    tripId: tripId === "" ? null : tripId,
    from: parseDate(firstParam(params.from)),
    to: parseDate(firstParam(params.to)),
    page: Number.isInteger(page) && page >= 1 ? page : 1,
  };
}

/** The URL (and API) query of the filters: empty values and page 1 are left out. */
export function bookingFiltersToQuery(f: BookingFilters): URLSearchParams {
  const query = new URLSearchParams();
  if (f.q.trim() !== "") query.set("q", f.q.trim());
  if (f.status) query.set("status", f.status);
  if (f.paymentStatus) query.set("paymentStatus", f.paymentStatus);
  if (f.tripId) query.set("tripId", f.tripId);
  if (f.from) query.set("from", f.from);
  if (f.to) query.set("to", f.to);
  if (f.page > 1) query.set("page", String(f.page));
  return query;
}

/** Filters shown as chips or in the panel: everything except the search and the page. */
export function activeFilterCount(f: BookingFilters): number {
  return [f.status, f.paymentStatus, f.tripId, f.from, f.to].filter(Boolean).length;
}

const LIST_PATH = "/admin/bookings";

/** The list page's URL for these filters (the URL is the list's state). */
export function bookingListHref(f: BookingFilters): string {
  const query = bookingFiltersToQuery(f).toString();
  return query === "" ? LIST_PATH : `${LIST_PATH}?${query}`;
}

/** The booking page a list row or card opens. */
export function bookingHref(id: string): string {
  return `${LIST_PATH}/${encodeURIComponent(id)}`;
}

/** A filter or search change: any change goes back to page 1. */
export function withFilters(f: BookingFilters, change: Partial<BookingFilters>): BookingFilters {
  return { ...f, ...change, page: 1 };
}

/** "ล้างตัวกรอง" of the filter bar and the sheet: every filter off (the search is not touched). */
export const FILTERS_OFF = {
  status: null,
  paymentStatus: null,
  tripId: null,
  from: null,
  to: null,
} as const satisfies Partial<BookingFilters>;

/** A search or any filter narrows the list: an empty result then reads "no match", not "no bookings yet". */
export function isFiltered(f: BookingFilters): boolean {
  return f.q.trim() !== "" || activeFilterCount(f) > 0;
}
