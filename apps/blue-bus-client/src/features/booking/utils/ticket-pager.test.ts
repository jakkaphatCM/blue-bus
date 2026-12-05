import { describe, expect, it } from "vitest";
import { clampIndex, indexFromScroll, keyStep, scrollForIndex } from "./ticket-pager";

describe("clampIndex", () => {
  it("keeps the index inside the tickets", () => {
    expect(clampIndex(-1, 4)).toBe(0);
    expect(clampIndex(2, 4)).toBe(2);
    expect(clampIndex(4, 4)).toBe(3);
    expect(clampIndex(3, 0)).toBe(0);
  });
});

describe("keyStep", () => {
  it("maps the arrow keys to a step and ignores other keys", () => {
    expect(keyStep("ArrowLeft")).toBe(-1);
    expect(keyStep("ArrowRight")).toBe(1);
    expect(keyStep("ArrowUp")).toBe(0);
    expect(keyStep("Enter")).toBe(0);
  });
});

describe("indexFromScroll", () => {
  // 4 slides 350 wide with a 40 gap: snap points 0, 390, 780, 1170.
  const max = 1170;

  it("reads the ticket at each snap point", () => {
    expect([0, 390, 780, 1170].map((x) => indexFromScroll(x, max, 4))).toEqual([0, 1, 2, 3]);
  });

  it("rounds a position between snap points to the nearer ticket", () => {
    expect(indexFromScroll(194, max, 4)).toBe(0);
    expect(indexFromScroll(196, max, 4)).toBe(1);
  });

  it("clamps an overscrolled position", () => {
    expect(indexFromScroll(-30, max, 4)).toBe(0);
    expect(indexFromScroll(1300, max, 4)).toBe(3);
  });

  it("is 0 for a single ticket or no scroll range", () => {
    expect(indexFromScroll(0, 0, 1)).toBe(0);
    expect(indexFromScroll(50, 0, 4)).toBe(0);
  });
});

describe("scrollForIndex", () => {
  it("inverts indexFromScroll", () => {
    for (let i = 0; i < 4; i++) {
      expect(indexFromScroll(scrollForIndex(i, 1170, 4), 1170, 4)).toBe(i);
    }
    expect(scrollForIndex(2, 1170, 4)).toBe(780);
  });

  it("clamps the index", () => {
    expect(scrollForIndex(9, 1170, 4)).toBe(1170);
    expect(scrollForIndex(0, 0, 1)).toBe(0);
  });
});
