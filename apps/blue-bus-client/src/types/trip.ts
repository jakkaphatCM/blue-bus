export type BusType = "standard" | "vip";
export type SeatLayout = "2-2" | "2-1";

/**
 * An active station from GET /api/v1/stations: name and province, no
 * address. `nameTh`/`nameEn` are the station's own name without the city
 * ("หมอชิต 2"); show it with `province`.
 */
export interface Station {
  id: string;
  nameTh: string;
  nameEn: string | null;
  province: string;
  /** English province name; null when outside the 77 (show Thai). */
  provinceEn: string | null;
}

/**
 * A station on a trip, seat map, hold, order, booking or ticket: it also
 * carries the station's address (Thai, as the operator typed it).
 */
export interface StationRef extends Station {
  address: string;
}

export interface TripSummary {
  id: string;
  departureAt: string;
  arrivalAt: string;
  /** Decimal string, e.g. "650.00". */
  price: string;
  busType: BusType;
  layout: SeatLayout;
  origin: StationRef;
  destination: StationRef;
  seatsLeft: number;
  capacity: number;
}
