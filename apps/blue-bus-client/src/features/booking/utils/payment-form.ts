import { z } from "zod";
import { bangkokDateKey } from "@/lib/bangkok-time";
import type { FailureReason } from "@/types/booking";
import type { CardInput } from "./omise";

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

const CARD_DIGITS_MIN = 13;

/** How many digits a card number and its CVC have, judged by the number's prefix. */
export interface CardLimits {
  digits: number;
  cvc: number;
}

/**
 * The card's length limits by brand prefix: American Express (34, 37) 15
 * digits with a 4-digit CVC, Diners (36) 14, UnionPay (62) up to 19, and
 * every other card (Visa, Mastercard, JCB, an unknown prefix) 16 with 3.
 */
export function cardLimits(number: string): CardLimits {
  const n = number.replace(/\D/gu, "");
  if (/^3[47]/u.test(n)) return { digits: 15, cvc: 4 };
  if (n.startsWith("36")) return { digits: 14, cvc: 3 };
  if (n.startsWith("62")) return { digits: 19, cvc: 3 };
  return { digits: 16, cvc: 3 };
}

function digits(raw: string, max: number): string {
  return raw.replace(/\D/gu, "").slice(0, max);
}

/** The card number as typed: digits only, at most the brand's length, in groups of four. */
export function formatCardNumber(raw: string): string {
  return digits(raw, cardLimits(raw).digits).replace(/(\d{4})(?=\d)/gu, "$1 ");
}

/** The expiry as typed: `MM/YY`, the slash added once a third digit comes. */
export function formatExpiry(raw: string): string {
  const d = digits(raw, 4);
  return d.length > 2 ? `${d.slice(0, 2)}/${d.slice(2)}` : d;
}

/** The CVC as typed: at most the length the card number's brand uses. */
export function formatCvc(raw: string, number: string): string {
  return digits(raw, cardLimits(number).cvc);
}

function luhn(number: string): boolean {
  let sum = 0;
  for (let i = 0; i < number.length; i++) {
    let d = Number(number[number.length - 1 - i]);
    if (i % 2 === 1) {
      d *= 2;
      if (d > 9) d -= 9;
    }
    sum += d;
  }
  return sum % 10 === 0;
}

const EXPIRY = /^(\d{2})\/(\d{2})$/u;

/**
 * The card form (Omise gateway). `now` decides "not in the past" by the
 * Asia/Bangkok month: a card is good through the last day of its month.
 * Issue messages are field error codes, translated as `fieldErrors.<code>`.
 */
export function makeCardFormSchema(now: () => Date) {
  return z
    .object({
      name: z.string(),
      number: z.string(),
      expiry: z.string(),
      cvc: z.string(),
    })
    .superRefine((v, ctx) => {
      const issue = (path: string, message: string) => {
        ctx.addIssue({ code: "custom", path: [path], message });
      };
      if (v.name.trim() === "") issue("name", "REQUIRED");

      const number = v.number.replace(/ /gu, "");
      if (number === "") issue("number", "REQUIRED");
      else if (
        !/^\d+$/u.test(number) ||
        number.length < CARD_DIGITS_MIN ||
        number.length > cardLimits(number).digits ||
        !luhn(number)
      ) {
        issue("number", "INVALID_VALUE");
      }

      const expiry = v.expiry.trim();
      const m = EXPIRY.exec(expiry);
      const month = Number(m?.[1]);
      if (expiry === "") issue("expiry", "REQUIRED");
      else if (!m || month < 1 || month > 12) issue("expiry", "INVALID_VALUE");
      else {
        const current = bangkokDateKey(now()).slice(0, 7);
        const card = `20${m[2] ?? ""}-${m[1] ?? ""}`;
        if (card < current) issue("expiry", "CARD_EXPIRED");
      }

      if (v.cvc === "") issue("cvc", "REQUIRED");
      else if (!/^\d+$/u.test(v.cvc) || v.cvc.length !== cardLimits(number).cvc) {
        issue("cvc", "INVALID_VALUE");
      }
    })
    .transform((v): CardInput => {
      const [mm = "", yy = ""] = v.expiry.trim().split("/");
      return {
        name: v.name.trim(),
        number: v.number.replace(/ /gu, ""),
        expirationMonth: Number(mm),
        expirationYear: 2000 + Number(yy),
        securityCode: v.cvc,
      };
    });
}

export const cardFormSchema = makeCardFormSchema(() => new Date());

/** What the card form holds; the parsed output is a `CardInput`. */
export type CardFormValues = z.input<typeof cardFormSchema>;
