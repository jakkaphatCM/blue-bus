import {
  keepPreviousData,
  MutationObserver,
  QueryClient,
  QueryObserver,
} from "@tanstack/react-query";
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
  provinceEn: null,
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

  it("delete never refetches the deleted detail but refreshes the reverse, the lists and the stations", async () => {
    const { client, invalidated } = clientWithSpy();
    client.setQueryData(routeKeys.detail("r1"), detail);
    client.setQueryData(routeKeys.detail("r2"), { ...detail, id: "r2" });
    const fetches: string[] = [];
    const observe = (id: string) =>
      new QueryObserver(client, {
        queryKey: routeKeys.detail(id),
        queryFn: () => {
          fetches.push(id);
          return Promise.resolve({ ...detail, id });
        },
        staleTime: Infinity,
      }).subscribe(() => undefined);
    // The deleted route's page is still mounted until it navigates; the reverse's may be too.
    const stopR1 = observe("r1");
    const stopR2 = observe("r2");
    await new MutationObserver(client, deleteRouteMutationOptions(client, "r1")).mutate();
    expect(deleteRoute).toHaveBeenCalledWith("r1");
    expect(fetches).toEqual(["r2"]);
    expect(client.getQueryData(routeKeys.detail("r1"))).toEqual(detail);
    expect(client.getQueryState(routeKeys.detail("r1"))?.isInvalidated).toBe(true);
    expect(invalidated()).toEqual(expect.arrayContaining([routeKeys.lists(), stationKeys.all]));
    stopR1();
    stopR2();
  });

  it("a refused delete refetches the route", async () => {
    vi.mocked(deleteRoute).mockRejectedValue(new Error("409"));
    const { client, invalidated } = clientWithSpy();
    await expect(
      new MutationObserver(client, deleteRouteMutationOptions(client, "r1")).mutate(),
    ).rejects.toThrow("409");
    expect(invalidated()).toContainEqual(routeKeys.details());
  });
});

describe("route list query", () => {
  it("keeps the previous rows while a new search or tab loads", () => {
    expect(routeListQueryOptions({ q: "ข", status: "active" }).placeholderData).toBe(
      keepPreviousData,
    );
  });
});
