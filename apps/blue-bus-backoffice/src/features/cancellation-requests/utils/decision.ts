import type { ApiError } from "@/lib/api-error";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

/** Block reasons the backoffice explains in the queue's stale notice. */
export type StaleReason = "checked_in" | "departed";

const STALE_REASONS = new Set<string>(["checked_in", "departed"]);

function staleReason(value: unknown): StaleReason | null {
  return typeof value === "string" && STALE_REASONS.has(value) ? (value as StaleReason) : null;
}

export type DecisionOutcome =
  /** The request changed under the admin: back to the queue with the A5 notice. */
  | { kind: "stale"; reason: StaleReason | null }
  /** The request does not exist (any more): the detail page's not-found state. */
  | { kind: "gone" }
  /** The server refused the reject note: shown under the textarea. */
  | { kind: "note"; code: string }
  /** Anything else: a message in the open dialog. */
  | { kind: "message"; code: string };

/** What an approve or reject failure does to the page. */
export function decisionOutcome(error: ApiError): DecisionOutcome {
  if (error.status === 409) {
    const reason =
      error.code === "CANCELLATION_NOT_ALLOWED"
        ? staleReason(error.fields[0]?.params?.reason)
        : null;
    return { kind: "stale", reason };
  }
  if (error.status === 404) return { kind: "gone" };
  const note = error.fields.find((f) => f.field === "note");
  if (error.code === "VALIDATION_FAILED" && note) return { kind: "note", code: note.code };
  return { kind: "message", code: error.code };
}

/** How a decision dialog hands back to the page. */
export type DecisionExit = { kind: "done" } | Extract<DecisionOutcome, { kind: "stale" | "gone" }>;

const QUEUE = "/admin/cancellations";

/** The pending queue carrying the stale notice for `reference`. */
export function staleQueueHref(reference: string, reason: StaleReason | null): string {
  const params = new URLSearchParams({ stale: reference });
  if (reason) params.set("reason", reason);
  return `${QUEUE}?${params.toString()}`;
}

export interface StaleNotice {
  reference: string;
  reason: StaleReason | null;
}

// Booking references are 6 characters (bookings.reference char(6)).
const REFERENCE = /^[A-Z0-9]{6}$/;

/** The queue's `?stale=&reason=`; anything that is not a reference is ignored, never echoed. */
export function parseStaleNotice(params: {
  stale?: SearchParamValue;
  reason?: SearchParamValue;
}): StaleNotice | null {
  const reference = firstParam(params.stale);
  if (!reference || !REFERENCE.test(reference)) return null;
  return { reference, reason: staleReason(firstParam(params.reason)) };
}

/** Length of the reject note as the API counts it: code points after trimming. */
export function noteLength(value: string): number {
  // eslint-disable-next-line @typescript-eslint/no-misused-spread -- code points on purpose: the API counts Go runes
  return [...value.trim()].length;
}
