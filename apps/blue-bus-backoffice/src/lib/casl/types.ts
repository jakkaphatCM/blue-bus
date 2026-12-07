import type { MongoAbility } from "@casl/ability";

export type Role = "admin" | "staff";
export type Actions = "read" | "manage";
export type Subjects =
  | "AdminArea"
  | "StaffArea"
  | "Bus"
  | "Route"
  | "Schedule"
  | "Station"
  | "Trip"
  | "Booking"
  | "CancellationRequest"
  | "Staff"
  | "Manifest"
  | "CheckIn"
  | "all";
export type AppAbility = MongoAbility<[Actions, Subjects]>;
