import type { BookingTab } from "@/types/booking";

/** TanStack Query keys of the customer's bookings: the list per tab and one booking. */
export const bookingKeys = {
  all: ["bookings"] as const,
  list: (tab: BookingTab) => [...bookingKeys.all, "list", tab] as const,
  detail: (id: string) => [...bookingKeys.all, "detail", id] as const,
};
