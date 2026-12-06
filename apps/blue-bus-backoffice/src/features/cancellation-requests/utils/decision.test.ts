import { describe, expect, it } from "vitest";
import type { ApiError } from "@/lib/api-error";
import { decisionOutcome, noteLength, parseStaleNotice, staleQueueHref } from "./decision";

const apiError = (status: number, code: string, fields: ApiError["fields"] = []): ApiError => ({
  status,
  code,
  fields,
});

describe("decisionOutcome", () => {
  it("a request that is no longer pending sends the admin back to the queue", () => {
    expect(decisionOutcome(apiError(409, "CANCELLATION_REQUEST_NOT_PENDING"))).toEqual({
      kind: "stale",
      reason: null,
    });
  });

  it("carries the block reason of CANCELLATION_NOT_ALLOWED", () => {
    const blocked = (reason: unknown) =>
      apiError(409, "CANCELLATION_NOT_ALLOWED", [
        { field: "booking", code: "CANCELLATION_BLOCKED", params: { reason } },
      ]);
    expect(decisionOutcome(blocked("checked_in"))).toEqual({ kind: "stale", reason: "checked_in" });
    expect(decisionOutcome(blocked("departed"))).toEqual({ kind: "stale", reason: "departed" });
    // A reason the backoffice has no copy for falls back to the generic notice.
    expect(decisionOutcome(blocked("past_cutoff"))).toEqual({ kind: "stale", reason: null });
  });

  it("any other 409 is stale too", () => {
    expect(decisionOutcome(apiError(409, "SOMETHING_NEW"))).toEqual({
      kind: "stale",
      reason: null,
    });
  });

  it("404 means the request is gone", () => {
    expect(decisionOutcome(apiError(404, "CANCELLATION_REQUEST_NOT_FOUND"))).toEqual({
      kind: "gone",
    });
  });

  it("a note field error goes onto the note", () => {
    expect(
      decisionOutcome(
        apiError(400, "VALIDATION_FAILED", [
          { field: "note", code: "TOO_LONG", params: { max: 500 } },
        ]),
      ),
    ).toEqual({ kind: "note", code: "TOO_LONG" });
  });

  it("everything else is a message in the dialog", () => {
    expect(decisionOutcome(apiError(500, "INTERNAL_SERVER_ERROR"))).toEqual({
      kind: "message",
      code: "INTERNAL_SERVER_ERROR",
    });
    expect(decisionOutcome(apiError(400, "VALIDATION_FAILED"))).toEqual({
      kind: "message",
      code: "VALIDATION_FAILED",
    });
  });
});

describe("staleQueueHref / parseStaleNotice", () => {
  it("round-trips the reference and reason", () => {
    expect(staleQueueHref("BX7K2M", null)).toBe("/admin/cancellations?stale=BX7K2M");
    expect(staleQueueHref("BX7K2M", "checked_in")).toBe(
      "/admin/cancellations?stale=BX7K2M&reason=checked_in",
    );
    expect(parseStaleNotice({ stale: "BX7K2M", reason: "checked_in" })).toEqual({
      reference: "BX7K2M",
      reason: "checked_in",
    });
    expect(parseStaleNotice({ stale: "BX7K2M" })).toEqual({ reference: "BX7K2M", reason: null });
  });

  it("ignores anything that is not a booking reference (never echoes crafted text)", () => {
    expect(parseStaleNotice({})).toBeNull();
    expect(parseStaleNotice({ stale: "" })).toBeNull();
    expect(parseStaleNotice({ stale: "Call 0812345678" })).toBeNull();
    expect(parseStaleNotice({ stale: "bx7k2m" })).toBeNull();
    expect(parseStaleNotice({ stale: "BX7K2M", reason: "hacked" })).toEqual({
      reference: "BX7K2M",
      reason: null,
    });
  });

  it("takes the first value of a repeated parameter", () => {
    expect(parseStaleNotice({ stale: ["BX7K2M", "VBQGYK"] })).toEqual({
      reference: "BX7K2M",
      reason: null,
    });
  });
});

describe("noteLength", () => {
  it("counts code points of the trimmed note, as the API does", () => {
    expect(noteLength("  ab  ")).toBe(2);
    expect(noteLength("กินข้าว")).toBe(7);
    expect(noteLength("😀")).toBe(1);
  });
});
