interface Pair {
  id: string;
  origin: { id: string };
  destination: { id: string };
}

export interface RouteFormState {
  /** Origin and destination are the same station (`SAME_AS_ORIGIN`). */
  sameStation: boolean;
  /** The pair already exists, in any status (`ROUTE_EXISTS`). */
  exists: boolean;
  /** The opposite direction exists: "มีขากลับแล้ว" replaces "สร้างขากลับด้วย". */
  reverseExists: boolean;
}

const NONE: RouteFormState = { sameStation: false, exists: false, reverseExists: false };

/**
 * The client-side hints of the route form. Nothing is flagged until both
 * pickers hold a station from `stations`. `routes` is every route of both
 * statuses; `selfId` is the route being edited, which never counts against itself.
 */
export function routeFormState(
  stations: readonly { id: string }[],
  originId: string | null,
  destinationId: string | null,
  routes: readonly Pair[],
  selfId?: string,
): RouteFormState {
  if (!originId || !destinationId) return NONE;
  const known = new Set(stations.map((s) => s.id));
  if (!known.has(originId) || !known.has(destinationId)) return NONE;
  if (originId === destinationId) return { ...NONE, sameStation: true };
  const others = routes.filter((r) => r.id !== selfId);
  const has = (from: string, to: string) =>
    others.some((r) => r.origin.id === from && r.destination.id === to);
  return {
    sameStation: false,
    exists: has(originId, destinationId),
    reverseExists: has(destinationId, originId),
  };
}
