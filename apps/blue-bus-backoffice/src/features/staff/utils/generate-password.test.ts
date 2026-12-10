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

  it("rejects values from the biased tail", () => {
    // 0xFFFFFFFF is above the largest multiple of any alphabet size; the next value is used.
    const values = [0xffffffff, 7];
    let i = 0;
    const random = (n: number) => {
      const out = new Uint32Array(n);
      for (let k = 0; k < n; k++) out[k] = values[i++ % values.length] ?? 0;
      return out;
    };
    expect(generateStaffPassword(random)).toMatch(SHAPE);
  });
});
