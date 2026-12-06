import { z } from "zod";
import type { CancellationQueueItem, CancellationRequestStatus } from "../types";

const HOUR_MS = 3_600_000;

export interface DepartureUrgency {
  /** Under 24 hours away: shown in orange. */
  soon: boolean;
  label: { unit: "hours" | "days"; value: number };
}

/** "อีก N ชม." under 24h, "อีก N วัน" from 24h (whole units, rounded down). */
export function departureUrgency(
  firstDeparture: string,
  serverTime: string | null | undefined,
): DepartureUrgency {
  const diff = Date.parse(firstDeparture) - Date.parse(serverTime ?? "");
  // No server time (an empty page has no item to carry it): no urgency to show.
  if (Number.isNaN(diff)) return { soon: false, label: { unit: "days", value: 0 } };
  const hours = Math.max(0, diff / HOUR_MS);
  if (hours < 24) return { soon: true, label: { unit: "hours", value: Math.floor(hours) } };
  return { soon: false, label: { unit: "days", value: Math.floor(hours / 24) } };
}

/** Earlier requests of the customer: none ("ครั้งแรก") or how many. */
export function historyBadge(previous: number): "first" | { count: number } {
  return previous <= 0 ? "first" : { count: previous };
}

export type DecidedBy = { kind: "customer" } | { kind: "admin"; name: string } | null;

/**
 * Who decided, from the shown status: a withdrawn request was decided by the
 * customer, a lapsed one by nobody; the API's name is null for both.
 */
export function decidedBy(
  status: CancellationRequestStatus,
  decidedByName: string | null,
): DecidedBy {
  if (status === "withdrawn") return { kind: "customer" };
  if (status === "lapsed" || decidedByName === null) return null;
  return { kind: "admin", name: decidedByName };
}

export const REJECT_NOTE_MAX = 500;

/** Reject note: trimmed, 1 to 500 characters (code points, as the API counts). */
export const rejectNoteSchema = z
  .string()
  .trim()
  .superRefine((value, ctx) => {
    // eslint-disable-next-line @typescript-eslint/no-misused-spread -- code points on purpose: the API counts Go runes
    const length = [...value].length;
    if (length === 0) ctx.addIssue({ code: "custom", message: "REQUIRED" });
    else if (length > REJECT_NOTE_MAX) ctx.addIssue({ code: "custom", message: "TOO_LONG" });
  });

/** Flatten loaded pages; offset paging can repeat a request across pages, so keep the first. */
export function flattenPages(
  pages: readonly { items: CancellationQueueItem[] }[],
): CancellationQueueItem[] {
  const seen = new Set<string>();
  const out: CancellationQueueItem[] = [];
  for (const { items } of pages) {
    for (const item of items) {
      if (seen.has(item.request.id)) continue;
      seen.add(item.request.id);
      out.push(item);
    }
  }
  return out;
}

/**
 * The "เมื่อ" of a decided row: when it was decided, or for a lapsed request
 * (nobody decided) the first departure, the moment it lapsed.
 */
export function decidedAtOf(
  item: Pick<CancellationQueueItem, "request" | "firstLeg">,
): string | null {
  if (item.request.status === "lapsed") return item.firstLeg.trip.departureAt;
  return item.request.decidedAt;
}
