import { beforeEach, describe, expect, it, vi } from "vitest";

const { get, post, patch, del } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  patch: vi.fn(),
  del: vi.fn(),
}));
vi.mock("@/service/api", () => ({ api: { get, post, patch, delete: del } }));

import {
  attachBusImage,
  createBus,
  deleteBus,
  deleteBusImage,
  presignBusImage,
  getBus,
  listBuses,
  setBusActive,
  updateBus,
} from "./buses-api";

const item = { id: "b1" };
const counts = { active: 2, inactive: 1 };

beforeEach(() => {
  get.mockReset().mockResolvedValue({ data: { data: { item, items: [item], counts } } });
  post.mockReset().mockResolvedValue({ data: { data: { item } } });
  patch.mockReset().mockResolvedValue({ data: { data: { item } } });
  del.mockReset().mockResolvedValue({ status: 204 });
});

describe("bus calls", () => {
  it("lists with q, status and type, returning the items and the tab counts", async () => {
    await expect(listBuses({ q: "11-11", status: "active", type: "vip" })).resolves.toEqual({
      items: [item],
      counts,
    });
    expect(get).toHaveBeenCalledWith("/api/v1/admin/buses", {
      params: { status: "active", q: "11-11", type: "vip" },
    });
  });

  it("leaves out an empty q and an absent type", async () => {
    await listBuses({ q: "", status: "inactive" });
    expect(get).toHaveBeenCalledWith("/api/v1/admin/buses", { params: { status: "inactive" } });
  });

  it("reads one bus by its encoded id", async () => {
    await expect(getBus("b 1")).resolves.toBe(item);
    expect(get).toHaveBeenCalledWith("/api/v1/admin/buses/b%201");
  });

  it("creates with plate, type, layout and rowCount", async () => {
    const body = {
      plate: "11-1101 กรุงเทพมหานคร",
      type: "vip",
      layout: "2-1",
      rowCount: 10,
    } as const;
    await expect(createBus(body)).resolves.toBe(item);
    expect(post).toHaveBeenCalledWith("/api/v1/admin/buses", body);
  });

  it("patches only the given fields", async () => {
    await expect(updateBus("b1", { rowCount: 12 })).resolves.toBe(item);
    expect(patch).toHaveBeenCalledWith("/api/v1/admin/buses/b1", { rowCount: 12 });
  });

  it("activates and deactivates", async () => {
    await setBusActive("b1", true);
    expect(post).toHaveBeenLastCalledWith("/api/v1/admin/buses/b1/activate");
    await setBusActive("b1", false);
    expect(post).toHaveBeenLastCalledWith("/api/v1/admin/buses/b1/deactivate");
  });

  it("deletes without reading a body (204)", async () => {
    await expect(deleteBus("b1")).resolves.toBeUndefined();
    expect(del).toHaveBeenCalledWith("/api/v1/admin/buses/b1");
  });
});

describe("bus image calls", () => {
  it("presigns with contentType, size and replaceImageId", async () => {
    post.mockResolvedValue({ data: { data: { item: { uploadId: "u1" } } } });
    await expect(
      presignBusImage("b1", { contentType: "image/png", size: 3, replaceImageId: "i1" }),
    ).resolves.toEqual({ uploadId: "u1" });
    expect(post).toHaveBeenCalledWith("/api/v1/admin/buses/b1/images/uploads", {
      contentType: "image/png",
      size: 3,
      replaceImageId: "i1",
    });
  });

  it("attaches by uploadId and returns the bus", async () => {
    await expect(attachBusImage("b1", { uploadId: "u1" })).resolves.toBe(item);
    expect(post).toHaveBeenCalledWith("/api/v1/admin/buses/b1/images", { uploadId: "u1" });
  });

  it("deletes an image and returns the bus", async () => {
    del.mockResolvedValue({ data: { data: { item } } });
    await expect(deleteBusImage("b1", "i 1")).resolves.toBe(item);
    expect(del).toHaveBeenCalledWith("/api/v1/admin/buses/b1/images/i%201");
  });
});
