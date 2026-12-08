import { describe, expect, it } from "vitest";
import { legsInOrder } from "./legs-in-order";

// Mirrors apps/blue-bus-api/internal/usecase/trip_ops_rules.go LegsInOrder.
const out = { departureAt: "2026-12-11T21:00:00+07:00", arrivalAt: "2026-12-12T06:30:00+07:00" };

describe("legsInOrder", () => {
  it("accepts a return leaving exactly when the outbound arrives", () => {
    expect(legsInOrder(out, { departureAt: "2026-12-12T06:30:00+07:00" })).toBe(true);
  });
  it("rejects a return one minute before the outbound arrives", () => {
    expect(legsInOrder(out, { departureAt: "2026-12-12T06:29:00+07:00" })).toBe(false);
  });
  it("rejects a return at the outbound departure", () => {
    expect(legsInOrder(out, { departureAt: out.departureAt })).toBe(false);
  });
  it("rejects a return before the outbound departure", () => {
    expect(legsInOrder(out, { departureAt: "2026-12-11T10:00:00+07:00" })).toBe(false);
  });
});
