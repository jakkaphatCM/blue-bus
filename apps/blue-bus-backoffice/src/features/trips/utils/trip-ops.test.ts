import { describe, expect, it } from "vitest";
import type { CancelPreview, TripOpsView } from "../types";
import {
  bookingCutoffPassed,
  cancelLines,
  cancelSummary,
  deleteBlockedReason,
  departAvailableAt,
  holdDeadlineTime,
  lockedReason,
  nextTripBoundary,
  overdueMinutes,
  primaryStep,
  sourceChip,
  tripSource,
  undoStep,
} from "./trip-ops";

const view = (over: Partial<TripOpsView> = {}): TripOpsView =>
  ({
    status: "scheduled",
    departureAt: "2026-12-12T01:00:00Z", // 08:00 Bangkok
    allowedSteps: [],
    source: "schedule",
    locks: { route: false, bus: false, price: false, dateMove: false },
    ...over,
  }) as TripOpsView;

describe("primaryStep", () => {
  it("is the first allowed step that moves forward", () => {
    expect(primaryStep(view({ allowedSteps: ["departed"] }))).toBe("departed");
    expect(
      primaryStep(view({ status: "departed", allowedSteps: ["scheduled", "completed"] })),
    ).toBe("completed");
  });
  it("is null when nothing is allowed or only an undo is", () => {
    expect(primaryStep(view({ allowedSteps: [] }))).toBeNull();
    expect(primaryStep(view({ status: "departed", allowedSteps: ["scheduled"] }))).toBeNull();
  });
});

describe("undoStep", () => {
  it("is the allowed step that moves backward", () => {
    expect(undoStep(view({ status: "departed", allowedSteps: ["completed", "scheduled"] }))).toBe(
      "scheduled",
    );
    expect(undoStep(view({ status: "completed", allowedSteps: ["departed"] }))).toBe("departed");
  });
  it("is null when only forward steps are allowed", () => {
    expect(undoStep(view({ allowedSteps: ["departed"] }))).toBeNull();
  });
});

describe("departAvailableAt", () => {
  it("is five minutes before departure in Bangkok time", () => {
    expect(departAvailableAt(view())).toBe("07:55");
  });
  it("crosses the hour", () => {
    expect(departAvailableAt(view({ departureAt: "2026-12-12T03:03:00Z" }))).toBe("09:58");
  });
});

describe("sourceChip", () => {
  it("passes the source through", () => {
    expect(sourceChip(view({ source: "override" }))).toBe("override");
    expect(sourceChip(view({ source: "manual" }))).toBe("manual");
    expect(sourceChip(view())).toBe("schedule");
  });
});

describe("lockedReason", () => {
  it("is null for an unlocked field", () => {
    expect(lockedReason("route", view())).toBeNull();
  });
  it("is live when live business locks everything", () => {
    const locks = { route: true, bus: true, price: true, dateMove: true };
    expect(lockedReason("price", view({ locks }))).toBe("live");
    expect(lockedReason("dateMove", view({ locks }))).toBe("live");
  });
  it("is history when only the bus is locked by old bookings", () => {
    const v = view({ locks: { route: false, bus: true, price: false, dateMove: false } });
    expect(lockedReason("bus", v)).toBe("history");
    expect(lockedReason("route", v)).toBeNull();
  });
});

describe("holdDeadlineTime", () => {
  it("is the deadline plus five minutes, Bangkok HH:MM", () => {
    expect(holdDeadlineTime("2026-12-12T01:00:00Z")).toBe("08:05");
  });
});

describe("cancelSummary", () => {
  const preview: CancelPreview = {
    paid: 3,
    pending: 1,
    liveHolds: 2,
    pendingRequests: 1,
    roundTrips: 1,
    emails: 4,
    overdue: false,
  };
  it("carries the counts and flags what is touched", () => {
    expect(cancelSummary(preview)).toEqual({ ...preview, affected: true });
  });
  it("is not affected when nothing is booked or held", () => {
    const none = {
      ...preview,
      paid: 0,
      pending: 0,
      liveHolds: 0,
      pendingRequests: 0,
      roundTrips: 0,
      emails: 0,
    };
    expect(cancelSummary(none).affected).toBe(false);
  });
});

describe("tripSource", () => {
  it("reads a list item as the API's detail does: override wins, then the slot", () => {
    expect(tripSource({ scheduleId: "s1", scheduleOverride: true })).toBe("override");
    expect(tripSource({ scheduleId: null, scheduleOverride: true })).toBe("override");
    expect(tripSource({ scheduleId: "s1", scheduleOverride: false })).toBe("schedule");
    expect(tripSource({ scheduleId: null, scheduleOverride: false })).toBe("manual");
  });
});

describe("overdueMinutes", () => {
  const dep = "2026-12-12T01:00:00Z";
  it("counts whole minutes past departure", () => {
    expect(overdueMinutes(dep, Date.parse("2026-12-12T02:05:30Z"))).toBe(65);
  });
  it("is at least one minute, also at the departure instant", () => {
    expect(overdueMinutes(dep, Date.parse(dep))).toBe(1);
  });
});

describe("bookingCutoffPassed", () => {
  const dep = "2026-12-12T01:00:00Z";
  it("passes 15 minutes before departure (API BookingCutoff)", () => {
    expect(bookingCutoffPassed(dep, Date.parse("2026-12-12T00:44:59Z"))).toBe(false);
    expect(bookingCutoffPassed(dep, Date.parse("2026-12-12T00:45:00Z"))).toBe(true);
  });
});

describe("nextTripBoundary", () => {
  const dep = "2026-12-12T01:00:00Z"; // 08:00 Bangkok
  const at = (iso: string) => Date.parse(iso);
  const sched = { status: "scheduled" as const, departureAt: dep };

  it("is the booking cutoff first, then the depart window, then departure, each refetched", () => {
    expect(nextTripBoundary([sched], at("2026-12-12T00:00:00Z"))).toEqual({
      at: at("2026-12-12T00:45:00Z"),
      refetch: true,
    });
    expect(nextTripBoundary([sched], at("2026-12-12T00:45:00Z"))).toEqual({
      at: at("2026-12-12T00:55:00Z"),
      refetch: true,
    });
    expect(nextTripBoundary([sched], at("2026-12-12T00:57:00Z"))).toEqual({
      at: at(dep),
      refetch: true,
    });
  });

  it("then ticks the overdue duration without refetching: each minute, then each hour", () => {
    expect(nextTripBoundary([sched], at("2026-12-12T01:10:30Z"))).toEqual({
      at: at("2026-12-12T01:11:00Z"),
      refetch: false,
    });
    expect(nextTripBoundary([sched], at("2026-12-12T03:05:00Z"))).toEqual({
      at: at("2026-12-12T04:00:00Z"),
      refetch: false,
    });
  });

  it("is null for a trip that is no longer scheduled", () => {
    for (const status of ["departed", "completed", "cancelled"] as const) {
      expect(nextTripBoundary([{ status, departureAt: dep }], at("2026-12-12T00:00:00Z"))).toBe(
        null,
      );
    }
    expect(nextTripBoundary([], at("2026-12-12T00:00:00Z"))).toBeNull();
  });

  it("is the nearest boundary across several trips", () => {
    const later = { status: "scheduled" as const, departureAt: "2026-12-12T02:00:00Z" };
    expect(nextTripBoundary([later, sched], at("2026-12-12T00:50:00Z"))).toEqual({
      at: at("2026-12-12T00:55:00Z"),
      refetch: true,
    });
  });
});

describe("cancelLines", () => {
  const preview: CancelPreview = {
    paid: 2,
    pending: 0,
    liveHolds: 1,
    pendingRequests: 0,
    roundTrips: 0,
    emails: 3,
    overdue: false,
  };

  it("keeps only the non-zero counts, in display order", () => {
    expect(cancelLines(preview)).toEqual([
      { key: "paid", count: 2 },
      { key: "liveHolds", count: 1 },
      { key: "emails", count: 3 },
    ]);
  });
});

describe("deleteBlockedReason", () => {
  const conflict = (reason: unknown) => ({
    status: 409,
    code: "TRIP_NOT_DELETABLE",
    fields: [{ field: "TRIP_NOT_DELETABLE", code: "TRIP_NOT_DELETABLE", params: { reason } }],
  });

  it("reads the reason of a TRIP_NOT_DELETABLE conflict", () => {
    expect(deleteBlockedReason(conflict("has_bookings"))).toBe("has_bookings");
  });

  it("is null for an unknown reason or another error", () => {
    expect(deleteBlockedReason(conflict("nope"))).toBeNull();
    expect(deleteBlockedReason({ status: 404, code: "TRIP_NOT_FOUND", fields: [] })).toBeNull();
  });
});
