import { describe, expect, it } from "vitest";
import { safeCallbackUrl, withCallbackUrl } from "./callback-url";

const FALLBACK = "/";

describe("safeCallbackUrl", () => {
  it("keeps a same-origin path with query", () => {
    expect(safeCallbackUrl("/trips/01J?seat=3", FALLBACK)).toBe("/trips/01J?seat=3");
  });

  it("keeps a path with a hash", () => {
    expect(safeCallbackUrl("/account#tickets", FALLBACK)).toBe("/account#tickets");
  });

  it("rejects protocol-relative URLs", () => {
    expect(safeCallbackUrl("//evil.com", FALLBACK)).toBe(FALLBACK);
  });

  it("rejects absolute URLs", () => {
    expect(safeCallbackUrl("https://evil.com/x", FALLBACK)).toBe(FALLBACK);
  });

  it("rejects backslash tricks", () => {
    expect(safeCallbackUrl("/\\evil.com", FALLBACK)).toBe(FALLBACK);
    expect(safeCallbackUrl("/trips\\..\\\\evil.com", FALLBACK)).toBe(FALLBACK);
  });

  it("rejects javascript: URLs", () => {
    expect(safeCallbackUrl("javascript:alert(1)", FALLBACK)).toBe(FALLBACK);
  });

  it("rejects control characters that browsers strip before resolving", () => {
    expect(safeCallbackUrl("/\t/evil.com", FALLBACK)).toBe(FALLBACK);
    expect(safeCallbackUrl("/\n/evil.com", FALLBACK)).toBe(FALLBACK);
  });

  it("rejects dot segments that normalize to a protocol-relative path", () => {
    expect(safeCallbackUrl("/.//evil.com", FALLBACK)).toBe(FALLBACK);
    expect(safeCallbackUrl("/..//evil.com", FALLBACK)).toBe(FALLBACK);
    expect(safeCallbackUrl("/%2e//evil.com", FALLBACK)).toBe(FALLBACK);
    expect(safeCallbackUrl("/a/..//evil.com", FALLBACK)).toBe(FALLBACK);
  });

  it("returns the normalized path", () => {
    expect(safeCallbackUrl("/a/../trips/./01J?seat=3#top", FALLBACK)).toBe("/trips/01J?seat=3#top");
  });

  it("rejects relative paths without a leading slash", () => {
    expect(safeCallbackUrl("account", FALLBACK)).toBe(FALLBACK);
  });

  it("falls back when missing", () => {
    expect(safeCallbackUrl(undefined, FALLBACK)).toBe(FALLBACK);
    expect(safeCallbackUrl(null, FALLBACK)).toBe(FALLBACK);
    expect(safeCallbackUrl("", FALLBACK)).toBe(FALLBACK);
  });
});

describe("withCallbackUrl", () => {
  it("appends the encoded callback url", () => {
    expect(withCallbackUrl("/login", "/trips/01J?seat=3")).toBe(
      "/login?callbackUrl=%2Ftrips%2F01J%3Fseat%3D3",
    );
  });

  it("returns the bare path without one", () => {
    expect(withCallbackUrl("/login", undefined)).toBe("/login");
  });
});
