import { describe, expect, it } from "vitest";
import { formatPhone } from "./format-phone";

describe("formatPhone", () => {
  it("groups a 10-digit mobile number 3-3-4", () => {
    expect(formatPhone("0812345678")).toBe("081 234 5678");
  });

  it("ignores the spaces and dashes typed in", () => {
    expect(formatPhone("081-234-5678")).toBe("081 234 5678");
    expect(formatPhone(" 081 2345 678 ")).toBe("081 234 5678");
  });

  it("groups a 9-digit Bangkok number 2-3-4", () => {
    expect(formatPhone("021234567")).toBe("02 123 4567");
    expect(formatPhone("02-123-4567")).toBe("02 123 4567");
  });

  it("leaves any other input unchanged", () => {
    expect(formatPhone("053123456")).toBe("053123456");
    expect(formatPhone("08123")).toBe("08123");
    expect(formatPhone("+66812345678")).toBe("+66812345678");
    expect(formatPhone("")).toBe("");
  });
});
