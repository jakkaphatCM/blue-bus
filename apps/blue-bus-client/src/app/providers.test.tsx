import type { Session } from "next-auth";
import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, describe, expect, it, vi } from "vitest";
import { getAccessToken, setAccessToken } from "@/service/token-store";
import { Providers } from "./providers";

vi.mock("@/service/api", () => ({ api: {} }));

const session: Session = {
  user: { id: "U1", name: "Malee", email: "m@example.com", role: "customer", language: null },
  accessToken: "access-1",
  expires: "2099-01-01T00:00:00Z",
};

/** Reads the token store while rendering, as the first data hooks do. */
function tokenSeenByFirstRender(s: Session | null): string | undefined {
  let seen: string | undefined;
  function Probe() {
    seen = getAccessToken();
    return null;
  }
  renderToStaticMarkup(
    <Providers session={s}>
      <Probe />
    </Providers>,
  );
  return seen;
}

describe("Providers", () => {
  afterEach(() => {
    setAccessToken(undefined);
  });

  // A full page load must not send its first queries without the token
  // (they used to 401 once and recover through the refresh-retry path).
  it("has the server session's token before the first data hooks run", () => {
    expect(tokenSeenByFirstRender(session)).toBe("access-1");
  });

  it("has no token for a signed-out visitor or a failed refresh", () => {
    expect(tokenSeenByFirstRender(null)).toBeUndefined();
    expect(tokenSeenByFirstRender({ ...session, error: "RefreshFailed" })).toBeUndefined();
  });
});
