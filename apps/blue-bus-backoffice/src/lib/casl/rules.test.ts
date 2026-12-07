import { describe, expect, it } from "vitest";
import { createAbilityFor, createEmptyAbility } from "./ability";

describe("casl rules", () => {
  it("admin can read the admin area and cannot read the staff area", () => {
    const ability = createAbilityFor({ role: "admin" });
    expect(ability.can("read", "AdminArea")).toBe(true);
    expect(ability.can("manage", "Bus")).toBe(true);
    expect(ability.can("read", "StaffArea")).toBe(false);
  });

  it("staff can read the staff area and cannot read the admin area", () => {
    const ability = createAbilityFor({ role: "staff" });
    expect(ability.can("read", "StaffArea")).toBe(true);
    expect(ability.can("manage", "CheckIn")).toBe(true);
    expect(ability.can("read", "AdminArea")).toBe(false);
  });

  it("staff cannot manage buses", () => {
    const ability = createAbilityFor({ role: "staff" });
    expect(ability.can("manage", "Bus")).toBe(false);
    expect(ability.can("read", "Bus")).toBe(false);
  });

  it("only admin can manage cancellation requests", () => {
    expect(createAbilityFor({ role: "admin" }).can("manage", "CancellationRequest")).toBe(true);
    expect(createAbilityFor({ role: "staff" }).can("manage", "CancellationRequest")).toBe(false);
    expect(createAbilityFor({ role: "staff" }).can("read", "CancellationRequest")).toBe(false);
  });

  it("the empty ability can do nothing", () => {
    const ability = createEmptyAbility();
    expect(ability.can("read", "AdminArea")).toBe(false);
    expect(ability.can("read", "StaffArea")).toBe(false);
    expect(ability.can("manage", "all")).toBe(false);
  });
});

describe("schedule rules", () => {
  it("only admin manages the timetable and trips", () => {
    expect(createAbilityFor({ role: "admin" }).can("manage", "Schedule")).toBe(true);
    expect(createAbilityFor({ role: "admin" }).can("manage", "Trip")).toBe(true);
    expect(createAbilityFor({ role: "staff" }).can("read", "Schedule")).toBe(false);
    expect(createAbilityFor({ role: "staff" }).can("manage", "Trip")).toBe(false);
    expect(createAbilityFor({ role: "staff" }).can("read", "Trip")).toBe(true);
  });
});

describe("trip status rules", () => {
  it("staff and admin may move a trip's status, the empty ability may not", () => {
    expect(createAbilityFor({ role: "staff" }).can("update", "TripStatus")).toBe(true);
    expect(createAbilityFor({ role: "admin" }).can("update", "TripStatus")).toBe(true);
    expect(createEmptyAbility().can("update", "TripStatus")).toBe(false);
  });

  it("staff still cannot edit a trip itself", () => {
    expect(createAbilityFor({ role: "staff" }).can("update", "Trip")).toBe(false);
  });
});
