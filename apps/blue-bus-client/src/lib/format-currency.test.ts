import { describe, expect, it } from "vitest";
import { formatCurrency } from "@/lib/format-currency";

describe("formatCurrency", () => {
  it("formats a THB amount with the ฿ symbol and two decimal places", () => {
    expect(formatCurrency(1234.5)).toBe("฿1,234.50");
  });

  it("formats zero as ฿0.00", () => {
    expect(formatCurrency(0)).toBe("฿0.00");
  });

  it("formats a negative amount (e.g. a discount line) with a minus sign", () => {
    expect(formatCurrency(-50)).toBe("-฿50.00");
  });

  it("rounds beyond two decimal places to the nearest satang", () => {
    expect(formatCurrency(9.999)).toBe("฿10.00");
  });

  it("formats another currency when one is passed explicitly", () => {
    expect(formatCurrency(10, "USD")).toContain("10.00");
  });
});
