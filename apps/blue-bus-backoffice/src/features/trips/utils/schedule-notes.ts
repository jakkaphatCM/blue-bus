import type { ApiFieldError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import type { StationRef } from "@/lib/station-label";
import type { Gap, GapReason, Schedule, ScheduleBusConflictParams } from "../types";

const TH_WEEKDAYS = ["อา.", "จ.", "อ.", "พ.", "พฤ.", "ศ.", "ส."];
const EN_WEEKDAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];

/** "ศ. 11 ธ.ค." / "Fri 11 Dec" for a Bangkok calendar date (YYYY-MM-DD). */
export function formatServiceDate(date: string, locale: Locale = "th"): string {
  // Noon Bangkok is the same calendar day in every zone Intl may use here.
  const noon = new Date(`${date}T12:00:00+07:00`);
  const parts = new Intl.DateTimeFormat(locale === "th" ? "th-TH" : "en-GB", {
    timeZone: "Asia/Bangkok",
    day: "numeric",
    month: "short",
  }).formatToParts(noon);
  const day = parts.find((p) => p.type === "day")?.value ?? "";
  const month = parts.find((p) => p.type === "month")?.value ?? "";
  const weekday = new Date(`${date}T00:00:00Z`).getUTCDay();
  const names = locale === "th" ? TH_WEEKDAYS : EN_WEEKDAYS;
  return `${names[weekday] ?? ""} ${day} ${month}`;
}

export interface GapGroup {
  reason: GapReason;
  dates: string[];
}

/** A slot's gaps as one line per reason, in order of each reason's first date. */
export function groupGaps(gaps: Gap[]): GapGroup[] {
  const groups = new Map<GapReason, string[]>();
  for (const gap of [...gaps].sort((a, b) => a.date.localeCompare(b.date))) {
    const dates = groups.get(gap.reason);
    if (dates) dates.push(gap.date);
    else groups.set(gap.reason, [gap.date]);
  }
  return [...groups].map(([reason, dates]) => ({ reason, dates }));
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isStation(value: unknown): value is StationRef {
  return (
    isRecord(value) &&
    typeof value.id === "string" &&
    typeof value.nameTh === "string" &&
    (value.nameEn === null || typeof value.nameEn === "string") &&
    typeof value.province === "string"
  );
}

/** The other slot named by a SCHEDULE_BUS_CONFLICT field error, or null. */
export function conflictParams(field: ApiFieldError | undefined): ScheduleBusConflictParams | null {
  if (field?.code !== "SCHEDULE_BUS_CONFLICT" || !isRecord(field.params)) return null;
  const p = field.params;
  if (
    typeof p.scheduleId !== "string" ||
    !isStation(p.origin) ||
    !isStation(p.destination) ||
    typeof p.departureTime !== "string" ||
    typeof p.arrivalTime !== "string" ||
    !Array.isArray(p.weekdays) ||
    !p.weekdays.every((d) => typeof d === "number")
  ) {
    return null;
  }
  return {
    scheduleId: p.scheduleId,
    origin: p.origin,
    destination: p.destination,
    departureTime: p.departureTime,
    arrivalTime: p.arrivalTime,
    weekdays: p.weekdays,
  };
}

/** "N รอบ · เปิด N" of a route group. */
export function slotCounts(schedules: Pick<Schedule, "active">[]): {
  total: number;
  active: number;
} {
  return { total: schedules.length, active: schedules.filter((s) => s.active).length };
}
