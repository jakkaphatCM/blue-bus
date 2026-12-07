import { tripsKeys } from "@/features/trips";

/** Under the trips root, so every trip write (which invalidates it) also refreshes this list. */
export const staffTripsKeys = {
  day: (date: string) => [...tripsKeys.all, "staff-day", date] as const,
  upcoming: () => [...tripsKeys.all, "staff-upcoming"] as const,
};
