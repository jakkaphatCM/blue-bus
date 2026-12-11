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
