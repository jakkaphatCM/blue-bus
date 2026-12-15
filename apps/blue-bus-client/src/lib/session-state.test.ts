import type { Session } from "next-auth";
import { describe, expect, it } from "vitest";
import { isSignedIn } from "./session-state";

const SESSION: Session = {
  expires: "2026-12-31T00:00:00Z",
  accessToken: "access-1",
  user: {
    id: "01JDX3M8Q5Z7K2V9W4Y6T1R0PA",
    name: "Somchai",
    email: "somchai@example.com",
    role: "customer",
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
