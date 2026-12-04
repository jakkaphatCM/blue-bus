import { describe, expect, it } from "vitest";
import type { ApiError } from "@/lib/api-error";
import { keepSubmitError, keyForSubmit, submitErrorAction } from "./pay-flow";

function apiError(status: number, code: string): ApiError {
  return { status, code, fields: [] };
}

describe("keyForSubmit", () => {
  const newKey = () => "K2";
  const k1 = { key: "K1", latestId: "P1" };

  it("reuses the key on a double click", () => {
    expect(keyForSubmit(k1, "P1", newKey)).toBe(k1);
  });

  it("reuses the key on a retry after a network error that made no attempt", () => {
    expect(keyForSubmit(k1, "P1", newKey)).toEqual({ key: "K1", latestId: "P1" });
  });

  it("makes a new key once the booking shows a newer attempt than the key was made for", () => {
    expect(keyForSubmit(k1, "P2", newKey)).toEqual({ key: "K2", latestId: "P2" });
  });

  it("makes a new key for the first attempt, for one after none, and after a 2xx dropped it", () => {
    expect(keyForSubmit({ key: "K1", latestId: null }, "P1", newKey)).toEqual({
      key: "K2",
      latestId: "P1",
    });
    expect(keyForSubmit(null, null, newKey)).toEqual({ key: "K2", latestId: null });
    expect(keyForSubmit(null, "P1", newKey)).toEqual({ key: "K2", latestId: "P1" });
  });
});

describe("submitErrorAction", () => {
  it("refetches on PAYMENT_IN_PROGRESS so the page waits for the other attempt", () => {
    expect(submitErrorAction(apiError(409, "PAYMENT_IN_PROGRESS"))).toEqual({
      refetch: true,
      blocksSubmit: false,
    });
  });

  // The booking is confirmed, expired or cancelled: reload it so the page
  // closes and goes to the booking page; the message stays until then.
  it("blocks a new submit after BOOKING_NOT_PAYABLE and reloads the booking", () => {
    expect(submitErrorAction(apiError(409, "BOOKING_NOT_PAYABLE"))).toEqual({
      refetch: true,
      blocksSubmit: true,
    });
  });

  it("blocks a new submit after TRIP_NOT_BOOKABLE and keeps the message on screen", () => {
    expect(submitErrorAction(apiError(409, "TRIP_NOT_BOOKABLE"))).toEqual({
      refetch: false,
      blocksSubmit: true,
    });
  });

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

  it("keeps BOOKING_NOT_PAYABLE when the reload closes the page", () => {
    expect(keepSubmitError("BOOKING_NOT_PAYABLE", "form", "closed")).toBe(true);
  });

  it("keeps an error while the stage does not move between form states", () => {
    expect(keepSubmitError("BOOKING_NOT_PAYABLE", null, "form")).toBe(true);
    expect(keepSubmitError("BOOKING_NOT_PAYABLE", "form", "form")).toBe(true);
  });
});
