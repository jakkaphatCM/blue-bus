const TZ = "Asia/Bangkok";
const TH_WEEKDAYS = ["อา.", "จ.", "อ.", "พ.", "พฤ.", "ศ.", "ส."];
const EN_WEEKDAY_INDEX: Record<string, number> = {
  Sun: 0,
  Mon: 1,
  Tue: 2,
  Wed: 3,
  Thu: 4,
  Fri: 5,
  Sat: 6,
};

export type Locale = "th" | "en";

function part(parts: Intl.DateTimeFormatPart[], type: Intl.DateTimeFormatPartTypes): string {
  return parts.find((p) => p.type === type)?.value ?? "";
}

function formatter(locale: Locale, withWeekday: boolean): Intl.DateTimeFormat {
  return new Intl.DateTimeFormat(locale === "th" ? "th-TH" : "en-GB", {
    timeZone: TZ,
    ...(withWeekday ? { weekday: "short" as const } : {}),
    day: "numeric",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });
}

function weekdayOf(iso: string, locale: Locale, fallback: string): string {
  if (locale !== "th") return fallback;
  const index = new Intl.DateTimeFormat("en-US", { timeZone: TZ, weekday: "short" }).format(
    new Date(iso),
  );
  return TH_WEEKDAYS[EN_WEEKDAY_INDEX[index] ?? 0] ?? fallback;
}

/** "6 ธ.ค. 13:02" in Asia/Bangkok. */
export function formatDateTime(iso: string, locale: Locale = "th"): string {
  const parts = formatter(locale, false).formatToParts(new Date(iso));
  return `${part(parts, "day")} ${part(parts, "month")} ${part(parts, "hour")}:${part(parts, "minute")}`;
}

/** "จ. 7 ธ.ค. 20:00" in Asia/Bangkok (Thai weekdays abbreviated as the mockup shows). */
export function formatDepartureTime(iso: string, locale: Locale = "th"): string {
  const parts = formatter(locale, true).formatToParts(new Date(iso));
  const weekday = weekdayOf(iso, locale, part(parts, "weekday"));
  return `${weekday} ${part(parts, "day")} ${part(parts, "month")} ${part(parts, "hour")}:${part(parts, "minute")}`;
}

/** "จ. 7 ธ.ค. 2569" / "Mon 7 Dec 2026" in Asia/Bangkok (Buddhist year in Thai). */
export function formatTripDate(iso: string, locale: Locale = "th"): string {
  const parts = new Intl.DateTimeFormat(locale === "th" ? "th-TH" : "en-GB", {
    timeZone: TZ,
    weekday: "short",
    day: "numeric",
    month: "short",
    year: "numeric",
  }).formatToParts(new Date(iso));
  const weekday = weekdayOf(iso, locale, part(parts, "weekday"));
  return `${weekday} ${part(parts, "day")} ${part(parts, "month")} ${part(parts, "year")}`;
}

/** "อ. 8 ธ.ค." / "Tue 8 Dec" in Asia/Bangkok: a day header with no year. */
export function formatShortDate(iso: string, locale: Locale = "th"): string {
  const parts = new Intl.DateTimeFormat(locale === "th" ? "th-TH" : "en-GB", {
    timeZone: TZ,
    weekday: "short",
    day: "numeric",
    month: "short",
  }).formatToParts(new Date(iso));
  const weekday = weekdayOf(iso, locale, part(parts, "weekday"));
  return `${weekday} ${part(parts, "day")} ${part(parts, "month")}`;
}

/** "08:00" in Asia/Bangkok. */
export function formatTime(iso: string): string {
  const parts = new Intl.DateTimeFormat("en-GB", {
    timeZone: TZ,
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  }).formatToParts(new Date(iso));
  return `${part(parts, "hour")}:${part(parts, "minute")}`;
}

/** "ส.ค. 2569" / "Aug 2026" in Asia/Bangkok (member since). */
export function formatMonthYear(iso: string, locale: Locale = "th"): string {
  return new Intl.DateTimeFormat(locale === "th" ? "th-TH" : "en-GB", {
    timeZone: TZ,
    month: "short",
    year: "numeric",
  }).format(new Date(iso));
}

function withYearParts(iso: string, locale: Locale): Intl.DateTimeFormatPart[] {
  return new Intl.DateTimeFormat(locale === "th" ? "th-TH" : "en-GB", {
    timeZone: TZ,
    weekday: "short",
    day: "numeric",
    month: "short",
    year: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  }).formatToParts(new Date(iso));
}

/** "ส. 12 ธ.ค. 69 · 08:30" / "Sat 12 Dec 26 · 08:30" in Asia/Bangkok (short Buddhist year in Thai). */
export function formatDepartureWithYear(iso: string, locale: Locale = "th"): string {
  const parts = withYearParts(iso, locale);
  const weekday = weekdayOf(iso, locale, part(parts, "weekday"));
  return `${weekday} ${part(parts, "day")} ${part(parts, "month")} ${part(parts, "year")} · ${part(parts, "hour")}:${part(parts, "minute")}`;
}

/** "11 ธ.ค. 69 09:12" / "11 Dec 26 09:12" in Asia/Bangkok (short Buddhist year in Thai). */
export function formatDateTimeWithYear(iso: string, locale: Locale = "th"): string {
  const parts = withYearParts(iso, locale);
  return `${part(parts, "day")} ${part(parts, "month")} ${part(parts, "year")} ${part(parts, "hour")}:${part(parts, "minute")}`;
}

/** A calendar day (YYYY-MM-DD) as "12 ธ.ค. 69" / "12 Dec 26" (short Buddhist year in Thai). */
export function formatDayWithYear(day: string, locale: Locale = "th"): string {
  // Noon in Bangkok keeps the day whatever the formatter's zone does at midnight.
  const parts = withYearParts(`${day}T12:00:00+07:00`, locale);
  return `${part(parts, "day")} ${part(parts, "month")} ${part(parts, "year")}`;
}
