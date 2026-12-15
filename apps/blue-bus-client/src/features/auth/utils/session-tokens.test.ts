import { describe, expect, it } from "vitest";
import type { BackendSession } from "../types";
import { accessTokenExpired, needsRefresh, toJwtFields } from "./session-tokens";

const EXPIRES_AT = "2026-12-01T10:00:00Z";

describe("needsRefresh", () => {
  it("needs a refresh 59 seconds before expiry", () => {
    expect(needsRefresh(EXPIRES_AT, new Date("2026-12-01T09:59:01Z"))).toBe(true);
  });

  it("does not need a refresh 61 seconds before expiry", () => {
    expect(needsRefresh(EXPIRES_AT, new Date("2026-12-01T09:58:59Z"))).toBe(false);
  });

  it("needs a refresh after expiry", () => {
    expect(needsRefresh(EXPIRES_AT, new Date("2026-12-01T10:00:01Z"))).toBe(true);
  });

  it("needs a refresh when the expiry is not a valid date", () => {
    expect(needsRefresh("not-a-date", new Date("2026-12-01T09:00:00Z"))).toBe(true);
  });
});

describe("accessTokenExpired", () => {
  const NOW = new Date("2026-12-01T09:00:00Z");

  it("is false before the expiry", () => {
    expect(accessTokenExpired("2026-12-01T09:00:01Z", NOW)).toBe(false);
  });

  it("is true at the expiry", () => {
    expect(accessTokenExpired("2026-12-01T09:00:00Z", NOW)).toBe(true);
  });

  it("treats an unparsable expiry as expired", () => {
    expect(accessTokenExpired("nope", NOW)).toBe(true);
  });
});

describe("toJwtFields", () => {
  it("copies the backend session into the token fields and clears any error", () => {
    const session: BackendSession = {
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

    expect(toJwtFields(session)).toEqual({
      accessToken: "access-1",
      accessTokenExpiresAt: "2026-12-02T10:00:00Z",
      refreshToken: "refresh-1",
      refreshTokenExpiresAt: "2026-12-08T10:00:00Z",
      user: session.user,
      error: undefined,
    });
  });
});
