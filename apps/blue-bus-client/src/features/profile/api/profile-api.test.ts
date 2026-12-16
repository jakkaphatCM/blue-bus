import { beforeEach, describe, expect, it, vi } from "vitest";
import type { AuthUser } from "@/features/auth/server";
import { changePasswordRequest, fetchMe, meQueryKey, updateProfileRequest } from "./profile-api";

const { get, patch, post } = vi.hoisted(() => ({ get: vi.fn(), patch: vi.fn(), post: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { get, patch, post } }));

const USER: AuthUser = {
  id: "01JDX3M8Q5Z7K2V9W4Y6T1R0PA",
  name: "Somchai",
  email: "somchai@example.com",
  role: "customer",
  hasPassword: true,
  phone: "0812345678",
  language: "th",
};
const ENVELOPE = { data: { apiVersion: "1.0.0", data: { kind: "auth.user", item: USER } } };

beforeEach(() => {
  for (const m of [get, patch, post]) {
    m.mockReset();
    m.mockResolvedValue(ENVELOPE);
  }
});

describe("profile requests", () => {
  it("reads the current user", async () => {
    await expect(fetchMe()).resolves.toEqual(USER);
    expect(get).toHaveBeenCalledWith("/api/v1/auth/me");
  });

  it("patches name, phone and language", async () => {
    const body = { name: "Somchai", phone: "081-234 5678", language: "en" as const };
    await expect(updateProfileRequest(body)).resolves.toEqual(USER);
    expect(patch).toHaveBeenCalledWith("/api/v1/auth/me", body);
  });

  it("posts the password change", async () => {
    const body = { currentPassword: "old-password", newPassword: "new-password" };
    await expect(changePasswordRequest(body)).resolves.toEqual(USER);
    expect(post).toHaveBeenCalledWith("/api/v1/auth/me/password", body);
  });
});

describe("meQueryKey", () => {
  it("is scoped to the user so accounts never share a cached profile", () => {
    expect(meQueryKey("a")).toEqual(["auth", "me", "a"]);
    expect(meQueryKey("a")).not.toEqual(meQueryKey("b"));
  });
});

describe("setLanguageRequest", () => {
  it("puts the language and returns the user", async () => {
    const put = vi.fn().mockResolvedValue(ENVELOPE);
    const { api } = await import("@/service/api");
    Object.assign(api, { put });
    const { setLanguageRequest } = await import("./profile-api");
    await expect(setLanguageRequest("en")).resolves.toEqual(USER);
    expect(put).toHaveBeenCalledWith("/api/v1/auth/me/language", { language: "en" });
  });
});
