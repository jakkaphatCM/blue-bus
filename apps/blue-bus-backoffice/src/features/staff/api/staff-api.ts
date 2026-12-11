import { api } from "@/service/api";
import type { ItemEnvelope, PageEnvelope } from "@/types/api";
import type {
  CreateStaffInput,
  HomeStation,
  PickerTrip,
  StaffMember,
  StaffPage,
  StaffPreset,
  StaffStatus,
  StaffTripScope,
  StationOption,
  TripAssignment,
  TripAssignmentPage,
  UpdateStaffInput,
} from "../types";

export const STAFF_PER_PAGE = 10;

const BASE = "/api/v1/admin/staff";

function staffPath(id: string): string {
  return `${BASE}/${encodeURIComponent(id)}`;
}

export async function listStaff(status: StaffStatus, page: number): Promise<StaffPage> {
  const res = await api.get<PageEnvelope<StaffMember>>(BASE, {
    params: { status, page, perPage: STAFF_PER_PAGE },
  });
  const { items, pagination } = res.data.data;
  return { items, nextPage: pagination.nextPage };
}

export async function fetchStaff(id: string): Promise<StaffMember> {
  const res = await api.get<ItemEnvelope<StaffMember>>(staffPath(id));
  return res.data.data.item;
}

export async function createStaff(input: CreateStaffInput): Promise<StaffMember> {
  const res = await api.post<ItemEnvelope<StaffMember>>(BASE, input);
  return res.data.data.item;
}

export async function updateStaff(id: string, input: UpdateStaffInput): Promise<StaffMember> {
  const res = await api.patch<ItemEnvelope<StaffMember>>(staffPath(id), input);
  return res.data.data.item;
}

export function updateStaffPreset(id: string, preset: StaffPreset): Promise<StaffMember> {
  return updateStaff(id, { preset });
}

export async function deactivateStaff(id: string): Promise<StaffMember> {
  const res = await api.post<ItemEnvelope<StaffMember>>(`${staffPath(id)}/deactivate`);
  return res.data.data.item;
}

export async function activateStaff(id: string): Promise<StaffMember> {
  const res = await api.post<ItemEnvelope<StaffMember>>(`${staffPath(id)}/activate`);
  return res.data.data.item;
}

export async function setStaffPassword(id: string, password: string): Promise<StaffMember> {
  const res = await api.post<ItemEnvelope<StaffMember>>(`${staffPath(id)}/password`, { password });
  return res.data.data.item;
}

export async function addHomeStation(staffId: string, stationId: string): Promise<HomeStation> {
  const res = await api.put<ItemEnvelope<HomeStation>>(
    `${staffPath(staffId)}/stations/${encodeURIComponent(stationId)}`,
  );
  return res.data.data.item;
}

export async function removeHomeStation(staffId: string, stationId: string): Promise<void> {
  await api.delete(`${staffPath(staffId)}/stations/${encodeURIComponent(stationId)}`);
}

export async function listStaffTrips(
  staffId: string,
  scope: StaffTripScope,
  page: number,
): Promise<TripAssignmentPage> {
  const res = await api.get<PageEnvelope<TripAssignment>>(`${staffPath(staffId)}/trips`, {
    params: { scope, page, perPage: STAFF_PER_PAGE },
  });
  const { items, pagination } = res.data.data;
  return { items, nextPage: pagination.nextPage, total: pagination.total };
}

export async function assignTrip(staffId: string, tripId: string): Promise<TripAssignment> {
  const res = await api.put<ItemEnvelope<TripAssignment>>(
    `${staffPath(staffId)}/trips/${encodeURIComponent(tripId)}`,
  );
  return res.data.data.item;
}

export async function unassignTrip(staffId: string, tripId: string): Promise<void> {
  await api.delete(`${staffPath(staffId)}/trips/${encodeURIComponent(tripId)}`);
}

/** The trips departing on `date` (YYYY-MM-DD, Bangkok), flagged for this staff member. */
export async function listTripsForDay(date: string, staffId: string): Promise<PickerTrip[]> {
  const res = await api.get<{ data: { items: PickerTrip[] } }>("/api/v1/admin/trips", {
    params: { date, staffId },
  });
  return res.data.data.items;
}

export async function listStations(): Promise<StationOption[]> {
  const res = await api.get<{ data: { items: StationOption[] } }>("/api/v1/stations");
  return res.data.data.items;
}
