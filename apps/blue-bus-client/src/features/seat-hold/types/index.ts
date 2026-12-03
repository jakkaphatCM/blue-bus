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
  serverTime: string;
}

/** `event: seat` on the seat stream. Carries no trip or user data (TECH-01). */
export interface SeatEvent {
  seatNo: string;
  status: SeatStatus;
  version: number;
}

/** Seats held on one trip. Money is a decimal string; `price` is per seat. */
export interface HoldLeg {
  trip: TripSummary;
  seatNos: string[];
  price: string;
  subtotal: string;
}

/**
 * The customer's live hold (`POST /holds`, `GET /holds/current`). Times are
 * RFC 3339; `serverTime` is the API's now when it answered, which the
 * countdown uses to correct for the device clock.
 */
export interface Hold {
  id: string;
  expiresAt: string;
  serverTime: string;
  legs: HoldLeg[];
  total: string;
}

/** A hold as cached on the client, with when it arrived (device clock). */
export interface HoldSnapshot {
  hold: Hold | null;
  /** `Date.now()` when the response arrived; pairs with `hold.serverTime`. */
  receivedAt: number;
  /** Full length of the hold, known when this client created it. */
  totalMs?: number;
}
