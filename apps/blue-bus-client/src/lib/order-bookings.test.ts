import { describe, expect, it } from "vitest";
import type { Order } from "@/types/order";
import { bookingsByDeparture, orderReferences } from "./order-bookings";

function order(): Order {
  return {
    bookings: [
      { id: "B2", reference: "RETURN", trip: { departureAt: "2026-12-05T01:00:00Z" } },
      { id: "B1", reference: "OUTBND", trip: { departureAt: "2026-12-03T01:00:00Z" } },
    ],
  } as unknown as Order;
}

describe("bookingsByDeparture", () => {
  it("orders the bookings by departure without touching the order", () => {
    const o = order();
    expect(bookingsByDeparture(o).map((b) => b.id)).toEqual(["B1", "B2"]);
    expect(o.bookings.map((b) => b.id)).toEqual(["B2", "B1"]);
  });
});

describe("orderReferences", () => {
  it("lists the bookings' references in departure order", () => {
    expect(orderReferences(order())).toEqual(["OUTBND", "RETURN"]);
  });
});
