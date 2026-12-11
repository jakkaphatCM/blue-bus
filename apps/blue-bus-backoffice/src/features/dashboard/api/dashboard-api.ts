import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type { BookingSummary, Dashboard, DateRange } from "../types";

export async function fetchBookingSummary(range: DateRange): Promise<BookingSummary> {
  const res = await api.get<ItemEnvelope<BookingSummary>>("/api/v1/admin/bookings/summary", {
    params: { from: range.from, to: range.to },
  });
  return res.data.data.item;
}

export async function fetchDashboard(): Promise<Dashboard> {
  const res = await api.get<ItemEnvelope<Dashboard>>("/api/v1/admin/dashboard");
  return res.data.data.item;
}
