import { beforeEach, describe, expect, it, vi } from "vitest";

const { get, post, patch, del } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  patch: vi.fn(),
  del: vi.fn(),
}));
vi.mock("@/service/api", () => ({ api: { get, post, patch, delete: del } }));

import {
  activateStation,
  createStation,
  deactivateStation,
  deleteStation,
  fetchStation,
  listStations,
  updateStation,
} from "./stations-api";

const item = { id: "st1", nameTh: "หมอชิต 2" };
const counts = { active: 3, inactive: 1 };

beforeEach(() => {
  get.mockReset().mockResolvedValue({ data: { data: { item, items: [item], counts } } });
  post.mockReset().mockResolvedValue({ data: { data: { item } } });
  patch.mockReset().mockResolvedValue({ data: { data: { item } } });
  del.mockReset().mockResolvedValue({ status: 204 });
});

describe("station calls", () => {
  it("lists with q and status, returning the items and the tab counts", async () => {
    await expect(listStations({ q: "หมอชิต", status: "inactive" })).resolves.toEqual({
      items: [item],
      counts,
    });
    expect(get).toHaveBeenCalledWith("/api/v1/admin/stations", {
      params: { status: "inactive", q: "หมอชิต" },
    });
  });

  it("leaves an empty q out of the list call", async () => {
    await listStations({ q: "", status: "active" });
    expect(get).toHaveBeenCalledWith("/api/v1/admin/stations", { params: { status: "active" } });
  });

  it("reads one station by its encoded id", async () => {
    await expect(fetchStation("st 1")).resolves.toBe(item);
    expect(get).toHaveBeenCalledWith("/api/v1/admin/stations/st%201");
  });

  it("creates with the form body", async () => {
    const body = { nameTh: "อาเขต", province: "เชียงใหม่", address: "ถนนแก้วนวรัฐ" };
    await expect(createStation(body)).resolves.toBe(item);
    expect(post).toHaveBeenCalledWith("/api/v1/admin/stations", body);
  });

  it("updates by PATCH and sends a null nameEn to clear it", async () => {
    await expect(updateStation("st1", { nameEn: null })).resolves.toBe(item);
    expect(patch).toHaveBeenCalledWith("/api/v1/admin/stations/st1", { nameEn: null });
  });

  it("deactivates and activates without a body, returning the detail", async () => {
    await expect(deactivateStation("st1")).resolves.toBe(item);
    expect(post).toHaveBeenLastCalledWith("/api/v1/admin/stations/st1/deactivate");
    await expect(activateStation("st1")).resolves.toBe(item);
    expect(post).toHaveBeenLastCalledWith("/api/v1/admin/stations/st1/activate");
  });

  it("deletes", async () => {
    await expect(deleteStation("st1")).resolves.toBeUndefined();
    expect(del).toHaveBeenCalledWith("/api/v1/admin/stations/st1");
  });
});
