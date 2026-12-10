import { beforeEach, describe, expect, it, vi } from "vitest";

const { post, patch } = vi.hoisted(() => ({ post: vi.fn(), patch: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { post, patch } }));

import {
  activateStaff,
  createStaff,
  deactivateStaff,
  setStaffPassword,
  updateStaff,
  updateStaffPreset,
} from "./staff-api";

const member = { id: "s1", name: "A" };

beforeEach(() => {
  post.mockReset().mockResolvedValue({ data: { data: { item: member } } });
  patch.mockReset().mockResolvedValue({ data: { data: { item: member } } });
});

describe("staff account calls", () => {
  it("creates with name, email, preset and password", async () => {
    const body = { name: "A", email: "a@b.c", preset: "checker" as const, password: "pw" };
    await expect(createStaff(body)).resolves.toBe(member);
    expect(post).toHaveBeenCalledWith("/api/v1/admin/staff", body);
  });

  it("updates name and preset by PATCH", async () => {
    await expect(updateStaff("s 1", { name: "B" })).resolves.toBe(member);
    expect(patch).toHaveBeenCalledWith("/api/v1/admin/staff/s%201", { name: "B" });
  });

  it("keeps the preset call going through PATCH with only the preset", async () => {
    await updateStaffPreset("s1", "supervisor");
    expect(patch).toHaveBeenCalledWith("/api/v1/admin/staff/s1", { preset: "supervisor" });
  });

  it("deactivates and activates without a body", async () => {
    await deactivateStaff("s1");
    expect(post).toHaveBeenLastCalledWith("/api/v1/admin/staff/s1/deactivate");
    await activateStaff("s1");
    expect(post).toHaveBeenLastCalledWith("/api/v1/admin/staff/s1/activate");
  });

  it("sets a password with only the password in the body", async () => {
    await setStaffPassword("s1", "pw");
    expect(post).toHaveBeenCalledWith("/api/v1/admin/staff/s1/password", { password: "pw" });
  });
});
