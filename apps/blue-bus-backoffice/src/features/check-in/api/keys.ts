import { tripsKeys } from "@/features/trips";

/** Under the trips root, so every trip write and every check-in refreshes these too. */
export const checkInKeys = {
  manifest: (tripId: string) => [...tripsKeys.all, "check-in", tripId, "manifest"] as const,
  history: (tripId: string) => [...tripsKeys.all, "check-in", tripId, "history"] as const,
};
