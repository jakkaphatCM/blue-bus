import type { Booking, BookingSummary } from "@/types/booking";
import type { Hold } from "@/types/hold";
import type { CheckoutValues } from "./passenger-schema";

export function holdFixture(tripId = "T1", seatNos = ["1A", "1B"]): Hold {
  return {
    id: "H1",
    expiresAt: "2026-12-02T18:40:00Z",
    serverTime: "2026-12-02T18:30:00Z",
    total: "1300.00",
    legs: [
      {
        trip: {
          id: tripId,
          departureAt: "2026-12-03T01:00:00Z",
          arrivalAt: "2026-12-03T03:00:00Z",
          price: "650.00",
          busType: "standard",
          layout: "2-2",
          origin: { id: "S1", nameTh: "A", nameEn: null, province: "Chonburi" },
          destination: { id: "S2", nameTh: "B", nameEn: null, province: "Chonburi" },
          seatsLeft: 38,
          capacity: 40,
        },
        seatNos,
        price: "650.00",
        subtotal: "1300.00",
      },
    ],
  };
}

/** A two-leg hold: `outId` with 1A,1B and `backId` with 2A,2B. */
export function roundHoldFixture(outId = "A", backId = "B"): Hold {
  const out = holdFixture(outId, ["1A", "1B"]);
  const back = holdFixture(backId, ["2A", "2B"]);
  return { ...out, legs: [...out.legs, ...back.legs] };
}

export function valuesFixture(): CheckoutValues {
  return {
    passengers: [
      { fullName: "Somchai Jaidee", idType: "national_id", idNumber: "1-1037-01234-52-1" },
      { fullName: "John  O'Neil", idType: "passport", idNumber: "aa 1234567" },
    ],
    contact: { phone: "081 234 5678", email: "Somchai@Example.com" },
  };
}

export function bookingFixture(): Booking {
  const leg = holdFixture("T1").legs[0];
  if (!leg) throw new Error("fixture has no leg");
  return {
    id: "B1",
    reference: "BX7K2M",
    status: "pending_payment",
    expiresAt: "2026-12-02T18:40:00Z",
    serverTime: "2026-12-02T18:30:00Z",
    contact: { phone: "0812345678", email: "a@example.com" },
    passengers: [
      { position: 2, fullName: "Jane Doe", idType: "passport", idLast4: "4567" },
      { position: 1, fullName: "สมชาย ใจดี", idType: "national_id", idLast4: "4521" },
    ],
    legs: [
      {
        trip: leg.trip,
        seats: [
          { seatNo: "6A", passengerPosition: 1, price: "550.00" },
          { seatNo: "6B", passengerPosition: 2, price: "550.00" },
        ],
        subtotal: "1100.00",
      },
    ],
    total: "1100.00",
    payments: [],
    paymentStatus: "pending",
    confirmedAt: null,
    tickets: [],
    cancelledAt: null,
    cancellationReason: null,
    cancellation: {
      kind: "cancel",
      allowed: true,
      reason: null,
      deadline: null,
      requestDeadline: "2026-12-02T01:00:00Z",
      request: null,
    },
  };
}

/** A paid round trip: 2 passengers x 2 legs, outbound 2026-12-03T01:00Z, return 2026-12-05T01:00Z. */
export function roundTripTicketsFixture(): Booking {
  const base = bookingFixture();
  const outbound = base.legs[0];
  if (!outbound) throw new Error("fixture has no leg");
  const ret = {
    ...outbound,
    trip: {
      ...outbound.trip,
      id: "T2",
      departureAt: "2026-12-05T01:00:00Z",
      arrivalAt: "2026-12-05T03:00:00Z",
    },
  };
  const token = (n: string) => `BBT1.01JEZ8T6Q4W1N9V3K5M7P2R8X${n}.7QK3M2XJ4P6RT9W8NZ5B4HVC2E`;
  return {
    ...base,
    status: "confirmed",
    legs: [outbound, ret],
    tickets: [
      {
        id: "K1",
        status: "valid",
        passengerPosition: 1,
        legIndex: 0,
        seatNo: "6A",
        qrToken: token("1"),
        checkedInAt: null,
      },
      {
        id: "K2",
        status: "used",
        passengerPosition: 2,
        legIndex: 0,
        seatNo: "6B",
        qrToken: token("2"),
        checkedInAt: null,
      },
      {
        id: "K3",
        status: "cancelled",
        passengerPosition: 1,
        legIndex: 1,
        seatNo: "7A",
        qrToken: null,
        checkedInAt: null,
      },
      {
        id: "K4",
        status: "expired",
        passengerPosition: 2,
        legIndex: 1,
        seatNo: "7B",
        qrToken: null,
        checkedInAt: null,
      },
    ],
  };
}

/** A pending booking as the list returns it (1 leg, 2 passengers, not yet departed). */
export function summaryFixture(overrides: Partial<BookingSummary> = {}): BookingSummary {
  return {
    id: "B1",
    reference: "BX7K2M",
    status: "pending_payment",
    expiresAt: "2026-12-02T18:40:00Z",
    createdAt: "2026-12-02T18:30:00Z",
    firstDepartureAt: "2026-12-03T01:00:00Z",
    lastArrivalAt: "2026-12-03T03:00:00Z",
    serverTime: "2026-12-02T18:31:00Z",
    passengerCount: 2,
    total: "1300.00",
    paymentStatus: "pending",
    latestPaymentStatus: null,
    cancellationRequestPending: false,
    cancellationReason: null,
    legs: [
      {
        legIndex: 0,
        trip: {
          id: "T1",
          departureAt: "2026-12-03T01:00:00Z",
          arrivalAt: "2026-12-03T03:00:00Z",
          origin: { id: "S1", nameTh: "A", nameEn: null, province: "Chonburi" },
          destination: { id: "S2", nameTh: "B", nameEn: null, province: "Chonburi" },
        },
      },
    ],
    ...overrides,
  };
}
