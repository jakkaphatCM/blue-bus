import { beforeEach, describe, expect, it, vi } from "vitest";
import { releaseHold } from "./holds-api";

const { del } = vi.hoisted(() => ({ del: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { delete: del } }));

beforeEach(() => {
  del.mockReset();
});

describe("holds api", () => {
  it("releases a hold by id", async () => {
    del.mockResolvedValue({ status: 204, data: "" });
    await expect(releaseHold("H 1")).resolves.toBeUndefined();
    expect(del).toHaveBeenCalledWith("/api/v1/holds/H%201");
  });
});
