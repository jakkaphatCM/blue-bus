import { QueryClient } from "@tanstack/react-query";
import { describe, expect, it, vi } from "vitest";
import { holdKeys } from "@/hooks/use-current-hold";
import { orderKeys } from "@/hooks/use-current-order";
import { bookingKeys } from "@/lib/booking-keys";
import type { HoldSnapshot } from "@/types/hold";
import type { Order, OrderSnapshot } from "@/types/order";
import { bookingFixture, holdFixture, orderFixture, paymentFixture } from "../utils/test-fixtures";
import {
  applyCreatedOrder,
  applyOrderCancel,
  applyOrderPayment,
  currentOrderSync,
  currentOrderSyncFromBooking,
  orderRefetchInterval,
  type OrderPollOptions,
  syncCurrentOrder,
  syncOrderBookings,
} from "./use-orders";

vi.mock("@/service/api", () => ({ api: {} }));

function seeded(): QueryClient {
  const queryClient = new QueryClient();
  queryClient.setQueryData<HoldSnapshot>(holdKeys.current(), {
    hold: holdFixture("T1"),
    receivedAt: 1,
  });
  queryClient.setQueryData<OrderSnapshot>(orderKeys.current(), { order: null, receivedAt: 1 });
  return queryClient;
}

describe("applyCreatedOrder", () => {
  it("makes a pending order current and clears the hold", async () => {
    const queryClient = seeded();
    const order = orderFixture();
    await applyCreatedOrder(queryClient, order, 5);
    expect(queryClient.getQueryData(orderKeys.current())).toEqual({ order, receivedAt: 5 });
    expect(queryClient.getQueryData(holdKeys.current())).toEqual({ hold: null, receivedAt: 5 });
    expect(queryClient.getQueryData(orderKeys.detail(order.id))).toEqual(order);
  });

  it.each(["cancelled", "expired"] as const)(
    "refetches instead of writing a %s order as current",
    async (status) => {
      const queryClient = seeded();
      const order = orderFixture({ status });
      await applyCreatedOrder(queryClient, order, 5);
      expect(queryClient.getQueryState(orderKeys.current())?.isInvalidated).toBe(true);
      expect(queryClient.getQueryState(holdKeys.current())?.isInvalidated).toBe(true);
      // Nothing guessed: the cached values stay until the refetch lands.
      expect(queryClient.getQueryData(orderKeys.current())).toEqual({ order: null, receivedAt: 1 });
      expect(queryClient.getQueryData<HoldSnapshot>(holdKeys.current())?.hold?.id).toBe("H1");
      expect(queryClient.getQueryData(orderKeys.detail(order.id))).toEqual(order);
    },
  );
});

describe("orderRefetchInterval", () => {
  const expiredLate = orderFixture({ status: "expired", payments: [paymentFixture("expired")] });
  // serverTime 18:30:00Z received at device time 1000: server now = 18:30:00Z + (now - 1000).
  const at = (data: Order, opts: OrderPollOptions, nowMs: number) =>
    orderRefetchInterval(data, opts, 1000, nowMs);

  it("polls every second while the latest attempt is pending, when asked", () => {
    const awaiting = orderFixture({ payments: [paymentFixture("pending")] });
    expect(at(awaiting, { awaiting: true }, 1000)).toBe(1000);
    expect(at(awaiting, {}, 1000)).toBe(false);
  });

  it("keeps polling a pending order whose latest attempt already succeeded", () => {
    const midConfirm = orderFixture({ payments: [paymentFixture("succeeded")] });
    expect(at(midConfirm, { awaiting: true }, 1000)).toBe(1000);
    expect(at({ ...midConfirm, status: "paid" }, { awaiting: true }, 1000)).toBe(false);
  });

  it("polls an expired order with a dead pending attempt inside the late window", () => {
    expect(at(expiredLate, { lateResult: true }, 1000)).toBe(1000);
    expect(at(expiredLate, {}, 1000)).toBe(false);
  });

  it("refetches a pending order just after its deadline, when asked", () => {
    // Deadline 18:40:00Z is 600 s after serverTime; 100 s have passed.
    const pending = orderFixture();
    expect(at(pending, { deadline: true }, 1000 + 100_000)).toBe(500_000 + 500);
    expect(at(pending, {}, 1000 + 100_000)).toBe(false);
    // Past the deadline by this clock but still pending: poll until the API agrees.
    expect(at(pending, { deadline: true }, 1000 + 601_000)).toBe(1000);
    expect(at(orderFixture({ status: "paid" }), { deadline: true }, 1000)).toBe(false);
  });

  it("stops 30 s after expiresAt", () => {
    // 18:40:00Z deadline is 10 minutes after serverTime; window ends 30s later.
    expect(at(expiredLate, { lateResult: true }, 1000 + 600_000 + 29_000)).toBe(1000);
    expect(at(expiredLate, { lateResult: true }, 1000 + 600_000 + 31_000)).toBe(false);
  });

  it("does not poll without data", () => {
    expect(orderRefetchInterval(undefined, { awaiting: true, lateResult: true }, 0, 0)).toBe(false);
  });
});

describe("currentOrderSync", () => {
  const current = (order: Order | null): OrderSnapshot => ({ order, receivedAt: 1 });
  const waiting = orderFixture({ payments: [paymentFixture("pending")] });

  it("clears the current order once this order is no longer pending", () => {
    for (const status of ["paid", "expired", "cancelled"] as const) {
      expect(currentOrderSync(current(waiting), { ...waiting, status })).toBe("clear");
    }
  });

  it("refetches when the latest attempt moved on while the order stays pending", () => {
    expect(
      currentOrderSync(current(waiting), { ...waiting, payments: [paymentFixture("failed")] }),
    ).toBe("refetch");
    expect(currentOrderSync(current(orderFixture()), waiting)).toBe("refetch");
  });

  it("leaves the cache alone when it agrees, holds another order, or none", () => {
    expect(currentOrderSync(current(waiting), waiting)).toBeNull();
    expect(
      currentOrderSync(current({ ...waiting, id: "o2" }), { ...waiting, status: "paid" }),
    ).toBeNull();
    expect(currentOrderSync(current(null), { ...waiting, status: "paid" })).toBeNull();
    expect(currentOrderSync(undefined, { ...waiting, status: "paid" })).toBeNull();
  });
});

describe("currentOrderSyncFromBooking", () => {
  const current = (order: Order | null): OrderSnapshot => ({ order, receivedAt: 1 });
  const waiting = orderFixture({ payments: [paymentFixture("pending")] });

  it("clears the current order once a booking of it is no longer pending", () => {
    expect(
      currentOrderSyncFromBooking(current(waiting), {
        ...bookingFixture(),
        status: "confirmed",
        latestPaymentStatus: "succeeded",
      }),
    ).toBe("clear");
  });

  it("refetches when the booking shows another latest attempt status", () => {
    expect(
      currentOrderSyncFromBooking(current(waiting), {
        ...bookingFixture(),
        latestPaymentStatus: "failed",
      }),
    ).toBe("refetch");
  });

  it("leaves the cache alone when it agrees or holds another order", () => {
    expect(
      currentOrderSyncFromBooking(current(waiting), {
        ...bookingFixture(),
        latestPaymentStatus: "pending",
      }),
    ).toBeNull();
    expect(
      currentOrderSyncFromBooking(current(waiting), {
        ...bookingFixture(),
        orderId: "o2",
        status: "confirmed",
      }),
    ).toBeNull();
    expect(currentOrderSyncFromBooking(undefined, bookingFixture())).toBeNull();
  });
});

describe("syncCurrentOrder", () => {
  it("writes no current order and refetches it once this order is paid", async () => {
    const queryClient = new QueryClient();
    queryClient.setQueryData<OrderSnapshot>(orderKeys.current(), {
      order: orderFixture(),
      receivedAt: 1,
    });
    await syncCurrentOrder(queryClient, orderFixture({ status: "paid" }), 5);
    expect(queryClient.getQueryData(orderKeys.current())).toEqual({ order: null, receivedAt: 5 });
    expect(queryClient.getQueryState(orderKeys.current())?.isInvalidated).toBe(true);
  });

  it("only refetches when the order is still pending with a newer attempt", async () => {
    const queryClient = new QueryClient();
    const cached = { order: orderFixture(), receivedAt: 1 };
    queryClient.setQueryData<OrderSnapshot>(orderKeys.current(), cached);
    await syncCurrentOrder(queryClient, orderFixture({ payments: [paymentFixture("pending")] }), 5);
    expect(queryClient.getQueryData(orderKeys.current())).toEqual(cached);
    expect(queryClient.getQueryState(orderKeys.current())?.isInvalidated).toBe(true);
  });

  it("does nothing when the cache agrees", async () => {
    const queryClient = new QueryClient();
    queryClient.setQueryData<OrderSnapshot>(orderKeys.current(), {
      order: orderFixture(),
      receivedAt: 1,
    });
    await syncCurrentOrder(queryClient, orderFixture(), 5);
    expect(queryClient.getQueryState(orderKeys.current())?.isInvalidated).toBe(false);
  });
});

describe("syncOrderBookings", () => {
  function withBookings(cached?: Order): QueryClient {
    const queryClient = seeded();
    if (cached) queryClient.setQueryData(orderKeys.detail(cached.id), cached);
    queryClient.setQueryData(bookingKeys.detail("B1"), { id: "B1" });
    queryClient.setQueryData(bookingKeys.list("upcoming"), { pages: [], pageParams: [] });
    return queryClient;
  }
  const invalidated = (queryClient: QueryClient) => [
    queryClient.getQueryState(bookingKeys.detail("B1"))?.isInvalidated,
    queryClient.getQueryState(bookingKeys.list("upcoming"))?.isInvalidated,
  ];

  it.each(["paid", "expired", "cancelled"] as const)(
    "refetches every booking once the cached pending order reads %s",
    async (status) => {
      const queryClient = withBookings(orderFixture());
      await syncOrderBookings(queryClient, orderFixture({ status }));
      expect(invalidated(queryClient)).toEqual([true, true]);
    },
  );

  it("leaves the bookings while the order stays pending or was already settled", async () => {
    const pending = withBookings(orderFixture());
    await syncOrderBookings(pending, orderFixture());
    expect(invalidated(pending)).toEqual([false, false]);
    const paid = withBookings(orderFixture({ status: "paid" }));
    await syncOrderBookings(paid, orderFixture({ status: "paid" }));
    expect(invalidated(paid)).toEqual([false, false]);
  });

  it("leaves the bookings on the first fetch", async () => {
    const queryClient = withBookings();
    await syncOrderBookings(queryClient, orderFixture({ status: "paid" }));
    expect(invalidated(queryClient)).toEqual([false, false]);
  });
});

describe("applyOrderPayment", () => {
  it("refetches the order, the current order and every booking", async () => {
    const queryClient = seeded();
    queryClient.setQueryData(orderKeys.detail("o1"), orderFixture());
    queryClient.setQueryData(bookingKeys.detail("B1"), { id: "B1" });
    queryClient.setQueryData(bookingKeys.list("upcoming"), { pages: [], pageParams: [] });
    await applyOrderPayment(queryClient, "o1");
    expect(queryClient.getQueryState(orderKeys.detail("o1"))?.isInvalidated).toBe(true);
    expect(queryClient.getQueryState(orderKeys.current())?.isInvalidated).toBe(true);
    expect(queryClient.getQueryState(bookingKeys.detail("B1"))?.isInvalidated).toBe(true);
    expect(queryClient.getQueryState(bookingKeys.list("upcoming"))?.isInvalidated).toBe(true);
  });
});

describe("applyOrderCancel", () => {
  it("stores the order and refetches the current order and every booking", async () => {
    const queryClient = seeded();
    queryClient.setQueryData(bookingKeys.detail("B1"), { id: "B1" });
    queryClient.setQueryData(bookingKeys.list("upcoming"), { pages: [], pageParams: [] });
    const order = orderFixture({ status: "cancelled", cancellationReason: "customer" });
    await applyOrderCancel(queryClient, order);
    expect(queryClient.getQueryData(orderKeys.detail("o1"))).toEqual(order);
    expect(queryClient.getQueryState(orderKeys.detail("o1"))?.isInvalidated).toBe(false);
    expect(queryClient.getQueryState(orderKeys.current())?.isInvalidated).toBe(true);
    expect(queryClient.getQueryState(bookingKeys.detail("B1"))?.isInvalidated).toBe(true);
    expect(queryClient.getQueryState(bookingKeys.list("upcoming"))?.isInvalidated).toBe(true);
  });
});
