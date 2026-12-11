import { describe, expect, it } from "vitest";
import en from "../../../../messages/en.json";
import th from "../../../../messages/th.json";
import {
  ADMIN_CANCEL_REASONS,
  BOOKING_STATUSES,
  PAYMENT_STATUSES,
  TIMELINE_KINDS,
  type CancellationReason,
} from "../types";
import {
  BOOKING_STATUS_KEY,
  CANCEL_REASON_KEY,
  CANCELLATION_REASON_KEY,
  cancellationReasonKey,
  PAYMENT_STATUS_KEY,
  TIMELINE_KIND_KEY,
} from "./labels";

function lookup(messages: unknown, path: string): unknown {
  return path
    .split(".")
    .reduce<unknown>(
      (o, k) => (o as Record<string, unknown> | undefined)?.[k],
      (messages as { bookings: unknown }).bookings,
    );
}

const CANCELLATION_REASONS: CancellationReason[] = [
  "customer",
  "replaced",
  "request_approved",
  "admin",
  "trip_cancelled",
];

describe("label keys", () => {
  const groups: [string, readonly string[], Record<string, string>][] = [
    ["status", BOOKING_STATUSES, BOOKING_STATUS_KEY],
    ["payment", PAYMENT_STATUSES, PAYMENT_STATUS_KEY],
    ["cancel reason", ADMIN_CANCEL_REASONS, CANCEL_REASON_KEY],
    ["cancelled reason", CANCELLATION_REASONS, CANCELLATION_REASON_KEY],
    ["timeline kind", TIMELINE_KINDS, TIMELINE_KIND_KEY],
  ];

  for (const [name, values, keys] of groups) {
    it(`every ${name} has a non-empty th and en message`, () => {
      expect(Object.keys(keys).sort()).toEqual([...values].sort());
      for (const value of values) {
        const key = keys[value] ?? "";
        expect(lookup(th, key), `th ${key}`).toBeTruthy();
        expect(lookup(en, key), `en ${key}`).toBeTruthy();
      }
    });
  }

  it("uses the agreed Thai wording", () => {
    expect(th.bookings.status.pending_payment).toBe("รอชำระเงิน");
    expect(th.bookings.payment.refunded).toBe("คืนเงินแล้ว (จำลอง)");
  });
});

describe("cancellationReasonKey", () => {
  it("names the operator only when the booking's own trip was cancelled", () => {
    expect(cancellationReasonKey("trip_cancelled", true)).toBe("cancelledReason.trip_cancelled");
    expect(th.bookings.cancelledReason.trip_cancelled).toBe("ยกเลิกเพราะยกเลิกเที่ยวรถ");
  });

  it("says cancelled with its order when another booking's trip was cancelled", () => {
    const key = cancellationReasonKey("trip_cancelled", false);
    expect(key).toBe("cancelledReason.with_order");
    // The client's wording (withOrderShortTitle).
    expect(lookup(th, key)).toBe("ยกเลิกพร้อมคำสั่งซื้อ");
    expect(lookup(en, key)).toBe("Cancelled with its order");
  });

  it("keeps every other reason's own key either way", () => {
    for (const reason of CANCELLATION_REASONS.filter((r) => r !== "trip_cancelled")) {
      expect(cancellationReasonKey(reason, false)).toBe(CANCELLATION_REASON_KEY[reason]);
      expect(cancellationReasonKey(reason, true)).toBe(CANCELLATION_REASON_KEY[reason]);
    }
  });
});
