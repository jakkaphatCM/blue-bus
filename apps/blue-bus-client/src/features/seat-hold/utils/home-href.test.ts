import { describe, expect, it } from "vitest";
import { homeHref } from "./home-href";

const trip = {
  // 2026-12-05 00:30 in Bangkok, still 12-04 in UTC.
  departureAt: "2026-12-04T17:30:00Z",
  origin: { id: "S1" },
  destination: { id: "S2" },
};

describe("homeHref", () => {
  it("carries the stations and the Bangkok departure date", () => {
    expect(homeHref(trip, "2026-12-03")).toBe("/?from=S1&to=S2&date=2026-12-05");
  });

  it("keeps a departure today", () => {
    expect(homeHref(trip, "2026-12-05")).toBe("/?from=S1&to=S2&date=2026-12-05");
  });

  it("leaves the date out once the departure day is past", () => {
    expect(homeHref(trip, "2026-12-06")).toBe("/?from=S1&to=S2");
  });

  it("is plain home without a trip", () => {
    expect(homeHref(undefined, "2026-12-03")).toBe("/");
  });

  it("adds the return day of a round trip", () => {
    const back = { departureAt: "2026-12-07T01:00:00Z" };
    expect(homeHref(trip, "2026-12-03", back)).toBe(
      "/?from=S1&to=S2&date=2026-12-05&return=2026-12-07",
    );
  });

  it("keeps a future return day when only the departure day is past", () => {
    const back = { departureAt: "2026-12-07T01:00:00Z" };
    expect(homeHref(trip, "2026-12-06", back)).toBe("/?from=S1&to=S2&return=2026-12-07");
  });

  it("stays a round trip when both days are past: the return is the day after today", () => {
    const back = { departureAt: "2026-12-07T01:00:00Z" };
    expect(homeHref(trip, "2026-12-08", back)).toBe("/?from=S1&to=S2&return=2026-12-09");
  });
});
