import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { weekdaysLabel } from "./weekdays";

const tTh = (key: string): string => {
  const value = key
    .split(".")
    .reduce<unknown>((cur, part) => (cur as Record<string, unknown>)[part], th);
  if (typeof value !== "string") throw new Error(`missing message ${key}`);
  return value;
};

describe("weekdaysLabel", () => {
  it("says every day", () => {
    expect(weekdaysLabel([7, 6, 5, 4, 3, 2, 1], tTh)).toBe("ทุกวัน");
  });

  it("says Monday to Friday", () => {
    expect(weekdaysLabel([5, 4, 3, 2, 1], tTh)).toBe("จ.–ศ.");
  });

  it("joins the other days in week order", () => {
    expect(weekdaysLabel([7, 1, 4, 4], tTh)).toBe("จ. พฤ. อา.");
  });
});
