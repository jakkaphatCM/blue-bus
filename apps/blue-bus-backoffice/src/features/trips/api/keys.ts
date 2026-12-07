import type { SlotProbe, TripFilters, TripProbe } from "../types";

export const tripsKeys = {
  all: ["trips"] as const,
  schedules: () => [...tripsKeys.all, "schedules"] as const,
  routes: () => [...tripsKeys.all, "routes"] as const,
  buses: (probe?: SlotProbe | TripProbe) => [...tripsKeys.all, "buses", probe ?? null] as const,
  usage: () => [...tripsKeys.all, "usage"] as const,
  detail: (id: string) => [...tripsKeys.all, "detail", id] as const,
  seats: (id: string) => [...tripsKeys.all, "seats", id] as const,
  cancelPreview: (id: string) => [...tripsKeys.all, "cancel-preview", id] as const,
  day: (filters: TripFilters) => [...tripsKeys.all, "day", filters] as const,
};
