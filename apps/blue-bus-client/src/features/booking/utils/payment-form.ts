import { z } from "zod";
import type { FailureReason } from "@/types/booking";

export const FAILURE_REASONS = [
  "card_declined",
  "insufficient_funds",
  "bank_unavailable",
] as const satisfies readonly FailureReason[];

// Issue messages are field error codes, translated as `fieldErrors.<code>`.
export const paymentFormSchema = z
  .object({
    outcome: z.enum(["success", "failure"]),
    failureReason: z.enum(FAILURE_REASONS).optional(),
    duplicateCallback: z.boolean(),
    lateCallback: z.boolean(),
  })
  .superRefine((v, ctx) => {
    if (v.outcome === "failure" && v.failureReason === undefined) {
      ctx.addIssue({ code: "custom", path: ["failureReason"], message: "REQUIRED" });
    }
  })
  .transform(({ failureReason, ...rest }) =>
    rest.outcome === "failure" ? { ...rest, failureReason } : rest,
  );

export type PaymentFormValues = z.input<typeof paymentFormSchema>;

/** `POST /bookings/{id}/payments` body: a reason only goes with a failure. */
export interface CreatePaymentBody {
  outcome: "success" | "failure";
  failureReason?: FailureReason;
  duplicateCallback: boolean;
  lateCallback: boolean;
}

export function toCreatePaymentBody(values: PaymentFormValues): CreatePaymentBody {
  const { outcome, failureReason, duplicateCallback, lateCallback } = values;
  return outcome === "failure" && failureReason !== undefined
    ? { outcome, failureReason, duplicateCallback, lateCallback }
    : { outcome, duplicateCallback, lateCallback };
}
