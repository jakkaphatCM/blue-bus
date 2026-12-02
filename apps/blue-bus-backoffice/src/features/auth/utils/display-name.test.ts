import { describe, expect, it } from "vitest";
import { firstName } from "./display-name";

describe("firstName", () => {
  it("returns the first word of a full name", () => {
    expect(firstName("วิภา ผู้ดูแล")).toBe("วิภา");
  });

  it("ignores surrounding and repeated whitespace", () => {
    expect(firstName("  Thana   Staff ")).toBe("Thana");
  });

  it("returns a single-word name unchanged", () => {
    expect(firstName("Admin")).toBe("Admin");
  });

  it("returns an empty string for a blank name", () => {
    expect(firstName("   ")).toBe("");
  });
});
