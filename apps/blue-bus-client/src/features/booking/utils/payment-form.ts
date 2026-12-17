import { z } from "zod";
import type { FailureReason } from "@/types/booking";

export const FAILURE_REASONS = [
  "card_declined",
  "insufficient_funds",
  "bank_unavailable",
] as const satisfies readonly FailureReason[];

/** `POST /bookings/{id}/payments` body: a reason only goes with a failure. */
export interface CreatePaymentBody {
  outcome: "success" | "failure";
  failureReason?: FailureReason;
  duplicateCallback: boolean;
  lateCallback: boolean;
}

export function toCreatePaymentBody(values: {
  outcome: "success" | "failure";
  failureReason?: FailureReason | undefined;
  duplicateCallback: boolean;
  lateCallback: boolean;
}): CreatePaymentBody {
  const { outcome, failureReason, duplicateCallback, lateCallback } = values;
  return outcome === "failure" && failureReason !== undefined
    ? { outcome, failureReason, duplicateCallback, lateCallback }
    : { outcome, duplicateCallback, lateCallback };
}

// The reason select starts on its empty placeholder (""): no reason yet, so a
// failure without one gets REQUIRED rather than zod's invalid-option issue.
const noReasonIfEmpty = (v: FailureReason | "" | null | undefined) =>
  v === "" || v === null ? undefined : v;

// Issue messages are field error codes, translated as `fieldErrors.<code>`.
export const paymentFormSchema = z
  .object({
    outcome: z.enum(["success", "failure"]),
    failureReason: z.preprocess(noReasonIfEmpty, z.enum(FAILURE_REASONS).optional()),
    duplicateCallback: z.boolean(),
    lateCallback: z.boolean(),
  })
  .superRefine((v, ctx) => {
    if (v.outcome === "failure" && v.failureReason === undefined) {
      ctx.addIssue({ code: "custom", path: ["failureReason"], message: "REQUIRED" });
    }
  })
  .transform(toCreatePaymentBody);

/** What the form holds; the parsed output is a `CreatePaymentBody`. */
export type PaymentFormValues = z.input<typeof paymentFormSchema>;

/** `POST /orders/{id}/payments` body with the Omise gateway: the one-time card token only. */
export interface CardPaymentBody {
  cardToken: string;
}
