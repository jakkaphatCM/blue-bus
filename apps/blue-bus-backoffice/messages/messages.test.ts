import { describe, expect, it } from "vitest";
import en from "./en.json";
import th from "./th.json";

const API_ERROR_CODES = [
  "VALIDATION_FAILED",
  "INVALID_CREDENTIALS",
  "ACCOUNT_DISABLED",
  "REFRESH_TOKEN_INVALID",
  "RESET_TOKEN_INVALID",
  "UNAUTHORIZED",
  "FORBIDDEN",
  "BAD_REQUEST",
  "INTERNAL_SERVER_ERROR",
  "CANCELLATION_NOT_ALLOWED",
  "CANCELLATION_REQUEST_NOT_PENDING",
  "CANCELLATION_REQUEST_NOT_FOUND",
  "STAFF_NOT_FOUND",
  "STAFF_INACTIVE",
  "STATION_NOT_FOUND",
  "STATION_NOT_ASSIGNABLE",
  "TRIP_NOT_FOUND",
  "TRIP_NOT_ASSIGNABLE",
] as const;

const FIELD_ERROR_CODES = [
  "REQUIRED",
  "INVALID_EMAIL",
  "TOO_SHORT",
  "TOO_LONG",
  "INVALID_VALUE",
] as const;

const NAV_SUBJECTS = [
  "Bus",
  "Route",
  "Station",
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
});
