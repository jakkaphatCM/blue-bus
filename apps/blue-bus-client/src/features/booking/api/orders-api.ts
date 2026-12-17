import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type { Payment } from "@/types/booking";
import type { Order } from "@/types/order";
import type { CardPaymentBody, CreatePaymentBody } from "../utils/payment-form";
import type { CreateBookingBody } from "../utils/to-booking-request";

function orderPath(id: string): string {
  return `/api/v1/orders/${encodeURIComponent(id)}`;
}

/**
 * Turns the caller's live hold into an order with one booking per trip.
 * 201 = new order, 200 = the hold already had one (returned as is).
 */
export async function createOrder(
  body: CreateBookingBody,
): Promise<{ order: Order; created: boolean }> {
  const res = await api.post<ItemEnvelope<Order>>("/api/v1/orders", body);
  return { order: res.data.data.item, created: res.status === 201 };
}

export async function fetchOrder(id: string): Promise<Order> {
  const res = await api.get<ItemEnvelope<Order>>(orderPath(id));
  return res.data.data.item;
}

/** Cancels an unpaid order and every booking of it at once. */
export async function cancelOrder(id: string): Promise<Order> {
  const res = await api.post<ItemEnvelope<Order>>(`${orderPath(id)}/cancel`);
  return res.data.data.item;
}

/**
 * One payment attempt for the whole order: the simulator's outcome, or an
 * Omise card token (the order's `paymentGateway` says which). 201 = a new
 * attempt, 200 = the same Idempotency-Key answered again.
 */
export async function createPayment(
  orderId: string,
  body: CreatePaymentBody | CardPaymentBody,
  idempotencyKey: string,
): Promise<{ payment: Payment; created: boolean }> {
  const res = await api.post<ItemEnvelope<Payment>>(`${orderPath(orderId)}/payments`, body, {
    headers: { "Idempotency-Key": idempotencyKey },
  });
  return { payment: res.data.data.item, created: res.status === 201 };
}
