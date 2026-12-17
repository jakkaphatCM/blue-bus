// Mirrors apps/blue-bus-api responseForm/checkin.go.
import type { TripStatus, TripStep } from "@/features/trips";
import type { StationRef } from "@/lib/station-label";

export type CheckInMethod = "qr" | "manual";

export type CheckInOutcome =
  | "valid"
  | "checked_in"
  | "already_checked_in"
  | "ticket_cancelled"
  | "trip_cancelled"
  | "not_paid"
  | "wrong_trip"
  | "too_early"
  | "departed"
  | "invalid_code";

export interface CheckInRecord {
  at: string;
  staffId: string;
  staffName: string;
  method: CheckInMethod;
}

export interface CheckInTrip {
  id: string;
  departureAt: string;
  arrivalAt: string;
  status: TripStatus;
  origin: StationRef;
  destination: StationRef;
  busPlate: string;
}

/** One ticket judged against the selected trip. Only `outcome` is meaningful for invalid_code. */
export interface CheckInVerdict {
  outcome: CheckInOutcome;
  ticketId: string;
  passengerName: string;
  seatNo: string;
  bookingReference: string;
  bookingStatus: string;
  paymentStatus: string;
  checkIn: CheckInRecord | null;
  /** wrong_trip only. */
  realTrip: CheckInTrip | null;
  /** too_early only. */
  opensAt: string | null;
}

export interface ManifestRow {
  ticketId: string;
  passengerName: string;
  seatNo: string;
  bookingReference: string;
  checkIn: CheckInRecord | null;
  /** A checked-in ticket whose booking was cancelled later. */
  bookingCancelled: boolean;
}

/** One seat of the trip's bus: `row` 1-based front to back, `col` 0-based. */
export interface ManifestSeat {
  seatNo: string;
  row: number;
  col: number;
}

/** The bus seat layout carried by the manifest: positions only. */
export interface ManifestLayout {
  rows: number;
  /** 0-based column after which the aisle runs. */
  aisleAfterCol: number;
  seats: ManifestSeat[];
}

export interface Manifest {
  trip: CheckInTrip;
  opensAt: string;
  checkedIn: number;
  total: number;
  serverTime: string;
  rows: ManifestRow[];
  allowedSteps: TripStep[];
  overdue: boolean;
  layout: ManifestLayout;
}

export interface CheckInHistoryItem {
  ticketId: string;
  passengerName: string;
  seatNo: string;
  bookingReference: string;
  staffId: string;
  staffName: string;
  method: CheckInMethod;
  at: string;
  bookingCancelled: boolean;
}

/** `outcome` is set when the booking as a whole cannot board (`tickets` is then empty). */
export interface LookupResult {
  bookingReference: string;
  bookingStatus: string;
  paymentStatus: string;
  outcome: CheckInOutcome | null;
  tickets: CheckInVerdict[];
}
