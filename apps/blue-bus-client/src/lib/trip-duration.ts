/** Whole hours and leftover minutes between departure and arrival (RFC 3339). */
export function tripDuration(
  departureAt: string,
  arrivalAt: string,
): { hours: number; minutes: number } {
  const total = Math.max(0, Math.round((Date.parse(arrivalAt) - Date.parse(departureAt)) / 60_000));
  return { hours: Math.floor(total / 60), minutes: total % 60 };
}
