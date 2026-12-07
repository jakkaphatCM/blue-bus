import { describe, expect, it } from "vitest";
import { checkInWindow, filterManifest, normalizeQuery, remaining } from "./manifest";
import { manifest, manifestRow, manifestRows, trip } from "./test-check-in";

describe("normalizeQuery", () => {
  it("trims and lowercases", () => {
    expect(normalizeQuery("  K7m2QX ")).toBe("k7m2qx");
  });
});

describe("filterManifest", () => {
  const rows = [
    ...manifestRows(),
    manifestRow({ ticketId: "01X", passengerName: "ภูมิ", seatNo: "3C", bookingReference: "K7M2QX" }),
  ];

  it("returns everything for a blank query", () => {
    expect(filterManifest(rows, " ")).toEqual(rows);
  });

  it("matches a seat case-insensitively", () => {
    expect(filterManifest(rows, "1c").map((r) => r.seatNo)).toEqual(["1C"]);
  });

  it("matches a seat by prefix", () => {
    expect(filterManifest(rows, "1").map((r) => r.seatNo)).toEqual(["1A", "1B", "1C", "10A"]);
  });

  it("matches a booking reference anywhere, case-insensitively", () => {
    expect(filterManifest(rows, "k7m2qx").map((r) => r.seatNo)).toEqual(["1A", "1B", "3C"]);
  });

  it("matches a Thai name by substring", () => {
    expect(filterManifest(rows, "สมชาย").map((r) => r.seatNo)).toEqual(["1A"]);
  });

  it("matches an English name regardless of case", () => {
    expect(filterManifest(rows, "john").map((r) => r.seatNo)).toEqual(["1C"]);
  });
});

describe("checkInWindow", () => {
  const opensAt = "2026-12-07T23:00:00Z";

  it("is notYet one second before the window opens", () => {
    expect(checkInWindow({ trip, opensAt, serverTime: "2026-12-07T22:59:59Z" })).toBe("notYet");
  });

  it("is open at the instant it opens", () => {
    expect(checkInWindow({ trip, opensAt, serverTime: opensAt })).toBe("open");
  });

  it("is closed once the bus has departed or arrived", () => {
    for (const status of ["departed", "completed"] as const) {
      expect(checkInWindow({ trip: { ...trip, status }, opensAt, serverTime: opensAt })).toBe(
        "closed",
      );
    }
  });

  it("is cancelled for a cancelled trip, even before it opens", () => {
    expect(
      checkInWindow({
        trip: { ...trip, status: "cancelled" },
        opensAt,
        serverTime: "2026-12-07T00:00:00Z",
      }),
    ).toBe("cancelled");
  });
});

describe("remaining", () => {
  it("is total minus checked in", () => {
    expect(remaining(manifest({ checkedIn: 12, total: 18 }))).toBe(6);
  });
});
