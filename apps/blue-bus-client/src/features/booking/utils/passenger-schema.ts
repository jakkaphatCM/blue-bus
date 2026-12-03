import { z } from "zod";
import type { IdDocType } from "@/types/booking";

// Rules mirror the API (booking_validate.go) exactly; every issue message is a
// field error code, translated as `fieldErrors.<code>`.

export const NAME_MIN = 2;
export const NAME_MAX = 100;

function charCount(value: string): number {
  // eslint-disable-next-line @typescript-eslint/no-misused-spread -- code points on purpose: the API counts Go runes, not graphemes
  return [...value].length;
}

/** Trims and collapses inner whitespace to single spaces. */
export function normalizeName(raw: string): string {
  return raw.split(/\s+/u).filter(Boolean).join(" ");
}

/** Spaces and dashes removed. */
export function normalizePhone(raw: string): string {
  return raw.replace(/[\s-]/gu, "");
}

export function normalizeIdNumber(type: IdDocType, raw: string): string {
  return type === "national_id"
    ? raw.replace(/[\s-]/gu, "")
    : raw.replace(/\s/gu, "").toUpperCase();
}

function validNameChar(ch: string): boolean {
  if (ch === " " || ch === "." || ch === "-" || ch === "'") return true;
  if (/\p{Script=Thai}/u.test(ch)) return /[\p{L}\p{M}]/u.test(ch);
  return /\p{Script=Latin}/u.test(ch) && /\p{L}/u.test(ch);
}

function validName(name: string): boolean {
  const n = charCount(name);
  if (n < NAME_MIN || n > NAME_MAX) return false;
  // eslint-disable-next-line @typescript-eslint/no-misused-spread -- iterate code points
  return [...name].every(validNameChar);
}

/** 13 digits whose check digit is `(11 - (Σ d[i]·(13-i), i<12) mod 11) mod 10`. */
export function validThaiNationalId(digits: string): boolean {
  if (!/^\d{13}$/u.test(digits)) return false;
  let sum = 0;
  for (let i = 0; i < 12; i++) sum += Number(digits[i]) * (13 - i);
  return (11 - (sum % 11)) % 10 === Number(digits[12]);
}

const passengerSchema = z
  .object({
    fullName: z.string(),
    idType: z.enum(["national_id", "passport"]),
    idNumber: z.string(),
  })
  .transform((p, ctx) => {
    const fullName = normalizeName(p.fullName);
    const idNumber = normalizeIdNumber(p.idType, p.idNumber);
    if (fullName === "") ctx.addIssue({ code: "custom", message: "REQUIRED", path: ["fullName"] });
    else if (!validName(fullName)) {
      ctx.addIssue({ code: "custom", message: "INVALID_NAME", path: ["fullName"] });
    }
    if (idNumber === "") ctx.addIssue({ code: "custom", message: "REQUIRED", path: ["idNumber"] });
    else {
      const ok =
        p.idType === "national_id"
          ? validThaiNationalId(idNumber)
          : /^[A-Z0-9]{6,9}$/u.test(idNumber);
      if (!ok) ctx.addIssue({ code: "custom", message: "INVALID_ID_NUMBER", path: ["idNumber"] });
    }
    return { fullName, idType: p.idType, idNumber };
  });

const contactSchema = z.object({
  phone: z.string().transform((raw, ctx) => {
    const phone = normalizePhone(raw);
    if (phone === "") ctx.addIssue({ code: "custom", message: "REQUIRED" });
    else if (!/^0\d{8,9}$/u.test(phone)) ctx.addIssue({ code: "custom", message: "INVALID_PHONE" });
    return phone;
  }),
  // Same rule as the auth module: trimmed, lowercased, zod email.
  email: z
    .string()
    .trim()
    .toLowerCase()
    .superRefine((value, ctx) => {
      if (value === "") ctx.addIssue({ code: "custom", message: "REQUIRED" });
      else if (!z.email().safeParse(value).success) {
        ctx.addIssue({ code: "custom", message: "INVALID_EMAIL" });
      }
    }),
});

export const checkoutSchema = z.object({
  passengers: z.array(passengerSchema).min(1),
  contact: contactSchema,
});

/** What the form holds (raw, as typed). */
export type CheckoutValues = z.input<typeof checkoutSchema>;
/** What the API receives (normalized). */
export type CheckoutParsed = z.output<typeof checkoutSchema>;
