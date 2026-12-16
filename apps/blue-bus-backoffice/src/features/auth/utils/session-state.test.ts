import type { Session } from "next-auth";
import { describe, expect, it } from "vitest";
import { homePathFor, isBackofficeSession, isSignedIn } from "./session-state";

const SESSION: Session = {
  expires: "2026-12-31T00:00:00Z",
  accessToken: "access-1",
  user: {
    id: "01JDX3M8Q5Z7K2V9W4Y6T1R0PA",
    name: "Somchai",
    email: "somchai@example.com",
    role: "admin",
    language: null,
  },
};

describe("isSignedIn", () => {
  it("accepts a session with a user and no error", () => {
    expect(isSignedIn(SESSION)).toBe(true);
  });

  it("treats a failed refresh as signed out", () => {
    expect(isSignedIn({ ...SESSION, accessToken: undefined, error: "RefreshFailed" })).toBe(false);
  });

  it("treats a missing session as signed out", () => {
    expect(isSignedIn(null)).toBe(false);
    expect(isSignedIn(undefined)).toBe(false);
  });
});

describe("isBackofficeSession / homePathFor", () => {
  const withRole = (role: string): Session => ({
    ...SESSION,
    user: { ...SESSION.user, role: role as "admin" },
  });

  it("accepts admin and staff", () => {
    expect(isBackofficeSession(withRole("admin"))).toBe(true);
    expect(isBackofficeSession(withRole("staff"))).toBe(true);
  });

  it("rejects a foreign role, a failed refresh and no session", () => {
    expect(isBackofficeSession(withRole("customer"))).toBe(false);
    expect(isBackofficeSession({ ...SESSION, error: "RefreshFailed" })).toBe(false);
    expect(isBackofficeSession(null)).toBe(false);
  });

  it("maps roles to their home and everything else to /login", () => {
    expect(homePathFor(withRole("admin"))).toBe("/admin");
    expect(homePathFor(withRole("staff"))).toBe("/staff");
    expect(homePathFor(withRole("customer"))).toBe("/login");
    expect(homePathFor(null)).toBe("/login");
  });
});
