import { describe, expect, it, vi } from "vitest";
import { createKeyedSingleFlight } from "./single-flight";

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

const TTL_MS = 10_000;

describe("createKeyedSingleFlight", () => {
  it("calls refreshRequest once for two concurrent calls with the same token", async () => {
    const pending = deferred<string>();
    const refreshRequest = vi.fn(() => pending.promise);
    const refreshOnce = createKeyedSingleFlight(refreshRequest, { ttlMs: TTL_MS, now: () => 0 });

    const first = refreshOnce("refresh-1");
    const second = refreshOnce("refresh-1");
    pending.resolve("rotated");

    await expect(Promise.all([first, second])).resolves.toEqual(["rotated", "rotated"]);
    expect(refreshRequest).toHaveBeenCalledTimes(1);
    expect(refreshRequest).toHaveBeenCalledWith("refresh-1");
  });

  it("calls refreshRequest separately for different tokens", async () => {
    const refreshRequest = vi.fn((token: string) => Promise.resolve(`rotated-${token}`));
    const refreshOnce = createKeyedSingleFlight(refreshRequest, { ttlMs: TTL_MS, now: () => 0 });

    await expect(Promise.all([refreshOnce("a"), refreshOnce("b")])).resolves.toEqual([
      "rotated-a",
      "rotated-b",
    ]);
    expect(refreshRequest).toHaveBeenCalledTimes(2);
  });

  it("reuses the resolved result for a duplicate call within the ttl", async () => {
    const clock = { ms: 1_000 };
    const refreshRequest = vi.fn(() => Promise.resolve("rotated"));
    const refreshOnce = createKeyedSingleFlight(refreshRequest, {
      ttlMs: TTL_MS,
      now: () => clock.ms,
    });

    await refreshOnce("refresh-1");
    clock.ms = 1_000 + TTL_MS - 1;

    await expect(refreshOnce("refresh-1")).resolves.toBe("rotated");
    expect(refreshRequest).toHaveBeenCalledTimes(1);
  });

  it("calls refreshRequest again once the ttl has passed", async () => {
    const clock = { ms: 1_000 };
    const refreshRequest = vi.fn(() => Promise.resolve("rotated"));
    const refreshOnce = createKeyedSingleFlight(refreshRequest, {
      ttlMs: TTL_MS,
      now: () => clock.ms,
    });

    await refreshOnce("refresh-1");
    clock.ms = 1_000 + TTL_MS;
    await refreshOnce("refresh-1");

    expect(refreshRequest).toHaveBeenCalledTimes(2);
  });

  it("shares a rejection with concurrent callers but does not cache it", async () => {
    const pending = deferred<string>();
    const refreshRequest = vi
      .fn<(token: string) => Promise<string>>()
      .mockReturnValueOnce(pending.promise)
      .mockResolvedValueOnce("rotated");
    const refreshOnce = createKeyedSingleFlight(refreshRequest, { ttlMs: TTL_MS, now: () => 0 });

    const first = refreshOnce("refresh-1");
    const second = refreshOnce("refresh-1");
    pending.reject(new Error("REFRESH_TOKEN_INVALID"));

    await expect(first).rejects.toThrow("REFRESH_TOKEN_INVALID");
    await expect(second).rejects.toThrow("REFRESH_TOKEN_INVALID");
    await expect(refreshOnce("refresh-1")).resolves.toBe("rotated");
    expect(refreshRequest).toHaveBeenCalledTimes(2);
  });
});
