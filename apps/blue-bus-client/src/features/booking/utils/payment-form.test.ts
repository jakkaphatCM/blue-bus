import { describe, expect, it } from "vitest";
import { paymentFormSchema, toCreatePaymentBody } from "./payment-form";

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
