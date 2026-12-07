import type { TripStep } from "@/features/trips";
import { api } from "@/service/api";
import type { StaffTripView } from "../types";

interface ListEnvelope<T> {
  data: { items: T[] };
}

/** Today's covered trips plus earlier ones still departed, by departure. */
export async function listStaffTrips(date: string): Promise<StaffTripView[]> {
  const res = await api.get<ListEnvelope<StaffTripView>>("/api/v1/staff/trips", {
    params: { date },
  });
  return res.data.data.items;
}

export async function setStaffTripStatus(id: string, to: TripStep): Promise<void> {
  await api.post(`/api/v1/trips/${encodeURIComponent(id)}/status`, { to });
}
