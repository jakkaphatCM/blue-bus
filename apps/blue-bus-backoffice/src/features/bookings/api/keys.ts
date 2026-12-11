import type { BookingFilters } from "../utils/filters";

export const bookingKeys = {
  all: ["bookings"] as const,
  lists: () => [...bookingKeys.all, "list"] as const,
  list: (filters: BookingFilters) => [...bookingKeys.lists(), filters] as const,
  detail: (id: string) => [...bookingKeys.all, "detail", id] as const,
  day: (date: string) => [...bookingKeys.all, "day", date] as const,
};

/**
 * The cancellation-requests nav count. The bookings feature cannot import
 * from features/cancellation-requests (ESLint), so this repeats the literal
 * `[...cancellationKeys.all, "count"]` of
 * features/cancellation-requests/api/use-cancellation-requests.ts; keep them equal.
 */
export const CANCELLATION_COUNT_KEY = ["cancellation-requests", "count"] as const;
