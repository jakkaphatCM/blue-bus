import { createTranslator } from "next-intl";
import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { API_ERROR_CODES, FIELD_ERROR_CODES } from "@/features/auth/server";
import { BACKOFFICE_IGNORED_ERRORS, BACKOFFICE_IGNORED_FIELDS } from "./api-codes";
import en from "./en.json";
import th from "./th.json";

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

const api = JSON.parse(
  readFileSync(new URL("../../blue-bus-api/docs/error-codes.json", import.meta.url), "utf8"),
) as { errors: string[]; fields: string[] };

function needed(codes: string[], ignored: readonly string[]): string[] {
  return codes.filter((c) => !ignored.includes(c));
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

  it("every API error code the backoffice can receive has a translation", () => {
    for (const code of needed(api.errors, BACKOFFICE_IGNORED_ERRORS)) {
      expect(flatTh[`errors.${code}`], `th errors.${code}`).toBeTruthy();
      expect(flatEn[`errors.${code}`], `en errors.${code}`).toBeTruthy();
    }
  });

  it("every API field error code the backoffice can receive has a translation", () => {
    for (const code of needed(api.fields, BACKOFFICE_IGNORED_FIELDS)) {
      expect(flatTh[`fieldErrors.${code}`], `th fieldErrors.${code}`).toBeTruthy();
      expect(flatEn[`fieldErrors.${code}`], `en fieldErrors.${code}`).toBeTruthy();
    }
  });

  it("the runtime allow-lists are exactly the API codes minus the ignored ones", () => {
    expect([...API_ERROR_CODES].sort()).toEqual(
      needed(api.errors, BACKOFFICE_IGNORED_ERRORS).sort(),
    );
    expect([...FIELD_ERROR_CODES].sort()).toEqual(
      needed(api.fields, BACKOFFICE_IGNORED_FIELDS).sort(),
    );
  });

  it("ignored codes exist in the API list", () => {
    expect(BACKOFFICE_IGNORED_ERRORS.filter((c) => !api.errors.includes(c))).toEqual([]);
    expect(BACKOFFICE_IGNORED_FIELDS.filter((c) => !api.fields.includes(c))).toEqual([]);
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

  it("the English bus sentences pluralize their counts and read as sentences", () => {
    const t = createTranslator({ locale: "en", messages: en });
    expect(t("buses.preview.label", { layout: "2-1", rows: 1 })).toBe("Seat layout 2-1 · 1 row");
    expect(t("buses.info.layoutLocked", { count: 1 })).toContain("already has 1 trip.");
    expect(t("buses.info.layoutLocked", { count: 65 })).toContain("already has 65 trips.");
    expect(
      t("buses.statusCard.cannotDelete", {
        reason: t("buses.blockReason.has_trips", { count: 65 }),
      }),
    ).toBe("Cannot delete. This bus already has 65 trips.");
  });
});
