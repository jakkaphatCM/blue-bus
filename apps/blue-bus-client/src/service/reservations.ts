import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type { Hold, HoldLegInput } from "@/types/hold";
import type { Order } from "@/types/order";

/**
 * Holds seats on one trip, or on both legs of a round trip, replacing the
 * caller's previous hold. A live pending order blocks it (409
 * `PENDING_BOOKING_EXISTS`) unless named in `replaceOrderId`, which cancels
 * that order and every booking of it in the same transaction (B6). That
 * replacement is refused with 409 `PAYMENT_IN_PROGRESS` while the order's
 * payment attempt still awaits its result (P4).
 */
export async function createHold(legs: HoldLegInput[], replaceOrderId?: string): Promise<Hold> {
  const res = await api.post<ItemEnvelope<Hold>>(
    "/api/v1/holds",
    replaceOrderId ? { legs, replaceOrderId } : { legs },
  );
  return res.data.data.item;
}

/** The caller's live hold, or null when there is none. */
export async function fetchCurrentHold(): Promise<Hold | null> {
  const res = await api.get<ItemEnvelope<{ hold: Hold | null }>>("/api/v1/holds/current");
  return res.data.data.item.hold;
}

/** The caller's pending order inside its payment deadline, or null when there is none. */
export async function fetchCurrentOrder(): Promise<Order | null> {
  const res = await api.get<ItemEnvelope<{ order: Order | null }>>("/api/v1/orders/current");
  return res.data.data.item.order;
}
