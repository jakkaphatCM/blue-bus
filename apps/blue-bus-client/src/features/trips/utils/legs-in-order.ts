// Mirrors apps/blue-bus-api/internal/usecase/trip_ops_rules.go LegsInOrder:
// the return may leave at the moment the outbound arrives, not before.

export function legsInOrder(
  out: { departureAt: string; arrivalAt: string },
  ret: { departureAt: string },
): boolean {
  return new Date(ret.departureAt).getTime() >= new Date(out.arrivalAt).getTime();
}
