type Locale = "th" | "en";

/** What a label needs: the public station list (`GET /api/v1/stations`) has no address. */
export interface StationNameParts {
  id: string;
  nameTh: string;
  nameEn: string | null;
  province: string;
  /** English province name; null (outside the 77) shows the Thai one. */
  provinceEn: string | null;
}

/** A station as trips, bookings and admin views carry it. */
export interface StationRef extends StationNameParts {
  address: string;
}

/**
 * The station's own name in the locale ("หมอชิต 2"). Show it bare only under a
 * heading that names its province; elsewhere use `stationLabel`.
 */
export function stationName(station: StationNameParts, locale: Locale = "th"): string {
  return locale === "en" && station.nameEn ? station.nameEn : station.nameTh;
}

/** The province in the locale; Thai when there is no English name. */
export function provinceName(
  station: Pick<StationNameParts, "province" | "provinceEn">,
  locale: Locale = "th",
): string {
  return locale === "en" && station.provinceEn ? station.provinceEn : station.province;
}

/** Thai province value -> its name in the locale, for the stations given. */
export function provinceLabels(
  stations: Iterable<Pick<StationNameParts, "province" | "provinceEn">>,
  locale: Locale = "th",
): Map<string, string> {
  const labels = new Map<string, string>();
  for (const s of stations) labels.set(s.province, provinceName(s, locale));
  return labels;
}

/** Compares two shown names in the locale's own dictionary order. */
export function compareShown(a: string, b: string, locale: Locale = "th"): number {
  return a.localeCompare(b, locale === "th" ? "th" : "en");
}

/** The station with its province: "กรุงเทพมหานคร (หมอชิต 2)" (the name never repeats the city). */
export function stationLabel(station: StationNameParts, locale: Locale = "th"): string {
  return `${provinceName(station, locale)} (${stationName(station, locale)})`;
}

/** "Origin → Destination" of a leg. */
export function routeLabel(
  origin: StationNameParts,
  destination: StationNameParts,
  locale: Locale = "th",
): string {
  return `${stationLabel(origin, locale)} → ${stationLabel(destination, locale)}`;
}
