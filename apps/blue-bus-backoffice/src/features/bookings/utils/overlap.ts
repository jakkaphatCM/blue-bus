import { normalizeSearch, type BookingFilters } from "./filters";

/*
 * A change replaces the URL, but the page's props (and the search box's
 * `value`) only catch up when the server navigation commits. These rules keep
 * changes made in between from undoing each other.
 */

/** The search box between a send and the URL catching up. */
export interface SearchState {
  text: string;
  /** Searches this box sent that the URL has not shown yet, oldest first. */
  sent: readonly string[];
}

/**
 * The URL's search became `value`. If this box sent it, keep what was typed
 * since (and forget it and anything sent before it); if it reads the same,
 * keep the text; otherwise the URL moved elsewhere (a clear, back/forward):
 * show it.
 */
export function searchOnUrlChange(state: SearchState, value: string): SearchState {
  const at = state.sent.lastIndexOf(value);
  if (at >= 0) return { text: state.text, sent: state.sent.slice(at + 1) };
  if (normalizeSearch(state.text) === value) return { text: state.text, sent: [] };
  return { text: value, sent: [] };
}

/** Filter changes sent but not yet in the props. */
export interface PendingFilters {
  /** The props when the first of them was sent. */
  origin: BookingFilters;
  /** Every request since, oldest first; never empty. */
  requests: readonly BookingFilters[];
}

export function sameFilters(a: BookingFilters, b: BookingFilters): boolean {
  return (
    a.q === b.q &&
    a.status === b.status &&
    a.paymentStatus === b.paymentStatus &&
    a.tripId === b.tripId &&
    a.from === b.from &&
    a.to === b.to &&
    a.page === b.page
  );
}

/**
 * What the next change builds on. While the props still show the state
 * before the latest request (or an earlier request), that latest request;
 * once they show it, or show something else entirely, the props.
 */
export function resolveBase(
  props: BookingFilters,
  pending: PendingFilters | null,
): { base: BookingFilters; pending: PendingFilters | null } {
  if (pending === null) return { base: props, pending: null };
  const latest = pending.requests[pending.requests.length - 1] ?? props;
  if (sameFilters(props, latest)) return { base: props, pending: null };
  const inFlight =
    sameFilters(props, pending.origin) || pending.requests.some((r) => sameFilters(r, props));
  return inFlight ? { base: latest, pending } : { base: props, pending: null };
}

/** Remember a request just sent (`pending` as `resolveBase` returned it). */
export function pushRequest(
  pending: PendingFilters | null,
  props: BookingFilters,
  next: BookingFilters,
): PendingFilters {
  return pending === null
    ? { origin: props, requests: [next] }
    : { origin: pending.origin, requests: [...pending.requests, next] };
}
