type Locale = "th" | "en";

export interface StationRef {
  id: string;
  nameTh: string;
  nameEn: string | null;
  province: string;
}

/** The station with its province: "กรุงเทพมหานคร (หมอชิต 2)" (the name never repeats the city). */
export function stationLabel(station: StationRef, locale: Locale = "th"): string {
  const name = locale === "en" && station.nameEn ? station.nameEn : station.nameTh;
  return `${station.province} (${name})`;
}

/** "Origin → Destination" of a leg. */
export function routeLabel(
  origin: StationRef,
  destination: StationRef,
  locale: Locale = "th",
): string {
  return `${stationLabel(origin, locale)} → ${stationLabel(destination, locale)}`;
}
