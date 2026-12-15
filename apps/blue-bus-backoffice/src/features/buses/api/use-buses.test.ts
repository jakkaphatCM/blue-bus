import {
  keepPreviousData,
  MutationObserver,
  QueryClient,
  QueryObserver,
} from "@tanstack/react-query";
import { beforeEach, describe, expect, it, vi } from "vitest";
import * as catalogueKeys from "@/lib/catalogue-keys";
import { busKeys } from "@/lib/catalogue-keys";
import type { BusDetail } from "../types";
import {
  attachBusImage,
  createBus,
  deleteBus,
  deleteBusImage,
  setBusActive,
  updateBus,
} from "./buses-api";
import {
  attachBusImageMutationOptions,
  busListQueryOptions,
  deleteBusImageMutationOptions,
  createBusMutationOptions,
  deleteBusMutationOptions,
  setBusActiveMutationOptions,
  updateBusMutationOptions,
} from "./use-buses";

vi.mock("./buses-api", () => ({
  createBus: vi.fn(),
  updateBus: vi.fn(),
  setBusActive: vi.fn(),
  deleteBus: vi.fn(),
  attachBusImage: vi.fn(),
  deleteBusImage: vi.fn(),
}));

const detail: BusDetail = {
  id: "b1",
  plate: "11-1101 กรุงเทพมหานคร",
  type: "vip",
  layout: "2-2",
  rowCount: 10,
  capacity: 40,
  status: "active",
  seats: [],
  activeSchedules: [],
  upcomingTrips: [],
  layoutVerdict: { allowed: true, reason: null, tripCount: 0 },
  delete: { allowed: true, reason: null, tripCount: 0, scheduleCount: 0 },
  images: [],
  showImages: false,
};

function clientWithSpy() {
  const client = new QueryClient();
  const invalidate = vi.spyOn(client, "invalidateQueries");
  const invalidated = () => invalidate.mock.calls.map(([filters]) => filters?.queryKey);
  return { client, invalidated };
}

beforeEach(() => {
  vi.mocked(createBus).mockReset().mockResolvedValue(detail);
  vi.mocked(updateBus).mockReset().mockResolvedValue(detail);
  vi.mocked(setBusActive).mockReset().mockResolvedValue(detail);
  vi.mocked(deleteBus).mockReset().mockResolvedValue(undefined);
});

describe("bus mutations", () => {
  it("create invalidates every bus query", async () => {
    const { client, invalidated } = clientWithSpy();
    await new MutationObserver(client, createBusMutationOptions(client)).mutate({
      plate: "11-1101 กรุงเทพมหานคร",
      type: "vip",
      layout: "2-2",
      rowCount: 10,
    });
    expect(invalidated()).toContainEqual(busKeys.all);
  });

  it("update sends the patch, stores the detail and invalidates every bus query", async () => {
    const { client, invalidated } = clientWithSpy();
    await new MutationObserver(client, updateBusMutationOptions(client, "b1")).mutate({
      rowCount: 12,
    });
    expect(updateBus).toHaveBeenCalledWith("b1", { rowCount: 12 });
    expect(client.getQueryData(busKeys.detail("b1"))).toEqual(detail);
    expect(invalidated()).toContainEqual(busKeys.all);
  });

  it("deactivate invalidates every bus query", async () => {
    const { client, invalidated } = clientWithSpy();
    await new MutationObserver(client, setBusActiveMutationOptions(client, "b1")).mutate(false);
    expect(setBusActive).toHaveBeenCalledWith("b1", false);
    expect(invalidated()).toContainEqual(busKeys.all);
  });

  it("delete settles the deleted detail (never refetched) and refreshes the lists", async () => {
    const settle = vi.spyOn(catalogueKeys, "settleDeletedDetail");
    const { client, invalidated } = clientWithSpy();
    client.setQueryData(busKeys.detail("b1"), detail);
    let fetches = 0;
    const stop = new QueryObserver(client, {
      queryKey: busKeys.detail("b1"),
      queryFn: () => {
        fetches += 1;
        return Promise.resolve(detail);
      },
      staleTime: Infinity,
    }).subscribe(() => undefined);
    await new MutationObserver(client, deleteBusMutationOptions(client, "b1")).mutate();
    expect(deleteBus).toHaveBeenCalledWith("b1");
    expect(settle).toHaveBeenCalledWith(client, busKeys.detail("b1"));
    expect(fetches).toBe(0);
    expect(client.getQueryData(busKeys.detail("b1"))).toEqual(detail);
    expect(client.getQueryState(busKeys.detail("b1"))?.isInvalidated).toBe(true);
    expect(invalidated()).toContainEqual(busKeys.lists());
    stop();
    settle.mockRestore();
  });

  it("a refused delete refetches the bus", async () => {
    vi.mocked(deleteBus).mockRejectedValue(new Error("409"));
    const { client, invalidated } = clientWithSpy();
    await expect(
      new MutationObserver(client, deleteBusMutationOptions(client, "b1")).mutate(),
    ).rejects.toThrow("409");
    expect(invalidated()).toContainEqual(busKeys.detail("b1"));
  });
});

describe("bus list query", () => {
  it("keeps the previous rows while a new search, tab or type loads", () => {
    expect(busListQueryOptions({ q: "11", status: "active", type: "vip" }).placeholderData).toBe(
      keepPreviousData,
    );
  });
});

describe("bus image mutations", () => {
  it("attach puts the returned bus into the detail cache", async () => {
    const qc = new QueryClient();
    const bus = { ...detail, images: [{ id: "i1", url: "u", position: 1 }] };
    vi.mocked(attachBusImage).mockResolvedValue(bus);
    await new MutationObserver(qc, attachBusImageMutationOptions(qc, "b1")).mutate({
      uploadId: "u1",
    });
    expect(attachBusImage).toHaveBeenCalledWith("b1", { uploadId: "u1" });
    expect(qc.getQueryData(busKeys.detail("b1"))).toBe(bus);
  });

  it("the show-images switch patches only showImages through the update hook", async () => {
    const qc = new QueryClient();
    await new MutationObserver(qc, updateBusMutationOptions(qc, "b1")).mutate({
      showImages: true,
    });
    expect(updateBus).toHaveBeenCalledWith("b1", { showImages: true });
  });

  it("a refused attach refetches the bus (another tab may have changed its images)", async () => {
    vi.mocked(attachBusImage).mockRejectedValue(new Error("409"));
    const { client, invalidated } = clientWithSpy();
    await expect(
      new MutationObserver(client, attachBusImageMutationOptions(client, "b1")).mutate({
        uploadId: "u1",
      }),
    ).rejects.toThrow("409");
    expect(invalidated()).toContainEqual(busKeys.detail("b1"));
  });

  it("a refused image delete refetches the bus", async () => {
    vi.mocked(deleteBusImage).mockRejectedValue(new Error("404"));
    const { client, invalidated } = clientWithSpy();
    await expect(
      new MutationObserver(client, deleteBusImageMutationOptions(client, "b1")).mutate("i1"),
    ).rejects.toThrow("404");
    expect(invalidated()).toContainEqual(busKeys.detail("b1"));
  });

  it("delete puts the returned bus into the detail cache", async () => {
    const qc = new QueryClient();
    vi.mocked(deleteBusImage).mockResolvedValue(detail);
    await new MutationObserver(qc, deleteBusImageMutationOptions(qc, "b1")).mutate("i1");
    expect(deleteBusImage).toHaveBeenCalledWith("b1", "i1");
    expect(qc.getQueryData(busKeys.detail("b1"))).toBe(detail);
  });
});
