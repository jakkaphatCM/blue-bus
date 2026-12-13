import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type {
  CatalogueQuery,
  CreateRouteInput,
  RouteCreated,
  RouteDetail,
  RouteList,
  RouteStationList,
  UpdateRouteStationsInput,
} from "../types";

const BASE = "/api/v1/admin/routes";

function routePath(id: string): string {
  return `${BASE}/${encodeURIComponent(id)}`;
}

/** Without a query: every route of both statuses. */
export async function listRoutes(query?: CatalogueQuery): Promise<RouteList> {
  const params = !query
    ? {}
    : query.q
      ? { status: query.status, q: query.q }
      : { status: query.status };
  const res = await api.get<{ data: RouteList }>(BASE, { params });
  const { items, counts } = res.data.data;
  return { items, counts };
}

/**
 * The active stations for the route pickers. Same call and shape as the
 * station list's active tab, so the two share a cache entry.
 */
export async function listRouteStations(): Promise<RouteStationList> {
  const res = await api.get<{ data: RouteStationList }>("/api/v1/admin/stations", {
    params: { status: "active" },
  });
  const { items, counts } = res.data.data;
  return { items, counts };
}

export async function fetchRoute(id: string): Promise<RouteDetail> {
  const res = await api.get<ItemEnvelope<RouteDetail>>(routePath(id));
  return res.data.data.item;
}

export async function createRoute(input: CreateRouteInput): Promise<RouteCreated> {
  const res = await api.post<ItemEnvelope<RouteCreated>>(BASE, input);
  return res.data.data.item;
}

export async function updateRouteStations(
  id: string,
  input: UpdateRouteStationsInput,
): Promise<RouteDetail> {
  const res = await api.patch<ItemEnvelope<RouteDetail>>(routePath(id), input);
  return res.data.data.item;
}

export async function deactivateRoute(id: string): Promise<RouteDetail> {
  const res = await api.post<ItemEnvelope<RouteDetail>>(`${routePath(id)}/deactivate`);
  return res.data.data.item;
}

export async function activateRoute(id: string): Promise<RouteDetail> {
  const res = await api.post<ItemEnvelope<RouteDetail>>(`${routePath(id)}/activate`);
  return res.data.data.item;
}

export function setRouteActive(id: string, active: boolean): Promise<RouteDetail> {
  return active ? activateRoute(id) : deactivateRoute(id);
}

export async function deleteRoute(id: string): Promise<void> {
  await api.delete(routePath(id));
}
