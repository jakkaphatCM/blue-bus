import { afterEach, describe, expect, it, vi } from "vitest";
import { rememberOneTimePassword, takeOneTimePassword } from "./one-time-password";

describe("one-time password store", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it("returns the password once, then null", () => {
    rememberOneTimePassword("s1", "Abcd-Efgh-Jk23");
    expect(takeOneTimePassword("s1")).toBe("Abcd-Efgh-Jk23");
    expect(takeOneTimePassword("s1")).toBeNull();
  });

  it("returns null for another staff id and keeps the stored one", () => {
    rememberOneTimePassword("s2", "pw");
    expect(takeOneTimePassword("other")).toBeNull();
    expect(takeOneTimePassword("s2")).toBe("pw");
  });

  it("never writes to web storage", () => {
    const set = vi.fn();
    vi.stubGlobal("localStorage", { setItem: set });
    vi.stubGlobal("sessionStorage", { setItem: set });
    rememberOneTimePassword("s3", "pw");
    takeOneTimePassword("s3");
    expect(set).not.toHaveBeenCalled();
  });
});
