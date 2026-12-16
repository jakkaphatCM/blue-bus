import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Station, TripSummary } from "@/types/trip";
import { fetchStations } from "./stations-api";
import { searchTrips } from "./trips-api";

const { get } = vi.hoisted(() => ({ get: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { get } }));

const STATION: Station = {
  id: "S1",
  nameTh: "หมอชิต 2",
  nameEn: null,
  province: "กรุงเทพมหานคร",
  provinceEn: null,
};
const TRIP = { id: "T1", seatsLeft: 3, capacity: 40 } as TripSummary;

beforeEach(() => {
  get.mockReset();
});

describe("fetchStations", () => {
  it("requests stations without auth and returns the items", async () => {
    get.mockResolvedValue({
      data: { apiVersion: "1.0.0", data: { kind: "stations", items: [STATION] } },
    });
    await expect(fetchStations()).resolves.toEqual([STATION]);
    expect(get).toHaveBeenCalledWith("/api/v1/stations", { skipAuth: true });
  });
});

describe("searchTrips", () => {
  it("searches trips with from, to and date params", async () => {
    get.mockResolvedValue({
      data: { apiVersion: "1.0.0", data: { kind: "trips", items: [TRIP] } },
    });
    await expect(searchTrips({ from: "S1", to: "S2", date: "2026-12-03" })).resolves.toEqual([
      TRIP,
    ]);
    expect(get).toHaveBeenCalledWith("/api/v1/trips", {
      params: { from: "S1", to: "S2", date: "2026-12-03" },
      skipAuth: true,
    });
  });
});
