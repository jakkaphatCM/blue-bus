import type { TimeLocale } from "@/lib/bangkok-time";
import type { StationRef } from "@/types/trip";

/** The station's name in the UI language; Thai when there is no English one. */
export function stationName(s: StationRef, locale: TimeLocale): string {
  return locale === "en" && s.nameEn ? s.nameEn : s.nameTh;
}
