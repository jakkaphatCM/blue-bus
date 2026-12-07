import { describe, expect, it } from "vitest";
import { pageItems } from "./page-items";

describe("pageItems", () => {
  it("shows every page up to seven", () => {
    expect(pageItems(1, 1)).toEqual([1]);
    expect(pageItems(4, 7)).toEqual([1, 2, 3, 4, 5, 6, 7]);
  });
  it("collapses a gap of two or more pages", () => {
    expect(pageItems(1, 10)).toEqual([1, 2, "…", 10]);
    expect(pageItems(10, 10)).toEqual([1, "…", 9, 10]);
    expect(pageItems(6, 12)).toEqual([1, "…", 5, 6, 7, "…", 12]);
  });
  it("shows the one page of a gap of exactly one", () => {
    expect(pageItems(4, 10)).toEqual([1, 2, 3, 4, 5, "…", 10]);
    expect(pageItems(7, 10)).toEqual([1, "…", 6, 7, 8, 9, 10]);
    expect(pageItems(5, 9)).toEqual([1, "…", 4, 5, 6, "…", 9]);
    expect(pageItems(3, 9)).toEqual([1, 2, 3, 4, "…", 9]);
  });
  it("keeps a current page past the end out of the numbers it cannot link", () => {
    expect(pageItems(20, 8)).toEqual([1, "…", 8]);
  });
});
