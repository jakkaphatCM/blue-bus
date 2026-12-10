import { AxiosError, AxiosHeaders } from "axios";
import { describe, expect, it } from "vitest";
import { parseApiError } from "@/lib/api-error";
import { pendingRefreshError, unauthorizedAction } from "./unauthorized-action";

describe("unauthorizedAction", () => {
  it("signs out when the retry with a fresh token is refused too (revoked elsewhere)", () => {
    expect(unauthorizedAction({ retried: true, token: "t", pending: false })).toBe("signOut");
  });

  it("signs out on a refused retry even while a refresh is pending", () => {
    expect(unauthorizedAction({ retried: true, token: "t", pending: true })).toBe("signOut");
  });

  it("fails the request without signing out while a refresh is pending", () => {
    expect(unauthorizedAction({ retried: false, token: "old", pending: true })).toBe("fail");
  });

  it("signs out when the session has no token", () => {
    expect(unauthorizedAction({ retried: false, token: undefined, pending: false })).toBe(
      "signOut",
    );
  });

  it("retries once with the refreshed token", () => {
    expect(unauthorizedAction({ retried: false, token: "t", pending: false })).toBe("retry");
  });
});

describe("pendingRefreshError", () => {
  const config = { headers: new AxiosHeaders(), url: "/api/v1/orders" };
  const unauthorized = new AxiosError("Request failed", "ERR_BAD_REQUEST", config, undefined, {
    status: 401,
    statusText: "Unauthorized",
    headers: {},
    config,
    data: { error: { code: "UNAUTHORIZED" } },
  });

  it("reads as a retryable outage, not as signed out", () => {
    expect(parseApiError(unauthorized).code).toBe("UNAUTHORIZED");
    expect(parseApiError(pendingRefreshError(unauthorized)).code).toBe("INTERNAL_SERVER_ERROR");
  });

  it("keeps the request's config", () => {
    expect(pendingRefreshError(unauthorized).config).toBe(config);
  });
});
