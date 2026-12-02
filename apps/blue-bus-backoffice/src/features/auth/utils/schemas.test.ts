import { describe, expect, it } from "vitest";
import { forgotSchema, loginSchema, resetSchema } from "./schemas";

// Every Thai code point is 3 bytes in UTF-8; `thai(n)` is exactly n characters.
const THAI_TEXT = "รหัสผ่านไทย";
// eslint-disable-next-line @typescript-eslint/no-misused-spread -- code points on purpose (Go runes)
const thai = (n: number) => [...THAI_TEXT.repeat(20)].slice(0, n).join("");

function fieldCodes(result: {
  success: boolean;
  error?: { issues: { path: PropertyKey[]; message: string }[] };
}) {
  return Object.fromEntries(
    (result.error?.issues ?? []).map((issue) => [String(issue.path[0]), issue.message]),
  );
}

describe("loginSchema", () => {
  it("requires both fields", () => {
    const result = loginSchema.safeParse({ email: "", password: "" });
    expect(fieldCodes(result)).toEqual({ email: "REQUIRED", password: "REQUIRED" });
  });

  it("reports an email of only spaces as required", () => {
    const result = loginSchema.safeParse({ email: "   ", password: "password-1" });
    expect(fieldCodes(result)).toEqual({ email: "REQUIRED" });
  });

  it("rejects a malformed email", () => {
    const result = loginSchema.safeParse({ email: "staff@", password: "password-1" });
    expect(fieldCodes(result)).toEqual({ email: "INVALID_EMAIL" });
  });

  it("trims and lowercases the email", () => {
    const parsed = loginSchema.parse({ email: "  Staff@BlueBus.Local ", password: "x" });
    expect(parsed.email).toBe("staff@bluebus.local");
  });

  it("accepts any non-empty password so old passwords still sign in", () => {
    const result = loginSchema.safeParse({ email: "staff@bluebus.local", password: "short" });
    expect(result.success).toBe(true);
  });
});

describe("forgotSchema", () => {
  it("normalizes the email", () => {
    expect(forgotSchema.parse({ email: " Admin@BlueBus.Local" })).toEqual({
      email: "admin@bluebus.local",
    });
  });

  it("requires an email", () => {
    expect(fieldCodes(forgotSchema.safeParse({ email: "" }))).toEqual({ email: "REQUIRED" });
  });
});

describe("resetSchema", () => {
  it("reports an empty password as required", () => {
    expect(fieldCodes(resetSchema.safeParse({ password: "" }))).toEqual({ password: "REQUIRED" });
  });

  it("accepts an 8-character Thai password and rejects 7 characters", () => {
    const password = thai(8);
    expect(new TextEncoder().encode(password).length).toBe(24);
    expect(resetSchema.safeParse({ password }).success).toBe(true);
    expect(fieldCodes(resetSchema.safeParse({ password: thai(7) }))).toEqual({
      password: "TOO_SHORT",
    });
  });

  it("accepts 128 characters and rejects 129", () => {
    expect(resetSchema.safeParse({ password: thai(128) }).success).toBe(true);
    expect(fieldCodes(resetSchema.safeParse({ password: thai(129) }))).toEqual({
      password: "TOO_LONG",
    });
  });

  it("counts an emoji as one character", () => {
    expect(resetSchema.safeParse({ password: "🚌🚌🚌🚌🚌🚌🚌🚌" }).success).toBe(true);
  });
});
