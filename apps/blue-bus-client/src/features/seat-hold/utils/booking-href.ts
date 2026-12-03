/** The page of one booking. */
export function bookingHref(id: string): string {
  return `/bookings/${encodeURIComponent(id)}`;
}
