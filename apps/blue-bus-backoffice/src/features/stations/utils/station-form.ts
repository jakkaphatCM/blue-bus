import { z } from "zod";
import type { ApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import { compareShown } from "@/lib/station-label";
import type { StationDetail, UpdateStationInput } from "../types";
import { PROVINCES, provinceLabel } from "./provinces";

export const STATION_NAME_MAX = 100;
export const STATION_ADDRESS_MAX = 500;

export const STATION_FIELDS = ["nameTh", "nameEn", "province", "address"] as const;
export type StationField = (typeof STATION_FIELDS)[number];

/** Length in code points, as the API counts it (Go runes, not UTF-16 units). */
function charCount(value: string): number {
  // eslint-disable-next-line @typescript-eslint/no-misused-spread -- code points on purpose
  return [...value].length;
}

function text(max: number, required: boolean) {
  return z
    .string()
    .trim()
    .superRefine((value, ctx) => {
      const n = charCount(value);
      if (n === 0 && required) ctx.addIssue({ code: "custom", message: "REQUIRED" });
      else if (n > max) ctx.addIssue({ code: "custom", message: "TOO_LONG" });
    });
}

/**
 * The station form (create and edit). Issue messages are field codes, shown as
 * `fieldErrors.<code>`. The province must be in the list, except the
 * station's own province (`currentProvince`): the API checks it only when it
 * changes, so an older value outside the list stays valid.
 */
export function stationFormSchema(currentProvince?: string) {
  return z.object({
    nameTh: text(STATION_NAME_MAX, true),
    nameEn: text(STATION_NAME_MAX, false),
    province: z
      .string()
      .trim()
      .superRefine((value, ctx) => {
        if (value === "") ctx.addIssue({ code: "custom", message: "REQUIRED" });
        else if (value !== currentProvince && !PROVINCES.includes(value)) {
          ctx.addIssue({ code: "custom", message: "INVALID_VALUE" });
        }
      }),
    address: text(STATION_ADDRESS_MAX, true),
  });
}

export type StationFormValues = z.output<ReturnType<typeof stationFormSchema>>;

export function stationFormDefaults(station?: StationDetail): StationFormValues {
  if (!station) return { nameTh: "", nameEn: "", province: "", address: "" };
  return {
    nameTh: station.nameTh,
    nameEn: station.nameEn ?? "",
    province: station.province,
    address: station.address,
  };
}

/**
 * The provinces to pick from, sorted by the name shown in `locale`; a current
 * province outside the list comes first, so it still shows.
 */
export function provinceOptions(current?: string, locale: Locale = "th"): readonly string[] {
  // Thai keeps the list's own order; English sorts by the English name.
  const sorted =
    locale === "th"
      ? PROVINCES
      : [...PROVINCES].sort((a, b) =>
          compareShown(provinceLabel(a, locale), provinceLabel(b, locale), locale),
        );
  if (!current || PROVINCES.includes(current)) return sorted;
  return [current, ...sorted];
}

/** The provinces whose Thai or `locale` name contains the typed text. */
export function filterProvinces(
  options: readonly string[],
  query: string,
  locale: Locale = "th",
): string[] {
  const q = query.trim().toLowerCase();
  if (!q) return [...options];
  return options.filter(
    (p) => p.toLowerCase().includes(q) || provinceLabel(p, locale).toLowerCase().includes(q),
  );
}

/** The PATCH body: only the fields that changed; an English name emptied is `null` (clears it). */
export function stationUpdateBody(
  station: Pick<StationDetail, "nameTh" | "nameEn" | "province" | "address">,
  values: StationFormValues,
): UpdateStationInput {
  const body: UpdateStationInput = {};
  if (values.nameTh !== station.nameTh) body.nameTh = values.nameTh;
  const nameEn = values.nameEn === "" ? null : values.nameEn;
  if (nameEn !== station.nameEn) body.nameEn = nameEn;
  if (values.province !== station.province) body.province = values.province;
  if (values.address !== station.address) body.address = values.address;
  return body;
}

export interface StationSubmitErrors {
  /** `fieldErrors.*` code per form field. */
  fields: Partial<Record<StationField, string>>;
  /** Top-level API code to show in the dialog's alert, or null when every error has a field. */
  rootCode: string | null;
}

/** Where a failed save lands: under its fields (`NAME_TAKEN` included), else in the alert. */
export function stationSubmitErrors(error: ApiError): StationSubmitErrors {
  const fields: Partial<Record<StationField, string>> = {};
  let allShown = error.fields.length > 0;
  for (const { field, code } of error.fields) {
    const target = STATION_FIELDS.find((name) => name === field);
    if (target) fields[target] = code;
    else allShown = false;
  }
  return { fields, rootCode: allShown ? null : error.code };
}
