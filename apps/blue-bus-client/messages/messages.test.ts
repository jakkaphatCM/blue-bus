import { describe, expect, it } from "vitest";
import en from "./en.json";
import th from "./th.json";

const API_ERROR_CODES = [
  "VALIDATION_FAILED",
  "EMAIL_TAKEN",
  "INVALID_CREDENTIALS",
  "CURRENT_PASSWORD_INVALID",
  "PASSWORD_NOT_SET",
  "ACCOUNT_DISABLED",
  "GOOGLE_TOKEN_INVALID",
  "GOOGLE_NOT_ALLOWED_FOR_ROLE",
  "GOOGLE_ACCOUNT_CONFLICT",
  "REFRESH_TOKEN_INVALID",
  "RESET_TOKEN_INVALID",
  "UNAUTHORIZED",
  "FORBIDDEN",
  "BAD_REQUEST",
  "INTERNAL_SERVER_ERROR",
  "TRIP_NOT_FOUND",
  "TRIP_NOT_BOOKABLE",
  "SEATS_UNAVAILABLE",
  "HOLD_NOT_FOUND",
  "HOLD_EXPIRED",
  "BOOKING_NOT_FOUND",
  "PENDING_BOOKING_EXISTS",
  "BOOKING_NOT_PAYABLE",
  "PAYMENT_IN_PROGRESS",
  "INVALID_SIGNATURE",
  "TICKETS_NOT_AVAILABLE",
] as const;

const FIELD_ERROR_CODES = [
  "REQUIRED",
  "INVALID_EMAIL",
  "TOO_SHORT",
  "TOO_LONG",
  "INVALID_VALUE",
  "SAME_AS_ORIGIN",
  "STATION_NOT_FOUND",
  "DATE_IN_PAST",
  "SEAT_UNAVAILABLE",
  "SEAT_NOT_FOUND",
  "SEAT_COUNT_MISMATCH",
  "INVALID_RETURN_TRIP",
  "INVALID_NAME",
  "INVALID_PHONE",
  "CURRENT_PASSWORD_INVALID",
  "INVALID_ID_NUMBER",
  "SEATS_MISMATCH",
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

  it("ticket screen strings exist in both languages", () => {
    for (const key of [
      "ticket.title",
      "ticket.status.valid",
      "ticket.download",
      "ticket.qrLabel",
    ]) {
      expect(flatTh[key], `th ${key}`).toBeTruthy();
      expect(flatEn[key], `en ${key}`).toBeTruthy();
    }
    expect(flatEn["ticket.status.valid"]).toBe("Valid");
    expect(flatTh["ticket.status.valid"]).toBe("ใช้ได้");
  });

  it("length errors interpolate their limit", () => {
    expect(placeholders(flatTh["fieldErrors.TOO_SHORT"] ?? "")).toEqual(["min"]);
    expect(placeholders(flatTh["fieldErrors.TOO_LONG"] ?? "")).toEqual(["max"]);
  });
});
