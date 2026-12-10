import { z } from "zod";
import type { ApiError } from "@/lib/api-error";

export const NAME_MAX = 100;
export const PASSWORD_MIN = 8;
export const PASSWORD_MAX = 128;

export const CREATE_FIELDS = ["name", "email", "preset", "password"] as const;
export type CreateStaffField = (typeof CREATE_FIELDS)[number];

/** Length in code points, as the API counts it (Go runes, not UTF-16 units). */
function charCount(value: string): number {
  // eslint-disable-next-line @typescript-eslint/no-misused-spread -- code points on purpose
  return [...value].length;
}

/** The staff password rule (8-128 characters), shared with the reset dialog. */
export const staffPasswordSchema = z.string().superRefine((value, ctx) => {
  const n = charCount(value);
  if (n === 0) ctx.addIssue({ code: "custom", message: "REQUIRED" });
  else if (n < PASSWORD_MIN) ctx.addIssue({ code: "custom", message: "TOO_SHORT" });
  else if (n > PASSWORD_MAX) ctx.addIssue({ code: "custom", message: "TOO_LONG" });
});

// Issue messages are field codes; the dialog translates them as `fieldErrors.<code>`.
export const createStaffSchema = z.object({
  name: z
    .string()
    .trim()
    .superRefine((value, ctx) => {
      const n = charCount(value);
      if (n === 0) ctx.addIssue({ code: "custom", message: "REQUIRED" });
      else if (n > NAME_MAX) ctx.addIssue({ code: "custom", message: "TOO_LONG" });
    }),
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
  preset: z.enum(["checker", "supervisor"], { error: "REQUIRED" }),
  password: staffPasswordSchema,
});
export type CreateStaffFormInput = z.input<typeof createStaffSchema>;
export type CreateStaffFormOutput = z.output<typeof createStaffSchema>;

export interface CreateStaffSubmitErrors {
  /** Field code per form field (`EMAIL_TAKEN` is an `errors.*` code, the rest `fieldErrors.*`). */
  fields: Partial<Record<CreateStaffField, string>>;
  /** Top-level API code to show in an alert, or null when every error has a field. */
  rootCode: string | null;
}

/** Where a failed create lands: under its fields, else in the dialog's alert. */
export function createStaffSubmitErrors(error: ApiError): CreateStaffSubmitErrors {
  if (error.code === "EMAIL_TAKEN") return { fields: { email: "EMAIL_TAKEN" }, rootCode: null };
  const fields: Partial<Record<CreateStaffField, string>> = {};
  let allShown = error.fields.length > 0;
  for (const { field, code } of error.fields) {
    const target = CREATE_FIELDS.find((name) => name === field);
    if (target) fields[target] = code;
    else allShown = false;
  }
  return { fields, rootCode: allShown ? null : error.code };
}
