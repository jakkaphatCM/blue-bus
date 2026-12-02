import { z } from "zod";

// Rules mirror the API (D15, D22): name trimmed 1–100 characters; email
// trimmed and lowercased; password 8–128 characters. "Characters" are Unicode
// code points (Go runes), so 8 Thai characters (24 bytes) pass. Every issue
// message is a field error code, translated as `fieldErrors.<code>` with
// FIELD_LIMITS as its params.

export const NAME_MAX = 100;
export const PASSWORD_MIN = 8;
export const PASSWORD_MAX = 128;

/** Interpolation params for `fieldErrors.TOO_SHORT` / `TOO_LONG` per field. */
export const FIELD_LIMITS: Partial<Record<string, { min?: number; max?: number }>> = {
  name: { max: NAME_MAX },
  password: { min: PASSWORD_MIN, max: PASSWORD_MAX },
};

/** Length in code points, as the API counts it (not UTF-16 units). */
function charCount(value: string): number {
  // eslint-disable-next-line @typescript-eslint/no-misused-spread -- code points on purpose: the API counts Go runes, not graphemes
  return [...value].length;
}

const nameField = z
  .string()
  .trim()
  .superRefine((value, ctx) => {
    const n = charCount(value);
    if (n === 0) ctx.addIssue({ code: "custom", message: "REQUIRED" });
    else if (n > NAME_MAX) ctx.addIssue({ code: "custom", message: "TOO_LONG" });
  });

const emailField = z
  .string()
  .trim()
  .toLowerCase()
  .superRefine((value, ctx) => {
    if (value === "") ctx.addIssue({ code: "custom", message: "REQUIRED" });
    else if (!z.email().safeParse(value).success) {
      ctx.addIssue({ code: "custom", message: "INVALID_EMAIL" });
    }
  });

const newPasswordField = z.string().superRefine((value, ctx) => {
  const n = charCount(value);
  if (n === 0) ctx.addIssue({ code: "custom", message: "REQUIRED" });
  else if (n < PASSWORD_MIN) ctx.addIssue({ code: "custom", message: "TOO_SHORT" });
  else if (n > PASSWORD_MAX) ctx.addIssue({ code: "custom", message: "TOO_LONG" });
});

export const registerSchema = z.object({
  name: nameField,
  email: emailField,
  password: newPasswordField,
});
export type RegisterInput = z.infer<typeof registerSchema>;

// Login checks presence only: the API decides whether the password is right.
export const loginSchema = z.object({
  email: emailField,
  password: z.string().min(1, "REQUIRED"),
});
export type LoginInput = z.infer<typeof loginSchema>;

export const forgotSchema = z.object({ email: emailField });
export type ForgotInput = z.infer<typeof forgotSchema>;

export const resetSchema = z.object({ password: newPasswordField });
export type ResetInput = z.infer<typeof resetSchema>;
