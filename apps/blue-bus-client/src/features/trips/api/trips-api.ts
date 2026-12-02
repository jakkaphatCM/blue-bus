import { api } from "@/service/api";
import type { ItemsEnvelope } from "@/types/api";
import type { TripSummary } from "@/types/trip";
import type { TripQuery } from "../utils/search-params";

export async function searchTrips(q: TripQuery): Promise<TripSummary[]> {
  const res = await api.get<ItemsEnvelope<TripSummary>>("/api/v1/trips", {
    params: { from: q.from, to: q.to, date: q.date },
    skipAuth: true,
  });
  return res.data.data.items;
}
