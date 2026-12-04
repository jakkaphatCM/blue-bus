import { QueryClient } from "@tanstack/react-query";
import { describe, expect, it, vi } from "vitest";
import { bookingKeys } from "@/hooks/use-current-booking";
import { holdKeys } from "@/hooks/use-current-hold";
import type { BookingSnapshot, Payment, PaymentStatus } from "@/types/booking";
import type { HoldSnapshot } from "@/types/hold";
import { bookingFixture, holdFixture } from "../utils/test-fixtures";
import { applyCreatedBooking, awaitingRefetchInterval } from "./use-bookings";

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
