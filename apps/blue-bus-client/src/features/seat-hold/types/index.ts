import type { SeatLayout, TripSummary } from "@/types/trip";

export type SeatStatus = "available" | "held" | "booked" | "blocked";

export const SEAT_STATUSES: readonly SeatStatus[] = ["available", "held", "booked", "blocked"];

/** One seat of a trip's map. Row is 1-based; col is 0-based, not counting the aisle. */
export interface Seat {
  seatNo: string;
  row: number;
  col: number;
  status: SeatStatus;
  /** Grows on every change of the seat; older events and snapshots lose to newer ones. */
  version: number;
}

/** One photo of the trip's bus. A replaced photo keeps its id, so key lists on `url`. */
export interface BusImage {
  id: string;
  url: string;
}

/** `GET /api/v1/trips/{id}/seats`. */
export interface SeatMap {
  trip: TripSummary;
  /** False when the trip exists but seats cannot be held now (e.g. too close to departure). */
  bookable: boolean;
  layout: SeatLayout;
  rows: number;
  /** 0-based column after which the aisle runs. */
  aisleAfterCol: number;
  seats: Seat[];
  /** Ordered by position; `[]` when the bus has none or hides them. */
  busImages: BusImage[];
  serverTime: string;
}

/** `event: seat` on the seat stream. Carries no trip or user data (TECH-01). */
export interface SeatEvent {
  seatNo: string;
  status: SeatStatus;
  version: number;
}
