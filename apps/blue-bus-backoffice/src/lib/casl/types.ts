import type { MongoAbility } from "@casl/ability";

export type Role = "admin" | "staff";
export type Actions = "read" | "update" | "manage";
export type Subjects =
  | "AdminArea"
  | "StaffArea"
  | "Bus"
  | "Route"
  | "Schedule"
  | "Station"
  | "Trip"
  | "TripStatus"
  | "Booking"
  | "CancellationRequest"
  | "Staff"
  | "Manifest"
  | "CheckIn"
  | "all";
export type AppAbility = MongoAbility<[Actions, Subjects]>;
