import { describe, expect, it } from "vitest";
import type { BookingFilters } from "./filters";
import {
  pushRequest,
  reconcilePending,
  resolveBase,
  searchOnUrlChange,
  type PendingFilters,
} from "./overlap";

const EMPTY: BookingFilters = {
  q: "",
  status: null,
  paymentStatus: null,
  tripId: null,
  from: null,
  to: null,
  page: 1,
};

/** What the page does on a change: build on the resolved base, then remember the request. */
function request(
  props: BookingFilters,
  pending: PendingFilters | null,
  change: Partial<BookingFilters>,
): { next: BookingFilters; pending: PendingFilters } {
  const { base, pending: kept } = resolveBase(props, pending);
  const next = { ...base, ...change, page: 1 };
  return { next, pending: pushRequest(kept, props, next) };
}

describe("searchOnUrlChange", () => {
  it("keeps what was typed while the search it sent was in flight", () => {
    // "som" was sent; "c" was typed before the navigation committed.
    expect(searchOnUrlChange({ text: "somc", sent: ["som"] }, "som")).toEqual({
      text: "somc",
      sent: [],
    });
  });

  it("keeps the text when an earlier of several sent searches commits", () => {
    expect(searchOnUrlChange({ text: "somch", sent: ["som", "somc"] }, "som")).toEqual({
      text: "somch",
      sent: ["somc"],
    });
  });

  it("takes the URL's value when it moved to something this box did not send", () => {
    expect(searchOnUrlChange({ text: "somc", sent: ["som"] }, "")).toEqual({ text: "", sent: [] });
    expect(searchOnUrlChange({ text: "abc", sent: [] }, "xyz")).toEqual({ text: "xyz", sent: [] });
  });

  it("keeps the text when it already reads as the URL's value", () => {
    expect(searchOnUrlChange({ text: " abc ", sent: [] }, "abc")).toEqual({
      text: " abc ",
      sent: [],
    });
  });
});

describe("resolveBase", () => {
  it("uses the props when nothing is in flight", () => {
    expect(resolveBase(EMPTY, null)).toEqual({ base: EMPTY, pending: null });
  });

  it("case A: a status picked while the search is in flight keeps the search", () => {
    const first = request(EMPTY, null, { q: "abc" });
    const second = request(EMPTY, first.pending, { status: "confirmed" });
    expect(second.next).toEqual({ ...EMPTY, q: "abc", status: "confirmed" });
  });

  it("case B: a search fired while the status is in flight keeps the status", () => {
    const first = request(EMPTY, null, { status: "confirmed" });
    const second = request(EMPTY, first.pending, { q: "abc" });
    expect(second.next).toEqual({ ...EMPTY, status: "confirmed", q: "abc" });
  });

  it("case C: the sheet's apply (no q) keeps a search that fired just before", () => {
    const first = request(EMPTY, null, { q: "abc" });
    const applied = request(EMPTY, first.pending, {
      status: "expired",
      paymentStatus: "refund_required",
      tripId: null,
      from: "2026-12-12",
      to: null,
    });
    expect(applied.next).toEqual({
      ...EMPTY,
      q: "abc",
      status: "expired",
      paymentStatus: "refund_required",
      from: "2026-12-12",
    });
  });

  it("keeps building on the latest request when an earlier one commits first", () => {
    const a = request(EMPTY, null, { q: "abc" });
    const b = request(EMPTY, a.pending, { status: "confirmed" });
    // The props caught up with the first request only.
    const c = request(a.next, b.pending, { paymentStatus: "failed" });
    expect(c.next).toEqual({ ...EMPTY, q: "abc", status: "confirmed", paymentStatus: "failed" });
  });

  it("drops the pending request once the props match it", () => {
    const a = request(EMPTY, null, { q: "abc" });
    expect(resolveBase(a.next, a.pending)).toEqual({ base: a.next, pending: null });
  });

  it("follows the props when the URL moved elsewhere (back/forward)", () => {
    const a = request(EMPTY, null, { q: "abc" });
    const elsewhere = { ...EMPTY, status: "cancelled" as const };
    expect(resolveBase(elsewhere, a.pending)).toEqual({ base: elsewhere, pending: null });
  });
});

describe("reconcilePending (run on every props change)", () => {
  it("clears once the props catch up with the latest request", () => {
    const a = request(EMPTY, null, { q: "abc" });
    expect(reconcilePending(a.next, a.pending)).toBeNull();
  });

  it("keeps waiting while the props still show the state before the requests", () => {
    const a = request(EMPTY, null, { q: "abc" });
    expect(reconcilePending(EMPTY, a.pending)).toEqual(a.pending);
  });

  it("moves past an earlier request that committed, keeping the later ones", () => {
    const a = request(EMPTY, null, { q: "abc" });
    const b = request(EMPTY, a.pending, { status: "confirmed" });
    expect(reconcilePending(a.next, b.pending)).toEqual({ origin: a.next, requests: [b.next] });
  });

  it("drops requests the props match none of (the URL moved elsewhere)", () => {
    const a = request(EMPTY, null, { q: "abc" });
    expect(reconcilePending({ ...EMPTY, status: "expired" }, a.pending)).toBeNull();
  });

  it("Back after a committed search: the next change builds on the props, with no q", () => {
    const a = request(EMPTY, null, { q: "abc" });
    // The search commits, then the admin presses Back.
    const afterCommit = reconcilePending(a.next, a.pending);
    const afterBack = reconcilePending(EMPTY, afterCommit);
    const picked = request(EMPTY, afterBack, { status: "confirmed" });
    expect(picked.next).toEqual({ ...EMPTY, status: "confirmed" });
  });

  it("a change reverted before it commits stays reverted once it lands", () => {
    const x = request(EMPTY, null, { status: "confirmed" });
    const back = request(EMPTY, x.pending, { status: null });
    expect(back.next).toEqual(EMPTY);
    // The first request lands, the revert is still on its way.
    const landed = reconcilePending(x.next, back.pending);
    const next = request(x.next, landed, { paymentStatus: "failed" });
    expect(next.next).toEqual({ ...EMPTY, paymentStatus: "failed" });
  });
});
