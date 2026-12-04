import { api } from "@/service/api";
import type { ItemEnvelope } from "@/types/api";
import type { Payment } from "@/types/booking";
import type { CreatePaymentBody } from "../utils/payment-form";

/** 201 = a new attempt, 200 = the same Idempotency-Key answered again. */
export async function createPayment(
  bookingId: string,
  body: CreatePaymentBody,
  idempotencyKey: string,
): Promise<{ payment: Payment; created: boolean }> {
  const res = await api.post<ItemEnvelope<Payment>>(
    `/api/v1/bookings/${encodeURIComponent(bookingId)}/payments`,
    body,
    { headers: { "Idempotency-Key": idempotencyKey } },
  );
  return { payment: res.data.data.item, created: res.status === 201 };
}
