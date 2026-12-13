import { keepPreviousData, MutationObserver, QueryClient } from "@tanstack/react-query";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { routeKeys, stationKeys } from "@/lib/catalogue-keys";
import type { RouteCreated, RouteDetail } from "../types";
import { createRoute, deleteRoute, setRouteActive, updateRouteStations } from "./routes-api";
import {
  createRouteMutationOptions,
  deleteRouteMutationOptions,
  routeListQueryOptions,
  setRouteActiveMutationOptions,
  updateRouteStationsMutationOptions,
} from "./use-routes";

vi.mock("./routes-api", () => ({
  createRoute: vi.fn(),
  updateRouteStations: vi.fn(),
  setRouteActive: vi.fn(),
  deleteRoute: vi.fn(),
}));

const stop = (id: string, province: string) => ({
  id,
  nameTh: "บขส.",
  nameEn: null,
  province,
  address: "ถนนมิตรภาพ",
});

const detail = {
  id: "r1",
  origin: stop("a", "กรุงเทพมหานคร"),
  destination: stop("b", "ขอนแก่น"),
  status: "active",
  usable: true,
  reverse: null,
  stationsEditable: true,
  deactivate: { allowed: true, reason: null, activeSchedules: [], upcomingTrips: [] },
  delete: { allowed: true, reason: null, tripCount: 0, scheduleCount: 0 },
} satisfies RouteDetail;

const created = {
  ...detail,
  reverse: { id: "r2", status: "active", created: true },
} satisfies RouteCreated;

function clientWithSpy() {
  const client = new QueryClient();
  const invalidate = vi.spyOn(client, "invalidateQueries");
  const invalidated = () => invalidate.mock.calls.map(([filters]) => filters?.queryKey);
  return { client, invalidated };
}

beforeEach(() => {
  vi.mocked(createRoute).mockReset().mockResolvedValue(created);
  vi.mocked(updateRouteStations).mockReset().mockResolvedValue(detail);
  vi.mocked(setRouteActive).mockReset().mockResolvedValue(detail);
  vi.mocked(deleteRoute).mockReset().mockResolvedValue(undefined);
});

describe("route mutations", () => {
  it("create refreshes the route lists and every station (route counts change)", async () => {
    const { client, invalidated } = clientWithSpy();
    await new MutationObserver(client, createRouteMutationOptions(client)).mutate({
      originId: "a",
      destinationId: "b",
      createReverse: true,
    });
    expect(invalidated()).toEqual(expect.arrayContaining([routeKeys.lists(), stationKeys.all]));
  });

  it("a station change refreshes that route, the lists and the stations", async () => {
    const { client, invalidated } = clientWithSpy();
    await new MutationObserver(client, updateRouteStationsMutationOptions(client, "r1")).mutate({
      originId: "a",
      destinationId: "c",
    });
    expect(updateRouteStations).toHaveBeenCalledWith("r1", { originId: "a", destinationId: "c" });
    expect(invalidated()).toEqual(
      expect.arrayContaining([routeKeys.lists(), routeKeys.detail("r1"), stationKeys.all]),
    );
  });

  it("deactivate refreshes that route, the lists and the stations", async () => {
    const { client, invalidated } = clientWithSpy();
    await new MutationObserver(client, setRouteActiveMutationOptions(client, "r1")).mutate(false);
    expect(setRouteActive).toHaveBeenCalledWith("r1", false);
    expect(invalidated()).toEqual(
      expect.arrayContaining([routeKeys.lists(), routeKeys.detail("r1"), stationKeys.all]),
    );
  });

  it("delete drops the detail and refreshes the lists and the stations", async () => {
    const { client, invalidated } = clientWithSpy();
    client.setQueryData(routeKeys.detail("r1"), detail);
    await new MutationObserver(client, deleteRouteMutationOptions(client, "r1")).mutate();
    expect(deleteRoute).toHaveBeenCalledWith("r1");
    expect(client.getQueryData(routeKeys.detail("r1"))).toBeUndefined();
    expect(invalidated()).toEqual(expect.arrayContaining([routeKeys.lists(), stationKeys.all]));
  });
});

describe("route list query", () => {
  it("keeps the previous rows while a new search or tab loads", () => {
    expect(routeListQueryOptions({ q: "ข", status: "active" }).placeholderData).toBe(
      keepPreviousData,
    );
  });
});
