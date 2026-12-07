import { api } from "@/service/api";
import type { ItemEnvelope, PageEnvelope } from "@/types/api";
import type {
  AdminBus,
  AdminSeatMap,
  AdminRoute,
  AdminTrip,
  BusUsage,
  CancelPreview,
  CreateTripInput,
  EditTripInput,
  Schedule,
  ScheduleInput,
  ScheduleSync,
  SeatNosInput,
  SlotProbe,
  SyncReport,
  TripFilters,
  TripPage,
  TripOpsView,
  TripProbe,
  TripStep,
} from "../types";

const BASE = "/api/v1/admin";

interface ListEnvelope<T> {
  data: { items: T[] };
}

function schedulePath(id: string): string {
  return `${BASE}/schedules/${encodeURIComponent(id)}`;
}

export function isSlotProbe(probe: SlotProbe | TripProbe): probe is SlotProbe {
  return "departureTime" in probe;
}

/** Whether a probe has everything the API needs; a partial one is a 400. */
export function isProbeComplete(probe: SlotProbe | TripProbe): boolean {
  if (isSlotProbe(probe)) {
    return (
      /^([01]\d|2[0-3]):[0-5]\d$/.test(probe.departureTime) &&
      Number.isInteger(probe.durationMinutes) &&
      probe.durationMinutes >= 1 &&
      probe.durationMinutes <= 1439 &&
      probe.weekdays.length > 0
    );
  }
  const dep = Date.parse(probe.departureAt);
  const arr = Date.parse(probe.arrivalAt);
  return Number.isFinite(dep) && Number.isFinite(arr) && arr > dep;
}

export function busesParams(probe?: SlotProbe | TripProbe): Record<string, string | number> {
  if (!probe) return {};
  if (isSlotProbe(probe)) {
    return {
      departureTime: probe.departureTime,
      durationMinutes: probe.durationMinutes,
      weekdays: [...probe.weekdays].sort((a, b) => a - b).join(","),
      ...(probe.excludeScheduleId ? { excludeScheduleId: probe.excludeScheduleId } : {}),
    };
  }
  return {
    departureAt: probe.departureAt,
    arrivalAt: probe.arrivalAt,
    ...(probe.excludeTripId ? { excludeTripId: probe.excludeTripId } : {}),
  };
}

export async function listSchedules(routeId?: string): Promise<Schedule[]> {
  const res = await api.get<ListEnvelope<Schedule>>(`${BASE}/schedules`, {
    params: routeId ? { routeId } : undefined,
  });
  return res.data.data.items;
}

export async function createSchedule(input: ScheduleInput): Promise<ScheduleSync> {
  const res = await api.post<ItemEnvelope<ScheduleSync>>(`${BASE}/schedules`, input);
  return res.data.data.item;
}

export async function updateSchedule(id: string, input: ScheduleInput): Promise<ScheduleSync> {
  const res = await api.put<ItemEnvelope<ScheduleSync>>(schedulePath(id), input);
  return res.data.data.item;
}

export async function deleteSchedule(id: string): Promise<SyncReport> {
  const res = await api.delete<ItemEnvelope<{ sync: SyncReport }>>(schedulePath(id));
  return res.data.data.item.sync;
}

export async function listAdminRoutes(): Promise<AdminRoute[]> {
  const res = await api.get<ListEnvelope<AdminRoute>>(`${BASE}/routes`);
  return res.data.data.items;
}

export async function listBuses(probe?: SlotProbe | TripProbe): Promise<AdminBus[]> {
  const res = await api.get<ListEnvelope<AdminBus>>(`${BASE}/buses`, {
    params: busesParams(probe),
  });
  return res.data.data.items;
}

export async function listBusUsage(): Promise<BusUsage[]> {
  const res = await api.get<ListEnvelope<BusUsage>>(`${BASE}/buses/usage`);
  return res.data.data.items;
}

/** One page of a day's trips: the filters must carry `page`, which makes the API answer with pagination. */
export async function listTrips(filters: TripFilters & { page: number }): Promise<TripPage> {
  const params = Object.fromEntries(
    Object.entries(filters).filter(([, v]) => v !== undefined && v !== ""),
  );
  const res = await api.get<PageEnvelope<AdminTrip>>(`${BASE}/trips`, { params });
  const { items, pagination } = res.data.data;
  return { items, pagination };
}

export async function createTrip(input: CreateTripInput): Promise<AdminTrip> {
  const res = await api.post<ItemEnvelope<AdminTrip>>(`${BASE}/trips`, input);
  return res.data.data.item;
}

function tripPath(id: string): string {
  return `${BASE}/trips/${encodeURIComponent(id)}`;
}

export async function getTrip(id: string): Promise<TripOpsView> {
  const res = await api.get<ItemEnvelope<TripOpsView>>(tripPath(id));
  return res.data.data.item;
}

export async function editTrip(id: string, input: EditTripInput): Promise<TripOpsView> {
  const res = await api.patch<ItemEnvelope<TripOpsView>>(tripPath(id), input);
  return res.data.data.item;
}

export async function setBookingOpen(id: string, open: boolean): Promise<TripOpsView> {
  const res = await api.post<ItemEnvelope<TripOpsView>>(`${tripPath(id)}/booking`, { open });
  return res.data.data.item;
}

/** Admin and covering Staff share this route (not under `/admin`). */
export async function setTripStatus(id: string, to: TripStep): Promise<TripOpsView> {
  const res = await api.post<ItemEnvelope<TripOpsView>>(
    `/api/v1/trips/${encodeURIComponent(id)}/status`,
    { to },
  );
  return res.data.data.item;
}

export async function getCancelPreview(id: string): Promise<CancelPreview> {
  const res = await api.get<ItemEnvelope<CancelPreview>>(`${tripPath(id)}/cancel-preview`);
  return res.data.data.item;
}

export async function cancelTrip(id: string): Promise<TripOpsView> {
  const res = await api.post<ItemEnvelope<TripOpsView>>(`${tripPath(id)}/cancel`);
  return res.data.data.item;
}

/** Answers 204. */
export async function deleteTrip(id: string): Promise<void> {
  await api.delete(tripPath(id));
}

export async function getTripSeats(id: string): Promise<AdminSeatMap> {
  const res = await api.get<ItemEnvelope<AdminSeatMap>>(`${tripPath(id)}/seats`);
  return res.data.data.item;
}

/** All or nothing: a seat a customer holds or booked answers 409 `SEATS_UNAVAILABLE`. */
export async function blockSeats(id: string, seatNos: string[]): Promise<AdminSeatMap> {
  const body: SeatNosInput = { seatNos };
  const res = await api.post<ItemEnvelope<AdminSeatMap>>(`${tripPath(id)}/seats/block`, body);
  return res.data.data.item;
}

export async function unblockSeats(id: string, seatNos: string[]): Promise<AdminSeatMap> {
  const body: SeatNosInput = { seatNos };
  const res = await api.post<ItemEnvelope<AdminSeatMap>>(`${tripPath(id)}/seats/unblock`, body);
  return res.data.data.item;
}
