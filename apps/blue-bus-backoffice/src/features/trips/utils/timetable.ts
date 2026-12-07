import type { SyncReport } from "../types";

const DAY = 1440;
const TIME = /^([01]\d|2[0-3]):([0-5]\d)$/;

function toMinutes(time: string): number | null {
  const m = TIME.exec(time);
  return m ? Number(m[1]) * 60 + Number(m[2]) : null;
}

function pad(n: number): string {
  return String(n).padStart(2, "0");
}

/** Minutes from `dep` to `arr` (HH:MM); the run may cross midnight. Null when equal or malformed. */
export function toDuration(dep: string, arr: string): { minutes: number; nextDay: boolean } | null {
  const d = toMinutes(dep);
  const a = toMinutes(arr);
  if (d === null || a === null || d === a) return null;
  return a > d ? { minutes: a - d, nextDay: false } : { minutes: a + DAY - d, nextDay: true };
}

/** Arrival wall-clock time of a run of `minutes` (1..1439) from `dep`. */
export function arrivalOf(dep: string, minutes: number): { time: string; nextDay: boolean } {
  const total = (toMinutes(dep) ?? 0) + minutes;
  const wrapped = total % DAY;
  return {
    time: `${pad(Math.floor(wrapped / 60))}:${pad(wrapped % 60)}`,
    nextDay: total >= DAY,
  };
}

/** Message lookup as next-intl's `t` offers it; kept loose so helpers stay testable. */
export type Translate = (key: string, values?: Record<string, string | number>) => string;

export interface WeekdaysPattern {
  kind: "all" | "weekdays" | "days";
  /** Distinct ISO weekdays (1 = Monday), in week order. */
  days: number[];
}

/** Every day, Monday to Friday, or the listed days. */
export function weekdaysPattern(days: number[]): WeekdaysPattern {
  const sorted = [...new Set(days)].sort((a, b) => a - b);
  if (sorted.length === 7) return { kind: "all", days: sorted };
  if (sorted.length === 5 && sorted.every((d, i) => d === i + 1)) {
    return { kind: "weekdays", days: sorted };
  }
  return { kind: "days", days: sorted };
}

/** "ทุกวัน" / "จ.–ศ." / "จ. พฤ. อา." (or the English forms), via `trips.weekdays.*`. */
export function weekdaysLabel(days: number[], t: Translate): string {
  const p = weekdaysPattern(days);
  if (p.kind === "all") return t("trips.weekdays.all");
  if (p.kind === "weekdays") return t("trips.weekdays.monToFri");
  return p.days.map((d) => t(`trips.weekdays.short.${String(d)}`)).join(" ");
}

export function tripsPerWeek(days: number[]): number {
  return new Set(days).size;
}

export interface TimelineSegment {
  /** ISO weekday 1..7. */
  day: number;
  /** Minutes since midnight. */
  start: number;
  end: number;
  /** The part that falls on the day after the departure day. */
  spill: boolean;
}

/** Bars for a weekly timeline: an overnight run continues on the next day, Sunday into Monday. */
export function timelineSegments(dep: string, minutes: number, days: number[]): TimelineSegment[] {
  const start = toMinutes(dep) ?? 0;
  const end = start + minutes;
  const out: TimelineSegment[] = [];
  for (const day of [...new Set(days)].sort((a, b) => a - b)) {
    if (end <= DAY) {
      out.push({ day, start, end, spill: false });
    } else {
      out.push({ day, start, end: DAY, spill: false });
      out.push({ day: (day % 7) + 1, start: 0, end: end - DAY, spill: true });
    }
  }
  return out;
}

export interface SyncSummary {
  created: number;
  removed: number;
  repriced: number;
  keptCount: number;
  skippedCount: number;
  unassignedCount: number;
  /** Something the Admin should look at: trips kept, days skipped or staff unassigned. */
  attention: boolean;
}

/** The counts of what a slot write did; the dialog words them. */
export function syncSummary(report: SyncReport): SyncSummary {
  const keptCount = report.kept.length;
  const skippedCount = report.skipped.length;
  const unassignedCount = report.unassigned.length;
  return {
    created: report.created,
    removed: report.removed,
    repriced: report.repriced,
    keptCount,
    skippedCount,
    unassignedCount,
    attention: keptCount + skippedCount + unassignedCount > 0,
  };
}
