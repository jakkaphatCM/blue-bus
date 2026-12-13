// Mirrors apps/blue-bus-api responseForm (staff.go, admin trip picker).
import type { StationNameParts, StationRef } from "@/lib/station-label";

export type { StationRef };

export type StaffPreset = "checker" | "supervisor";
export type StaffStatus = "active" | "inactive";
export type StaffTripScope = "upcoming" | "past";

export interface HomeStation {
  station: StationRef;
  assignedAt: string;
  assignedBy: string | null;
}

export interface StaffMember {
  id: string;
  name: string;
  email: string;
  preset: StaffPreset;
  status: StaffStatus;
  homeStations: HomeStation[];
  /** Extra trips departing today or later, cancelled ones excluded. */
  upcomingTrips: number;
}

export interface CreateStaffInput {
  name: string;
  email: string;
  preset: StaffPreset;
  password: string;
}

export interface UpdateStaffInput {
  name?: string;
  preset?: StaffPreset;
}

export interface AdminTrip {
  id: string;
  departureAt: string;
  arrivalAt: string;
  status: string;
  origin: StationRef;
  destination: StationRef;
  busPlate: string;
}

export interface TripAssignment {
  trip: AdminTrip;
  assignedAt: string;
  assignedBy: string | null;
}

export type NotAssignableReason = "cancelled" | "completed" | "past";

/** One trip of the picker's day: the trip fields plus what assigning it would do. */
export interface PickerTrip extends AdminTrip {
  assignable: boolean;
  notAssignableReason: NotAssignableReason | null;
  assigned: boolean;
  coveredByHomeStation: boolean;
}

/** An active station from `GET /api/v1/stations` (the public list has no address). */
export type StationOption = StationNameParts;

export interface StaffPage {
  items: StaffMember[];
  nextPage: number | null;
}

export interface TripAssignmentPage {
  items: TripAssignment[];
  nextPage: number | null;
  total: number;
}
