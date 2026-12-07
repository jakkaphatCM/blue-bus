import { describe, expect, it } from "vitest";
import { groupRuns, moveIndex, PAGE_STEP, typeaheadIndex } from "./dropdown-nav";

const opts = (labels: string[], disabled: number[] = []) =>
  labels.map((label, i) => ({ label, disabled: disabled.includes(i) }));

describe("moveIndex", () => {
  const five = opts(["a", "b", "c", "d", "e"], [0, 2]);

  it("steps over disabled options and stops at the ends", () => {
    expect(moveIndex(five, 1, "ArrowDown")).toBe(3);
    expect(moveIndex(five, 3, "ArrowUp")).toBe(1);
    expect(moveIndex(five, 4, "ArrowDown")).toBe(4);
    expect(moveIndex(five, 1, "ArrowUp")).toBe(1);
  });
  it("starts from the first or last enabled option with nothing active", () => {
    expect(moveIndex(five, -1, "ArrowDown")).toBe(1);
    expect(moveIndex(five, -1, "ArrowUp")).toBe(4);
    expect(moveIndex(five, 3, "Home")).toBe(1);
    expect(moveIndex(opts(["a", "b", "c"], [2]), 0, "End")).toBe(1);
  });
  it("pages by PAGE_STEP, clamped to the ends", () => {
    const many = opts(Array.from({ length: 25 }, (_, i) => `o${String(i)}`));
    expect(moveIndex(many, 0, "PageDown")).toBe(PAGE_STEP);
    expect(moveIndex(many, 20, "PageDown")).toBe(24);
    expect(moveIndex(many, 15, "PageUp")).toBe(15 - PAGE_STEP);
    expect(moveIndex(many, 3, "PageUp")).toBe(0);
  });
  it("ignores other keys", () => {
    expect(moveIndex(five, 1, "a")).toBeNull();
    expect(moveIndex(five, 1, "Enter")).toBeNull();
  });
});

describe("typeaheadIndex", () => {
  const thai = opts(["ทุกจังหวัด", "กรุงเทพมหานคร", "ขอนแก่น", "เชียงราย", "เชียงใหม่"]);

  it("finds the next label starting with a letter, wrapping, case-insensitive", () => {
    expect(typeaheadIndex(opts(["Apple", "banana", "Cherry"]), 0, "c")).toBe(2);
    expect(typeaheadIndex(opts(["Apple", "banana", "avocado"]), 2, "a")).toBe(0);
    expect(typeaheadIndex(thai, -1, "ก")).toBe(1);
  });
  it("cycles through matches when the same letter repeats", () => {
    expect(typeaheadIndex(thai, 3, "เ")).toBe(4);
    expect(typeaheadIndex(thai, 3, "เเ")).toBe(4);
    expect(typeaheadIndex(thai, 4, "เ")).toBe(3);
  });
  it("keeps the current option while a longer query still matches it", () => {
    expect(typeaheadIndex(thai, 4, "เชียงใ")).toBe(4);
    expect(typeaheadIndex(thai, 3, "เชียงใ")).toBe(4);
  });
  it("skips disabled options and answers -1 without a match", () => {
    expect(typeaheadIndex(opts(["ca", "cb"], [0]), -1, "c")).toBe(1);
    expect(typeaheadIndex(thai, 0, "z")).toBe(-1);
    expect(typeaheadIndex(thai, 0, "")).toBe(-1);
  });
});

describe("groupRuns", () => {
  it("splits consecutive options by group, keeping each option's index", () => {
    const runs = groupRuns([{ group: undefined }, { group: "A" }, { group: "A" }, { group: "B" }]);
    expect(runs.map((r) => [r.group, r.items.map((i) => i.index)])).toEqual([
      [undefined, [0]],
      ["A", [1, 2]],
      ["B", [3]],
    ]);
  });
});
