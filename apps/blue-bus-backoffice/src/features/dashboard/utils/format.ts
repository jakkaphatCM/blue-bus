import type { Locale } from "@/lib/format-date";
import type { DateRange } from "../types";

/** Thai Intl "long" weekdays carry "วัน" ("วันศุกร์"); the day separator wants the bare name. */
const TH_WEEKDAYS = ["อาทิตย์", "จันทร์", "อังคาร", "พุธ", "พฤหัสบดี", "ศุกร์", "เสาร์"];

const intlLocale = (locale: Locale) => (locale === "th" ? "th-TH" : "en-GB");

/** A calendar day (YYYY-MM-DD) as a Date at UTC midnight, formatted in UTC so it never shifts. */
const asUtc = (day: string) => new Date(`${day}T00:00:00Z`);

function dayParts(day: string, locale: Locale): { day: string; month: string; year: string } {
  const parts = new Intl.DateTimeFormat(intlLocale(locale), {
    timeZone: "UTC",
    day: "numeric",
    month: "short",
    year: "numeric",
  }).formatToParts(asUtc(day));
  const get = (type: Intl.DateTimeFormatPartTypes) =>
    parts.find((p) => p.type === type)?.value ?? "";
  return { day: get("day"), month: get("month"), year: get("year") };
}

/**
 * The travel dates a range covers, shortest form first: "11 ธ.ค. 2569",
 * "11–17 ธ.ค. 2569", "28 พ.ย. – 4 ธ.ค. 2569", "28 ธ.ค. 2569 – 3 ม.ค. 2570"
 * (Buddhist year in Thai, Gregorian in English).
 */
export function formatRangeDays(range: DateRange, locale: Locale): string {
  const a = dayParts(range.from, locale);
  const b = dayParts(range.to, locale);
  if (range.from === range.to) return `${a.day} ${a.month} ${a.year}`;
  if (a.year !== b.year) return `${a.day} ${a.month} ${a.year} – ${b.day} ${b.month} ${b.year}`;
  if (a.month !== b.month) return `${a.day} ${a.month} – ${b.day} ${b.month} ${b.year}`;
  return `${a.day}–${b.day} ${b.month} ${b.year}`;
}

/** "เสาร์ 12 ธ.ค." / "Saturday 12 Dec": a day separator in the trip list. */
export function formatWeekdayDay(day: string, locale: Locale): string {
  const { day: d, month } = dayParts(day, locale);
  const weekday =
    locale === "th"
      ? (TH_WEEKDAYS[asUtc(day).getUTCDay()] ?? "")
      : new Intl.DateTimeFormat("en-GB", { timeZone: "UTC", weekday: "long" }).format(asUtc(day));
  return `${weekday} ${d} ${month}`;
}

/** The Asia/Bangkok calendar day (YYYY-MM-DD) of an instant. */
export function bangkokDay(iso: string): string {
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: "Asia/Bangkok",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(new Date(iso));
}
