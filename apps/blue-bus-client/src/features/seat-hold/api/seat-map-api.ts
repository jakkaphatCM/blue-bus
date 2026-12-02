import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type { SeatMap } from "../types";

/** Public seat map: no session token is needed or sent. */
export async function fetchSeatMap(tripId: string): Promise<SeatMap> {
  const res = await api.get<ItemEnvelope<SeatMap>>(
    `/api/v1/trips/${encodeURIComponent(tripId)}/seats`,
    { skipAuth: true },
  );
  return res.data.data.item;
}
