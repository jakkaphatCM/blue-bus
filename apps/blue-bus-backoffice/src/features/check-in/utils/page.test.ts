import { describe, expect, it } from "vitest";
import { manifestRefetchInterval, MANIFEST_REFETCH_MS } from "../api/use-check-in";
import { controlsFor, isReference, rowVerdict } from "./page";
import { verdict } from "./test-check-in";

describe("controlsFor", () => {
  it("enables the controls only while the window is open", () => {
    expect(controlsFor("open", true)).toEqual({ show: true, disabled: false, lookup: true });
    expect(controlsFor("notYet", true)).toEqual({ show: true, disabled: true, lookup: false });
    expect(controlsFor("closed", true).show).toBe(false);
    expect(controlsFor("cancelled", true).show).toBe(false);
    expect(controlsFor("closed", true).lookup).toBe(false);
    expect(controlsFor("cancelled", true).lookup).toBe(false);
  });

  it("hides them from a role that cannot check in", () => {
    expect(controlsFor("open", false).show).toBe(false);
  });
});

describe("isReference", () => {
  it("accepts 6 characters after trimming, any case", () => {
    expect(isReference(" k7m2qx ")).toBe(true);
    expect(isReference("K7M2Q")).toBe(false);
    expect(isReference("")).toBe(false);
    expect(isReference("      ")).toBe(false);
  });
});

describe("rowVerdict", () => {
  it("is null for a plain success and the refusal otherwise", () => {
    expect(rowVerdict([verdict({ outcome: "checked_in" })])).toBeNull();
    expect(rowVerdict([verdict({ outcome: "already_checked_in" })])?.outcome).toBe(
      "already_checked_in",
    );
  });
});

const apiError = (status: number) =>
  Object.assign(new Error("x"), {
    isAxiosError: true,
    response: { status, data: { error: { code: "X" } } },
  });

describe("manifestRefetchInterval", () => {
  it("stops polling a 404 and otherwise follows poll", () => {
    expect(manifestRefetchInterval(true, apiError(404))).toBe(false);
    expect(manifestRefetchInterval(true, apiError(500))).toBe(MANIFEST_REFETCH_MS);
    expect(manifestRefetchInterval(true, null)).toBe(MANIFEST_REFETCH_MS);
    expect(manifestRefetchInterval(false, null)).toBe(false);
  });
});
