import { QueryClient } from "@tanstack/react-query";
import { describe, expect, it, vi } from "vitest";
import { bookingKeys } from "@/hooks/use-current-booking";
import { holdKeys } from "@/hooks/use-current-hold";
import type { Booking, BookingSnapshot, Payment, PaymentStatus } from "@/types/booking";
import type { HoldSnapshot } from "@/types/hold";
import { bookingFixture, holdFixture, summaryFixture } from "../utils/test-fixtures";
import {
  applyCancellationResult,
  applyCreatedBooking,
  bookingListRefetchInterval,
  bookingRefetchInterval,
  currentBookingSync,
  syncCurrentBooking,
} from "./use-bookings";

vi.mock("@/service/api", () => ({ api: {} }));

function seeded(): QueryClient {
  const queryClient = new QueryClient();
  queryClient.setQueryData<HoldSnapshot>(holdKeys.current(), {
    hold: holdFixture("T1"),
    receivedAt: 1,
  });
  queryClient.setQueryData<BookingSnapshot>(bookingKeys.current(), {
    booking: null,
    receivedAt: 1,
  });
  return queryClient;
}

describe("applyCreatedBooking", () => {
  it("makes a pending booking current and clears the hold", async () => {
    const queryClient = seeded();
    const booking = bookingFixture();
    await applyCreatedBooking(queryClient, booking, 5);
    expect(queryClient.getQueryData(bookingKeys.current())).toEqual({ booking, receivedAt: 5 });
    expect(queryClient.getQueryData(holdKeys.current())).toEqual({ hold: null, receivedAt: 5 });
    expect(queryClient.getQueryData(bookingKeys.detail(booking.id))).toEqual(booking);
  });

  it.each(["cancelled", "expired"] as const)(
    "refetches instead of writing a %s booking as current",
    async (status) => {
      const queryClient = seeded();
      const booking = { ...bookingFixture(), status };
      await applyCreatedBooking(queryClient, booking, 5);
      expect(queryClient.getQueryState(bookingKeys.current())?.isInvalidated).toBe(true);
      expect(queryClient.getQueryState(holdKeys.current())?.isInvalidated).toBe(true);
      // Nothing guessed: the cached values stay until the refetch lands.
      expect(queryClient.getQueryData(bookingKeys.current())).toEqual({
        booking: null,
        receivedAt: 1,
      });
      expect(queryClient.getQueryData<HoldSnapshot>(holdKeys.current())?.hold?.id).toBe("H1");
      expect(queryClient.getQueryData(bookingKeys.detail(booking.id))).toEqual(booking);
    },
  );
});

describe("bookingRefetchInterval", () => {
  const expiredLate: Booking = {
    ...bookingFixture(),
    status: "expired",
    payments: [
      {
        id: "P1",
        status: "expired",
        amount: "1100.00",
        failureReason: null,
        createdAt: "2026-12-02T18:31:00Z",
        resolvedAt: null,
      },
    ],
  };
  // serverTime 18:30:00Z received at device time 1000: server now = 18:30:00Z + (now - 1000).
  const at = (data: Booking, opts: { awaiting?: boolean; lateResult?: boolean }, nowMs: number) =>
    bookingRefetchInterval(data, opts, 1000, nowMs);

  it("keeps polling an awaiting booking when asked", () => {
    const awaiting = {
      ...bookingFixture(),
      payments: expiredLate.payments.map((p) => ({ ...p, status: "pending" as const })),
    };
    expect(at(awaiting, { awaiting: true }, 1000)).toBe(1000);
    expect(at(awaiting, {}, 1000)).toBe(false);
  });

  it("keeps polling a pending booking whose latest attempt already succeeded", () => {
    const midConfirm = {
      ...bookingFixture(),
      payments: expiredLate.payments.map((p) => ({ ...p, status: "succeeded" as const })),
    };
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

describe("currentBookingSync", () => {
  const attempt = (id: string, status: PaymentStatus): Payment => ({
    id,
    status,
    amount: "1100.00",
    failureReason: null,
    createdAt: "2026-12-02T18:31:00Z",
    resolvedAt: null,
  });
  const current = (booking: Booking | null): BookingSnapshot => ({ booking, receivedAt: 1 });
  const waiting = { ...bookingFixture(), payments: [attempt("P1", "pending")] };

  it("clears the current booking once this booking is no longer pending", () => {
    for (const status of ["confirmed", "expired", "cancelled"] as const) {
      expect(currentBookingSync(current(waiting), { ...waiting, status })).toBe("clear");
    }
  });

  it("refetches when the latest attempt moved on while the booking stays pending", () => {
    expect(
      currentBookingSync(current(waiting), {
        ...waiting,
        payments: [attempt("P1", "failed")],
      }),
    ).toBe("refetch");
    expect(currentBookingSync(current(bookingFixture()), waiting)).toBe("refetch");
  });

  it("leaves the cache alone when it agrees, holds another booking, or none", () => {
    expect(currentBookingSync(current(waiting), waiting)).toBeNull();
    expect(
      currentBookingSync(current({ ...waiting, id: "B2" }), { ...waiting, status: "confirmed" }),
    ).toBeNull();
    expect(currentBookingSync(current(null), { ...waiting, status: "confirmed" })).toBeNull();
    expect(currentBookingSync(undefined, { ...waiting, status: "confirmed" })).toBeNull();
  });
});

describe("syncCurrentBooking", () => {
  it("writes no current booking and refetches it once this booking is confirmed", async () => {
    const queryClient = new QueryClient();
    queryClient.setQueryData<BookingSnapshot>(bookingKeys.current(), {
      booking: bookingFixture(),
      receivedAt: 1,
    });
    await syncCurrentBooking(queryClient, { ...bookingFixture(), status: "confirmed" }, 5);
    expect(queryClient.getQueryData(bookingKeys.current())).toEqual({
      booking: null,
      receivedAt: 5,
    });
    expect(queryClient.getQueryState(bookingKeys.current())?.isInvalidated).toBe(true);
  });

  it("only refetches when the booking is still pending with a newer attempt", async () => {
    const queryClient = new QueryClient();
    const cached = { booking: bookingFixture(), receivedAt: 1 };
    queryClient.setQueryData<BookingSnapshot>(bookingKeys.current(), cached);
    const fetched: Booking = {
      ...bookingFixture(),
      payments: [
        {
          id: "P1",
          status: "pending",
          amount: "1100.00",
          failureReason: null,
          createdAt: "2026-12-02T18:31:00Z",
          resolvedAt: null,
        },
      ],
    };
    await syncCurrentBooking(queryClient, fetched, 5);
    expect(queryClient.getQueryData(bookingKeys.current())).toEqual(cached);
    expect(queryClient.getQueryState(bookingKeys.current())?.isInvalidated).toBe(true);
  });

  it("does nothing when the cache agrees", async () => {
    const queryClient = new QueryClient();
    queryClient.setQueryData<BookingSnapshot>(bookingKeys.current(), {
      booking: bookingFixture(),
      receivedAt: 1,
    });
    await syncCurrentBooking(queryClient, bookingFixture(), 5);
    expect(queryClient.getQueryState(bookingKeys.current())?.isInvalidated).toBe(false);
  });
});

describe("applyCancellationResult", () => {
  it("stores the booking and refetches the lists and the current booking", async () => {
    const queryClient = seeded();
    queryClient.setQueryData(bookingKeys.list("upcoming"), { pages: [], pageParams: [] });
    const booking = { ...bookingFixture(), status: "cancelled" as const };
    await applyCancellationResult(queryClient, booking.id, booking);
    expect(queryClient.getQueryData(bookingKeys.detail(booking.id))).toEqual(booking);
    expect(queryClient.getQueryState(bookingKeys.list("upcoming"))?.isInvalidated).toBe(true);
    expect(queryClient.getQueryState(bookingKeys.current())?.isInvalidated).toBe(true);
  });
});
