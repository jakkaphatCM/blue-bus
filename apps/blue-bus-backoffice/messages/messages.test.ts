import { describe, expect, it } from "vitest";
import { API_ERROR_CODES } from "@/features/auth/server";
import en from "./en.json";
import th from "./th.json";

const FIELD_ERROR_CODES = [
  "REQUIRED",
  "INVALID_EMAIL",
  "TOO_SHORT",
  "TOO_LONG",
  "INVALID_VALUE",
  "DATE_IN_PAST",
  "SCHEDULE_BUS_CONFLICT",
  "NAME_TAKEN",
  "ROUTE_EXISTS",
  "STATION_INACTIVE",
  "SAME_AS_ORIGIN",
  "PLATE_TAKEN",
] as const;

const CATALOGUE_BLOCK_REASONS = [
  "has_active_routes",
  "has_routes",
  "home_station",
  "has_active_schedules",
  "has_upcoming_trips",
  "has_trips",
  "has_schedules",
  "unknown",
] as const;

const BUS_BLOCK_REASONS = ["has_trips", "has_schedules", "unknown"] as const;

const NAV_SUBJECTS = [
  "Bus",
  "Route",
  "Station",
  "Schedule",
  "Trip",
  "Booking",
  "CancellationRequest",
  "Staff",
  "Manifest",
  "CheckIn",
] as const;

type Messages = Record<string, unknown>;

function flatten(messages: Messages, prefix = ""): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [key, value] of Object.entries(messages)) {
    const path = prefix ? `${prefix}.${key}` : key;
    if (typeof value === "string") {
      out[path] = value;
    } else {
      Object.assign(out, flatten(value as Messages, path));
    }
  }
  return out;
}

function placeholders(message: string): string[] {
  return [...message.matchAll(/\{(\w+)/g)].map((m) => m[1] ?? "").sort();
}

const flatTh = flatten(th);
const flatEn = flatten(en);

describe("message catalogs", () => {
  it("th and en define exactly the same keys", () => {
    expect(Object.keys(flatTh).sort()).toEqual(Object.keys(flatEn).sort());
  });

  it("th and en use the same placeholders in every message", () => {
    for (const [key, message] of Object.entries(flatTh)) {
      expect(placeholders(message), key).toEqual(placeholders(flatEn[key] ?? ""));
    }
  });

  it("every API error code has a translation", () => {
    for (const code of API_ERROR_CODES) {
      expect(flatTh[`errors.${code}`], `th errors.${code}`).toBeTruthy();
      expect(flatEn[`errors.${code}`], `en errors.${code}`).toBeTruthy();
    }
  });

  it("every API field error code has a translation", () => {
    for (const code of FIELD_ERROR_CODES) {
      expect(flatTh[`fieldErrors.${code}`], `th fieldErrors.${code}`).toBeTruthy();
      expect(flatEn[`fieldErrors.${code}`], `en fieldErrors.${code}`).toBeTruthy();
    }
  });

  it("every catalogue refusal reason has a sentence", () => {
    for (const reason of CATALOGUE_BLOCK_REASONS) {
      expect(flatTh[`catalogue.blockReason.${reason}`], `th ${reason}`).toBeTruthy();
      expect(flatEn[`catalogue.blockReason.${reason}`], `en ${reason}`).toBeTruthy();
    }
  });

  it("every bus refusal reason has a sentence", () => {
    for (const reason of BUS_BLOCK_REASONS) {
      expect(flatTh[`buses.blockReason.${reason}`], `th ${reason}`).toBeTruthy();
      expect(flatEn[`buses.blockReason.${reason}`], `en ${reason}`).toBeTruthy();
    }
  });

  it("has a nav label for every module subject and the home entry", () => {
    for (const key of ["home", ...NAV_SUBJECTS]) {
      expect(flatTh[`nav.${key}`], `th nav.${key}`).toBeTruthy();
      expect(flatEn[`nav.${key}`], `en nav.${key}`).toBeTruthy();
    }
  });

  it("length errors interpolate their limit", () => {
    expect(placeholders(flatTh["fieldErrors.TOO_SHORT"] ?? "")).toEqual(["min"]);
    expect(placeholders(flatTh["fieldErrors.TOO_LONG"] ?? "")).toEqual(["max"]);
  });

  it("edit-dialog counts say seats, not bookings (the count is seats)", () => {
    for (const [flat, seat, booking] of [
      [flatTh, "ที่นั่ง", "รายการ"],
      [flatEn, "seats", "bookings"],
    ] as const) {
      for (const key of ["liveNote", "timeChange"]) {
        const text = flat[`trips.page.edit.${key}`] ?? "";
        expect(text, key).toContain(seat);
        expect(text, key).not.toContain(booking);
      }
    }
  });

  it("the undo copy matches between the trip page and the staff home", () => {
    expect(flatEn["trips.page.status.undo.scheduled"]).toBe(flatEn["staffTrips.undo.scheduled"]);
    expect(flatTh["trips.page.status.undo.scheduled"]).toBe(flatTh["staffTrips.undo.scheduled"]);
  });
});
