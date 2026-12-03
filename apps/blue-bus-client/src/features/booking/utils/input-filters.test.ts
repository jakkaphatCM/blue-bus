import { describe, expect, it } from "vitest";
import { filterIdNumber, filterNationalId, filterPassport, filterPhone } from "./input-filters";

describe("filterNationalId", () => {
  it("keeps a typed value with separators", () => {
    expect(filterNationalId("1-1037-01234-52-1")).toBe("1-1037-01234-52-1");
  });
  it("keeps the first 13 digits of a long paste", () => {
    expect(filterNationalId("1234567890123456789012345")).toBe("1234567890123");
  });
  it("drops letters and other symbols", () => {
    expect(filterNationalId("1a2.3,4/5")).toBe("12345");
  });
  it("stops at 13 digits but keeps earlier separators", () => {
    expect(filterNationalId("1 1037 01234 52 1 99")).toBe("1 1037 01234 52 1");
  });
  it("drops separators typed past the 13th digit", () => {
    expect(filterNationalId("1234535351231231231231 3abc")).toBe("1234535351231");
    expect(filterNationalId("1234567890123   ---")).toBe("1234567890123");
  });
  it("leaves an empty or short value alone", () => {
    expect(filterNationalId("")).toBe("");
    expect(filterNationalId("12")).toBe("12");
  });
});

describe("filterPassport", () => {
  it("keeps case and spaces", () => {
    expect(filterPassport("ab 123456")).toBe("ab 123456");
  });
  it("stops at 9 alphanumerics", () => {
    expect(filterPassport("AB1234567890")).toBe("AB1234567");
  });
  it("drops spaces typed past the 9th character", () => {
    expect(filterPassport("AB1234567   ")).toBe("AB1234567");
  });
  it("drops dashes, symbols and non-Latin letters", () => {
    expect(filterPassport("A-B_1ก2")).toBe("AB12");
  });
});

describe("filterPhone", () => {
  it("keeps separators", () => {
    expect(filterPhone("081-234 5678")).toBe("081-234 5678");
  });
  it("stops at 10 digits", () => {
    expect(filterPhone("0812345678901234567890")).toBe("0812345678");
  });
  it("drops separators typed past the 10th digit", () => {
    expect(filterPhone("0812345678 - -  ")).toBe("0812345678");
  });
  it("drops a plus sign and letters", () => {
    expect(filterPhone("+66 8x1")).toBe("66 81");
  });
});

describe("filterIdNumber", () => {
  it("applies the filter of the given type", () => {
    expect(filterIdNumber("national_id", "AB 12-3")).toBe(" 12-3");
    expect(filterIdNumber("passport", "12-3 AB")).toBe("123 AB");
  });
});
