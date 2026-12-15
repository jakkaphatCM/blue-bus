import { describe, expect, it } from "vitest";
import { recallResultsUrl, rememberResultsUrl, RESULTS_MEMORY_KEY } from "./results-memory";

function memoryStorage(initial?: string): Storage {
  const data = new Map<string, string>();
  if (initial) data.set(RESULTS_MEMORY_KEY, initial);
  return {
    get length() {
      return data.size;
    },
    clear: () => {
      data.clear();
    },
    getItem: (k) => data.get(k) ?? null,
    key: (i) => [...data.keys()][i] ?? null,
    removeItem: (k) => {
      data.delete(k);
    },
    setItem: (k, v) => {
      data.set(k, v);
    },
  };
}

const throwing = {
  getItem: () => {
    throw new Error("denied");
  },
  setItem: () => {
    throw new Error("denied");
  },
} as unknown as Storage;

const base = "/trips?from=A&to=B&date=2026-12-16";

describe("results memory", () => {
  it("recallResultsUrl returns the remembered url for the same search", () => {
    const stored = `${base}&sort=price-asc&time=morning`;
    expect(recallResultsUrl(base, memoryStorage(stored))).toBe(stored);
  });

  it("recallResultsUrl ignores another search", () => {
    expect(recallResultsUrl(base, memoryStorage("/trips?from=A&to=B&date=2026-12-17"))).toBe(base);
    const round = `${base}&return=2026-12-18&out=T1`;
    expect(recallResultsUrl(round, memoryStorage(`${base}&return=2026-12-18&out=T2`))).toBe(round);
    expect(recallResultsUrl(base, memoryStorage(`${base}&return=2026-12-18`))).toBe(base);
  });

  it("recallResultsUrl survives a throwing storage", () => {
    expect(recallResultsUrl(base, throwing)).toBe(base);
    expect(() => {
      rememberResultsUrl(base, throwing);
    }).not.toThrow();
    expect(recallResultsUrl(base, null)).toBe(base);
  });

  it("rememberResultsUrl ignores non-results urls", () => {
    const s = memoryStorage();
    rememberResultsUrl("/hold", s);
    expect(s.getItem(RESULTS_MEMORY_KEY)).toBeNull();
    rememberResultsUrl(base, s);
    expect(s.getItem(RESULTS_MEMORY_KEY)).toBe(base);
  });
});
