import type { TripSummary } from "@/types/trip";

export type BookingStatus = "pending_payment" | "confirmed" | "expired" | "cancelled" | "completed";

export type IdDocType = "national_id" | "passport";

export interface BookingPassenger {
  position: number;
  fullName: string;
  idType: IdDocType;
  /** The API never returns the full number. */
  idLast4: string;
}

export interface BookingSeat {
  seatNo: string;
  passengerPosition: number;
  /** Decimal string. */
  price: string;
}

export interface BookingLeg {
  trip: TripSummary;
  seats: BookingSeat[];
  subtotal: string;
}

/**
 * A booking (`POST /bookings`, `GET /bookings/current`, `GET /bookings/{id}`).
 * Times are RFC 3339; `serverTime` is the API's now when it answered.
 */
export interface Booking {
  id: string;
  reference: string;
  status: BookingStatus;
  expiresAt: string;
  serverTime: string;
  contact: { phone: string; email: string };
  passengers: BookingPassenger[];
  legs: BookingLeg[];
  total: string;
}

/** The current booking as cached on the client, with when it arrived (device clock). */
export interface BookingSnapshot {
  booking: Booking | null;
  receivedAt: number;
}
