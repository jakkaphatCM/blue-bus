// Trip times are shown in Asia/Bangkok whatever the device zone is. Date keys
// are `YYYY-MM-DD` calendar days in that zone.

export type TimeLocale = "th" | "en";

const TIME_ZONE = "Asia/Bangkok";
const BCP47: Record<TimeLocale, string> = { th: "th-TH", en: "en-GB" };
const DATE_KEY = /^\d{4}-\d{2}-\d{2}$/;

// en-CA formats as YYYY-MM-DD.
const dateKeyFormat = new Intl.DateTimeFormat("en-CA", {
  timeZone: TIME_ZONE,
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

export function bangkokDateKey(date: Date): string {
  return dateKeyFormat.format(date);
}

// A date key is noon Bangkok time that day: far from any midnight, so
// formatting it in Asia/Bangkok never shifts the day.
function keyToDate(dateKey: string): Date {
  return new Date(`${dateKey}T12:00:00+07:00`);
}

/**
 * Whether `s` is a real `YYYY-MM-DD` calendar day: the pattern alone lets
 * "2026-13-45" or "2026-02-30" through, and those must never reach Intl
 * (an Invalid Date makes `format` throw a RangeError).
 */
export function isDateKey(s: string): boolean {
  if (!DATE_KEY.test(s)) return false;
  const date = keyToDate(s);
  return !Number.isNaN(date.getTime()) && bangkokDateKey(date) === s;
}

function toDate(isoOrDateKey: string): Date {
  return DATE_KEY.test(isoOrDateKey) ? keyToDate(isoOrDateKey) : new Date(isoOrDateKey);
}

export function addDays(dateKey: string, n: number): string {
  return bangkokDateKey(new Date(keyToDate(dateKey).getTime() + n * 86_400_000));
}

export function formatClock(iso: string, locale: TimeLocale): string {
  return new Intl.DateTimeFormat(BCP47[locale], {
    timeZone: TIME_ZONE,
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  }).format(new Date(iso));
}

export function formatClockSeconds(date: Date, locale: TimeLocale): string {
  return new Intl.DateTimeFormat(BCP47[locale], {
    timeZone: TIME_ZONE,
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hourCycle: "h23",
  }).format(date);
}

// Intl's Thai short weekday is "พุธ"; the mockup writes the abbreviation "พ.".
const TH_WEEKDAY_SHORT: Record<string, string> = {
  Sun: "อา.",
  Mon: "จ.",
  Tue: "อ.",
  Wed: "พ.",
  Thu: "พฤ.",
  Fri: "ศ.",
  Sat: "ส.",
};

function weekdayDate(isoOrDateKey: string, locale: TimeLocale, withYear: boolean): string {
  const date = toDate(isoOrDateKey);
  const weekday = new Intl.DateTimeFormat("en-US", {
    timeZone: TIME_ZONE,
    weekday: "short",
  }).format(date);
  const rest = new Intl.DateTimeFormat(BCP47[locale], {
    timeZone: TIME_ZONE,
    day: "numeric",
    month: "short",
    ...(withYear ? { year: "numeric" } : {}),
  }).format(date);
  return locale === "th"
    ? `${TH_WEEKDAY_SHORT[weekday] ?? weekday} ${rest}`
    : `${weekday}, ${rest}`;
}

/** th: "พ. 2 ธ.ค. 2569" (Buddhist year); en: "Wed, 2 Dec 2026". */
export function formatTripDate(isoOrDateKey: string, locale: TimeLocale): string {
  return weekdayDate(isoOrDateKey, locale, true);
}

/** `formatTripDate` without the year, for an arrival beside its departure. th: "พ. 2 ธ.ค."; en: "Wed, 2 Dec". */
export function formatTripDay(isoOrDateKey: string, locale: TimeLocale): string {
  return weekdayDate(isoOrDateKey, locale, false);
}

export interface DateTile {
  /** th "อา."; en "Sun". */
  weekday: string;
  /** "6" */
  day: string;
  /** th "ธ.ค. 69" (short Buddhist year); en "Dec ’26" (the apostrophe keeps it from reading as a day). */
  monthYear: string;
  /** Gregorian year of the Bangkok date, to compare two dates. */
  year: number;
}

/** A Bangkok date split for a calendar tile. */
export function formatDateTile(iso: string, locale: TimeLocale): DateTile {
  const date = new Date(iso);
  const [year = "0", , day = "1"] = bangkokDateKey(date).split("-");
  const weekday = new Intl.DateTimeFormat("en-US", {
    timeZone: TIME_ZONE,
    weekday: "short",
  }).format(date);
  const month = new Intl.DateTimeFormat(BCP47[locale], {
    timeZone: TIME_ZONE,
    month: "short",
  }).format(date);
  const gregorian = Number(year);
  const short = (n: number) => String(n % 100).padStart(2, "0");
  return {
    weekday: locale === "th" ? (TH_WEEKDAY_SHORT[weekday] ?? weekday) : weekday,
    day: String(Number(day)),
    monthYear:
      locale === "th" ? `${month} ${short(gregorian + 543)}` : `${month} ’${short(gregorian)}`,
    year: gregorian,
  };
}

/** th: "2 ธ.ค. 2569" (Buddhist year); en: "2 Dec 2026". No weekday. */
export function formatDate(dateKey: string, locale: TimeLocale): string {
  return new Intl.DateTimeFormat(BCP47[locale], {
    timeZone: TIME_ZONE,
    day: "numeric",
    month: "short",
    year: "numeric",
  }).format(keyToDate(dateKey));
}

/** th: "วันพุธ"; en: "Wednesday". */
export function formatWeekday(dateKey: string, locale: TimeLocale): string {
  return new Intl.DateTimeFormat(BCP47[locale], {
    timeZone: TIME_ZONE,
    weekday: "long",
  }).format(keyToDate(dateKey));
}

/** A `YYYY-MM` month key. th: "ธันวาคม 2569" (Buddhist year); en: "December 2026". */
export function formatMonthYear(monthKey: string, locale: TimeLocale): string {
  return new Intl.DateTimeFormat(BCP47[locale], {
    timeZone: TIME_ZONE,
    month: "long",
    year: "numeric",
  }).format(keyToDate(`${monthKey}-15`));
}

/** Calendar day label. th: "พฤหัสบดี 3 ธันวาคม 2569"; en: "Thursday 3 December 2026". */
export function formatLongDate(dateKey: string, locale: TimeLocale): string {
  const date = keyToDate(dateKey);
  // Intl's Thai weekday reads "วันพฤหัสบดี"; the calendar label drops "วัน".
  const weekday = formatWeekday(dateKey, locale).replace(/^วัน/, "");
  const rest = new Intl.DateTimeFormat(BCP47[locale], {
    timeZone: TIME_ZONE,
    day: "numeric",
    month: "long",
    year: "numeric",
  }).format(date);
  return `${weekday} ${rest}`;
}

/** Bangkok calendar days between departure and arrival (0 = same day). */
export function dayOffset(departureIso: string, arrivalIso: string): number {
  const from = keyToDate(bangkokDateKey(new Date(departureIso))).getTime();
  const to = keyToDate(bangkokDateKey(new Date(arrivalIso))).getTime();
  return Math.round((to - from) / 86_400_000);
}

export function durationMinutes(departureIso: string, arrivalIso: string): number {
  return Math.round((new Date(arrivalIso).getTime() - new Date(departureIso).getTime()) / 60_000);
}

const hourFormat = new Intl.DateTimeFormat("en-GB", {
  timeZone: TIME_ZONE,
  hour: "2-digit",
  hourCycle: "h23",
});

/** The hour of day (0-23) of an instant in Asia/Bangkok. */
export function bangkokHour(iso: string): number {
  return Number(hourFormat.format(new Date(iso)));
}
