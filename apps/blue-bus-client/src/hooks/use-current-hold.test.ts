import { QueryClient } from "@tanstack/react-query";
import { describe, expect, it, vi } from "vitest";
import type { Hold, HoldSnapshot } from "@/types/hold";
import type { TripSummary } from "@/types/trip";
import { holdKeys, holdDeadline, writeCurrentHold } from "./use-current-hold";

vi.mock("@/service/api", () => ({ api: {} }));

const TRIP: TripSummary = {
  id: "T1",
  departureAt: "2026-12-02T13:00:00Z",
  arrivalAt: "2026-12-02T23:00:00Z",
  price: "550.00",
  busType: "standard",
  layout: "2-2",
  origin: { id: "S1", nameTh: "หมอชิต 2", nameEn: null, province: "กรุงเทพมหานคร" },
  destination: { id: "S2", nameTh: "อาเขต", nameEn: null, province: "เชียงใหม่" },
  seatsLeft: 4,
  capacity: 4,
};

const HOLD: Hold = {
  id: "H1",
  expiresAt: "2026-12-02T10:10:00Z",
  serverTime: "2026-12-02T10:00:00Z",
  legs: [{ trip: TRIP, seatNos: ["6A"], price: "550.00", subtotal: "550.00" }],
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

describe("holdDeadline", () => {
  it("pairs the hold's times with when the snapshot arrived", () => {
    expect(holdDeadline({ hold: HOLD, receivedAt: 5, totalMs: 600_000 })).toEqual({
      ...HOLD,
      receivedAt: 5,
      totalMs: 600_000,
    });
  });

  it("is null without a hold", () => {
    expect(holdDeadline({ hold: null, receivedAt: 5 })).toBeNull();
    expect(holdDeadline(undefined)).toBeNull();
  });
});
