import { describe, expect, it } from "vitest";
import { fromSatang, multiplyMoney, toSatang } from "./money";

describe("money", () => {
  it("multiplies a price without floating point error", () => {
    expect(multiplyMoney("0.10", 3)).toBe("0.30");
    expect(multiplyMoney("550.00", 2)).toBe("1100.00");
  });

  it("converts to integer satang", () => {
    expect(toSatang("650.00")).toBe(65000);
    expect(toSatang("0.1")).toBe(10);
    expect(toSatang("12")).toBe(1200);
  });

  it("formats satang with two decimals", () => {
    expect(fromSatang(65000)).toBe("650.00");
    expect(fromSatang(5)).toBe("0.05");
  });
});
