import { describe, expect, it } from "vitest";
import { controlsFor, isReference, rowVerdict } from "./page";
import { verdict } from "./test-check-in";

describe("controlsFor", () => {
  it("enables the controls only while the window is open", () => {
    expect(controlsFor("open", true)).toEqual({ show: true, disabled: false });
    expect(controlsFor("notYet", true)).toEqual({ show: true, disabled: true });
    expect(controlsFor("closed", true).show).toBe(false);
    expect(controlsFor("cancelled", true).show).toBe(false);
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
