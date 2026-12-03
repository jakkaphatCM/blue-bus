import type { Station } from "@/types/trip";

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
    [s.nameTh, s.nameEn ?? "", s.province].some((text) => normalize(text).includes(needle)),
  );
}
