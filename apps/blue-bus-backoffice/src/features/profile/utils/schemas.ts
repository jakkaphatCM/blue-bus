import { z } from "zod";
import { LOCALES } from "@/i18n/locales";

// Rules mirror the API (feature 02): name trimmed 1-100 code points, phone
// empty or a Thai number (0 + 8-9 digits once spaces and dashes are removed),
// new password 8-128 code points. Issue messages are field error codes,
// translated as `fieldErrors.<code>`. The phone is sent as typed; the API
// normalizes it.

export const NAME_MAX = 100;
export const PASSWORD_MIN = 8;
export const PASSWORD_MAX = 128;

/** Length in code points, as the API counts it (not UTF-16 units). */
function charCount(value: string): number {
  // eslint-disable-next-line @typescript-eslint/no-misused-spread -- code points on purpose: the API counts Go runes, not graphemes
  return [...value].length;
}

const PHONE_PATTERN = /^0\d{8,9}$/;

export const profileSchema = z.object({
  name: z
    .string()
    .trim()
    .superRefine((value, ctx) => {
      const n = charCount(value);
      if (n === 0) ctx.addIssue({ code: "custom", message: "REQUIRED" });
      else if (n > NAME_MAX) ctx.addIssue({ code: "custom", message: "TOO_LONG" });
    }),
  phone: z.string().refine((value) => {
    const digits = value.replace(/[\s-]/g, "");
    return digits === "" || PHONE_PATTERN.test(digits);
  }, "INVALID_PHONE"),
  language: z.enum(LOCALES),
});

export const passwordSchema = z.object({
  currentPassword: z.string().min(1, "REQUIRED"),
  newPassword: z.string().superRefine((value, ctx) => {
    const n = charCount(value);
    if (n === 0) ctx.addIssue({ code: "custom", message: "REQUIRED" });
    else if (n < PASSWORD_MIN) ctx.addIssue({ code: "custom", message: "TOO_SHORT" });
    else if (n > PASSWORD_MAX) ctx.addIssue({ code: "custom", message: "TOO_LONG" });
  }),
});
