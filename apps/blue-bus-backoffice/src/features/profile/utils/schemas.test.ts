import { describe, expect, it } from "vitest";
import { passwordSchema, profileSchema } from "./schemas";

const base = { name: "Somchai", phone: "", language: "th" as const };

function messages(result: { success: boolean; error?: { issues: { message: string }[] } }) {
  return result.error?.issues.map((i) => i.message) ?? [];
}

describe("profileSchema", () => {
  it("accepts an empty phone and a phone with spaces and dashes", () => {
    expect(profileSchema.safeParse(base).success).toBe(true);
    expect(profileSchema.safeParse({ ...base, phone: "081-234 5678" }).success).toBe(true);
    expect(profileSchema.safeParse({ ...base, phone: "02-123-4567" }).success).toBe(true);
  });

  it("rejects a malformed phone with INVALID_PHONE", () => {
    for (const phone of ["12345", "0812345", "08123456789", "+66812345678", "08x1234567"]) {
      expect(messages(profileSchema.safeParse({ ...base, phone }))).toEqual(["INVALID_PHONE"]);
    }
  });

  it("trims the name and rejects blank or over-long names", () => {
    expect(profileSchema.parse({ ...base, name: "  Somchai  " }).name).toBe("Somchai");
    expect(messages(profileSchema.safeParse({ ...base, name: "   " }))).toEqual(["REQUIRED"]);
    expect(messages(profileSchema.safeParse({ ...base, name: "ก".repeat(100) }))).toEqual([]);
    expect(messages(profileSchema.safeParse({ ...base, name: "ก".repeat(101) }))).toEqual([
      "TOO_LONG",
    ]);
  });

  it("accepts only th and en", () => {
    expect(profileSchema.safeParse({ ...base, language: "en" }).success).toBe(true);
    expect(profileSchema.safeParse({ ...base, language: "fr" }).success).toBe(false);
  });
});

describe("passwordSchema", () => {
  it("requires the current password", () => {
    const r = passwordSchema.safeParse({ currentPassword: "", newPassword: "password-1" });
    expect(messages(r)).toEqual(["REQUIRED"]);
  });

  it("checks the new password length in code points", () => {
    const ok = { currentPassword: "x" };
    expect(passwordSchema.safeParse({ ...ok, newPassword: "ก".repeat(8) }).success).toBe(true);
    expect(messages(passwordSchema.safeParse({ ...ok, newPassword: "1234567" }))).toEqual([
      "TOO_SHORT",
    ]);
    expect(messages(passwordSchema.safeParse({ ...ok, newPassword: "a".repeat(129) }))).toEqual([
      "TOO_LONG",
    ]);
  });
});
