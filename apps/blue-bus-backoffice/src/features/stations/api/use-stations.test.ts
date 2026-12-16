import {
  keepPreviousData,
  MutationObserver,
  QueryClient,
  QueryObserver,
} from "@tanstack/react-query";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { routeKeys, stationKeys } from "@/lib/catalogue-keys";
import type { StationDetail } from "../types";
import { createStation, deleteStation, setStationActive, updateStation } from "./stations-api";
import {
  createStationMutationOptions,
  deleteStationMutationOptions,
  setStationActiveMutationOptions,
  stationListQueryOptions,
  updateStationMutationOptions,
} from "./use-stations";

vi.mock("./stations-api", () => ({
  createStation: vi.fn(),
  updateStation: vi.fn(),
  setStationActive: vi.fn(),
  deleteStation: vi.fn(),
}));

const station = {
  id: "st1",
  nameTh: "หมอชิต 2",
  nameEn: null,
  province: "กรุงเทพมหานคร",
  provinceEn: null,
  address: "999 ถนนกำแพงเพชร 2",
  status: "active",
  activeRouteCount: 0,
  routes: [],
  deactivate: { allowed: true, reason: null, activeRouteCount: 0 },
  delete: { allowed: true, reason: null, routeCount: 0, homeStaff: [] },
} satisfies StationDetail;

function clientWithSpy() {
  const client = new QueryClient();
  const invalidate = vi.spyOn(client, "invalidateQueries");
  const invalidated = () => invalidate.mock.calls.map(([filters]) => filters?.queryKey);
  return { client, invalidated };
}

beforeEach(() => {
  vi.mocked(createStation).mockReset().mockResolvedValue(station);
  vi.mocked(updateStation).mockReset().mockResolvedValue(station);
  vi.mocked(setStationActive).mockReset().mockResolvedValue(station);
  vi.mocked(deleteStation).mockReset().mockResolvedValue(undefined);
});

describe("station mutations", () => {
  it("create puts the new detail in the cache and refreshes the lists", async () => {
    const { client, invalidated } = clientWithSpy();
    await new MutationObserver(client, createStationMutationOptions(client)).mutate({
      nameTh: "หมอชิต 2",
      province: "กรุงเทพมหานคร",
      address: "999 ถนนกำแพงเพชร 2",
    });
    expect(client.getQueryData(stationKeys.detail("st1"))).toEqual(station);
    expect(invalidated()).toContainEqual(stationKeys.lists());
  });

  it("update refreshes the lists and that station", async () => {
    const { client, invalidated } = clientWithSpy();
    await new MutationObserver(client, updateStationMutationOptions(client, "st1")).mutate({
      nameEn: null,
    });
    expect(updateStation).toHaveBeenCalledWith("st1", { nameEn: null });
    expect(invalidated()).toEqual(
      expect.arrayContaining([stationKeys.lists(), stationKeys.detail("st1")]),
    );
  });

  it("deactivate and activate also refresh the routes (their usability changes)", async () => {
    const { client, invalidated } = clientWithSpy();
    await new MutationObserver(client, setStationActiveMutationOptions(client, "st1")).mutate(
      false,
    );
    expect(setStationActive).toHaveBeenCalledWith("st1", false);
    expect(invalidated()).toEqual(
      expect.arrayContaining([stationKeys.lists(), stationKeys.detail("st1"), routeKeys.all]),
    );
  });

  it("a refused write still refetches the detail", async () => {
    vi.mocked(setStationActive).mockRejectedValue(new Error("409"));
    const { client, invalidated } = clientWithSpy();
    await expect(
      new MutationObserver(client, setStationActiveMutationOptions(client, "st1")).mutate(false),
    ).rejects.toThrow("409");
    expect(invalidated()).toContainEqual(stationKeys.detail("st1"));
  });

  it("delete leaves the detail unrefetched (the page is leaving) and refreshes the lists", async () => {
    const { client, invalidated } = clientWithSpy();
    client.setQueryData(stationKeys.detail("st1"), station);
    const refetch = vi.spyOn(client, "refetchQueries");
    const observer = new QueryObserver(client, {
      queryKey: stationKeys.detail("st1"),
      queryFn: () => Promise.resolve(station),
      staleTime: Infinity,
    });
    const unsubscribe = observer.subscribe(() => undefined);
    await new MutationObserver(client, deleteStationMutationOptions(client, "st1")).mutate();
    expect(deleteStation).toHaveBeenCalledWith("st1");
    // Still cached for the mounted page until it navigates, never refetched (it would 404).
    expect(client.getQueryData(stationKeys.detail("st1"))).toEqual(station);
    expect(client.getQueryState(stationKeys.detail("st1"))?.isInvalidated).toBe(true);
    expect(client.isFetching({ queryKey: stationKeys.detail("st1") })).toBe(0);
    expect(refetch.mock.calls.map(([f]) => f?.queryKey)).not.toContainEqual(
      stationKeys.detail("st1"),
    );
    expect(invalidated()).toContainEqual(stationKeys.lists());
    unsubscribe();
  });
});

describe("station list query", () => {
  it("keeps the previous rows while a new search or tab loads", () => {
    expect(stationListQueryOptions({ q: "ข", status: "active" }).placeholderData).toBe(
      keepPreviousData,
    );
  });
});
