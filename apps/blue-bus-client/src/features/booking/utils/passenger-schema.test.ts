import { describe, expect, it } from "vitest";
import { checkoutSchema, normalizeIdNumber, validThaiNationalId } from "./passenger-schema";

const contact = { phone: "0812345678", email: "somchai@example.com" };

function parse(fullName: string, idType: "national_id" | "passport", idNumber: string) {
  return checkoutSchema.safeParse({ passengers: [{ fullName, idType, idNumber }], contact });
}

function codes(result: ReturnType<typeof parse>): string[] {
  return result.success ? [] : result.error.issues.map((i) => `${i.path.join(".")}:${i.message}`);
}

describe("checkoutSchema", () => {
  it("normalizes a Thai name with tone marks and doubled spaces", () => {
    const r = parse("  ณัฐพงศ์   ศรีสุข ", "national_id", "1103701234521");
    expect(r.success && r.data.passengers[0]?.fullName).toBe("ณัฐพงศ์ ศรีสุข");
    expect(parse("เกื้อกูล", "passport", "AA1234567").success).toBe(true);
  });

  it("rejects digits in a name", () => {
    expect(codes(parse("Somchai 2", "passport", "AA1234567"))).toEqual([
      "passengers.0.fullName:INVALID_NAME",
    ]);
    expect(parse("สมชาย ๒", "passport", "AA1234567").success).toBe(false);
  });

  it("accepts a national ID typed with separators, stored as digits", () => {
    const r = parse("Somchai", "national_id", "1-1037-01234-52-1");
    expect(r.success && r.data.passengers[0]?.idNumber).toBe("1103701234521");
  });

  it("rejects a national ID with a wrong check digit", () => {
    expect(codes(parse("Somchai", "national_id", "1-1037-01234-52-9"))).toEqual([
      "passengers.0.idNumber:INVALID_ID_NUMBER",
    ]);
  });

  it("uppercases a passport and removes spaces", () => {
    const r = parse("Somchai", "passport", "aa 1234567");
    expect(r.success && r.data.passengers[0]?.idNumber).toBe("AA1234567");
  });

  it("rejects a short phone", () => {
    const r = checkoutSchema.safeParse({
      passengers: [{ fullName: "Somchai", idType: "passport", idNumber: "AA1234567" }],
      contact: { ...contact, phone: "81234" },
    });
    expect(!r.success && r.error.issues.map((i) => i.message)).toEqual(["INVALID_PHONE"]);
  });

  it("normalizes the phone", () => {
    const r = checkoutSchema.safeParse({
      passengers: [{ fullName: "Somchai", idType: "passport", idNumber: "AA1234567" }],
      contact: { ...contact, phone: "081-234 5678" },
    });
    expect(r.success && r.data.contact.phone).toBe("0812345678");
  });

  it("requires the email", () => {
    const r = checkoutSchema.safeParse({
      passengers: [{ fullName: "Somchai", idType: "passport", idNumber: "AA1234567" }],
      contact: { ...contact, email: " " },
    });
    expect(!r.success && r.error.issues.map((i) => i.message)).toEqual(["REQUIRED"]);
  });
});

describe("validThaiNationalId", () => {
  it("checks the check digit", () => {
    expect(validThaiNationalId("1103701234521")).toBe(true);
    expect(validThaiNationalId("1103701234529")).toBe(false);
    expect(validThaiNationalId("110370123452")).toBe(false);
  });
});

describe("normalizeIdNumber", () => {
  it("strips separators for a national ID and uppercases a passport", () => {
    expect(normalizeIdNumber("national_id", "1 1037-01234 52 1")).toBe("1103701234521");
    expect(normalizeIdNumber("passport", " aa 12-34567")).toBe("AA12-34567");
  });
});
