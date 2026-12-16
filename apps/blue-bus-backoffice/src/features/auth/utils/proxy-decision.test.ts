import type { Session } from "next-auth";
import { describe, expect, it } from "vitest";
import { proxyDecision } from "./proxy-decision";

function sessionWith(role: string, error?: "RefreshFailed"): Session {
  return {
    expires: "2026-12-31T00:00:00Z",
    accessToken: "access-1",
    error,
    // The decoded cookie may carry a role the type does not list.
    user: { id: "01J", name: "N", email: "n@example.com", role: role as "admin", language: null },
  };
}

describe("proxyDecision", () => {
  it("lets a signed-out visitor see a public page", () => {
    expect(proxyDecision("/login", "", null)).toEqual({ action: "next" });
    expect(proxyDecision("/forgot-password", "", null)).toEqual({ action: "next" });
  });

  it("sends a signed-out visitor on a protected path to login with a callback", () => {
    expect(proxyDecision("/admin/trips", "?page=2", null)).toEqual({
      action: "redirect",
      to: "/login?callbackUrl=%2Fadmin%2Ftrips%3Fpage%3D2",
    });
  });

  it("sends a signed-out visitor on / to a bare /login", () => {
    expect(proxyDecision("/", "", null)).toEqual({ action: "redirect", to: "/login" });
  });

  it("reports an expired session when the refresh failed", () => {
    expect(proxyDecision("/admin", "", sessionWith("admin", "RefreshFailed"))).toEqual({
      action: "redirect",
      to: "/login?callbackUrl=%2Fadmin&error=REFRESH_TOKEN_INVALID",
    });
  });

  it("sends a signed-in admin or staff away from /login", () => {
    expect(proxyDecision("/login", "", sessionWith("admin"))).toEqual({
      action: "redirect",
      to: "/",
    });
    expect(proxyDecision("/login", "", sessionWith("staff"))).toEqual({
      action: "redirect",
      to: "/",
    });
  });

  it("lets a signed-in admin through to a protected path", () => {
    expect(proxyDecision("/admin", "", sessionWith("admin"))).toEqual({ action: "next" });
  });

  it("treats a customer session as signed out on / and on /login", () => {
    const customer = sessionWith("customer");
    expect(proxyDecision("/", "", customer)).toEqual({ action: "redirect", to: "/login" });
    expect(proxyDecision("/login", "", customer)).toEqual({ action: "next" });
    expect(proxyDecision("/staff", "", customer)).toEqual({
      action: "redirect",
      to: "/login?callbackUrl=%2Fstaff",
    });
  });
});
