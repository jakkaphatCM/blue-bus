import { beforeEach, describe, expect, it, vi } from "vitest";
import type { BackendSession } from "../types";
import {
  googleRequest,
  loginRequest,
  logoutRequest,
  refreshRequest,
  registerRequest,
} from "./auth-api";

const { post } = vi.hoisted(() => ({ post: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { post } }));

const SESSION: BackendSession = {
  accessToken: "access-1",
  accessTokenExpiresAt: "2026-12-02T10:00:00Z",
  refreshToken: "refresh-1",
  refreshTokenExpiresAt: "2026-12-08T10:00:00Z",
  user: {
    id: "01JDX3M8Q5Z7K2V9W4Y6T1R0PA",
    name: "Somchai Jaidee",
    email: "somchai@example.com",
    role: "customer",
    hasPassword: true,
    phone: null,
    language: null,
  },
};

const ENVELOPE = { data: { apiVersion: "1.0.0", data: { kind: "auth.session", item: SESSION } } };

beforeEach(() => {
  post.mockReset();
  post.mockResolvedValue(ENVELOPE);
});

describe("session requests", () => {
  it("logs in as the client app without injecting a session token", async () => {
    await expect(loginRequest("somchai@example.com", "password-1")).resolves.toEqual(SESSION);
    expect(post).toHaveBeenCalledWith(
      "/api/v1/auth/login",
      { email: "somchai@example.com", password: "password-1", app: "client" },
      { skipAuth: true },
    );
  });

  it("posts each session endpoint with its body", async () => {
    await registerRequest("Somchai Jaidee", "somchai@example.com", "password-1", "en");
    await googleRequest("google-id-token", "th");
    await refreshRequest("refresh-1");

    expect(post.mock.calls).toEqual([
      [
        "/api/v1/auth/register",
        {
          name: "Somchai Jaidee",
          email: "somchai@example.com",
          password: "password-1",
          language: "en",
        },
        { skipAuth: true },
      ],
      ["/api/v1/auth/google", { idToken: "google-id-token", language: "th" }, { skipAuth: true }],
      ["/api/v1/auth/refresh", { refreshToken: "refresh-1" }, { skipAuth: true }],
    ]);
  });

  it("rethrows the transport error", async () => {
    const error = new Error("Request failed with status code 401");
    post.mockRejectedValue(error);

    await expect(refreshRequest("refresh-1")).rejects.toBe(error);
  });
});

describe("logoutRequest", () => {
  it("sends the given access token as the bearer token", async () => {
    post.mockResolvedValue({ data: {} });

    await logoutRequest("access-1");

    expect(post).toHaveBeenCalledWith("/api/v1/auth/logout", undefined, {
      skipAuth: true,
      headers: { Authorization: "Bearer access-1" },
    });
  });
});
