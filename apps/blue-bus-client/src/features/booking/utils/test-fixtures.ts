import type { Booking, BookingSummary, Payment, PaymentStatus } from "@/types/booking";
import type { Hold } from "@/types/hold";
import type { Order, OrderBooking } from "@/types/order";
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
          origin: {
            id: "S1",
            nameTh: "A",
            nameEn: null,
            province: "Chonburi",
            provinceEn: null,
            address: "A road",
          },
          destination: {
            id: "S2",
            nameTh: "B",
            nameEn: null,
            province: "Chonburi",
            provinceEn: null,
            address: "B road",
          },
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
    orderId: "o1",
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
    paymentStatus: "pending",
    latestPaymentStatus: null,
    refund: null,
    pendingOrder: { total: "1100.00", others: [] },
    confirmedAt: null,
    tickets: [],
    cancelledAt: null,
    cancellationReason: null,
    // An unpaid booking has no action of its own: it is cancelled with its order.
    cancellation: {
      kind: null,
      allowed: false,
      reason: "not_cancellable",
      deadline: null,
      requestDeadline: "2026-12-02T01:00:00Z",
      request: null,
    },
    tripCancelled: false,
    cancelledWith: null,
  };
}

/**
 * A paid one-way booking of order o1: BX7K2M on T1 (departs
 * 2026-12-03T01:00Z), 2 seats x 650.00 = 1300.00, confirmed at
 * 2026-12-02T18:32Z, tickets K1 (6A, valid) and K2 (6B, used).
 */
export function paidBookingFixture(): Booking {
  const base = bookingFixture();
  const leg = base.legs[0];
  if (!leg) throw new Error("fixture has no leg");
  const token = (n: string) => `BBT1.01JEZ8T6Q4W1N9V3K5M7P2R8X${n}.7QK3M2XJ4P6RT9W8NZ5B4HVC2E`;
  return {
    ...base,
    status: "confirmed",
    legs: [
      {
        trip: { ...leg.trip, price: "650.00" },
        seats: leg.seats.map((s) => ({ ...s, price: "650.00" })),
        subtotal: "1300.00",
      },
    ],
    total: "1300.00",
    paymentStatus: "succeeded",
    latestPaymentStatus: "succeeded",
    pendingOrder: null,
    confirmedAt: "2026-12-02T18:32:00Z",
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
    ],
    cancellation: {
      kind: "request",
      allowed: false,
      reason: "past_cutoff",
      deadline: null,
      requestDeadline: "2026-12-02T01:00:00Z",
      request: null,
    },
  };
}

/** A pending booking as the list returns it (1 leg, 2 passengers, not yet departed). */
export function summaryFixture(overrides: Partial<BookingSummary> = {}): BookingSummary {
  return {
    id: "B1",
    reference: "BX7K2M",
    orderId: "o1",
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
    pendingOrder: { total: "1300.00", others: [] },
    cancellationRequestPending: false,
    cancellationReason: null,
    tripCancelled: false,
    cancelledWith: null,
    legs: [
      {
        legIndex: 0,
        trip: {
          id: "T1",
          departureAt: "2026-12-03T01:00:00Z",
          arrivalAt: "2026-12-03T03:00:00Z",
          origin: {
            id: "S1",
            nameTh: "A",
            nameEn: null,
            province: "Chonburi",
            provinceEn: null,
            address: "A road",
          },
          destination: {
            id: "S2",
            nameTh: "B",
            nameEn: null,
            province: "Chonburi",
            provinceEn: null,
            address: "B road",
          },
        },
      },
    ],
    ...overrides,
  };
}

/** One payment attempt of 1100.00 with the given shown status. */
export function paymentFixture(status: PaymentStatus, id = "P1"): Payment {
  return {
    id,
    status,
    amount: "1100.00",
    failureReason: status === "failed" ? "card_declined" : null,
    authorizeUri: null,
    createdAt: "2026-12-02T18:31:00Z",
    resolvedAt: null,
  };
}

function orderBookingFixture(over: Partial<OrderBooking> = {}): OrderBooking {
  const b = bookingFixture();
  const leg = b.legs[0];
  if (!leg) throw new Error("fixture has no leg");
  return {
    id: b.id,
    reference: b.reference,
    status: b.status,
    trip: leg.trip,
    seats: leg.seats,
    passengers: b.passengers,
    total: b.total,
    requestDeadline: b.cancellation.requestDeadline,
    refund: null,
    cancellationReason: null,
    tripCancelled: false,
    ...over,
  };
}

/** A pending one-way order (o1) with booking B1 (6A, 6B on T1), no attempts. */
export function orderFixture(over: Partial<Order> = {}): Order {
  return {
    id: "o1",
    status: "pending_payment",
    createdAt: "2026-12-02T18:30:00Z",
    expiresAt: "2026-12-02T18:40:00Z",
    serverTime: "2026-12-02T18:30:00Z",
    contact: { phone: "0812345678", email: "a@example.com" },
    total: "1100.00",
    paidAt: null,
    cancelledAt: null,
    cancellationReason: null,
    cancellation: { allowed: true, reason: null },
    bookings: [orderBookingFixture()],
    payments: [],
    paymentStatus: "pending",
    paymentGateway: "simulator",
    ...over,
  };
}

/**
 * A pending round-trip order (o1): BX7K2M on `outId` (seats `outSeats`,
 * departs 2026-12-03T01:00Z) and P4R9TB on `backId` (seats `backSeats`,
 * departs 2026-12-05T01:00Z), 1100.00 each.
 */
export function roundOrderFixture(
  outId = "A",
  backId = "B",
  outSeats = ["6A", "6B"],
  backSeats = ["2A", "2B"],
): Order {
  const base = orderBookingFixture();
  const seats = (seatNos: string[]) =>
    seatNos.map((seatNo, i) => ({ seatNo, passengerPosition: i + 1, price: "550.00" }));
  const out = { ...base, trip: { ...base.trip, id: outId }, seats: seats(outSeats) };
  const back = {
    ...base,
    id: "B2",
    reference: "P4R9TB",
    trip: {
      ...base.trip,
      id: backId,
      departureAt: "2026-12-05T01:00:00Z",
      arrivalAt: "2026-12-05T03:00:00Z",
    },
    seats: seats(backSeats),
  };
  return orderFixture({ total: "2200.00", bookings: [out, back] });
}

/**
 * A pending 2-passenger round trip (o1): BX7K2M on T1 (6A, 6B, departs
 * 2026-12-03T01:00Z) and P4R9TB on T2 (3C, 3D, departs 2026-12-05T01:00Z),
 * 2 seats x 650.00 = 1300.00 each, 2600.00 in all.
 */
export function pendingRoundTrip(): Order {
  const base = roundOrderFixture("T1", "T2", ["6A", "6B"], ["3C", "3D"]);
  return {
    ...base,
    total: "2600.00",
    bookings: base.bookings.map((b) => ({
      ...b,
      trip: { ...b.trip, price: "650.00" },
      seats: b.seats.map((s) => ({ ...s, price: "650.00" })),
      total: "1300.00",
    })),
  };
}

/** `pendingRoundTrip` paid by one attempt of 2600.00 at 2026-12-02T18:32Z. */
export function paidRoundTrip(): Order {
  const base = pendingRoundTrip();
  return {
    ...base,
    status: "paid",
    paidAt: "2026-12-02T18:32:00Z",
    cancellation: { allowed: false, reason: "not_cancellable" },
    bookings: base.bookings.map((b) => ({ ...b, status: "confirmed" as const })),
    payments: [
      { ...paymentFixture("succeeded"), amount: "2600.00", resolvedAt: "2026-12-02T18:32:00Z" },
    ],
    paymentStatus: "succeeded",
  };
}

/** PAY-09: `pendingRoundTrip` expired, then its 2600.00 success landed late (refund owed). */
export function lateRefund(): Order {
  const base = pendingRoundTrip();
  return {
    ...base,
    status: "expired",
    serverTime: "2026-12-02T18:42:00Z",
    cancellation: { allowed: false, reason: "not_cancellable" },
    bookings: base.bookings.map((b) => ({ ...b, status: "expired" as const })),
    payments: [
      {
        ...paymentFixture("refund_required"),
        amount: "2600.00",
        resolvedAt: "2026-12-02T18:41:00Z",
      },
    ],
    paymentStatus: "refund_required",
  };
}

/**
 * `pendingRoundTrip` cancelled whole by a trip cancel of the outbound (T1);
 * its later 2600.00 success was refunded. Both bookings read
 * `trip_cancelled`; only BX7K2M's own trip is cancelled.
 */
export function tripCancelled(): Order {
  const base = pendingRoundTrip();
  return {
    ...base,
    status: "cancelled",
    cancelledAt: "2026-12-02T18:33:00Z",
    cancellationReason: "trip_cancelled",
    cancellation: { allowed: false, reason: "not_cancellable" },
    bookings: base.bookings.map((b, i) => ({
      ...b,
      status: "cancelled" as const,
      cancellationReason: "trip_cancelled" as const,
      tripCancelled: i === 0,
    })),
    payments: [
      { ...paymentFixture("refunded"), amount: "2600.00", resolvedAt: "2026-12-02T18:34:00Z" },
    ],
    paymentStatus: "refunded",
  };
}
