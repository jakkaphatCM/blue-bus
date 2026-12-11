import { beforeEach, describe, expect, it, vi } from "vitest";

const get = vi.hoisted(() => vi.fn());
vi.mock("@/service/api", () => ({ api: { get } }));

import { fetchBookingSummary, fetchDashboard } from "./dashboard-api";

beforeEach(() => get.mockReset());

describe("dashboard api", () => {
  it("reads the summary with from and to and unwraps the item", async () => {
    const item = { total: 3, byStatus: {}, serverTime: "2026-12-11T00:00:00Z" };
    get.mockResolvedValue({ data: { data: { item } } });
    const res = await fetchBookingSummary({ from: "2026-12-11", to: "2026-12-17" });
    expect(get).toHaveBeenCalledWith("/api/v1/admin/bookings/summary", {
      params: { from: "2026-12-11", to: "2026-12-17" },
    });
    expect(res).toEqual({ ...item, range: { from: "2026-12-11", to: "2026-12-17" } });
  });

  it("reads the dashboard and unwraps the item", async () => {
    const item = { serverTime: "x" };
    get.mockResolvedValue({ data: { data: { item } } });
    expect(await fetchDashboard()).toBe(item);
    expect(get).toHaveBeenCalledWith("/api/v1/admin/dashboard");
  });
});
