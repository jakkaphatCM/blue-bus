import { firstParam, type SearchParamValue } from "@/lib/search-params";
import type { DateRange, RangePreset } from "../types";

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

function parseDate(value: string | undefined): string | null {
  if (!value || !DATE_RE.test(value)) return null;
  const d = new Date(`${value}T00:00:00Z`);
  return Number.isNaN(d.getTime()) || d.toISOString().slice(0, 10) !== value ? null : value;
}

/** Pure UTC calendar math on YYYY-MM-DD strings. */
export function addDays(date: string, days: number): string {
  const d = new Date(`${date}T00:00:00Z`);
  d.setUTCDate(d.getUTCDate() + days);
  return d.toISOString().slice(0, 10);
}

export function presetRange(preset: "today" | "next7", today: string): DateRange {
  return { from: today, to: preset === "today" ? today : addDays(today, 6) };
}

/**
 * Reads the dashboard's URL. No or invalid params (one side missing, a bad
 * date, from > to) mean today; a valid range equal to a preset is that preset.
 */
export function parseDashboardRange(
  params: Record<string, SearchParamValue>,
  today: string,
): { range: DateRange; preset: RangePreset } {
  const from = parseDate(firstParam(params.from));
  const to = parseDate(firstParam(params.to));
  if (from === null || to === null || from > to) {
    return { range: presetRange("today", today), preset: "today" };
  }
  const range = { from, to };
  for (const preset of ["today", "next7"] as const) {
    const p = presetRange(preset, today);
    if (p.from === from && p.to === to) return { range, preset };
  }
  return { range, preset: "custom" };
}
