import { z } from "zod";
import type { ApiError } from "@/lib/api-error";

/** Mirrors the API's `NormalizePlate`: any Unicode whitespace (NBSP too) splits, one space joins. */
export function normalizePlate(value: string): string {
  return value
    .split(/[\s ]+/u)
    .filter((part) => part !== "")
    .join(" ");
}

export const PLATE_MAX = 50;

/** Messages are `fieldErrors.*` codes. */
export const busFormSchema = z.object({
  plate: z
    .string()
    .transform(normalizePlate)
    .pipe(
      z
        .string()
        .min(1, "REQUIRED")
        .refine((v) => Array.from(v).length <= PLATE_MAX, "TOO_LONG"),
    ),
  type: z.enum(["standard", "vip"]),
  layout: z.enum(["2-2", "2-1"]),
  rowCount: z.number().int("INVALID_VALUE").min(1, "INVALID_VALUE").max(15, "INVALID_VALUE"),
});
export type BusFormValues = z.input<typeof busFormSchema>;
export type BusFormOutput = z.output<typeof busFormSchema>;

export const BUS_FIELDS = ["plate", "type", "layout", "rowCount"] as const;
export type BusField = (typeof BUS_FIELDS)[number];

export interface BusSubmitErrors {
  /** `fieldErrors.*` code per field. */
  fields: Partial<Record<BusField, string>>;
  /** Top-level API code for the dialog's alert, or null when every error has a field. */
  rootCode: string | null;
}

/** The fields each mode renders an error under; the layout radios have none. */
export const BUS_SHOWN_FIELDS = {
  create: ["plate", "type", "rowCount"],
  edit: ["plate", "type"],
} as const satisfies Record<"create" | "edit", readonly BusField[]>;

/**
 * Where a failed save lands: an error on a field the dialog renders (`shown`)
 * goes under it (`BUS_PLATE_TAKEN` under the plate); anything else, a field
 * the dialog does not render included, goes to the alert.
 */
export function busFormErrorFromApi(error: ApiError, shown: readonly BusField[]): BusSubmitErrors {
  const fields: Partial<Record<BusField, string>> = {};
  let allShown = error.fields.length > 0;
  for (const { field, code } of error.fields) {
    const target = shown.find((name) => name === field);
    if (target) fields[target] = code;
    else allShown = false;
  }
  return { fields, rootCode: allShown ? null : error.code };
}

/** The bus page. */
export function busHref(id: string): string {
  return `/admin/buses/${encodeURIComponent(id)}`;
}
