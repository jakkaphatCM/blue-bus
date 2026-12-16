import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { errorMessageKey, fieldErrorMessageKey } from "../src/lib/error-messages";
import { CLIENT_IGNORED_ERRORS, CLIENT_IGNORED_FIELDS } from "./api-codes";
import en from "./en.json";
import th from "./th.json";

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

  it("every API error code the client can receive has a translation", () => {
    for (const code of needed(api.errors, CLIENT_IGNORED_ERRORS)) {
      expect(flatTh[`errors.${code}`], `th errors.${code}`).toBeTruthy();
      expect(flatEn[`errors.${code}`], `en errors.${code}`).toBeTruthy();
    }
  });

  it("every API field error code the client can receive has a translation", () => {
    for (const code of needed(api.fields, CLIENT_IGNORED_FIELDS)) {
      expect(flatTh[`fieldErrors.${code}`], `th fieldErrors.${code}`).toBeTruthy();
      expect(flatEn[`fieldErrors.${code}`], `en fieldErrors.${code}`).toBeTruthy();
    }
  });

  it("the runtime allow-lists map every translated code to its own message", () => {
    for (const code of needed(api.errors, CLIENT_IGNORED_ERRORS)) {
      expect(errorMessageKey(code), code).toBe(`errors.${code}`);
    }
    for (const code of needed(api.fields, CLIENT_IGNORED_FIELDS)) {
      expect(fieldErrorMessageKey(code), code).toBe(`fieldErrors.${code}`);
    }
  });

  it("ignored codes exist in the API list", () => {
    expect(CLIENT_IGNORED_ERRORS.filter((c) => !api.errors.includes(c))).toEqual([]);
    expect(CLIENT_IGNORED_FIELDS.filter((c) => !api.fields.includes(c))).toEqual([]);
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
