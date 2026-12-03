import type { TimeLocale } from "@/lib/bangkok-time";
import type { StationRef } from "@/types/trip";

/** The English name in English when the station has one, else the Thai name. */
export function stationName(station: StationRef, locale: TimeLocale): string {
  return locale === "en" && station.nameEn ? station.nameEn : station.nameTh;
}
