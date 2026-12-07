import { describe, expect, it } from "vitest";
import type { CancelPreview, TripOpsView } from "../types";
import {
  cancelSummary,
  departAvailableAt,
  holdDeadlineTime,
  lockedReason,
  primaryStep,
  sourceChip,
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
