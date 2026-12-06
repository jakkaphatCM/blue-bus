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

const DAY_NAMES = ["จ.", "อ.", "พ.", "พฤ.", "ศ.", "ส.", "อา."];

/** "ทุกวัน", "จ.–ศ." or the days in week order ("จ. พฤ. อา."). ISO weekdays, 1 = Monday. */
export function weekdaysLabel(days: number[]): string {
  const sorted = [...new Set(days)].sort((a, b) => a - b);
  if (sorted.length === 7) return "ทุกวัน";
  if (sorted.length === 5 && sorted.every((d, i) => d === i + 1)) return "จ.–ศ.";
  return sorted.map((d) => DAY_NAMES[d - 1] ?? "").join(" ");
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
  headline: string;
  created: number;
  removed: number;
  repriced: number;
  keptCount: number;
  skippedCount: number;
  unassignedCount: number;
  /** Something the Admin should look at: trips kept, days skipped or staff unassigned. */
  attention: boolean;
}

/** What a slot write did, in one Thai line, plus the counts the result dialog needs. */
export function syncSummary(report: SyncReport): SyncSummary {
  const parts: string[] = [];
  if (report.created > 0) parts.push(`สร้าง ${String(report.created)} เที่ยว`);
  if (report.removed > 0) parts.push(`ลบ ${String(report.removed)} เที่ยว`);
  if (report.repriced > 0) parts.push(`ปรับราคา ${String(report.repriced)} เที่ยว`);
  const keptCount = report.kept.length;
  const skippedCount = report.skipped.length;
  const unassignedCount = report.unassigned.length;
  return {
    headline: parts.length > 0 ? parts.join(" · ") : "ไม่มีการเปลี่ยนแปลงเที่ยวรถ",
    created: report.created,
    removed: report.removed,
    repriced: report.repriced,
    keptCount,
    skippedCount,
    unassignedCount,
    attention: keptCount + skippedCount + unassignedCount > 0,
  };
}
