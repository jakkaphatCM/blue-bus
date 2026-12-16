import { describe, expect, it } from "vitest";
import type { Hold, HoldLeg } from "@/types/hold";
import th from "../../../../messages/th.json";
import { resumeMessage } from "./resume-message";

function leg(id: string): HoldLeg {
  return {
    trip: {
      id,
      departureAt: "2026-12-03T01:00:00Z",
      arrivalAt: "2026-12-03T03:00:00Z",
      price: "650.00",
      busType: "standard",
      layout: "2-2",
      origin: {
        id: "S1",
        nameTh: "A",
        nameEn: null,
        province: "Chonburi",
        provinceEn: null,
        address: "A road",
      },
      destination: {
        id: "S2",
        nameTh: "B",
        nameEn: null,
        province: "Chonburi",
        provinceEn: null,
        address: "B road",
      },
      seatsLeft: 38,
      capacity: 40,
    },
    seatNos: ["1A"],
    price: "650.00",
    subtotal: "650.00",
  };
}

function holdOf(...ids: string[]): Hold {
  return {
    id: "H1",
    expiresAt: "2026-12-02T18:40:00Z",
    serverTime: "2026-12-02T18:30:00Z",
    total: "650.00",
    legs: ids.map(leg),
  };
}

describe("resumeMessage", () => {
  it("names a round trip with both directions and no departure", () => {
    const m = resumeMessage(holdOf("A", "B"), "th");
    expect(m).toMatchObject({ key: "resumeRound", routeKey: "routeRound", departure: null });
    expect(th.hold.routeRound).toBe("ไป-กลับ {from} ⇄ {to}");
    expect(th.hold.resumeRound).not.toContain("{departure}");
  });

  it("keeps the one-way text with the route and departure time", () => {
    const m = resumeMessage(holdOf("A"), "th");
    expect(m).toMatchObject({
      key: "resume",
      routeKey: "route",
      from: "Chonburi (A)",
      to: "Chonburi (B)",
    });
    expect(m?.departure).toBe("08:00");
    expect(th.hold.resume).toContain("{departure}");
  });

  it("is null without legs", () => {
    expect(resumeMessage({ ...holdOf("A"), legs: [] }, "th")).toBeNull();
  });
});
