import { QueryClient, QueryObserver } from "@tanstack/react-query";
import { describe, expect, it, vi } from "vitest";
import { listAdminRoutes } from "./trips-api";
import { tripsKeys } from "./keys";
import { adminRoutesQueryOptions } from "./use-schedules";

vi.mock("./trips-api", () => ({
  listAdminRoutes: vi.fn(),
  listSchedules: vi.fn(),
  createSchedule: vi.fn(),
  updateSchedule: vi.fn(),
  deleteSchedule: vi.fn(),
}));

describe("adminRoutesQueryOptions", () => {
  it("refetches cached fresh routes when the slot form mounts", async () => {
    vi.mocked(listAdminRoutes).mockResolvedValue([]);
    const client = new QueryClient();
    client.setQueryData(tripsKeys.routes(), []);
    const observer = new QueryObserver(client, adminRoutesQueryOptions());
    const unsubscribe = observer.subscribe(() => undefined);
    await vi.waitFor(() => {
      expect(listAdminRoutes).toHaveBeenCalledTimes(1);
    });
    unsubscribe();
  });
});
