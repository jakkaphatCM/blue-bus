import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type {
  CheckInHistoryItem,
  CheckInMethod,
  CheckInVerdict,
  LookupResult,
  Manifest,
} from "../types";

interface ListEnvelope<T> {
  data: { items: T[] };
}

function tripPath(tripId: string): string {
  return `/api/v1/trips/${encodeURIComponent(tripId)}`;
}

function staffTripPath(tripId: string): string {
  return `/api/v1/staff/trips/${encodeURIComponent(tripId)}`;
}

export async function getManifest(tripId: string): Promise<Manifest> {
  const res = await api.get<ItemEnvelope<Manifest>>(`${tripPath(tripId)}/manifest`);
  return res.data.data.item;
}

export async function listCheckIns(tripId: string): Promise<CheckInHistoryItem[]> {
  const res = await api.get<ListEnvelope<CheckInHistoryItem>>(`${tripPath(tripId)}/check-ins`);
  return res.data.data.items;
}

export async function lookupBooking(tripId: string, reference: string): Promise<LookupResult> {
  const res = await api.get<ItemEnvelope<LookupResult>>(`${staffTripPath(tripId)}/lookup`, {
    params: { reference },
  });
  return res.data.data.item;
}

export async function verifyTicket(tripId: string, token: string): Promise<CheckInVerdict> {
  const res = await api.post<ItemEnvelope<CheckInVerdict>>(`${staffTripPath(tripId)}/verify`, {
    token,
  });
  return res.data.data.item;
}

export async function checkIn(
  tripId: string,
  ticketIds: string[],
  method: CheckInMethod,
): Promise<CheckInVerdict[]> {
  const res = await api.post<ListEnvelope<CheckInVerdict>>(`${staffTripPath(tripId)}/check-ins`, {
    ticketIds,
    method,
  });
  return res.data.data.items;
}
