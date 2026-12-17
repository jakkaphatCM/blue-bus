import { describe, expect, it } from "vitest";
import {
  cardFormSchema,
  cardLimits,
  formatCardNumber,
  formatCvc,
  formatExpiry,
  makeCardFormSchema,
  paymentFormSchema,
  toCreatePaymentBody,
} from "./payment-form";

const base = { duplicateCallback: false, lateCallback: false };

describe("paymentFormSchema", () => {
  it("accepts a success", () => {
    expect(paymentFormSchema.safeParse({ outcome: "success", ...base }).success).toBe(true);
  });

  it("rejects a failure without a reason, on the failureReason field", () => {
    const r = paymentFormSchema.safeParse({ outcome: "failure", ...base });
    expect(r.success).toBe(false);
    expect(r.error?.issues[0]?.path).toEqual(["failureReason"]);
  });

  it.each([undefined, "", null])(
    "reports REQUIRED under the reason for a failure whose reason is %j",
    (failureReason) => {
      const r = paymentFormSchema.safeParse({ outcome: "failure", failureReason, ...base });
      expect(r.success).toBe(false);
      expect(r.error?.issues).toEqual([
        expect.objectContaining({ path: ["failureReason"], message: "REQUIRED" }),
      ]);
    },
  );

  it("accepts a success with the empty reason the select starts with", () => {
    const r = paymentFormSchema.safeParse({ outcome: "success", failureReason: "", ...base });
    expect(r.success && r.data).toEqual({ outcome: "success", ...base });
  });

  it("accepts a failure with a reason", () => {
    const r = paymentFormSchema.safeParse({
      outcome: "failure",
      failureReason: "card_declined",
      ...base,
    });
    expect(r.success).toBe(true);
  });

  it("strips a reason from a success", () => {
    const r = paymentFormSchema.safeParse({
      outcome: "success",
      failureReason: "card_declined",
      ...base,
    });
    expect(r.success && r.data).toEqual({ outcome: "success", ...base });
  });
});

describe("toCreatePaymentBody", () => {
  it("sends the reason only for a failure", () => {
    expect(
      toCreatePaymentBody({ outcome: "failure", failureReason: "bank_unavailable", ...base }),
    ).toEqual({ outcome: "failure", failureReason: "bank_unavailable", ...base });
    expect(
      toCreatePaymentBody({ outcome: "success", duplicateCallback: true, lateCallback: true }),
    ).toEqual({ outcome: "success", duplicateCallback: true, lateCallback: true });
  });
});

const card = { name: "Somchai Jaidee", number: "4242 4242 4242 4242", expiry: "12/30", cvc: "123" };

function issues(values: Record<string, string>) {
  const r = cardFormSchema.safeParse({ ...card, ...values });
  return r.success ? [] : r.error.issues.map((i) => ({ path: i.path, message: i.message }));
}

describe("cardFormSchema", () => {
  it("accepts a valid card and outputs what Omise.js takes", () => {
    const r = cardFormSchema.safeParse(card);
    expect(r.success && r.data).toEqual({
      name: "Somchai Jaidee",
      number: "4242424242424242",
      expirationMonth: 12,
      expirationYear: 2030,
      securityCode: "123",
    });
  });

  it("rejects a number that fails the Luhn check", () => {
    expect(issues({ number: "4242424242424241" })).toEqual([
      { path: ["number"], message: "INVALID_VALUE" },
    ]);
  });

  it.each(["424242424242", "42424242424242424242", "4242-4242-4242-4242"])(
    "rejects the number %j",
    (number) => {
      expect(issues({ number })).toEqual([{ path: ["number"], message: "INVALID_VALUE" }]);
    },
  );

  it("rejects an expiry in the past", () => {
    expect(issues({ expiry: "01/20" })).toEqual([{ path: ["expiry"], message: "CARD_EXPIRED" }]);
  });

  it.each(["13/30", "1/30", "12-30", "1230"])("rejects the expiry %j", (expiry) => {
    expect(issues({ expiry })).toEqual([{ path: ["expiry"], message: "INVALID_VALUE" }]);
  });

  it("judges the expiry by the Bangkok month", () => {
    // 2026-11-30T17:30Z is already 1 December 00:30 in Bangkok.
    const schema = makeCardFormSchema(() => new Date("2026-11-30T17:30:00Z"));
    const parse = (expiry: string) => schema.safeParse({ ...card, expiry }).success;
    expect(parse("11/26")).toBe(false);
    expect(parse("12/26")).toBe(true);
  });

  it.each(["12", "12345", "12a"])("rejects the CVC %j", (cvc) => {
    expect(issues({ cvc })).toEqual([{ path: ["cvc"], message: "INVALID_VALUE" }]);
  });

  it("takes 3 CVC digits for Visa and 4 for American Express", () => {
    expect(issues({ cvc: "1234" })).toEqual([{ path: ["cvc"], message: "INVALID_VALUE" }]);
    expect(issues({ number: "378282246310005", cvc: "1234" })).toEqual([]);
    expect(issues({ number: "378282246310005", cvc: "123" })).toEqual([
      { path: ["cvc"], message: "INVALID_VALUE" },
    ]);
  });

  it("rejects a Visa number longer than 16 digits", () => {
    expect(issues({ number: "4242424242424242424" })).toEqual([
      { path: ["number"], message: "INVALID_VALUE" },
    ]);
  });

  it("reports REQUIRED for every empty field", () => {
    expect(issues({ name: "  ", number: "", expiry: "", cvc: "" })).toEqual([
      { path: ["name"], message: "REQUIRED" },
      { path: ["number"], message: "REQUIRED" },
      { path: ["expiry"], message: "REQUIRED" },
      { path: ["cvc"], message: "REQUIRED" },
    ]);
  });
});

describe("card input formatting", () => {
  it("groups the number by four and stops at the brand's length", () => {
    expect(formatCardNumber("4242424242424242")).toBe("4242 4242 4242 4242");
    expect(formatCardNumber("42a42 4")).toBe("4242 4");
    expect(formatCardNumber("4242424242424242424")).toBe("4242 4242 4242 4242");
    expect(formatCardNumber("3782822463100059999")).toBe("3782 8224 6310 005");
    expect(formatCardNumber("6250947000000014999")).toBe("6250 9470 0000 0014 999");
  });

  it("stops the CVC at the brand's length", () => {
    expect(formatCvc("12345", "4242424242424242")).toBe("123");
    expect(formatCvc("12a345", "378282246310005")).toBe("1234");
  });

  it.each([
    ["4242", { digits: 16, cvc: 3 }],
    ["5555", { digits: 16, cvc: 3 }],
    ["3530", { digits: 16, cvc: 3 }],
    ["34", { digits: 15, cvc: 4 }],
    ["37", { digits: 15, cvc: 4 }],
    ["36", { digits: 14, cvc: 3 }],
    ["62", { digits: 19, cvc: 3 }],
    ["", { digits: 16, cvc: 3 }],
  ])("limits a number starting %j to %j", (prefix, limits) => {
    expect(cardLimits(prefix)).toEqual(limits);
  });

  it("puts the slash after the month", () => {
    expect(formatExpiry("1")).toBe("1");
    expect(formatExpiry("12")).toBe("12");
    expect(formatExpiry("123")).toBe("12/3");
    expect(formatExpiry("12/30")).toBe("12/30");
    expect(formatExpiry("123045")).toBe("12/30");
  });
});
