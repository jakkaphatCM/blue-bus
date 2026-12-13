import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";
import { PROVINCES } from "./provinces";

// The Go list is the source of truth; the test reads the file, nothing imports across apps.
const goList = fileURLToPath(
  new URL("../../../../../blue-bus-api/shared/thaiprovince/provinces.json", import.meta.url),
);

describe("PROVINCES", () => {
  it("equals the API's province list, in the same order", () => {
    const expected: unknown = JSON.parse(readFileSync(goList, "utf8"));
    expect(PROVINCES).toEqual(expected);
  });

  it("has the 77 provinces once each", () => {
    expect(PROVINCES).toHaveLength(77);
    expect(new Set(PROVINCES).size).toBe(77);
  });
});
