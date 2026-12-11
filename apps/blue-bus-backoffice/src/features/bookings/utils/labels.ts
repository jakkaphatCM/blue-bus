import type {
  AdminCancelReason,
  BookingStatus,
  CancellationReason,
  PaymentStatus,
  TimelineKind,
} from "../types";

/** Message keys under the `bookings` namespace. */
export const BOOKING_STATUS_KEY: Record<BookingStatus, string> = {
  pending_payment: "status.pending_payment",
  confirmed: "status.confirmed",
  travelled: "status.travelled",
  cancelled: "status.cancelled",
  expired: "status.expired",
};

export const PAYMENT_STATUS_KEY: Record<PaymentStatus, string> = {
  pending: "payment.pending",
  failed: "payment.failed",
  succeeded: "payment.succeeded",
  refund_required: "payment.refund_required",
  refunded: "payment.refunded",
  expired: "payment.expired",
};

export const CANCEL_REASON_KEY: Record<AdminCancelReason, string> = {
  not_confirmed: "cancel.blocked.not_confirmed",
  trip_cancelled: "cancel.blocked.trip_cancelled",
  departed: "cancel.blocked.departed",
  checked_in: "cancel.blocked.checked_in",
};

export const CANCELLATION_REASON_KEY: Record<CancellationReason, string> = {
  customer: "cancelledReason.customer",
  replaced: "cancelledReason.replaced",
  request_approved: "cancelledReason.request_approved",
  admin: "cancelledReason.admin",
  trip_cancelled: "cancelledReason.trip_cancelled",
};

export const TIMELINE_KIND_KEY: Record<TimelineKind, string> = {
  created: "timeline.created",
  payment_submitted: "timeline.payment_submitted",
  payment_result: "timeline.payment_result",
  confirmed: "timeline.confirmed",
  request_created: "timeline.request_created",
  request_withdrawn: "timeline.request_withdrawn",
  request_approved: "timeline.request_approved",
  request_rejected: "timeline.request_rejected",
  request_lapsed: "timeline.request_lapsed",
  checked_in: "timeline.checked_in",
  cancelled: "timeline.cancelled",
  refunded: "timeline.refunded",
  expired: "timeline.expired",
};

/**
 * The cancelled reason's key for this booking. `trip_cancelled` names the
 * operator only when the booking's own trip is cancelled (`tripCancelled`);
 * otherwise the booking went with its pending order because another
 * booking's trip was cancelled ("ยกเลิกพร้อมคำสั่งซื้อ", the client's wording).
 */
export function cancellationReasonKey(reason: CancellationReason, tripCancelled: boolean): string {
  if (reason === "trip_cancelled" && !tripCancelled) return "cancelledReason.with_order";
  return CANCELLATION_REASON_KEY[reason];
}
