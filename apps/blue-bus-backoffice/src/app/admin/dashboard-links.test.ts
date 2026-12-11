import { describe, expect, it } from "vitest";
import { parseBookingFilters } from "@/features/bookings";
import { bookingListLink } from "@/features/dashboard";

const RANGE = { from: "2026-12-11", to: "2026-12-17" };

// The dashboard builds booking-list URLs without importing features/bookings;
// this pins that the list reads back exactly the filters the link names.
describe("dashboard booking-list links", () => {
  const cases = [
    ["total", undefined],
    ["pending_payment", "pending_payment"],
    ["confirmed", "confirmed"],
    ["travelled", "travelled"],
    ["cancelled", "cancelled"],
    ["expired", "expired"],
  ] as const;

  it.each(cases)("%s round-trips through parseBookingFilters", (_name, status) => {
    const href = bookingListLink(RANGE, status);
    const [path, query] = href.split("?");
    expect(path).toBe("/admin/bookings");
    const filters = parseBookingFilters(Object.fromEntries(new URLSearchParams(query)));
    expect(filters.status).toBe(status ?? null);
    expect(filters.from).toBe(RANGE.from);
    expect(filters.to).toBe(RANGE.to);
  });
});
