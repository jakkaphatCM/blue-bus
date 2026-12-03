export type BusType = "standard" | "vip";
export type SeatLayout = "2-2" | "2-1";

/**
 * A station as the API names it. `nameTh`/`nameEn` are the station's own
 * name without the city ("หมอชิต 2"); show it with `province`.
 */
export interface StationRef {
  id: string;
  nameTh: string;
  nameEn: string | null;
  province: string;
}

/** An active station from GET /api/v1/stations. */
export type Station = StationRef;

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
