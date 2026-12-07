import type { Manifest, ManifestRow } from "../types";

/** Trim and lowercase; Thai has no case, so names are unaffected. */
export function normalizeQuery(q: string): string {
  return q.trim().toLowerCase();
}

/** Name and booking reference match anywhere; a seat by prefix ("1" finds every seat starting with 1, 10A to 15D as well as 1A to 1D) or exactly. */
export function filterManifest(rows: ManifestRow[], q: string): ManifestRow[] {
  const query = normalizeQuery(q);
  if (query === "") return rows;
  return rows.filter(
    (r) =>
      r.passengerName.toLowerCase().includes(query) ||
      r.seatNo.toLowerCase().startsWith(query) ||
      r.bookingReference.toLowerCase().includes(query),
  );
}

export type CheckInWindow = "open" | "notYet" | "closed" | "cancelled";

/** Judged on the server's clock (`serverTime`), never the device's. */
export function checkInWindow(m: Pick<Manifest, "trip" | "opensAt" | "serverTime">): CheckInWindow {
  if (m.trip.status === "cancelled") return "cancelled";
  if (m.trip.status === "departed" || m.trip.status === "completed") return "closed";
  if (Date.parse(m.serverTime) < Date.parse(m.opensAt)) return "notYet";
  return "open";
}

export function remaining(m: Pick<Manifest, "checkedIn" | "total">): number {
  return Math.max(0, m.total - m.checkedIn);
}
