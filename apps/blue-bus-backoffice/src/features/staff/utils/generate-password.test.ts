import { afterEach, describe, expect, it, vi } from "vitest";
import { generateStaffPassword } from "./generate-password";

const SHAPE = /^[A-HJ-NP-Za-km-z2-9]{4}(-[A-HJ-NP-Za-km-z2-9]{4}){2}$/;

function counterSource(): (n: number) => Uint32Array {
  let c = 12345;
  return (n) => {
    const out = new Uint32Array(n);
    for (let i = 0; i < n; i++) {
      c = (Math.imul(c, 1664525) + 1013904223) >>> 0;
      out[i] = c;
    }
    return out;
  };
}

describe("generateStaffPassword", () => {
  afterEach(() => vi.restoreAllMocks());

  it("always has three groups of four from the unambiguous alphabet", () => {
    for (let i = 0; i < 1000; i++) {
      const p = generateStaffPassword();
      expect(p).toMatch(SHAPE);
      expect(p).not.toMatch(/[0Oo1lI]/);
    }
  });

  it("puts an upper-case letter, a lower-case letter and a digit in every group", () => {
    for (let i = 0; i < 1000; i++) {
      for (const g of generateStaffPassword().split("-")) {
        expect(g).toMatch(/[A-Z]/);
        expect(g).toMatch(/[a-z]/);
        expect(g).toMatch(/[0-9]/);
      }
    }
  });

  it("is deterministic for a deterministic source", () => {
    expect(generateStaffPassword(counterSource())).toBe(generateStaffPassword(counterSource()));
  });

  it("draws from crypto.getRandomValues by default", () => {
    const spy = vi.spyOn(crypto, "getRandomValues");
    generateStaffPassword();
    expect(spy).toHaveBeenCalled();
  });

  it("rejects values from the biased tail and draws again", () => {
    // The first draw picks the group's upper-case letter (24 letters). 0xFFFFFFFF
    // is past the largest multiple of 24, so it must be thrown away: taken
    // modulo 24 it would give "R" (index 15) instead of the "A" the next value
    // (0) gives. Every later draw is 0, which leaves each group "a2AA" after the
    // shuffle.
    let calls = 0;
    const random = (n: number) => {
      const out = new Uint32Array(n);
      for (let k = 0; k < n; k++) out[k] = calls === 0 && k === 0 ? 0xffffffff : 0;
      calls++;
      return out;
    };
    expect(generateStaffPassword(random)).toBe("a2AA-a2AA-a2AA");
    // 3 groups x (4 picks + 3 shuffle draws) = 21, plus the one rejected draw.
    expect(calls).toBe(22);
  });
});
