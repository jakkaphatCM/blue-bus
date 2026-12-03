import type { TimeLocale } from "@/lib/bangkok-time";
import type { StationRef } from "@/types/trip";

/** The station's own name in the UI language; Thai when there is no English one. */
export function stationName(station: StationRef, locale: TimeLocale): string {
  return locale === "en" && station.nameEn ? station.nameEn : station.nameTh;
}

/**
 * The station with its province, "กรุงเทพมหานคร (หมอชิต 2)". Station names do
 * not repeat the city and several provinces share one ("บขส. 2"), so every
 * place that names a station outside the search form uses this.
 */
export function stationLabel(station: StationRef, locale: TimeLocale): string {
  return `${station.province} (${stationName(station, locale)})`;
}
