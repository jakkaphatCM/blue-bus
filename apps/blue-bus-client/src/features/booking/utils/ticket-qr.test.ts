import { describe, expect, it } from "vitest";
import { qrModules, qrPathData } from "./ticket-qr";

describe("qrModules", () => {
  it("builds a version 3 (29x29) matrix for a ticket token", () => {
    const m = qrModules("BBT1.01JEZ8T6Q4W1N9V3K5M7P2R8XA.7QK3M2XJ4P6RT9W8NZ5B4HVC2E");
    expect(m).toHaveLength(29);
    expect(m.every((row) => row.length === 29)).toBe(true);
    expect(m[0]?.[0]).toBe(true); // finder pattern corner
  });
});

describe("qrPathData", () => {
  it("draws one rectangle per dark run, shifted by the quiet zone", () => {
    const modules = [
      [true, true, false],
      [false, false, false],
      [true, false, true],
    ];
    expect(qrPathData(modules, 4)).toBe("M4 4h2v1h-2zM4 6h1v1h-1zM6 6h1v1h-1z");
  });

  it("draws nothing for an all-light grid", () => {
    expect(qrPathData([[false, false]], 4)).toBe("");
  });
});
