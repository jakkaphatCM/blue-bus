import { describe, expect, it } from "vitest";
import { visibleRows } from "./visible-rows";

const rows = ["a", "b", "c", "d", "e", "f", "g"];

describe("visibleRows", () => {
  it("keeps the first rows and counts the hidden ones while collapsed", () => {
    expect(visibleRows(rows, 5, false)).toEqual({ rows: ["a", "b", "c", "d", "e"], hidden: 2 });
  });

  it("shows every row when expanded", () => {
    expect(visibleRows(rows, 5, true)).toEqual({ rows, hidden: 0 });
  });

  it("hides nothing when the list fits the limit", () => {
    expect(visibleRows(rows, 7, false)).toEqual({ rows, hidden: 0 });
    expect(visibleRows([], 5, false)).toEqual({ rows: [], hidden: 0 });
  });
});
