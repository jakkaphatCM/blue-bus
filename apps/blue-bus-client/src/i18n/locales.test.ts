import { describe, expect, it } from "vitest";
import { resolveLocale } from "@/i18n/locales";

describe("resolveLocale", () => {
  it("defaults to th when no locale cookie is set", () => {
    expect(resolveLocale(undefined)).toBe("th");
  });

  it("defaults to th for an unsupported locale", () => {
    expect(resolveLocale("fr")).toBe("th");
  });

  it("keeps a supported locale", () => {
    expect(resolveLocale("en")).toBe("en");
  });
});
