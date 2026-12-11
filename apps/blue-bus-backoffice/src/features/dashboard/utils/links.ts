import type { DashboardStatus, DateRange } from "../types";
import { presetRange } from "./range";

/** The dashboard URL for a range: plain /admin for today. */
export function dashboardHref(range: DateRange, today: string): string {
  const t = presetRange("today", today);
  if (range.from === t.from && range.to === t.to) return "/admin";
  return `/admin?${new URLSearchParams({ from: range.from, to: range.to }).toString()}`;
}

/**
 * The booking list filtered to a status and travel-date range. Built here
 * because this feature cannot import features/bookings (ESLint); the keys
 * match its URL.
 */
export function bookingListLink(range: DateRange, status?: DashboardStatus): string {
  const query = new URLSearchParams();
  if (status) query.set("status", status);
  query.set("from", range.from);
  query.set("to", range.to);
  return `/admin/bookings?${query.toString()}`;
}
