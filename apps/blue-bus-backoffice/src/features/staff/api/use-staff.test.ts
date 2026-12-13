import { QueryClient, QueryObserver } from "@tanstack/react-query";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { listStations } from "./staff-api";
import { staffKeys, stationsQueryOptions } from "./use-staff";

vi.mock("./staff-api", () => ({ listStations: vi.fn() }));

describe("stationsQueryOptions", () => {
  beforeEach(() => {
    vi.mocked(listStations).mockReset();
  });

  it("refetches cached fresh stations when the home-station picker mounts", async () => {
    vi.mocked(listStations).mockResolvedValue([]);
    const client = new QueryClient();
    client.setQueryData(staffKeys.stations(), []);
    const observer = new QueryObserver(client, stationsQueryOptions(true));
    const unsubscribe = observer.subscribe(() => undefined);
    await vi.waitFor(() => {
      expect(listStations).toHaveBeenCalledTimes(1);
    });
    unsubscribe();
  });

  it("does not fetch while the picker is disabled", () => {
    const client = new QueryClient();
    client.setQueryData(staffKeys.stations(), []);
    const observer = new QueryObserver(client, stationsQueryOptions(false));
    const unsubscribe = observer.subscribe(() => undefined);
    expect(listStations).not.toHaveBeenCalled();
    unsubscribe();
  });
});
