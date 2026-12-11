import { describe, expect, it } from "vitest";
import type { ApiError } from "@/lib/api-error";
import {
  cancelErrorOutcome,
  cancelNoteLength,
  openCancelOutcome,
  settledCancelOutcome,
  validateCancelNote,
} from "./cancel-note";
import { bookingDetail } from "./test-booking";

describe("validateCancelNote", () => {
  it("asks for a note when it is empty or only spaces", () => {
    expect(validateCancelNote("")).toBe("required");
    expect(validateCancelNote("  ")).toBe("required");
    expect(validateCancelNote("\n\t ")).toBe("required");
  });

  it("accepts 500 code points and refuses 501, counting Thai marks one by one", () => {
    // "กิ่" is three code points (ก, ิ, ่).
    const thai = "กิ่".repeat(166) + "ก" + "ข"; // 498 + 2 = 500
    expect(cancelNoteLength(thai)).toBe(500);
    expect(validateCancelNote(thai)).toBeNull();
    expect(validateCancelNote(thai + "ค")).toBe("tooLong");
  });

  it("counts an emoji as one code point, like the API's rune count", () => {
    expect(cancelNoteLength("👍".repeat(500))).toBe(500);
    expect(validateCancelNote("👍".repeat(500))).toBeNull();
    expect(validateCancelNote("👍".repeat(501))).toBe("tooLong");
  });

  it("trims before counting", () => {
    expect(cancelNoteLength("  ป่วย  ")).toBe(4);
    expect(validateCancelNote(" " + "ก".repeat(500) + " ")).toBeNull();
  });
});

function apiError(over: Partial<ApiError>): ApiError {
  return { status: 500, code: "INTERNAL_SERVER_ERROR", fields: [], ...over };
}

describe("cancelErrorOutcome", () => {
  it("reads the refusal reason of a 409", () => {
    expect(
      cancelErrorOutcome(
        apiError({
          status: 409,
          code: "CANCELLATION_NOT_ALLOWED",
          fields: [{ field: "booking", code: "NOT_ALLOWED", params: { reason: "checked_in" } }],
        }),
      ),
    ).toEqual({ kind: "refused", reason: "checked_in" });
  });

  it("keeps a refusal without a known reason as a refusal", () => {
    expect(
      cancelErrorOutcome(
        apiError({
          status: 409,
          code: "CANCELLATION_NOT_ALLOWED",
          fields: [{ field: "booking", code: "NOT_ALLOWED", params: { reason: "nope" } }],
        }),
      ),
    ).toEqual({ kind: "refused", reason: null });
    expect(cancelErrorOutcome(apiError({ status: 409, code: "CANCELLATION_NOT_ALLOWED" }))).toEqual(
      { kind: "refused", reason: null },
    );
  });

  it("puts a note error under the field", () => {
    expect(
      cancelErrorOutcome(
        apiError({
          status: 400,
          code: "VALIDATION_FAILED",
          fields: [{ field: "note", code: "TOO_LONG", params: { max: 500 } }],
        }),
      ),
    ).toEqual({ kind: "note", code: "TOO_LONG" });
  });

  it("shows anything else as a message", () => {
    expect(cancelErrorOutcome(apiError({}))).toEqual({
      kind: "message",
      code: "INTERNAL_SERVER_ERROR",
    });
    expect(cancelErrorOutcome(apiError({ status: 404, code: "BOOKING_NOT_FOUND" }))).toEqual({
      kind: "message",
      code: "BOOKING_NOT_FOUND",
    });
  });
});

describe("settledCancelOutcome", () => {
  const allowed = bookingDetail();
  const cancelled = bookingDetail({
    status: "cancelled",
    cancelledAt: "2026-12-11T03:31:00Z",
    cancellationReason: "admin",
    refund: { amount: "1300.00", refundedAt: "2026-12-11T03:31:00Z" },
    adminCancel: { allowed: false, reason: "not_confirmed" },
  });
  const serverError = apiError({});
  const network = apiError({ status: 0 });
  const refusal = apiError({
    status: 409,
    code: "CANCELLATION_NOT_ALLOWED",
    fields: [{ field: "booking", code: "NOT_ALLOWED", params: { reason: "checked_in" } }],
  });

  it("is done when the refetched booking is cancelled after a 5xx or network error", () => {
    // The cancel may have committed and its answer got lost on the way back.
    expect(settledCancelOutcome(cancelled, serverError)).toEqual({
      kind: "done",
      refund: "1300.00",
    });
    expect(settledCancelOutcome(cancelled, network)).toEqual({ kind: "done", refund: "1300.00" });
  });

  it("is already cancelled, never done or refused, when a 409 came back for a cancelled booking", () => {
    // Someone or something else cancelled it: this Admin's POST changed nothing.
    const notConfirmed = apiError({
      status: 409,
      code: "CANCELLATION_NOT_ALLOWED",
      fields: [{ field: "booking", code: "NOT_ALLOWED", params: { reason: "not_confirmed" } }],
    });
    expect(settledCancelOutcome(cancelled, notConfirmed)).toEqual({ kind: "alreadyCancelled" });
    expect(settledCancelOutcome(cancelled, refusal)).toEqual({ kind: "alreadyCancelled" });
  });

  it("is already cancelled after any other 4xx for a cancelled booking", () => {
    const tooLong = apiError({
      status: 400,
      code: "VALIDATION_FAILED",
      fields: [{ field: "note", code: "TOO_LONG", params: { max: 500 } }],
    });
    expect(settledCancelOutcome(cancelled, tooLong)).toEqual({ kind: "alreadyCancelled" });
  });

  it("is done when the booking is cancelled with no error", () => {
    expect(settledCancelOutcome(cancelled, null)).toEqual({ kind: "done", refund: "1300.00" });
  });

  it("falls back to the booking total when the cancelled booking carries no refund", () => {
    expect(settledCancelOutcome({ ...cancelled, refund: null }, serverError)).toEqual({
      kind: "done",
      refund: "1300.00",
    });
    expect(settledCancelOutcome({ ...cancelled, refund: null, total: "540.00" }, null)).toEqual({
      kind: "done",
      refund: "540.00",
    });
  });

  it("is refused by a 409 when the booking is not cancelled", () => {
    const checkedIn = bookingDetail({ adminCancel: { allowed: false, reason: "checked_in" } });
    expect(settledCancelOutcome(checkedIn, refusal)).toEqual({
      kind: "refused",
      reason: "checked_in",
    });
    // The refetch failed: the 409 alone still refuses.
    expect(settledCancelOutcome(allowed, refusal)).toEqual({
      kind: "refused",
      reason: "checked_in",
    });
  });

  it("is refused whenever the refetched booking no longer allows the cancel", () => {
    const departed = bookingDetail({ adminCancel: { allowed: false, reason: "departed" } });
    expect(settledCancelOutcome(departed, serverError)).toEqual({
      kind: "refused",
      reason: "departed",
    });
    expect(settledCancelOutcome(departed, null)).toEqual({ kind: "refused", reason: "departed" });
  });

  it("puts a 400 note error under the field", () => {
    const tooLong = apiError({
      status: 400,
      code: "VALIDATION_FAILED",
      fields: [{ field: "note", code: "TOO_LONG", params: { max: 500 } }],
    });
    expect(settledCancelOutcome(allowed, tooLong)).toEqual({ kind: "note", code: "TOO_LONG" });
  });

  it("keeps the dialog open with a message when the booking is still allowed", () => {
    expect(settledCancelOutcome(allowed, network)).toEqual({
      kind: "message",
      code: "INTERNAL_SERVER_ERROR",
    });
  });

  it("is nothing while the booking is still allowed and no error came back", () => {
    expect(settledCancelOutcome(allowed, null)).toBeNull();
  });
});

describe("openCancelOutcome", () => {
  it("is nothing while the cancel is allowed", () => {
    expect(openCancelOutcome(bookingDetail())).toBeNull();
  });

  it("is refused with the X2 reason when the booking changed before any press", () => {
    const checkedIn = bookingDetail({ adminCancel: { allowed: false, reason: "checked_in" } });
    expect(openCancelOutcome(checkedIn)).toEqual({ kind: "refused", reason: "checked_in" });
  });

  it("is already cancelled, never the not_confirmed text, for a booking cancelled meanwhile", () => {
    const cancelled = bookingDetail({
      status: "cancelled",
      adminCancel: { allowed: false, reason: "not_confirmed" },
    });
    expect(openCancelOutcome(cancelled)).toEqual({ kind: "alreadyCancelled" });
  });
});
