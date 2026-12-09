import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Booking } from "@/types/booking";
import {
  downloadTicketsPdf,
  fetchBooking,
  listBookings,
  requestCancellation,
  withdrawCancellationRequest,
} from "./bookings-api";

const { post, get, del } = vi.hoisted(() => ({
  post: vi.fn(),
  get: vi.fn(),
  del: vi.fn(),
}));
vi.mock("@/service/api", () => ({ api: { post, get, delete: del } }));

const booking = { id: "B1", reference: "ZVE4MJ" } as Booking;
const envelope = { data: { apiVersion: "1.0.0", data: { kind: "booking", item: booking } } };

beforeEach(() => {
  post.mockReset();
  get.mockReset();
  del.mockReset();
});

describe("bookings api", () => {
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

describe("cancellation api", () => {
  it("sends a cancellation request", async () => {
    post.mockResolvedValue(envelope);
    const body = { reason: "other" as const, note: "why" };
    await expect(requestCancellation("B1", body)).resolves.toEqual(booking);
    expect(post).toHaveBeenCalledWith("/api/v1/bookings/B1/cancellation-request", body);
  });

  it("withdraws the request", async () => {
    del.mockResolvedValue(envelope);
    await expect(withdrawCancellationRequest("B1")).resolves.toEqual(booking);
    expect(del).toHaveBeenCalledWith("/api/v1/bookings/B1/cancellation-request");
  });
});
