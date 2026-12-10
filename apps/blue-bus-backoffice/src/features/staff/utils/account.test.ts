import { describe, expect, it } from "vitest";
import { accountActions, validateStaffName } from "./account";

describe("accountActions", () => {
  it("offers deactivate for an active member and activate for an inactive one", () => {
    expect(accountActions("active")).toBe("deactivate");
    expect(accountActions("inactive")).toBe("activate");
  });
});

describe("validateStaffName", () => {
  it("trims and accepts 1 to 100 characters", () => {
    expect(validateStaffName("  สมชาย  ")).toEqual({ ok: true, name: "สมชาย" });
    expect(validateStaffName("a".repeat(100)).ok).toBe(true);
  });
  it("rejects empty and over-long names with a field code", () => {
    expect(validateStaffName("   ")).toEqual({ ok: false, code: "REQUIRED" });
    expect(validateStaffName("a".repeat(101))).toEqual({ ok: false, code: "TOO_LONG" });
  });
});
