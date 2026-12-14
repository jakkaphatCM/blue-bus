// Copied from the trips feature's utils/timetable.ts (features cannot import each other);
// it reads the same `trips.weekdays.*` messages, so both pages say the days alike.

/** Message lookup as next-intl's `t` offers it; kept loose so helpers stay testable. */
export type Translate = (key: string, values?: Record<string, string | number>) => string;

/** "ทุกวัน" / "จ.–ศ." / "จ. พฤ. อา." (or the English forms), via `trips.weekdays.*`. */
export function weekdaysLabel(days: readonly number[], t: Translate): string {
  const sorted = [...new Set(days)].sort((a, b) => a - b);
  if (sorted.length === 7) return t("trips.weekdays.all");
  if (sorted.length === 5 && sorted.every((d, i) => d === i + 1)) {
    return t("trips.weekdays.monToFri");
  }
  return sorted.map((d) => t(`trips.weekdays.short.${String(d)}`)).join(" ");
}
