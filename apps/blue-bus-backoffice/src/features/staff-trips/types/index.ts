import type { AdminTrip, TripStep } from "@/features/trips";

/** A row of `GET /staff/trips` (API `StaffTripResponse`): the admin list item plus what Staff may do. */
export interface StaffTripView extends AdminTrip {
  /** Steps the status may take now; the depart window and undo rules are the server's. */
  allowedSteps: TripStep[];
  /** Departed on an earlier Bangkok day and still `departed`. */
  carriedOver: boolean;
  /** Passengers checked in, of `passengers` (confirmed, non-cancelled tickets). */
  checkedIn: number;
  passengers: number;
  /** RFC 3339: when check-in opens (the server's rule; never computed here). */
  checkInOpensAt: string;
}
