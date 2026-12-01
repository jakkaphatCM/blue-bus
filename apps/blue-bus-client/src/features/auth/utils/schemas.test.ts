import { describe, expect, it } from "vitest";
import { forgotSchema, loginSchema, registerSchema, resetSchema } from "./schemas";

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

const VALID_REGISTER = {
  name: "Somchai Jaidee",
  email: "somchai@example.com",
  password: "password-1",
};

describe("registerSchema", () => {
  it("register rejects a name of only spaces", () => {
    const result = registerSchema.safeParse({ ...VALID_REGISTER, name: "    " });
    expect(fieldCodes(result)).toEqual({ name: "REQUIRED" });
  });

  it("trims the name and rejects more than 100 characters", () => {
    expect(registerSchema.parse({ ...VALID_REGISTER, name: "  Somchai  " }).name).toBe("Somchai");
    const result = registerSchema.safeParse({ ...VALID_REGISTER, name: thai(101) });
    expect(fieldCodes(result)).toEqual({ name: "TOO_LONG" });
  });

  it("register accepts an 8-character Thai password", () => {
    const password = thai(8);
    expect(new TextEncoder().encode(password).length).toBe(24);
    expect(registerSchema.safeParse({ ...VALID_REGISTER, password }).success).toBe(true);
  });

  it("register rejects 7 characters", () => {
    const result = registerSchema.safeParse({ ...VALID_REGISTER, password: thai(7) });
    expect(fieldCodes(result)).toEqual({ password: "TOO_SHORT" });
  });

  it("register rejects 129 characters", () => {
    expect(registerSchema.safeParse({ ...VALID_REGISTER, password: thai(128) }).success).toBe(true);
    const result = registerSchema.safeParse({ ...VALID_REGISTER, password: thai(129) });
    expect(fieldCodes(result)).toEqual({ password: "TOO_LONG" });
  });

  it("counts an emoji as one character", () => {
    const result = registerSchema.safeParse({ ...VALID_REGISTER, password: "🚌🚌🚌🚌🚌🚌🚌🚌" });
    expect(result.success).toBe(true);
  });

  it("trims and lowercases the email", () => {
    const parsed = registerSchema.parse({ ...VALID_REGISTER, email: "  Somchai@Example.COM " });
    expect(parsed.email).toBe("somchai@example.com");
  });

  it("rejects an invalid email and reports a blank one as required", () => {
    expect(fieldCodes(registerSchema.safeParse({ ...VALID_REGISTER, email: "somchai@" }))).toEqual({
      email: "INVALID_EMAIL",
    });
    expect(fieldCodes(registerSchema.safeParse({ ...VALID_REGISTER, email: "   " }))).toEqual({
      email: "REQUIRED",
    });
  });

  it("reports an empty password as required", () => {
    const result = registerSchema.safeParse({ ...VALID_REGISTER, password: "" });
    expect(fieldCodes(result)).toEqual({ password: "REQUIRED" });
  });
});

describe("loginSchema", () => {
  it("login requires both fields", () => {
    const result = loginSchema.safeParse({ email: "", password: "" });
    expect(fieldCodes(result)).toEqual({ email: "REQUIRED", password: "REQUIRED" });
  });

  it("accepts any non-empty password so old passwords still sign in", () => {
    const result = loginSchema.safeParse({ email: "somchai@example.com", password: "short" });
    expect(result.success).toBe(true);
  });
});

describe("forgotSchema", () => {
  it("normalizes the email", () => {
    expect(forgotSchema.parse({ email: " Somchai@Example.com" })).toEqual({
      email: "somchai@example.com",
    });
  });
});

describe("resetSchema", () => {
  it("applies the register password rules", () => {
    expect(fieldCodes(resetSchema.safeParse({ password: thai(7) }))).toEqual({
      password: "TOO_SHORT",
    });
    expect(resetSchema.safeParse({ password: thai(8) }).success).toBe(true);
  });
});
