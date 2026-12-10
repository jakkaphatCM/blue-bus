import { describe, expect, it } from "vitest";
import { unauthorizedAction } from "./unauthorized-action";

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
