import { beforeEach, describe, expect, it, vi } from "vitest";
import { seatMap } from "../utils/test-fixtures";
import { fetchSeatMap } from "./seat-map-api";

const { get } = vi.hoisted(() => ({ get: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { get } }));

beforeEach(() => {
  get.mockReset();
});

describe("fetchSeatMap", () => {
  it("fetches the seat map without auth", async () => {
    const map = seatMap();
    get.mockResolvedValue({
      data: { apiVersion: "1.0.0", data: { kind: "trip.seatMap", item: map } },
    });
    await expect(fetchSeatMap("T1")).resolves.toEqual(map);
    expect(get).toHaveBeenCalledWith("/api/v1/trips/T1/seats", { skipAuth: true });
  });

  it("propagates an API error", async () => {
    get.mockRejectedValue(new Error("404"));
    await expect(fetchSeatMap("T1")).rejects.toThrow("404");
  });
});
