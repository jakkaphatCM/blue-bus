import { beforeEach, describe, expect, it, vi } from "vitest";

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
vi.mock("@/service/api", () => ({ api: { get, post } }));

import {
  cancelBooking,
  downloadTicketsPdf,
  fetchBooking,
  fetchBookings,
  fetchTripsForDay,
} from "./bookings-api";

beforeEach(() => {
  get.mockReset();
  post.mockReset();
});

describe("bookings api", () => {
  it("lists with the filters as query params and perPage 20", async () => {
    get.mockResolvedValue({ data: { data: { items: [], pagination: { total: 0 } } } });
    await fetchBookings({
      q: "สมชาย",
      status: "confirmed",
      paymentStatus: null,
      tripId: null,
      from: "2026-12-12",
      to: null,
      page: 2,
    });
    expect(get).toHaveBeenCalledWith("/api/v1/admin/bookings", {
      params: { q: "สมชาย", status: "confirmed", from: "2026-12-12", page: "2", perPage: 20 },
    });
  });

  it("reads one booking by an encoded id", async () => {
    get.mockResolvedValue({ data: { data: { item: { id: "a/b" } } } });
    const item = await fetchBooking("a/b");
    expect(get).toHaveBeenCalledWith("/api/v1/admin/bookings/a%2Fb");
    expect(item).toEqual({ id: "a/b" });
  });

  it("cancels with the note in the body", async () => {
    post.mockResolvedValue({ data: { data: { item: { id: "b1" } } } });
    await cancelBooking("b1", "โทรแจ้ง");
    expect(post).toHaveBeenCalledWith("/api/v1/admin/bookings/b1/cancel", { note: "โทรแจ้ง" });
  });

  it("loads a day's trips", async () => {
    get.mockResolvedValue({ data: { data: { items: [{ id: "t1" }] } } });
    expect(await fetchTripsForDay("2026-12-12")).toEqual([{ id: "t1" }]);
    expect(get).toHaveBeenCalledWith("/api/v1/admin/trips", { params: { date: "2026-12-12" } });
  });

  it("downloads the tickets as a blob", async () => {
    const blob = new Blob(["pdf"]);
    get.mockResolvedValue({ data: blob });
    expect(await downloadTicketsPdf("b1", "th")).toBe(blob);
    expect(get).toHaveBeenCalledWith("/api/v1/bookings/b1/tickets.pdf", {
      params: { lang: "th" },
      responseType: "blob",
    });
  });
});
