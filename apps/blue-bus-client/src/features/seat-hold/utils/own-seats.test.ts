import { describe, expect, it } from "vitest";
import type { Hold } from "@/types/hold";
import { EXPIRED_HOLD_GRACE_MS, ownSeatsFor } from "./own-seats";
import { seat, seatMap } from "./test-fixtures";

const EXPIRES = Date.parse("2026-12-02T10:10:00Z");

function hold(tripId = "T1"): Hold {
  const trip = { ...seatMap().trip, id: tripId };
  return {
    id: "H1",
    expiresAt: "2026-12-02T10:10:00Z",
    serverTime: "2026-12-02T10:00:00Z",
    legs: [{ trip, seatNos: ["1A", "1B"], price: "550.00", subtotal: "1100.00" }],
    total: "1100.00",
  };
}

const heldMap = seatMap([seat("1A", "held"), seat("1B", "held"), seat("1C"), seat("1D")]);

describe("ownSeatsFor", () => {
  it("is the leg's seats while the hold is live, whatever the map shows", () => {
    expect(ownSeatsFor(hold(), "T1", seatMap(), EXPIRES - 1000, 0)).toEqual(["1A", "1B"]);
  });

  it("judges liveness on the server clock", () => {
    // Device clock 5 minutes fast: its 10:14 is the server's 10:09.
    const deviceNow = EXPIRES + 4 * 60_000;
    expect(ownSeatsFor(hold(), "T1", heldMap, deviceNow, -5 * 60_000)).toEqual(["1A", "1B"]);
  });

  it("keeps an expired hold's seats within the grace only while the map still shows them held", () => {
    const map = seatMap([seat("1A", "held"), seat("1B", "available"), seat("1C"), seat("1D")]);
    expect(ownSeatsFor(hold(), "T1", map, EXPIRES + 5000, 0)).toEqual(["1A"]);
  });

  it("drops an expired hold's seats the map shows as anything but held", () => {
    const map = seatMap([seat("1A", "booked"), seat("1B", "blocked"), seat("1C"), seat("1D")]);
    expect(ownSeatsFor(hold(), "T1", map, EXPIRES + 5000, 0)).toEqual([]);
    expect(ownSeatsFor(hold(), "T1", undefined, EXPIRES + 5000, 0)).toEqual([]);
  });

  it("drops every seat once the grace is over, even if the map shows them held", () => {
    expect(ownSeatsFor(hold(), "T1", heldMap, EXPIRES + EXPIRED_HOLD_GRACE_MS + 1, 0)).toEqual([]);
  });

  it("ignores a leg on another trip and a missing hold", () => {
    expect(ownSeatsFor(hold("T2"), "T1", heldMap, EXPIRES - 1000, 0)).toEqual([]);
    expect(ownSeatsFor(null, "T1", heldMap, EXPIRES - 1000, 0)).toEqual([]);
  });
});
