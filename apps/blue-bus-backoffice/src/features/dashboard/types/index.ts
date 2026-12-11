import type { StationRef } from "@/lib/station-label";

/** The shown booking status, as the summary endpoint keys it. */
export type DashboardStatus =
  "pending_payment" | "confirmed" | "travelled" | "cancelled" | "expired";

export const DASHBOARD_STATUSES: readonly DashboardStatus[] = [
  "pending_payment",
  "confirmed",
  "travelled",
  "cancelled",
  "expired",
];

/** YYYY-MM-DD, Asia/Bangkok, inclusive. */
export interface DateRange {
  from: string;
  to: string;
}

export type RangePreset = "today" | "next7" | "custom";

export interface BookingSummary {
  total: number;
  byStatus: Record<DashboardStatus, number>;
  serverTime: string;
}

/** A summary together with the range it was requested for (the one its counts belong to). */
export type RangedSummary = BookingSummary & { range: DateRange };

export interface DashboardTrip {
  id: string;
  departureAt: string;
  arrivalAt: string;
  status: string;
  origin: StationRef;
  destination: StationRef;
  busPlate: string;
  seatsSold: number;
  capacity: number;
}

export interface Dashboard {
  serverTime: string;
  /** Money as JSON strings ("650.00"). */
  revenue: { today: string; last7Days: string; allTime: string };
  upcomingTrips: DashboardTrip[];
  checkInToday: { checkedIn: number; expected: number; trips: number };
}
