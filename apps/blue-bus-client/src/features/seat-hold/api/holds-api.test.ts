import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Hold } from "../types";
import { seatMap } from "../utils/test-fixtures";
import { createHold, fetchCurrentHold, releaseHold } from "./holds-api";

const { get, post, del } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn(), del: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { get, post, delete: del } }));

const HOLD: Hold = {
  id: "H1",
  expiresAt: "2026-12-02T10:10:00Z",
  serverTime: "2026-12-02T10:00:00Z",
  legs: [{ trip: seatMap().trip, seatNos: ["6A", "6B"], price: "550.00", subtotal: "1100.00" }],
  total: "1100.00",
};

function envelope<T>(kind: string, item: T) {
  return { data: { apiVersion: "1.0.0", data: { kind, item } } };
}

beforeEach(() => {
  get.mockReset();
  post.mockReset();
  del.mockReset();
});

describe("holds api", () => {
  it("creates a one-leg hold", async () => {
    post.mockResolvedValue(envelope("hold", HOLD));
    await expect(createHold("T1", ["6A", "6B"])).resolves.toEqual(HOLD);
    expect(post).toHaveBeenCalledWith("/api/v1/holds", {
      legs: [{ tripId: "T1", seatNos: ["6A", "6B"] }],
    });
  });

  it("returns the current hold", async () => {
    get.mockResolvedValue(envelope("hold.current", { hold: HOLD }));
    await expect(fetchCurrentHold()).resolves.toEqual(HOLD);
    expect(get).toHaveBeenCalledWith("/api/v1/holds/current");
  });

  it("returns null when there is no current hold", async () => {
    get.mockResolvedValue(envelope("hold.current", { hold: null }));
    await expect(fetchCurrentHold()).resolves.toBeNull();
  });

  it("releases a hold by id", async () => {
    del.mockResolvedValue({ status: 204, data: "" });
    await expect(releaseHold("H 1")).resolves.toBeUndefined();
    expect(del).toHaveBeenCalledWith("/api/v1/holds/H%201");
  });

  it("propagates an API error", async () => {
    post.mockRejectedValue(new Error("409"));
    await expect(createHold("T1", ["6A"])).rejects.toThrow("409");
  });
});
