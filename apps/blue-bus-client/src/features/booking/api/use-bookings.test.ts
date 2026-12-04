import { QueryClient } from "@tanstack/react-query";
import { describe, expect, it, vi } from "vitest";
import { bookingKeys } from "@/hooks/use-current-booking";
import { holdKeys } from "@/hooks/use-current-hold";
import type { Booking, BookingSnapshot, Payment, PaymentStatus } from "@/types/booking";
import type { HoldSnapshot } from "@/types/hold";
import { bookingFixture, holdFixture } from "../utils/test-fixtures";
import {
  applyCreatedBooking,
  awaitingRefetchInterval,
  bookingRefetchInterval,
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

describe("awaitingRefetchInterval", () => {
  const attempt = (status: PaymentStatus): Payment => ({
    id: "P1",
    status,
    amount: "1300.00",
    failureReason: null,
    createdAt: "2026-12-02T18:31:00Z",
    resolvedAt: null,
  });

  it("polls every second while the latest attempt is pending", () => {
    expect(awaitingRefetchInterval({ ...bookingFixture(), payments: [attempt("pending")] })).toBe(
      1000,
    );
  });

  it("stops once the latest attempt has a result, or there is none", () => {
    expect(
      awaitingRefetchInterval({
        ...bookingFixture(),
        payments: [attempt("failed"), attempt("pending")],
      }),
    ).toBe(false);
    expect(awaitingRefetchInterval(bookingFixture())).toBe(false);
    expect(awaitingRefetchInterval(undefined)).toBe(false);
  });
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
