import type { JWT } from "next-auth/jwt";
import { describe, expect, it, vi } from "vitest";
import type { BackendSession } from "../types";
import { isTransientRefreshError, nextToken, shouldEndSession } from "./next-token";

const USER: BackendSession["user"] = {
  id: "01JDX3M8Q5Z7K2V9W4Y6T1R0PA",
  name: "Somchai Jaidee",
  email: "somchai@example.com",
  role: "customer",
  hasPassword: true,
  phone: null,
  language: null,
};

const NOW = new Date("2026-12-01T09:00:00Z");

/** A signed-in token whose access token expires at `accessTokenExpiresAt`. */
function signedInToken(accessTokenExpiresAt: string): JWT {
  return {
    sub: USER.id,
    accessToken: "access-old",
    accessTokenExpiresAt,
    refreshToken: "refresh-old",
    refreshTokenExpiresAt: "2026-12-08T09:00:00Z",
    user: USER,
  };
}

const FRESH: BackendSession = {
  accessToken: "access-new",
  accessTokenExpiresAt: "2026-12-02T09:00:00Z",
  refreshToken: "refresh-new",
  refreshTokenExpiresAt: "2026-12-08T09:00:00Z",
  user: USER,
};

// Shaped like an AxiosError: axios' own guard checks `isAxiosError === true`.
function httpError(status?: number) {
  return {
    isAxiosError: true,
    name: "AxiosError",
    message: "Request failed",
    response: status === undefined ? undefined : { status, data: {} },
  };
}

const EXPIRED = "2026-12-01T08:59:30Z";
const VALID = "2026-12-01T12:00:00Z";

describe("shouldEndSession", () => {
  it.each([400, 401, 403, 404])("ends the session on %i", (status) => {
    expect(shouldEndSession(status)).toBe(true);
  });

  it.each([0, 408, 429, 500, 502, 503])("keeps the session on %i", (status) => {
    expect(shouldEndSession(status)).toBe(false);
  });
});

describe("nextToken", () => {
  it("copies the backend session on sign-in", async () => {
    const refresh = vi.fn();

    const token = await nextToken({ name: "x" }, { signInSession: FRESH, now: NOW, refresh });

    expect(token).toEqual({
      name: "x",
      sub: USER.id,
      accessToken: "access-new",
      accessTokenExpiresAt: "2026-12-02T09:00:00Z",
      refreshToken: "refresh-new",
      refreshTokenExpiresAt: "2026-12-08T09:00:00Z",
      user: USER,
      error: undefined,
    });
    expect(refresh).not.toHaveBeenCalled();
  });

  it("keeps a token whose access token is still valid", async () => {
    const refresh = vi.fn();
    const token = signedInToken(VALID);

    await expect(nextToken(token, { now: NOW, refresh })).resolves.toBe(token);
    expect(refresh).not.toHaveBeenCalled();
  });

  it("keeps a token without a refresh token (signed out or already failed)", async () => {
    const refresh = vi.fn();
    const token: JWT = { sub: USER.id, user: USER, error: "RefreshFailed" };

    await expect(nextToken(token, { now: NOW, refresh })).resolves.toBe(token);
    expect(refresh).not.toHaveBeenCalled();
  });

  it("stores the refreshed session when the access token is about to expire", async () => {
    const refresh = vi.fn().mockResolvedValue(FRESH);

    const token = await nextToken(signedInToken(EXPIRED), { now: NOW, refresh });

    expect(refresh).toHaveBeenCalledWith("refresh-old");
    expect(token).toMatchObject({
      accessToken: "access-new",
      refreshToken: "refresh-new",
      error: undefined,
    });
  });

  it.each([401, 403])(
    "ends the session when the API refuses the refresh with %i",
    async (status) => {
      const refresh = vi.fn().mockRejectedValue(httpError(status));

      const token = await nextToken(signedInToken(EXPIRED), { now: NOW, refresh });

      expect(token).toEqual({
        sub: USER.id,
        user: USER,
        accessToken: undefined,
        accessTokenExpiresAt: undefined,
        refreshToken: undefined,
        refreshTokenExpiresAt: undefined,
        error: "RefreshFailed",
      });
    },
  );

  // An expired token whose refresh failed transiently is kept and flagged,
  // so the browser does not sign out on the 401 that follows.
  it.each([500, 503, 429])(
    "keeps and flags the token when the refresh fails with %i",
    async (status) => {
      const refresh = vi.fn().mockRejectedValue(httpError(status));
      const token = signedInToken(EXPIRED);

      await expect(nextToken(token, { now: NOW, refresh })).resolves.toEqual({
        ...token,
        refreshPending: true,
      });
    },
  );

  it("keeps and flags the token when the API cannot be reached", async () => {
    const refresh = vi.fn().mockRejectedValue(httpError());
    const token = signedInToken(EXPIRED);

    await expect(nextToken(token, { now: NOW, refresh })).resolves.toEqual({
      ...token,
      refreshPending: true,
    });
  });

  it("keeps and flags the token on an error that is not an HTTP response", async () => {
    const refresh = vi.fn().mockRejectedValue(new TypeError("boom"));
    const token = signedInToken(EXPIRED);

    await expect(nextToken(token, { now: NOW, refresh })).resolves.toEqual({
      ...token,
      refreshPending: true,
    });
  });

  it("does not flag a token inside the leeway whose refresh failed transiently", async () => {
    const refresh = vi.fn().mockRejectedValue(httpError());
    const token = signedInToken("2026-12-01T09:00:30Z");

    const next = await nextToken(token, { now: NOW, refresh });

    expect(refresh).toHaveBeenCalled();
    expect(next).toBe(token);
    expect(next.refreshPending).toBeUndefined();
  });

  it("clears the flag when the refresh succeeds", async () => {
    const refresh = vi.fn().mockResolvedValue(FRESH);

    const token = await nextToken(
      { ...signedInToken(EXPIRED), refreshPending: true },
      { now: NOW, refresh },
    );

    expect(token.accessToken).toBe("access-new");
    expect(token.refreshPending).toBeUndefined();
  });

  it("clears the flag when the refresh is refused", async () => {
    const refresh = vi.fn().mockRejectedValue(httpError(401));

    const token = await nextToken(
      { ...signedInToken(EXPIRED), refreshPending: true },
      { now: NOW, refresh },
    );

    expect(token.error).toBe("RefreshFailed");
    expect(token.refreshPending).toBeUndefined();
  });
});

describe("isTransientRefreshError", () => {
  it.each([
    ["a 503", httpError(503)],
    ["no response", httpError()],
    ["a non-HTTP error", new Error("x")],
  ])("is true for %s", (_name, error) => {
    expect(isTransientRefreshError(error)).toBe(true);
  });

  it.each([401, 403])("is false for a %i", (status) => {
    expect(isTransientRefreshError(httpError(status))).toBe(false);
  });
});
