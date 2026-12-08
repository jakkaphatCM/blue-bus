import type { TripSummary } from "@/types/trip";

/** One leg of a hold request (`POST /holds` `legs[]`). */
export interface HoldLegInput {
  tripId: string;
  seatNos: string[];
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
