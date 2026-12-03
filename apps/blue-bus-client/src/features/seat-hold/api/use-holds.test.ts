import { QueryClient } from "@tanstack/react-query";
import { describe, expect, it, vi } from "vitest";
import type { Hold, HoldSnapshot } from "../types";
import { seatMap } from "../utils/test-fixtures";
import { holdKeys, writeCurrentHold } from "./use-holds";

vi.mock("@/service/api", () => ({ api: {} }));

const HOLD: Hold = {
  id: "H1",
  expiresAt: "2026-12-02T10:10:00Z",
  serverTime: "2026-12-02T10:00:00Z",
  legs: [{ trip: seatMap().trip, seatNos: ["6A"], price: "550.00", subtotal: "550.00" }],
  total: "550.00",
};

describe("writeCurrentHold", () => {
  it("is not overwritten by a current-hold refetch that was already in flight", async () => {
    const queryClient = new QueryClient();
    let resolveStale: (s: HoldSnapshot) => void = () => undefined;
    const stale = queryClient
      .query({
        queryKey: holdKeys.current(),
        queryFn: () =>
          new Promise<HoldSnapshot>((resolve) => {
            resolveStale = resolve;
          }),
      })
      .catch(() => undefined);

    const created: HoldSnapshot = { hold: HOLD, receivedAt: 1, totalMs: 600_000 };
    await writeCurrentHold(queryClient, created);
    resolveStale({ hold: null, receivedAt: 0 });
    await stale;

    expect(queryClient.getQueryData(holdKeys.current())).toEqual(created);
  });
});
