import type { SlotProbe, TripFilters, TripProbe } from "../types";

export const tripsKeys = {
  all: ["trips"] as const,
  schedules: () => [...tripsKeys.all, "schedules"] as const,
  routes: () => [...tripsKeys.all, "routes"] as const,
  buses: (probe?: SlotProbe | TripProbe) => [...tripsKeys.all, "buses", probe ?? null] as const,
  usage: () => [...tripsKeys.all, "usage"] as const,
  day: (filters: TripFilters) => [...tripsKeys.all, "day", filters] as const,
};
