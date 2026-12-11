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
 * The pending requests as of these props; call it on every props change (and
 * before building a change). Props equal to the state the requests were sent
 * from: still waiting (this also covers a change reverted before it landed).
 * Props equal to the latest request: caught up, nothing pending. Props equal
 * to an earlier request: that one landed, the later ones are still on their
 * way. Anything else: the URL moved elsewhere (back/forward), drop them all.
 */
export function reconcilePending(
  props: BookingFilters,
  pending: PendingFilters | null,
): PendingFilters | null {
  if (pending === null) return null;
  if (sameFilters(props, pending.origin)) return pending;
  const at = pending.requests.findLastIndex((r) => sameFilters(r, props));
  if (at < 0 || at === pending.requests.length - 1) return null;
  return { origin: props, requests: pending.requests.slice(at + 1) };
}

/** What the next change builds on: the latest request still pending, else the props. */
export function resolveBase(
  props: BookingFilters,
  pending: PendingFilters | null,
): { base: BookingFilters; pending: PendingFilters | null } {
  const kept = reconcilePending(props, pending);
  const latest = kept?.requests[kept.requests.length - 1];
  return { base: latest ?? props, pending: latest ? kept : null };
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
