type Locale = "th" | "en";

/** What a label needs: the public station list (`GET /api/v1/stations`) has no address. */
export interface StationNameParts {
  id: string;
  nameTh: string;
  nameEn: string | null;
  province: string;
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

/** The station with its province: "กรุงเทพมหานคร (หมอชิต 2)" (the name never repeats the city). */
export function stationLabel(station: StationNameParts, locale: Locale = "th"): string {
  return `${station.province} (${stationName(station, locale)})`;
}

/** "Origin → Destination" of a leg. */
export function routeLabel(
  origin: StationNameParts,
  destination: StationNameParts,
  locale: Locale = "th",
): string {
  return `${stationLabel(origin, locale)} → ${stationLabel(destination, locale)}`;
}
