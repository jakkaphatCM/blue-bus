import { QueryClient } from "@tanstack/react-query";
import { describe, expect, it, vi } from "vitest";
import { orderKeys } from "@/hooks/use-current-order";
import { bookingKeys } from "@/lib/booking-keys";
import type { Booking } from "@/types/booking";
import type { OrderSnapshot } from "@/types/order";
import { bookingFixture, orderFixture, summaryFixture } from "../utils/test-fixtures";
import {
  applyCancellationResult,
  bookingListRefetchInterval,
  bookingRefetchInterval,
} from "./use-bookings";

vi.mock("@/service/api", () => ({ api: {} }));

describe("bookingRefetchInterval", () => {
  const expiredLate: Booking = {
    ...bookingFixture(),
    status: "expired",
    latestPaymentStatus: "expired",
    paymentStatus: "expired",
  };
  // serverTime 18:30:00Z received at device time 1000: server now = 18:30:00Z + (now - 1000).
  const at = (data: Booking, opts: { awaiting?: boolean; lateResult?: boolean }, nowMs: number) =>
    bookingRefetchInterval(data, opts, 1000, nowMs);

  it("keeps polling a booking whose order's latest attempt is pending, when asked", () => {
    const awaiting: Booking = { ...bookingFixture(), latestPaymentStatus: "pending" };
    expect(at(awaiting, { awaiting: true }, 1000)).toBe(1000);
    expect(at(awaiting, {}, 1000)).toBe(false);
  });

  it("keeps polling a pending booking whose latest attempt already succeeded", () => {
    const midConfirm: Booking = { ...bookingFixture(), latestPaymentStatus: "succeeded" };
    expect(at(midConfirm, { awaiting: true }, 1000)).toBe(1000);
    expect(at({ ...midConfirm, status: "confirmed" }, { awaiting: true }, 1000)).toBe(false);
  });

  it("polls an expired booking with a dead pending attempt inside the late window", () => {
    expect(at(expiredLate, { lateResult: true }, 1000)).toBe(1000);
    expect(at(expiredLate, {}, 1000)).toBe(false);
  });

  it("stops once the window after the deadline has passed", () => {
    // 18:40:00Z deadline is 10 minutes after serverTime; window ends 30s later.
    expect(at(expiredLate, { lateResult: true }, 1000 + 600_000 + 29_000)).toBe(1000);
    expect(at(expiredLate, { lateResult: true }, 1000 + 600_000 + 31_000)).toBe(false);
  });

  it("does not poll without data", () => {
    expect(bookingRefetchInterval(undefined, { awaiting: true, lateResult: true }, 0, 0)).toBe(
      false,
    );
  });
});

describe("bookingListRefetchInterval", () => {
  const page = (items: ReturnType<typeof summaryFixture>[]) => ({ items, receivedAt: 1 });

  it("polls while any listed booking awaits its payment result", () => {
    const data = {
      pages: [
        page([summaryFixture({ id: "A", status: "confirmed" })]),
        page([summaryFixture({ id: "B", latestPaymentStatus: "pending" })]),
      ],
    };
    expect(bookingListRefetchInterval(data)).toBe(1000);
  });

  it("does not poll when nothing awaits a result or there is no data", () => {
    expect(bookingListRefetchInterval(undefined)).toBe(false);
    expect(
      bookingListRefetchInterval({
        pages: [page([summaryFixture(), summaryFixture({ id: "C", status: "expired" })])],
      }),
    ).toBe(false);
  });
});

describe("applyCancellationResult", () => {
  it("stores the booking and refetches the lists, not the current order", async () => {
    const queryClient = new QueryClient();
    queryClient.setQueryData<OrderSnapshot>(orderKeys.current(), {
      order: orderFixture(),
      receivedAt: 1,
    });
    queryClient.setQueryData(bookingKeys.list("upcoming"), { pages: [], pageParams: [] });
    const booking = { ...bookingFixture(), status: "cancelled" as const };
    await applyCancellationResult(queryClient, booking.id, booking);
    expect(queryClient.getQueryData(bookingKeys.detail(booking.id))).toEqual(booking);
    expect(queryClient.getQueryState(bookingKeys.list("upcoming"))?.isInvalidated).toBe(true);
    expect(queryClient.getQueryState(orderKeys.current())?.isInvalidated).toBe(false);
  });
});
