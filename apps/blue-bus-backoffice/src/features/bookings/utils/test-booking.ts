import type { BookingDetail } from "../types";

const station = (province: string, nameTh: string) => ({
  id: nameTh,
  nameTh,
  nameEn: null,
  province,
  provinceEn: null,
  address: "ถนนทดสอบ",
});

/**
 * The mockup's D1 booking: BX7K2M, confirmed and paid on the second attempt,
 * two passengers on ส. 12 ธ.ค. 69 08:30 → 17:30, one booking of a round-trip
 * order with Q4TN8C. Test fixture only.
 */
export function bookingDetail(over: Partial<BookingDetail> = {}): BookingDetail {
  return {
    id: "01JBOOKING0000000000000001",
    reference: "BX7K2M",
    orderId: "01JORDER00000000000000001",
    status: "confirmed",
    expiresAt: "2026-12-11T02:22:00Z",
    serverTime: "2026-12-11T03:00:00Z",
    contact: { phone: "081-234-5678", email: "somchai@example.com" },
    passengers: [
      { position: 1, fullName: "สมชาย ใจดี", idType: "national_id", idLast4: "4821" },
      { position: 2, fullName: "สมหญิง ใจดี", idType: "national_id", idLast4: "1937" },
    ],
    legs: [
      {
        trip: {
          id: "trip1",
          departureAt: "2026-12-12T01:30:00Z",
          arrivalAt: "2026-12-12T10:30:00Z",
          price: "650.00",
          busType: "vip",
          layout: "2-1",
          origin: station("กรุงเทพมหานคร", "หมอชิต 2"),
          destination: station("เชียงใหม่", "บขส. 2"),
          seatsLeft: 10,
          capacity: 24,
        },
        seats: [
          { seatNo: "3A", passengerPosition: 1, price: "650.00" },
          { seatNo: "3B", passengerPosition: 2, price: "650.00" },
        ],
        subtotal: "1300.00",
      },
    ],
    total: "1300.00",
    paymentStatus: "succeeded",
    latestPaymentStatus: "succeeded",
    refund: null,
    pendingOrder: null,
    confirmedAt: "2026-12-11T02:15:00Z",
    tickets: [
      {
        id: "tk1",
        status: "valid",
        passengerPosition: 1,
        legIndex: 0,
        seatNo: "3A",
        qrToken: "BBT1.x.y",
        checkedInAt: null,
      },
      {
        id: "tk2",
        status: "valid",
        passengerPosition: 2,
        legIndex: 0,
        seatNo: "3B",
        qrToken: "BBT1.x.z",
        checkedInAt: null,
      },
    ],
    cancelledAt: null,
    cancellationReason: null,
    cancellation: {
      kind: "request",
      allowed: true,
      reason: null,
      deadline: "2026-12-11T01:30:00Z",
      requestDeadline: "2026-12-11T01:30:00Z",
      request: null,
    },
    tripCancelled: false,
    customer: { id: "u1", name: "สมชาย ใจดี", email: "somchai@example.com" },
    attempts: [
      {
        id: "p2",
        status: "succeeded",
        amount: "2600.00",
        failureReason: null,
        createdAt: "2026-12-11T02:14:50Z",
        resolvedAt: "2026-12-11T02:15:00Z",
        late: false,
        gateway: "simulator",
        gatewayChargeId: null,
        gatewayFailureCode: null,
      },
      {
        id: "p1",
        status: "failed",
        amount: "2600.00",
        failureReason: "card_declined",
        createdAt: "2026-12-11T02:13:50Z",
        resolvedAt: "2026-12-11T02:14:00Z",
        late: false,
        gateway: "simulator",
        gatewayChargeId: null,
        gatewayFailureCode: null,
      },
    ],
    gatewayRefunds: [],
    order: {
      id: "01JORDER00000000000000001",
      total: "2600.00",
      others: [{ id: "01JBOOKING0000000000000002", reference: "Q4TN8C", total: "1300.00" }],
    },
    tripStatus: "scheduled",
    busPlate: "11-1104 กรุงเทพมหานคร",
    adminCancel: { allowed: true, reason: null },
    cancelledBy: null,
    cancellationNote: null,
    timeline: [],
    ...over,
  };
}
