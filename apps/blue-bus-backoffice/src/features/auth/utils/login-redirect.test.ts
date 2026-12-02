import { describe, expect, it } from "vitest";
import { loginRedirectPath } from "./login-redirect";

describe("loginRedirectPath", () => {
  it("carries the requested path and query as callbackUrl", () => {
    expect(loginRedirectPath("/admin?tab=trips", false)).toBe(
      "/login?callbackUrl=%2Fadmin%3Ftab%3Dtrips",
    );
  });

  it("omits the callbackUrl for the root path, which routes by role anyway", () => {
    expect(loginRedirectPath("/", false)).toBe("/login");
  });

  it("flags an expired session so the login page explains why", () => {
    expect(loginRedirectPath("/staff", true)).toBe(
      "/login?callbackUrl=%2Fstaff&error=REFRESH_TOKEN_INVALID",
    );
    expect(loginRedirectPath("/", true)).toBe("/login?error=REFRESH_TOKEN_INVALID");
  });
});
