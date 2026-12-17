import type { StationRef, TripSummary } from "@/types/trip";

export type BookingStatus = "pending_payment" | "confirmed" | "expired" | "cancelled" | "completed";

export type IdDocType = "national_id" | "passport";

export interface BookingPassenger {
  position: number;
  fullName: string;
  idType: IdDocType;
  /** The API never returns the full number. */
  idLast4: string;
}

export interface BookingSeat {
  seatNo: string;
  passengerPosition: number;
  /** Decimal string. */
  price: string;
}

export interface BookingLeg {
  trip: TripSummary;
  seats: BookingSeat[];
  subtotal: string;
}

export type PaymentStatus =
  "pending" | "succeeded" | "failed" | "expired" | "refund_required" | "refunded";

/**
 * Why an attempt failed. The simulator offers the first three; Omise also
 * reports an expired card and a payment the customer cancelled (3-D Secure).
 */
export type FailureReason =
  | "card_declined"
  | "insufficient_funds"
  | "bank_unavailable"
  | "expired_card"
  | "payment_cancelled";

/** One payment attempt; `status` is the shown status (a pending attempt on a dead booking reads `expired`). */
export interface Payment {
  id: string;
  status: PaymentStatus;
  /** Decimal string. */
  amount: string;
  failureReason: FailureReason | null;
  /** Omise 3-D Secure page to send the customer to; null when none (or the simulator). */
  authorizeUri: string | null;
  createdAt: string;
  resolvedAt: string | null;
}

export type TicketStatus = "valid" | "used" | "cancelled" | "expired";

export interface Ticket {
  id: string;
  status: TicketStatus;
  passengerPosition: number;
  legIndex: number;
  seatNo: string;
  /** Signed QR payload: a string for valid and used tickets, null for cancelled and expired. */
  qrToken: string | null;
  /** When staff checked the ticket in (RFC 3339); null until then. */
  checkedInAt: string | null;
}

/** Why a booking was cancelled (`cancellationReason`). */
export type CancellationReason =
  "customer" | "replaced" | "request_approved" | "admin" | "trip_cancelled";

export type CancellationRequestReason =
  "change_of_plans" | "illness_emergency" | "wrong_booking" | "other";

/** `lapsed` is shown-only: the bus left before anyone decided. */
export type CancellationRequestStatus =
  "pending" | "approved" | "rejected" | "withdrawn" | "lapsed";

/** Why cancelling (or requesting) is refused now. */
export type CancellationBlock =
  | "payment_in_progress"
  | "checked_in"
  | "departed"
  | "request_rejected"
  | "request_pending"
  | "past_cutoff"
  | "not_cancellable";

/**
 * `request` = paid booking, needs admin approval. An unpaid booking has no
 * kind (null): it is cancelled with its whole order, on the order's pay page.
 */
export type CancellationKind = "request";

export interface CancellationRequest {
  id: string;
  status: CancellationRequestStatus;
  reason: CancellationRequestReason;
  note: string | null;
  createdAt: string;
  decidedAt: string | null;
  decisionNote: string | null;
}

export interface Cancellation {
  kind: CancellationKind | null;
  allowed: boolean;
  reason: CancellationBlock | null;
  /** Set only while a request can still be sent. */
  deadline: string | null;
  /** Always first departure minus 24h. */
  requestDeadline: string;
  /** The newest request. */
  request: CancellationRequest | null;
}

/** One booking's own refund: its total, returned from the order's payment. */
export interface BookingRefund {
  /** Decimal string. */
  amount: string;
  refundedAt: string;
}

/** Another booking of the same pending order. */
export interface PendingOrderBooking {
  reference: string;
  /** Decimal string. */
  total: string;
}

/**
 * What one payment of the booking's order covers, while the order awaits
 * payment: the order's total and its other bookings (`[]` for a one-way order).
 */
export interface PendingOrder {
  /** Decimal string. */
  total: string;
  others: PendingOrderBooking[];
}

/**
 * A booking (`GET /bookings/{id}`): one trip of an order. Times are RFC 3339;
 * `serverTime` is the API's now when it answered. The payment attempts live
 * on the order (`orderId`).
 */
export interface Booking {
  id: string;
  reference: string;
  orderId: string;
  status: BookingStatus;
  expiresAt: string;
  serverTime: string;
  contact: { phone: string; email: string };
  passengers: BookingPassenger[];
  legs: BookingLeg[];
  total: string;
  /**
   * This booking's payment summary: `refunded` once its own refund exists,
   * or when the whole attempt was refunded at callback (then `refund` is null).
   */
  paymentStatus: PaymentStatus;
  /**
   * The shown status of the order's newest attempt, null when there is none.
   * It stays `succeeded` on a booking refunded on its own: read
   * `paymentStatus` for the booking's money.
   */
  latestPaymentStatus: PaymentStatus | null;
  /** This booking's own refund; null when there is none. */
  refund: BookingRefund | null;
  /** Null unless the order awaits payment. */
  pendingOrder: PendingOrder | null;
  confirmedAt: string | null;
  tickets: Ticket[];
  cancelledAt: string | null;
  cancellationReason: CancellationReason | null;
  cancellation: Cancellation;
  /**
   * This booking's own trip is cancelled. A booking cancelled with its
   * pending order, because the other booking's trip was cancelled, reads
   * `trip_cancelled` with `tripCancelled` false.
   */
  tripCancelled: boolean;
  /**
   * The other booking of the order whose own trip the operator cancelled,
   * which cancelled this booking with its order; null otherwise.
   */
  cancelledWith: CancelledWith | null;
}

export type BookingTab = "upcoming" | "history";

export interface BookingSummaryLeg {
  legIndex: number;
  trip: {
    id: string;
    departureAt: string;
    arrivalAt: string;
    origin: StationRef;
    destination: StationRef;
  };
}

/** One row of `GET /bookings` (the list); times are RFC 3339 UTC. */
export interface BookingSummary {
  id: string;
  reference: string;
  orderId: string;
  status: BookingStatus;
  expiresAt: string;
  createdAt: string;
  firstDepartureAt: string;
  lastArrivalAt: string;
  serverTime: string;
  passengerCount: number;
  /** Decimal string. */
  total: string;
  paymentStatus: PaymentStatus;
  latestPaymentStatus: PaymentStatus | null;
  /** Null unless the order awaits payment. */
  pendingOrder: PendingOrder | null;
  legs: BookingSummaryLeg[];
  /** A request is pending and the first departure is still ahead. */
  cancellationRequestPending: boolean;
  /** Why it was cancelled; null until then. */
  cancellationReason: CancellationReason | null;
  /** The booking's own trip is cancelled (see `Booking.tripCancelled`). */
  tripCancelled: boolean;
  /** See `Booking.cancelledWith`. */
  cancelledWith: CancelledWith | null;
}

/** The booking whose trip cancel cancelled another booking's order. */
export interface CancelledWith {
  id: string;
  reference: string;
  trip: BookingSummaryLeg["trip"];
}
