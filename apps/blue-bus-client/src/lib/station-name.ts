import type { TimeLocale } from "@/lib/bangkok-time";
import type { Station } from "@/types/trip";

/** The station's own name in the UI language; Thai when there is no English one. */
export function stationName(station: Station, locale: TimeLocale): string {
  return locale === "en" && station.nameEn ? station.nameEn : station.nameTh;
}

/** The province in the UI language; Thai when there is no English name. */
export function provinceName(
  station: Pick<Station, "province" | "provinceEn">,
  locale: TimeLocale,
): string {
  return locale === "en" && station.provinceEn ? station.provinceEn : station.province;
}

/**
 * The station with its province, "กรุงเทพมหานคร (หมอชิต 2)". Station names do
 * not repeat the city and several provinces share one ("บขส. 2"), so every
 * place that names a station outside the search form uses this.
 */
export function stationLabel(station: Station, locale: TimeLocale): string {
  return `${provinceName(station, locale)} (${stationName(station, locale)})`;
}
