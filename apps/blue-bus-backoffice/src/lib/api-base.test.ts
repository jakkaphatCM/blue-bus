import { readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { apiBaseURL, apiRewrites } from "./api-base";

describe("apiBaseURL", () => {
  it("trims an absolute base on both sides", () => {
    expect(apiBaseURL({ publicBase: "http://localhost:8080/" }, false)).toBe(
      "http://localhost:8080",
    );
    expect(apiBaseURL({ publicBase: "http://localhost:8080/" }, true)).toBe(
      "http://localhost:8080",
    );
  });

  it("uses the page origin on the client for a relative or unset base", () => {
    expect(apiBaseURL({ publicBase: "/" }, false)).toBe("");
    expect(apiBaseURL({}, false)).toBe("");
  });

  it("uses the proxy target on the server for a relative base", () => {
    expect(apiBaseURL({ publicBase: "/" }, true)).toBe("http://localhost:8080");
    expect(apiBaseURL({ publicBase: "/", proxyTarget: "http://10.0.0.5:8080/" }, true)).toBe(
      "http://10.0.0.5:8080",
    );
  });
});

describe("apiRewrites", () => {
  it("adds none for an absolute base", () => {
    expect(apiRewrites({ publicBase: "http://localhost:8080" })).toEqual([]);
  });

  it("proxies /api/v1 to the target for a relative base", () => {
    expect(apiRewrites({ publicBase: "/" })).toEqual([
      { source: "/api/v1/:path*", destination: "http://localhost:8080/api/v1/:path*" },
    ]);
  });

  it("never catches the Auth.js endpoints", () => {
    const [rule] = apiRewrites({ publicBase: "/" });
    expect(rule?.source.startsWith("/api/v1/")).toBe(true);
    expect("/api/auth/session".startsWith(rule?.source.split(":")[0] ?? "")).toBe(false);
  });
});

// Next needs config.matcher as a static literal, so read it from proxy.ts.
describe("proxy matcher", () => {
  const source = readFileSync(join(__dirname, "../proxy.ts"), "utf8");
  const literal = /matcher:\s*\[\s*"((?:[^"\\]|\\.)*)"\s*\]/.exec(source)?.[1];
  const unescaped = JSON.parse(`"${literal ?? ""}"`) as string;
  const pattern = new RegExp(`^${unescaped}$`);

  it("is found in proxy.ts", () => {
    expect(literal).toBeDefined();
  });

  it.each(["/staff", "/staff/trips/X/scan", "/login"])("guards %s", (path) => {
    expect(pattern.test(path)).toBe(true);
  });

  it.each([
    "/api/v1/trips/X/manifest",
    "/api/auth/session",
    "/_next/static/x.js",
    "/vendor/zxing/zxing_reader.wasm",
  ])("skips %s", (path) => {
    expect(pattern.test(path)).toBe(false);
  });
});
