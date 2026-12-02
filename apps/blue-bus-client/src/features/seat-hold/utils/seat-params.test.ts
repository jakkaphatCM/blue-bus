import { describe, expect, it } from "vitest";
import { parsePax, parseSeatList } from "./seat-params";

describe("parsePax", () => {
  it("clamps the passenger count to 1–6 and defaults to 1", () => {
    expect(parsePax("3")).toBe(3);
    expect(parsePax("0")).toBe(1);
    expect(parsePax("9")).toBe(6);
    expect(parsePax("abc")).toBe(1);
    expect(parsePax(undefined)).toBe(1);
    expect(parsePax("2.7")).toBe(2);
  });
});

describe("parseSeatList", () => {
  it("reads a comma list of seat numbers, dropping junk and repeats", () => {
    expect(parseSeatList("6A, 6b,,6A,<x>,15D")).toEqual(["6A", "6B", "15D"]);
    expect(parseSeatList(undefined)).toEqual([]);
  });
});
