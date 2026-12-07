type Locale = "th" | "en";

export interface StationRef {
  id: string;
  nameTh: string;
  nameEn: string | null;
  province: string;
}

/**
 * The station's own name in the locale ("หมอชิต 2"). Show it bare only under a
 * heading that names its province; elsewhere use `stationLabel`.
 */
export function stationName(station: StationRef, locale: Locale = "th"): string {
  return locale === "en" && station.nameEn ? station.nameEn : station.nameTh;
}

/** The station with its province: "กรุงเทพมหานคร (หมอชิต 2)" (the name never repeats the city). */
export function stationLabel(station: StationRef, locale: Locale = "th"): string {
  return `${station.province} (${stationName(station, locale)})`;
}

/** "Origin → Destination" of a leg. */
export function routeLabel(
  origin: StationRef,
  destination: StationRef,
  locale: Locale = "th",
): string {
  return `${stationLabel(origin, locale)} → ${stationLabel(destination, locale)}`;
}
