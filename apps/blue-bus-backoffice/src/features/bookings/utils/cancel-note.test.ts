import { describe, expect, it } from "vitest";
import type { ApiError } from "@/lib/api-error";
import { cancelErrorOutcome, cancelNoteLength, validateCancelNote } from "./cancel-note";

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
