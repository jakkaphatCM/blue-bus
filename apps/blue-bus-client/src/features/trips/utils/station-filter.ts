import type { TimeLocale } from "@/lib/bangkok-time";
import { provinceName, stationName } from "@/lib/station-name";
import type { Station } from "@/types/trip";

const collator = new Intl.Collator("th");

/**
 * Stations ordered by province, then by station name in the UI language, so
 * a province's stations sit together in the picker.
 */
export function sortStations(stations: readonly Station[], locale: TimeLocale): Station[] {
  return [...stations].sort(
    (a, b) =>
      collator.compare(provinceName(a, locale), provinceName(b, locale)) ||
      collator.compare(stationName(a, locale), stationName(b, locale)),
  );
}

function normalize(s: string): string {
  return s.toLowerCase().replace(/\s+/g, "");
}

/**
 * Stations whose Thai name, English name or province contains `query`,
 * case-insensitive and ignoring spaces. An empty query keeps every station.
 */
export function filterStations(stations: readonly Station[], query: string): Station[] {
  const needle = normalize(query);
  if (needle === "") return [...stations];
  return stations.filter((s) =>
    [s.nameTh, s.nameEn ?? "", s.province, s.provinceEn ?? ""].some((text) =>
      normalize(text).includes(needle),
    ),
  );
}
