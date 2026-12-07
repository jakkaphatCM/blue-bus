import type { AdminSeat, AdminSeatMap } from "../types";

/** One seat of a 2-1 layout: `A`/`B` left of the aisle, `C` right of it. */
export function seat(seatNo: string, over: Partial<AdminSeat> = {}): AdminSeat {
  const row = Number(seatNo.slice(0, -1));
  const col = seatNo.charCodeAt(seatNo.length - 1) - 65;
  return {
    seatNo,
    row,
    col,
    state: "available",
    version: 1,
    pendingPayment: false,
    bookingReference: null,
    ...over,
  };
}

/** Rows 7 and 8 of the mockup's map: two free, a customer hold, blocked, booked, awaiting payment. */
export function seatMap(over: Partial<Record<string, Partial<AdminSeat>>> = {}): AdminSeatMap {
  const base: Record<string, Partial<AdminSeat>> = {
    "7A": {},
    "7B": {},
    "7C": { state: "held" },
    "8A": { state: "blocked" },
    "8B": { state: "booked", bookingReference: "K7M2QX" },
    "8C": { state: "held", pendingPayment: true, bookingReference: "P9X4TW" },
  };
  return {
    rows: 8,
    aisleAfterCol: 1,
    serverTime: "2026-12-07T01:00:00Z",
    seats: Object.entries(base).map(([no, s]) => seat(no, { ...s, ...over[no] })),
  };
}
