export type BusType = "standard" | "vip";
export type SeatLayout = "2-2" | "2-1";

export interface StationRef {
  id: string;
  nameTh: string;
  nameEn: string | null;
}

export interface Station extends StationRef {
  province: string;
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
