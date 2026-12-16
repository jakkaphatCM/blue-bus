import { describe, expect, it } from "vitest";
import { localeCookieString } from "./locale-cookie";

describe("localeCookieString", () => {
  it("writes the backoffice locale cookie for document.cookie", () => {
    expect(localeCookieString("en")).toBe(
      "bluebus-bo.locale=en; path=/; max-age=31536000; samesite=lax",
    );
  });
});
