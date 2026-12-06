import type { StationRef } from "../types";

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

type Locale = "th" | "en";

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

/** "6 ธ.ค. 13:02" in Asia/Bangkok. */
export function formatDateTime(iso: string, locale: Locale = "th"): string {
  const parts = formatter(locale, false).formatToParts(new Date(iso));
  return `${part(parts, "day")} ${part(parts, "month")} ${part(parts, "hour")}:${part(parts, "minute")}`;
}

/** "จ. 7 ธ.ค. 20:00" in Asia/Bangkok (Thai weekdays abbreviated as the mockup shows). */
export function formatDepartureTime(iso: string, locale: Locale = "th"): string {
  const parts = formatter(locale, true).formatToParts(new Date(iso));
  let weekday = part(parts, "weekday");
  if (locale === "th") {
    const index = new Intl.DateTimeFormat("en-US", { timeZone: TZ, weekday: "short" }).format(
      new Date(iso),
    );
    weekday = TH_WEEKDAYS[EN_WEEKDAY_INDEX[index] ?? 0] ?? weekday;
  }
  return `${weekday} ${part(parts, "day")} ${part(parts, "month")} ${part(parts, "hour")}:${part(parts, "minute")}`;
}

/** The station with its province: "กรุงเทพมหานคร (หมอชิต 2)" (the name never repeats the city). */
export function stationLabel(station: StationRef, locale: Locale = "th"): string {
  const name = locale === "en" && station.nameEn ? station.nameEn : station.nameTh;
  return `${station.province} (${name})`;
}

/** "Origin → Destination" of a leg. */
export function routeLabel(
  origin: StationRef,
  destination: StationRef,
  locale: Locale = "th",
): string {
  return `${stationLabel(origin, locale)} → ${stationLabel(destination, locale)}`;
}

/** "ส.ค. 2569" / "Aug 2026" in Asia/Bangkok (member since). */
export function formatMonthYear(iso: string, locale: Locale = "th"): string {
  return new Intl.DateTimeFormat(locale === "th" ? "th-TH" : "en-GB", {
    timeZone: TZ,
    month: "short",
    year: "numeric",
  }).format(new Date(iso));
}
