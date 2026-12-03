import { QueryClient, QueryObserver } from "@tanstack/react-query";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { SeatMap } from "../types";
import { seat, seatMap } from "../utils/test-fixtures";
import { createSeatCacheSync, type SeatCacheSync } from "./seat-cache-sync";
import { seatMapKeys, seatMapQueryOptions } from "./use-seat-map";

const { get } = vi.hoisted(() => ({ get: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { get }, isAxiosError: () => false }));

interface Deferred {
  resolve: (map: SeatMap) => void;
}

/** Each GET /seats call waits until the test resolves it. */
function deferFetches(): Deferred[] {
  const calls: Deferred[] = [];
  get.mockImplementation(
    () =>
      new Promise((resolve) => {
        calls.push({
          resolve: (map) => {
            resolve({ data: { apiVersion: "1.0.0", data: { kind: "trip.seatMap", item: map } } });
          },
        });
      }),
  );
  return calls;
}

const flush = () => new Promise((r) => setTimeout(r, 0));
const KEY = seatMapKeys.detail("T1");

let client: QueryClient;
let sync: SeatCacheSync;
let unsubscribe: () => void;

/** Mounts the map like useSeatMap does: an active observer, first fetch running. */
function mountMap() {
  const observer = new QueryObserver(client, seatMapQueryOptions(client, "T1"));
  unsubscribe = observer.subscribe(() => undefined);
}

beforeEach(() => {
  get.mockReset();
  client = new QueryClient();
  sync = createSeatCacheSync(client, "T1");
});

afterEach(() => {
  unsubscribe();
  sync.dispose();
  client.clear();
});

describe("seat cache sync during the first fetch", () => {
  it("reloads the snapshot when ready arrives before the first one returns", async () => {
    const calls = deferFetches();
    mountMap();
    await flush();
    expect(calls).toHaveLength(1);

    const reload = sync.reloadSnapshot();
    await flush();
    expect(calls).toHaveLength(2);
    expect(client.getQueryState(KEY)?.status).toBe("pending");

    calls[0]?.resolve(seatMap([seat("1A", "available", 0)]));
    calls[1]?.resolve(seatMap([seat("1A", "held", 1)]));
    await reload;

    expect(client.getQueryState(KEY)?.status).toBe("success");
    expect(client.getQueryData<SeatMap>(KEY)?.seats[0]).toMatchObject({
      status: "held",
      version: 1,
    });
  });

  it("applies a seat event seen before the first snapshot when it is newer", async () => {
    const calls = deferFetches();
    mountMap();
    await flush();

    sync.applyEvent({ seatNo: "1A", status: "held", version: 2 });
    sync.applyEvent({ seatNo: "1B", status: "held", version: 1 });
    calls[0]?.resolve(seatMap([seat("1A", "available", 1), seat("1B", "booked", 3)]));
    await flush();

    const seats = client.getQueryData<SeatMap>(KEY)?.seats;
    expect(seats?.[0]).toMatchObject({ status: "held", version: 2 });
    expect(seats?.[1]).toMatchObject({ status: "booked", version: 3 });
  });

  it("keeps a live seat set during the fetch over an older snapshot (Review Focus 1)", async () => {
    const calls = deferFetches();
    mountMap();
    await flush();

    client.setQueryData(KEY, seatMap([seat("1A", "held", 3)]));
    calls[0]?.resolve(seatMap([seat("1A", "available", 2)]));
    await flush();

    expect(client.getQueryData<SeatMap>(KEY)?.seats[0]).toMatchObject({
      status: "held",
      version: 3,
    });
  });

  it("forgets buffered events once disposed", async () => {
    const calls = deferFetches();
    mountMap();
    await flush();

    sync.applyEvent({ seatNo: "1A", status: "held", version: 2 });
    sync.dispose();
    calls[0]?.resolve(seatMap([seat("1A", "available", 1)]));
    await flush();

    expect(client.getQueryData<SeatMap>(KEY)?.seats[0]?.status).toBe("available");
  });
});
