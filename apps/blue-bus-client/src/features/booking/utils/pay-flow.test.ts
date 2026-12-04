import { describe, expect, it } from "vitest";
import type { ApiError } from "@/lib/api-error";
import { keepSubmitError, keyAfterSubmit, submitErrorAction } from "./pay-flow";

function apiError(status: number, code: string): ApiError {
  return { status, code, fields: [] };
}

describe("keyAfterSubmit", () => {
  const newKey = () => "K2";

  it("replaces the key once the API answered with an attempt for it", () => {
    expect(keyAfterSubmit("K1", { ok: true }, newKey)).toBe("K2");
  });

  it("keeps the key after any error, so a retry cannot start a second attempt", () => {
    for (const error of [
      apiError(0, "INTERNAL_SERVER_ERROR"),
      apiError(502, "INTERNAL_SERVER_ERROR"),
      apiError(409, "PAYMENT_IN_PROGRESS"),
      apiError(409, "BOOKING_NOT_PAYABLE"),
    ]) {
      expect(keyAfterSubmit("K1", { ok: false, error }, newKey), error.code).toBe("K1");
    }
  });
});

describe("submitErrorAction", () => {
  it("refetches on PAYMENT_IN_PROGRESS so the page waits for the other attempt", () => {
    expect(submitErrorAction(apiError(409, "PAYMENT_IN_PROGRESS"))).toEqual({
      refetch: true,
      blocksSubmit: false,
    });
  });

  it.each(["BOOKING_NOT_PAYABLE", "TRIP_NOT_BOOKABLE"])(
    "blocks a new submit after %s and keeps the message on screen",
    (code) => {
      expect(submitErrorAction(apiError(409, code))).toEqual({
        refetch: false,
        blocksSubmit: true,
      });
    },
  );

  it("refetches after a network error or 5xx, in case the attempt was made", () => {
    const action = { refetch: true, blocksSubmit: false };
    expect(submitErrorAction(apiError(0, "INTERNAL_SERVER_ERROR"))).toEqual(action);
    expect(submitErrorAction(apiError(503, "INTERNAL_SERVER_ERROR"))).toEqual(action);
  });

  it("leaves other refusals as a message only", () => {
    expect(submitErrorAction(apiError(400, "VALIDATION_FAILED"))).toEqual({
      refetch: false,
      blocksSubmit: false,
    });
  });
});

describe("keepSubmitError", () => {
  it("keeps PAYMENT_IN_PROGRESS while the page waits for the other attempt", () => {
    expect(keepSubmitError("PAYMENT_IN_PROGRESS", "form", "waiting")).toBe(true);
  });

  it("drops any other error when the page starts waiting", () => {
    expect(keepSubmitError("INTERNAL_SERVER_ERROR", "form", "waiting")).toBe(false);
  });

  it("drops every error once a result arrives", () => {
    expect(keepSubmitError("PAYMENT_IN_PROGRESS", "waiting", "form")).toBe(false);
    expect(keepSubmitError("PAYMENT_IN_PROGRESS", "waiting", "closed")).toBe(false);
  });

  it("keeps an error while the stage does not move between form states", () => {
    expect(keepSubmitError("BOOKING_NOT_PAYABLE", null, "form")).toBe(true);
    expect(keepSubmitError("BOOKING_NOT_PAYABLE", "form", "form")).toBe(true);
  });
});
