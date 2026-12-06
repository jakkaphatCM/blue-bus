import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Booking } from "@/types/booking";
import { createBooking, downloadTicketsPdf, fetchBooking, listBookings } from "./bookings-api";

const { post, get } = vi.hoisted(() => ({ post: vi.fn(), get: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { post, get } }));

const booking = { id: "B1", reference: "ZVE4MJ" } as Booking;
const envelope = { data: { apiVersion: "1.0.0", data: { kind: "booking", item: booking } } };
const body = { holdId: "H1", contact: { phone: "0812345678", email: "a@b.co" }, passengers: [] };

beforeEach(() => {
  post.mockReset();
  get.mockReset();
});

describe("bookings api", () => {
  it("reports a 201 as created", async () => {
    post.mockResolvedValue({ status: 201, ...envelope });
    await expect(createBooking(body)).resolves.toEqual({ booking, created: true });
    expect(post).toHaveBeenCalledWith("/api/v1/bookings", body);
  });

  it("reports a 200 as the existing booking", async () => {
    post.mockResolvedValue({ status: 200, ...envelope });
    await expect(createBooking(body)).resolves.toEqual({ booking, created: false });
  });

  it("fetches a booking by id", async () => {
    get.mockResolvedValue(envelope);
    await expect(fetchBooking("B 1")).resolves.toEqual(booking);
    expect(get).toHaveBeenCalledWith("/api/v1/bookings/B%201");
  });

  it("downloads the tickets pdf as a blob in the given language", async () => {
    const blob = new Blob(["%PDF"], { type: "application/pdf" });
    get.mockResolvedValue({ data: blob });
    await expect(downloadTicketsPdf("B 1", "en")).resolves.toBe(blob);
    expect(get).toHaveBeenCalledWith("/api/v1/bookings/B%201/tickets.pdf", {
      params: { lang: "en" },
      responseType: "blob",
    });
  });

  it("lists a tab page and exposes the next page", async () => {
    const items = [{ id: "B1" }];
    get.mockResolvedValue({
      data: {
        apiVersion: "1.0.0",
        data: { kind: "booking.summary", items, pagination: { nextPage: 3 } },
      },
    });
    const page = await listBookings("history", 2);
    expect(page).toMatchObject({ items, nextPage: 3 });
    expect(typeof page.receivedAt).toBe("number");
    expect(get).toHaveBeenCalledWith("/api/v1/bookings", {
      params: { tab: "history", page: 2, perPage: 10 },
    });
  });

  it("has no next page on the last one", async () => {
    get.mockResolvedValue({
      data: { data: { items: [], pagination: { nextPage: null } } },
    });
    await expect(listBookings("upcoming", 1)).resolves.toMatchObject({ nextPage: null });
  });
});
