import { beforeEach, describe, expect, it, vi } from "vitest";

const { get, post, patch, del } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  patch: vi.fn(),
  del: vi.fn(),
}));
vi.mock("@/service/api", () => ({ api: { get, post, patch, delete: del } }));

import {
  activateRoute,
  createRoute,
  deactivateRoute,
  deleteRoute,
  fetchRoute,
  listRoutes,
  listRouteStations,
  updateRouteStations,
} from "./routes-api";

const item = { id: "r1" };
const counts = { active: 2, inactive: 0 };

beforeEach(() => {
  get.mockReset().mockResolvedValue({ data: { data: { item, items: [item], counts } } });
  post.mockReset().mockResolvedValue({ data: { data: { item } } });
  patch.mockReset().mockResolvedValue({ data: { data: { item } } });
  del.mockReset().mockResolvedValue({ status: 204 });
});

describe("route calls", () => {
  it("lists with q and status, returning the items and the tab counts", async () => {
    await expect(listRoutes({ q: "เชียงใหม่", status: "active" })).resolves.toEqual({
      items: [item],
      counts,
    });
    expect(get).toHaveBeenCalledWith("/api/v1/admin/routes", {
      params: { status: "active", q: "เชียงใหม่" },
    });
  });

  it("lists every route of both statuses for the form's duplicate check", async () => {
    await listRoutes();
    expect(get).toHaveBeenCalledWith("/api/v1/admin/routes", { params: {} });
  });

  it("lists the active stations for the pickers", async () => {
    await expect(listRouteStations()).resolves.toEqual({ items: [item], counts });
    expect(get).toHaveBeenCalledWith("/api/v1/admin/stations", { params: { status: "active" } });
  });

  it("reads one route by its encoded id", async () => {
    await expect(fetchRoute("r 1")).resolves.toBe(item);
    expect(get).toHaveBeenCalledWith("/api/v1/admin/routes/r%201");
  });

  it("creates with the stations and the reverse flag", async () => {
    const body = { originId: "a", destinationId: "b", createReverse: true };
    await expect(createRoute(body)).resolves.toBe(item);
    expect(post).toHaveBeenCalledWith("/api/v1/admin/routes", body);
  });

  it("changes the stations by PATCH", async () => {
    await expect(updateRouteStations("r1", { originId: "a", destinationId: "c" })).resolves.toBe(
      item,
    );
    expect(patch).toHaveBeenCalledWith("/api/v1/admin/routes/r1", {
      originId: "a",
      destinationId: "c",
    });
  });

  it("deactivates, activates and deletes", async () => {
    await expect(deactivateRoute("r1")).resolves.toBe(item);
    expect(post).toHaveBeenLastCalledWith("/api/v1/admin/routes/r1/deactivate");
    await expect(activateRoute("r1")).resolves.toBe(item);
    expect(post).toHaveBeenLastCalledWith("/api/v1/admin/routes/r1/activate");
    await expect(deleteRoute("r1")).resolves.toBeUndefined();
    expect(del).toHaveBeenCalledWith("/api/v1/admin/routes/r1");
  });
});
